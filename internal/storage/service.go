package storage

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/paulomcnally/p40la-ihost/internal/models"
)

type ServiceStorage struct {
	db *sql.DB
}

func NewServiceStorage(db *sql.DB) *ServiceStorage {
	return &ServiceStorage{db: db}
}

const serviceColumns = `
	id, scope, home_id, auto_id, residential_id, name, institution, currency_id, frequency,
	suggested_amount, active, icon_key, billing_type, billing_day, auto_generate,
	institution_id, institution_analyzer_id,
	start_date, end_date, is_recurring, webhook_uuid,
	last_webhook_request, automation_account_id,
	(SELECT b.status FROM bills b WHERE b.service_id = services.id AND (b.amount > 0 OR b.invoice_number != '') ORDER BY b.year DESC, b.month DESC, b.id DESC LIMIT 1) AS latest_bill_status,
	EXISTS (
		SELECT 1 FROM institutions i JOIN institution_categories ic ON ic.id = i.category_id
		WHERE i.id = services.institution_id AND ic.key = 'insurance'
	) AS is_insurance,
	deleted_at, created_at, updated_at
`

// serviceColumnsQualified es serviceColumns con el alias s para queries que
// hacen JOIN con services (SPEC-151).
const serviceColumnsQualified = `
	s.id, s.scope, s.home_id, s.auto_id, s.residential_id, s.name, s.institution, s.currency_id, s.frequency,
	s.suggested_amount, s.active, s.icon_key, s.billing_type, s.billing_day, s.auto_generate,
	s.institution_id, s.institution_analyzer_id,
	s.start_date, s.end_date, s.is_recurring, s.webhook_uuid,
	s.last_webhook_request, s.automation_account_id,
	(SELECT b.status FROM bills b WHERE b.service_id = s.id AND (b.amount > 0 OR b.invoice_number != '') ORDER BY b.year DESC, b.month DESC, b.id DESC LIMIT 1) AS latest_bill_status,
	EXISTS (
		SELECT 1 FROM institutions i JOIN institution_categories ic ON ic.id = i.category_id
		WHERE i.id = s.institution_id AND ic.key = 'insurance'
	) AS is_insurance,
	s.deleted_at, s.created_at, s.updated_at
`

// List devuelve los servicios no eliminados, opcionalmente filtrados por casa
// (homeID) y por ámbito (scope: home|auto). Ambos filtros se combinan.
func (s *ServiceStorage) List(ctx context.Context, homeID *int64, scope *string) ([]models.Service, error) {
	query := "SELECT " + serviceColumns + " FROM services WHERE deleted_at IS NULL"
	var args []any
	if homeID != nil {
		query += " AND home_id = ?"
		args = append(args, *homeID)
	}
	if scope != nil {
		query += " AND scope = ?"
		args = append(args, *scope)
	}
	query += " ORDER BY name"

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("listar servicios: %w", err)
	}
	defer rows.Close()

	return scanServices(rows)
}

func (s *ServiceStorage) GetByID(ctx context.Context, id int64) (*models.Service, error) {
	row := s.db.QueryRowContext(ctx,
		"SELECT "+serviceColumns+" FROM services WHERE id = ? AND deleted_at IS NULL", id,
	)
	return scanService(row)
}

// FindByWebhookUUID busca un servicio activo por su webhook_uuid (SPEC-069).
func (s *ServiceStorage) FindByWebhookUUID(ctx context.Context, uuid string) (*models.Service, error) {
	row := s.db.QueryRowContext(ctx,
		"SELECT "+serviceColumns+" FROM services WHERE webhook_uuid = ? AND deleted_at IS NULL", uuid,
	)
	return scanService(row)
}

func (s *ServiceStorage) Count(ctx context.Context, homeID *int64) (int64, error) {
	query := "SELECT COUNT(*) FROM services WHERE deleted_at IS NULL"
	var args []any
	if homeID != nil {
		query += " AND home_id = ?"
		args = append(args, *homeID)
	}

	var count int64
	if err := s.db.QueryRowContext(ctx, query, args...).Scan(&count); err != nil {
		return 0, fmt.Errorf("contar servicios: %w", err)
	}
	return count, nil
}

