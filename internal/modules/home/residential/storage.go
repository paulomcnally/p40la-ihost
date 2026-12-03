package residential

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/paulomcnally/p40la-ihost/internal/models"
)

// Storage encapsula el acceso a las tablas del módulo (ARCH-MODULES).
type Storage struct {
	db *sql.DB
}

// NewStorage crea el storage del módulo.
func NewStorage(db *sql.DB) *Storage {
	return &Storage{db: db}
}

const residentialColumns = `
	r.id, r.name, r.address, r.notes, r.active, r.deleted_at, r.created_at, r.updated_at,
	(SELECT COUNT(*) FROM homes h WHERE h.residential_id = r.id AND h.deleted_at IS NULL) AS home_count,
	(SELECT COUNT(*) FROM residential_expenses e WHERE e.residential_id = r.id AND e.deleted_at IS NULL) AS expense_count`

// List devuelve los residenciales no eliminados.
func (s *Storage) List(ctx context.Context, activeOnly bool, query string) ([]models.Residential, error) {
	var sb strings.Builder
	sb.WriteString(`SELECT ` + residentialColumns + ` FROM residentials r WHERE r.deleted_at IS NULL`)
	args := make([]any, 0, 2)
	if activeOnly {
		sb.WriteString(` AND r.active = 1`)
	}
	if trimmed := strings.TrimSpace(query); trimmed != "" {
		sb.WriteString(` AND lower(r.name) LIKE ?`)
		args = append(args, "%"+strings.ToLower(trimmed)+"%")
	}
	sb.WriteString(` ORDER BY lower(r.name) ASC`)

	rows, err := s.db.QueryContext(ctx, sb.String(), args...)
	if err != nil {
		return nil, fmt.Errorf("listar residenciales: %w", err)
	}
	defer rows.Close()

	var out []models.Residential
	for rows.Next() {
		item, err := scanResidential(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *item)
	}
	return out, rows.Err()
}

// GetByID busca un residencial no eliminado.
func (s *Storage) GetByID(ctx context.Context, id int64) (*models.Residential, error) {
	row := s.db.QueryRowContext(ctx, `SELECT `+residentialColumns+`
		FROM residentials r
		WHERE r.id = ? AND r.deleted_at IS NULL`, id)
	return scanResidential(row)
}

// NameExists indica si otro residencial activo usa el mismo nombre.
func (s *Storage) NameExists(ctx context.Context, name string, excludeID int64) (bool, error) {
	var count int64
	err := s.db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM residentials
		WHERE lower(name) = lower(?) AND deleted_at IS NULL AND id <> ?`, name, excludeID).Scan(&count)
	if err != nil {
		return false, fmt.Errorf("verificar nombre de residencial: %w", err)
	}
	return count > 0, nil
}

// Create inserta un residencial.
func (s *Storage) Create(ctx context.Context, name, address, notes string) (*models.Residential, error) {
	result, err := s.db.ExecContext(ctx, `
		INSERT INTO residentials (name, address, notes) VALUES (?, ?, ?)`,
		name, address, notes)
	if err != nil {
		return nil, fmt.Errorf("insertar residencial: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("obtener id de residencial: %w", err)
	}
	return s.GetByID(ctx, id)
}

// Update reemplaza los campos editables de un residencial.
func (s *Storage) Update(ctx context.Context, id int64, name, address, notes string, active bool) (*models.Residential, error) {
	_, err := s.db.ExecContext(ctx, `
		UPDATE residentials
		SET name = ?, address = ?, notes = ?, active = ?, updated_at = CURRENT_TIMESTAMP
		WHERE id = ? AND deleted_at IS NULL`,
		name, address, notes, active, id)
	if err != nil {
		return nil, fmt.Errorf("actualizar residencial: %w", err)
	}
	return s.GetByID(ctx, id)
}

// SoftDelete marca un residencial como eliminado.
func (s *Storage) SoftDelete(ctx context.Context, id int64) error {
	_, err := s.db.ExecContext(ctx, `
		UPDATE residentials SET deleted_at = CURRENT_TIMESTAMP
		WHERE id = ? AND deleted_at IS NULL`, id)
	if err != nil {
		return fmt.Errorf("eliminar residencial: %w", err)
	}
	return nil
}

// HomeResidential devuelve el residencial actual de una casa.
func (s *Storage) HomeResidential(ctx context.Context, homeID int64) (*int64, bool, error) {
	var residentialID sql.NullInt64
	err := s.db.QueryRowContext(ctx, `
		SELECT residential_id FROM homes WHERE id = ? AND deleted_at IS NULL`, homeID).Scan(&residentialID)
	if err == sql.ErrNoRows {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("buscar casa del residencial: %w", err)
	}
	if !residentialID.Valid {
		return nil, true, nil
	}
	value := residentialID.Int64
	return &value, true, nil
}

// CurrencyExists indica si la moneda existe.
func (s *Storage) CurrencyExists(ctx context.Context, id int64) (bool, error) {
	var count int64
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM currencies WHERE id = ?`, id).Scan(&count); err != nil {
		return false, fmt.Errorf("verificar moneda: %w", err)
	}
	return count > 0, nil
}

