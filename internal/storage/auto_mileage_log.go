package storage

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/paulomcnally/p40la-ihost/internal/models"
)

// AutoMileageLogStorage encapsula el acceso a auto_mileage_logs (SPEC-192).
type AutoMileageLogStorage struct {
	db *sql.DB
}

// NewAutoMileageLogStorage crea un nuevo AutoMileageLogStorage.
func NewAutoMileageLogStorage(db *sql.DB) *AutoMileageLogStorage {
	return &AutoMileageLogStorage{db: db}
}

const autoMileageLogColumns = `
	id, auto_id, mileage, recorded_at, fuel_level, note, photo_updated_at, created_at, updated_at`

// ListByAuto devuelve los registros de kilometraje de un auto, del más
// reciente al más antiguo.
func (s *AutoMileageLogStorage) ListByAuto(ctx context.Context, autoID int64) ([]models.AutoMileageLog, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT`+autoMileageLogColumns+`
		FROM auto_mileage_logs
		WHERE auto_id = ?
		ORDER BY recorded_at DESC, id DESC
	`, autoID)
	if err != nil {
		return nil, fmt.Errorf("listar registros de kilometraje: %w", err)
	}
	defer rows.Close()

	items := make([]models.AutoMileageLog, 0)
	for rows.Next() {
		item, err := scanAutoMileageLog(rows.Scan)
		if err != nil {
			return nil, err
		}
		items = append(items, *item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

// GetByID devuelve un registro del auto o nil si no existe.
func (s *AutoMileageLogStorage) GetByID(ctx context.Context, autoID, id int64) (*models.AutoMileageLog, error) {
	row := s.db.QueryRowContext(ctx, `
		SELECT`+autoMileageLogColumns+`
		FROM auto_mileage_logs
		WHERE auto_id = ? AND id = ?
	`, autoID, id)
	item, err := scanAutoMileageLog(row.Scan)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("obtener registro de kilometraje: %w", err)
	}
	return item, nil
}

// Create inserta un registro y devuelve el detalle.
func (s *AutoMileageLogStorage) Create(ctx context.Context, autoID int64, input models.AutoMileageLogInput) (*models.AutoMileageLog, error) {
	result, err := s.db.ExecContext(ctx, `
		INSERT INTO auto_mileage_logs (auto_id, mileage, recorded_at, fuel_level, note)
		VALUES (?, ?, ?, ?, ?)
	`, autoID, input.Mileage, input.RecordedAt, input.FuelLevel, input.Note)
	if err != nil {
		return nil, fmt.Errorf("insertar registro de kilometraje: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("obtener id de registro de kilometraje: %w", err)
	}
	return s.GetByID(ctx, autoID, id)
}

// Update actualiza un registro y devuelve el detalle. Devuelve nil si no existe.
func (s *AutoMileageLogStorage) Update(ctx context.Context, autoID, id int64, input models.AutoMileageLogInput) (*models.AutoMileageLog, error) {
	result, err := s.db.ExecContext(ctx, `
		UPDATE auto_mileage_logs
		SET mileage = ?, recorded_at = ?, fuel_level = ?, note = ?, updated_at = CURRENT_TIMESTAMP
		WHERE auto_id = ? AND id = ?
	`, input.Mileage, input.RecordedAt, input.FuelLevel, input.Note, autoID, id)
	if err != nil {
		return nil, fmt.Errorf("actualizar registro de kilometraje: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return nil, fmt.Errorf("verificar registro actualizado: %w", err)
	}
	if affected == 0 {
		return nil, nil
	}
	return s.GetByID(ctx, autoID, id)
}

// Delete elimina un registro. Devuelve false si no existía.
func (s *AutoMileageLogStorage) Delete(ctx context.Context, autoID, id int64) (bool, error) {
	result, err := s.db.ExecContext(ctx, `
		DELETE FROM auto_mileage_logs WHERE auto_id = ? AND id = ?
	`, autoID, id)
	if err != nil {
		return false, fmt.Errorf("eliminar registro de kilometraje: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("verificar registro eliminado: %w", err)
	}
	return affected > 0, nil
}

// GetPrevious devuelve el registro inmediatamente anterior en el orden
// (recorded_at, id) o nil si no existe.
func (s *AutoMileageLogStorage) GetPrevious(ctx context.Context, autoID int64, recordedAt string, id int64) (*models.AutoMileageLog, error) {
	row := s.db.QueryRowContext(ctx, `
		SELECT`+autoMileageLogColumns+`
		FROM auto_mileage_logs
		WHERE auto_id = ? AND (recorded_at < ? OR (recorded_at = ? AND id < ?)) AND id <> ?
		ORDER BY recorded_at DESC, id DESC
		LIMIT 1
	`, autoID, recordedAt, recordedAt, id, id)
	item, err := scanAutoMileageLog(row.Scan)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("obtener registro anterior de kilometraje: %w", err)
	}
	return item, nil
}

// GetNext devuelve el registro inmediatamente posterior en el orden
// (recorded_at, id) o nil si no existe.
func (s *AutoMileageLogStorage) GetNext(ctx context.Context, autoID int64, recordedAt string, id int64) (*models.AutoMileageLog, error) {
	row := s.db.QueryRowContext(ctx, `
		SELECT`+autoMileageLogColumns+`
		FROM auto_mileage_logs
		WHERE auto_id = ? AND (recorded_at > ? OR (recorded_at = ? AND id > ?)) AND id <> ?
		ORDER BY recorded_at ASC, id ASC
		LIMIT 1
	`, autoID, recordedAt, recordedAt, id, id)
	item, err := scanAutoMileageLog(row.Scan)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("obtener registro posterior de kilometraje: %w", err)
	}
	return item, nil
}

// UpdatePhoto marca la versión de la foto o la limpia con nil (SPEC-193).
func (s *AutoMileageLogStorage) UpdatePhoto(ctx context.Context, autoID, id int64, updatedAt *time.Time) (*models.AutoMileageLog, error) {
	result, err := s.db.ExecContext(ctx, `
		UPDATE auto_mileage_logs SET photo_updated_at = ? WHERE auto_id = ? AND id = ?
	`, updatedAt, autoID, id)
	if err != nil {
		return nil, fmt.Errorf("actualizar foto del registro de kilometraje: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return nil, fmt.Errorf("verificar foto del registro de kilometraje: %w", err)
	}
	if affected == 0 {
		return nil, nil
	}
	return s.GetByID(ctx, autoID, id)
}

func scanAutoMileageLog(scan func(...any) error) (*models.AutoMileageLog, error) {
	var item models.AutoMileageLog
	var fuelLevel sql.NullFloat64
	var note sql.NullString
	var photoUpdatedAt, createdAt, updatedAt sql.NullTime
	if err := scan(
		&item.ID, &item.AutoID, &item.Mileage, &item.RecordedAt, &fuelLevel, &note,
		&photoUpdatedAt, &createdAt, &updatedAt,
	); err != nil {
		return nil, err
	}
	if fuelLevel.Valid {
		value := fuelLevel.Float64
		item.FuelLevel = &value
	}
	if note.Valid {
		value := note.String
		item.Note = &value
	}
	if photoUpdatedAt.Valid {
		value := photoUpdatedAt.Time.UTC().Format("2006-01-02T15:04:05Z")
		item.PhotoUpdatedAt = &value
	}
	if createdAt.Valid {
		item.CreatedAt = createdAt.Time.UTC().Format("2006-01-02T15:04:05Z")
	}
	if updatedAt.Valid {
		item.UpdatedAt = updatedAt.Time.UTC().Format("2006-01-02T15:04:05Z")
	}
	return &item, nil
}
