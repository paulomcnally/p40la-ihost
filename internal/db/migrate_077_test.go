package db

import (
	"database/sql"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// TestMigrate077AutoClaimEvents verifica la migración aditiva de eventos y
// evidencia de reclamos (SPEC-189): tablas, índices, CHECK, cascade y rollback.
func TestMigrate077AutoClaimEvents(t *testing.T) {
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
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".up.sql") || strings.HasPrefix(entry.Name(), "0077_") {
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

	var currencyID int64
	if err := database.QueryRow(`SELECT id FROM currencies LIMIT 1`).Scan(&currencyID); err != nil {
		t.Fatalf("moneda demo: %v", err)
	}
	seed := []string{
		`INSERT INTO autos (year, model, brand, color, placa) VALUES (2026, 'Hilux Demo', 'Toyota Demo', 'white', 'DEMO-001')`,
		`INSERT INTO services (scope, auto_id, name, currency_id, frequency, suggested_amount, active, icon_key, billing_type, is_recurring)
			VALUES ('auto', 1, 'Seguro Demo', ` + strconv.FormatInt(currencyID, 10) + `, 'yearly', 100, 1, 'insurance', 'fixed', 1)`,
		`INSERT INTO auto_claims (auto_id, service_id, coverage_type, claim_number, occurred_on, submitted_on, description, status, claimed_amount, approved_amount, currency_id, resolved_on, notes)
			VALUES (1, 1, 'full_cover', 'SIN-DEMO-001', '2026-11-20', '2026-11-21', 'Daño demo', 'in_progress', 0, 0, ` + strconv.FormatInt(currencyID, 10) + `, NULL, '')`,
	}
	for _, statement := range seed {
		if _, err := database.Exec(statement); err != nil {
			t.Fatalf("sembrar datos (%q): %v", statement, err)
		}
	}

	if err := Migrate(database, "../../migrations"); err != nil {
		t.Fatalf("aplicar 0077 con Migrate: %v", err)
	}
	if _, err := database.Exec(`PRAGMA foreign_keys = ON`); err != nil {
		t.Fatalf("reactivar foreign_keys: %v", err)
	}

	for _, table := range []string{"auto_claim_events", "auto_claim_event_attachments"} {
		var count int
		if err := database.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name=?`, table).Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count != 1 {
			t.Fatalf("tabla %s ausente", table)
		}
	}
	for _, index := range []string{
		"idx_auto_claim_events_claim_date",
		"idx_auto_claim_event_attachments_event",
		"idx_auto_claim_event_attachments_dedupe",
	} {
		var count int
		if err := database.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type='index' AND name=?`, index).Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count != 1 {
			t.Fatalf("índice %s ausente", index)
		}
	}

	if _, err := database.Exec(`INSERT INTO auto_claim_events (claim_id, event_on, title, description)
		VALUES (1, '2026-11-25', 'Taller Demo', 'Cotización')`); err != nil {
		t.Fatalf("insertar evento: %v", err)
	}
	if _, err := database.Exec(`INSERT INTO auto_claim_event_attachments (event_id, media_type, file_name, mime_type, size_bytes, sha256)
		VALUES (1, 'image', 'foto-demo-01.jpg', 'image/jpeg', 120, 'aaaa')`); err != nil {
		t.Fatalf("insertar evidencia: %v", err)
	}
	if _, err := database.Exec(`INSERT INTO auto_claim_event_attachments (event_id, media_type, file_name, mime_type, size_bytes, sha256)
		VALUES (1, 'audio', 'audio-demo.mp3', 'audio/mpeg', 120, 'bbbb')`); err == nil {
		t.Fatal("el CHECK de media_type debería rechazar audio")
	}
	if _, err := database.Exec(`INSERT INTO auto_claim_event_attachments (event_id, media_type, file_name, mime_type, size_bytes, sha256)
		VALUES (1, 'image', 'foto-demo-02.jpg', 'image/jpeg', 0, 'cccc')`); err == nil {
		t.Fatal("el CHECK de size_bytes debería rechazar 0")
	}
	if _, err := database.Exec(`INSERT INTO auto_claim_event_attachments (event_id, media_type, file_name, mime_type, size_bytes, sha256)
		VALUES (1, 'image', 'foto-demo-copia.jpg', 'image/jpeg', 120, 'aaaa')`); err == nil {
		t.Fatal("el índice único debería rechazar el sha256 duplicado")
	}

	if _, err := database.Exec(`PRAGMA foreign_key_check`); err != nil {
		t.Fatalf("foreign_key_check: %v", err)
	}

	if _, err := database.Exec(`DELETE FROM auto_claims WHERE id = 1`); err != nil {
		t.Fatalf("borrar reclamo: %v", err)
	}
	var events int
	if err := database.QueryRow(`SELECT COUNT(*) FROM auto_claim_events`).Scan(&events); err != nil {
		t.Fatal(err)
	}
	if events != 0 {
		t.Fatalf("cascade de eventos: quedan %d", events)
	}
	var attachments int
	if err := database.QueryRow(`SELECT COUNT(*) FROM auto_claim_event_attachments`).Scan(&attachments); err != nil {
		t.Fatal(err)
	}
	if attachments != 0 {
		t.Fatalf("cascade de evidencia: quedan %d", attachments)
	}

	down, err := os.ReadFile("../../migrations/0077_auto_claim_events.down.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := database.Exec(string(down)); err != nil {
		t.Fatalf("rollback 0077: %v", err)
	}
	for _, table := range []string{"auto_claim_events", "auto_claim_event_attachments"} {
		var count int
		if err := database.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name=?`, table).Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count != 0 {
			t.Fatalf("la tabla %s debía eliminarse en el rollback", table)
		}
	}
	var claims int
	if err := database.QueryRow(`SELECT COUNT(*) FROM auto_claims`).Scan(&claims); err != nil {
		t.Fatal(err)
	}
	if claims != 0 {
		t.Fatalf("auto_claims no debe reescribirse; quedan %d", claims)
	}
}
