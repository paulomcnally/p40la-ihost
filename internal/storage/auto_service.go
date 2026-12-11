package storage

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/paulomcnally/p40la-ihost/internal/models"
)

// AutoServiceStorage encapsula el acceso a la tabla auto_services.
type AutoServiceStorage struct {
	db *sql.DB
}

// NewAutoServiceStorage crea un nuevo AutoServiceStorage.
func NewAutoServiceStorage(db *sql.DB) *AutoServiceStorage {
	return &AutoServiceStorage{db: db}
}

// ListByAuto devuelve todos los seguros asociados a un auto, con info de servicio e institución.
func (s *AutoServiceStorage) ListByAuto(ctx context.Context, autoID int64) ([]models.AutoServiceDetail, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT
			asv.id, asv.auto_id, asv.service_id, asv.coverage_type,
			asv.policy_number, asv.certificate, asv.insurer_number,
			svc.name, COALESCE(inst.name, ''), svc.institution_id,
			svc.scope, svc.auto_id,
			svc.currency_id, svc.suggested_amount, svc.frequency, svc.icon_key, svc.active,
			svc.start_date, svc.end_date, svc.is_recurring,
			asv.created_at
		FROM auto_services asv
		JOIN services svc ON svc.id = asv.service_id
		LEFT JOIN institutions inst ON inst.id = svc.institution_id
		WHERE asv.auto_id = ?
		ORDER BY
			CASE WHEN svc.end_date IS NULL OR svc.end_date = '' OR svc.end_date >= date('now') THEN 0 ELSE 1 END,
			CASE WHEN svc.end_date IS NULL OR svc.end_date = '' OR svc.end_date >= date('now')
				THEN COALESCE(NULLIF(svc.end_date, ''), '9999-12-31') END ASC,
			CASE WHEN svc.end_date IS NOT NULL AND svc.end_date <> '' AND svc.end_date < date('now') THEN svc.end_date END DESC,
			inst.name, svc.name
	`, autoID)
	if err != nil {
		return nil, fmt.Errorf("listar seguros del auto: %w", err)
	}
	defer rows.Close()

	var results []models.AutoServiceDetail
	for rows.Next() {
		var d models.AutoServiceDetail
		var institutionID, serviceAutoID sql.NullInt64
		var startDate, endDate, certificate sql.NullString
		var createdAt sql.NullTime
		if err := rows.Scan(
			&d.ID, &d.AutoID, &d.ServiceID, &d.CoverageType,
			&d.PolicyNumber, &certificate, &d.InsurerNumber,
			&d.ServiceName, &d.InstitutionName, &institutionID,
			&d.Scope, &serviceAutoID,
			&d.CurrencyID, &d.SuggestedAmount, &d.Frequency, &d.IconKey, &d.Active,
			&startDate, &endDate, &d.IsRecurring,
			&createdAt,
		); err != nil {
			return nil, fmt.Errorf("escanear seguro: %w", err)
		}
		if institutionID.Valid {
			d.InstitutionID = &institutionID.Int64
		}
		if serviceAutoID.Valid {
			d.ServiceAutoID = &serviceAutoID.Int64
		}
		if certificate.Valid {
			d.Certificate = &certificate.String
		}
		if startDate.Valid {
			d.StartDate = &startDate.String
		}
		if endDate.Valid {
			d.EndDate = &endDate.String
		}
		if createdAt.Valid {
			d.CreatedAt = createdAt.Time.Format("2006-01-02T15:04:05Z")
		}
		results = append(results, d)
	}
	return results, rows.Err()
}

// ListByService devuelve los autos asociados a un servicio (reverse lookup, SPEC-091).
func (s *AutoServiceStorage) ListByService(ctx context.Context, serviceID int64) ([]models.ServiceAutoDetail, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT
			asv.auto_id, a.brand, a.model, a.year, a.color, a.icon, a.placa,
			asv.coverage_type, asv.policy_number, asv.certificate, asv.insurer_number,
			asv.created_at
		FROM auto_services asv
		JOIN autos a ON a.id = asv.auto_id
		WHERE asv.service_id = ?
		ORDER BY a.brand, a.model
	`, serviceID)
	if err != nil {
		return nil, fmt.Errorf("listar autos del servicio: %w", err)
	}
	defer rows.Close()

	var results = make([]models.ServiceAutoDetail, 0)
	for rows.Next() {
		var d models.ServiceAutoDetail
		var certificate sql.NullString
		var createdAt sql.NullTime
		if err := rows.Scan(
			&d.AutoID, &d.Brand, &d.Model, &d.Year, &d.Color, &d.Icon, &d.Placa,
			&d.CoverageType, &d.PolicyNumber, &certificate, &d.InsurerNumber,
			&createdAt,
		); err != nil {
			return nil, fmt.Errorf("escanear auto del servicio: %w", err)
		}
		if certificate.Valid {
			d.Certificate = &certificate.String
		}
		if createdAt.Valid {
			d.CreatedAt = createdAt.Time.Format("2006-01-02T15:04:05Z")
		}
		results = append(results, d)
	}
	return results, rows.Err()
}

