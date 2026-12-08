package storage

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/paulomcnally/p40la-ihost/internal/models"
)

// DebtBillStorage encapsula el acceso a la tabla debt_bills (cuotas).
type DebtBillStorage struct {
	db *sql.DB
}

// NewDebtBillStorage crea un nuevo DebtBillStorage.
func NewDebtBillStorage(db *sql.DB) *DebtBillStorage {
	return &DebtBillStorage{db: db}
}

const debtBillColumns = `
	db.id, db.debt_id, COALESCE(d.description, ''), COALESCE(i.name, ''),
	COALESCE(c.code, ''), COALESCE(d.status, ''), db.installment_number, db.due_date, db.issue_date, db.amount,
	db.status, db.paid_at, db.payment_reference, db.deleted_at,
	db.created_at, db.updated_at
`

const debtBillJoins = `
	FROM debt_bills db
	LEFT JOIN debts d ON d.id = db.debt_id AND d.deleted_at IS NULL
	LEFT JOIN institutions i ON i.id = d.institution_id
	LEFT JOIN currencies c ON c.id = d.currency_id
`

// ListByDebt devuelve las cuotas no eliminadas de una deuda.
func (s *DebtBillStorage) ListByDebt(ctx context.Context, debtID int64) ([]models.DebtBill, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT `+debtBillColumns+`
		`+debtBillJoins+`
		WHERE db.debt_id = ? AND db.deleted_at IS NULL
		ORDER BY db.installment_number
	`, debtID)
	if err != nil {
		return nil, fmt.Errorf("listar cuotas de deuda: %w", err)
	}
	defer rows.Close()

	return scanDebtBills(rows)
}

// GetByID busca una cuota por su ID.
func (s *DebtBillStorage) GetByID(ctx context.Context, id int64) (*models.DebtBill, error) {
	row := s.db.QueryRowContext(ctx, `
		SELECT `+debtBillColumns+`
		`+debtBillJoins+`
		WHERE db.id = ? AND db.deleted_at IS NULL
	`, id)
	return scanDebtBill(row)
}

// FindByDebtInstallment busca una cuota por deuda y número (dedup), incluyendo
// cuotas eliminadas lógicamente para poder reutilizarlas (SPEC-104).
func (s *DebtBillStorage) FindByDebtInstallment(ctx context.Context, debtID int64, number int) (*models.DebtBill, error) {
	row := s.db.QueryRowContext(ctx, `
		SELECT `+debtBillColumns+`
		`+debtBillJoins+`
		WHERE db.debt_id = ? AND db.installment_number = ?
	`, debtID, number)
	return scanDebtBill(row)
}

// Restore reactiva una cuota eliminada lógicamente, actualizando fecha de
// vencimiento y monto (SPEC-104). Conserva su estado de pago.
func (s *DebtBillStorage) Restore(ctx context.Context, id int64, dueDate string, amount float64) error {
	_, err := s.db.ExecContext(ctx, `
		UPDATE debt_bills
		SET deleted_at = NULL, due_date = ?, amount = ?, updated_at = CURRENT_TIMESTAMP
		WHERE id = ?
	`, dueDate, amount, id)
	if err != nil {
		return fmt.Errorf("restaurar cuota: %w", err)
	}
	return nil
}

// ListDueOnDate devuelve las cuotas pending que vencen en una fecha dada
// (email diario agrupado, SPEC-054).
func (s *DebtBillStorage) ListDueOnDate(ctx context.Context, date string) ([]models.DebtBill, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT `+debtBillColumns+`
		`+debtBillJoins+`
		WHERE db.due_date = ? AND db.status = 'pending' AND db.deleted_at IS NULL
		ORDER BY db.amount DESC
	`, date)
	if err != nil {
		return nil, fmt.Errorf("listar cuotas por vencimiento: %w", err)
	}
	defer rows.Close()

	return scanDebtBills(rows)
}