func (s *ServiceStorage) Create(ctx context.Context, svc *models.Service) (*models.Service, error) {
	id, err := insertService(ctx, s.db, svc)
	if err != nil {
		return nil, err
	}
	return s.GetByID(ctx, id)
}

// CreateWithPolicy inserta el servicio y, si policy no es nil, su ficha de
// póliza en auto_services dentro de la misma transacción (SPEC-167 REQ-004).
func (s *ServiceStorage) CreateWithPolicy(ctx context.Context, svc *models.Service, policy *models.AutoServicePolicy) (*models.Service, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("iniciar transacción de servicio: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	id, err := insertService(ctx, tx, svc)
	if err != nil {
		return nil, err
	}

	if policy != nil {
		if svc.Scope != models.ScopeAuto || svc.AutoID == nil {
			return nil, fmt.Errorf("la póliza requiere un servicio de auto")
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO auto_services (auto_id, service_id, coverage_type, policy_number, certificate, insurer_number)
			VALUES (?, ?, ?, ?, ?, ?)
		`, *svc.AutoID, id, policy.CoverageType, policy.PolicyNumber, policy.Certificate, policy.InsurerNumber); err != nil {
			return nil, fmt.Errorf("insertar póliza del servicio: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("confirmar transacción de servicio: %w", err)
	}
	return s.GetByID(ctx, id)
}

// execer abstrae *sql.DB y *sql.Tx para compartir el INSERT.
type execer interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

func insertService(ctx context.Context, db execer, svc *models.Service) (int64, error) {
	result, err := db.ExecContext(ctx, `
		INSERT INTO services (scope, home_id, auto_id, residential_id, name, institution, currency_id, frequency, suggested_amount, active, icon_key, billing_type, billing_day, auto_generate, institution_id, institution_analyzer_id, start_date, end_date, is_recurring, webhook_uuid, automation_account_id)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, svc.Scope, svc.HomeID, svc.AutoID, svc.ResidentialID, svc.Name, svc.Institution, svc.CurrencyID, svc.Frequency, svc.SuggestedAmount, svc.Active, svc.IconKey, svc.BillingType, svc.BillingDay, svc.AutoGenerate, svc.InstitutionID, svc.InstitutionAnalyzerID, svc.StartDate, svc.EndDate, svc.IsRecurring, svc.WebhookUUID, svc.AutomationAccountID)
	if err != nil {
		return 0, fmt.Errorf("insertar servicio: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("obtener id de servicio: %w", err)
	}
	return id, nil
}

// Update actualiza los campos editables de un servicio. No toca webhook_uuid:
// es un identificador generado, único y administrado por SetWebhookUUID. Si se
// incluyera en el UPDATE, un payload de edición sin ese campo lo dejaría vacío,
// rompería el webhook del servicio y chocaría con idx_services_webhook_uuid
// (el índice parcial sólo excluye NULL, no la cadena vacía).
func (s *ServiceStorage) Update(ctx context.Context, svc *models.Service) (*models.Service, error) {
	_, err := s.db.ExecContext(ctx, `
		UPDATE services
		SET scope = ?, home_id = ?, auto_id = ?, residential_id = ?, name = ?, institution = ?, currency_id = ?, frequency = ?,
		    suggested_amount = ?, active = ?, icon_key = ?, billing_type = ?, billing_day = ?, auto_generate = ?,
		    institution_id = ?, institution_analyzer_id = ?, start_date = ?, end_date = ?, is_recurring = ?,
		    automation_account_id = ?,
		    updated_at = CURRENT_TIMESTAMP
		WHERE id = ? AND deleted_at IS NULL
	`, svc.Scope, svc.HomeID, svc.AutoID, svc.ResidentialID, svc.Name, svc.Institution, svc.CurrencyID, svc.Frequency,
		svc.SuggestedAmount, svc.Active, svc.IconKey, svc.BillingType, svc.BillingDay, svc.AutoGenerate,
		svc.InstitutionID, svc.InstitutionAnalyzerID, svc.StartDate, svc.EndDate, svc.IsRecurring,
		svc.AutomationAccountID, svc.ID)
	if err != nil {
		return nil, fmt.Errorf("actualizar servicio: %w", err)
	}
	return s.GetByID(ctx, svc.ID)
}

// SetWebhookUUID asigna (o reemplaza) el webhook_uuid de un servicio (SPEC-069).
func (s *ServiceStorage) SetWebhookUUID(ctx context.Context, id int64, uuid string) error {
	_, err := s.db.ExecContext(ctx, `
		UPDATE services SET webhook_uuid = ?, updated_at = CURRENT_TIMESTAMP
		WHERE id = ? AND deleted_at IS NULL
	`, uuid, id)
	if err != nil {
		return fmt.Errorf("asignar webhook_uuid a servicio: %w", err)
	}
	return nil
}

// SetLastWebhookRequest registra la fecha del último request de webhook
// recibido por el servicio (SPEC-074).
func (s *ServiceStorage) SetLastWebhookRequest(ctx context.Context, id int64, at time.Time) error {
	_, err := s.db.ExecContext(ctx, `
		UPDATE services SET last_webhook_request = ?, updated_at = CURRENT_TIMESTAMP
		WHERE id = ? AND deleted_at IS NULL
	`, at.UTC().Format(time.RFC3339), id)
	if err != nil {
		return fmt.Errorf("registrar último request de webhook: %w", err)
	}
	return nil
}

func (s *ServiceStorage) SoftDelete(ctx context.Context, id int64) error {
	_, err := s.db.ExecContext(ctx, `
		UPDATE services SET deleted_at = CURRENT_TIMESTAMP WHERE id = ? AND deleted_at IS NULL
	`, id)
	if err != nil {
		return fmt.Errorf("eliminar servicio: %w", err)
	}
	return nil
}

func scanService(row *sql.Row) (*models.Service, error) {
	var svc models.Service
	var deletedAt sql.NullTime
	var billingDay sql.NullInt64
	var homeID, autoID, residentialID sql.NullInt64
	var institutionID, institutionAnalyzerID sql.NullInt64
	var latestBillStatus sql.NullString
	var startDate, endDate sql.NullString
	var institution sql.NullString
	var webhookUUID sql.NullString
	var lastWebhookRequest sql.NullTime
	var automationAccountID sql.NullInt64
	if err := row.Scan(&svc.ID, &svc.Scope, &homeID, &autoID, &residentialID, &svc.Name, &institution, &svc.CurrencyID,
		&svc.Frequency, &svc.SuggestedAmount, &svc.Active, &svc.IconKey, &svc.BillingType, &billingDay, &svc.AutoGenerate,
		&institutionID, &institutionAnalyzerID, &startDate, &endDate, &svc.IsRecurring, &webhookUUID,
		&lastWebhookRequest, &automationAccountID, &latestBillStatus, &svc.IsInsurance, &deletedAt, &svc.CreatedAt, &svc.UpdatedAt); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("escanear servicio: %w", err)
	}
	if homeID.Valid {
		svc.HomeID = &homeID.Int64
	}
	if autoID.Valid {
		svc.AutoID = &autoID.Int64
	}
	if residentialID.Valid {
		svc.ResidentialID = &residentialID.Int64
	}
	svc.Institution = institution.String
	svc.WebhookUUID = webhookUUID.String
	if billingDay.Valid {
		v := int(billingDay.Int64)
		svc.BillingDay = &v
	}
	if deletedAt.Valid {
		svc.DeletedAt = &deletedAt.Time
	}
	if institutionID.Valid {
		svc.InstitutionID = &institutionID.Int64
	}
	if institutionAnalyzerID.Valid {
		svc.InstitutionAnalyzerID = &institutionAnalyzerID.Int64
	}
	if startDate.Valid {
		svc.StartDate = &startDate.String
	}
	if endDate.Valid {
		svc.EndDate = &endDate.String
	}
	if latestBillStatus.Valid {
		svc.LatestBillStatus = &latestBillStatus.String
	}
	if lastWebhookRequest.Valid {
		svc.LastWebhookRequest = &lastWebhookRequest.Time
	}
	if automationAccountID.Valid {
		svc.AutomationAccountID = &automationAccountID.Int64
	}
	return &svc, nil
}

func scanServices(rows *sql.Rows) ([]models.Service, error) {
	var services []models.Service
	for rows.Next() {
		var svc models.Service
		var deletedAt sql.NullTime
		var billingDay sql.NullInt64
		var homeID, autoID, residentialID sql.NullInt64
		var institutionID, institutionAnalyzerID sql.NullInt64
		var latestBillStatus sql.NullString
		var startDate, endDate sql.NullString
		var institution sql.NullString
		var webhookUUID sql.NullString
		var lastWebhookRequest sql.NullTime
		var automationAccountID sql.NullInt64
		if err := rows.Scan(&svc.ID, &svc.Scope, &homeID, &autoID, &residentialID, &svc.Name, &institution, &svc.CurrencyID,
			&svc.Frequency, &svc.SuggestedAmount, &svc.Active, &svc.IconKey, &svc.BillingType, &billingDay, &svc.AutoGenerate,
			&institutionID, &institutionAnalyzerID, &startDate, &endDate, &svc.IsRecurring, &webhookUUID,
			&lastWebhookRequest, &automationAccountID, &latestBillStatus, &svc.IsInsurance, &deletedAt, &svc.CreatedAt, &svc.UpdatedAt); err != nil {
			return nil, fmt.Errorf("escanear servicio: %w", err)
		}
		if homeID.Valid {
			svc.HomeID = &homeID.Int64
		}
		if autoID.Valid {
			svc.AutoID = &autoID.Int64
		}
		if residentialID.Valid {
			svc.ResidentialID = &residentialID.Int64
		}
		svc.Institution = institution.String
		svc.WebhookUUID = webhookUUID.String
		if billingDay.Valid {
			v := int(billingDay.Int64)
			svc.BillingDay = &v
		}
		if deletedAt.Valid {
			svc.DeletedAt = &deletedAt.Time
		}
		if institutionID.Valid {
			svc.InstitutionID = &institutionID.Int64
		}
		if institutionAnalyzerID.Valid {
			svc.InstitutionAnalyzerID = &institutionAnalyzerID.Int64
		}
		if startDate.Valid {
			svc.StartDate = &startDate.String
		}
		if endDate.Valid {
			svc.EndDate = &endDate.String
		}
		if latestBillStatus.Valid {
			svc.LatestBillStatus = &latestBillStatus.String
		}
		if lastWebhookRequest.Valid {
			svc.LastWebhookRequest = &lastWebhookRequest.Time
		}
		if automationAccountID.Valid {
			svc.AutomationAccountID = &automationAccountID.Int64
		}
		services = append(services, svc)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return services, nil
}

// ListByAutomationAccountID devuelve los servicios activos vinculados a una
// cuenta de automation (SPEC-110).
func (s *ServiceStorage) ListByAutomationAccountID(ctx context.Context, accountID int64) ([]models.Service, error) {
	rows, err := s.db.QueryContext(ctx,
		"SELECT "+serviceColumns+" FROM services WHERE automation_account_id = ? AND deleted_at IS NULL ORDER BY id",
		accountID)
	if err != nil {
		return nil, fmt.Errorf("listar servicios por cuenta de automation: %w", err)
	}
	defer rows.Close()
	return scanServices(rows)
}

// ClearAutomationAccount desvincula todos los servicios de una cuenta de
// automation (SPEC-110 REQ-018). La relación vive en services.
func (s *ServiceStorage) ClearAutomationAccount(ctx context.Context, accountID int64) error {
	if _, err := s.db.ExecContext(ctx,
		"UPDATE services SET automation_account_id = NULL, updated_at = CURRENT_TIMESTAMP WHERE automation_account_id = ?",
		accountID); err != nil {
		return fmt.Errorf("desvincular servicios de la cuenta %d: %w", accountID, err)
	}
	return nil
}

// SetAutomationAccount vincula un servicio con una cuenta de automation.
func (s *ServiceStorage) SetAutomationAccount(ctx context.Context, serviceID, accountID int64) error {
	result, err := s.db.ExecContext(ctx,
		"UPDATE services SET automation_account_id = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ? AND deleted_at IS NULL",
		accountID, serviceID)
	if err != nil {
		return fmt.Errorf("vincular servicio %d a la cuenta %d: %w", serviceID, accountID, err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("verificar vínculo del servicio %d: %w", serviceID, err)
	}
	if affected == 0 {
		return fmt.Errorf("el servicio %d no existe", serviceID)
	}
	return nil
}
