package pension

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/paulomcnally/p40la-ihost/internal/mcp/api"
	"github.com/paulomcnally/p40la-ihost/internal/mcp/config"
	"github.com/paulomcnally/p40la-ihost/internal/mcp/tools/toolkitest"
)

var recordsTestNow = time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)

const (
	recordPeriod = "2026-12"
	listPath     = "/api/pension/records?year=2026&month=12"
	listChild1   = "/api/pension/records?year=2026&month=12&child_id=1"
	getPath10    = "/api/pension/records/10"
	closingPath  = "/api/pension/closing/2026/12"
)

func recordBody(id int64, status string) map[string]any {
	return map[string]any{
		"id":                  id,
		"child_id":            1,
		"child_name":          "Hijo Demo",
		"pension_category_id": 2,
		"category_name":       "Colegio Demo",
		"year":                2026,
		"month":               12,
		"amount":              150.0,
		"currency":            "NIO",
		"status":              status,
		"notes":               "Cuota de diciembre",
	}
}

func paidRecordBody() map[string]any {
	body := recordBody(10, "paid")
	body["paid_at"] = "2026-12-01T09:00:00Z"
	body["payment_method"] = "bank_transfer"
	body["payment_reference"] = "demo-reference-001"
	return body
}

func newRecordsFake() *toolkitest.Fake {
	return &toolkitest.Fake{Responses: map[string]toolkitest.Response{
		closingPath:     {Body: map[string]any{"closed": false}},
		listPath:        {Body: []map[string]any{}},
		listChild1:      {Body: []map[string]any{}},
		getPath10:       {Body: recordBody(10, "pending")},
		"/api/children": {Body: []map[string]any{{"id": 1, "first_name": "Hijo", "last_name": "Demo", "birth_date": "2015-05-01"}}},
		"/api/pension-categories": {Body: []map[string]any{{
			"id": 2, "name": "Colegio Demo", "description": "Educación", "share_percent": 100,
			"currency": "NIO", "auto_generate": false,
		}}},
		"/api/salaries":        {Body: []map[string]any{}},
		"/api/pension/configs": {Body: []map[string]any{}},
		"/api/currencies":      {Body: []map[string]any{{"id": 1, "code": "NIO", "name": "Córdoba", "symbol": "C$"}}},
	}}
}

func newRecordsSession(t *testing.T, fake *toolkitest.Fake, cfg config.Config) *mcp.ClientSession {
	t.Helper()
	if cfg.Location == nil {
		cfg.Location = time.UTC
	}
	toolset := New(fake, cfg)
	toolset.now = func() time.Time { return recordsTestNow }
	return toolkitest.NewServer(t, toolset.Register)
}

func decodeRecordOutput(t *testing.T, raw string) map[string]any {
	t.Helper()
	var out map[string]any
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		t.Fatalf("decodificar salida %q: %v", raw, err)
	}
	return out
}

func TestPensionRecordsToolsRegistered(t *testing.T) {
	fake := newRecordsFake()
	session := newRecordsSession(t, fake, config.Config{})
	names := toolkitest.ToolNames(t, session)
	for _, want := range []string{
		"pension_month_summary", "pension_catalogs_list",
		"pension_records_create", "pension_records_list", "pension_records_get",
		"pension_records_update", "pension_records_delete", "pension_records_pay",
	} {
		if !names[want] {
			t.Fatalf("falta la tool %q", want)
		}
	}
}

func TestPensionCatalogsIncludesPaymentMethods(t *testing.T) {
	session := newRecordsSession(t, newRecordsFake(), config.Config{})
	out := toolkitest.Call(t, session, "pension_catalogs_list", map[string]any{})
	for _, want := range []string{
		`"payment_methods"`, `"value": "bank_transfer"`, `"label": "Transferencia bancaria"`,
		`"value": "cash"`, `"description": "Educación"`,
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("catálogo sin %q: %s", want, out)
		}
	}
}

