package device

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/paulomcnally/p40la-ihost/internal/db"
)

func newTestServer(t *testing.T) (*httptest.Server, *sql.DB, int64, int64) {
	t.Helper()
	database, err := sql.Open("sqlite", "file:"+filepath.Join(t.TempDir(), "devices-http.db")+"?_pragma=foreign_keys(1)")
	if err != nil {
		t.Fatalf("abrir db: %v", err)
	}
	t.Cleanup(func() { _ = database.Close() })

	migrationsDir, err := filepath.Abs("../../../../migrations")
	if err != nil {
		t.Fatalf("ruta de migraciones: %v", err)
	}
	if err := db.Migrate(database, migrationsDir); err != nil {
		t.Fatalf("migrar: %v", err)
	}
	res, err := database.Exec(`INSERT INTO homes (name) VALUES ('Casa Demo')`)
	if err != nil {
		t.Fatalf("insertar vivienda: %v", err)
	}
	homeID, _ := res.LastInsertId()
	res, err = database.Exec(`INSERT INTO homes (name) VALUES ('Casa Dos Demo')`)
	if err != nil {
		t.Fatalf("insertar segunda vivienda: %v", err)
	}
	otherHomeID, _ := res.LastInsertId()

	module := New(database)
	module.Service().SetClock(func() time.Time { return time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC) })

	mux := http.NewServeMux()
	module.RegisterRoutes(mux, func(next http.Handler) http.Handler { return next })
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	return server, database, homeID, otherHomeID
}

func requestJSON(t *testing.T, method, url string, body any) (*http.Response, map[string]any) {
	t.Helper()
	var reader io.Reader
	if body != nil {
		payload, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal: %v", err)
		}
		reader = bytes.NewReader(payload)
	}
	req, err := http.NewRequest(method, url, reader)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", method, url, err)
	}
	defer resp.Body.Close()
	var payload map[string]any
	if resp.StatusCode != http.StatusNoContent {
		_ = json.NewDecoder(resp.Body).Decode(&payload)
	}
	return resp, payload
}

func deviceBody(t *testing.T, database *sql.DB) map[string]any {
	t.Helper()
	return map[string]any{
		"name":            "Luz Sala Demo",
		"type_id":         typeID(t, database, "light"),
		"brand":           "Proveedor Demo",
		"model":           "Modelo Demo",
		"year":            2024,
		"serial_number":   "demo-serial-001",
		"location":        "Sala",
		"notes":           "",
		"protocol":        "ewelink-ihost",
		"host":            "192.0.2.10",
		"mac":             "02:00:00:00:00:01",
		"integration_ref": "demo-hub-001",
		"attributes": []map[string]any{
			{"label": "Voltaje", "value": "110", "unit": "V"},
		},
		"capabilities": []map[string]any{
			{"capability": "power.onoff", "source": "template"},
		},
	}
}

func TestDeviceTypeEndpoints(t *testing.T) {
	server, _, _, _ := newTestServer(t)

	resp, payload := requestJSON(t, http.MethodGet, server.URL+"/api/device-types", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /api/device-types = %d", resp.StatusCode)
	}
	items, _ := payload["items"].([]any)
	if len(items) != 16 {
		t.Fatalf("tipos = %d", len(items))
	}

	resp, payload = requestJSON(t, http.MethodPost, server.URL+"/api/device-types", map[string]any{
		"name": "Purificador de aire",
		"icon": "other",
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("POST /api/device-types = %d %+v", resp.StatusCode, payload)
	}
	if payload["slug"] != "purificador-de-aire" || payload["is_system"] != false {
		t.Fatalf("tipo creado = %+v", payload)
	}

	resp, payload = requestJSON(t, http.MethodPost, server.URL+"/api/device-types", map[string]any{
		"name": "Purificador de Aire",
	})
	if resp.StatusCode != http.StatusConflict || payload["error"] != "type_exists" {
		t.Fatalf("duplicado = %d %+v", resp.StatusCode, payload)
	}
}

func TestDeviceEndpointsCRUDAndCounters(t *testing.T) {
	server, database, homeID, otherHomeID := newTestServer(t)
	base := fmt.Sprintf("%s/api/homes/%d/devices", server.URL, homeID)

	resp, payload := requestJSON(t, http.MethodPost, base, deviceBody(t, database))
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("POST devuelve %d: %+v", resp.StatusCode, payload)
	}
	deviceID := int64(payload["id"].(float64))
	if payload["status"] != StatusActive || payload["name_normalized"] != nil {
		t.Fatalf("detalle creado = %+v", payload)
	}
	if _, exposed := payload["name_normalized"]; exposed {
		t.Fatal("name_normalized no debe exponerse en la API")
	}

	resp, payload = requestJSON(t, http.MethodGet, base, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET lista = %d", resp.StatusCode)
	}
	if payload["total"].(float64) != 1 || payload["active_count"].(float64) != 1 || payload["archived_count"].(float64) != 0 {
		t.Fatalf("contadores = %+v", payload)
	}
	listItems, _ := payload["items"].([]any)
	if len(listItems) != 1 {
		t.Fatalf("items = %d", len(listItems))
	}

	resp, payload = requestJSON(t, http.MethodGet, fmt.Sprintf("%s/%d", base, deviceID), nil)
	if resp.StatusCode != http.StatusOK || payload["type"].(map[string]any)["slug"] != "light" {
		t.Fatalf("GET detalle = %d %+v", resp.StatusCode, payload)
	}
	if len(payload["attributes"].([]any)) != 1 || len(payload["capabilities"].([]any)) != 1 {
		t.Fatalf("hijos del detalle = %+v", payload)
	}

	update := deviceBody(t, database)
	update["name"] = "Luz Sala Renombrada"
	update["attributes"] = []map[string]any{{"label": "Capacidad", "value": "1.5", "unit": "L"}}
	resp, payload = requestJSON(t, http.MethodPut, fmt.Sprintf("%s/%d", base, deviceID), update)
	if resp.StatusCode != http.StatusOK || payload["name"] != "Luz Sala Renombrada" {
		t.Fatalf("PUT = %d %+v", resp.StatusCode, payload)
	}
	if len(payload["attributes"].([]any)) != 1 {
		t.Fatalf("atributos tras PUT = %+v", payload["attributes"])
	}

	resp, payload = requestJSON(t, http.MethodPost, fmt.Sprintf("%s/%d/status", base, deviceID), map[string]any{"status": StatusArchived})
	if resp.StatusCode != http.StatusOK || payload["status"] != StatusArchived {
		t.Fatalf("archivar = %d %+v", resp.StatusCode, payload)
	}
	resp, payload = requestJSON(t, http.MethodPost, fmt.Sprintf("%s/%d/status", base, deviceID), map[string]any{"status": StatusActive})
	if resp.StatusCode != http.StatusOK || payload["status"] != StatusActive {
		t.Fatalf("restaurar = %d %+v", resp.StatusCode, payload)
	}

	resp, _ = requestJSON(t, http.MethodGet, fmt.Sprintf("%s/api/homes/%d/devices/%d", server.URL, otherHomeID, deviceID), nil)
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("dispositivo de otra vivienda = %d", resp.StatusCode)
	}

	resp, _ = requestJSON(t, http.MethodDelete, fmt.Sprintf("%s/%d", base, deviceID), nil)
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("DELETE = %d", resp.StatusCode)
	}
	resp, _ = requestJSON(t, http.MethodGet, fmt.Sprintf("%s/%d", base, deviceID), nil)
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("GET tras DELETE = %d", resp.StatusCode)
	}
}

