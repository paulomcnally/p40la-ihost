package db

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// TestMigrate064ServicesScope verifica el rebuild de services, el CHECK de
// exclusividad, la columna scope de instituciones y la reversibilidad del down
// con servicios de auto (SPEC-167 REQ-013).
func TestMigrate064ServicesScope(t *testing.T) {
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
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".up.sql") || strings.HasPrefix(entry.Name(), "0064_") {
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
		"INSERT INTO homes (name) VALUES ('Casa Demo')",
		"INSERT INTO institutions (name) VALUES ('Aseguradora Demo')",
		`INSERT INTO autos (year, model, brand, color, placa) VALUES (2024, 'Hilux Demo', 'Toyota Demo', 'white', 'DEMO-001')`,
		`INSERT INTO services (home_id, name, institution, currency_id, frequency, suggested_amount, active, icon_key, billing_type)
			VALUES (1, 'Seguro Demo', 'Aseguradora Demo', 1, 'yearly', 300, 1, 'insurance', 'fixed')`,
		`INSERT INTO bills (service_id, year, month, amount, status) VALUES (1, 2026, 11, 300, 'pending')`,
		`INSERT INTO service_cycles (service_id, sequence, start_date, end_date) VALUES (1, 1, '2026-01-01', '2026-12-31')`,
		`INSERT INTO auto_services (auto_id, service_id, coverage_type, policy_number, insurer_number)
			VALUES (1, 1, 'full_cover', 'POL-DEMO-001', 'ASE-DEMO-001')`,
	}
	for _, statement := range seed {
		if _, err := database.Exec(statement); err != nil {
			t.Fatalf("sembrar datos (%q): %v", statement, err)
		}
	}

	// Migrate aplica solo 0064 (las anteriores están registradas) y debe
	// soportar el rebuild con hijos existentes desactivando FKs en su conexión.
	if err := Migrate(database, "../../migrations"); err != nil {
		t.Fatalf("aplicar 0064 con Migrate: %v", err)
	}

	assertTableColumns(t, database, "services", []string{"scope", "home_id", "auto_id"})
	assertTableColumns(t, database, "institutions", []string{"scope"})

	var (
		count     int
		scope     string
		homeID    int64
		institute string
	)
	if err := database.QueryRow("SELECT COUNT(*) FROM services").Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("services: se esperaba 1 fila, got %d", count)
	}
	if err := database.QueryRow("SELECT scope, home_id FROM services WHERE id = 1").Scan(&scope, &homeID); err != nil {
		t.Fatal(err)
	}
	if scope != "home" || homeID != 1 {
		t.Fatalf("servicio existente = scope %q home_id %d, quiero home/1", scope, homeID)
	}
	if err := database.QueryRow("SELECT scope FROM institutions WHERE id = 1").Scan(&institute); err != nil {
		t.Fatal(err)
	}
	if institute != "both" {
		t.Fatalf("institución existente = %q, quiero both", institute)
	}

	// El default sigue siendo home y un servicio auto válido se acepta.
	if _, err := database.Exec(`
		INSERT INTO services (home_id, name, currency_id, frequency, suggested_amount, icon_key)
		VALUES (1, 'Servicio Default', 1, 'monthly', 10, 'other')
	`); err != nil {
		t.Fatalf("insertar servicio sin scope: %v", err)
	}
	var defaultScope string
	if err := database.QueryRow("SELECT scope FROM services WHERE name = 'Servicio Default'").Scan(&defaultScope); err != nil {
		t.Fatal(err)
	}
	if defaultScope != "home" {
		t.Fatalf("scope default = %q, quiero home", defaultScope)
	}
	if _, err := database.Exec(`
		INSERT INTO services (scope, auto_id, name, currency_id, frequency, suggested_amount, icon_key)
		VALUES ('auto', 1, 'Seguro Auto Demo', 1, 'yearly', 300, 'insurance')
	`); err != nil {
		t.Fatalf("insertar servicio auto: %v", err)
	}

	// El CHECK de exclusividad rechaza ambos casos inconsistentes.
	if _, err := database.Exec(`
		INSERT INTO services (scope, home_id, auto_id, name, currency_id, frequency, suggested_amount, icon_key)
		VALUES ('auto', 1, 1, 'Auto con casa', 1, 'monthly', 10, 'other')
	`); err == nil {
		t.Fatal("scope=auto con home_id debería fallar")
	}
	if _, err := database.Exec(`
		INSERT INTO services (scope, name, currency_id, frequency, suggested_amount, icon_key)
		VALUES ('home', 'Casa sin home', 1, 'monthly', 10, 'other')
	`); err == nil {
		t.Fatal("scope=home sin home_id debería fallar")
	}

	var fkViolations int
	if err := database.QueryRow("SELECT COUNT(*) FROM pragma_foreign_key_check").Scan(&fkViolations); err != nil {
		t.Fatal(err)
	}
	if fkViolations != 0 {
		t.Fatalf("foreign_key_check devolvió %d filas", fkViolations)
	}

	down, err := readMigrationFile(t, "0064_services_scope_institutions_scope.down.sql")
	if err != nil {
		t.Fatal(err)
	}
	applyMigrationWithFKOff(t, database, down, "0064 down")

	var columns int
	if err := database.QueryRow("SELECT COUNT(*) FROM pragma_table_info('services') WHERE name IN ('scope','auto_id')").Scan(&columns); err != nil {
		t.Fatal(err)
	}
	if columns != 0 {
		t.Fatalf("el down dejó %d columnas de ámbito en services", columns)
	}
	if err := database.QueryRow("SELECT COUNT(*) FROM pragma_table_info('institutions') WHERE name = 'scope'").Scan(&columns); err != nil {
		t.Fatal(err)
	}
	if columns != 0 {
		t.Fatal("el down dejó institutions.scope")
	}

	if err := database.QueryRow("SELECT COUNT(*) FROM services").Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 3 {
		t.Fatalf("down: se esperaban 3 servicios, got %d", count)
	}
	var autoHomeID sql.NullInt64
	if err := database.QueryRow("SELECT home_id FROM services WHERE name = 'Seguro Auto Demo'").Scan(&autoHomeID); err != nil {
		t.Fatal(err)
	}
	if !autoHomeID.Valid || autoHomeID.Int64 != 1 {
		t.Fatalf("down: el servicio auto quedó con home_id %v, quiero 1", autoHomeID)
	}
	if _, err := database.Exec(`
		INSERT INTO services (name, currency_id, frequency, suggested_amount, icon_key)
		VALUES ('Sin casa', 1, 'monthly', 10, 'other')
	`); err == nil {
		t.Fatal("down: home_id NOT NULL debería rechazar un servicio sin casa")
	}
}

func applyMigrationWithFKOff(t *testing.T, database *sql.DB, data []byte, label string) {
	t.Helper()
	ctx := context.Background()
	conn, err := database.Conn(ctx)
	if err != nil {
		t.Fatalf("abrir conexión %s: %v", label, err)
	}
	defer conn.Close()
	if _, err := conn.ExecContext(ctx, "PRAGMA foreign_keys=OFF"); err != nil {
		t.Fatalf("desactivar FKs %s: %v", label, err)
	}
	defer func() { _, _ = conn.ExecContext(context.Background(), "PRAGMA foreign_keys=ON") }()

	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		t.Fatalf("iniciar tx %s: %v", label, err)
	}
	if _, err := tx.Exec(string(data)); err != nil {
		_ = tx.Rollback()
		t.Fatalf("aplicar %s: %v", label, err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatalf("commit %s: %v", label, err)
	}
}
