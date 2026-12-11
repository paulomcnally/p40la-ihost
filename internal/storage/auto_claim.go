package storage

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/paulomcnally/p40la-ihost/internal/models"
)

// AutoClaimStorage encapsula el acceso a auto_claims y a las consultas de
// reparaciones vinculadas (SPEC-187).
type AutoClaimStorage struct {
	db *sql.DB
}

// NewAutoClaimStorage crea un nuevo AutoClaimStorage.
func NewAutoClaimStorage(db *sql.DB) *AutoClaimStorage {
	return &AutoClaimStorage{db: db}
}

const autoClaimColumns = `
	c.id, c.auto_id, c.service_id, c.coverage_type, c.claim_number,
	c.occurred_on, c.submitted_on, c.description, c.status,
	c.claimed_amount, c.approved_amount, c.currency_id, COALESCE(cur.code, ''),
	c.resolved_on, c.notes, COALESCE(s.name, ''), COALESCE(i.name, ''),
	COALESCE(asv.policy_number, ''),
	(SELECT COUNT(*) FROM auto_maintenances m WHERE m.claim_id = c.id) AS repair_count,
	c.created_at, c.updated_at
`

const autoClaimFrom = `
	FROM auto_claims c
	JOIN services s ON s.id = c.service_id
	LEFT JOIN currencies cur ON cur.id = c.currency_id
	LEFT JOIN institutions i ON i.id = s.institution_id
	LEFT JOIN auto_services asv ON asv.auto_id = c.auto_id AND asv.service_id = c.service_id
`

// ListByAuto devuelve los reclamos de un auto ordenados por fecha del hecho.
func (s *AutoClaimStorage) ListByAuto(ctx context.Context, autoID int64) ([]models.AutoClaim, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT `+autoClaimColumns+autoClaimFrom+`
		WHERE c.auto_id = ?
		ORDER BY c.occurred_on DESC, c.id DESC
	`, autoID)
	if err != nil {
		return nil, fmt.Errorf("listar reclamos: %w", err)
	}
	defer rows.Close()

	items := make([]models.AutoClaim, 0)
	for rows.Next() {
		item, err := scanAutoClaim(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

// GetByID busca un reclamo verificando que pertenezca al auto.
func (s *AutoClaimStorage) GetByID(ctx context.Context, autoID, id int64) (*models.AutoClaim, error) {
	row := s.db.QueryRowContext(ctx, `
		SELECT `+autoClaimColumns+autoClaimFrom+`
		WHERE c.auto_id = ? AND c.id = ?
	`, autoID, id)
	item, err := scanAutoClaimRow(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return item, nil
}

// Create inserta un reclamo con la cobertura ya copiada de la póliza.
func (s *AutoClaimStorage) Create(ctx context.Context, autoID int64, input models.AutoClaimInput) (*models.AutoClaim, error) {
	result, err := s.db.ExecContext(ctx, `
		INSERT INTO auto_claims
			(auto_id, service_id, coverage_type, claim_number, occurred_on, submitted_on,
			 description, status, claimed_amount, approved_amount, currency_id, resolved_on, notes)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, autoID, input.ServiceID, input.CoverageType, input.ClaimNumber, input.OccurredOn,
		input.SubmittedOn, input.Description, input.Status, input.ClaimedAmount,
		input.ApprovedAmount, input.CurrencyID, input.ResolvedOn, input.Notes)
	if err != nil {
		return nil, fmt.Errorf("crear reclamo: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("obtener id de reclamo: %w", err)
	}
	return s.GetByID(ctx, autoID, id)
}

