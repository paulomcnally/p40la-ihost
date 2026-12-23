package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/paulomcnally/p40la-ihost/internal/config"
	"github.com/paulomcnally/p40la-ihost/internal/db"
	"github.com/paulomcnally/p40la-ihost/internal/models"
	"github.com/paulomcnally/p40la-ihost/internal/services"
	"github.com/paulomcnally/p40la-ihost/internal/storage"
)

type mileageAPI struct {
	handlers *AutoMileageLogHandlers
	photoH   *PhotoHandlers
	autoH    *AutoHandlers
	auth     *services.AuthService
	cookie   *http.Cookie
	autoID   int64
	noBarsID int64
}

func newMileageTestAPI(t *testing.T) *mileageAPI {
	t.Helper()
	database, err := db.OpenDB(":memory:", "../../migrations")
	if err != nil {
		t.Fatalf("abrir db de prueba: %v", err)
	}
	t.Cleanup(func() { database.Close() })
	ctx := context.Background()

	autoStorage := storage.NewAutoStorage(database)
	autoService := services.NewAutoService(autoStorage)
	fuelBars := int64(8)
	auto, err := autoService.Create(ctx, 2024, "Hilux Demo", "Toyota Demo", "white", "vehicle", "", "", "", "DEMO-001", models.AutoFuelTypeDiesel, models.VehicleTypeCar, &fuelBars)
	if err != nil {
		t.Fatalf("crear auto: %v", err)
	}
	noBars, err := autoService.Create(ctx, 2024, "Corolla Demo", "Toyota Demo", "white", "vehicle", "", "", "", "DEMO-002", models.AutoFuelTypeGasoline, models.VehicleTypeCar, nil)
	if err != nil {
		t.Fatalf("crear auto sin barras: %v", err)
	}
	mileageService := services.NewAutoMileageLogService(storage.NewAutoMileageLogStorage(database), autoStorage)
	mileageService.SetPhotoService(services.NewEntityPhotoService(t.TempDir()))
	photoH := NewPhotoHandlers(nil, nil)
	photoH.SetMileageLogService(mileageService)

	cfg := &config.Config{BcryptCost: 10, SessionDuration: time.Hour, SecureCookie: false}
	auth := services.NewAuthService(storage.NewUserStorage(database), storage.NewSettingsStorage(database), cfg)
	_, cookie, err := auth.CreateFirstUser(ctx, "test@test.com", "Password123", "Password123")
	if err != nil {
		t.Fatalf("crear usuario: %v", err)
	}
	return &mileageAPI{
		handlers: NewAutoMileageLogHandlers(mileageService),
		photoH:   photoH,
		autoH:    NewAutoHandlers(autoService),
		auth:     auth,
		cookie:   cookie,
		autoID:   auto.ID,
		noBarsID: noBars.ID,
	}
}

func (m *mileageAPI) request(t *testing.T, method, path string, handler http.HandlerFunc, autoID int64, logID int64, body any) *httptest.ResponseRecorder {
	t.Helper()
	var reader *bytes.Buffer
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		reader = bytes.NewBuffer(encoded)
	} else {
		reader = bytes.NewBuffer(nil)
	}
	req := httptest.NewRequest(method, path, reader)
	req.AddCookie(m.cookie)
	req.SetPathValue("id", strconv.FormatInt(autoID, 10))
	if logID > 0 {
		req.SetPathValue("log_id", strconv.FormatInt(logID, 10))
	}
	rr := httptest.NewRecorder()
	AuthMiddleware(m.auth)(handler).ServeHTTP(rr, req)
	return rr
}

