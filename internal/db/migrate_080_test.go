package db

import "testing"

// TestMigrate080AutoMileageLogNote verifica note y photo_updated_at, la
// compatibilidad con registros legados y el down reversible (SPEC-193).
func TestMigrate080AutoMileageLogNote(t *testing.T) {
	database := openMigrateTest(t, "mig080")
	database.SetMaxOpenConns(1)
	if _, err := database.Exec(`PRAGMA foreign_keys = ON`); err != nil {
		t.Fatalf("activar foreign_keys: %v", err)
	}

	assertTableColumns(t, database, "auto_mileage_logs", []string{
		"id", "auto_id", "mileage", "recorded_at", "fuel_level", "note", "photo_updated_at", "created_at", "updated_at",
	})

	if _, err := database.Exec(`INSERT INTO autos (year, model, brand, color, placa, fuel_type, vehicle_type) VALUES (2024, 'Hilux Demo', 'Toyota Demo', 'white', 'DEMO-001', 'diesel', 'car')`); err != nil {
		t.Fatalf("insertar auto: %v", err)
	}
	if _, err := database.Exec(`
		INSERT INTO auto_mileage_logs (auto_id, mileage, recorded_at)
		VALUES (1, 15200, '2026-12-20T09:30')
	`); err != nil {
		t.Fatalf("insertar registro legado sin note: %v", err)
	}
	var note *string
	var photo *string
	if err := database.QueryRow(`SELECT note, photo_updated_at FROM auto_mileage_logs WHERE id = 1`).Scan(&note, &photo); err != nil {
		t.Fatalf("leer registro legado: %v", err)
	}
	if note != nil || photo != nil {
		t.Fatalf("el registro legado debería tener note y photo_updated_at NULL: %v %v", note, photo)
	}
	if _, err := database.Exec(`UPDATE auto_mileage_logs SET note = 'Demo: comentario' WHERE id = 1`); err != nil {
		t.Fatalf("actualizar note: %v", err)
	}

	down, err := readMigrationFile(t, "0080_auto_mileage_log_note.down.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := database.Exec(string(down)); err != nil {
		t.Fatalf("ejecutar down: %v", err)
	}
	if _, err := database.Query(`SELECT note FROM auto_mileage_logs LIMIT 1`); err == nil {
		t.Fatal("auto_mileage_logs.note debería desaparecer tras el down")
	}
	if _, err := database.Query(`SELECT photo_updated_at FROM auto_mileage_logs LIMIT 1`); err == nil {
		t.Fatal("auto_mileage_logs.photo_updated_at debería desaparecer tras el down")
	}
	var remaining int
	if err := database.QueryRow(`SELECT COUNT(*) FROM auto_mileage_logs`).Scan(&remaining); err != nil || remaining != 1 {
		t.Fatalf("el down debe conservar los registros: %v remaining=%d", err, remaining)
	}
}
