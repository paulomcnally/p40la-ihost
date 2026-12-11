package db

import "testing"

// TestMigrate075AutoClaims verifica la tabla auto_claims, la columna nullable
// auto_maintenances.claim_id, los checks y el down reversible (SPEC-187).
func TestMigrate075AutoClaims(t *testing.T) {
	database := openMigrateTest(t, "mig075")
	database.SetMaxOpenConns(1)
	if _, err := database.Exec(`PRAGMA foreign_keys = ON`); err != nil {
		t.Fatalf("activar foreign_keys: %v", err)
	}

	assertTableColumns(t, database, "auto_claims", []string{
		"id", "auto_id", "service_id", "coverage_type", "claim_number",
		"occurred_on", "submitted_on", "description", "status", "claimed_amount",
		"approved_amount", "currency_id", "resolved_on", "notes", "created_at", "updated_at",
	})
	assertTableColumns(t, database, "auto_maintenances", []string{"claim_id"})

	if _, err := database.Exec(`INSERT INTO autos (year, model, brand, color, placa) VALUES (2026, 'Hilux Demo', 'Toyota Demo', 'white', 'DEMO-001')`); err != nil {
		t.Fatalf("insertar auto: %v", err)
	}
	if _, err := database.Exec(`INSERT INTO services (scope, auto_id, name, currency_id, frequency, suggested_amount, active, icon_key, billing_type, is_recurring)
		VALUES ('auto', 1, 'Seguro Demo', 2, 'yearly', 100, 1, 'insurance', 'fixed', 1)`); err != nil {
		t.Fatalf("insertar servicio: %v", err)
	}
	if _, err := database.Exec(`INSERT INTO institutions (name) VALUES ('Taller Demo')`); err != nil {
		t.Fatalf("insertar institución: %v", err)
	}

	if _, err := database.Exec(`
		INSERT INTO auto_claims (auto_id, service_id, coverage_type, claim_number, occurred_on, submitted_on, description, status, claimed_amount, approved_amount, currency_id, resolved_on, notes)
		VALUES (1, 1, 'full_cover', 'SIN-DEMO-001', '2026-11-20', '2026-11-21', 'Daño demo', 'approved', 120000, 100000, 2, '2026-11-30', '')
	`); err != nil {
		t.Fatalf("insertar reclamo: %v", err)
	}
	if _, err := database.Exec(`
		INSERT INTO auto_maintenances (auto_id, performed_at, mileage, institution_id, description, currency_id, claim_id)
		VALUES (1, '2026-12-01', 45000, 1, 'Reparación demo', 2, 1)
	`); err != nil {
		t.Fatalf("insertar reparación vinculada: %v", err)
	}

	if _, err := database.Exec(`
		INSERT INTO auto_claims (auto_id, service_id, coverage_type, occurred_on, submitted_on, description, currency_id)
		VALUES (1, 1, 'todo_riesgo', '2026-11-20', '2026-11-21', 'Inválido', 2)
	`); err == nil {
		t.Fatal("el CHECK de coverage_type debería rechazar todo_riesgo")
	}
	if _, err := database.Exec(`
		INSERT INTO auto_claims (auto_id, service_id, coverage_type, occurred_on, submitted_on, description, status, currency_id)
		VALUES (1, 1, 'full_cover', '2026-11-20', '2026-11-21', 'Inválido', 'pending', 2)
	`); err == nil {
		t.Fatal("el CHECK de status debería rechazar pending")
	}
	if _, err := database.Exec(`
		INSERT INTO auto_claims (auto_id, service_id, coverage_type, occurred_on, submitted_on, description, currency_id, claimed_amount)
		VALUES (1, 1, 'full_cover', '2026-11-20', '2026-11-21', 'Inválido', 2, -1)
	`); err == nil {
		t.Fatal("el CHECK de claimed_amount debería rechazar negativos")
	}

	if _, err := database.Exec(`DELETE FROM auto_claims WHERE id = 1`); err != nil {
		t.Fatalf("borrar reclamo: %v", err)
	}
	var claimID *int64
	if err := database.QueryRow(`SELECT claim_id FROM auto_maintenances WHERE id = 1`).Scan(&claimID); err != nil {
		t.Fatalf("leer claim_id tras borrar: %v", err)
	}
	if claimID != nil {
		t.Fatalf("ON DELETE SET NULL debería dejar claim_id NULL, got %d", *claimID)
	}

	if _, err := database.Exec(`INSERT INTO auto_claims (auto_id, service_id, coverage_type, occurred_on, submitted_on, description, currency_id) VALUES (1, 1, 'full_cover', '2026-11-20', '2026-11-21', 'Demo', 2)`); err != nil {
		t.Fatalf("reinsertar reclamo: %v", err)
	}

	down, err := readMigrationFile(t, "0075_auto_claims.down.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := database.Exec(string(down)); err != nil {
		t.Fatalf("ejecutar down: %v", err)
	}
	assertTableRemoved(t, database, "auto_claims")
	if _, err := database.Query(`SELECT claim_id FROM auto_maintenances LIMIT 1`); err == nil {
		t.Fatal("auto_maintenances.claim_id debería desaparecer tras el down")
	}
}
