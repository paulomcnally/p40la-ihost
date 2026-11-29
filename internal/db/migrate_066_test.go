package db

import "testing"

func TestMigrate066AutoInspectionCost(t *testing.T) {
	database := openMigrateTest(t, "mig066")
	database.SetMaxOpenConns(1)
	assertTableColumns(t, database, "auto_inspections", []string{"amount", "currency_id"})

	if _, err := database.Exec("INSERT INTO autos (year, model, brand, color, placa) VALUES (2024, 'Hilux Demo', 'Toyota Demo', 'white', 'DEMO-001')"); err != nil {
		t.Fatal(err)
	}
	if _, err := database.Exec("INSERT INTO institutions (name) VALUES ('Centro Demo')"); err != nil {
		t.Fatal(err)
	}
	if _, err := database.Exec(`
		INSERT INTO auto_inspections (auto_id, performed_at, inspection_year, institution_id, result, amount, currency_id)
		VALUES (1, '2026-01-20', 2026, 1, 'approved', 40, 1)
	`); err != nil {
		t.Fatalf("insertar inspección con costo: %v", err)
	}
	if _, err := database.Exec(`
		INSERT INTO auto_inspections (auto_id, performed_at, inspection_year, institution_id, result, amount)
		VALUES (1, '2026-01-21', 2026, 1, 'approved', -1)
	`); err == nil {
		t.Fatal("amount negativo debería fallar")
	}

	// SPEC-169: 0068 reconstruye la tabla con un CHECK que referencia
	// currency_id; para probar el down de 0066 hay que revertir 0068 primero.
	down068, err := readMigrationFile(t, "0068_auto_inspection_ignored.down.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := database.Exec(string(down068)); err != nil {
		t.Fatalf("aplicar 0068 down antes de 0066: %v", err)
	}
	down, err := readMigrationFile(t, "0066_auto_inspection_cost.down.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := database.Exec(string(down)); err != nil {
		t.Fatalf("aplicar 0066 down: %v", err)
	}
	var columns int
	if err := database.QueryRow("SELECT COUNT(*) FROM pragma_table_info('auto_inspections') WHERE name IN ('amount','currency_id')").Scan(&columns); err != nil {
		t.Fatal(err)
	}
	if columns != 0 {
		t.Fatalf("el down dejó %d columnas de costo", columns)
	}
}
