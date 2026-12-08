package services

import (
	"context"
	"errors"
	"testing"
	"time"
)

// newDebtPaidAtTestService reutiliza la deuda sintética de SPEC-178: la primera
// cuota está pagada el 2026-02-06 y la segunda sigue pendiente.
func newDebtPaidAtTestService(t *testing.T) (*DebtService, context.Context, int64) {
	t.Helper()
	return newDebtReferenceTestService(t)
}

func TestUpdateBillPaidAtUpdatesOnlyDate(t *testing.T) {
	svc, ctx, billID := newDebtPaidAtTestService(t)

	updated, err := svc.UpdateBillPaidAt(ctx, billID, time.Date(2026, 2, 10, 0, 0, 0, 0, time.UTC), nil)
	if err != nil {
		t.Fatalf("UpdateBillPaidAt: %v", err)
	}
	if updated == nil || updated.PaidAt == nil {
		t.Fatalf("cuota sin fecha de pago: %+v", updated)
	}
	if got := updated.PaidAt.Format("2006-01-02"); got != "2026-02-10" {
		t.Fatalf("paid_at = %q, quiero 2026-02-10", got)
	}
	if updated.Status != "paid" {
		t.Fatalf("status = %q, quiero paid", updated.Status)
	}
	if updated.PaymentReference != "demo-reference-001" {
		t.Fatalf("la referencia cambió: %q", updated.PaymentReference)
	}
	if updated.Amount != 100 {
		t.Fatalf("el monto cambió: %v", updated.Amount)
	}
}

func TestUpdateBillPaidAtRejectsFuture(t *testing.T) {
	svc, ctx, billID := newDebtPaidAtTestService(t)

	future := time.Now().UTC().AddDate(0, 0, 2)
	if _, err := svc.UpdateBillPaidAt(ctx, billID, future, nil); !errors.Is(err, ErrPaidAtInvalid) {
		t.Fatalf("error = %v, quiero ErrPaidAtInvalid", err)
	}
}

func TestUpdateBillPaidAtRejectsZero(t *testing.T) {
	svc, ctx, billID := newDebtPaidAtTestService(t)

	if _, err := svc.UpdateBillPaidAt(ctx, billID, time.Time{}, nil); !errors.Is(err, ErrPaidAtInvalid) {
		t.Fatalf("error = %v, quiero ErrPaidAtInvalid", err)
	}
}

func TestUpdateBillPaidAtMissingBill(t *testing.T) {
	svc, ctx, _ := newDebtPaidAtTestService(t)

	if _, err := svc.UpdateBillPaidAt(ctx, 999, time.Date(2026, 2, 10, 0, 0, 0, 0, time.UTC), nil); !errors.Is(err, ErrDebtBillNotFound) {
		t.Fatalf("error = %v, quiero ErrDebtBillNotFound", err)
	}
}

func TestUpdateBillPaidAtUnpaidBill(t *testing.T) {
	svc, ctx, _ := newDebtPaidAtTestService(t)

	bills, err := svc.ListBills(ctx, 1)
	if err != nil || len(bills) != 2 {
		t.Fatalf("ListBills: %d, err %v", len(bills), err)
	}
	if _, err := svc.UpdateBillPaidAt(ctx, bills[1].ID, time.Date(2026, 2, 10, 0, 0, 0, 0, time.UTC), nil); !errors.Is(err, ErrDebtBillNotPaid) {
		t.Fatalf("error = %v, quiero ErrDebtBillNotPaid", err)
	}
}

func TestUpdateBillPaidAtConflict(t *testing.T) {
	svc, ctx, billID := newDebtPaidAtTestService(t)

	expected := "2026-02-07"
	if _, err := svc.UpdateBillPaidAt(ctx, billID, time.Date(2026, 2, 10, 0, 0, 0, 0, time.UTC), &expected); !errors.Is(err, ErrPaidAtConflict) {
		t.Fatalf("error = %v, quiero ErrPaidAtConflict", err)
	}

	bill, err := svc.ListBills(ctx, 1)
	if err != nil || len(bill) == 0 {
		t.Fatalf("ListBills: %v", err)
	}
	if got := bill[0].PaidAt.Format("2006-01-02"); got != "2026-02-06" {
		t.Fatalf("la fecha cambió con CAS fallido: %q", got)
	}
}

func TestUpdateBillPaidAtWithExpected(t *testing.T) {
	svc, ctx, billID := newDebtPaidAtTestService(t)

	expected := "2026-02-06"
	updated, err := svc.UpdateBillPaidAt(ctx, billID, time.Date(2026, 2, 10, 0, 0, 0, 0, time.UTC), &expected)
	if err != nil {
		t.Fatalf("UpdateBillPaidAt con CAS: %v", err)
	}
	if got := updated.PaidAt.Format("2006-01-02"); got != "2026-02-10" {
		t.Fatalf("paid_at = %q, quiero 2026-02-10", got)
	}
}
