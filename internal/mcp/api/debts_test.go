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

func TestClientUpdateDebtBillPaymentReference(t *testing.T) {
	var (
		method string
		source string
		body   DebtBillPaymentReferenceRequest
	)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/debt-bills/10/payment-reference" {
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
			InstallmentNumber: 1,
			DueDate:           "2026-11-15",
			Amount:            1000,
			Status:            "paid",
			PaymentReference:  "demo-reference-002",
		})
	}))
	defer server.Close()

	client := newTestClient(t, server.URL)
	expected := "demo-reference-001"
	result, err := client.UpdateDebtBillPaymentReference(context.Background(), 10, DebtBillPaymentReferenceRequest{
		PaymentReference:  "demo-reference-002",
		ExpectedReference: &expected,
	})
	if err != nil {
		t.Fatalf("UpdateDebtBillPaymentReference: %v", err)
	}
	if method != http.MethodPut {
		t.Fatalf("método = %s, quiero PUT", method)
	}
	if source != sourceMCP {
		t.Fatalf("header %s = %q, quiero %q", sourceHeader, source, sourceMCP)
	}
	if body.PaymentReference != "demo-reference-002" || body.ExpectedReference == nil ||
		*body.ExpectedReference != "demo-reference-001" {
		t.Fatalf("body inesperado: %+v", body)
	}
	if result.ID != 10 || result.DebtID != 4 || result.Status != "paid" ||
		result.PaymentReference != "demo-reference-002" || result.InstallmentNumber != 1 {
		t.Fatalf("resultado inesperado: %+v", result)
	}
}

func TestClientUpdateDebtBillPaymentReferenceOmitsExpected(t *testing.T) {
	var raw map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&raw); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		writeJSON(w, DebtBillPayResult{ID: 10, DebtID: 4, Status: "paid", PaymentReference: "demo-reference-002"})
	}))
	defer server.Close()

	client := newTestClient(t, server.URL)
	if _, err := client.UpdateDebtBillPaymentReference(context.Background(), 10, DebtBillPaymentReferenceRequest{
		PaymentReference: "demo-reference-002",
	}); err != nil {
		t.Fatalf("UpdateDebtBillPaymentReference: %v", err)
	}
	if _, ok := raw["expected_reference"]; ok {
		t.Fatalf("expected_reference no debería viajar: %+v", raw)
	}
}

func TestClientUpdateDebtBillPaymentReferenceMapsConflict(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusConflict)
		_, _ = w.Write([]byte(`{"error":"reference_conflict","message":"la referencia cambió"}`))
	}))
	defer server.Close()

	client := newTestClient(t, server.URL)
	_, err := client.UpdateDebtBillPaymentReference(context.Background(), 10, DebtBillPaymentReferenceRequest{
		PaymentReference: "demo-reference-002",
	})
	apiErr, ok := err.(*APIError)
	if !ok {
		t.Fatalf("error = %T %v, quiero *APIError", err, err)
	}
	if apiErr.Status != http.StatusConflict || apiErr.Code != "reference_conflict" {
		t.Fatalf("error inesperado: %+v", apiErr)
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

func TestClientUpdateDebtBillPaidAt(t *testing.T) {
	var (
		method string
		source string
		body   DebtBillPaidAtRequest
	)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/debt-bills/10/paid-at" {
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
			InstallmentNumber: 1,
			DueDate:           "2026-11-15",
			Amount:            1000,
			Status:            "paid",
			PaymentReference:  "demo-reference-001",
		})
	}))
	defer server.Close()

	client := newTestClient(t, server.URL)
	expected := "2026-11-20"
	result, err := client.UpdateDebtBillPaidAt(context.Background(), 10, DebtBillPaidAtRequest{
		PaidAt:         "2026-11-19",
		ExpectedPaidAt: &expected,
	})
	if err != nil {
		t.Fatalf("UpdateDebtBillPaidAt: %v", err)
	}
	if method != http.MethodPut {
		t.Fatalf("método = %s, quiero PUT", method)
	}
	if source != sourceMCP {
		t.Fatalf("header %s = %q, quiero %q", sourceHeader, source, sourceMCP)
	}
	if body.PaidAt != "2026-11-19" || body.ExpectedPaidAt == nil || *body.ExpectedPaidAt != expected {
		t.Fatalf("body inesperado: %+v", body)
	}
	if result.ID != 10 || result.DebtID != 4 || result.Status != "paid" {
		t.Fatalf("resultado inesperado: %+v", result)
	}
}

func TestClientUpdateDebtBillPaidAtOmitsExpected(t *testing.T) {
	var raw map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&raw); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		writeJSON(w, DebtBillPayResult{ID: 10, Status: "paid"})
	}))
	defer server.Close()

	client := newTestClient(t, server.URL)
	if _, err := client.UpdateDebtBillPaidAt(context.Background(), 10, DebtBillPaidAtRequest{PaidAt: "2026-11-19"}); err != nil {
		t.Fatalf("UpdateDebtBillPaidAt: %v", err)
	}
	if _, ok := raw["expected_paid_at"]; ok {
		t.Fatalf("expected_paid_at no debería viajar vacío: %v", raw)
	}
}