func TestDeviceEndpointsErrors(t *testing.T) {
	server, database, homeID, _ := newTestServer(t)
	base := fmt.Sprintf("%s/api/homes/%d/devices", server.URL, homeID)

	resp, payload := requestJSON(t, http.MethodGet, fmt.Sprintf("%s/api/homes/9999/devices", server.URL), nil)
	if resp.StatusCode != http.StatusNotFound || payload["error"] != "home_not_found" {
		t.Fatalf("vivienda inexistente = %d %+v", resp.StatusCode, payload)
	}

	resp, payload = requestJSON(t, http.MethodPost, base, map[string]any{"name": "Luz Sala Demo"})
	if resp.StatusCode != http.StatusBadRequest || payload["error"] != "invalid_type" {
		t.Fatalf("tipo faltante = %d %+v", resp.StatusCode, payload)
	}

	invalidYear := deviceBody(t, database)
	invalidYear["year"] = 1800
	resp, payload = requestJSON(t, http.MethodPost, base, invalidYear)
	if resp.StatusCode != http.StatusBadRequest || payload["error"] != "invalid_year" {
		t.Fatalf("año inválido = %d %+v", resp.StatusCode, payload)
	}

	tooMany := deviceBody(t, database)
	attributes := make([]map[string]any, 0, MaxAttributes+1)
	for i := 0; i <= MaxAttributes; i++ {
		attributes = append(attributes, map[string]any{"label": "Dato", "value": "1", "unit": "u"})
	}
	tooMany["attributes"] = attributes
	resp, payload = requestJSON(t, http.MethodPost, base, tooMany)
	if resp.StatusCode != http.StatusBadRequest || payload["error"] != "too_many_attributes" {
		t.Fatalf("demasiados atributos = %d %+v", resp.StatusCode, payload)
	}

	resp, _ = requestJSON(t, http.MethodPost, base, deviceBody(t, database))
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("alta base = %d", resp.StatusCode)
	}
	resp, payload = requestJSON(t, http.MethodPost, base, deviceBody(t, database))
	if resp.StatusCode != http.StatusConflict || payload["error"] != "device_name_taken" {
		t.Fatalf("nombre duplicado = %d %+v", resp.StatusCode, payload)
	}

	resp, payload = requestJSON(t, http.MethodPost, fmt.Sprintf("%s/9999/status", base), map[string]any{"status": StatusActive})
	if resp.StatusCode != http.StatusNotFound || payload["error"] != "device_not_found" {
		t.Fatalf("status de inexistente = %d %+v", resp.StatusCode, payload)
	}
}

func TestDeviceRoutesRequireAuth(t *testing.T) {
	database, err := sql.Open("sqlite", "file:"+filepath.Join(t.TempDir(), "devices-auth.db"))
	if err != nil {
		t.Fatalf("abrir db: %v", err)
	}
	t.Cleanup(func() { _ = database.Close() })
	migrationsDir, err := filepath.Abs("../../../../migrations")
	if err != nil {
		t.Fatalf("ruta de migraciones: %v", err)
	}
	if err := db.Migrate(database, migrationsDir); err != nil {
		t.Fatalf("migrar: %v", err)
	}

	module := New(database)
	mux := http.NewServeMux()
	module.RegisterRoutes(mux, func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusUnauthorized)
		})
	})
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)

	resp, err := http.Get(server.URL + "/api/device-types")
	if err != nil {
		t.Fatalf("GET: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("sin auth = %d", resp.StatusCode)
	}
}
