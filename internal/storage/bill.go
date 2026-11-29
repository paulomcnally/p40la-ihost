package storage

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/paulomcnally/p40la-ihost/internal/models"
)

// BillStorage encapsula el acceso a la tabla bills.
type BillStorage struct {
	db *sql.DB
}

// NewBillStorage crea un nuevo BillStorage.
func NewBillStorage(db *sql.DB) *BillStorage {
	return &BillStorage{db: db}
}

// ListByService devuelve las facturas no eliminadas de un servicio.
func (s *BillStorage) ListByService(ctx context.Context, serviceID int64) ([]models.Bill, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, service_id, cycle_id, year, month, amount, invoice_number, status, drive_url,
		       file_hash, issue_date, due_date, paid_at, payment_reference, deleted_at, created_at, updated_at
		FROM bills
		WHERE service_id = ? AND deleted_at IS NULL
		ORDER BY year DESC, month DESC
	`, serviceID)
	if err != nil {
		return nil, fmt.Errorf("listar facturas: %w", err)
	}
	defer rows.Close()

	return scanBills(rows)
}

// LatestByService devuelve la factura más reciente (por año/mes) de un
// servicio, o nil si no tiene ninguna (SPEC-098). Se usa para sugerir el monto
// asignado de una categoría vinculada a servicios.
func (s *BillStorage) LatestByService(ctx context.Context, serviceID int64) (*models.Bill, error) {
	row := s.db.QueryRowContext(ctx, `
		SELECT id, service_id, cycle_id, year, month, amount, invoice_number, status, drive_url,
		       file_hash, issue_date, due_date, paid_at, payment_reference, deleted_at, created_at, updated_at
		FROM bills
		WHERE service_id = ? AND deleted_at IS NULL
		ORDER BY year DESC, month DESC, id DESC
		LIMIT 1
	`, serviceID)
	return scanBill(row)
}

// GetByID busca una factura por su ID.
func (s *BillStorage) GetByID(ctx context.Context, id int64) (*models.Bill, error) {
	row := s.db.QueryRowContext(ctx, `
		SELECT id, service_id, cycle_id, year, month, amount, invoice_number, status, drive_url,
		       file_hash, issue_date, due_date, paid_at, payment_reference, deleted_at, created_at, updated_at
		FROM bills
		WHERE id = ? AND deleted_at IS NULL
	`, id)
	return scanBill(row)
}

// FindByServicePeriod busca una factura existente por servicio, año y mes.
func (s *BillStorage) FindByServicePeriod(ctx context.Context, serviceID int64, year, month int) (*models.Bill, error) {
	row := s.db.QueryRowContext(ctx, `
		SELECT id, service_id, cycle_id, year, month, amount, invoice_number, status, drive_url,
		       file_hash, issue_date, due_date, paid_at, payment_reference, deleted_at, created_at, updated_at
		FROM bills
		WHERE service_id = ? AND year = ? AND month = ? AND deleted_at IS NULL
	`, serviceID, year, month)
	return scanBill(row)
}

// FindByServicePeriodIncludingDeleted busca una factura por servicio, año y mes
// SIN filtrar filas soft-deleted (SPEC-071). Se usa para recuperar una factura
// borrada lógicamente que sigue ocupando la clave UNIQUE(service_id, year, month).
func (s *BillStorage) FindByServicePeriodIncludingDeleted(ctx context.Context, serviceID int64, year, month int) (*models.Bill, error) {
	row := s.db.QueryRowContext(ctx, `
		SELECT id, service_id, cycle_id, year, month, amount, invoice_number, status, drive_url,
		       file_hash, issue_date, due_date, paid_at, payment_reference, deleted_at, created_at, updated_at
		FROM bills
		WHERE service_id = ? AND year = ? AND month = ?
	`, serviceID, year, month)
	return scanBill(row)
}

// FindByServiceFileHash busca una factura que ya fue importada con ese hash
// de archivo para el servicio (dedup de subidas, SPEC-041).
func (s *BillStorage) FindByServiceFileHash(ctx context.Context, serviceID int64, fileHash string) (*models.Bill, error) {
	row := s.db.QueryRowContext(ctx, `
		SELECT id, service_id, cycle_id, year, month, amount, invoice_number, status, drive_url,
		       file_hash, issue_date, due_date, paid_at, payment_reference, deleted_at, created_at, updated_at
		FROM bills
		WHERE service_id = ? AND file_hash = ? AND deleted_at IS NULL
		LIMIT 1
	`, serviceID, fileHash)
	return scanBill(row)
}

// CountByService cuenta las facturas no eliminadas de un servicio (SPEC-167).
func (s *BillStorage) CountByService(ctx context.Context, serviceID int64) (int64, error) {
	var count int64
	if err := s.db.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM bills WHERE service_id = ? AND deleted_at IS NULL", serviceID,
	).Scan(&count); err != nil {
		return 0, fmt.Errorf("contar facturas del servicio: %w", err)
	}
	return count, nil
}

// Create inserta una nueva factura, resolviendo el ciclo del servicio para su
// período (SPEC-091). Todas las vías de creación (auto-gen, scheduler, webhook,
// manual) quedan etiquetadas con el ciclo que contiene el período.
func (s *BillStorage) Create(ctx context.Context, bill *models.Bill) (*models.Bill, error) {
	cycleID, err := s.resolveCycleForPeriod(ctx, bill.ServiceID, bill.Year, bill.Month)
	if err != nil {
		return nil, err
	}
	if cycleID != nil {
		bill.CycleID = cycleID
	}
	result, err := s.db.ExecContext(ctx, `
		INSERT INTO bills (service_id, cycle_id, year, month, amount, invoice_number, status, drive_url, file_hash, issue_date, due_date)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, bill.ServiceID, bill.CycleID, bill.Year, bill.Month, bill.Amount, bill.InvoiceNumber, bill.Status, bill.DriveURL, bill.FileHash, bill.IssueDate, bill.DueDate)
	if err != nil {
		return nil, fmt.Errorf("insertar factura: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("obtener id de factura: %w", err)
	}
	return s.GetByID(ctx, id)
}

