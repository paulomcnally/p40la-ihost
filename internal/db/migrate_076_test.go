package db

import (
	"database/sql"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// TestMigrate076AutoClaimStatuses verifica el rebuild de auto_claims con el
// nuevo enum (SPEC-188): mapeo de datos, CHECK, índices, AUTOINCREMENT,
// vínculo con auto_maintenances y rollback reversible.
func TestMigrate076AutoClaimStatuses(t *testing.T) {
	dir := t.TempDir()
	database, err := sql.Open("sqlite", "file:"+filepath.Join(dir, "test.db")+"?_pragma=foreign_keys(1)")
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
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".up.sql") || strings.HasPrefix(entry.Name(), "0076_") {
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

	seed := []string{
		`INSERT INTO autos (year, model, brand, color, placa) VALUES (2026, 'Hilux Demo', 'Toyota Demo', 'white', 'DEMO-001')`,
		`INSERT INTO services (scope, auto_id, name, currency_id, frequency, suggested_amount, active, icon_key, billing_type, is_recurring)
			VALUES ('auto', 1, 'Seguro Demo', 2, 'yearly', 100, 1, 'insurance', 'fixed', 1)`,
		`INSERT INTO institutions (name) VALUES ('Taller Demo')`,
		`INSERT INTO auto_claims (auto_id, service_id, coverage_type, claim_number, occurred_on, submitted_on, description, status, claimed_amount, approved_amount, currency_id, resolved_on, notes)
			VALUES (1, 1, 'full_cover', 'SIN-DEMO-001', '2026-11-20', '2026-11-21', 'Daño demo', 'submitted', 120000, 0, 2, NULL, '')`,
		`INSERT INTO auto_claims (auto_id, service_id, coverage_type, claim_number, occurred_on, submitted_on, description, status, claimed_amount, approved_amount, currency_id, resolved_on, notes)
			VALUES (1, 1, 'full_cover', 'SIN-DEMO-002', '2026-11-22', '2026-11-23', 'Daño demo', 'approved', 120000, 100000, 2, '2026-11-30', '')`,
		`INSERT INTO auto_claims (auto_id, service_id, coverage_type, claim_number, occurred_on, submitted_on, description, status, claimed_amount, approved_amount, currency_id, resolved_on, notes)
			VALUES (1, 1, 'full_cover', 'SIN-DEMO-003', '2026-11-24', '2026-11-25', 'Daño demo', 'rejected', 120000, 0, 2, '2026-11-30', '')`,
		// Fila que se borra para comprobar que el contador de AUTOINCREMENT se conserva.
		`INSERT INTO auto_claims (auto_id, service_id, coverage_type, claim_number, occurred_on, submitted_on, description, status, claimed_amount, approved_amount, currency_id, resolved_on, notes)
			VALUES (1, 1, 'full_cover', 'SIN-DEMO-004', '2026-11-26', '2026-11-27', 'Daño demo', 'submitted', 120000, 0, 2, NULL, '')`,
		`DELETE FROM auto_claims WHERE id = 4`,
		`INSERT INTO auto_maintenances (auto_id, performed_at, mileage, institution_id, description, currency_id, claim_id)
			VALUES (1, '2026-12-01', 45000, 1, 'Reparación demo', 2, 2)`,
	}
	for _, statement := range seed {
		if _, err := database.Exec(statement); err != nil {
			t.Fatalf("sembrar datos (%q): %v", statement, err)
		}
	}

	if err := Migrate(database, "../../migrations"); err != nil {
		t.Fatalf("aplicar 0076 con Migrate: %v", err)
	}
	if _, err := database.Exec(`PRAGMA foreign_keys = ON`); err != nil {
		t.Fatalf("reactivar foreign_keys: %v", err)
	}

	statuses := map[int64]string{}
	rows, err := database.Query(`SELECT id, status FROM auto_claims ORDER BY id`)
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var id int64
		var status string
		if err := rows.Scan(&id, &status); err != nil {
			t.Fatal(err)
		}
		statuses[id] = status
	}
	rows.Close()
	if statuses[1] != "in_progress" || statuses[2] != "approved" || statuses[3] != "cancelled" {
		t.Fatalf("mapeo de estados inesperado: %+v", statuses)
	}

	if _, err := database.Exec(`INSERT INTO auto_claims (auto_id, service_id, coverage_type, occurred_on, submitted_on, description, status, currency_id)
		VALUES (1, 1, 'full_cover', '2026-11-20', '2026-11-21', 'Inválido', 'submitted', 2)`); err == nil {
		t.Fatal("el CHECK nuevo debería rechazar submitted")
	}
	if _, err := database.Exec(`INSERT INTO auto_claims (auto_id, service_id, coverage_type, occurred_on, submitted_on, description, status, currency_id)
		VALUES (1, 1, 'full_cover', '2026-11-20', '2026-11-21', 'Inválido', 'rejected', 2)`); err == nil {
		t.Fatal("el CHECK nuevo debería rechazar rejected")
	}

	for _, index := range []string{"idx_auto_claims_auto_date", "idx_auto_claims_service"} {
		var count int
		if err := database.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type='index' AND name=?`, index).Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count != 1 {
			t.Fatalf("índice %s ausente", index)
		}
	}

	var claimID *int64
	if err := database.QueryRow(`SELECT claim_id FROM auto_maintenances WHERE id = 1`).Scan(&claimID); err != nil {
		t.Fatalf("leer claim_id: %v", err)
	}
	if claimID == nil || *claimID != 2 {
		t.Fatalf("el vínculo claim_id se perdió: %+v", claimID)
	}

	var seq int64
	if err := database.QueryRow(`SELECT seq FROM sqlite_sequence WHERE name = 'auto_claims'`).Scan(&seq); err != nil {
		t.Fatalf("leer sqlite_sequence: %v", err)
	}
	if seq != 3 {
		t.Fatalf("sqlite_sequence esperado 3, got %d", seq)
	}

	result, err := database.Exec(`INSERT INTO auto_claims (auto_id, service_id, coverage_type, occurred_on, submitted_on, description, currency_id)
		VALUES (1, 1, 'full_cover', '2026-11-28', '2026-11-29', 'Reclamo demo', 2)`)
	if err != nil {
		t.Fatalf("insertar reclamo nuevo: %v", err)
	}
	newID, _ := result.LastInsertId()
	if newID != 4 {
		t.Fatalf("AUTOINCREMENT esperado 4, got %d", newID)
	}
	var newStatus string
	if err := database.QueryRow(`SELECT status FROM auto_claims WHERE id = 4`).Scan(&newStatus); err != nil {
		t.Fatal(err)
	}
	if newStatus != "in_progress" {
		t.Fatalf("estado por defecto esperado in_progress, got %q", newStatus)
	}

	down, err := readMigrationFile(t, "0076_auto_claim_statuses.down.sql")
	if err != nil {
		t.Fatal(err)
	}
	applyMigrationWithFKOff(t, database, down, "0076 down")
	if _, err := database.Exec(`PRAGMA foreign_keys = ON`); err != nil {
		t.Fatalf("reactivar foreign_keys tras down: %v", err)
	}

	statuses = map[int64]string{}
	rows, err = database.Query(`SELECT id, status FROM auto_claims ORDER BY id`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		var status string
		if err := rows.Scan(&id, &status); err != nil {
			t.Fatal(err)
		}
		statuses[id] = status
	}
	if statuses[1] != "submitted" || statuses[2] != "approved" || statuses[3] != "rejected" || statuses[4] != "submitted" {
		t.Fatalf("mapeo inverso inesperado: %+v", statuses)
	}
	if _, err := database.Exec(`INSERT INTO auto_claims (auto_id, service_id, coverage_type, occurred_on, submitted_on, description, status, currency_id)
		VALUES (1, 1, 'full_cover', '2026-11-20', '2026-11-21', 'Inválido', 'in_progress', 2)`); err == nil {
		t.Fatal("el CHECK viejo debería rechazar in_progress")
	}
	if err := database.QueryRow(`SELECT claim_id FROM auto_maintenances WHERE id = 1`).Scan(&claimID); err != nil {
		t.Fatalf("leer claim_id tras down: %v", err)
	}
	if claimID == nil || *claimID != 2 {
		t.Fatalf("el vínculo claim_id se perdió en el down: %+v", claimID)
	}
}
