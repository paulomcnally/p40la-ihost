package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/paulomcnally/p40la-ihost/internal/db"
	"github.com/paulomcnally/p40la-ihost/internal/models"
	"github.com/paulomcnally/p40la-ihost/internal/services"
	"github.com/paulomcnally/p40la-ihost/internal/storage"
)

func newAutoRentalHandlers(t *testing.T) *AutoRentalHandlers {
	t.Helper()
	database, err := db.OpenDB(":memory:", "../../migrations")
	if err != nil {
		t.Fatalf("abrir db de prueba: %v", err)
	}
	t.Cleanup(func() { database.Close() })
	if _, err := database.Exec("INSERT INTO autos (year, model, brand, color, placa) VALUES (2024, 'Hilux Demo', 'Toyota Demo', 'white', 'DEMO-001')"); err != nil {
		t.Fatal(err)
	}
	return NewAutoRentalHandlers(services.NewAutoRentalService(
		storage.NewAutoRentalStorage(database),
		storage.NewAutoStorage(database),
		storage.NewCurrencyStorage(database),
	))
}

func TestAutoRentalHandlersCRUDAndSummary(t *testing.T) {
	h := newAutoRentalHandlers(t)

	body := `{"start_date":"2026-01-30","end_date":"2026-02-02","daily_amount":100,"currency_id":1,"status":"paid","tenant":"Cliente Demo"}`
	req := httptest.NewRequest(http.MethodPost, "/api/autos/1/rentals", bytes.NewBufferString(body))
	req.SetPathValue("id", "1")
	rr := httptest.NewRecorder()
	h.CreateAutoRental(rr, req)
	if rr.Code != http.StatusCreated {
		t.Fatalf("create = %d %s", rr.Code, rr.Body.String())
	}
	var rental models.AutoRental
	if err := json.Unmarshal(rr.Body.Bytes(), &rental); err != nil {
		t.Fatal(err)
	}
	if rental.Days != 4 || rental.Total != 400 {
		t.Fatalf("rental = %+v", rental)
	}

	req = httptest.NewRequest(http.MethodGet, "/api/autos/1/rentals", nil)
	req.SetPathValue("id", "1")
	rr = httptest.NewRecorder()
	h.ListAutoRentals(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("list = %d %s", rr.Code, rr.Body.String())
	}

	req = httptest.NewRequest(http.MethodGet, "/api/autos/finance/summary?year=2026&month=1", nil)
	rr = httptest.NewRecorder()
	h.AutoFinanceSummary(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("summary = %d %s", rr.Code, rr.Body.String())
	}
	var summary models.AutoFinanceSummary
	if err := json.Unmarshal(rr.Body.Bytes(), &summary); err != nil {
		t.Fatal(err)
	}
	if len(summary.Autos) != 1 || !autoFinanceHas(summary.Autos[0].Income, "NIO", 200) {
		t.Fatalf("summary = %+v", summary)
	}

	update := `{"start_date":"2026-01-30","end_date":"2026-02-02","daily_amount":150,"currency_id":1,"status":"paid"}`
	req = httptest.NewRequest(http.MethodPut, "/api/autos/1/rentals/1", bytes.NewBufferString(update))
	req.SetPathValue("id", "1")
	req.SetPathValue("rental_id", "1")
	rr = httptest.NewRecorder()
	h.UpdateAutoRental(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("update = %d %s", rr.Code, rr.Body.String())
	}
	var updated models.AutoRental
	if err := json.Unmarshal(rr.Body.Bytes(), &updated); err != nil {
		t.Fatal(err)
	}
	if updated.Total != 600 {
		t.Fatalf("total actualizado = %v, quiero 600", updated.Total)
	}

	req = httptest.NewRequest(http.MethodDelete, "/api/autos/1/rentals/1", nil)
	req.SetPathValue("id", "1")
	req.SetPathValue("rental_id", "1")
	rr = httptest.NewRecorder()
	h.DeleteAutoRental(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("delete = %d %s", rr.Code, rr.Body.String())
	}
}

func TestAutoRentalHandlerRejectsInvalidRange(t *testing.T) {
	h := newAutoRentalHandlers(t)
	body := `{"start_date":"2026-02-05","end_date":"2026-02-01","daily_amount":100,"currency_id":1}`
	req := httptest.NewRequest(http.MethodPost, "/api/autos/1/rentals", bytes.NewBufferString(body))
	req.SetPathValue("id", "1")
	rr := httptest.NewRecorder()
	h.CreateAutoRental(rr, req)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, quiero 400", rr.Code)
	}
}

func autoFinanceHas(items []models.AutoFinanceMoney, currency string, amount float64) bool {
	for _, item := range items {
		if item.Currency == currency && item.Amount == amount {
			return true
		}
	}
	return false
}
