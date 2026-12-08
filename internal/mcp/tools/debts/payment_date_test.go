package debts

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/paulomcnally/p40la-ihost/internal/mcp/api"
	"github.com/paulomcnally/p40la-ihost/internal/mcp/config"
	"github.com/paulomcnally/p40la-ihost/internal/mcp/tools/toolkitest"
)

func newPaidAtSession(t *testing.T, fake *toolkitest.Fake, cfg config.Config) *mcp.ClientSession {
	t.Helper()
	if cfg.Location == nil {
		cfg.Location = time.UTC
	}
	toolset := New(fake, cfg)
	toolset.now = func() time.Time { return payTestNow }
	return toolkitest.NewServer(t, toolset.Register)
}

func paidAtFake() *toolkitest.Fake {
	return &toolkitest.Fake{
		Responses: map[string]toolkitest.Response{
			"/api/debts/4/bills": {Body: []map[string]any{paidBill()}},
		},
	}
}

func TestDebtBillsPaymentDateAnnotations(t *testing.T) {
	session := newPaidAtSession(t, &toolkitest.Fake{}, config.Config{})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	tools, err := session.ListTools(ctx, nil)
	if err != nil {
		t.Fatalf("tools/list: %v", err)
	}
	var tool *mcp.Tool
	for _, candidate := range tools.Tools {
		if candidate.Name == "debt_bills_payment_date_update" {
			tool = candidate
		}
	}
	if tool == nil {
		t.Fatal("falta debt_bills_payment_date_update")
	}
	annotations := tool.Annotations
	if annotations == nil {
		t.Fatal("la tool no declara anotaciones")
	}
	if annotations.ReadOnlyHint {
		t.Fatal("readOnlyHint debe ser false")
	}
	if annotations.DestructiveHint == nil || !*annotations.DestructiveHint {
		t.Fatal("destructiveHint debe ser true")
	}
	if !annotations.IdempotentHint {
		t.Fatal("idempotentHint debe ser true")
	}
	if annotations.OpenWorldHint == nil || *annotations.OpenWorldHint {
		t.Fatal("openWorldHint debe ser false")
	}
	if !strings.Contains(tool.Description, "NO registra un pago") ||
		!strings.Contains(tool.Description, "debt_bills_pay") ||
		!strings.Contains(tool.Description, "carga masiva") {
		t.Fatalf("descripción sin la desambiguación esperada: %s", tool.Description)
	}
}

func TestDebtBillsPaymentDateDefaultsToDryRun(t *testing.T) {
	fake := paidAtFake()
	session := newPaidAtSession(t, fake, config.Config{})

	out := decodeOutput(t, toolkitest.Call(t, session, "debt_bills_payment_date_update", map[string]any{
		"debt_id": 4, "bill_id": 10, "paid_at": "2026-10-31",
	}))
	if out["dry_run"] != true || out["updated"] != false || out["unchanged"] != false {
		t.Fatalf("vista previa inesperada: %+v", out)
	}
	if out["status"] != "paid" || out["debt_id"] != float64(4) || out["bill_id"] != float64(10) {
		t.Fatalf("contexto inesperado: %+v", out)
	}
	if out["previous_paid_at"] != "2026-11-20" || out["paid_at"] != "2026-10-31" {
		t.Fatalf("fechas inesperadas: %+v", out)
	}
	if out["had_paid_at"] != true {
		t.Fatalf("had_paid_at = %v", out["had_paid_at"])
	}
	if out["days_vs_due"] != float64(-15) {
		t.Fatalf("days_vs_due = %v, quiero -15", out["days_vs_due"])
	}
	if message, _ := out["message"].(string); !strings.Contains(message, "Vista previa") {
		t.Fatalf("message inesperado: %v", out["message"])
	}
	if len(fake.PaidAtCalls) != 0 {
		t.Fatalf("la vista previa escribió: %v", fake.PaidAtCalls)
	}
}

func TestDebtBillsPaymentDateWithoutDebtContext(t *testing.T) {
	fake := &toolkitest.Fake{}
	session := newPaidAtSession(t, fake, config.Config{})

	out := decodeOutput(t, toolkitest.Call(t, session, "debt_bills_payment_date_update", map[string]any{
		"bill_id": 10, "paid_at": "2026-10-31",
	}))
	if out["dry_run"] != true || out["updated"] != false {
		t.Fatalf("vista previa inesperada: %+v", out)
	}
	message, _ := out["message"].(string)
	if !strings.Contains(message, "debt_id") {
		t.Fatalf("message sin aviso de contexto: %v", out["message"])
	}
}