func TestPensionRecordCreateDefaultsToDryRun(t *testing.T) {
	fake := newRecordsFake()
	session := newRecordsSession(t, fake, config.Config{})

	out := decodeRecordOutput(t, toolkitest.Call(t, session, "pension_records_create", map[string]any{
		"child_id": 1, "pension_category_id": 2, "period": recordPeriod,
		"amount": 150.0, "currency": "nio", "notes": "  Cuota de diciembre  ",
	}))
	if out["dry_run"] != true || out["created"] != false || out["status"] != "pending" {
		t.Fatalf("vista previa inesperada: %+v", out)
	}
	if out["period"] != recordPeriod || out["year"] != float64(2026) || out["month"] != float64(12) {
		t.Fatalf("período inesperado: %+v", out)
	}
	if out["currency"] != "NIO" || out["notes"] != "Cuota de diciembre" {
		t.Fatalf("moneda/notas inesperadas: %+v", out)
	}
	if len(fake.SupportCreateRequests) != 0 {
		t.Fatalf("dry_run escribió: %+v", fake.SupportCreateRequests)
	}
	if msg, _ := out["message"].(string); !strings.Contains(msg, "Se creará un registro") {
		t.Fatalf("mensaje inesperado: %q", msg)
	}
}

func TestPensionRecordCreateExecutesWhenEnabled(t *testing.T) {
	fake := newRecordsFake()
	fake.SupportCreateResponse = toolkitest.Response{Body: recordBody(21, "pending")}
	session := newRecordsSession(t, fake, config.Config{AllowWrites: true})

	out := decodeRecordOutput(t, toolkitest.Call(t, session, "pension_records_create", map[string]any{
		"child_id": 1, "pension_category_id": 2, "period": recordPeriod,
		"amount": 150.0, "dry_run": false,
	}))
	if out["dry_run"] != false || out["created"] != true || out["status"] != "pending" {
		t.Fatalf("ejecución inesperada: %+v", out)
	}
	if len(fake.SupportCreateRequests) != 1 {
		t.Fatalf("POST esperado una vez: %+v", fake.SupportCreateRequests)
	}
	req := fake.SupportCreateRequests[0]
	if req.ChildID != 1 || req.PensionCategoryID != 2 || req.Year != 2026 || req.Month != 12 ||
		req.Amount != 150 || req.Currency != "NIO" {
		t.Fatalf("request inesperado: %+v", req)
	}
	record, _ := out["record"].(map[string]any)
	if record["id"] != float64(21) || record["child_name"] != "Hijo Demo" {
		t.Fatalf("registro creado inesperado: %+v", out)
	}
}

func TestPensionRecordCreateWritesDisabled(t *testing.T) {
	fake := newRecordsFake()
	session := newRecordsSession(t, fake, config.Config{})

	out := decodeRecordOutput(t, toolkitest.Call(t, session, "pension_records_create", map[string]any{
		"child_id": 1, "pension_category_id": 2, "period": recordPeriod,
		"amount": 150.0, "dry_run": false,
	}))
	if out["error"] != "writes_disabled" {
		t.Fatalf("esperaba writes_disabled: %+v", out)
	}
	if len(fake.SupportCreateRequests) != 0 {
		t.Fatalf("la compuerta apagada escribió: %+v", fake.SupportCreateRequests)
	}
}