// Create asocia un servicio a un auto como seguro.
func (s *AutoServiceStorage) Create(ctx context.Context, autoID, serviceID int64, coverageType, policyNumber, certificate, insurerNumber string) (*models.AutoService, error) {
	var certPtr *string
	if certificate != "" {
		certPtr = &certificate
	}
	result, err := s.db.ExecContext(ctx, `
		INSERT INTO auto_services (auto_id, service_id, coverage_type, policy_number, certificate, insurer_number) VALUES (?, ?, ?, ?, ?, ?)
	`, autoID, serviceID, coverageType, policyNumber, certPtr, insurerNumber)
	if err != nil {
		return nil, fmt.Errorf("asociar seguro: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("obtener id de seguro: %w", err)
	}
	return &models.AutoService{ID: id, AutoID: autoID, ServiceID: serviceID, CoverageType: coverageType, PolicyNumber: policyNumber, Certificate: certPtr, InsurerNumber: insurerNumber}, nil
}

// Update actualiza los datos de póliza de un seguro asociado a un auto.
func (s *AutoServiceStorage) Update(ctx context.Context, autoID, serviceID int64, coverageType, policyNumber, certificate, insurerNumber string) (bool, error) {
	var certPtr *string
	if certificate != "" {
		certPtr = &certificate
	}
	result, err := s.db.ExecContext(ctx, `
		UPDATE auto_services SET coverage_type = ?, policy_number = ?, certificate = ?, insurer_number = ?
		WHERE auto_id = ? AND service_id = ?
	`, coverageType, policyNumber, certPtr, insurerNumber, autoID, serviceID)
	if err != nil {
		return false, fmt.Errorf("actualizar seguro: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("verificar actualización de seguro: %w", err)
	}
	return affected > 0, nil
}

// Delete elimina la asociación de un seguro.
func (s *AutoServiceStorage) Delete(ctx context.Context, autoID, serviceID int64) error {
	_, err := s.db.ExecContext(ctx, `
		DELETE FROM auto_services WHERE auto_id = ? AND service_id = ?
	`, autoID, serviceID)
	if err != nil {
		return fmt.Errorf("eliminar seguro: %w", err)
	}
	return nil
}

// GetCoverage devuelve el tipo de cobertura de una póliza asociada al auto.
// El booleano indica si existe la fila en auto_services (SPEC-187).
func (s *AutoServiceStorage) GetCoverage(ctx context.Context, autoID, serviceID int64) (string, bool, error) {
	var coverage string
	err := s.db.QueryRowContext(ctx, `
		SELECT coverage_type FROM auto_services WHERE auto_id = ? AND service_id = ?
	`, autoID, serviceID).Scan(&coverage)
	if err != nil {
		if err == sql.ErrNoRows {
			return "", false, nil
		}
		return "", false, fmt.Errorf("obtener cobertura de la póliza: %w", err)
	}
	return coverage, true, nil
}

// ListAvailableServices devuelve servicios de auto de la categoría "insurance"
// cuyo destino es el vehículo y cuya institución es visible para autos
// (SPEC-167 REQ-017).
func (s *AutoServiceStorage) ListAvailableServices(ctx context.Context, autoID int64) ([]models.Service, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT `+serviceColumnsQualified+`
		FROM services s
		JOIN institutions i ON s.institution_id = i.id
		JOIN institution_categories ic ON i.category_id = ic.id
		WHERE s.deleted_at IS NULL
		  AND s.scope = 'auto'
		  AND s.auto_id = ?
		  AND i.scope IN ('auto', 'both')
		  AND ic.key = 'insurance'
		  AND s.id NOT IN (SELECT service_id FROM auto_services WHERE auto_id = ?)
		ORDER BY s.name
	`, autoID, autoID)
	if err != nil {
		return nil, fmt.Errorf("listar servicios disponibles: %w", err)
	}
	defer rows.Close()
	services, err := scanServices(rows)
	if err != nil {
		return nil, err
	}
	if services == nil {
		services = []models.Service{}
	}
	return services, nil
}
