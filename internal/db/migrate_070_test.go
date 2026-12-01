package db

import "testing"

// TestMigrate070AutoFuelLogs verifica la columna fuel_type, la categoría de
// gasolineras, la tabla de cargas y el down reversible (SPEC-175).
func TestMigrate070AutoFuelLogs(t *testing.T) {
	database := openMigrateTest(t, "mig070")
	database.SetMaxOpenConns(1)
	if _, err := database.Exec(`PRAGMA foreign_keys = ON`); err != nil {
		t.Fatalf("activar foreign_keys: %v", err)
	}

	assertTableColumns(t, database, "autos", []string{
		"id", "year", "model", "brand", "color", "icon", "motor", "chasis",
		"vin", "placa", "fuel_type", "created_at", "updated_at", "photo_updated_at",
	})
	assertTableColumns(t, database, "auto_fuel_logs", []string{
		"id", "auto_id", "filled_on", "fuel_type", "quantity", "unit",
		"amount", "currency_id", "institution_id", "created_at", "updated_at",
	})

	var categoryID int64
	if err := database.QueryRow(`SELECT id FROM institution_categories WHERE key = 'gas_station'`).Scan(&categoryID); err != nil {
		t.Fatalf("categoría gas_station: %v", err)
	}

	if _, err := database.Exec(`INSERT INTO institutions (name, category_id, scope) VALUES ('Gasolinera Demo', ?, 'auto')`, categoryID); err != nil {
		t.Fatalf("insertar gasolinera: %v", err)
	}
	if _, err := database.Exec(`INSERT INTO autos (year, model, brand, color, placa, fuel_type) VALUES (2024, 'Hilux Demo', 'Toyota Demo', 'white', 'DEMO-001', 'diesel')`); err != nil {
		t.Fatalf("insertar auto: %v", err)
	}
	if _, err := database.Exec(`
		INSERT INTO auto_fuel_logs (auto_id, filled_on, fuel_type, quantity, unit, amount, currency_id, institution_id)
		VALUES (1, '2026-11-15', 'diesel', 40, 'liters', 45.5, 1, 1)
	`); err != nil {
		t.Fatalf("insertar carga: %v", err)
	}
	if _, err := database.Exec(`
		INSERT INTO auto_fuel_logs (auto_id, filled_on, fuel_type, quantity, unit, amount, currency_id, institution_id)
		VALUES (1, '2026-11-16', 'nafta', 40, 'liters', 45.5, 1, 1)
	`); err == nil {
		t.Fatal("el CHECK de fuel_type debería rechazar nafta")
	}
	if _, err := database.Exec(`
		INSERT INTO auto_fuel_logs (auto_id, filled_on, fuel_type, quantity, unit, amount, currency_id, institution_id)
		VALUES (1, '2026-11-16', 'diesel', 0, 'liters', 45.5, 1, 1)
	`); err == nil {
		t.Fatal("el CHECK de quantity debería rechazar cero")
	}

	down, err := readMigrationFile(t, "0070_auto_fuel_logs.down.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := database.Exec(string(down)); err != nil {
		t.Fatalf("ejecutar down: %v", err)
	}
	if _, err := database.Query(`SELECT fuel_type FROM autos LIMIT 1`); err == nil {
		t.Fatal("autos.fuel_type debería desaparecer tras el down")
	}
	if _, err := database.Query(`SELECT * FROM auto_fuel_logs LIMIT 1`); err == nil {
		t.Fatal("auto_fuel_logs debería desaparecer tras el down")
	}
	var remaining int
	if err := database.QueryRow(`SELECT COUNT(*) FROM institution_categories WHERE key = 'gas_station'`).Scan(&remaining); err != nil {
		t.Fatal(err)
	}
	if remaining != 1 {
		t.Fatalf("la categoría en uso debería conservarse, quedan %d", remaining)
	}
}