func TestDebtBillsPaymentDateValidation(t *testing.T) {
	tests := []struct {
		name string
		args map[string]any
		code string
	}{
		{"sin bill_id", map[string]any{"paid_at": "2026-10-31"}, "invalid_request"},
		{"bill_id inválido", map[string]any{"bill_id": 0, "paid_at": "2026-10-31"}, "invalid_request"},
		{"sin paid_at", map[string]any{"bill_id": 10}, "invalid_request"},
		{"formato", map[string]any{"bill_id": 10, "paid_at": "31/10/2026"}, "invalid_paid_at"},
		{"futura", map[string]any{"bill_id": 10, "paid_at": "2026-11-21"}, "invalid_paid_at"},
		{"expected inválido", map[string]any{"bill_id": 10, "paid_at": "2026-10-31", "expected_paid_at": "x"}, "invalid_paid_at"},
		{"expected distinto", map[string]any{"debt_id": 4, "bill_id": 10, "paid_at": "2026-10-31", "expected_paid_at": "2026-11-19"}, "paid_at_conflict"},
		{"cuota ajena", map[string]any{"debt_id": 4, "bill_id": 99, "paid_at": "2026-10-31"}, "invalid_bill"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			session := newPaidAtSession(t, paidAtFake(), config.Config{})
			raw := toolkitest.Call(t, session, "debt_bills_payment_date_update", tc.args)
			if !strings.Contains(raw, tc.code) {
				t.Fatalf("respuesta = %s, quiero %s", raw, tc.code)
			}
		})
	}
}

func TestDebtBillsPaymentDateRejectsUnpaidBill(t *testing.T) {
	bill := paidBill()
	bill["status"] = "pending"
	bill["paid_at"] = nil
	fake := &toolkitest.Fake{Responses: map[string]toolkitest.Response{
		"/api/debts/4/bills": {Body: []map[string]any{bill}},
	}}
	session := newPaidAtSession(t, fake, config.Config{})

	raw := toolkitest.Call(t, session, "debt_bills_payment_date_update", map[string]any{
		"debt_id": 4, "bill_id": 10, "paid_at": "2026-10-31",
	})
	if !strings.Contains(raw, "bill_not_paid") {
		t.Fatalf("respuesta = %s", raw)
	}
}

func TestDebtBillsPaymentDateUnchanged(t *testing.T) {
	fake := paidAtFake()
	session := newPaidAtSession(t, fake, config.Config{})

	out := decodeOutput(t, toolkitest.Call(t, session, "debt_bills_payment_date_update", map[string]any{
		"debt_id": 4, "bill_id": 10, "paid_at": "2026-11-20",
	}))
	if out["unchanged"] != true || out["updated"] != false {
		t.Fatalf("esperaba unchanged: %+v", out)
	}
	if len(fake.PaidAtCalls) != 0 {
		t.Fatalf("unchanged escribió: %v", fake.PaidAtCalls)
	}
}

func TestDebtBillsPaymentDateWritesDisabled(t *testing.T) {
	fake := paidAtFake()
	session := newPaidAtSession(t, fake, config.Config{AllowWrites: false})

	raw := toolkitest.Call(t, session, "debt_bills_payment_date_update", map[string]any{
		"debt_id": 4, "bill_id": 10, "paid_at": "2026-10-31", "dry_run": false,
	})
	if !strings.Contains(raw, "writes_disabled") {
		t.Fatalf("respuesta = %s", raw)
	}
	if len(fake.PaidAtCalls) != 0 {
		t.Fatalf("escribió sin compuerta: %v", fake.PaidAtCalls)
	}
}

func TestDebtBillsPaymentDateWrites(t *testing.T) {
	fake := paidAtFake()
	updated := paidBill()
	updated["paid_at"] = "2026-10-31T00:00:00Z"
	fake.PaidAtResponses = map[int64]toolkitest.Response{10: {Body: updated}}
	session := newPaidAtSession(t, fake, config.Config{AllowWrites: true})

	out := decodeOutput(t, toolkitest.Call(t, session, "debt_bills_payment_date_update", map[string]any{
		"debt_id": 4, "bill_id": 10, "paid_at": "2026-10-31",
		"expected_paid_at": "2026-11-20", "dry_run": false,
	}))
	if out["updated"] != true || out["dry_run"] != false {
		t.Fatalf("escritura inesperada: %+v", out)
	}
	if out["previous_paid_at"] != "2026-11-20" || out["paid_at"] != "2026-10-31" {
		t.Fatalf("fechas inesperadas: %+v", out)
	}
	if len(fake.PaidAtCalls) != 1 || fake.PaidAtCalls[0] != 10 {
		t.Fatalf("llamadas = %v", fake.PaidAtCalls)
	}
	request := fake.PaidAtRequests[0]
	if request.PaidAt != "2026-10-31" || request.ExpectedPaidAt == nil || *request.ExpectedPaidAt != "2026-11-20" {
		t.Fatalf("request inesperado: %+v", request)
	}
}

func TestDebtBillsPaymentDateMapsAPIError(t *testing.T) {
	fake := paidAtFake()
	fake.PaidAtResponses = map[int64]toolkitest.Response{
		10: {Err: &api.APIError{Status: 404, Code: "not_found", Message: "la cuota no existe"}},
	}
	session := newPaidAtSession(t, fake, config.Config{AllowWrites: true})

	raw := toolkitest.Call(t, session, "debt_bills_payment_date_update", map[string]any{
		"debt_id": 4, "bill_id": 10, "paid_at": "2026-10-31", "dry_run": false,
	})
	if !strings.Contains(raw, "not_found") {
		t.Fatalf("respuesta = %s", raw)
	}
}
