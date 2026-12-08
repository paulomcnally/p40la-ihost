package storage

import (
	"context"
	"errors"
	"testing"

	"github.com/paulomcnally/p40la-ihost/internal/db"
)

func newDebtBillReferenceTestDB(t *testing.T) *DebtBillStorage {
	t.Helper()
	database, err := db.OpenDB(":memory:", "../../migrations")
	if err != nil {
		t.Fatalf("abrir db de prueba: %v", err)
	}
	t.Cleanup(func() { database.Close() })

	ctx := context.Background()
	mustExec := func(query string, args ...any) {
		t.Helper()
		if _, err := database.ExecContext(ctx, query, args...); err != nil {
			t.Fatalf("insertar dato de prueba (%q): %v", query, err)
		}
	}

	mustExec("INSERT INTO institutions (name) VALUES ('Banco Demo')")
	mustExec(`INSERT INTO debts (institution_id, identifier, description, total, principal, currency_id, installments_total, installment_amount, interest_rate, payment_day, start_date, status)
		VALUES (1, 'D-DEMO-178', 'Deuda Demo', 300, 300, 1, 3, 100, 0, 5, '2026-01-01', 'activa')`)
	// Cuota 1 pagada con referencia; cuota 2 pendiente; cuota 3 pagada y eliminada.
	mustExec(`INSERT INTO debt_bills (debt_id, installment_number, due_date, amount, status, paid_at, payment_reference)
		VALUES (1, 1, '2026-02-05', 100, 'paid', '2026-02-06 10:00:00', 'demo-reference-001')`)
	mustExec(`INSERT INTO debt_bills (debt_id, installment_number, due_date, amount, status)
		VALUES (1, 2, '2026-03-05', 100, 'pending')`)
	mustExec(`INSERT INTO debt_bills (debt_id, installment_number, due_date, amount, status, paid_at, payment_reference, deleted_at)
		VALUES (1, 3, '2026-04-05', 100, 'paid', '2026-04-06 10:00:00', 'demo-reference-003', CURRENT_TIMESTAMP)`)

	return NewDebtBillStorage(database)
}

func TestDebtBillUpdatePaymentReference(t *testing.T) {
	store := newDebtBillReferenceTestDB(t)
	ctx := context.Background()

	updated, err := store.UpdatePaymentReference(ctx, 1, "demo-reference-002", nil)
	if err != nil {
		t.Fatalf("UpdatePaymentReference: %v", err)
	}
	if updated == nil || updated.PaymentReference != "demo-reference-002" {
		t.Fatalf("cuota actualizada inesperada: %+v", updated)
	}
	if updated.Status != "paid" {
		t.Fatalf("status = %q, quiero paid", updated.Status)
	}
	if updated.PaidAt == nil {
		t.Fatal("paid_at se perdió en la actualización")
	}
	if updated.Amount != 100 || updated.DueDate != "2026-02-05" {
		t.Fatalf("monto o vencimiento cambiaron: %+v", updated)
	}
}

func TestDebtBillUpdatePaymentReferenceWithExpected(t *testing.T) {
	store := newDebtBillReferenceTestDB(t)
	ctx := context.Background()

	expected := "demo-reference-001"
	updated, err := store.UpdatePaymentReference(ctx, 1, "demo-reference-002", &expected)
	if err != nil {
		t.Fatalf("UpdatePaymentReference con CAS: %v", err)
	}
	if updated == nil || updated.PaymentReference != "demo-reference-002" {
		t.Fatalf("cuota actualizada inesperada: %+v", updated)
	}
}

func TestDebtBillUpdatePaymentReferenceConflict(t *testing.T) {
	store := newDebtBillReferenceTestDB(t)
	ctx := context.Background()

	expected := "demo-reference-999"
	if _, err := store.UpdatePaymentReference(ctx, 1, "demo-reference-002", &expected); !errors.Is(err, ErrDebtBillNotPayable) {
		t.Fatalf("error = %v, quiero ErrDebtBillNotPayable", err)
	}
	current, err := store.GetByID(ctx, 1)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if current.PaymentReference != "demo-reference-001" {
		t.Fatalf("la referencia cambió con CAS fallido: %q", current.PaymentReference)
	}
}

func TestDebtBillUpdatePaymentReferenceRejectsUnpaid(t *testing.T) {
	store := newDebtBillReferenceTestDB(t)
	ctx := context.Background()

	if _, err := store.UpdatePaymentReference(ctx, 2, "demo-reference-002", nil); !errors.Is(err, ErrDebtBillNotPayable) {
		t.Fatalf("error = %v, quiero ErrDebtBillNotPayable", err)
	}
}

