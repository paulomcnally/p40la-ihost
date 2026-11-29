package db

import "testing"

func TestMigrate065AutoRentals(t *testing.T) {
	database := openMigrateTest(t, "mig065")
	database.SetMaxOpenConns(1)

	if _, err := database.Exec("PRAGMA foreign_keys = ON"); err != nil {
		t.Fatalf("activar foreign_keys: %v", err)
	}
	assertTableColumns(t, database, "auto_rentals", []string{
		"id", "auto_id", "start_date", "end_date", "daily_amount", "currency_id",
		"status", "tenant", "notes", "paid_at", "created_at", "updated_at",
	})

	if _, err := database.Exec("INSERT INTO autos (year, model, brand, color, placa) VALUES (2024, 'Hilux Demo', 'Toyota Demo', 'white', 'DEMO-001')"); err != nil {
		t.Fatal(err)
	}
	if _, err := database.Exec(`
		INSERT INTO auto_rentals (auto_id, start_date, end_date, daily_amount, currency_id, status, tenant)
		VALUES (1, '2026-01-30', '2026-02-02', 100, 1, 'paid', 'Cliente Demo')
	`); err != nil {
		t.Fatalf("insertar alquiler: %v", err)
	}
	if _, err := database.Exec(`
		INSERT INTO auto_rentals (auto_id, start_date, end_date, daily_amount, currency_id)
		VALUES (1, '2026-02-05', '2026-02-01', 100, 1)
	`); err == nil {
		t.Fatal("end_date anterior a start_date debería fallar")
	}
	if _, err := database.Exec(`
		INSERT INTO auto_rentals (auto_id, start_date, end_date, daily_amount, currency_id, status)
		VALUES (1, '2026-02-01', '2026-02-02', 100, 1, 'broken')
	`); err == nil {
		t.Fatal("status inválido debería fallar")
	}

	down, err := readMigrationFile(t, "0065_auto_rentals.down.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := database.Exec(string(down)); err != nil {
		t.Fatalf("aplicar 0065 down: %v", err)
	}
	assertTableRemoved(t, database, "auto_rentals")
}
