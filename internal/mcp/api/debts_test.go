package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestClientPayDebtBill(t *testing.T) {
	var (
		method string
		source string
		body   DebtBillPayRequest
	)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/debt-bills/10/pay" {
			t.Errorf("ruta = %s", r.URL.Path)
		}
		method = r.Method
		source = r.Header.Get(sourceHeader)
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		writeJSON(w, DebtBillPayResult{
			ID:                10,
			DebtID:            4,
			DebtDescription:   "Deuda Demo",
			InstitutionName:   "Banco Demo",
			CurrencyCode:      "NIO",
			DebtStatus:        "active",
			InstallmentNumber: 1,
			DueDate:           "2026-11-15",
			Amount:            1000,
			Status:            "paid",
			PaymentReference:  "demo-reference-001",
		})
	}))
	defer server.Close()

	client := newTestClient(t, server.URL)
	result, err := client.PayDebtBill(context.Background(), 10, DebtBillPayRequest{
		PaidAt:           "2026-11-20",
		PaymentReference: "demo-reference-001",
	})
	if err != nil {
		t.Fatalf("PayDebtBill: %v", err)
	}
	if method != http.MethodPut {
		t.Fatalf("método = %s, quiero PUT", method)
	}
	if source != sourceMCP {
		t.Fatalf("header %s = %q, quiero %q", sourceHeader, source, sourceMCP)
	}
	if body.PaidAt != "2026-11-20" || body.PaymentReference != "demo-reference-001" {
		t.Fatalf("body inesperado: %+v", body)
	}
	if result.ID != 10 || result.DebtID != 4 || result.Status != "paid" ||
		result.DebtDescription != "Deuda Demo" || result.CurrencyCode != "NIO" ||
		result.InstallmentNumber != 1 || result.Amount != 1000 {
		t.Fatalf("resultado inesperado: %+v", result)
	}
}

func TestClientPayDebtBillMapsAlreadyPaid(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"error":"already_paid","message":"la cuota ya está pagada"}`))
	}))
	defer server.Close()

	client := newTestClient(t, server.URL)
	_, err := client.PayDebtBill(context.Background(), 10, DebtBillPayRequest{PaidAt: "2026-11-20"})
	apiErr, ok := err.(*APIError)
	if !ok {
		t.Fatalf("error = %T %v, quiero *APIError", err, err)
	}
	if apiErr.Status != http.StatusBadRequest || apiErr.Code != "already_paid" {
		t.Fatalf("error inesperado: %+v", apiErr)
	}
}
