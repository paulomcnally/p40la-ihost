package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/paulomcnally/p40la-ihost/internal/models"
)

func callPaidAt(handler http.HandlerFunc, billID string, body string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(http.MethodPut, "/api/debt-bills/"+billID+"/paid-at", strings.NewReader(body))
	request.SetPathValue("id", billID)
	recorder := httptest.NewRecorder()
	handler(recorder, request)
	return recorder
}

func TestUpdateDebtBillPaidAtHandler(t *testing.T) {
	handlers, svc, ctx, billID := setupDebtReferenceTest(t)

	recorder := callPaidAt(handlers.UpdateDebtBillPaidAt, strconv.FormatInt(billID, 10),
		`{"paid_at":"2026-02-10","expected_paid_at":"2026-02-06"}`)
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, body %s", recorder.Code, recorder.Body.String())
	}

	var bill models.DebtBill
	if err := json.Unmarshal(recorder.Body.Bytes(), &bill); err != nil {
		t.Fatalf("decodificar respuesta: %v", err)
	}
	if bill.PaidAt == nil || bill.PaidAt.Format("2006-01-02") != "2026-02-10" {
		t.Fatalf("paid_at inesperado: %+v", bill.PaidAt)
	}
	if bill.Status != "paid" || bill.PaymentReference != "demo-reference-001" || bill.Amount != 100 {
		t.Fatalf("estado, referencia o monto cambiaron: %+v", bill)
	}

	bills, err := svc.ListBills(ctx, 1)
	if err != nil || len(bills) == 0 {
		t.Fatalf("ListBills: %v", err)
	}
	if got := bills[0].PaidAt.Format("2006-01-02"); got != "2026-02-10" {
		t.Fatalf("persistencia: paid_at = %q", got)
	}
}

func TestUpdateDebtBillPaidAtHandlerErrors(t *testing.T) {
	handlers, _, _, billID := setupDebtReferenceTest(t)
	id := strconv.FormatInt(billID, 10)

	tests := []struct {
		name string
		id   string
		body string
		code int
		err  string
	}{
		{"id inválido", "0", `{"paid_at":"2026-02-10"}`, http.StatusBadRequest, "invalid_id"},
		{"json inválido", id, `{`, http.StatusBadRequest, "invalid_request"},
		{"formato inválido", id, `{"paid_at":"10/02/2026"}`, http.StatusBadRequest, "invalid_paid_at"},
		{"fecha ausente", id, `{}`, http.StatusBadRequest, "invalid_paid_at"},
		{"fecha futura", id, `{"paid_at":"2099-01-01"}`, http.StatusBadRequest, "invalid_paid_at"},
		{"expected inválido", id, `{"paid_at":"2026-02-10","expected_paid_at":"x"}`, http.StatusBadRequest, "invalid_paid_at"},
		{"conflicto", id, `{"paid_at":"2026-02-10","expected_paid_at":"2026-02-07"}`, http.StatusConflict, "paid_at_conflict"},
		{"inexistente", "999", `{"paid_at":"2026-02-10"}`, http.StatusNotFound, "not_found"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			recorder := callPaidAt(handlers.UpdateDebtBillPaidAt, tc.id, tc.body)
			if recorder.Code != tc.code {
				t.Fatalf("status = %d, quiero %d (%s)", recorder.Code, tc.code, recorder.Body.String())
			}
			var payload map[string]any
			if err := json.Unmarshal(recorder.Body.Bytes(), &payload); err != nil {
				t.Fatalf("decodificar error: %v", err)
			}
			if payload["error"] != tc.err {
				t.Fatalf("error = %v, quiero %s", payload["error"], tc.err)
			}
		})
	}
}

func TestUpdateDebtBillPaidAtHandlerUnpaidBill(t *testing.T) {
	handlers, svc, ctx, _ := setupDebtReferenceTest(t)

	bills, err := svc.ListBills(ctx, 1)
	if err != nil || len(bills) != 2 {
		t.Fatalf("ListBills: %d, err %v", len(bills), err)
	}
	recorder := callPaidAt(handlers.UpdateDebtBillPaidAt, strconv.FormatInt(bills[1].ID, 10),
		`{"paid_at":"2026-02-10"}`)
	if recorder.Code != http.StatusConflict {
		t.Fatalf("status = %d, quiero 409 (%s)", recorder.Code, recorder.Body.String())
	}
	var payload map[string]any
	if err := json.Unmarshal(recorder.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decodificar error: %v", err)
	}
	if payload["error"] != "bill_not_paid" {
		t.Fatalf("error = %v", payload["error"])
	}
}
