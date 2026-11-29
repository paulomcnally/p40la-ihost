package db

import "testing"

// TestMigrate069HomeDevices verifica el catálogo de tipos, el inventario de
// dispositivos, sus hijos, los índices parciales y el down reversible (SPEC-166).
func TestMigrate069HomeDevices(t *testing.T) {
	database := openMigrateTest(t, "mig069")
	database.SetMaxOpenConns(1)
	if _, err := database.Exec(`PRAGMA foreign_keys = ON`); err != nil {
		t.Fatalf("activar foreign_keys: %v", err)
	}

	assertTableColumns(t, database, "home_device_types", []string{
		"id", "slug", "name", "icon", "is_system", "sort_order",
		"created_at", "updated_at",
	})
	assertTableColumns(t, database, "home_devices", []string{
		"id", "home_id", "type_id", "name", "name_normalized", "brand",
		"model", "year", "serial_number", "location", "notes", "protocol",
		"host", "mac", "integration_ref", "status", "created_at", "updated_at",
	})
	assertTableColumns(t, database, "home_device_attributes", []string{
		"id", "device_id", "label", "value", "unit", "sort_order",
	})
	assertTableColumns(t, database, "home_device_capabilities", []string{
		"device_id", "capability", "source",
	})

	var seedCount int
	if err := database.QueryRow(`SELECT COUNT(*) FROM home_device_types WHERE is_system = 1`).Scan(&seedCount); err != nil {
		t.Fatal(err)
	}
	if seedCount != 16 {
		t.Fatalf("seeds del sistema = %d, esperados 16", seedCount)
	}
	var lightIcon string
	if err := database.QueryRow(`SELECT icon FROM home_device_types WHERE slug = 'light'`).Scan(&lightIcon); err != nil {
		t.Fatal(err)
	}
	if lightIcon != "bolt" {
		t.Fatalf("icono de light = %q", lightIcon)
	}

	// Re-ejecutar los seeds no debe duplicar filas (idempotencia).
	up, err := readMigrationFile(t, "0069_home_devices.up.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := database.Exec(string(up)); err != nil {
		t.Fatalf("reejecutar seeds: %v", err)
	}
	if err := database.QueryRow(`SELECT COUNT(*) FROM home_device_types`).Scan(&seedCount); err != nil {
		t.Fatal(err)
	}
	if seedCount != 16 {
		t.Fatalf("tipos tras reejecutar seeds = %d", seedCount)
	}

	if _, err := database.Exec(`INSERT INTO homes (name) VALUES ('Casa Demo')`); err != nil {
		t.Fatalf("insertar vivienda: %v", err)
	}
	if _, err := database.Exec(`
		INSERT INTO home_devices (home_id, type_id, name, name_normalized)
		SELECT h.id, t.id, 'Luz Sala Demo', 'luz sala demo'
		FROM homes h, home_device_types t WHERE h.name = 'Casa Demo' AND t.slug = 'light'
	`); err != nil {
		t.Fatalf("insertar dispositivo con defaults: %v", err)
	}

	var protocol, status string
	var year any
	if err := database.QueryRow(`
		SELECT protocol, status, year FROM home_devices WHERE name = 'Luz Sala Demo'
	`).Scan(&protocol, &status, &year); err != nil {
		t.Fatal(err)
	}
	if protocol != "manual" || status != "active" || year != nil {
		t.Fatalf("defaults = %q/%q/%v", protocol, status, year)
	}

	if _, err := database.Exec(`
		INSERT INTO home_devices (home_id, type_id, name, name_normalized, protocol)
		SELECT h.id, t.id, 'Protocolo inválido', 'protocolo invalido', 'broken'
		FROM homes h, home_device_types t WHERE h.name = 'Casa Demo' AND t.slug = 'light'
	`); err == nil {
		t.Fatal("el CHECK de protocolo debería rechazar un valor inválido")
	}
	if _, err := database.Exec(`
		INSERT INTO home_devices (home_id, type_id, name, name_normalized, status)
		SELECT h.id, t.id, 'Estado inválido', 'estado invalido', 'deleted'
		FROM homes h, home_device_types t WHERE h.name = 'Casa Demo' AND t.slug = 'light'
	`); err == nil {
		t.Fatal("el CHECK de estado debería rechazar un valor inválido")
	}

	// El nombre es único por vivienda entre dispositivos activos.
	if _, err := database.Exec(`
		INSERT INTO home_devices (home_id, type_id, name, name_normalized)
		SELECT h.id, t.id, 'Luz Sala Demo', 'luz sala demo'
		FROM homes h, home_device_types t WHERE h.name = 'Casa Demo' AND t.slug = 'light'
	`); err == nil {
		t.Fatal("el índice único de nombre activo debería rechazar el duplicado")
	}
	if _, err := database.Exec(`
		UPDATE home_devices SET status = 'archived' WHERE name = 'Luz Sala Demo'
	`); err != nil {
		t.Fatalf("archivar dispositivo: %v", err)
	}
	if _, err := database.Exec(`
		INSERT INTO home_devices (home_id, type_id, name, name_normalized)
		SELECT h.id, t.id, 'Luz Sala Demo', 'luz sala demo'
		FROM homes h, home_device_types t WHERE h.name = 'Casa Demo' AND t.slug = 'light'
	`); err != nil {
		t.Fatalf("un dispositivo archivado no debería bloquear el nombre: %v", err)
	}

	// Serial y MAC solo son únicos si no están vacíos y el dispositivo está activo.
	if _, err := database.Exec(`
		INSERT INTO home_devices (home_id, type_id, name, name_normalized, serial_number, mac, status)
		SELECT h.id, t.id, 'TV Sala Demo', 'tv sala demo', 'demo-serial-001', '02:00:00:00:00:01', 'archived'
		FROM homes h, home_device_types t WHERE h.name = 'Casa Demo' AND t.slug = 'tv'
	`); err != nil {
		t.Fatalf("insertar dispositivo archivado con binding: %v", err)
	}
	if _, err := database.Exec(`
		INSERT INTO home_devices (home_id, type_id, name, name_normalized, serial_number, mac, status)
		SELECT h.id, t.id, 'TV Sala Demo 2', 'tv sala demo 2', 'demo-serial-001', '02:00:00:00:00:01', 'active'
		FROM homes h, home_device_types t WHERE h.name = 'Casa Demo' AND t.slug = 'tv'
	`); err != nil {
		t.Fatalf("un binding archivado no debería bloquear serial/mac: %v", err)
	}
	if _, err := database.Exec(`
		INSERT INTO home_devices (home_id, type_id, name, name_normalized, serial_number)
		SELECT h.id, t.id, 'TV Sala Demo 3', 'tv sala demo 3', 'demo-serial-001'
		FROM homes h, home_device_types t WHERE h.name = 'Casa Demo' AND t.slug = 'tv'
	`); err == nil {
		t.Fatal("el serial activo duplicado debería rechazarse")
	}

	if _, err := database.Exec(`
		INSERT INTO home_device_attributes (device_id, label, value, unit, sort_order)
		SELECT id, 'Voltaje', '110', 'V', 0 FROM home_devices WHERE name = 'TV Sala Demo 2'
	`); err != nil {
		t.Fatalf("insertar atributo: %v", err)
	}
	if _, err := database.Exec(`
		INSERT INTO home_device_capabilities (device_id, capability, source)
		SELECT id, 'power.onoff', 'template' FROM home_devices WHERE name = 'TV Sala Demo 2'
	`); err != nil {
		t.Fatalf("insertar capability: %v", err)
	}
	if _, err := database.Exec(`
		INSERT INTO home_device_capabilities (device_id, capability, source)
		SELECT id, 'power.onoff', 'manual' FROM home_devices WHERE name = 'TV Sala Demo 2'
	`); err == nil {
		t.Fatal("la PK compuesta debería rechazar una capability duplicada")
	}

	var deviceID int64
	if err := database.QueryRow(`SELECT id FROM home_devices WHERE name = 'TV Sala Demo 2'`).Scan(&deviceID); err != nil {
		t.Fatal(err)
	}
	if _, err := database.Exec(`DELETE FROM home_devices WHERE id = ?`, deviceID); err != nil {
		t.Fatalf("eliminar dispositivo: %v", err)
	}
	var children int
	if err := database.QueryRow(`
		SELECT (SELECT COUNT(*) FROM home_device_attributes WHERE device_id = ?) +
		       (SELECT COUNT(*) FROM home_device_capabilities WHERE device_id = ?)
	`, deviceID, deviceID).Scan(&children); err != nil {
		t.Fatal(err)
	}
	if children != 0 {
		t.Fatalf("la cascada dejó %d hijos", children)
	}

	down, err := readMigrationFile(t, "0069_home_devices.down.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := database.Exec(string(down)); err != nil {
		t.Fatalf("ejecutar migración 0069 down: %v", err)
	}
	for _, table := range []string{
		"home_device_capabilities", "home_device_attributes", "home_devices", "home_device_types",
	} {
		assertTableRemoved(t, database, table)
	}
}