// resolveCycleForPeriod devuelve el cycle_id que contiene el período de la
// factura (YYYY-MM-01; YYYY-01-01 para anuales). Si ningún ciclo contiene el
// período, cae al último ciclo del servicio; si no hay ciclos, nil.
func (s *BillStorage) resolveCycleForPeriod(ctx context.Context, serviceID int64, year, month int) (*int64, error) {
	monthDate := month
	if monthDate == 0 {
		monthDate = 1
	}
	period := fmt.Sprintf("%04d-%02d-01", year, monthDate)

	var id sql.NullInt64
	if err := s.db.QueryRowContext(ctx, `
		SELECT id FROM service_cycles
		WHERE service_id = ?
		  AND start_date IS NOT NULL AND start_date <= ?
		  AND (end_date IS NULL OR end_date >= ?)
		ORDER BY sequence DESC
		LIMIT 1
	`, serviceID, period, period).Scan(&id); err != nil && err != sql.ErrNoRows {
		return nil, fmt.Errorf("resolver ciclo de factura: %w", err)
	}
	if id.Valid {
		return &id.Int64, nil
	}
	if err := s.db.QueryRowContext(ctx, `
		SELECT id FROM service_cycles WHERE service_id = ? ORDER BY sequence DESC LIMIT 1
	`, serviceID).Scan(&id); err != nil && err != sql.ErrNoRows {
		return nil, fmt.Errorf("resolver último ciclo de factura: %w", err)
	}
	if id.Valid {
		return &id.Int64, nil
	}
	return nil, nil
}

// Update actualiza una factura existente. No toca paid_at ni payment_reference:
// esos campos se gestionan solo a través del flujo de pago (SPEC-043) para no
// pisarlos en ediciones posteriores.
func (s *BillStorage) Update(ctx context.Context, bill *models.Bill) (*models.Bill, error) {
	_, err := s.db.ExecContext(ctx, `
		UPDATE bills
		SET year = ?, month = ?, amount = ?, invoice_number = ?, status = ?, drive_url = ?, file_hash = ?,
		    updated_at = CURRENT_TIMESTAMP
		WHERE id = ? AND deleted_at IS NULL
	`, bill.Year, bill.Month, bill.Amount, bill.InvoiceNumber, bill.Status, bill.DriveURL, bill.FileHash, bill.ID)
	if err != nil {
		return nil, fmt.Errorf("actualizar factura: %w", err)
	}
	return s.GetByID(ctx, bill.ID)
}

// UpdateFromExtracted actualiza solo los campos provistos por el analizador.
func (s *BillStorage) UpdateFromExtracted(ctx context.Context, billID int64, amount float64, invoiceNumber, fileHash string) error {
	_, err := s.db.ExecContext(ctx, `
		UPDATE bills
		SET amount = ?, invoice_number = ?, file_hash = ?, updated_at = CURRENT_TIMESTAMP
		WHERE id = ? AND deleted_at IS NULL
	`, amount, invoiceNumber, fileHash, billID)
	if err != nil {
		return fmt.Errorf("actualizar factura desde analizador: %w", err)
	}
	return nil
}

