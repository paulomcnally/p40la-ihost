package api

import (
	"bytes"
	"context"
	"database/sql"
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

func newAutoTypeTestHandlers(t *testing.T) (*AutoHandlers, *services.AuthService, *http.Cookie, *sql.DB) {
	t.Helper()
	database, err := db.OpenDB(":memory:", "../../migrations")
	if err != nil {
		t.Fatalf("abrir db de prueba: %v", err)
	}
	t.Cleanup(func() { database.Close() })
	h := NewAutoHandlers(services.NewAutoService(storage.NewAutoStorage(database)))
	cfg := &config.Config{BcryptCost: 10, SessionDuration: time.Hour, SecureCookie: false}
	auth := services.NewAuthService(storage.NewUserStorage(database), storage.NewSettingsStorage(database), cfg)
	_, cookie, err := auth.CreateFirstUser(context.Background(), "test@test.com", "Password123", "Password123")
	if err != nil {
		t.Fatalf("crear usuario: %v", err)
	}
	return h, auth, cookie, database
}

func postAutoJSON(h *AutoHandlers, auth *services.AuthService, cookie *http.Cookie, body string) *httptest.ResponseRecorder {
	handler := AuthMiddleware(auth)(http.HandlerFunc(h.CreateAuto))
	req := httptest.NewRequest(http.MethodPost, "/api/autos", bytes.NewBufferString(body))
	req.AddCookie(cookie)
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	return rr
}

func decodeErrorCode(t *testing.T, rr *httptest.ResponseRecorder) string {
	t.Helper()
	var payload struct {
		Error string `json:"error"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decodificar error: %v (%s)", err, rr.Body.String())
	}
	return payload.Error
}

func TestCreateAutoVehicleTypeErrors(t *testing.T) {
	h, auth, cookie, _ := newAutoTypeTestHandlers(t)

	rr := postAutoJSON(h, auth, cookie, `{"year":2024,"brand":"Marca Demo","model":"Modelo Demo","color":"white","vehicle_type":"plane"}`)
	if rr.Code != http.StatusBadRequest || decodeErrorCode(t, rr) != "vehicle_type_invalid" {
		t.Fatalf("esperado 400 vehicle_type_invalid, got %d %s", rr.Code, rr.Body.String())
	}

	rr = postAutoJSON(h, auth, cookie, `{"year":2024,"brand":"Marca Demo","model":"Modelo Demo","color":"white","vehicle_type":"bicycle","fuel_type":"gasoline"}`)
	if rr.Code != http.StatusBadRequest || decodeErrorCode(t, rr) != "capability_not_applicable" {
		t.Fatalf("esperado 400 capability_not_applicable, got %d %s", rr.Code, rr.Body.String())
	}

	rr = postAutoJSON(h, auth, cookie, `{"year":2024,"brand":"Marca Demo","model":"Modelo Demo","color":"white","vehicle_type":"bicycle"}`)
	if rr.Code != http.StatusCreated {
		t.Fatalf("esperado 201 para bici sin combustible, got %d %s", rr.Code, rr.Body.String())
	}
	var bicycle models.Auto
	if err := json.Unmarshal(rr.Body.Bytes(), &bicycle); err != nil {
		t.Fatal(err)
	}
	if bicycle.VehicleType != models.VehicleTypeBicycle || bicycle.FuelType != "" {
		t.Fatalf("bici inesperada: %+v", bicycle)
	}

	// PUT sin vehicle_type conserva el tipo; con motorcycle lo cambia.
	put := func(body string) *models.Auto {
		handler := AuthMiddleware(auth)(http.HandlerFunc(h.UpdateAuto))
		req := httptest.NewRequest(http.MethodPut, "/api/autos/"+itoa(bicycle.ID), bytes.NewBufferString(body))
		req.SetPathValue("id", itoa(bicycle.ID))
		req.AddCookie(cookie)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("PUT esperado 200, got %d %s", rec.Code, rec.Body.String())
		}
		var updated models.Auto
		if err := json.Unmarshal(rec.Body.Bytes(), &updated); err != nil {
			t.Fatal(err)
		}
		return &updated
	}
	preserved := put(`{"year":2024,"brand":"Marca Demo","model":"Modelo Demo","color":"white"}`)
	if preserved.VehicleType != models.VehicleTypeBicycle {
		t.Fatalf("PUT sin tipo debía conservar bicycle, got %q", preserved.VehicleType)
	}
	changed := put(`{"year":2024,"brand":"Marca Demo","model":"Modelo Demo","color":"white","vehicle_type":"motorcycle"}`)
	if changed.VehicleType != models.VehicleTypeMotorcycle {
		t.Fatalf("PUT con motorcycle no cambió el tipo: %q", changed.VehicleType)
	}
}

func TestDeleteAutoNotFoundAfterFirstDelete(t *testing.T) {
	h, auth, cookie, _ := newAutoTypeTestHandlers(t)
	rr := postAutoJSON(h, auth, cookie, `{"year":2024,"brand":"Marca Demo","model":"Modelo Demo","color":"white","vehicle_type":"bicycle"}`)
	if rr.Code != http.StatusCreated {
		t.Fatalf("crear bici: %d %s", rr.Code, rr.Body.String())
	}
	var auto models.Auto
	if err := json.Unmarshal(rr.Body.Bytes(), &auto); err != nil {
		t.Fatal(err)
	}
	handler := AuthMiddleware(auth)(http.HandlerFunc(h.DeleteAuto))
	del := func() *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodDelete, "/api/autos/"+itoa(auto.ID), nil)
		req.SetPathValue("id", itoa(auto.ID))
		req.AddCookie(cookie)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec
	}
	if rec := del(); rec.Code != http.StatusOK {
		t.Fatalf("primer DELETE esperado 200, got %d %s", rec.Code, rec.Body.String())
	}
	rec := del()
	if rec.Code != http.StatusNotFound || decodeErrorCode(t, rec) != "not_found" {
		t.Fatalf("segundo DELETE esperado 404 not_found, got %d %s", rec.Code, rec.Body.String())
	}
}

func TestDeleteAutoWithDependenciesReturns409(t *testing.T) {
	h, auth, cookie, database := newAutoTypeTestHandlers(t)
	rr := postAutoJSON(h, auth, cookie, `{"year":2024,"brand":"Marca Demo","model":"Modelo Demo","color":"white","vehicle_type":"car"}`)
	if rr.Code != http.StatusCreated {
		t.Fatalf("crear auto: %d %s", rr.Code, rr.Body.String())
	}
	var auto models.Auto
	if err := json.Unmarshal(rr.Body.Bytes(), &auto); err != nil {
		t.Fatal(err)
	}
	if _, err := database.Exec(`
		INSERT INTO auto_rentals (auto_id, start_date, end_date, daily_amount, currency_id)
		VALUES (?, '2026-12-01', '2026-12-02', 10, (SELECT id FROM currencies LIMIT 1))
	`, auto.ID); err != nil {
		t.Fatalf("sembrar alquiler: %v", err)
	}
	handler := AuthMiddleware(auth)(http.HandlerFunc(h.DeleteAuto))
	req := httptest.NewRequest(http.MethodDelete, "/api/autos/"+itoa(auto.ID), nil)
	req.SetPathValue("id", itoa(auto.ID))
	req.AddCookie(cookie)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusConflict || decodeErrorCode(t, rec) != "auto_has_dependencies" {
		t.Fatalf("esperado 409 auto_has_dependencies, got %d %s", rec.Code, rec.Body.String())
	}
}

func itoa(value int64) string {
	return strconv.FormatInt(value, 10)
}
