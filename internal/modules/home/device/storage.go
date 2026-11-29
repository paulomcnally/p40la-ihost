package device

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

// ErrTypeExists indica que ya existe un tipo con el mismo slug normalizado.
var ErrTypeExists = errors.New("tipo de dispositivo ya existe")

// Storage es el único punto con SQL del módulo (ARCH-LAYERS).
type Storage struct {
	db *sql.DB
}

// NewStorage crea el storage del módulo.
func NewStorage(db *sql.DB) *Storage {
	return &Storage{db: db}
}

const deviceColumns = `
	d.id, d.home_id, d.type_id, d.name, d.name_normalized, d.brand, d.model,
	d.year, d.serial_number, d.location, d.notes, d.protocol, d.host, d.mac,
	d.integration_ref, d.status, d.created_at, d.updated_at,
	(SELECT COUNT(*) FROM home_device_attributes a WHERE a.device_id = d.id),
	(SELECT COUNT(*) FROM home_device_capabilities c WHERE c.device_id = d.id),
	t.id, t.slug, t.name, t.icon, t.is_system, t.sort_order
`

const deviceFrom = `
	FROM home_devices d
	JOIN home_device_types t ON t.id = d.type_id
`

func scanDevice(row interface{ Scan(...any) error }) (*Device, error) {
	var item Device
	var year sql.NullInt64
	var isSystem int
	var deviceType DeviceType
	err := row.Scan(
		&item.ID, &item.HomeID, &item.TypeID, &item.Name, &item.NameNormalized,
		&item.Brand, &item.Model, &year, &item.SerialNumber, &item.Location,
		&item.Notes, &item.Protocol, &item.Host, &item.MAC, &item.IntegrationRef,
		&item.Status, &item.CreatedAt, &item.UpdatedAt,
		&item.AttributeCount, &item.CapabilityCount,
		&deviceType.ID, &deviceType.Slug, &deviceType.Name, &deviceType.Icon,
		&isSystem, &deviceType.SortOrder,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("escanear dispositivo: %w", err)
	}
	if year.Valid {
		value := int(year.Int64)
		item.Year = &value
	}
	deviceType.IsSystem = isSystem != 0
	item.Type = &deviceType
	item.TypeID = deviceType.ID
	return &item, nil
}

// HomeExists verifica que la vivienda exista y no esté eliminada.
func (s *Storage) HomeExists(ctx context.Context, homeID int64) (bool, error) {
	var count int
	err := s.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM homes WHERE id = ? AND deleted_at IS NULL`, homeID).Scan(&count)
	if err != nil {
		return false, fmt.Errorf("verificar vivienda: %w", err)
	}
	return count > 0, nil
}

// ListTypes devuelve el catálogo completo ordenado para el dropdown.
func (s *Storage) ListTypes(ctx context.Context) ([]DeviceType, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, slug, name, icon, is_system, sort_order
		FROM home_device_types
		ORDER BY is_system DESC, sort_order ASC, name ASC
	`)
	if err != nil {
		return nil, fmt.Errorf("listar tipos de dispositivo: %w", err)
	}
	defer rows.Close()

	items := make([]DeviceType, 0)
	for rows.Next() {
		var item DeviceType
		var isSystem int
		if err := rows.Scan(&item.ID, &item.Slug, &item.Name, &item.Icon, &isSystem, &item.SortOrder); err != nil {
			return nil, fmt.Errorf("escanear tipo de dispositivo: %w", err)
		}
		item.IsSystem = isSystem != 0
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("recorrer tipos de dispositivo: %w", err)
	}
	return items, nil
}

// GetType busca un tipo por ID.
func (s *Storage) GetType(ctx context.Context, id int64) (*DeviceType, error) {
	var item DeviceType
	var isSystem int
	err := s.db.QueryRowContext(ctx, `
		SELECT id, slug, name, icon, is_system, sort_order
		FROM home_device_types WHERE id = ?
	`, id).Scan(&item.ID, &item.Slug, &item.Name, &item.Icon, &isSystem, &item.SortOrder)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("buscar tipo de dispositivo: %w", err)
	}
	item.IsSystem = isSystem != 0
	return &item, nil
}

