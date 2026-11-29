package db

import "testing"

func TestMigrate067EntityPhotos(t *testing.T) {
	database := openMigrateTest(t, "mig067")
	database.SetMaxOpenConns(1)
	assertTableColumns(t, database, "autos", []string{"photo_updated_at"})
	assertTableColumns(t, database, "homes", []string{"photo_updated_at"})

	if _, err := database.Exec("INSERT INTO autos (year, model, brand, color, placa) VALUES (2024, 'Hilux Demo', 'Toyota Demo', 'white', 'DEMO-067')"); err != nil {
		t.Fatal(err)
	}
	if _, err := database.Exec("INSERT INTO homes (name) VALUES ('Casa Demo')"); err != nil {
		t.Fatal(err)
	}
	if _, err := database.Exec("UPDATE autos SET photo_updated_at = CURRENT_TIMESTAMP WHERE id = 1"); err != nil {
		t.Fatalf("marcar foto del auto: %v", err)
	}
	if _, err := database.Exec("UPDATE homes SET photo_updated_at = CURRENT_TIMESTAMP WHERE id = 1"); err != nil {
		t.Fatalf("marcar foto del hogar: %v", err)
	}

	down, err := readMigrationFile(t, "0067_entity_photos.down.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := database.Exec(string(down)); err != nil {
		t.Fatalf("aplicar 0067 down: %v", err)
	}
	var columns int
	if err := database.QueryRow("SELECT COUNT(*) FROM pragma_table_info('autos') WHERE name = 'photo_updated_at'").Scan(&columns); err != nil {
		t.Fatal(err)
	}
	if columns != 0 {
		t.Fatalf("el down dejó %d columna de foto en autos", columns)
	}
	if err := database.QueryRow("SELECT COUNT(*) FROM pragma_table_info('homes') WHERE name = 'photo_updated_at'").Scan(&columns); err != nil {
		t.Fatal(err)
	}
	if columns != 0 {
		t.Fatalf("el down dejó %d columna de foto en homes", columns)
	}
}
