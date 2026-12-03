package storage

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/paulomcnally/p40la-ihost/internal/models"
)

// PensionFinanceStorage encapsula las consultas agregadas de finanzas de
// pensión (SPEC-182). No modifica datos.
type PensionFinanceStorage struct {
	db *sql.DB
}

// NewPensionFinanceStorage crea un nuevo PensionFinanceStorage.
func NewPensionFinanceStorage(db *sql.DB) *PensionFinanceStorage {
	return &PensionFinanceStorage{db: db}
}

// Summary devuelve las filas agrupadas por período, hijo, categoría, moneda y
// estado. El servicio se encarga de armar los distintos cortes.
func (s *PensionFinanceStorage) Summary(ctx context.Context, filters models.PensionFinanceFilters) ([]models.PensionFinanceRow, error) {
	query := `
		SELECT r.year, r.month, r.child_id, c.first_name, c.last_name,
		       r.pension_category_id, pc.name, r.currency, r.status,
		       SUM(r.amount) AS total, COUNT(*) AS count
		FROM support_records r
		JOIN children c ON c.id = r.child_id
		JOIN pension_categories pc ON pc.id = r.pension_category_id
		WHERE (r.year * 100 + r.month) BETWEEN ? AND ?`
	args := []any{filters.FromYear*100 + filters.FromMonth, filters.ToYear*100 + filters.ToMonth}

	if filters.ChildID > 0 {
		query += ` AND r.child_id = ?`
		args = append(args, filters.ChildID)
	}
	if filters.CategoryID > 0 {
		query += ` AND r.pension_category_id = ?`
		args = append(args, filters.CategoryID)
	}
	if filters.Status != "" {
		query += ` AND r.status = ?`
		args = append(args, filters.Status)
	}

	query += `
		GROUP BY r.year, r.month, r.child_id, c.first_name, c.last_name,
		         r.pension_category_id, pc.name, r.currency, r.status
		ORDER BY r.year, r.month, r.currency, r.child_id, r.pension_category_id, r.status`

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("resumir finanzas de pensión: %w", err)
	}
	defer rows.Close()

	out := make([]models.PensionFinanceRow, 0)
	for rows.Next() {
		row, err := scanPensionFinanceRow(rows.Scan)
		if err != nil {
			return nil, fmt.Errorf("escanear resumen de finanzas de pensión: %w", err)
		}
		out = append(out, row)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterar resumen de finanzas de pensión: %w", err)
	}
	return out, nil
}

// scanPensionFinanceRow compone el nombre del hijo a partir de las dos
// columnas que devuelve SQL. Se mantiene separado para que el SELECT sea
// explícito y testeable.
func scanPensionFinanceRow(scan func(...any) error) (models.PensionFinanceRow, error) {
	var row models.PensionFinanceRow
	var firstName, lastName string
	if err := scan(
		&row.Year, &row.Month, &row.ChildID, &firstName, &lastName,
		&row.PensionCategoryID, &row.CategoryName, &row.Currency, &row.Status,
		&row.Total, &row.Count,
	); err != nil {
		return row, err
	}
	row.ChildName = strings.TrimSpace(firstName + " " + lastName)
	return row, nil
}