// TypeSlugExists verifica si el slug ya está tomado.
func (s *Storage) TypeSlugExists(ctx context.Context, slug string) (bool, error) {
	var count int
	err := s.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM home_device_types WHERE slug = ?`, slug).Scan(&count)
	if err != nil {
		return false, fmt.Errorf("verificar slug de tipo: %w", err)
	}
	return count > 0, nil
}

// CreateType inserta un tipo propio y devuelve su fila.
func (s *Storage) CreateType(ctx context.Context, slug, name, icon string) (*DeviceType, error) {
	res, err := s.db.ExecContext(ctx, `
		INSERT INTO home_device_types (slug, name, icon, is_system, sort_order)
		VALUES (?, ?, ?, 0, 0)
	`, slug, name, icon)
	if err != nil {
		if isUniqueViolation(err) {
			return nil, ErrTypeExists
		}
		return nil, fmt.Errorf("crear tipo de dispositivo: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("id de tipo de dispositivo: %w", err)
	}
	return s.GetType(ctx, id)
}

func filterClause(homeID int64, filter Filter) (string, []any) {
	where := []string{"d.home_id = ?"}
	args := []any{homeID}
	if filter.Status != "" {
		where = append(where, "d.status = ?")
		args = append(args, filter.Status)
	}
	if filter.TypeID > 0 {
		where = append(where, "d.type_id = ?")
		args = append(args, filter.TypeID)
	}
	if filter.Query != "" {
		like := "%" + filter.Query + "%"
		where = append(where, `(
			d.name_normalized LIKE ? OR LOWER(d.brand) LIKE ? OR
			LOWER(d.model) LIKE ? OR LOWER(d.serial_number) LIKE ?
		)`)
		args = append(args, like, like, like, like)
	}
	return " WHERE " + strings.Join(where, " AND "), args
}

// List devuelve los dispositivos de una vivienda y los contadores del hogar.
func (s *Storage) List(ctx context.Context, homeID int64, filter Filter) ([]Device, error) {
	clause, args := filterClause(homeID, filter)
	query := `SELECT ` + deviceColumns + deviceFrom + clause + `
		ORDER BY d.status ASC, d.name ASC, d.id ASC
	`
	if filter.Limit > 0 {
		query += " LIMIT ?"
		args = append(args, filter.Limit)
	}
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("listar dispositivos: %w", err)
	}
	defer rows.Close()

	items := make([]Device, 0)
	for rows.Next() {
		item, err := scanDevice(rows)
		if err != nil {
			return nil, err
		}
		if item != nil {
			items = append(items, *item)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("recorrer dispositivos: %w", err)
	}
	return items, nil
}

// Counts devuelve total, activos y archivados de una vivienda.
func (s *Storage) Counts(ctx context.Context, homeID int64) (int, int, int, error) {
	var total, active, archived int
	err := s.db.QueryRowContext(ctx, `
		SELECT COUNT(*),
		       COALESCE(SUM(CASE WHEN status = 'active' THEN 1 ELSE 0 END), 0),
		       COALESCE(SUM(CASE WHEN status = 'archived' THEN 1 ELSE 0 END), 0)
		FROM home_devices WHERE home_id = ?
	`, homeID).Scan(&total, &active, &archived)
	if err != nil {
		return 0, 0, 0, fmt.Errorf("contar dispositivos: %w", err)
	}
	return total, active, archived, nil
}

// Get devuelve un dispositivo de la vivienda con tipo, atributos y capabilities.
func (s *Storage) Get(ctx context.Context, homeID, id int64) (*Device, error) {
	row := s.db.QueryRowContext(ctx,
		`SELECT `+deviceColumns+deviceFrom+` WHERE d.home_id = ? AND d.id = ?`, homeID, id)
	item, err := scanDevice(row)
	if err != nil || item == nil {
		return item, err
	}
	item.Attributes, err = s.ListAttributes(ctx, id)
	if err != nil {
		return nil, err
	}
	item.Capabilities, err = s.ListCapabilities(ctx, id)
	if err != nil {
		return nil, err
	}
	item.AttributeCount = len(item.Attributes)
	item.CapabilityCount = len(item.Capabilities)
	return item, nil
}

// ListAttributes devuelve los datos técnicos en su orden de edición.
func (s *Storage) ListAttributes(ctx context.Context, deviceID int64) ([]Attribute, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, device_id, label, value, unit, sort_order
		FROM home_device_attributes
		WHERE device_id = ?
		ORDER BY sort_order ASC, id ASC
	`, deviceID)
	if err != nil {
		return nil, fmt.Errorf("listar atributos: %w", err)
	}
	defer rows.Close()

	items := make([]Attribute, 0)
	for rows.Next() {
		var item Attribute
		if err := rows.Scan(&item.ID, &item.DeviceID, &item.Label, &item.Value, &item.Unit, &item.SortOrder); err != nil {
			return nil, fmt.Errorf("escanear atributo: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("recorrer atributos: %w", err)
	}
	return items, nil
}

// ListCapabilities devuelve las capabilities declaradas.
func (s *Storage) ListCapabilities(ctx context.Context, deviceID int64) ([]Capability, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT capability, source
		FROM home_device_capabilities
		WHERE device_id = ?
		ORDER BY capability ASC
	`, deviceID)
	if err != nil {
		return nil, fmt.Errorf("listar capabilities: %w", err)
	}
	defer rows.Close()

	items := make([]Capability, 0)
	for rows.Next() {
		var item Capability
		if err := rows.Scan(&item.Capability, &item.Source); err != nil {
			return nil, fmt.Errorf("escanear capability: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("recorrer capabilities: %w", err)
	}
	return items, nil
}

// ActiveConflict busca otro dispositivo activo de la vivienda con el mismo
// nombre normalizado, serial o MAC. Devuelve el código de error estable.
func (s *Storage) ActiveConflict(ctx context.Context, homeID, excludeID int64, nameNormalized, serial, mac string) (string, error) {
	checks := []struct {
		code  string
		query string
		args  []any
	}{
		{"device_name_taken", `SELECT COUNT(*) FROM home_devices WHERE home_id = ? AND status = 'active' AND name_normalized = ? AND id <> ?`, []any{homeID, nameNormalized, excludeID}},
	}
	if serial != "" {
		checks = append(checks, struct {
			code  string
			query string
			args  []any
		}{"serial_taken", `SELECT COUNT(*) FROM home_devices WHERE home_id = ? AND status = 'active' AND serial_number = ? AND id <> ?`, []any{homeID, serial, excludeID}})
	}
	if mac != "" {
		checks = append(checks, struct {
			code  string
			query string
			args  []any
		}{"mac_taken", `SELECT COUNT(*) FROM home_devices WHERE home_id = ? AND status = 'active' AND mac = ? AND id <> ?`, []any{homeID, mac, excludeID}})
	}
	for _, check := range checks {
		var count int
		if err := s.db.QueryRowContext(ctx, check.query, check.args...).Scan(&count); err != nil {
			return "", fmt.Errorf("verificar unicidad de dispositivo: %w", err)
		}
		if count > 0 {
			return check.code, nil
		}
	}
	return "", nil
}

// Create inserta un dispositivo y sus hijos en una transacción.
func (s *Storage) Create(ctx context.Context, homeID int64, input Input, nameNormalized string) (int64, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("iniciar alta de dispositivo: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	res, err := tx.ExecContext(ctx, `
		INSERT INTO home_devices (
			home_id, type_id, name, name_normalized, brand, model, year,
			serial_number, location, notes, protocol, host, mac, integration_ref, status
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, homeID, input.TypeID, input.Name, nameNormalized, input.Brand, input.Model,
		input.Year, input.SerialNumber, input.Location, input.Notes, input.Protocol,
		input.Host, input.MAC, input.IntegrationRef, StatusActive)
	if err != nil {
		if code := conflictCodeFromError(err); code != "" {
			return 0, conflict(code, conflictMessage(code))
		}
		return 0, fmt.Errorf("crear dispositivo: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("id de dispositivo: %w", err)
	}
	if err := replaceChildren(ctx, tx, id, input); err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("confirmar alta de dispositivo: %w", err)
	}
	return id, nil
}

// Update reemplaza los campos y los hijos de un dispositivo en una transacción.
func (s *Storage) Update(ctx context.Context, homeID, id int64, input Input, nameNormalized string) (bool, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return false, fmt.Errorf("iniciar edición de dispositivo: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	res, err := tx.ExecContext(ctx, `
		UPDATE home_devices SET
			type_id = ?, name = ?, name_normalized = ?, brand = ?, model = ?,
			year = ?, serial_number = ?, location = ?, notes = ?, protocol = ?,
			host = ?, mac = ?, integration_ref = ?, updated_at = CURRENT_TIMESTAMP
		WHERE home_id = ? AND id = ?
	`, input.TypeID, input.Name, nameNormalized, input.Brand, input.Model,
		input.Year, input.SerialNumber, input.Location, input.Notes, input.Protocol,
		input.Host, input.MAC, input.IntegrationRef, homeID, id)
	if err != nil {
		if code := conflictCodeFromError(err); code != "" {
			return false, conflict(code, conflictMessage(code))
		}
		return false, fmt.Errorf("actualizar dispositivo: %w", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("filas actualizadas: %w", err)
	}
	if affected == 0 {
		return false, nil
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM home_device_attributes WHERE device_id = ?`, id); err != nil {
		return false, fmt.Errorf("limpiar atributos: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM home_device_capabilities WHERE device_id = ?`, id); err != nil {
		return false, fmt.Errorf("limpiar capabilities: %w", err)
	}
	if err := replaceChildren(ctx, tx, id, input); err != nil {
		return false, err
	}
	if err := tx.Commit(); err != nil {
		return false, fmt.Errorf("confirmar edición de dispositivo: %w", err)
	}
	return true, nil
}

func replaceChildren(ctx context.Context, tx *sql.Tx, deviceID int64, input Input) error {
	for index, attribute := range input.Attributes {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO home_device_attributes (device_id, label, value, unit, sort_order)
			VALUES (?, ?, ?, ?, ?)
		`, deviceID, attribute.Label, attribute.Value, attribute.Unit, index); err != nil {
			return fmt.Errorf("guardar atributo: %w", err)
		}
	}
	for _, capability := range input.Capabilities {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO home_device_capabilities (device_id, capability, source)
			VALUES (?, ?, ?)
		`, deviceID, capability.Capability, capability.Source); err != nil {
			return fmt.Errorf("guardar capability: %w", err)
		}
	}
	return nil
}

// SetStatus cambia el estado de un dispositivo de la vivienda.
func (s *Storage) SetStatus(ctx context.Context, homeID, id int64, status string) (bool, error) {
	res, err := s.db.ExecContext(ctx, `
		UPDATE home_devices
		SET status = ?, updated_at = CURRENT_TIMESTAMP
		WHERE home_id = ? AND id = ?
	`, status, homeID, id)
	if err != nil {
		if code := conflictCodeFromError(err); code != "" {
			return false, conflict(code, conflictMessage(code))
		}
		return false, fmt.Errorf("cambiar estado del dispositivo: %w", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("filas actualizadas: %w", err)
	}
	return affected > 0, nil
}

// Delete borra un dispositivo; los hijos caen por cascada.
func (s *Storage) Delete(ctx context.Context, homeID, id int64) (bool, error) {
	res, err := s.db.ExecContext(ctx, `DELETE FROM home_devices WHERE home_id = ? AND id = ?`, homeID, id)
	if err != nil {
		return false, fmt.Errorf("eliminar dispositivo: %w", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("filas eliminadas: %w", err)
	}
	return affected > 0, nil
}

func isUniqueViolation(err error) bool {
	return err != nil && strings.Contains(strings.ToLower(err.Error()), "unique constraint")
}

func conflictCodeFromError(err error) string {
	if err == nil {
		return ""
	}
	message := strings.ToLower(err.Error())
	switch {
	case strings.Contains(message, "ux_home_devices_name"):
		return "device_name_taken"
	case strings.Contains(message, "ux_home_devices_serial"):
		return "serial_taken"
	case strings.Contains(message, "ux_home_devices_mac"):
		return "mac_taken"
	}
	return ""
}

func conflictMessage(code string) string {
	switch code {
	case "device_name_taken":
		return "Ya existe un dispositivo activo con ese nombre en la vivienda"
	case "serial_taken":
		return "Ya existe un dispositivo activo con ese número de serie en la vivienda"
	case "mac_taken":
		return "Ya existe un dispositivo activo con esa MAC en la vivienda"
	default:
		return "Conflicto de unicidad"
	}
}
