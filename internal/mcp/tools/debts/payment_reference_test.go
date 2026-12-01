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

func paidBill() map[string]any {
	return map[string]any{
		"id":                 10,
		"debt_id":            4,
		"debt_description":   "Deuda Demo",
		"institution_name":   "Banco Demo",
		"currency_code":      "NIO",
		"debt_status":        "activa",
		"installment_number": 1,
		"due_date":           "2026-11-15",
		"amount":             1000.0,
		"status":             "paid",
		"paid_at":            "2026-11-20T14:30:00Z",
		"payment_reference":  "demo-reference-001",
	}
}

func referenceUpdateResponse() map[string]any {
	bill := paidBill()
	bill["payment_reference"] = "demo-reference-002"
	return bill
}

func newReferenceSession(t *testing.T, fake *toolkitest.Fake, cfg config.Config) *mcp.ClientSession {
	t.Helper()
	if cfg.Location == nil {
		cfg.Location = time.UTC
	}
	toolset := New(fake, cfg)
	toolset.now = func() time.Time { return payTestNow }
	return toolkitest.NewServer(t, toolset.Register)
}

func TestDebtBillsPaymentReferenceAnnotations(t *testing.T) {
	fake := &toolkitest.Fake{}
	session := newReferenceSession(t, fake, config.Config{})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	tools, err := session.ListTools(ctx, nil)
	if err != nil {
		t.Fatalf("tools/list: %v", err)
	}
	var tool *mcp.Tool
	for _, candidate := range tools.Tools {
		if candidate.Name == "debt_bills_payment_reference_update" {
			tool = candidate
		}
	}
	if tool == nil {
		t.Fatal("falta debt_bills_payment_reference_update")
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
		!strings.Contains(tool.Description, "bills_pay") {
		t.Fatalf("descripción sin la desambiguación esperada: %s", tool.Description)
	}
}

func TestDebtBillsPaymentReferenceDefaultsToDryRun(t *testing.T) {
	fake := &toolkitest.Fake{Responses: map[string]toolkitest.Response{
		"/api/debts/4/bills": {Body: []map[string]any{paidBill()}},
	}}
	session := newReferenceSession(t, fake, config.Config{})

	out := decodeOutput(t, toolkitest.Call(t, session, "debt_bills_payment_reference_update", map[string]any{
		"debt_id": 4, "bill_id": 10, "payment_reference": "  demo-reference-002  ",
	}))
	if out["dry_run"] != true || out["updated"] != false || out["unchanged"] != false {
		t.Fatalf("vista previa inesperada: %+v", out)
	}
	if out["status"] != "paid" || out["debt_id"] != float64(4) || out["bill_id"] != float64(10) {
		t.Fatalf("contexto inesperado: %+v", out)
	}
	if out["previous_reference"] != "demo-reference-001" || out["payment_reference"] != "demo-reference-002" {
		t.Fatalf("referencias inesperadas: %+v", out)
	}
	if out["had_reference"] != true {
		t.Fatalf("had_reference = %v", out["had_reference"])
	}
	if out["debt_description"] != "Deuda Demo" || out["institution_name"] != "Banco Demo" ||
		out["currency_code"] != "NIO" || out["installment_number"] != float64(1) ||
		out["due_date"] != "2026-11-15" || out["amount"] != float64(1000) ||
		out["paid_at"] != "2026-11-20T14:30:00Z" {
		t.Fatalf("contexto de la cuota inesperado: %+v", out)
	}
	if message, _ := out["message"].(string); !strings.Contains(message, "Vista previa") {
		t.Fatalf("message inesperado: %v", out["message"])
	}
	if len(fake.ReferenceCalls) != 0 {
		t.Fatalf("dry_run escribió: %v", fake.ReferenceCalls)
	}
}

func TestDebtBillsPaymentReferenceExecutesWhenEnabled(t *testing.T) {
	fake := &toolkitest.Fake{
		Responses: map[string]toolkitest.Response{
			"/api/debts/4/bills": {Body: []map[string]any{paidBill()}},
		},
		ReferenceResponses: map[int64]toolkitest.Response{
			10: {Body: referenceUpdateResponse()},
		},
	}
	session := newReferenceSession(t, fake, config.Config{AllowWrites: true})

	out := decodeOutput(t, toolkitest.Call(t, session, "debt_bills_payment_reference_update", map[string]any{
		"debt_id": 4, "bill_id": 10, "payment_reference": "demo-reference-002", "dry_run": false,
	}))
	if out["dry_run"] != false || out["updated"] != true || out["unchanged"] != false {
		t.Fatalf("ejecución inesperada: %+v", out)
	}
	if out["previous_reference"] != "demo-reference-001" || out["payment_reference"] != "demo-reference-002" {
		t.Fatalf("referencias inesperadas: %+v", out)
	}
	if out["paid_at"] != "2026-11-20T14:30:00Z" || out["status"] != "paid" {
		t.Fatalf("estado o fecha inesperados: %+v", out)
	}
	if len(fake.ReferenceCalls) != 1 || fake.ReferenceCalls[0] != 10 {
		t.Fatalf("llamadas al endpoint = %v", fake.ReferenceCalls)
	}
	request := fake.ReferenceRequests[0]
	if request.PaymentReference != "demo-reference-002" || request.ExpectedReference != nil {
		t.Fatalf("request inesperado: %+v", request)
	}
}

func TestDebtBillsPaymentReferenceSendsExpectedReference(t *testing.T) {
	fake := &toolkitest.Fake{
		Responses: map[string]toolkitest.Response{
			"/api/debts/4/bills": {Body: []map[string]any{paidBill()}},
		},
		ReferenceResponses: map[int64]toolkitest.Response{
			10: {Body: referenceUpdateResponse()},
		},
	}
	session := newReferenceSession(t, fake, config.Config{AllowWrites: true})

	out := decodeOutput(t, toolkitest.Call(t, session, "debt_bills_payment_reference_update", map[string]any{
		"debt_id": 4, "bill_id": 10, "payment_reference": "demo-reference-002",
		"expected_reference": "demo-reference-001", "dry_run": false,
	}))
	if out["updated"] != true {
		t.Fatalf("ejecución inesperada: %+v", out)
	}
	request := fake.ReferenceRequests[0]
	if request.ExpectedReference == nil || *request.ExpectedReference != "demo-reference-001" {
		t.Fatalf("expected_reference no enviado: %+v", request)
	}
}

func TestDebtBillsPaymentReferenceWritesDisabled(t *testing.T) {
	fake := &toolkitest.Fake{Responses: map[string]toolkitest.Response{
		"/api/debts/4/bills": {Body: []map[string]any{paidBill()}},
	}}
	session := newReferenceSession(t, fake, config.Config{})

	out := decodeOutput(t, toolkitest.Call(t, session, "debt_bills_payment_reference_update", map[string]any{
		"debt_id": 4, "bill_id": 10, "payment_reference": "demo-reference-002", "dry_run": false,
	}))
	if out["error"] != "writes_disabled" {
		t.Fatalf("esperaba writes_disabled: %+v", out)
	}
	if len(fake.ReferenceCalls) != 0 {
		t.Fatalf("escribió con la compuerta apagada: %v", fake.ReferenceCalls)
	}
}

func TestDebtBillsPaymentReferenceRejectsForeignBill(t *testing.T) {
	fake := &toolkitest.Fake{Responses: map[string]toolkitest.Response{
		"/api/debts/4/bills": {Body: []map[string]any{paidBill()}},
	}}
	session := newReferenceSession(t, fake, config.Config{AllowWrites: true})

	out := decodeOutput(t, toolkitest.Call(t, session, "debt_bills_payment_reference_update", map[string]any{
		"debt_id": 4, "bill_id": 99, "payment_reference": "demo-reference-002", "dry_run": false,
	}))
	if out["error"] != "invalid_bill" {
		t.Fatalf("esperaba invalid_bill: %+v", out)
	}
	if len(fake.ReferenceCalls) != 0 {
		t.Fatalf("escribió una cuota ajena: %v", fake.ReferenceCalls)
	}
}

func TestDebtBillsPaymentReferenceRejectsUnpaidBill(t *testing.T) {
	fake := &toolkitest.Fake{Responses: map[string]toolkitest.Response{
		"/api/debts/4/bills": {Body: []map[string]any{pendingBill()}},
	}}
	session := newReferenceSession(t, fake, config.Config{AllowWrites: true})

	out := decodeOutput(t, toolkitest.Call(t, session, "debt_bills_payment_reference_update", map[string]any{
		"debt_id": 4, "bill_id": 10, "payment_reference": "demo-reference-002", "dry_run": false,
	}))
	if out["error"] != "bill_not_paid" {
		t.Fatalf("esperaba bill_not_paid: %+v", out)
	}
	if hint, _ := out["hint"].(string); !strings.Contains(hint, "debt_bills_pay") {
		t.Fatalf("hint sin debt_bills_pay: %+v", out)
	}
	if len(fake.ReferenceCalls) != 0 {
		t.Fatalf("escribió una cuota pendiente: %v", fake.ReferenceCalls)
	}
}

func TestDebtBillsPaymentReferenceRejectsInvalidReference(t *testing.T) {
	fake := &toolkitest.Fake{Responses: map[string]toolkitest.Response{
		"/api/debts/4/bills": {Body: []map[string]any{paidBill()}},
	}}
	session := newReferenceSession(t, fake, config.Config{AllowWrites: true})

	for _, reference := range []string{
		"",
		"   ",
		strings.Repeat("x", 256),
		"demo\nreference",
		"demo\x00reference",
		"demo\u202Ereference",
		"demo\u2066reference",
	} {
		out := decodeOutput(t, toolkitest.Call(t, session, "debt_bills_payment_reference_update", map[string]any{
			"debt_id": 4, "bill_id": 10, "payment_reference": reference, "dry_run": false,
		}))
		if out["error"] != "invalid_reference" {
			t.Fatalf("referencia %q: esperaba invalid_reference: %+v", reference, out)
		}
	}
	if len(fake.ReferenceCalls) != 0 {
		t.Fatalf("escribió con referencia inválida: %v", fake.ReferenceCalls)
	}
}

func TestDebtBillsPaymentReferenceRejectsInvalidInput(t *testing.T) {
	fake := &toolkitest.Fake{Responses: map[string]toolkitest.Response{
		"/api/debts/4/bills": {Body: []map[string]any{paidBill()}},
	}}
	session := newReferenceSession(t, fake, config.Config{AllowWrites: true})

	for _, args := range []map[string]any{
		{"bill_id": 10, "payment_reference": "demo-reference-002"},
		{"debt_id": 0, "bill_id": 10, "payment_reference": "demo-reference-002"},
		{"debt_id": 4, "bill_id": -1, "payment_reference": "demo-reference-002"},
		{"debt_id": 4, "bill_id": 10},
	} {
		out := decodeOutput(t, toolkitest.Call(t, session, "debt_bills_payment_reference_update", args))
		if out["error"] != "invalid_request" {
			t.Fatalf("esperaba invalid_request para %v: %+v", args, out)
		}
	}
	if len(fake.ReferenceCalls) != 0 {
		t.Fatalf("escribió con entrada inválida: %v", fake.ReferenceCalls)
	}
}

func TestDebtBillsPaymentReferenceUnchanged(t *testing.T) {
	fake := &toolkitest.Fake{Responses: map[string]toolkitest.Response{
		"/api/debts/4/bills": {Body: []map[string]any{paidBill()}},
	}}
	session := newReferenceSession(t, fake, config.Config{AllowWrites: true})

	out := decodeOutput(t, toolkitest.Call(t, session, "debt_bills_payment_reference_update", map[string]any{
		"debt_id": 4, "bill_id": 10, "payment_reference": "demo-reference-001", "dry_run": false,
	}))
	if out["updated"] != false || out["unchanged"] != true {
		t.Fatalf("esperaba unchanged: %+v", out)
	}
	if out["payment_reference"] != "demo-reference-001" {
		t.Fatalf("referencia = %v", out["payment_reference"])
	}
	if len(fake.ReferenceCalls) != 0 {
		t.Fatalf("escribió sin cambios: %v", fake.ReferenceCalls)
	}
}

func TestDebtBillsPaymentReferenceConflictFromExpected(t *testing.T) {
	fake := &toolkitest.Fake{Responses: map[string]toolkitest.Response{
		"/api/debts/4/bills": {Body: []map[string]any{paidBill()}},
	}}
	session := newReferenceSession(t, fake, config.Config{AllowWrites: true})

	out := decodeOutput(t, toolkitest.Call(t, session, "debt_bills_payment_reference_update", map[string]any{
		"debt_id": 4, "bill_id": 10, "payment_reference": "demo-reference-002",
		"expected_reference": "demo-reference-999", "dry_run": false,
	}))
	if out["error"] != "reference_conflict" {
		t.Fatalf("esperaba reference_conflict: %+v", out)
	}
	if hint, _ := out["hint"].(string); strings.Contains(hint, "demo-reference") {
		t.Fatalf("el hint expone la referencia: %q", hint)
	}
	if len(fake.ReferenceCalls) != 0 {
		t.Fatalf("escribió con conflicto: %v", fake.ReferenceCalls)
	}
}

func TestDebtBillsPaymentReferenceMapsAPIErrors(t *testing.T) {
	cases := []struct {
		code string
		want string
	}{
		{"reference_in_use", "reference_in_use"},
		{"reference_conflict", "reference_conflict"},
		{"bill_not_paid", "bill_not_paid"},
		{"not_found", "not_found"},
		{"invalid_reference", "invalid_reference"},
	}
	for _, tc := range cases {
		fake := &toolkitest.Fake{
			Responses: map[string]toolkitest.Response{
				"/api/debts/4/bills": {Body: []map[string]any{paidBill()}},
			},
			ReferenceResponses: map[int64]toolkitest.Response{
				10: {Err: &api.APIError{Status: 409, Code: tc.code, Message: "error del backend"}},
			},
		}
		session := newReferenceSession(t, fake, config.Config{AllowWrites: true})
		out := decodeOutput(t, toolkitest.Call(t, session, "debt_bills_payment_reference_update", map[string]any{
			"debt_id": 4, "bill_id": 10, "payment_reference": "demo-reference-002", "dry_run": false,
		}))
		if out["error"] != tc.want {
			t.Fatalf("código %s: esperaba %s: %+v", tc.code, tc.want, out)
		}
	}
}

func TestDebtBillsPaymentReferenceAddsMissingReference(t *testing.T) {
	bill := paidBill()
	delete(bill, "payment_reference")

	fake := &toolkitest.Fake{
		Responses: map[string]toolkitest.Response{
			"/api/debts/4/bills": {Body: []map[string]any{bill}},
		},
		ReferenceResponses: map[int64]toolkitest.Response{
			10: {Body: referenceUpdateResponse()},
		},
	}
	session := newReferenceSession(t, fake, config.Config{AllowWrites: true})

	out := decodeOutput(t, toolkitest.Call(t, session, "debt_bills_payment_reference_update", map[string]any{
		"debt_id": 4, "bill_id": 10, "payment_reference": "demo-reference-002",
	}))
	if out["had_reference"] != false || out["previous_reference"] != nil {
		t.Fatalf("esperaba had_reference=false: %+v", out)
	}
	if message, _ := out["message"].(string); !strings.Contains(message, "se agregará") {
		t.Fatalf("message inesperado: %v", out["message"])
	}
	if len(fake.ReferenceCalls) != 0 {
		t.Fatalf("dry_run escribió: %v", fake.ReferenceCalls)
	}
}
