package storage

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/paulomcnally/p40la-ihost/internal/models"
)

// AutoRentalStorage encapsula el acceso a la tabla auto_rentals.
type AutoRentalStorage struct {
	db *sql.DB
}

func NewAutoRentalStorage(db *sql.DB) *AutoRentalStorage {
	return &AutoRentalStorage{db: db}
}

const autoRentalColumns = `
	id, auto_id, start_date, end_date, daily_amount, currency_id, status,
	tenant, notes, paid_at, created_at, updated_at
`

func (s *AutoRentalStorage) ListByAuto(ctx context.Context, autoID int64) ([]models.AutoRental, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT `+autoRentalColumns+`
		FROM auto_rentals
		WHERE auto_id = ?
		ORDER BY start_date DESC, id DESC
	`, autoID)
	if err != nil {
		return nil, fmt.Errorf("listar alquileres del auto: %w", err)
	}
	defer rows.Close()

	var out []models.AutoRental
	for rows.Next() {
		rental, err := scanAutoRental(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, rental)
	}
	return out, rows.Err()
}

func (s *AutoRentalStorage) GetByID(ctx context.Context, autoID, id int64) (*models.AutoRental, error) {
	row := s.db.QueryRowContext(ctx, `
		SELECT `+autoRentalColumns+`
		FROM auto_rentals
		WHERE id = ? AND auto_id = ?
	`, id, autoID)
	rental, err := scanAutoRentalRow(row)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &rental, nil
}

func (s *AutoRentalStorage) Create(ctx context.Context, rental *models.AutoRental) (*models.AutoRental, error) {
	result, err := s.db.ExecContext(ctx, `
		INSERT INTO auto_rentals
			(auto_id, start_date, end_date, daily_amount, currency_id, status, tenant, notes, paid_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, rental.AutoID, rental.StartDate, rental.EndDate, rental.DailyAmount, rental.CurrencyID,
		rental.Status, rental.Tenant, rental.Notes, rental.PaidAt)
	if err != nil {
		return nil, fmt.Errorf("crear alquiler del auto: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("obtener id de alquiler: %w", err)
	}
	return s.GetByID(ctx, rental.AutoID, id)
}

func (s *AutoRentalStorage) Update(ctx context.Context, rental *models.AutoRental) (*models.AutoRental, error) {
	_, err := s.db.ExecContext(ctx, `
		UPDATE auto_rentals
		SET start_date = ?, end_date = ?, daily_amount = ?, currency_id = ?, status = ?,
		    tenant = ?, notes = ?, paid_at = ?, updated_at = CURRENT_TIMESTAMP
		WHERE id = ? AND auto_id = ?
	`, rental.StartDate, rental.EndDate, rental.DailyAmount, rental.CurrencyID, rental.Status,
		rental.Tenant, rental.Notes, rental.PaidAt, rental.ID, rental.AutoID)
	if err != nil {
		return nil, fmt.Errorf("actualizar alquiler del auto: %w", err)
	}
	return s.GetByID(ctx, rental.AutoID, rental.ID)
}

func (s *AutoRentalStorage) Delete(ctx context.Context, autoID, id int64) error {
	if _, err := s.db.ExecContext(ctx, `DELETE FROM auto_rentals WHERE id = ? AND auto_id = ?`, id, autoID); err != nil {
		return fmt.Errorf("eliminar alquiler del auto: %w", err)
	}
	return nil
}

// AutoIncomeByAuto suma el ingreso prorrateado por días de los alquileres que
// se solapan con el período [start, endExclusive) para el estado indicado.
func (s *AutoRentalStorage) AutoIncomeByAuto(ctx context.Context, start, endExclusive, status string) (map[int64]map[string]float64, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT r.auto_id, c.code,
		       SUM(r.daily_amount * (
		           CAST(julianday(MIN(r.end_date, date(?, '-1 day'))) - julianday(MAX(r.start_date, ?)) AS INTEGER) + 1
		       ))
		FROM auto_rentals r
		JOIN currencies c ON c.id = r.currency_id
		WHERE r.status = ?
		  AND r.start_date < ?
		  AND r.end_date >= ?
		GROUP BY r.auto_id, c.code
	`, endExclusive, start, status, endExclusive, start)
	if err != nil {
		return nil, fmt.Errorf("resumir ingresos de alquileres: %w", err)
	}
	defer rows.Close()

	out := make(map[int64]map[string]float64)
	for rows.Next() {
		var autoID int64
		var currency string
		var amount float64
		if err := rows.Scan(&autoID, &currency, &amount); err != nil {
			return nil, fmt.Errorf("escanear ingreso de alquiler: %w", err)
		}
		if out[autoID] == nil {
			out[autoID] = make(map[string]float64)
		}
		out[autoID][currency] += amount
	}
	return out, rows.Err()
}

// AutoExpensesByAuto suma las facturas de servicios scope=auto del mes indicado
// y las pendientes, por vehículo y moneda.
func (s *AutoRentalStorage) AutoExpensesByAuto(ctx context.Context, year, month int) (map[int64]map[string]float64, map[int64]map[string]float64, error) {
	expenses := make(map[int64]map[string]float64)
	pending := make(map[int64]map[string]float64)
	rows, err := s.db.QueryContext(ctx, `
		SELECT s.auto_id, c.code,
		       COALESCE(SUM(b.amount), 0),
		       COALESCE(SUM(CASE WHEN b.status = 'pending' THEN b.amount ELSE 0 END), 0)
		FROM bills b
		JOIN services s ON s.id = b.service_id
		JOIN currencies c ON c.id = s.currency_id
		WHERE b.deleted_at IS NULL
		  AND s.deleted_at IS NULL
		  AND s.scope = 'auto'
		  AND s.auto_id IS NOT NULL
		  AND b.year = ? AND b.month = ?
		GROUP BY s.auto_id, c.code
	`, year, month)
	if err != nil {
		return nil, nil, fmt.Errorf("resumir gastos de autos: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var autoID int64
		var currency string
		var total, pend float64
		if err := rows.Scan(&autoID, &currency, &total, &pend); err != nil {
			return nil, nil, fmt.Errorf("escanear gasto de auto: %w", err)
		}
		if expenses[autoID] == nil {
			expenses[autoID] = make(map[string]float64)
		}
		expenses[autoID][currency] += total
		if pend != 0 {
			if pending[autoID] == nil {
				pending[autoID] = make(map[string]float64)
			}
			pending[autoID][currency] += pend
		}
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}

	// Los mantenimientos del vehículo también son gasto del mes. Se usa la
	// fecha de realización y la moneda de la cabecera; el total sale de las
	// líneas de mano de obra e insumos.
	maintenanceRows, err := s.db.QueryContext(ctx, `
		SELECT m.auto_id, c.code, COALESCE(SUM(i.amount), 0)
		FROM auto_maintenance_items i
		JOIN auto_maintenances m ON m.id = i.maintenance_id
		JOIN currencies c ON c.id = m.currency_id
		WHERE substr(m.performed_at, 1, 7) = printf('%04d-%02d', ?, ?)
		GROUP BY m.auto_id, c.code
	`, year, month)
	if err != nil {
		return nil, nil, fmt.Errorf("resumir mantenimientos de autos: %w", err)
	}
	defer maintenanceRows.Close()
	for maintenanceRows.Next() {
		var autoID int64
		var currency string
		var total float64
		if err := maintenanceRows.Scan(&autoID, &currency, &total); err != nil {
			return nil, nil, fmt.Errorf("escanear mantenimiento de auto: %w", err)
		}
		if expenses[autoID] == nil {
			expenses[autoID] = make(map[string]float64)
		}
		expenses[autoID][currency] += total
	}
	if err := maintenanceRows.Err(); err != nil {
		return nil, nil, err
	}

	// Las inspecciones mecánicas con costo también son gasto del mes.
	inspectionRows, err := s.db.QueryContext(ctx, `
		SELECT i.auto_id, c.code, COALESCE(SUM(i.amount), 0)
		FROM auto_inspections i
		JOIN currencies c ON c.id = i.currency_id
		WHERE i.amount > 0
		  AND substr(i.performed_at, 1, 7) = printf('%04d-%02d', ?, ?)
		GROUP BY i.auto_id, c.code
	`, year, month)
	if err != nil {
		return nil, nil, fmt.Errorf("resumir inspecciones de autos: %w", err)
	}
	defer inspectionRows.Close()
	for inspectionRows.Next() {
		var autoID int64
		var currency string
		var total float64
		if err := inspectionRows.Scan(&autoID, &currency, &total); err != nil {
			return nil, nil, fmt.Errorf("escanear inspección de auto: %w", err)
		}
		if expenses[autoID] == nil {
			expenses[autoID] = make(map[string]float64)
		}
		expenses[autoID][currency] += total
	}
	return expenses, pending, inspectionRows.Err()
}

func scanAutoRental(rows *sql.Rows) (models.AutoRental, error) {
	var rental models.AutoRental
	var paidAt sql.NullTime
	if err := rows.Scan(&rental.ID, &rental.AutoID, &rental.StartDate, &rental.EndDate,
		&rental.DailyAmount, &rental.CurrencyID, &rental.Status, &rental.Tenant, &rental.Notes,
		&paidAt, &rental.CreatedAt, &rental.UpdatedAt); err != nil {
		return rental, fmt.Errorf("escanear alquiler: %w", err)
	}
	applyAutoRentalDerived(&rental, paidAt)
	return rental, nil
}

func scanAutoRentalRow(row *sql.Row) (models.AutoRental, error) {
	var rental models.AutoRental
	var paidAt sql.NullTime
	if err := row.Scan(&rental.ID, &rental.AutoID, &rental.StartDate, &rental.EndDate,
		&rental.DailyAmount, &rental.CurrencyID, &rental.Status, &rental.Tenant, &rental.Notes,
		&paidAt, &rental.CreatedAt, &rental.UpdatedAt); err != nil {
		return rental, err
	}
	applyAutoRentalDerived(&rental, paidAt)
	return rental, nil
}

func applyAutoRentalDerived(rental *models.AutoRental, paidAt sql.NullTime) {
	if paidAt.Valid {
		rental.PaidAt = &paidAt.Time
	}
	start, errStart := time.Parse("2006-01-02", rental.StartDate)
	end, errEnd := time.Parse("2006-01-02", rental.EndDate)
	if errStart == nil && errEnd == nil {
		days := int(end.Sub(start).Hours()/24) + 1
		if days < 0 {
			days = 0
		}
		rental.Days = days
		rental.Total = rental.DailyAmount * float64(days)
	}
}