// UpdateWebhookFields actualiza los campos descriptivos provistos por el
// webhook (SPEC-069/081): monto, número de factura, drive_url y las fechas de
// emisión/vencimiento. No toca status, paid_at ni payment_reference (el estado
// se gestiona según el status enviado). issue_date/due_date usan COALESCE para
// no borrar el valor previo cuando el webhook no los envía (semántica aditiva).
func (s *BillStorage) UpdateWebhookFields(ctx context.Context, billID int64, amount float64, invoiceNumber, driveURL string, issueDate, dueDate *string) error {
	_, err := s.db.ExecContext(ctx, `
		UPDATE bills
		SET amount = ?, invoice_number = ?, drive_url = ?,
		    issue_date = COALESCE(?, issue_date), due_date = COALESCE(?, due_date),
		    updated_at = CURRENT_TIMESTAMP
		WHERE id = ? AND deleted_at IS NULL
	`, amount, invoiceNumber, driveURL, issueDate, dueDate, billID)
	if err != nil {
		return fmt.Errorf("actualizar factura desde webhook: %w", err)
	}
	return nil
}

// Pay marca una factura como pagada persistiendo la fecha de pago, el
// comprobante (Google Drive, opcional) y la referencia del pago (opcional, SPEC-043).
func (s *BillStorage) Pay(ctx context.Context, id int64, paidAt time.Time, driveURL, paymentReference string) (*models.Bill, error) {
	_, err := s.db.ExecContext(ctx, `
		UPDATE bills
		SET status = 'paid', paid_at = ?, drive_url = ?, payment_reference = ?,
		    updated_at = CURRENT_TIMESTAMP
		WHERE id = ? AND deleted_at IS NULL
	`, paidAt, driveURL, paymentReference, id)
	if err != nil {
		return nil, fmt.Errorf("marcar factura como pagada: %w", err)
	}
	return s.GetByID(ctx, id)
}

// MarkPending revierte una factura a pendiente limpiando paid_at y
// payment_reference (SPEC-069). Se usa cuando el webhook envía status "pending".
func (s *BillStorage) MarkPending(ctx context.Context, id int64) error {
	_, err := s.db.ExecContext(ctx, `
		UPDATE bills
		SET status = 'pending', paid_at = NULL, payment_reference = NULL,
		    updated_at = CURRENT_TIMESTAMP
		WHERE id = ? AND deleted_at IS NULL
	`, id)
	if err != nil {
		return fmt.Errorf("marcar factura como pendiente: %w", err)
	}
	return nil
}

// SoftDelete marca una factura como eliminada.
func (s *BillStorage) SoftDelete(ctx context.Context, id int64) error {
	_, err := s.db.ExecContext(ctx, `
		UPDATE bills
		SET deleted_at = CURRENT_TIMESTAMP
		WHERE id = ? AND deleted_at IS NULL
	`, id)
	if err != nil {
		return fmt.Errorf("eliminar factura: %w", err)
	}
	return nil
}

// Reactivate limpia deleted_at de una factura soft-deleted para que vuelva a
// estar activa (SPEC-071). Se usa cuando el webhook recibe un período cuya
// factura fue borrada lógicamente desde la UI y sigue ocupando la clave UNIQUE.
func (s *BillStorage) Reactivate(ctx context.Context, id int64) error {
	_, err := s.db.ExecContext(ctx, `
		UPDATE bills
		SET deleted_at = NULL, updated_at = CURRENT_TIMESTAMP
		WHERE id = ? AND deleted_at IS NOT NULL
	`, id)
	if err != nil {
		return fmt.Errorf("reactivar factura: %w", err)
	}
	return nil
}