const expenseColumns = `
	e.id, e.residential_id, e.home_id, COALESCE(h.name, ''), e.concept, e.kind, e.amount,
	e.currency_id, COALESCE(c.code, ''), e.expense_date, e.paid, e.paid_at, e.notes,
	e.deleted_at, e.created_at, e.updated_at`

const expenseFrom = `
	FROM residential_expenses e
	LEFT JOIN homes h ON h.id = e.home_id
	LEFT JOIN currencies c ON c.id = e.currency_id`

// ListExpenses devuelve los gastos no eliminados que cumplen el filtro.
func (s *Storage) ListExpenses(ctx context.Context, filter ExpenseFilter) ([]models.ResidentialExpense, error) {
	var sb strings.Builder
	sb.WriteString(`SELECT ` + expenseColumns + expenseFrom + ` WHERE e.deleted_at IS NULL`)
	args := make([]any, 0, 5)
	if filter.ResidentialID != nil {
		sb.WriteString(` AND e.residential_id = ?`)
		args = append(args, *filter.ResidentialID)
	}
	if filter.HomeID != nil {
		sb.WriteString(` AND e.home_id = ?`)
		args = append(args, *filter.HomeID)
	}
	if filter.Year > 0 {
		sb.WriteString(` AND substr(e.expense_date, 1, 4) = ?`)
		args = append(args, fmt.Sprintf("%04d", filter.Year))
	}
	if filter.Kind != "" {
		sb.WriteString(` AND e.kind = ?`)
		args = append(args, filter.Kind)
	}
	if filter.Paid != nil {
		sb.WriteString(` AND e.paid = ?`)
		if *filter.Paid {
			args = append(args, 1)
		} else {
			args = append(args, 0)
		}
	}
	sb.WriteString(` ORDER BY e.expense_date DESC, e.id DESC`)

	rows, err := s.db.QueryContext(ctx, sb.String(), args...)
	if err != nil {
		return nil, fmt.Errorf("listar gastos comunes: %w", err)
	}
	defer rows.Close()

	var out []models.ResidentialExpense
	for rows.Next() {
		item, err := scanExpense(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *item)
	}
	return out, rows.Err()
}

// GetExpense busca un gasto común no eliminado.
func (s *Storage) GetExpense(ctx context.Context, id int64) (*models.ResidentialExpense, error) {
	row := s.db.QueryRowContext(ctx, `SELECT `+expenseColumns+expenseFrom+`
		WHERE e.id = ? AND e.deleted_at IS NULL`, id)
	return scanExpense(row)
}

