package db

import (
	"database/sql"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// TestMigrate078AutoVehicleType verifica la migración de clasificación de
// vehículos (SPEC-191): default car en filas existentes, CHECK del enum y
// rollback reversible.
func TestMigrate078AutoVehicleType(t *testing.T) {
	dir := t.TempDir()
	database, err := sql.Open("sqlite", "file:"+filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { database.Close() })

	entries, err := os.ReadDir("../../migrations")
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".up.sql") || strings.HasPrefix(entry.Name(), "0078_") {
			continue
		}
		names = append(names, entry.Name())
	}
	sort.Strings(names)
	if _, err := database.Exec(`
		CREATE TABLE schema_migrations (
			version TEXT PRIMARY KEY,
			applied_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)
	`); err != nil {
		t.Fatal(err)
	}
	for _, name := range names {
		data, err := os.ReadFile(filepath.Join("../../migrations", name))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := database.Exec(string(data)); err != nil {
			t.Fatalf("aplicar %s: %v", name, err)
		}
		if _, err := database.Exec("INSERT INTO schema_migrations (version) VALUES (?)", name); err != nil {
			t.Fatal(err)
		}
	}

	// Filas legadas antes de la migración.
	for _, statement := range []string{
		`INSERT INTO autos (year, model, brand, color, placa) VALUES (2024, 'Modelo Demo 1', 'Marca Demo', 'white', 'DEMO-001')`,
		`INSERT INTO autos (year, model, brand, color, placa) VALUES (2025, 'Modelo Demo 2', 'Marca Demo', 'black', 'DEMO-002')`,
	} {
		if _, err := database.Exec(statement); err != nil {
			t.Fatalf("sembrar auto: %v", err)
		}
	}

	if err := Migrate(database, "../../migrations"); err != nil {
		t.Fatalf("aplicar 0078 con Migrate: %v", err)
	}

	rows, err := database.Query(`SELECT vehicle_type FROM autos ORDER BY id`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	count := 0
	for rows.Next() {
		var vehicleType string
		if err := rows.Scan(&vehicleType); err != nil {
			t.Fatal(err)
		}
		if vehicleType != "car" {
			t.Fatalf("backfill esperado car, got %q", vehicleType)
		}
		count++
	}
	if count != 2 {
		t.Fatalf("filas esperadas 2, got %d", count)
	}

	if _, err := database.Exec(`UPDATE autos SET vehicle_type = 'bicycle' WHERE id = 1`); err != nil {
		t.Fatalf("actualizar tipo válido: %v", err)
	}
	if _, err := database.Exec(`UPDATE autos SET vehicle_type = 'plane' WHERE id = 1`); err == nil {
		t.Fatal("el CHECK debe rechazar un tipo desconocido")
	}
	var integrity string
	if err := database.QueryRow(`PRAGMA integrity_check`).Scan(&integrity); err != nil {
		t.Fatal(err)
	}
	if integrity != "ok" {
		t.Fatalf("integrity_check: %s", integrity)
	}

	down, err := os.ReadFile("../../migrations/0078_add_auto_vehicle_type.down.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := database.Exec(string(down)); err != nil {
		t.Fatalf("rollback 0078: %v", err)
	}
	var columns int
	if err := database.QueryRow(`SELECT COUNT(*) FROM pragma_table_info('autos') WHERE name = 'vehicle_type'`).Scan(&columns); err != nil {
		t.Fatal(err)
	}
	if columns != 0 {
		t.Fatal("el rollback debe eliminar la columna vehicle_type")
	}
	var autos int
	if err := database.QueryRow(`SELECT COUNT(*) FROM autos`).Scan(&autos); err != nil {
		t.Fatal(err)
	}
	if autos != 2 {
		t.Fatalf("el rollback no debe borrar filas: %d", autos)
	}
}