func TestPensionRecordCreateRejectsInvalidInput(t *testing.T) {
	cases := []struct {
		name string
		args map[string]any
		code string
	}{
		{"child inválido", map[string]any{"child_id": 0, "pension_category_id": 2, "amount": 10.0}, "invalid_request"},
		{"categoría inválida", map[string]any{"child_id": 1, "pension_category_id": -1, "amount": 10.0}, "invalid_request"},
		{"monto cero", map[string]any{"child_id": 1, "pension_category_id": 2, "amount": 0.0}, "invalid_request"},
		{"período mes 13", map[string]any{"child_id": 1, "pension_category_id": 2, "period": "2026-13", "amount": 10.0}, "invalid_period"},
		{"período mes sin cero", map[string]any{"child_id": 1, "pension_category_id": 2, "period": "2026-1", "amount": 10.0}, "invalid_period"},
		{"período año fuera de rango", map[string]any{"child_id": 1, "pension_category_id": 2, "period": "1999-01", "amount": 10.0}, "invalid_period"},
		{"período basura", map[string]any{"child_id": 1, "pension_category_id": 2, "period": "foo", "amount": 10.0}, "invalid_period"},
		{"moneda inválida", map[string]any{"child_id": 1, "pension_category_id": 2, "amount": 10.0, "currency": "NI"}, "invalid_currency"},
		{"notas largas", map[string]any{"child_id": 1, "pension_category_id": 2, "amount": 10.0, "notes": strings.Repeat("a", 501)}, "invalid_request"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fake := newRecordsFake()
			session := newRecordsSession(t, fake, config.Config{})
			out := decodeRecordOutput(t, toolkitest.Call(t, session, "pension_records_create", tc.args))
			if out["error"] != tc.code {
				t.Fatalf("esperaba %s, got %+v", tc.code, out)
			}
			if len(fake.SupportCreateRequests) != 0 {
				t.Fatalf("no debía escribir: %+v", fake.SupportCreateRequests)
			}
		})
	}
}

func TestPensionRecordCreateMonthClosed(t *testing.T) {
	for _, dryRun := range []bool{true, false} {
		fake := newRecordsFake()
		fake.Responses[closingPath] = toolkitest.Response{Body: map[string]any{"closed": true}}
		session := newRecordsSession(t, fake, config.Config{AllowWrites: true})
		out := decodeRecordOutput(t, toolkitest.Call(t, session, "pension_records_create", map[string]any{
			"child_id": 1, "pension_category_id": 2, "period": recordPeriod,
			"amount": 150.0, "dry_run": dryRun,
		}))
		if out["error"] != "month_closed" {
			t.Fatalf("dry_run=%v: esperaba month_closed: %+v", dryRun, out)
		}
		if len(fake.SupportCreateRequests) != 0 {
			t.Fatalf("mes cerrado escribió: %+v", fake.SupportCreateRequests)
		}
	}
}

func TestPensionRecordCreateDuplicate(t *testing.T) {
	fake := newRecordsFake()
	fake.Responses[listChild1] = toolkitest.Response{Body: []map[string]any{recordBody(9, "pending")}}
	session := newRecordsSession(t, fake, config.Config{AllowWrites: true})

	out := decodeRecordOutput(t, toolkitest.Call(t, session, "pension_records_create", map[string]any{
		"child_id": 1, "pension_category_id": 2, "period": recordPeriod,
		"amount": 150.0, "dry_run": false,
	}))
	if out["error"] != "duplicate_record" {
		t.Fatalf("esperaba duplicate_record: %+v", out)
	}
	hint, _ := out["hint"].(string)
	if !strings.Contains(hint, "9") || !strings.Contains(hint, "pension_records_pay") {
		t.Fatalf("hint sin id ni herramienta sugerida: %q", hint)
	}
	if len(fake.SupportCreateRequests) != 0 {
		t.Fatalf("duplicado escribió: %+v", fake.SupportCreateRequests)
	}
}

func TestPensionRecordCreateBackendErrors(t *testing.T) {
	cases := []struct {
		name string
		code string
	}{
		{"hijo inexistente", "invalid_child"},
		{"categoría inexistente", "invalid_category"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fake := newRecordsFake()
			fake.SupportCreateResponse = toolkitest.Response{Err: &api.APIError{Status: 400, Code: tc.code, Message: "error demo"}}
			session := newRecordsSession(t, fake, config.Config{AllowWrites: true})
			out := decodeRecordOutput(t, toolkitest.Call(t, session, "pension_records_create", map[string]any{
				"child_id": 1, "pension_category_id": 2, "period": recordPeriod,
				"amount": 150.0, "dry_run": false,
			}))
			if out["error"] != tc.code {
				t.Fatalf("esperaba %s: %+v", tc.code, out)
			}
		})
	}
}

