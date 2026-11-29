package db

import "testing"

func TestMigrate068AutoInspectionIgnored(t *testing.T) {
	database := openMigrateTest(t, "mig068")
	database.SetMaxOpenConns(1)

	down, err := readMigrationFile(t, "0068_auto_inspection_ignored.down.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := database.Exec(string(down)); err != nil {
		t.Fatalf("aplicar 0068 down como esquema previo: %v", err)
	}

	if _, err := database.Exec("INSERT INTO autos (id, year, model, brand, color, placa) VALUES (1, 2024, 'Hilux Demo', 'Toyota Demo', 'white', 'DEMO-001')"); err != nil {
		t.Fatal(err)
	}
	if _, err := database.Exec("INSERT INTO institutions (id, name) VALUES (1, 'Centro Demo')"); err != nil {
		t.Fatal(err)
	}
	if _, err := database.Exec(`
		INSERT INTO auto_inspections
			(id, auto_id, performed_at, inspection_year, institution_id, result, notes, amount, currency_id)
		VALUES
			(3, 1, '2026-01-20', 2026, 1, 'approved', 'demo: aprobada', 40, 1),
			(7, 1, '2025-01-10', 2025, 1, 'rejected', 'demo: rechazada', 0, NULL)
	`); err != nil {
		t.Fatalf("insertar filas previas: %v", err)
	}

	up, err := readMigrationFile(t, "0068_auto_inspection_ignored.up.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := database.Exec(string(up)); err != nil {
		t.Fatalf("aplicar 0068 up: %v", err)
	}

	var count int
	if err := database.QueryRow("SELECT COUNT(*) FROM auto_inspections").Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 2 {
		t.Fatalf("filas preservadas: esperado 2, got %d", count)
	}
	var notes string
	var amount float64
	var currencyID *int64
	if err := database.QueryRow(`
		SELECT notes, amount, currency_id FROM auto_inspections WHERE id = 3
	`).Scan(&notes, &amount, &currencyID); err != nil {
		t.Fatal(err)
	}
	if notes != "demo: aprobada" || amount != 40 || currencyID == nil || *currencyID != 1 {
		t.Fatalf("fila aprobada alterada: notes=%q amount=%v currency=%v", notes, amount, currencyID)
	}

	if _, err := database.Exec(`
		INSERT INTO auto_inspections
			(auto_id, performed_at, inspection_year, institution_id, result, notes, amount, currency_id)
		VALUES (1, NULL, 2024, NULL, 'ignored', 'demo: sin comprobante', 0, NULL)
	`); err != nil {
		t.Fatalf("insertar ignorado: %v", err)
	}
	var ignoredID int64
	if err := database.QueryRow("SELECT MAX(id) FROM auto_inspections").Scan(&ignoredID); err != nil {
		t.Fatal(err)
	}
	if ignoredID != 8 {
		t.Fatalf("sqlite_sequence: esperado id 8, got %d", ignoredID)
	}

	if _, err := database.Exec(`
		INSERT INTO auto_inspections
			(auto_id, performed_at, inspection_year, institution_id, result, notes, amount, currency_id)
		VALUES (1, NULL, 2024, NULL, 'ignored', 'demo: duplicado', 0, NULL)
	`); err == nil {
		t.Fatal("el índice único parcial debe rechazar un ignorado duplicado")
	}

	if _, err := database.Exec(`
		INSERT INTO auto_inspections
			(auto_id, performed_at, inspection_year, institution_id, result, notes, amount, currency_id)
		VALUES (1, '2026-01-20', 2026, NULL, 'approved', 'demo: sin centro', 0, NULL)
	`); err == nil {
		t.Fatal("una aprobada sin institución debe fallar el CHECK")
	}

	if _, err := database.Exec(`
		INSERT INTO auto_inspections
			(auto_id, performed_at, inspection_year, institution_id, result, notes, amount, currency_id)
		VALUES (1, NULL, 2025, NULL, 'ignored', 'demo: con costo', 10, NULL)
	`); err == nil {
		t.Fatal("un ignorado con costo debe fallar el CHECK")
	}

	if rows, err := database.Query("PRAGMA foreign_key_check"); err != nil {
		t.Fatalf("foreign_key_check: %v", err)
	} else {
		defer rows.Close()
		if rows.Next() {
			t.Fatal("foreign_key_check devolvió filas")
		}
	}

	if _, err := database.Exec(string(down)); err != nil {
		t.Fatalf("aplicar 0068 down: %v", err)
	}
	if err := database.QueryRow("SELECT COUNT(*) FROM auto_inspections WHERE result = 'ignored'").Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("el down debe eliminar los ignorados, quedan %d", count)
	}
	if err := database.QueryRow("SELECT COUNT(*) FROM auto_inspections").Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 2 {
		t.Fatalf("el down debe preservar las filas normales, got %d", count)
	}
	if _, err := database.Exec(`
		INSERT INTO auto_inspections
			(auto_id, performed_at, inspection_year, institution_id, result, notes, amount)
		VALUES (1, NULL, 2024, NULL, 'ignored', 'demo: no permitido', 0)
	`); err == nil {
		t.Fatal("el esquema viejo no debe aceptar ignorados")
	}
}