// CreateExpense inserta un gasto común.
func (s *Storage) CreateExpense(ctx context.Context, expense *models.ResidentialExpense) (*models.ResidentialExpense, error) {
	result, err := s.db.ExecContext(ctx, `
		INSERT INTO residential_expenses
			(residential_id, home_id, concept, kind, amount, currency_id, expense_date, paid, paid_at, notes)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		expense.ResidentialID, expense.HomeID, expense.Concept, expense.Kind, expense.Amount,
		expense.CurrencyID, expense.ExpenseDate, boolToInt(expense.Paid), expense.PaidAt, expense.Notes)
	if err != nil {
		return nil, fmt.Errorf("insertar gasto común: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("obtener id de gasto común: %w", err)
	}
	return s.GetExpense(ctx, id)
}

// UpdateExpense reemplaza los campos editables de un gasto común.
func (s *Storage) UpdateExpense(ctx context.Context, expense *models.ResidentialExpense) (*models.ResidentialExpense, error) {
	_, err := s.db.ExecContext(ctx, `
		UPDATE residential_expenses
		SET residential_id = ?, home_id = ?, concept = ?, kind = ?, amount = ?,
			currency_id = ?, expense_date = ?, paid = ?, paid_at = ?, notes = ?,
			updated_at = CURRENT_TIMESTAMP
		WHERE id = ? AND deleted_at IS NULL`,
		expense.ResidentialID, expense.HomeID, expense.Concept, expense.Kind, expense.Amount,
		expense.CurrencyID, expense.ExpenseDate, boolToInt(expense.Paid), expense.PaidAt,
		expense.Notes, expense.ID)
	if err != nil {
		return nil, fmt.Errorf("actualizar gasto común: %w", err)
	}
	return s.GetExpense(ctx, expense.ID)
}

// SoftDeleteExpense marca un gasto común como eliminado.
func (s *Storage) SoftDeleteExpense(ctx context.Context, id int64) error {
	_, err := s.db.ExecContext(ctx, `
		UPDATE residential_expenses SET deleted_at = CURRENT_TIMESTAMP
		WHERE id = ? AND deleted_at IS NULL`, id)
	if err != nil {
		return fmt.Errorf("eliminar gasto común: %w", err)
	}
	return nil
}

// ExpensesByHome devuelve los gastos imputados a una casa en un rango de fechas.
// Lo consume el módulo de finanzas (P1).
func (s *Storage) ExpensesByHome(ctx context.Context, homeID int64, from, to string) ([]models.ResidentialExpense, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+expenseColumns+expenseFrom+`
		WHERE e.deleted_at IS NULL AND e.home_id = ? AND e.expense_date >= ? AND e.expense_date <= ?
		ORDER BY e.expense_date ASC, e.id ASC`, homeID, from, to)
	if err != nil {
		return nil, fmt.Errorf("listar gastos comunes de la casa: %w", err)
	}
	defer rows.Close()

	var out []models.ResidentialExpense
	for rows.Next() {
		item, err := scanExpense(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *item)
	}
	return out, rows.Err()
}

// ListServices devuelve los servicios recurrentes etiquetados del residencial.
func (s *Storage) ListServices(ctx context.Context, residentialID int64) ([]models.ResidentialService, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT s.id, s.name, s.home_id, COALESCE(h.name, ''), s.frequency,
			s.suggested_amount, s.currency_id, COALESCE(c.code, ''), s.active
		FROM services s
		LEFT JOIN homes h ON h.id = s.home_id
		LEFT JOIN currencies c ON c.id = s.currency_id
		WHERE s.residential_id = ? AND s.deleted_at IS NULL
		ORDER BY lower(s.name) ASC`, residentialID)
	if err != nil {
		return nil, fmt.Errorf("listar servicios del residencial: %w", err)
	}
	defer rows.Close()

	var out []models.ResidentialService
	for rows.Next() {
		var item models.ResidentialService
		var homeID sql.NullInt64
		if err := rows.Scan(&item.ID, &item.Name, &homeID, &item.HomeName, &item.Frequency,
			&item.SuggestedAmount, &item.CurrencyID, &item.CurrencyCode, &item.Active); err != nil {
			return nil, fmt.Errorf("leer servicio del residencial: %w", err)
		}
		if homeID.Valid {
			value := homeID.Int64
			item.HomeID = &value
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanResidential(row rowScanner) (*models.Residential, error) {
	var item models.Residential
	var deletedAt sql.NullTime
	if err := row.Scan(&item.ID, &item.Name, &item.Address, &item.Notes, &item.Active,
		&deletedAt, &item.CreatedAt, &item.UpdatedAt, &item.HomeCount, &item.ExpenseCount); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("leer residencial: %w", err)
	}
	if deletedAt.Valid {
		item.DeletedAt = &deletedAt.Time
	}
	return &item, nil
}

func scanExpense(row rowScanner) (*models.ResidentialExpense, error) {
	var item models.ResidentialExpense
	var homeID sql.NullInt64
	var paidAt, deletedAt sql.NullTime
	if err := row.Scan(&item.ID, &item.ResidentialID, &homeID, &item.HomeName, &item.Concept,
		&item.Kind, &item.Amount, &item.CurrencyID, &item.CurrencyCode, &item.ExpenseDate,
		&item.Paid, &paidAt, &item.Notes, &deletedAt, &item.CreatedAt, &item.UpdatedAt); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("leer gasto común: %w", err)
	}
	if homeID.Valid {
		value := homeID.Int64
		item.HomeID = &value
	}
	if paidAt.Valid {
		item.PaidAt = &paidAt.Time
	}
	if deletedAt.Valid {
		item.DeletedAt = &deletedAt.Time
	}
	return &item, nil
}

func boolToInt(value bool) int {
	if value {
		return 1
	}
	return 0
}

// nowUTC devuelve el instante actual en UTC (para paid_at).
func nowUTC() time.Time { return time.Now().UTC() }
