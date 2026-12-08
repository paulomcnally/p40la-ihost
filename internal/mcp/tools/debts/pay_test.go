package debts

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/paulomcnally/p40la-ihost/internal/mcp/api"
	"github.com/paulomcnally/p40la-ihost/internal/mcp/config"
	"github.com/paulomcnally/p40la-ihost/internal/mcp/tools/toolkitest"
)

var payTestNow = time.Date(2026, 11, 20, 9, 0, 0, 0, time.UTC)

func pendingBill() map[string]any {
	return map[string]any{
		"id":                 10,
		"debt_id":            4,
		"debt_description":   "Deuda Demo",
		"institution_name":   "Banco Demo",
		"currency_code":      "NIO",
		"debt_status":        "active",
		"installment_number": 1,
		"due_date":           "2026-11-15",
		"amount":             1000.0,
		"status":             "pending",
	}
}

func newPaySession(t *testing.T, fake *toolkitest.Fake, cfg config.Config) *mcp.ClientSession {
	t.Helper()
	if cfg.Location == nil {
		cfg.Location = time.UTC
	}
	toolset := New(fake, cfg)
	toolset.now = func() time.Time { return payTestNow }
	return toolkitest.NewServer(t, toolset.Register)
}

func decodeOutput(t *testing.T, raw string) map[string]any {
	t.Helper()
	var out map[string]any
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		t.Fatalf("decodificar salida %q: %v", raw, err)
	}
	return out
}

func TestDebtBillsPayDefaultsToDryRun(t *testing.T) {
	fake := &toolkitest.Fake{
		Responses: map[string]toolkitest.Response{
			"/api/debts/4/bills": {Body: []map[string]any{pendingBill()}},
		},
	}
	session := newPaySession(t, fake, config.Config{})

	names := toolkitest.ToolNames(t, session)
	if !names["debt_bills_pay"] {
		t.Fatal("falta debt_bills_pay")
	}

	out := decodeOutput(t, toolkitest.Call(t, session, "debt_bills_pay", map[string]any{
		"debt_id": 4, "bill_id": 10, "payment_reference": "  demo-reference-001  ",
	}))
	if out["dry_run"] != true || out["paid"] != false || out["status"] != "pending" {
		t.Fatalf("vista previa inesperada: %+v", out)
	}
	if out["debt_description"] != "Deuda Demo" || out["institution_name"] != "Banco Demo" ||
		out["currency_code"] != "NIO" || out["installment_number"] != float64(1) ||
		out["due_date"] != "2026-11-15" || out["amount"] != float64(1000) {
		t.Fatalf("campos de la vista previa inesperados: %+v", out)
	}
	if out["paid_at"] != "2026-11-20" {
		t.Fatalf("paid_at por defecto = %v, quiero 2026-11-20", out["paid_at"])
	}
	if out["payment_reference"] != "demo-reference-001" {
		t.Fatalf("referencia no recortada: %v", out["payment_reference"])
	}
	if len(fake.PayCalls) != 0 {
		t.Fatalf("dry_run escribió: %v", fake.PayCalls)
	}
}

func TestDebtBillsPayExecutesWhenEnabled(t *testing.T) {
	fake := &toolkitest.Fake{
		Responses: map[string]toolkitest.Response{
			"/api/debts/4/bills": {Body: []map[string]any{pendingBill()}},
		},
		PayResponses: map[int64]toolkitest.Response{
			10: {Body: map[string]any{
				"id": 10, "debt_id": 4, "debt_description": "Deuda Demo",
				"institution_name": "Banco Demo", "currency_code": "NIO", "debt_status": "active",
				"installment_number": 1, "due_date": "2026-11-15", "amount": 1000.0,
				"status": "paid", "paid_at": "2026-11-20T14:30:00Z",
				"payment_reference": "demo-reference-001",
			}},
		},
	}
	session := newPaySession(t, fake, config.Config{AllowWrites: true})

	out := decodeOutput(t, toolkitest.Call(t, session, "debt_bills_pay", map[string]any{
		"debt_id": 4, "bill_id": 10, "dry_run": false, "payment_reference": "demo-reference-001",
	}))
	if out["dry_run"] != false || out["paid"] != true || out["status"] != "paid" {
		t.Fatalf("ejecución inesperada: %+v", out)
	}
	if out["paid_at"] != "2026-11-20T14:30:00Z" {
		t.Fatalf("paid_at = %v", out["paid_at"])
	}
	if out["debt_status"] != "active" {
		t.Fatalf("debt_status = %v", out["debt_status"])
	}
	if len(fake.PayCalls) != 1 || fake.PayCalls[0] != 10 {
		t.Fatalf("llamadas al pago = %v", fake.PayCalls)
	}
	if req := fake.PayRequests[0]; req.PaidAt != "2026-11-20" || req.PaymentReference != "demo-reference-001" {
		t.Fatalf("request de pago inesperado: %+v", req)
	}
}