// ListPaidWithDetails devuelve las cuotas pagadas con contexto de deuda,
// institución y moneda. Es la base del matching de comprobantes (SPEC-127).
func (s *DebtBillStorage) ListPaidWithDetails(ctx context.Context) ([]models.DebtBill, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT `+debtBillColumns+`
		`+debtBillJoins+`
		WHERE db.status = 'paid' AND db.deleted_at IS NULL
		ORDER BY db.paid_at DESC, db.id DESC
	`)
	if err != nil {
		return nil, fmt.Errorf("listar cuotas pagadas: %w", err)
	}
	defer rows.Close()

	return scanDebtBills(rows)
}

// FindByPaymentReference busca una cuota por referencia de pago exacta.
// Se usa para detectar referencias duplicadas (SPEC-127, CA-011).
func (s *DebtBillStorage) FindByPaymentReference(ctx context.Context, reference string) (*models.DebtBill, error) {
	row := s.db.QueryRowContext(ctx, `
		SELECT `+debtBillColumns+`
		`+debtBillJoins+`
		WHERE db.payment_reference = ? AND db.deleted_at IS NULL
		ORDER BY db.id
		LIMIT 1
	`, reference)
	return scanDebtBill(row)
}

// ListByMonth devuelve las cuotas no eliminadas cuyo vencimiento cae en un
// mes (YYYY-MM), para la vista Calendario (SPEC-054).
func (s *DebtBillStorage) ListByMonth(ctx context.Context, year, month int) ([]models.DebtBill, error) {
	prefix := fmt.Sprintf("%04d-%02d", year, month)
	rows, err := s.db.QueryContext(ctx, `
		SELECT `+debtBillColumns+`
		`+debtBillJoins+`
		WHERE substr(db.due_date, 1, 7) = ? AND db.deleted_at IS NULL
		ORDER BY db.due_date, db.installment_number
	`, prefix)
	if err != nil {
		return nil, fmt.Errorf("listar cuotas del mes: %w", err)
	}
	defer rows.Close()

	return scanDebtBills(rows)
}

// ListPendingWithDetails devuelve las cuotas pendientes con contexto de
// deuda, institución y moneda, excluyendo deudas eliminadas (SPEC-080).
func (s *DebtBillStorage) ListPendingWithDetails(ctx context.Context) ([]models.PendingDebtDetail, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT db.debt_id, COALESCE(d.description, ''), COALESCE(i.name, ''),
		       db.due_date, db.amount, COALESCE(c.symbol, ''), COALESCE(c.code, '')
		FROM debt_bills db
		JOIN debts d ON d.id = db.debt_id AND d.deleted_at IS NULL
		LEFT JOIN institutions i ON i.id = d.institution_id
		LEFT JOIN currencies c ON c.id = d.currency_id
		WHERE db.status = 'pending' AND db.deleted_at IS NULL
		ORDER BY db.due_date ASC
	`)
	if err != nil {
		return nil, fmt.Errorf("listar cuotas pendientes: %w", err)
	}
	defer rows.Close()

	var pending []models.PendingDebtDetail
	for rows.Next() {
		var d models.PendingDebtDetail
		if err := rows.Scan(&d.DebtID, &d.DebtDescription, &d.InstitutionName,
			&d.DueDate, &d.Amount, &d.CurrencySymbol, &d.CurrencyCode); err != nil {
			return nil, fmt.Errorf("escanear cuota pendiente: %w", err)
		}
		pending = append(pending, d)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterar cuotas pendientes: %w", err)
	}
	return pending, nil
}