func TestDebtBillUpdatePaymentReferenceRejectsDeleted(t *testing.T) {
	store := newDebtBillReferenceTestDB(t)
	ctx := context.Background()

	if _, err := store.UpdatePaymentReference(ctx, 3, "demo-reference-002", nil); !errors.Is(err, ErrDebtBillNotPayable) {
		t.Fatalf("error = %v, quiero ErrDebtBillNotPayable", err)
	}
}

func TestDebtBillUpdatePaymentReferenceRejectsMissing(t *testing.T) {
	store := newDebtBillReferenceTestDB(t)
	ctx := context.Background()

	if _, err := store.UpdatePaymentReference(ctx, 99, "demo-reference-002", nil); !errors.Is(err, ErrDebtBillNotPayable) {
		t.Fatalf("error = %v, quiero ErrDebtBillNotPayable", err)
	}
}

func TestDebtBillUpdatePaidAt(t *testing.T) {
	store := newDebtBillReferenceTestDB(t)
	ctx := context.Background()

	updated, err := store.UpdatePaidAt(ctx, 1, "2026-02-10", nil)
	if err != nil {
		t.Fatalf("UpdatePaidAt: %v", err)
	}
	if updated == nil || updated.PaidAt == nil {
		t.Fatalf("cuota sin fecha de pago: %+v", updated)
	}
	if got := updated.PaidAt.Format("2006-01-02"); got != "2026-02-10" {
		t.Fatalf("paid_at = %q, quiero 2026-02-10", got)
	}
	if updated.Status != "paid" || updated.Amount != 100 || updated.DueDate != "2026-02-05" {
		t.Fatalf("estado, monto o vencimiento cambiaron: %+v", updated)
	}
	if updated.PaymentReference != "demo-reference-001" {
		t.Fatalf("la referencia cambió: %q", updated.PaymentReference)
	}
}

func TestDebtBillUpdatePaidAtWithExpected(t *testing.T) {
	store := newDebtBillReferenceTestDB(t)
	ctx := context.Background()

	expected := "2026-02-06"
	updated, err := store.UpdatePaidAt(ctx, 1, "2026-02-10", &expected)
	if err != nil {
		t.Fatalf("UpdatePaidAt con CAS: %v", err)
	}
	if updated == nil || updated.PaidAt.Format("2006-01-02") != "2026-02-10" {
		t.Fatalf("cuota actualizada inesperada: %+v", updated)
	}
}

func TestDebtBillUpdatePaidAtConflict(t *testing.T) {
	store := newDebtBillReferenceTestDB(t)
	ctx := context.Background()

	expected := "2026-02-07"
	if _, err := store.UpdatePaidAt(ctx, 1, "2026-02-10", &expected); !errors.Is(err, ErrDebtBillNotPayable) {
		t.Fatalf("error = %v, quiero ErrDebtBillNotPayable", err)
	}
	current, err := store.GetByID(ctx, 1)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got := current.PaidAt.Format("2006-01-02"); got != "2026-02-06" {
		t.Fatalf("la fecha cambió con CAS fallido: %q", got)
	}
}

func TestDebtBillUpdatePaidAtRejectsUnpaid(t *testing.T) {
	store := newDebtBillReferenceTestDB(t)
	ctx := context.Background()

	if _, err := store.UpdatePaidAt(ctx, 2, "2026-02-10", nil); !errors.Is(err, ErrDebtBillNotPayable) {
		t.Fatalf("error = %v, quiero ErrDebtBillNotPayable", err)
	}
}

func TestDebtBillUpdatePaidAtRejectsDeleted(t *testing.T) {
	store := newDebtBillReferenceTestDB(t)
	ctx := context.Background()

	if _, err := store.UpdatePaidAt(ctx, 3, "2026-02-10", nil); !errors.Is(err, ErrDebtBillNotPayable) {
		t.Fatalf("error = %v, quiero ErrDebtBillNotPayable", err)
	}
}

func TestDebtBillUpdatePaidAtRejectsMissing(t *testing.T) {
	store := newDebtBillReferenceTestDB(t)
	ctx := context.Background()

	if _, err := store.UpdatePaidAt(ctx, 99, "2026-02-10", nil); !errors.Is(err, ErrDebtBillNotPayable) {
		t.Fatalf("error = %v, quiero ErrDebtBillNotPayable", err)
	}
}
