package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/paulomcnally/p40la-ihost/internal/models"
	"github.com/paulomcnally/p40la-ihost/internal/services"
)

// setupDebtReferenceTest crea una deuda de dos cuotas con la primera pagada
// (demo-reference-001) y otra deuda pagada con demo-reference-009 (SPEC-178).
func setupDebtReferenceTest(t *testing.T) (*DebtHandlers, *services.DebtService, context.Context, int64) {
	t.Helper()
	handlers, svc, ctx := setupDebtDocumentHandlers(t)

	createPaidDebt := func(identifier, reference string) {
		debt, err := svc.Create(ctx, &models.Debt{
			InstitutionID:     1,
			Identifier:        identifier,
			Description:       "Deuda Demo",
			Total:             100,
			Principal:         100,
			CurrencyID:        1,
			InstallmentsTotal: 1,
			InstallmentAmount: 100,
			PaymentDay:        5,
			StartDate:         "2026-01-01",
			Status:            services.DebtStatusActive,
		})
		if err != nil {
			t.Fatalf("crear deuda %s: %v", identifier, err)
		}
		bills, err := svc.ListBills(ctx, debt.ID)
		if err != nil || len(bills) != 1 {
			t.Fatalf("ListBills %s: %d, err %v", identifier, len(bills), err)
		}
		if _, err := svc.PayBill(ctx, bills[0].ID, time.Date(2026, 2, 6, 0, 0, 0, 0, time.UTC), reference); err != nil {
			t.Fatalf("pagar cuota %s: %v", identifier, err)
		}
	}

	debt, err := svc.Create(ctx, &models.Debt{
		InstitutionID:     1,
		Identifier:        "D-DEMO-178",
		Description:       "Deuda Demo",
		Total:             200,
		Principal:         200,
		CurrencyID:        1,
		InstallmentsTotal: 2,
		InstallmentAmount: 100,
		PaymentDay:        5,
		StartDate:         "2026-01-01",
		Status:            services.DebtStatusActive,
	})
	if err != nil {
		t.Fatalf("crear deuda: %v", err)
	}
	bills, err := svc.ListBills(ctx, debt.ID)
	if err != nil || len(bills) != 2 {
		t.Fatalf("ListBills: %d, err %v", len(bills), err)
	}
	if _, err := svc.PayBill(ctx, bills[0].ID, time.Date(2026, 2, 6, 0, 0, 0, 0, time.UTC), "demo-reference-001"); err != nil {
		t.Fatalf("pagar primera cuota: %v", err)
	}

	createPaidDebt("D-DEMO-178-B", "demo-reference-009")

	return handlers, svc, ctx, bills[0].ID
}

func callPaymentReference(handler http.HandlerFunc, billID string, body string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(http.MethodPut, "/api/debt-bills/"+billID+"/payment-reference", strings.NewReader(body))
	request.SetPathValue("id", billID)
	recorder := httptest.NewRecorder()
	handler(recorder, request)
	return recorder
}

func TestUpdateDebtBillPaymentReferenceHandler(t *testing.T) {
	handlers, svc, ctx, billID := setupDebtReferenceTest(t)

	recorder := callPaymentReference(handlers.UpdateDebtBillPaymentReference, strconv.FormatInt(billID, 10),
		`{"payment_reference":"  demo-reference-002  ","expected_reference":"demo-reference-001"}`)
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, cuerpo %s", recorder.Code, recorder.Body.String())
	}

	var bill models.DebtBill
	if err := json.Unmarshal(recorder.Body.Bytes(), &bill); err != nil {
		t.Fatalf("decodificar respuesta: %v", err)
	}
	if bill.ID != billID || bill.PaymentReference != "demo-reference-002" {
		t.Fatalf("cuota inesperada: %+v", bill)
	}
	if bill.Status != "paid" || bill.PaidAt == nil {
		t.Fatalf("estado o fecha de pago alterados: %+v", bill)
	}
	if bill.Amount != 100 || bill.DueDate == "" {
		t.Fatalf("monto o vencimiento alterados: %+v", bill)
	}
	if !bill.HasReceipt && !bill.HasInvoice {
		// Los flags existen en la respuesta aunque no haya documentos.
		if !strings.Contains(recorder.Body.String(), "has_invoice") {
			t.Fatalf("respuesta sin has_invoice: %s", recorder.Body.String())
		}
	}

	stored, err := svc.ListBills(ctx, 1)
	if err != nil {
		t.Fatalf("ListBills: %v", err)
	}
	if stored[0].PaymentReference != "demo-reference-002" {
		t.Fatalf("referencia persistida = %q", stored[0].PaymentReference)
	}
}

func TestUpdateDebtBillPaymentReferenceHandlerErrors(t *testing.T) {
	handlers, _, _, billID := setupDebtReferenceTest(t)
	billIDText := strconv.FormatInt(billID, 10)

	cases := []struct {
		name   string
		id     string
		body   string
		status int
		code   string
	}{
		{"id inválido", "abc", `{"payment_reference":"demo-reference-002"}`, http.StatusBadRequest, "invalid_id"},
		{"json inválido", billIDText, `{`, http.StatusBadRequest, "invalid_request"},
		{"referencia vacía", billIDText, `{"payment_reference":"   "}`, http.StatusBadRequest, "invalid_reference"},
		{"referencia larga", billIDText, `{"payment_reference":"` + strings.Repeat("x", 256) + `"}`, http.StatusBadRequest, "invalid_reference"},
		{"cuota inexistente", "9999", `{"payment_reference":"demo-reference-002"}`, http.StatusNotFound, "not_found"},
		{"referencia duplicada", billIDText, `{"payment_reference":"demo-reference-009"}`, http.StatusConflict, "reference_in_use"},
		{"conflicto CAS", billIDText, `{"payment_reference":"demo-reference-002","expected_reference":"demo-reference-999"}`, http.StatusConflict, "reference_conflict"},
	}

	for _, tc := range cases {
		recorder := callPaymentReference(handlers.UpdateDebtBillPaymentReference, tc.id, tc.body)
		if recorder.Code != tc.status {
			t.Fatalf("%s: status = %d, quiero %d (%s)", tc.name, recorder.Code, tc.status, recorder.Body.String())
		}
		var payload map[string]any
		if err := json.Unmarshal(recorder.Body.Bytes(), &payload); err != nil {
			t.Fatalf("%s: decodificar error: %v", tc.name, err)
		}
		if payload["error"] != tc.code {
			t.Fatalf("%s: error = %v, quiero %s", tc.name, payload["error"], tc.code)
		}
	}
}

func TestUpdateDebtBillPaymentReferenceHandlerUnpaidBill(t *testing.T) {
	handlers, svc, ctx, _ := setupDebtReferenceTest(t)

	bills, err := svc.ListBills(ctx, 1)
	if err != nil || len(bills) != 2 {
		t.Fatalf("ListBills: %d, err %v", len(bills), err)
	}
	recorder := callPaymentReference(handlers.UpdateDebtBillPaymentReference, strconv.FormatInt(bills[1].ID, 10),
		`{"payment_reference":"demo-reference-002"}`)
	if recorder.Code != http.StatusConflict {
		t.Fatalf("status = %d, quiero 409 (%s)", recorder.Code, recorder.Body.String())
	}
	var payload map[string]any
	if err := json.Unmarshal(recorder.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decodificar error: %v", err)
	}
	if payload["error"] != "bill_not_paid" {
		t.Fatalf("error = %v, quiero bill_not_paid", payload["error"])
	}
}