// Create inserta una nueva cuota.
func (s *DebtBillStorage) Create(ctx context.Context, bill *models.DebtBill) (*models.DebtBill, error) {
	result, err := s.db.ExecContext(ctx, `
		INSERT INTO debt_bills (debt_id, installment_number, due_date, issue_date, amount, status)
		VALUES (?, ?, ?, ?, ?, ?)
	`, bill.DebtID, bill.InstallmentNumber, bill.DueDate, bill.IssueDate, bill.Amount, bill.Status)
	if err != nil {
		return nil, fmt.Errorf("insertar cuota: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("obtener id de cuota: %w", err)
	}
	return s.GetByID(ctx, id)
}

// Pay marca una cuota como pagada persistiendo fecha de pago y referencia.
// La fecha se guarda como día de calendario YYYY-MM-DD (SPEC-185).
func (s *DebtBillStorage) Pay(ctx context.Context, id int64, paidAt time.Time, paymentReference string) (*models.DebtBill, error) {
	_, err := s.db.ExecContext(ctx, `
		UPDATE debt_bills
		SET status = 'paid', paid_at = ?, payment_reference = ?,
		    updated_at = CURRENT_TIMESTAMP
		WHERE id = ? AND deleted_at IS NULL
	`, paidAt.Format("2006-01-02"), paymentReference, id)
	if err != nil {
		return nil, fmt.Errorf("marcar cuota como pagada: %w", err)
	}
	return s.GetByID(ctx, id)
}

// UpdatePaymentReference actualiza solo la referencia de pago de una cuota
// pagada (SPEC-178). Cuando expected no es nil el UPDATE es condicional (CAS):
// solo aplica si la referencia actual coincide. Si no afecta filas devuelve
// ErrDebtBillNotPayable para que el servicio reclasifique el motivo.
func (s *DebtBillStorage) UpdatePaymentReference(ctx context.Context, id int64, reference string, expected *string) (*models.DebtBill, error) {
	var expectedValue any
	if expected != nil {
		expectedValue = *expected
	}
	result, err := s.db.ExecContext(ctx, `
		UPDATE debt_bills
		SET payment_reference = ?, updated_at = CURRENT_TIMESTAMP
		WHERE id = ? AND status = 'paid' AND deleted_at IS NULL
		  AND (? IS NULL OR COALESCE(payment_reference, '') = ?)
	`, reference, id, expectedValue, expectedValue)
	if err != nil {
		return nil, fmt.Errorf("actualizar referencia de la cuota: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return nil, fmt.Errorf("verificar actualización de la referencia: %w", err)
	}
	if affected == 0 {
		return nil, ErrDebtBillNotPayable
	}
	return s.GetByID(ctx, id)
}

// UpdatePaidAt corrige solo la fecha de pago de una cuota pagada (SPEC-185).
// paidAt se persiste como fecha de calendario YYYY-MM-DD. Cuando expected no es
// nil el UPDATE es condicional (CAS) y compara la porción de fecha, porque en la
// base conviven filas legacy con hora y con sufijo de zona. Si no afecta filas
// devuelve ErrDebtBillNotPayable para que el servicio reclasifique el motivo.
func (s *DebtBillStorage) UpdatePaidAt(ctx context.Context, id int64, paidAt string, expected *string) (*models.DebtBill, error) {
	var expectedValue any
	if expected != nil {
		expectedValue = *expected
	}
	result, err := s.db.ExecContext(ctx, `
		UPDATE debt_bills
		SET paid_at = ?, updated_at = CURRENT_TIMESTAMP
		WHERE id = ? AND status = 'paid' AND deleted_at IS NULL
		  AND (? IS NULL OR substr(paid_at, 1, 10) = ?)
	`, paidAt, id, expectedValue, expectedValue)
	if err != nil {
		return nil, fmt.Errorf("actualizar la fecha de pago de la cuota: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return nil, fmt.Errorf("verificar actualización de la fecha de pago: %w", err)
	}
	if affected == 0 {
		return nil, ErrDebtBillNotPayable
	}
	return s.GetByID(ctx, id)
}

// SoftDeleteByDebt marca como eliminadas todas las cuotas de una deuda.
func (s *DebtBillStorage) SoftDeleteByDebt(ctx context.Context, debtID int64) error {
	_, err := s.db.ExecContext(ctx, `
		UPDATE debt_bills SET deleted_at = CURRENT_TIMESTAMP
		WHERE debt_id = ? AND deleted_at IS NULL
	`, debtID)
	if err != nil {
		return fmt.Errorf("eliminar cuotas de deuda: %w", err)
	}
	return nil
}

// SoftDeleteOverflow marca como eliminadas las cuotas cuyo número supera el
// total de cuotas configurado en la deuda (SPEC-104, REQ-009b).
func (s *DebtBillStorage) SoftDeleteOverflow(ctx context.Context, debtID int64, maxInstallment int) error {
	if maxInstallment < 1 {
		return nil
	}
	_, err := s.db.ExecContext(ctx, `
		UPDATE debt_bills
		SET deleted_at = CURRENT_TIMESTAMP, updated_at = CURRENT_TIMESTAMP
		WHERE debt_id = ? AND installment_number > ? AND deleted_at IS NULL
	`, debtID, maxInstallment)
	if err != nil {
		return fmt.Errorf("eliminar cuotas sobrantes de deuda: %w", err)
	}
	return nil
}

// FinalizeCompleted marca como finalizadas todas las deudas activas que ya no
// tienen cuotas pendientes (SPEC-104, REQ-002). Es idempotente.
func (s *DebtBillStorage) FinalizeCompleted(ctx context.Context) (int64, error) {
	result, err := s.db.ExecContext(ctx, `
		UPDATE debts
		SET status = 'finalizada', updated_at = CURRENT_TIMESTAMP
		WHERE status = 'activa' AND deleted_at IS NULL
		  AND EXISTS (
		    SELECT 1 FROM debt_bills b
		    WHERE b.debt_id = debts.id AND b.deleted_at IS NULL
		  )
		  AND NOT EXISTS (
		    SELECT 1 FROM debt_bills b
		    WHERE b.debt_id = debts.id AND b.deleted_at IS NULL AND b.status = 'pending'
		  )
	`)
	if err != nil {
		return 0, fmt.Errorf("finalizar deudas completas: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("contar deudas finalizadas: %w", err)
	}
	return affected, nil
}

// FinalizeIfCompleted finaliza una deuda puntual si está activa y ya no le
// quedan cuotas pendientes (SPEC-104, REQ-001). Devuelve true si la cerró.
func (s *DebtBillStorage) FinalizeIfCompleted(ctx context.Context, debtID int64) (bool, error) {
	result, err := s.db.ExecContext(ctx, `
		UPDATE debts
		SET status = 'finalizada', updated_at = CURRENT_TIMESTAMP
		WHERE id = ? AND status = 'activa' AND deleted_at IS NULL
		  AND EXISTS (
		    SELECT 1 FROM debt_bills b
		    WHERE b.debt_id = debts.id AND b.deleted_at IS NULL
		  )
		  AND NOT EXISTS (
		    SELECT 1 FROM debt_bills b
		    WHERE b.debt_id = debts.id AND b.deleted_at IS NULL AND b.status = 'pending'
		  )
	`, debtID)
	if err != nil {
		return false, fmt.Errorf("finalizar deuda completa: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("contar deudas finalizadas: %w", err)
	}
	return affected > 0, nil
}

func scanDebtBill(row *sql.Row) (*models.DebtBill, error) {
	var b models.DebtBill
	var deletedAt, paidAt sql.NullTime
	var debtDescription, institutionName, currencyCode, debtStatus, paymentReference, issueDate sql.NullString
	if err := row.Scan(&b.ID, &b.DebtID, &debtDescription, &institutionName,
		&currencyCode, &debtStatus, &b.InstallmentNumber, &b.DueDate, &issueDate, &b.Amount,
		&b.Status, &paidAt, &paymentReference, &deletedAt, &b.CreatedAt, &b.UpdatedAt); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("escanear cuota: %w", err)
	}
	b.DebtDescription = debtDescription.String
	b.InstitutionName = institutionName.String
	b.CurrencyCode = currencyCode.String
	b.DebtStatus = debtStatus.String
	b.PaymentReference = paymentReference.String
	if issueDate.Valid {
		b.IssueDate = &issueDate.String
	}
	if deletedAt.Valid {
		b.DeletedAt = &deletedAt.Time
	}
	if paidAt.Valid {
		b.PaidAt = &paidAt.Time
	}
	return &b, nil
}

func scanDebtBills(rows *sql.Rows) ([]models.DebtBill, error) {
	var bills []models.DebtBill
	for rows.Next() {
		var b models.DebtBill
		var deletedAt, paidAt sql.NullTime
		var debtDescription, institutionName, currencyCode, debtStatus, paymentReference, issueDate sql.NullString
		if err := rows.Scan(&b.ID, &b.DebtID, &debtDescription, &institutionName,
			&currencyCode, &debtStatus, &b.InstallmentNumber, &b.DueDate, &issueDate, &b.Amount,
			&b.Status, &paidAt, &paymentReference, &deletedAt, &b.CreatedAt, &b.UpdatedAt); err != nil {
			return nil, fmt.Errorf("escanear cuota: %w", err)
		}
		b.DebtDescription = debtDescription.String
		b.InstitutionName = institutionName.String
		b.CurrencyCode = currencyCode.String
		b.DebtStatus = debtStatus.String
		b.PaymentReference = paymentReference.String
		if issueDate.Valid {
			b.IssueDate = &issueDate.String
		}
		if deletedAt.Valid {
			b.DeletedAt = &deletedAt.Time
		}
		if paidAt.Valid {
			b.PaidAt = &paidAt.Time
		}
		bills = append(bills, b)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return bills, nil
}
