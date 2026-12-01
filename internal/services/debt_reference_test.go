package services

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/paulomcnally/p40la-ihost/internal/db"
	"github.com/paulomcnally/p40la-ihost/internal/models"
	"github.com/paulomcnally/p40la-ihost/internal/storage"
)

// newDebtReferenceTestService crea una deuda sintética de dos cuotas con la
// primera pagada (demo-reference-001) y otra deuda con una cuota pagada con
// demo-reference-009 para probar duplicados (SPEC-178).
func newDebtReferenceTestService(t *testing.T) (*DebtService, context.Context, int64) {
	t.Helper()

	database, err := db.OpenDB(":memory:", "../../migrations")
	if err != nil {
		t.Fatalf("abrir db de prueba: %v", err)
	}
	t.Cleanup(func() { database.Close() })

	ctx := context.Background()
	if _, err := database.ExecContext(ctx, "INSERT INTO institutions (name) VALUES ('Banco Demo')"); err != nil {
		t.Fatalf("insertar institución: %v", err)
	}

	svc := NewDebtService(
		storage.NewDebtStorage(database),
		storage.NewDebtBillStorage(database),
		storage.NewInstitutionStorage(database),
		storage.NewCurrencyStorage(database),
		t.TempDir(),
	)

	createPaidDebt := func(identifier string, reference string) *models.Debt {
		debt, createErr := svc.Create(ctx, &models.Debt{
			InstitutionID:     1,
			Identifier:        identifier,
			Description:       "Deuda Demo",
			Total:             100,
			Principal:         100,
			CurrencyID:        1,
			InstallmentsTotal: 1,
			InstallmentAmount: 100,
			PaymentDay:        5,
			StartDate:         "2026-01-01",
			Status:            DebtStatusActive,
		})
		if createErr != nil {
			t.Fatalf("crear deuda %s: %v", identifier, createErr)
		}
		bills, listErr := svc.ListBills(ctx, debt.ID)
		if listErr != nil || len(bills) != 1 {
			t.Fatalf("ListBills %s: %d cuotas, err %v", identifier, len(bills), listErr)
		}
		if _, payErr := svc.PayBill(ctx, bills[0].ID,
			time.Date(2026, 2, 6, 0, 0, 0, 0, time.UTC), reference); payErr != nil {
			t.Fatalf("pagar cuota %s: %v", identifier, payErr)
		}
		return debt
	}

	debt, err := svc.Create(ctx, &models.Debt{
		InstitutionID:     1,
		Identifier:        "D-DEMO-178",
		Description:       "Deuda Demo",
		Total:             200,
		Principal:         200,
		CurrencyID:        1,
		InstallmentsTotal: 2,
		InstallmentAmount: 100,
		PaymentDay:        5,
		StartDate:         "2026-01-01",
		Status:            DebtStatusActive,
	})
	if err != nil {
		t.Fatalf("crear deuda: %v", err)
	}
	bills, err := svc.ListBills(ctx, debt.ID)
	if err != nil || len(bills) != 2 {
		t.Fatalf("ListBills: %d cuotas, err %v", len(bills), err)
	}
	if _, err := svc.PayBill(ctx, bills[0].ID,
		time.Date(2026, 2, 6, 0, 0, 0, 0, time.UTC), "demo-reference-001"); err != nil {
		t.Fatalf("pagar primera cuota: %v", err)
	}

	createPaidDebt("D-DEMO-178-B", "demo-reference-009")

	return svc, ctx, bills[0].ID
}

func TestUpdateBillPaymentReferenceUpdatesOnlyReference(t *testing.T) {
	svc, ctx, billID := newDebtReferenceTestService(t)

	updated, err := svc.UpdateBillPaymentReference(ctx, billID, "  demo-reference-002  ", nil)
	if err != nil {
		t.Fatalf("UpdateBillPaymentReference: %v", err)
	}
	if updated == nil || updated.PaymentReference != "demo-reference-002" {
		t.Fatalf("referencia no actualizada ni recortada: %+v", updated)
	}
	if updated.Status != "paid" {
		t.Fatalf("status = %q, quiero paid", updated.Status)
	}
	if updated.PaidAt == nil {
		t.Fatal("paid_at se perdió")
	}
	if updated.Amount != 100 || updated.DueDate == "" {
		t.Fatalf("monto o vencimiento cambiaron: %+v", updated)
	}
}