func TestDebtBillsPayWritesDisabled(t *testing.T) {
	fake := &toolkitest.Fake{
		Responses: map[string]toolkitest.Response{
			"/api/debts/4/bills": {Body: []map[string]any{pendingBill()}},
		},
	}
	session := newPaySession(t, fake, config.Config{})
	out := decodeOutput(t, toolkitest.Call(t, session, "debt_bills_pay", map[string]any{
		"debt_id": 4, "bill_id": 10, "dry_run": false,
	}))
	if out["error"] != "writes_disabled" {
		t.Fatalf("esperaba writes_disabled: %+v", out)
	}
	if len(fake.PayCalls) != 0 {
		t.Fatalf("escribió con la compuerta apagada: %v", fake.PayCalls)
	}
}

func TestDebtBillsPayRejectsForeignBill(t *testing.T) {
	fake := &toolkitest.Fake{
		Responses: map[string]toolkitest.Response{
			"/api/debts/4/bills": {Body: []map[string]any{pendingBill()}},
		},
	}
	session := newPaySession(t, fake, config.Config{AllowWrites: true})
	out := decodeOutput(t, toolkitest.Call(t, session, "debt_bills_pay", map[string]any{
		"debt_id": 4, "bill_id": 99, "dry_run": false,
	}))
	if out["error"] != "invalid_bill" {
		t.Fatalf("esperaba invalid_bill: %+v", out)
	}
	if len(fake.PayCalls) != 0 {
		t.Fatalf("escribió una cuota ajena: %v", fake.PayCalls)
	}
}

func TestDebtBillsPayAlreadyPaid(t *testing.T) {
	paid := pendingBill()
	paid["status"] = "paid"
	paid["paid_at"] = "2026-11-14T18:00:00Z"
	paid["payment_reference"] = "demo-reference-001"

	fake := &toolkitest.Fake{Responses: map[string]toolkitest.Response{
		"/api/debts/4/bills": {Body: []map[string]any{paid}},
	}}
	session := newPaySession(t, fake, config.Config{AllowWrites: true})

	out := decodeOutput(t, toolkitest.Call(t, session, "debt_bills_pay", map[string]any{
		"debt_id": 4, "bill_id": 10, "dry_run": false,
	}))
	if out["status"] != "already_paid" || out["paid"] != false {
		t.Fatalf("esperaba already_paid no-error: %+v", out)
	}
	if out["paid_at"] != "2026-11-14T18:00:00Z" {
		t.Fatalf("paid_at existente = %v", out["paid_at"])
	}
	if len(fake.PayCalls) != 0 {
		t.Fatalf("volvió a escribir una cuota pagada: %v", fake.PayCalls)
	}
}

