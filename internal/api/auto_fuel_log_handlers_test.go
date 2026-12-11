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

func newFuelLogTestHandlers(t *testing.T) (*AutoFuelLogHandlers, *services.AuthService, *http.Cookie, int64, int64) {
	t.Helper()
	database, err := db.OpenDB(":memory:", "../../migrations")
	if err != nil {
		t.Fatalf("abrir db de prueba: %v", err)
	}
	t.Cleanup(func() { database.Close() })

	ctx := context.Background()
	autoStorage := storage.NewAutoStorage(database)
	institutionStorage := storage.NewInstitutionStorage(database)
	categoryStorage := storage.NewInstitutionCategoryStorage(database)
	currencyStorage := storage.NewCurrencyStorage(database)

	auto, err := autoStorage.Create(ctx, 2024, "Hilux Demo", "Toyota Demo", "white", "vehicle", "", "", "", "DEMO-001", models.AutoFuelTypeDiesel, "car")
	if err != nil {
		t.Fatalf("crear auto: %v", err)
	}
	category, err := categoryStorage.GetByKey(ctx, "gas_station")
	if err != nil || category == nil {
		t.Fatalf("categoría gas_station: %v", err)
	}
	station, err := institutionStorage.Create(ctx, &models.Institution{
		Name:       "Estación Demo",
		CategoryID: &category.ID,
		Scope:      models.InstitutionScopeAuto,
	})
	if err != nil {
		t.Fatalf("crear gasolinera: %v", err)
	}

	service := services.NewAutoFuelLogService(
		storage.NewAutoFuelLogStorage(database),
		autoStorage,
		institutionStorage,
		currencyStorage,
	)
	cfg := &config.Config{BcryptCost: 10, SessionDuration: time.Hour, SecureCookie: false}
	auth := services.NewAuthService(storage.NewUserStorage(database), storage.NewSettingsStorage(database), cfg)
	_, cookie, err := auth.CreateFirstUser(ctx, "test@test.com", "Password123", "Password123")
	if err != nil {
		t.Fatalf("crear usuario: %v", err)
	}
	return NewAutoFuelLogHandlers(service), auth, cookie, auto.ID, station.ID
}

func TestFuelLogHandlersCRUD(t *testing.T) {
	handlers, auth, cookie, autoID, stationID := newFuelLogTestHandlers(t)
	base := "/api/autos/" + strconv.FormatInt(autoID, 10) + "/fuel-logs"

	body := map[string]any{
		"filled_on":      "2026-11-15",
		"quantity":       40,
		"unit":           "liters",
		"amount":         45.5,
		"currency_id":    1,
		"institution_id": stationID,
	}
	encoded, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, base, bytes.NewBuffer(encoded))
	req.AddCookie(cookie)
	req.SetPathValue("id", strconv.FormatInt(autoID, 10))
	rr := httptest.NewRecorder()
	AuthMiddleware(auth)(http.HandlerFunc(handlers.CreateFuelLog)).ServeHTTP(rr, req)
	if rr.Code != http.StatusCreated {
		t.Fatalf("crear: esperado 201, got %d: %s", rr.Code, rr.Body.String())
	}
	var created models.AutoFuelLog
	if err := json.Unmarshal(rr.Body.Bytes(), &created); err != nil {
		t.Fatalf("decodificar carga: %v", err)
	}
	if created.FuelType != models.AutoFuelTypeDiesel {
		t.Errorf("fuel_type por defecto: %q", created.FuelType)
	}
	if created.InstitutionName != "Estación Demo" {
		t.Errorf("institution_name: %q", created.InstitutionName)
	}

	req = httptest.NewRequest(http.MethodGet, base, nil)
	req.AddCookie(cookie)
	req.SetPathValue("id", strconv.FormatInt(autoID, 10))
	rr = httptest.NewRecorder()
	AuthMiddleware(auth)(http.HandlerFunc(handlers.ListFuelLogs)).ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("listar: esperado 200, got %d: %s", rr.Code, rr.Body.String())
	}
	var list []models.AutoFuelLog
	if err := json.Unmarshal(rr.Body.Bytes(), &list); err != nil || len(list) != 1 {
		t.Fatalf("listar: %v, items=%d", err, len(list))
	}

	update, _ := json.Marshal(map[string]any{"amount": 50})
	req = httptest.NewRequest(http.MethodPut, base+"/"+strconv.FormatInt(created.ID, 10), bytes.NewBuffer(update))
	req.AddCookie(cookie)
	req.SetPathValue("id", strconv.FormatInt(autoID, 10))
	req.SetPathValue("log_id", strconv.FormatInt(created.ID, 10))
	rr = httptest.NewRecorder()
	AuthMiddleware(auth)(http.HandlerFunc(handlers.UpdateFuelLog)).ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("actualizar: esperado 200, got %d: %s", rr.Code, rr.Body.String())
	}

	req = httptest.NewRequest(http.MethodDelete, base+"/"+strconv.FormatInt(created.ID, 10), nil)
	req.AddCookie(cookie)
	req.SetPathValue("id", strconv.FormatInt(autoID, 10))
	req.SetPathValue("log_id", strconv.FormatInt(created.ID, 10))
	rr = httptest.NewRecorder()
	AuthMiddleware(auth)(http.HandlerFunc(handlers.DeleteFuelLog)).ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("eliminar: esperado 200, got %d: %s", rr.Code, rr.Body.String())
	}
}