func TestPensionRecordsListFilters(t *testing.T) {
	fake := newRecordsFake()
	fake.Responses[listPath] = toolkitest.Response{Body: []map[string]any{
		recordBody(1, "pending"), recordBody(2, "paid"), recordBody(3, "rejected"),
	}}
	fake.Responses[listChild1] = fake.Responses[listPath]
	session := newRecordsSession(t, fake, config.Config{})

	all := decodeRecordOutput(t, toolkitest.Call(t, session, "pension_records_list", map[string]any{"period": recordPeriod}))
	if all["count"] != float64(3) {
		t.Fatalf("count inesperado: %+v", all)
	}
	totals, _ := all["totals"].([]any)
	if len(totals) != 1 {
		t.Fatalf("totales inesperados: %+v", all["totals"])
	}

	pending := decodeRecordOutput(t, toolkitest.Call(t, session, "pension_records_list", map[string]any{
		"period": recordPeriod, "status": "pending",
	}))
	if pending["count"] != float64(1) {
		t.Fatalf("filtro por estado inesperado: %+v", pending)
	}
	records, _ := pending["records"].([]any)
	first, _ := records[0].(map[string]any)
	if first["status"] != "pending" || first["has_proof"] != false || first["period"] != recordPeriod {
		t.Fatalf("registro inesperado: %+v", first)
	}

	empty := decodeRecordOutput(t, toolkitest.Call(t, session, "pension_records_list", map[string]any{
		"period": recordPeriod, "status": "paid", "child_id": 1,
	}))
	if empty["count"] != float64(1) {
		t.Fatalf("filtro por hijo inesperado: %+v", empty)
	}

	invalid := decodeRecordOutput(t, toolkitest.Call(t, session, "pension_records_list", map[string]any{
		"period": recordPeriod, "status": "cancelled",
	}))
	if invalid["error"] != "invalid_request" {
		t.Fatalf("esperaba invalid_request: %+v", invalid)
	}
}

func TestPensionRecordGet(t *testing.T) {
	fake := newRecordsFake()
	fake.Responses[getPath10] = toolkitest.Response{Body: map[string]any{
		"id": 10, "child_id": 1, "child_name": "Hijo Demo", "pension_category_id": 2,
		"category_name": "Colegio Demo", "year": 2026, "month": 12, "amount": 150.0,
		"currency": "NIO", "status": "pending", "proof_file_name": "comprobante.pdf",
	}}
	session := newRecordsSession(t, fake, config.Config{})

	out := decodeRecordOutput(t, toolkitest.Call(t, session, "pension_records_get", map[string]any{"record_id": 10}))
	if out["id"] != float64(10) || out["child_name"] != "Hijo Demo" || out["has_proof"] != true {
		t.Fatalf("registro inesperado: %+v", out)
	}
	if _, leaked := out["proof_file_name"]; leaked {
		t.Fatalf("la salida filtró proof_file_name: %+v", out)
	}

	fake.Responses["/api/pension/records/99"] = toolkitest.Response{
		Err: &api.APIError{Status: 404, Code: "not_found", Message: "Registro no encontrado"},
	}
	missing := decodeRecordOutput(t, toolkitest.Call(t, session, "pension_records_get", map[string]any{"record_id": 99}))
	if missing["error"] != "not_found" {
		t.Fatalf("esperaba not_found: %+v", missing)
	}
}

func TestPensionRecordUpdateMergesAndExecutes(t *testing.T) {
	fake := newRecordsFake()
	updated := recordBody(10, "pending")
	updated["amount"] = 175.0
	fake.SupportUpdateResponses = map[int64]toolkitest.Response{10: {Body: updated}}
	session := newRecordsSession(t, fake, config.Config{AllowWrites: true})

	out := decodeRecordOutput(t, toolkitest.Call(t, session, "pension_records_update", map[string]any{
		"record_id": 10, "amount": 175.0, "dry_run": false,
	}))
	if out["updated"] != true || out["dry_run"] != false {
		t.Fatalf("actualización inesperada: %+v", out)
	}
	if len(fake.SupportUpdateRequests) != 1 {
		t.Fatalf("PUT esperado una vez: %+v", fake.SupportUpdateRequests)
	}
	req := fake.SupportUpdateRequests[0]
	if req.Amount != 175 || req.PensionCategoryID != 2 {
		t.Fatalf("merge de monto/categoría incorrecto: %+v", req)
	}
	if req.Notes == nil || *req.Notes != "Cuota de diciembre" {
		t.Fatalf("el merge perdió las notas: %+v", req.Notes)
	}
}