// Update reemplaza los campos editables de un reclamo. La póliza y la
// cobertura son inmutables después del alta.
func (s *AutoClaimStorage) Update(ctx context.Context, autoID, id int64, input models.AutoClaimInput) (bool, error) {
	result, err := s.db.ExecContext(ctx, `
		UPDATE auto_claims
		SET claim_number = ?, occurred_on = ?, submitted_on = ?, description = ?,
			status = ?, claimed_amount = ?, approved_amount = ?, currency_id = ?,
			resolved_on = ?, notes = ?, updated_at = CURRENT_TIMESTAMP
		WHERE auto_id = ? AND id = ?
	`, input.ClaimNumber, input.OccurredOn, input.SubmittedOn, input.Description,
		input.Status, input.ClaimedAmount, input.ApprovedAmount, input.CurrencyID,
		input.ResolvedOn, input.Notes, autoID, id)
	if err != nil {
		return false, fmt.Errorf("actualizar reclamo: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("verificar actualización de reclamo: %w", err)
	}
	return affected > 0, nil
}

// Delete elimina un reclamo del auto. El servicio bloquea el borrado cuando
// existen reparaciones asociadas.
func (s *AutoClaimStorage) Delete(ctx context.Context, autoID, id int64) (bool, error) {
	result, err := s.db.ExecContext(ctx, `
		DELETE FROM auto_claims WHERE auto_id = ? AND id = ?
	`, autoID, id)
	if err != nil {
		return false, fmt.Errorf("eliminar reclamo: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("verificar eliminación de reclamo: %w", err)
	}
	return affected > 0, nil
}

// CountByService cuenta los reclamos de un servicio (borrado lógico bloqueado).
func (s *AutoClaimStorage) CountByService(ctx context.Context, serviceID int64) (int64, error) {
	var count int64
	if err := s.db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM auto_claims WHERE service_id = ?
	`, serviceID).Scan(&count); err != nil {
		return 0, fmt.Errorf("contar reclamos del servicio: %w", err)
	}
	return count, nil
}

// CountByAutoService cuenta los reclamos de la póliza de un auto.
func (s *AutoClaimStorage) CountByAutoService(ctx context.Context, autoID, serviceID int64) (int64, error) {
	var count int64
	if err := s.db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM auto_claims WHERE auto_id = ? AND service_id = ?
	`, autoID, serviceID).Scan(&count); err != nil {
		return 0, fmt.Errorf("contar reclamos de la póliza: %w", err)
	}
	return count, nil
}

// CountRepairs cuenta las reparaciones vinculadas a un reclamo.
func (s *AutoClaimStorage) CountRepairs(ctx context.Context, claimID int64) (int64, error) {
	var count int64
	if err := s.db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM auto_maintenances WHERE claim_id = ?
	`, claimID).Scan(&count); err != nil {
		return 0, fmt.Errorf("contar reparaciones del reclamo: %w", err)
	}
	return count, nil
}

// ListRepairs devuelve las reparaciones vinculadas con sus costos calculados.
func (s *AutoClaimStorage) ListRepairs(ctx context.Context, claimID int64) ([]models.AutoClaimRepair, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT
			m.id, m.performed_at, COALESCE(i.name, ''), m.description,
			COALESCE(SUM(CASE WHEN it.item_type = 'labor' THEN it.amount ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN it.item_type = 'supplies' THEN it.amount ELSE 0 END), 0),
			m.currency_id, COALESCE(c.code, '')
		FROM auto_maintenances m
		LEFT JOIN institutions i ON i.id = m.institution_id
		LEFT JOIN currencies c ON c.id = m.currency_id
		LEFT JOIN auto_maintenance_items it ON it.maintenance_id = m.id
		WHERE m.claim_id = ?
		GROUP BY m.id, m.performed_at, i.name, m.description, m.currency_id, c.code
		ORDER BY m.performed_at DESC, m.id DESC
	`, claimID)
	if err != nil {
		return nil, fmt.Errorf("listar reparaciones del reclamo: %w", err)
	}
	defer rows.Close()

	repairs := make([]models.AutoClaimRepair, 0)
	for rows.Next() {
		var repair models.AutoClaimRepair
		if err := rows.Scan(
			&repair.ID, &repair.PerformedAt, &repair.InstitutionName, &repair.Description,
			&repair.LaborCost, &repair.SuppliesCost, &repair.CurrencyID, &repair.CurrencyCode,
		); err != nil {
			return nil, fmt.Errorf("escanear reparación del reclamo: %w", err)
		}
		repair.TotalCost = repair.LaborCost + repair.SuppliesCost
		repairs = append(repairs, repair)
	}
	return repairs, rows.Err()
}

// TotalsByCurrency agrega mano de obra, insumos y total por moneda.
func (s *AutoClaimStorage) TotalsByCurrency(ctx context.Context, claimID int64) ([]models.AutoClaimCurrencyTotal, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT
			m.currency_id, COALESCE(c.code, ''),
			COALESCE(SUM(CASE WHEN it.item_type = 'labor' THEN it.amount ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN it.item_type = 'supplies' THEN it.amount ELSE 0 END), 0)
		FROM auto_maintenances m
		LEFT JOIN currencies c ON c.id = m.currency_id
		LEFT JOIN auto_maintenance_items it ON it.maintenance_id = m.id
		WHERE m.claim_id = ?
		GROUP BY m.currency_id, c.code
		ORDER BY c.code
	`, claimID)
	if err != nil {
		return nil, fmt.Errorf("sumar reparaciones del reclamo: %w", err)
	}
	defer rows.Close()

	totals := make([]models.AutoClaimCurrencyTotal, 0)
	for rows.Next() {
		var total models.AutoClaimCurrencyTotal
		if err := rows.Scan(&total.CurrencyID, &total.CurrencyCode, &total.LaborCost, &total.SuppliesCost); err != nil {
			return nil, fmt.Errorf("escanear total del reclamo: %w", err)
		}
		total.Total = total.LaborCost + total.SuppliesCost
		totals = append(totals, total)
	}
	return totals, rows.Err()
}

type autoClaimScanner interface {
	Scan(dest ...any) error
}

func scanAutoClaim(scanner autoClaimScanner) (models.AutoClaim, error) {
	var item models.AutoClaim
	var resolvedOn sql.NullString
	if err := scanner.Scan(
		&item.ID, &item.AutoID, &item.ServiceID, &item.CoverageType, &item.ClaimNumber,
		&item.OccurredOn, &item.SubmittedOn, &item.Description, &item.Status,
		&item.ClaimedAmount, &item.ApprovedAmount, &item.CurrencyID, &item.CurrencyCode,
		&resolvedOn, &item.Notes, &item.ServiceName, &item.InstitutionName,
		&item.PolicyNumber, &item.RepairCount,
		&item.CreatedAt, &item.UpdatedAt,
	); err != nil {
		return item, fmt.Errorf("escanear reclamo: %w", err)
	}
	if resolvedOn.Valid {
		item.ResolvedOn = &resolvedOn.String
	}
	return item, nil
}

func scanAutoClaimRow(row *sql.Row) (*models.AutoClaim, error) {
	item, err := scanAutoClaim(row)
	if err != nil {
		return nil, err
	}
	return &item, nil
}
