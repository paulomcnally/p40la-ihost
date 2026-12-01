package storage

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/paulomcnally/p40la-ihost/internal/models"
)

// AutoFuelLogStorage encapsula el acceso a auto_fuel_logs (SPEC-175).
type AutoFuelLogStorage struct {
	db *sql.DB
}

// NewAutoFuelLogStorage crea un nuevo AutoFuelLogStorage.
func NewAutoFuelLogStorage(db *sql.DB) *AutoFuelLogStorage {
	return &AutoFuelLogStorage{db: db}
}

const autoFuelLogColumns = `
	l.id, l.auto_id, l.filled_on, l.fuel_type, l.quantity, l.unit,
	l.amount, l.currency_id, l.institution_id, COALESCE(i.name, ''),
	l.created_at, l.updated_at`

// ListByAuto devuelve las cargas de un auto, de la más reciente a la más antigua.
func (s *AutoFuelLogStorage) ListByAuto(ctx context.Context, autoID int64) ([]models.AutoFuelLog, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT`+autoFuelLogColumns+`
		FROM auto_fuel_logs l
		LEFT JOIN institutions i ON i.id = l.institution_id
		WHERE l.auto_id = ?
		ORDER BY l.filled_on DESC, l.id DESC
	`, autoID)
	if err != nil {
		return nil, fmt.Errorf("listar cargas de combustible: %w", err)
	}
	defer rows.Close()

	items := make([]models.AutoFuelLog, 0)
	for rows.Next() {
		item, err := scanAutoFuelLog(rows.Scan)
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

// GetByID devuelve una carga del auto o nil si no existe.
func (s *AutoFuelLogStorage) GetByID(ctx context.Context, autoID, id int64) (*models.AutoFuelLog, error) {
	row := s.db.QueryRowContext(ctx, `
		SELECT`+autoFuelLogColumns+`
		FROM auto_fuel_logs l
		LEFT JOIN institutions i ON i.id = l.institution_id
		WHERE l.auto_id = ? AND l.id = ?
	`, autoID, id)
	item, err := scanAutoFuelLog(row.Scan)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("obtener carga de combustible: %w", err)
	}
	return item, nil
}

// Create inserta una carga y devuelve el detalle.
func (s *AutoFuelLogStorage) Create(ctx context.Context, autoID int64, input models.AutoFuelLogInput) (*models.AutoFuelLog, error) {
	result, err := s.db.ExecContext(ctx, `
		INSERT INTO auto_fuel_logs
			(auto_id, filled_on, fuel_type, quantity, unit, amount, currency_id, institution_id)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`, autoID, input.FilledOn, input.FuelType, input.Quantity, input.Unit, input.Amount, input.CurrencyID, input.InstitutionID)
	if err != nil {
		return nil, fmt.Errorf("insertar carga de combustible: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("obtener id de carga de combustible: %w", err)
	}
	return s.GetByID(ctx, autoID, id)
}

// Update actualiza una carga y devuelve el detalle. Devuelve nil si no existe.
func (s *AutoFuelLogStorage) Update(ctx context.Context, autoID, id int64, input models.AutoFuelLogInput) (*models.AutoFuelLog, error) {
	result, err := s.db.ExecContext(ctx, `
		UPDATE auto_fuel_logs
		SET filled_on = ?, fuel_type = ?, quantity = ?, unit = ?, amount = ?,
		    currency_id = ?, institution_id = ?, updated_at = CURRENT_TIMESTAMP
		WHERE auto_id = ? AND id = ?
	`, input.FilledOn, input.FuelType, input.Quantity, input.Unit, input.Amount, input.CurrencyID, input.InstitutionID, autoID, id)
	if err != nil {
		return nil, fmt.Errorf("actualizar carga de combustible: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return nil, fmt.Errorf("verificar carga actualizada: %w", err)
	}
	if affected == 0 {
		return nil, nil
	}
	return s.GetByID(ctx, autoID, id)
}

// Delete elimina una carga. Devuelve false si no existía.
func (s *AutoFuelLogStorage) Delete(ctx context.Context, autoID, id int64) (bool, error) {
	result, err := s.db.ExecContext(ctx, `
		DELETE FROM auto_fuel_logs WHERE auto_id = ? AND id = ?
	`, autoID, id)
	if err != nil {
		return false, fmt.Errorf("eliminar carga de combustible: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("verificar carga eliminada: %w", err)
	}
	return affected > 0, nil
}

func scanAutoFuelLog(scan func(...any) error) (*models.AutoFuelLog, error) {
	var item models.AutoFuelLog
	var createdAt, updatedAt sql.NullTime
	if err := scan(
		&item.ID, &item.AutoID, &item.FilledOn, &item.FuelType, &item.Quantity, &item.Unit,
		&item.Amount, &item.CurrencyID, &item.InstitutionID, &item.InstitutionName,
		&createdAt, &updatedAt,
	); err != nil {
		return nil, err
	}
	if createdAt.Valid {
		item.CreatedAt = createdAt.Time.UTC().Format("2006-01-02T15:04:05Z")
	}
	if updatedAt.Valid {
		item.UpdatedAt = updatedAt.Time.UTC().Format("2006-01-02T15:04:05Z")
	}
	return &item, nil
}