func TestDebtBillsPayRejectsFutureDate(t *testing.T) {
	fake := &toolkitest.Fake{Responses: map[string]toolkitest.Response{
		"/api/debts/4/bills": {Body: []map[string]any{pendingBill()}},
	}}
	session := newPaySession(t, fake, config.Config{AllowWrites: true})

	out := decodeOutput(t, toolkitest.Call(t, session, "debt_bills_pay", map[string]any{
		"debt_id": 4, "bill_id": 10, "paid_at": "2026-11-21", "dry_run": false,
	}))
	if out["error"] != "invalid_paid_at" {
		t.Fatalf("esperaba invalid_paid_at: %+v", out)
	}
	if hint, _ := out["hint"].(string); !strings.Contains(hint, "2026-11-20") {
		t.Fatalf("hint sin la fecha de hoy: %+v", out)
	}
	if len(fake.PayCalls) != 0 {
		t.Fatalf("escribió con fecha futura: %v", fake.PayCalls)
	}
}

func TestDebtBillsPayRejectsInvalidInput(t *testing.T) {
	fake := &toolkitest.Fake{Responses: map[string]toolkitest.Response{
		"/api/debts/4/bills": {Body: []map[string]any{pendingBill()}},
	}}
	session := newPaySession(t, fake, config.Config{AllowWrites: true})

	for _, args := range []map[string]any{
		{"bill_id": 10},
		{"debt_id": 0, "bill_id": 10},
		{"debt_id": 4, "bill_id": -1},
		{"debt_id": 4, "bill_id": 10, "payment_reference": strings.Repeat("x", 256)},
		{"debt_id": 4, "bill_id": 10, "paid_at": "20-11-2026"},
	} {
		out := decodeOutput(t, toolkitest.Call(t, session, "debt_bills_pay", args))
		if out["error"] != "invalid_request" && out["error"] != "invalid_paid_at" {
			t.Fatalf("esperaba error de validación para %v: %+v", args, out)
		}
	}
	if len(fake.PayCalls) != 0 {
		t.Fatalf("escribió con entrada inválida: %v", fake.PayCalls)
	}
}

// raceFake simula una carrera: la cuota cambia a pagada entre la lectura
// previa y el PUT.
type raceFake struct {
	reads      int
	readBodies [][]map[string]any
	payErr     error
}

func (f *raceFake) ReadJSON(_ context.Context, _ string, out any) error {
	index := f.reads
	if index >= len(f.readBodies) {
		index = len(f.readBodies) - 1
	}
	f.reads++
	encoded, err := json.Marshal(f.readBodies[index])
	if err != nil {
		return err
	}
	return json.Unmarshal(encoded, out)
}

func (f *raceFake) PayDebtBill(context.Context, int64, api.DebtBillPayRequest) (*api.DebtBillPayResult, error) {
	return nil, f.payErr
}

func (f *raceFake) UpdateDebtBillPaymentReference(context.Context, int64, api.DebtBillPaymentReferenceRequest) (*api.DebtBillPayResult, error) {
	return nil, fmt.Errorf("no usado en las pruebas de pago")
}

func (f *raceFake) UpdateDebtBillPaidAt(context.Context, int64, api.DebtBillPaidAtRequest) (*api.DebtBillPayResult, error) {
	return nil, fmt.Errorf("no usado en las pruebas de pago")
}

func TestDebtBillsPayRaceAlreadyPaidIsNotAnError(t *testing.T) {
	paid := pendingBill()
	paid["status"] = "paid"
	paid["paid_at"] = "2026-11-19T10:00:00Z"

	fake := &raceFake{
		readBodies: [][]map[string]any{{pendingBill()}, {paid}},
		payErr:     &api.APIError{Status: 400, Code: "already_paid", Message: "la cuota ya está pagada"},
	}
	toolset := New(fake, config.Config{AllowWrites: true, Location: time.UTC})
	toolset.now = func() time.Time { return payTestNow }
	session := toolkitest.NewServer(t, toolset.Register)

	out := decodeOutput(t, toolkitest.Call(t, session, "debt_bills_pay", map[string]any{
		"debt_id": 4, "bill_id": 10, "dry_run": false,
	}))
	if out["status"] != "already_paid" || out["paid"] != false {
		t.Fatalf("esperaba already_paid no-error: %+v", out)
	}
	if out["paid_at"] != "2026-11-19T10:00:00Z" {
		t.Fatalf("paid_at = %v", out["paid_at"])
	}
}