func TestPensionRecordUpdateDefaultsToDryRun(t *testing.T) {
	fake := newRecordsFake()
	session := newRecordsSession(t, fake, config.Config{AllowWrites: true})

	out := decodeRecordOutput(t, toolkitest.Call(t, session, "pension_records_update", map[string]any{
		"record_id": 10, "notes": "",
	}))
	if out["dry_run"] != true || out["updated"] != false {
		t.Fatalf("vista previa inesperada: %+v", out)
	}
	if len(fake.SupportUpdateRequests) != 0 {
		t.Fatalf("dry_run escribió: %+v", fake.SupportUpdateRequests)
	}
	before, _ := out["before"].(map[string]any)
	if before["amount"] != float64(150) {
		t.Fatalf("before inesperado: %+v", before)
	}
}

func TestPensionRecordUpdateRejectsInvalid(t *testing.T) {
	cases := []struct {
		name string
		args map[string]any
		code string
	}{
		{"sin campos", map[string]any{"record_id": 10}, "invalid_request"},
		{"monto cero", map[string]any{"record_id": 10, "amount": 0.0}, "invalid_request"},
		{"categoría cero", map[string]any{"record_id": 10, "pension_category_id": 0}, "invalid_request"},
		{"notas largas", map[string]any{"record_id": 10, "notes": strings.Repeat("a", 501)}, "invalid_request"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			session := newRecordsSession(t, newRecordsFake(), config.Config{AllowWrites: true})
			out := decodeRecordOutput(t, toolkitest.Call(t, session, "pension_records_update", tc.args))
			if out["error"] != tc.code {
				t.Fatalf("esperaba %s: %+v", tc.code, out)
			}
		})
	}
}

func TestPensionRecordUpdateNonPendingAndDuplicate(t *testing.T) {
	fake := newRecordsFake()
	fake.Responses[getPath10] = toolkitest.Response{Body: paidRecordBody()}
	session := newRecordsSession(t, fake, config.Config{AllowWrites: true})
	out := decodeRecordOutput(t, toolkitest.Call(t, session, "pension_records_update", map[string]any{
		"record_id": 10, "amount": 175.0, "dry_run": false,
	}))
	if out["error"] != "invalid_status" {
		t.Fatalf("esperaba invalid_status: %+v", out)
	}
	if len(fake.SupportUpdateRequests) != 0 {
		t.Fatalf("no debía escribir: %+v", fake.SupportUpdateRequests)
	}

	duplicate := newRecordsFake()
	duplicate.SupportUpdateResponses = map[int64]toolkitest.Response{10: {
		Err: &api.APIError{Status: 409, Code: "duplicate_record", Message: "ya existe un registro"},
	}}
	dupSession := newRecordsSession(t, duplicate, config.Config{AllowWrites: true})
	out = decodeRecordOutput(t, toolkitest.Call(t, dupSession, "pension_records_update", map[string]any{
		"record_id": 10, "pension_category_id": 3, "dry_run": false,
	}))
	if out["error"] != "duplicate_record" {
		t.Fatalf("esperaba duplicate_record: %+v", out)
	}
}