func TestUpdateBillPaymentReferenceUnchanged(t *testing.T) {
	svc, ctx, billID := newDebtReferenceTestService(t)

	updated, err := svc.UpdateBillPaymentReference(ctx, billID, "demo-reference-001", nil)
	if err != nil {
		t.Fatalf("UpdateBillPaymentReference sin cambios: %v", err)
	}
	if updated == nil || updated.PaymentReference != "demo-reference-001" {
		t.Fatalf("cuota inesperada: %+v", updated)
	}
}

func TestUpdateBillPaymentReferenceMissingBill(t *testing.T) {
	svc, ctx, _ := newDebtReferenceTestService(t)

	if _, err := svc.UpdateBillPaymentReference(ctx, 999, "demo-reference-002", nil); !errors.Is(err, ErrDebtBillNotFound) {
		t.Fatalf("error = %v, quiero ErrDebtBillNotFound", err)
	}
}

func TestUpdateBillPaymentReferenceUnpaidBill(t *testing.T) {
	svc, ctx, _ := newDebtReferenceTestService(t)

	bills, err := svc.ListBills(ctx, 1)
	if err != nil || len(bills) != 2 {
		t.Fatalf("ListBills: %d, err %v", len(bills), err)
	}
	if _, err := svc.UpdateBillPaymentReference(ctx, bills[1].ID, "demo-reference-002", nil); !errors.Is(err, ErrDebtBillNotPaid) {
		t.Fatalf("error = %v, quiero ErrDebtBillNotPaid", err)
	}
}

func TestUpdateBillPaymentReferenceInvalidValues(t *testing.T) {
	svc, ctx, billID := newDebtReferenceTestService(t)

	for _, reference := range []string{
		"",
		"   ",
		strings.Repeat("x", 256),
		"demo\nreference",
		"demo\x00reference",
		"demo\u202Ereference",
		"demo\u2069reference",
		"\xff\xfe",
	} {
		if _, err := svc.UpdateBillPaymentReference(ctx, billID, reference, nil); !errors.Is(err, ErrPaymentReferenceInvalid) {
			t.Fatalf("referencia %q: error = %v, quiero ErrPaymentReferenceInvalid", reference, err)
		}
	}
}

func TestUpdateBillPaymentReferenceRejectsDuplicate(t *testing.T) {
	svc, ctx, billID := newDebtReferenceTestService(t)

	if _, err := svc.UpdateBillPaymentReference(ctx, billID, "demo-reference-009", nil); !errors.Is(err, ErrPaymentReferenceInUse) {
		t.Fatalf("error = %v, quiero ErrPaymentReferenceInUse", err)
	}
	bill, err := svc.ListBills(ctx, 1)
	if err != nil {
		t.Fatalf("ListBills: %v", err)
	}
	if bill[0].PaymentReference != "demo-reference-001" {
		t.Fatalf("la referencia cambió pese al duplicado: %q", bill[0].PaymentReference)
	}
}

func TestUpdateBillPaymentReferenceConflict(t *testing.T) {
	svc, ctx, billID := newDebtReferenceTestService(t)

	expected := "demo-reference-999"
	if _, err := svc.UpdateBillPaymentReference(ctx, billID, "demo-reference-002", &expected); !errors.Is(err, ErrPaymentReferenceConflict) {
		t.Fatalf("error = %v, quiero ErrPaymentReferenceConflict", err)
	}
}

func TestUpdateBillPaymentReferenceWithExpected(t *testing.T) {
	svc, ctx, billID := newDebtReferenceTestService(t)

	expected := "demo-reference-001"
	updated, err := svc.UpdateBillPaymentReference(ctx, billID, "demo-reference-002", &expected)
	if err != nil {
		t.Fatalf("UpdateBillPaymentReference con CAS: %v", err)
	}
	if updated == nil || updated.PaymentReference != "demo-reference-002" {
		t.Fatalf("cuota inesperada: %+v", updated)
	}
}
