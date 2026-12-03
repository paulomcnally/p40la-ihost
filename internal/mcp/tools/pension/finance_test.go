package pension

import (
	"strings"
	"testing"

	"github.com/paulomcnally/p40la-ihost/internal/mcp/config"
	"github.com/paulomcnally/p40la-ihost/internal/mcp/tools/toolkitest"
)

const financeDefaultPath = "/api/pension/finance/summary"

func financeSummaryBody() map[string]any {
	return map[string]any{
		"range":         map[string]any{"from": "2026-01", "to": "2026-12", "months": 12},
		"filters":       map[string]any{"child_id": nil, "category_id": nil, "status": nil},
		"records_count": 2,
		"totals": []map[string]any{
			{"currency": "NIO", "total": 300.0, "paid": 150.0, "pending": 150.0, "rejected": 0.0, "count": 2},
		},
		"by_category": []map[string]any{
			{"pension_category_id": 2, "category_name": "Colegio Demo", "currency": "NIO", "total": 300.0, "paid": 150.0, "pending": 150.0, "rejected": 0.0, "count": 2},
		},
		"by_child": []map[string]any{
			{"child_id": 1, "child_name": "Hijo Demo", "currency": "NIO", "total": 300.0, "paid": 150.0, "pending": 150.0, "rejected": 0.0, "count": 2},
		},
		"by_status": []map[string]any{
			{"status": "paid", "currency": "NIO", "total": 150.0, "count": 1},
			{"status": "pending", "currency": "NIO", "total": 150.0, "count": 1},
		},
		"by_month": []map[string]any{
			{"period": "2026-12", "currency": "NIO", "total": 300.0, "paid": 150.0, "pending": 150.0, "rejected": 0.0, "count": 2},
		},
	}
}

func TestPensionFinanceSummaryRegistered(t *testing.T) {
	session := newRecordsSession(t, newRecordsFake(), config.Config{})
	names := toolkitest.ToolNames(t, session)
	if !names["pension_finance_summary"] {
		t.Fatal("falta la tool pension_finance_summary")
	}
}

func TestPensionFinanceSummaryDefaultRange(t *testing.T) {
	fake := &toolkitest.Fake{Responses: map[string]toolkitest.Response{
		financeDefaultPath: {Body: financeSummaryBody()},
	}}
	session := newRecordsSession(t, fake, config.Config{})

	out := toolkitest.Call(t, session, "pension_finance_summary", map[string]any{})
	for _, want := range []string{`"records_count": 2`, `"currency": "NIO"`, `"category_name": "Colegio Demo"`} {
		if !strings.Contains(out, want) {
			t.Fatalf("salida sin %q: %s", want, out)
		}
	}
	if len(fake.Calls) != 1 || fake.Calls[0] != financeDefaultPath {
		t.Fatalf("llamadas inesperadas: %v", fake.Calls)
	}
}

func TestPensionFinanceSummaryBuildsFilters(t *testing.T) {
	path := "/api/pension/finance/summary?category_id=2&child_id=1&from=2026-01&include_series=false&status=paid&to=2026-03"
	fake := &toolkitest.Fake{Responses: map[string]toolkitest.Response{path: {Body: financeSummaryBody()}}}
	session := newRecordsSession(t, fake, config.Config{})

	toolkitest.Call(t, session, "pension_finance_summary", map[string]any{
		"from": "2026-01", "to": "2026-03", "child_id": 1, "category_id": 2,
		"status": "PAID", "include_series": false,
	})
	if len(fake.Calls) != 1 || fake.Calls[0] != path {
		t.Fatalf("llamadas inesperadas: %v", fake.Calls)
	}
}

func TestPensionFinanceSummaryRejectsInvalidRange(t *testing.T) {
	session := newRecordsSession(t, newRecordsFake(), config.Config{})
	out := toolkitest.Call(t, session, "pension_finance_summary", map[string]any{"from": "2026-13", "to": "2026-12"})
	if !strings.Contains(out, "invalid_range") {
		t.Fatalf("se esperaba invalid_range: %s", out)
	}
}

func TestPensionFinanceSummaryRejectsInvalidFilter(t *testing.T) {
	session := newRecordsSession(t, newRecordsFake(), config.Config{})
	out := toolkitest.Call(t, session, "pension_finance_summary", map[string]any{"child_id": 0})
	if !strings.Contains(out, "invalid_filter") {
		t.Fatalf("se esperaba invalid_filter: %s", out)
	}

	out = toolkitest.Call(t, session, "pension_finance_summary", map[string]any{"status": "unknown"})
	if !strings.Contains(out, "invalid_filter") {
		t.Fatalf("se esperaba invalid_filter: %s", out)
	}
}