func TestPensionRecordDeleteRules(t *testing.T) {
	fake := newRecordsFake()
	fake.SupportDeleteResponses = map[int64]toolkitest.Response{10: {}}
	session := newRecordsSession(t, fake, config.Config{AllowWrites: true})

	preview := decodeRecordOutput(t, toolkitest.Call(t, session, "pension_records_delete", map[string]any{"record_id": 10}))
	if preview["dry_run"] != true || preview["deleted"] != false {
		t.Fatalf("vista previa inesperada: %+v", preview)
	}
	if len(fake.SupportDeleteCalls) != 0 {
		t.Fatalf("dry_run borró: %+v", fake.SupportDeleteCalls)
	}

	out := decodeRecordOutput(t, toolkitest.Call(t, session, "pension_records_delete", map[string]any{
		"record_id": 10, "dry_run": false,
	}))
	if out["deleted"] != true || out["dry_run"] != false {
		t.Fatalf("borrado inesperado: %+v", out)
	}
	if len(fake.SupportDeleteCalls) != 1 || fake.SupportDeleteCalls[0] != 10 {
		t.Fatalf("llamadas de borrado inesperadas: %+v", fake.SupportDeleteCalls)
	}

	paid := newRecordsFake()
	paid.Responses[getPath10] = toolkitest.Response{Body: paidRecordBody()}
	paidSession := newRecordsSession(t, paid, config.Config{AllowWrites: true})
	blocked := decodeRecordOutput(t, toolkitest.Call(t, paidSession, "pension_records_delete", map[string]any{
		"record_id": 10, "dry_run": false,
	}))
	if blocked["error"] != "invalid_status" {
		t.Fatalf("esperaba invalid_status: %+v", blocked)
	}
	if len(paid.SupportDeleteCalls) != 0 {
		t.Fatalf("no debía borrar: %+v", paid.SupportDeleteCalls)
	}

	closed := newRecordsFake()
	closed.Responses[closingPath] = toolkitest.Response{Body: map[string]any{"closed": true}}
	closedSession := newRecordsSession(t, closed, config.Config{AllowWrites: true})
	closedOut := decodeRecordOutput(t, toolkitest.Call(t, closedSession, "pension_records_delete", map[string]any{
		"record_id": 10, "dry_run": false,
	}))
	if closedOut["error"] != "month_closed" {
		t.Fatalf("esperaba month_closed: %+v", closedOut)
	}
}

func TestPensionRecordPayDefaultsToDryRun(t *testing.T) {
	fake := newRecordsFake()
	session := newRecordsSession(t, fake, config.Config{})

	out := decodeRecordOutput(t, toolkitest.Call(t, session, "pension_records_pay", map[string]any{
		"record_id": 10, "payment_method": "bank_transfer", "payment_reference": "  demo-reference-001  ",
	}))
	if out["dry_run"] != true || out["paid"] != false || out["status"] != "pending" {
		t.Fatalf("vista previa inesperada: %+v", out)
	}
	if out["paid_at"] != "2026-12-02" || out["payment_reference"] != "demo-reference-001" {
		t.Fatalf("fecha/referencia inesperadas: %+v", out)
	}
	if len(fake.SupportPayRequests) != 0 {
		t.Fatalf("dry_run pagó: %+v", fake.SupportPayRequests)
	}
}

func TestPensionRecordPayExecutesWhenEnabled(t *testing.T) {
	fake := newRecordsFake()
	fake.SupportPayResponses = map[int64]toolkitest.Response{10: {Body: paidRecordBody()}}
	session := newRecordsSession(t, fake, config.Config{AllowWrites: true})

	out := decodeRecordOutput(t, toolkitest.Call(t, session, "pension_records_pay", map[string]any{
		"record_id": 10, "paid_at": "2026-12-01", "payment_method": "bank_transfer",
		"payment_reference": "demo-reference-001", "evidence_notes": "Transferencia demo",
		"dry_run": false,
	}))
	if out["dry_run"] != false || out["paid"] != true || out["status"] != "paid" {
		t.Fatalf("pago inesperado: %+v", out)
	}
	if len(fake.SupportPayRequests) != 1 {
		t.Fatalf("POST esperado una vez: %+v", fake.SupportPayRequests)
	}
	req := fake.SupportPayRequests[0]
	if req.PaidAt != "2026-12-01" || req.PaymentMethod != "bank_transfer" ||
		req.PaymentReference != "demo-reference-001" || req.EvidenceNotes != "Transferencia demo" {
		t.Fatalf("request de pago inesperado: %+v", req)
	}
}

