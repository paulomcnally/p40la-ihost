package services

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/paulomcnally/p40la-ihost/internal/db"
	"github.com/paulomcnally/p40la-ihost/internal/storage"
)

func newPensionFinanceServiceForTest(t *testing.T) *PensionFinanceService {
	t.Helper()
	database, err := db.OpenDB(":memory:", "../../migrations")
	if err != nil {
		t.Fatalf("abrir db de prueba: %v", err)
	}
	t.Cleanup(func() { database.Close() })

	ctx := context.Background()
	mustExec := func(query string, args ...any) {
		t.Helper()
		if _, err := database.ExecContext(ctx, query, args...); err != nil {
			t.Fatalf("insertar dato de prueba (%q): %v", query, err)
		}
	}
	mustExec("INSERT INTO children (first_name, last_name, birth_date) VALUES ('Hijo', 'Demo', '2015-01-01')")
	mustExec("INSERT INTO pension_categories (name) VALUES ('Colegio Demo')")
	mustExec("INSERT INTO pension_categories (name) VALUES ('Transporte Demo')")
	mustExec(`INSERT INTO support_records (child_id, pension_category_id, year, month, amount, currency, status)
		VALUES (1, 1, 2025, 12, 100.00, 'NIO', 'paid')`)
	mustExec(`INSERT INTO support_records (child_id, pension_category_id, year, month, amount, currency, status)
		VALUES (1, 1, 2026, 1, 100.00, 'NIO', 'paid')`)
	mustExec(`INSERT INTO support_records (child_id, pension_category_id, year, month, amount, currency, status)
		VALUES (1, 2, 2026, 1, 50.00, 'NIO', 'pending')`)
	mustExec(`INSERT INTO support_records (child_id, pension_category_id, year, month, amount, currency, status)
		VALUES (1, 2, 2026, 3, 25.00, 'USD', 'paid')`)
	mustExec(`INSERT INTO support_records (child_id, pension_category_id, year, month, amount, currency, status)
		VALUES (1, 2, 2026, 2, 30.00, 'NIO', 'rejected')`)
	mustExec(`INSERT INTO support_records (child_id, pension_category_id, year, month, amount, currency, status)
		VALUES (1, 1, 2026, 2, 10.55, 'NIO', 'paid')`)

	service := NewPensionFinanceService(storage.NewPensionFinanceStorage(database))
	service.now = func() time.Time { return time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC) }
	return service
}

func TestPensionFinanceSummaryDefaultRangeAndAggregates(t *testing.T) {
	service := newPensionFinanceServiceForTest(t)
	summary, err := service.Summary(context.Background(), PensionFinanceInput{IncludeSeries: true})
	if err != nil {
		t.Fatalf("Summary: %v", err)
	}

	if summary.Range.From != "2026-01" || summary.Range.To != "2026-12" || summary.Range.Months != 12 {
		t.Fatalf("rango inesperado: %+v", summary.Range)
	}
	if summary.RecordsCount != 5 {
		t.Fatalf("records_count: %d", summary.RecordsCount)
	}
	if len(summary.Totals) != 2 {
		t.Fatalf("se esperaban 2 monedas, got %d", len(summary.Totals))
	}
	nio := summary.Totals[0]
	if nio.Currency != "NIO" || nio.Total != 190.55 || nio.Paid != 110.55 || nio.Pending != 50 || nio.Rejected != 30 || nio.Count != 4 {
		t.Fatalf("total NIO inesperado: %+v", nio)
	}
	usd := summary.Totals[1]
	if usd.Currency != "USD" || usd.Total != 25 || usd.Paid != 25 || usd.Count != 1 {
		t.Fatalf("total USD inesperado: %+v", usd)
	}

	if len(summary.ByCategory) != 3 {
		t.Fatalf("se esperaban 3 cortes por categoría/moneda, got %d: %+v", len(summary.ByCategory), summary.ByCategory)
	}
	if len(summary.ByChild) != 2 {
		t.Fatalf("se esperaban 2 cortes por hijo/moneda, got %d", len(summary.ByChild))
	}
	if len(summary.ByStatus) != 4 {
		t.Fatalf("se esperaban 4 cortes por estado/moneda, got %d", len(summary.ByStatus))
	}
	if len(summary.ByMonth) != 3 {
		t.Fatalf("se esperaban 3 puntos mensuales, got %d", len(summary.ByMonth))
	}
}

func TestPensionFinanceSummaryFiltersAndNoSeries(t *testing.T) {
	service := newPensionFinanceServiceForTest(t)
	summary, err := service.Summary(context.Background(), PensionFinanceInput{
		From: "2026-01", To: "2026-02", ChildID: 1, CategoryID: 1,
		Status: "paid", IncludeSeries: false,
	})
	if err != nil {
		t.Fatalf("Summary: %v", err)
	}
	if summary.RecordsCount != 2 {
		t.Fatalf("records_count: %d", summary.RecordsCount)
	}
	if len(summary.Totals) != 1 || summary.Totals[0].Total != 110.55 {
		t.Fatalf("totales inesperados: %+v", summary.Totals)
	}
	if summary.Filters.ChildID == nil || *summary.Filters.ChildID != 1 {
		t.Fatalf("filtro child_id no reflejado: %+v", summary.Filters)
	}
	if summary.Filters.CategoryID == nil || *summary.Filters.CategoryID != 1 {
		t.Fatalf("filtro category_id no reflejado: %+v", summary.Filters)
	}
	if summary.Filters.Status == nil || *summary.Filters.Status != "paid" {
		t.Fatalf("filtro status no reflejado: %+v", summary.Filters)
	}
	if summary.ByMonth != nil {
		t.Fatalf("by_month debería omitirse, got %+v", summary.ByMonth)
	}
}

func TestPensionFinanceSummaryRejectsInvalidInput(t *testing.T) {
	service := newPensionFinanceServiceForTest(t)
	ctx := context.Background()

	cases := []struct {
		name  string
		input PensionFinanceInput
		want  error
	}{
		{"from inválido", PensionFinanceInput{From: "2026-13", To: "2026-12", IncludeSeries: true}, ErrPensionFinancePeriod},
		{"año fuera de rango", PensionFinanceInput{From: "1899-01", To: "1900-01", IncludeSeries: true}, ErrPensionFinancePeriod},
		{"from posterior", PensionFinanceInput{From: "2026-12", To: "2026-01", IncludeSeries: true}, ErrPensionFinancePeriod},
		{"rango largo", PensionFinanceInput{From: "2021-01", To: "2026-12", IncludeSeries: true}, ErrPensionFinancePeriod},
		{"solo from", PensionFinanceInput{From: "2026-01", IncludeSeries: true}, ErrPensionFinancePeriod},
		{"status inválido", PensionFinanceInput{From: "2026-01", To: "2026-02", Status: "otro", IncludeSeries: true}, ErrPensionFinanceFilter},
		{"child negativo", PensionFinanceInput{ChildID: -1, IncludeSeries: true}, ErrPensionFinanceFilter},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := service.Summary(ctx, tc.input); !errors.Is(err, tc.want) {
				t.Fatalf("se esperaba %v, got %v", tc.want, err)
			}
		})
	}
}