func (m *mileageAPI) errorCode(t *testing.T, rr *httptest.ResponseRecorder) string {
	t.Helper()
	var payload struct {
		Error string `json:"error"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decodificar error: %v (%s)", err, rr.Body.String())
	}
	return payload.Error
}

func TestMileageLogHandlersCRUDAndErrors(t *testing.T) {
	m := newMileageTestAPI(t)

	rr := m.request(t, http.MethodPost, "/api/autos/1/mileage-logs", m.handlers.CreateMileageLog, m.autoID, 0, map[string]any{
		"mileage":     15200,
		"recorded_at": "2026-12-20T09:30",
		"fuel_level":  4.5,
	})
	if rr.Code != http.StatusCreated {
		t.Fatalf("crear: esperado 201, got %d: %s", rr.Code, rr.Body.String())
	}
	var created models.AutoMileageLog
	if err := json.Unmarshal(rr.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	if created.FuelLevel == nil || *created.FuelLevel != 4.5 || created.FuelPercent == nil || *created.FuelPercent != 56.25 {
		t.Fatalf("creado inesperado: %+v", created)
	}

	rr = m.request(t, http.MethodGet, "/api/autos/1/mileage-logs", m.handlers.ListMileageLogs, m.autoID, 0, nil)
	if rr.Code != http.StatusOK {
		t.Fatalf("listar: %d %s", rr.Code, rr.Body.String())
	}
	var list []models.AutoMileageLog
	if err := json.Unmarshal(rr.Body.Bytes(), &list); err != nil || len(list) != 1 {
		t.Fatalf("lista: %v %+v", err, list)
	}

	rr = m.request(t, http.MethodPost, "/api/autos/1/mileage-logs", m.handlers.CreateMileageLog, m.autoID, 0, map[string]any{
		"mileage": 15100, "recorded_at": "2026-12-21T09:30", "fuel_level": 4.5,
	})
	if rr.Code != http.StatusBadRequest || m.errorCode(t, rr) != "mileage_out_of_order" {
		t.Fatalf("orden: %d %s", rr.Code, rr.Body.String())
	}

	rr = m.request(t, http.MethodPost, "/api/autos/1/mileage-logs", m.handlers.CreateMileageLog, m.autoID, 0, map[string]any{
		"mileage": 15400, "recorded_at": "2026-12-21T09:30",
	})
	if rr.Code != http.StatusBadRequest || m.errorCode(t, rr) != "fuel_level_required" {
		t.Fatalf("nivel requerido: %d %s", rr.Code, rr.Body.String())
	}

	rr = m.request(t, http.MethodPost, "/api/autos/1/mileage-logs", m.handlers.CreateMileageLog, m.autoID, 0, map[string]any{
		"mileage": 15400, "recorded_at": "2026-12-21T09:30", "fuel_level": 9,
	})
	if rr.Code != http.StatusBadRequest || m.errorCode(t, rr) != "fuel_level_out_of_range" {
		t.Fatalf("rango: %d %s", rr.Code, rr.Body.String())
	}

	rr = m.request(t, http.MethodPost, "/api/autos/1/mileage-logs", m.handlers.CreateMileageLog, m.noBarsID, 0, map[string]any{
		"mileage": 15400, "recorded_at": "2026-12-21T09:30", "fuel_level": 4.5,
	})
	if rr.Code != http.StatusBadRequest || m.errorCode(t, rr) != "fuel_bars_required" {
		t.Fatalf("barras requeridas: %d %s", rr.Code, rr.Body.String())
	}

	rr = m.request(t, http.MethodPut, "/api/autos/1/mileage-logs/1", m.handlers.UpdateMileageLog, m.autoID, created.ID, map[string]any{
		"mileage": 15400,
	})
	if rr.Code != http.StatusOK {
		t.Fatalf("actualizar: %d %s", rr.Code, rr.Body.String())
	}
	var updated models.AutoMileageLog
	if err := json.Unmarshal(rr.Body.Bytes(), &updated); err != nil {
		t.Fatal(err)
	}
	if updated.Mileage != 15400 || updated.FuelLevel == nil || *updated.FuelLevel != 4.5 {
		t.Fatalf("merge parcial: %+v", updated)
	}

	rr = m.request(t, http.MethodDelete, "/api/autos/1/mileage-logs/1", m.handlers.DeleteMileageLog, m.autoID, created.ID, nil)
	if rr.Code != http.StatusOK {
		t.Fatalf("eliminar: %d %s", rr.Code, rr.Body.String())
	}
	rr = m.request(t, http.MethodDelete, "/api/autos/1/mileage-logs/1", m.handlers.DeleteMileageLog, m.autoID, created.ID, nil)
	if rr.Code != http.StatusNotFound || m.errorCode(t, rr) != "not_found" {
		t.Fatalf("eliminar repetido: %d %s", rr.Code, rr.Body.String())
	}
}

func TestAutoHandlersFuelBars(t *testing.T) {
	m := newMileageTestAPI(t)

	post := func(body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/api/autos", bytes.NewBufferString(body))
		req.AddCookie(m.cookie)
		rr := httptest.NewRecorder()
		AuthMiddleware(m.auth)(http.HandlerFunc(m.autoH.CreateAuto)).ServeHTTP(rr, req)
		return rr
	}
	rr := post(`{"year":2024,"brand":"Marca Demo","model":"Modelo Demo","color":"white","fuel_type":"gasoline","fuel_bars":8}`)
	if rr.Code != http.StatusCreated {
		t.Fatalf("crear con fuel_bars: %d %s", rr.Code, rr.Body.String())
	}
	var auto models.Auto
	if err := json.Unmarshal(rr.Body.Bytes(), &auto); err != nil || auto.FuelBars == nil || *auto.FuelBars != 8 {
		t.Fatalf("fuel_bars: %v %+v", err, auto)
	}
	rr = post(`{"year":2024,"brand":"Marca Demo","model":"Modelo Demo","color":"white","fuel_type":"electric","fuel_bars":8}`)
	if rr.Code != http.StatusBadRequest || m.errorCode(t, rr) != "capability_not_applicable" {
		t.Fatalf("fuel_bars en eléctrico: %d %s", rr.Code, rr.Body.String())
	}
	rr = post(`{"year":2024,"brand":"Marca Demo","model":"Modelo Demo","color":"white","fuel_type":"gasoline","fuel_bars":1}`)
	if rr.Code != http.StatusBadRequest || m.errorCode(t, rr) != "fuel_bars_invalid" {
		t.Fatalf("fuel_bars inválido: %d %s", rr.Code, rr.Body.String())
	}

	// Con un registro de nivel 4.5, bajar a 4 falla y quitar falla con 409.
	r := m.request(t, http.MethodPost, "/api/autos/1/mileage-logs", m.handlers.CreateMileageLog, m.autoID, 0, map[string]any{
		"mileage": 1000, "recorded_at": "2026-12-20T09:30", "fuel_level": 4.5,
	})
	if r.Code != http.StatusCreated {
		t.Fatalf("registro previo: %d %s", r.Code, r.Body.String())
	}
	put := func(body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPut, "/api/autos/1", bytes.NewBufferString(body))
		req.SetPathValue("id", strconv.FormatInt(m.autoID, 10))
		req.AddCookie(m.cookie)
		rr := httptest.NewRecorder()
		AuthMiddleware(m.auth)(http.HandlerFunc(m.autoH.UpdateAuto)).ServeHTTP(rr, req)
		return rr
	}
	base := `"year":2024,"brand":"Toyota Demo","model":"Hilux Demo","color":"white","icon":"vehicle","fuel_type":"diesel","vehicle_type":"car"`
	rr = put(`{` + base + `,"fuel_bars":4}`)
	if rr.Code != http.StatusBadRequest || m.errorCode(t, rr) != "fuel_bars_below_recorded_level" {
		t.Fatalf("bajar fuel_bars: %d %s", rr.Code, rr.Body.String())
	}
	rr = put(`{` + base + `}`)
	if rr.Code != http.StatusConflict || m.errorCode(t, rr) != "fuel_bars_in_use" {
		t.Fatalf("quitar fuel_bars: %d %s", rr.Code, rr.Body.String())
	}
	rr = put(`{` + base + `,"fuel_bars":6}`)
	if rr.Code != http.StatusOK {
		t.Fatalf("subir fuel_bars: %d %s", rr.Code, rr.Body.String())
	}
}

func TestMileageLogHandlersNoteAndPhoto(t *testing.T) {
	m := newMileageTestAPI(t)

	rr := m.request(t, http.MethodPost, "/api/autos/1/mileage-logs", m.handlers.CreateMileageLog, m.autoID, 0, map[string]any{
		"mileage": 15200, "recorded_at": "2026-12-20T09:30", "fuel_level": 4.5,
	})
	if rr.Code != http.StatusCreated {
		t.Fatalf("crear sin note: %d %s", rr.Code, rr.Body.String())
	}
	var created models.AutoMileageLog
	if err := json.Unmarshal(rr.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	if created.Note != nil {
		t.Fatalf("note debería ser null: %+v", created.Note)
	}

	rr = m.request(t, http.MethodPut, "/api/autos/1/mileage-logs/1", m.handlers.UpdateMileageLog, m.autoID, created.ID, map[string]any{
		"note": "Demo: cambio de aceite",
	})
	if rr.Code != http.StatusOK {
		t.Fatalf("editar registro legado con note: %d %s", rr.Code, rr.Body.String())
	}
	var updated models.AutoMileageLog
	if err := json.Unmarshal(rr.Body.Bytes(), &updated); err != nil || updated.Note == nil || *updated.Note != "Demo: cambio de aceite" {
		t.Fatalf("note actualizado: %v %+v", err, updated)
	}

	rr = m.request(t, http.MethodPut, "/api/autos/1/mileage-logs/1", m.handlers.UpdateMileageLog, m.autoID, created.ID, map[string]any{
		"note": "",
	})
	if rr.Code != http.StatusOK {
		t.Fatalf("limpiar note: %d %s", rr.Code, rr.Body.String())
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &updated); err != nil || updated.Note != nil {
		t.Fatalf("note debería quedar null: %v %+v", err, updated.Note)
	}

	upload := photoUploadRequest(t, http.MethodPost, "/api/autos/1/mileage-logs/1/photo", strconv.FormatInt(m.autoID, 10), photoPNG(t, 40, 30))
	upload.SetPathValue("log_id", strconv.FormatInt(created.ID, 10))
	ur := httptest.NewRecorder()
	m.photoH.UploadMileageLogPhoto(ur, upload)
	if ur.Code != http.StatusOK {
		t.Fatalf("subir foto: %d %s", ur.Code, ur.Body.String())
	}
	var withPhoto models.AutoMileageLog
	if err := json.Unmarshal(ur.Body.Bytes(), &withPhoto); err != nil || withPhoto.PhotoUpdatedAt == nil {
		t.Fatalf("respuesta foto: %v %+v", err, withPhoto)
	}

	download := httptest.NewRequest(http.MethodGet, "/api/autos/1/mileage-logs/1/photo", nil)
	download.SetPathValue("id", strconv.FormatInt(m.autoID, 10))
	download.SetPathValue("log_id", strconv.FormatInt(created.ID, 10))
	dr := httptest.NewRecorder()
	m.photoH.DownloadMileageLogPhoto(dr, download)
	if dr.Code != http.StatusOK || dr.Header().Get("Content-Type") != "image/jpeg" || dr.Body.Len() == 0 {
		t.Fatalf("descargar foto: %d %s len=%d", dr.Code, dr.Header().Get("Content-Type"), dr.Body.Len())
	}

	missing := httptest.NewRequest(http.MethodGet, "/api/autos/1/mileage-logs/999/photo", nil)
	missing.SetPathValue("id", strconv.FormatInt(m.autoID, 10))
	missing.SetPathValue("log_id", "999")
	mr := httptest.NewRecorder()
	m.photoH.DownloadMileageLogPhoto(mr, missing)
	if mr.Code != http.StatusNotFound {
		t.Fatalf("foto inexistente: %d %s", mr.Code, mr.Body.String())
	}

	delReq := httptest.NewRequest(http.MethodDelete, "/api/autos/1/mileage-logs/1/photo", nil)
	delReq.SetPathValue("id", strconv.FormatInt(m.autoID, 10))
	delReq.SetPathValue("log_id", strconv.FormatInt(created.ID, 10))
	delRes := httptest.NewRecorder()
	m.photoH.DeleteMileageLogPhoto(delRes, delReq)
	if delRes.Code != http.StatusOK {
		t.Fatalf("eliminar foto: %d %s", delRes.Code, delRes.Body.String())
	}
	var cleared models.AutoMileageLog
	if err := json.Unmarshal(delRes.Body.Bytes(), &cleared); err != nil || cleared.PhotoUpdatedAt != nil {
		t.Fatalf("foto debería quedar sin versión: %v %+v", err, cleared.PhotoUpdatedAt)
	}
}