// ListPendingWithDetails devuelve las facturas pendientes con contexto de
// casa, institución, servicio, moneda y fecha de vencimiento, excluyendo
// servicios eliminados (SPEC-031, SPEC-084).
func (s *BillStorage) ListPendingWithDetails(ctx context.Context) ([]models.PendingBillDetail, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT b.id, b.service_id, b.year, b.month, b.amount, b.status, b.due_date, b.created_at,
		       s.home_id,
		       COALESCE(h.name, CASE
		           WHEN a.id IS NOT NULL THEN TRIM(a.brand || ' ' || a.model ||
		               CASE WHEN a.placa <> '' THEN ' (' || a.placa || ')' ELSE '' END)
		           ELSE ''
		       END),
		       COALESCE(s.scope, 'home'),
		       COALESCE(i.name, s.institution, ''), s.name, COALESCE(c.symbol, ''), COALESCE(c.code, '')
		FROM bills b
		JOIN services s ON s.id = b.service_id AND s.deleted_at IS NULL
		LEFT JOIN homes h ON h.id = s.home_id
		LEFT JOIN autos a ON a.id = s.auto_id
		LEFT JOIN institutions i ON i.id = s.institution_id
		LEFT JOIN currencies c ON c.id = s.currency_id
		WHERE b.status = 'pending' AND b.deleted_at IS NULL
		ORDER BY b.created_at ASC
	`)
	if err != nil {
		return nil, fmt.Errorf("listar facturas pendientes: %w", err)
	}
	defer rows.Close()

	var pending []models.PendingBillDetail
	for rows.Next() {
		var d models.PendingBillDetail
		var dueDate sql.NullString
		var homeID sql.NullInt64
		if err := rows.Scan(&d.BillID, &d.ServiceID, &d.Year, &d.Month, &d.Amount, &d.Status,
			&dueDate, &d.CreatedAt, &homeID, &d.HomeName, &d.TargetType, &d.Institution, &d.ServiceName, &d.CurrencySymbol, &d.CurrencyCode); err != nil {
			return nil, fmt.Errorf("escanear factura pendiente: %w", err)
		}
		if homeID.Valid {
			d.HomeID = homeID.Int64
		}
		if dueDate.Valid {
			d.DueDate = &dueDate.String
		}
		pending = append(pending, d)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterar facturas pendientes: %w", err)
	}
	return pending, nil
}

func scanBill(row *sql.Row) (*models.Bill, error) {
	var b models.Bill
	var deletedAt, paidAt sql.NullTime
	var cycleID sql.NullInt64
	var invoiceNumber, driveURL, fileHash, paymentReference, issueDate, dueDate sql.NullString
	if err := row.Scan(&b.ID, &b.ServiceID, &cycleID, &b.Year, &b.Month, &b.Amount,
		&invoiceNumber, &b.Status, &driveURL, &fileHash, &issueDate, &dueDate,
		&paidAt, &paymentReference, &deletedAt, &b.CreatedAt, &b.UpdatedAt); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("escanear factura: %w", err)
	}
	if cycleID.Valid {
		b.CycleID = &cycleID.Int64
	}
	if deletedAt.Valid {
		b.DeletedAt = &deletedAt.Time
	}
	if paidAt.Valid {
		b.PaidAt = &paidAt.Time
	}
	b.InvoiceNumber = invoiceNumber.String
	b.DriveURL = driveURL.String
	b.FileHash = fileHash.String
	b.PaymentReference = paymentReference.String
	if issueDate.Valid {
		b.IssueDate = &issueDate.String
	}
	if dueDate.Valid {
		b.DueDate = &dueDate.String
	}
	return &b, nil
}

func scanBills(rows *sql.Rows) ([]models.Bill, error) {
	var bills []models.Bill
	for rows.Next() {
		var b models.Bill
		var deletedAt, paidAt sql.NullTime
		var cycleID sql.NullInt64
		var invoiceNumber, driveURL, fileHash, paymentReference, issueDate, dueDate sql.NullString
		if err := rows.Scan(&b.ID, &b.ServiceID, &cycleID, &b.Year, &b.Month, &b.Amount,
			&invoiceNumber, &b.Status, &driveURL, &fileHash, &issueDate, &dueDate,
			&paidAt, &paymentReference, &deletedAt, &b.CreatedAt, &b.UpdatedAt); err != nil {
			return nil, fmt.Errorf("escanear factura: %w", err)
		}
		if cycleID.Valid {
			b.CycleID = &cycleID.Int64
		}
		if deletedAt.Valid {
			b.DeletedAt = &deletedAt.Time
		}
		if paidAt.Valid {
			b.PaidAt = &paidAt.Time
		}
		b.InvoiceNumber = invoiceNumber.String
		b.DriveURL = driveURL.String
		b.FileHash = fileHash.String
		b.PaymentReference = paymentReference.String
		if issueDate.Valid {
			b.IssueDate = &issueDate.String
		}
		if dueDate.Valid {
			b.DueDate = &dueDate.String
		}
		bills = append(bills, b)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return bills, nil
}
