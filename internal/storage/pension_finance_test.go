package storage

import (
	"context"
	"testing"

	"github.com/paulomcnally/p40la-ihost/internal/db"
	"github.com/paulomcnally/p40la-ihost/internal/models"
)

func setupPensionFinanceStorage(t *testing.T) *PensionFinanceStorage {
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
		VALUES (1, 1, 2026, 1, 100.00, 'NIO', 'paid')`)
	mustExec(`INSERT INTO support_records (child_id, pension_category_id, year, month, amount, currency, status)
		VALUES (1, 2, 2026, 1, 50.00, 'NIO', 'pending')`)
	mustExec(`INSERT INTO support_records (child_id, pension_category_id, year, month, amount, currency, status)
		VALUES (1, 2, 2026, 2, 25.00, 'USD', 'paid')`)
	mustExec(`INSERT INTO support_records (child_id, pension_category_id, year, month, amount, currency, status)
		VALUES (1, 1, 2025, 12, 999.00, 'NIO', 'paid')`)

	return NewPensionFinanceStorage(database)
}

func TestPensionFinanceStorageSummaryGroups(t *testing.T) {
	store := setupPensionFinanceStorage(t)
	rows, err := store.Summary(context.Background(), models.PensionFinanceFilters{
		FromYear: 2026, FromMonth: 1, ToYear: 2026, ToMonth: 2,
	})
	if err != nil {
		t.Fatalf("Summary: %v", err)
	}
	if len(rows) != 3 {
		t.Fatalf("se esperaban 3 filas agrupadas, got %d: %+v", len(rows), rows)
	}

	var paidJan, pendingJan, paidFeb bool
	for _, row := range rows {
		if row.ChildName != "Hijo Demo" {
			t.Errorf("nombre del hijo: %q", row.ChildName)
		}
		switch {
		case row.Year == 2026 && row.Month == 1 && row.Status == "paid":
			paidJan = true
			if row.Total != 100 || row.Currency != "NIO" || row.CategoryName != "Colegio Demo" {
				t.Errorf("fila paid enero inesperada: %+v", row)
			}
		case row.Year == 2026 && row.Month == 1 && row.Status == "pending":
			pendingJan = true
			if row.Total != 50 {
				t.Errorf("fila pending enero: %+v", row)
			}
		case row.Year == 2026 && row.Month == 2 && row.Status == "paid":
			paidFeb = true
			if row.Total != 25 || row.Currency != "USD" || row.CategoryName != "Transporte Demo" {
				t.Errorf("fila paid febrero inesperada: %+v", row)
			}
		}
	}
	if !paidJan || !pendingJan || !paidFeb {
		t.Fatalf("faltan filas esperadas: paidJan=%v pendingJan=%v paidFeb=%v", paidJan, pendingJan, paidFeb)
	}
}

func TestPensionFinanceStorageSummaryFilters(t *testing.T) {
	store := setupPensionFinanceStorage(t)
	rows, err := store.Summary(context.Background(), models.PensionFinanceFilters{
		FromYear: 2026, FromMonth: 1, ToYear: 2026, ToMonth: 12,
		CategoryID: 2, Status: "paid",
	})
	if err != nil {
		t.Fatalf("Summary: %v", err)
	}
	if len(rows) != 1 {
		t.Fatalf("se esperaba 1 fila, got %d", len(rows))
	}
	if rows[0].CategoryName != "Transporte Demo" || rows[0].Status != "paid" {
		t.Fatalf("fila inesperada: %+v", rows[0])
	}
}
