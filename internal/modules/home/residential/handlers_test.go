package residential

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/paulomcnally/p40la-ihost/internal/models"
)

func newTestHTTPServer(t *testing.T) (*httptest.Server, *Service, func(string, any) *http.Response) {
	t.Helper()
	service, _ := newTestService(t)
	mux := http.NewServeMux()
	(&Module{service: service}).RegisterRoutes(mux, func(next http.Handler) http.Handler { return next })
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	call := func(path string, payload any) *http.Response {
		t.Helper()
		body, err := json.Marshal(payload)
		if err != nil {
			t.Fatalf("json: %v", err)
		}
		resp, err := http.Post(server.URL+path, "application/json", bytes.NewReader(body))
		if err != nil {
			t.Fatalf("post %s: %v", path, err)
		}
		return resp
	}
	return server, service, call
}

func decodeBody[T any](t *testing.T, resp *http.Response) T {
	t.Helper()
	defer resp.Body.Close()
	var out T
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decodificar respuesta: %v", err)
	}
	return out
}

func TestHandlersCreateResidentialAndDuplicate(t *testing.T) {
	_, _, call := newTestHTTPServer(t)

	resp := call("/api/residentials", map[string]any{"name": "Residencial Demo", "address": "Calle Demo 100"})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("crear residencial: status %d", resp.StatusCode)
	}
	created := decodeBody[models.Residential](t, resp)
	if created.ID == 0 || created.Name != "Residencial Demo" {
		t.Fatalf("residencial inesperado: %+v", created)
	}

	dup := call("/api/residentials", map[string]any{"name": "residencial demo"})
	defer dup.Body.Close()
	if dup.StatusCode != http.StatusConflict {
		t.Fatalf("duplicado: status %d, esperaba 409", dup.StatusCode)
	}
	var errBody map[string]string
	_ = json.NewDecoder(dup.Body).Decode(&errBody)
	if errBody["error"] != "residential_exists" {
		t.Fatalf("código de error inesperado: %v", errBody)
	}
}

func TestHandlersExpenseValidation(t *testing.T) {
	_, service, call := newTestHTTPServer(t)
	ctxResp := call("/api/residentials", map[string]any{"name": "Residencial Demo"})
	residential := decodeBody[models.Residential](t, ctxResp)

	invalid := call("/api/residential-expenses", map[string]any{
		"residential_id": residential.ID,
		"concept":        "Gasto demo",
		"amount":         100,
		"currency_id":    1,
		"expense_date":   "15/11/2026",
	})
	defer invalid.Body.Close()
	if invalid.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("fecha inválida: status %d, esperaba 422", invalid.StatusCode)
	}
	var errBody map[string]string
	_ = json.NewDecoder(invalid.Body).Decode(&errBody)
	if errBody["error"] != "residential_expense_invalid" {
		t.Fatalf("código de error inesperado: %v", errBody)
	}

	if err := service.Delete(context.Background(), residential.ID); err != nil {
		t.Fatalf("borrar residencial sin datos: %v", err)
	}
}
