package db

import "testing"

// TestMigrate079AutoMileageLogs verifica fuel_bars, la tabla auto_mileage_logs,
// sus CHECKs y el down reversible (SPEC-192).
func TestMigrate079AutoMileageLogs(t *testing.T) {
	database := openMigrateTest(t, "mig079")
	database.SetMaxOpenConns(1)
	if _, err := database.Exec(`PRAGMA foreign_keys = ON`); err != nil {
		t.Fatalf("activar foreign_keys: %v", err)
	}

	assertTableColumns(t, database, "autos", []string{
		"id", "year", "model", "brand", "color", "icon", "motor", "chasis",
		"vin", "placa", "fuel_type", "vehicle_type", "created_at", "updated_at", "photo_updated_at", "fuel_bars",
	})
	assertTableColumns(t, database, "auto_mileage_logs", []string{
		"id", "auto_id", "mileage", "recorded_at", "fuel_level", "created_at", "updated_at",
	})

	if _, err := database.Exec(`INSERT INTO autos (year, model, brand, color, placa, fuel_type, vehicle_type) VALUES (2024, 'Hilux Demo', 'Toyota Demo', 'white', 'DEMO-001', 'diesel', 'car')`); err != nil {
		t.Fatalf("insertar auto legado: %v", err)
	}
	if _, err := database.Exec(`UPDATE autos SET fuel_bars = 1 WHERE id = 1`); err == nil {
		t.Fatal("el CHECK de fuel_bars debería rechazar 1")
	}
	if _, err := database.Exec(`UPDATE autos SET fuel_bars = 21 WHERE id = 1`); err == nil {
		t.Fatal("el CHECK de fuel_bars debería rechazar 21")
	}
	if _, err := database.Exec(`UPDATE autos SET fuel_bars = 8 WHERE id = 1`); err != nil {
		t.Fatalf("configurar fuel_bars: %v", err)
	}
	if _, err := database.Exec(`
		INSERT INTO auto_mileage_logs (auto_id, mileage, recorded_at, fuel_level)
		VALUES (1, 15200, '2026-12-20T09:30', 4.5)
	`); err != nil {
		t.Fatalf("insertar registro: %v", err)
	}
	if _, err := database.Exec(`
		INSERT INTO auto_mileage_logs (auto_id, mileage, recorded_at, fuel_level)
		VALUES (1, 0, '2026-12-20T09:30', 4.5)
	`); err == nil {
		t.Fatal("el CHECK de mileage debería rechazar cero")
	}
	if _, err := database.Exec(`
		INSERT INTO auto_mileage_logs (auto_id, mileage, recorded_at, fuel_level)
		VALUES (1, 15300, '2026-12-21T09:30', 0.5)
	`); err == nil {
		t.Fatal("el CHECK de fuel_level debería rechazar 0.5")
	}

	down, err := readMigrationFile(t, "0079_auto_mileage_logs.down.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := database.Exec(string(down)); err != nil {
		t.Fatalf("ejecutar down: %v", err)
	}
	if _, err := database.Query(`SELECT fuel_bars FROM autos LIMIT 1`); err == nil {
		t.Fatal("autos.fuel_bars debería desaparecer tras el down")
	}
	if _, err := database.Query(`SELECT * FROM auto_mileage_logs LIMIT 1`); err == nil {
		t.Fatal("auto_mileage_logs debería desaparecer tras el down")
	}
	var remaining int
	if err := database.QueryRow(`SELECT COUNT(*) FROM autos`).Scan(&remaining); err != nil || remaining != 1 {
		t.Fatalf("el down debe conservar los autos: %v remaining=%d", err, remaining)
	}
}
