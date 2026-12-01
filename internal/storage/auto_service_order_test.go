package storage

import (
	"context"
	"strconv"
	"testing"

	"github.com/paulomcnally/p40la-ihost/internal/db"
)

func TestListByAutoOrdersCurrentBeforeExpired(t *testing.T) {
	database, err := db.OpenDB(":memory:", "../../migrations")
	if err != nil {
		t.Fatalf("abrir db de prueba: %v", err)
	}
	t.Cleanup(func() { database.Close() })

	ctx := context.Background()
	mustExec := func(query string, args ...any) {
		t.Helper()
		if _, err := database.ExecContext(ctx, query, args...); err != nil {
			t.Fatalf("ejecutar %q: %v", query, err)
		}
	}
	mustExec("INSERT INTO homes (name) VALUES ('Casa Demo')")
	mustExec("INSERT INTO autos (year, model, brand, color, placa) VALUES (2024, 'Hilux Demo', 'Toyota Demo', 'white', 'DEMO-001')")
	mustExec(`INSERT INTO services (home_id, scope, auto_id, name, institution, currency_id, frequency, suggested_amount, active, icon_key, billing_type, is_recurring, start_date, end_date)
		VALUES (NULL, 'auto', 1, 'Póliza vieja', 'Aseguradora Demo', 1, 'yearly', 100, 1, 'insurance', 'fixed', 1, '2025-01-01', '2026-01-01')`)
	mustExec(`INSERT INTO services (home_id, scope, auto_id, name, institution, currency_id, frequency, suggested_amount, active, icon_key, billing_type, is_recurring, start_date, end_date)
		VALUES (NULL, 'auto', 1, 'Póliza anual', 'Aseguradora Demo', 1, 'yearly', 100, 1, 'insurance', 'fixed', 1, '2026-01-01', '2027-01-01')`)
	mustExec(`INSERT INTO services (home_id, scope, auto_id, name, institution, currency_id, frequency, suggested_amount, active, icon_key, billing_type, is_recurring, start_date, end_date)
		VALUES (NULL, 'auto', 1, 'Póliza próxima', 'Otra Aseguradora Demo', 1, 'yearly', 100, 1, 'insurance', 'fixed', 1, '2026-06-01', '2026-12-31')`)
	mustExec(`INSERT INTO services (home_id, scope, auto_id, name, institution, currency_id, frequency, suggested_amount, active, icon_key, billing_type, is_recurring, start_date, end_date)
		VALUES (NULL, 'auto', 1, 'Póliza sin fecha', 'Aseguradora Demo', 1, 'yearly', 100, 1, 'insurance', 'fixed', 1, '2026-01-01', NULL)`)
	for serviceID := 1; serviceID <= 4; serviceID++ {
		mustExec(`INSERT INTO auto_services (auto_id, service_id, coverage_type, policy_number, insurer_number)
			VALUES (1, ?, 'full_cover', ?, 'DEMO-PHONE')`, serviceID, "POL-DEMO-00"+strconv.Itoa(serviceID))
	}

	store := NewAutoServiceStorage(database)
	rows, err := store.ListByAuto(ctx, 1)
	if err != nil {
		t.Fatalf("ListByAuto: %v", err)
	}
	if len(rows) != 4 {
		t.Fatalf("se esperaban 4 pólizas, got %d", len(rows))
	}
	want := []string{"Póliza próxima", "Póliza anual", "Póliza sin fecha", "Póliza vieja"}
	for index, name := range want {
		if rows[index].ServiceName != name {
			t.Errorf("posición %d: esperado %q, got %q", index, name, rows[index].ServiceName)
		}
	}
}