func TestPensionRecordPayAlreadyPaid(t *testing.T) {
	fake := newRecordsFake()
	fake.Responses[getPath10] = toolkitest.Response{Body: paidRecordBody()}
	session := newRecordsSession(t, fake, config.Config{AllowWrites: true})

	out := decodeRecordOutput(t, toolkitest.Call(t, session, "pension_records_pay", map[string]any{
		"record_id": 10, "dry_run": false,
	}))
	if out["status"] != "already_paid" || out["paid"] != false {
		t.Fatalf("esperaba already_paid: %+v", out)
	}
	if out["paid_at"] != "2026-12-01" || out["payment_reference"] != "demo-reference-001" {
		t.Fatalf("datos de pago existentes inesperados: %+v", out)
	}
	if len(fake.SupportPayRequests) != 0 {
		t.Fatalf("already_paid escribió: %+v", fake.SupportPayRequests)
	}
}

func TestPensionRecordPayRejectsInvalid(t *testing.T) {
	cases := []struct {
		name string
		args map[string]any
		code string
	}{
		{"fecha futura", map[string]any{"record_id": 10, "paid_at": "2026-12-03"}, "invalid_paid_at"},
		{"fecha inválida", map[string]any{"record_id": 10, "paid_at": "02/12/2026"}, "invalid_paid_at"},
		{"forma de pago inválida", map[string]any{"record_id": 10, "payment_method": "crypto"}, "invalid_payment_method"},
		{"referencia larga", map[string]any{"record_id": 10, "payment_reference": strings.Repeat("a", 256)}, "invalid_request"},
		{"evidencia larga", map[string]any{"record_id": 10, "evidence_notes": strings.Repeat("a", 1001)}, "invalid_request"},
		{"monto original sin moneda", map[string]any{"record_id": 10, "original_amount": 40.0}, "invalid_request"},
		{"tipo de cambio cero", map[string]any{"record_id": 10, "exchange_rate": 0.0}, "invalid_request"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fake := newRecordsFake()
			session := newRecordsSession(t, fake, config.Config{AllowWrites: true})
			out := decodeRecordOutput(t, toolkitest.Call(t, session, "pension_records_pay", tc.args))
			if out["error"] != tc.code {
				t.Fatalf("esperaba %s: %+v", tc.code, out)
			}
			if len(fake.SupportPayRequests) != 0 {
				t.Fatalf("validación fallida escribió: %+v", fake.SupportPayRequests)
			}
		})
	}
}

func TestPensionRecordPayRejectedStatus(t *testing.T) {
	fake := newRecordsFake()
	fake.Responses[getPath10] = toolkitest.Response{Body: recordBody(10, "rejected")}
	session := newRecordsSession(t, fake, config.Config{AllowWrites: true})
	out := decodeRecordOutput(t, toolkitest.Call(t, session, "pension_records_pay", map[string]any{
		"record_id": 10, "dry_run": false,
	}))
	if out["error"] != "invalid_status" {
		t.Fatalf("esperaba invalid_status: %+v", out)
	}
}

func TestPensionRecordPayConversionWithNIO(t *testing.T) {
	fake := newRecordsFake()
	fake.SupportPayResponses = map[int64]toolkitest.Response{10: {Body: paidRecordBody()}}
	session := newRecordsSession(t, fake, config.Config{AllowWrites: true})

	out := decodeRecordOutput(t, toolkitest.Call(t, session, "pension_records_pay", map[string]any{
		"record_id": 10, "original_amount": 150.0, "original_currency": "nio", "dry_run": false,
	}))
	if out["paid"] != true {
		t.Fatalf("pago inesperado: %+v", out)
	}
	if req := fake.SupportPayRequests[0]; req.OriginalCurrency != "NIO" || req.OriginalAmount == nil || *req.OriginalAmount != 150 {
		t.Fatalf("request de conversión inesperado: %+v", req)
	}
}
