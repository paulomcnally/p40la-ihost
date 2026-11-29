package services

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/paulomcnally/p40la-ihost/internal/db"
	"github.com/paulomcnally/p40la-ihost/internal/models"
	"github.com/paulomcnally/p40la-ihost/internal/storage"
)

func newAutoRentalFixture(t *testing.T) (*AutoRentalService, *storage.AutoRentalStorage, *storage.BillStorage, *sql.DB) {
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
			t.Fatalf("ejecutar %q: %v", query, err)
		}
	}
	mustExec("INSERT INTO autos (year, model, brand, color, placa) VALUES (2024, 'Hilux Demo', 'Toyota Demo', 'white', 'DEMO-001')")
	mustExec("INSERT INTO institutions (name, scope) VALUES ('Taller Demo', 'both')")

	rentals := storage.NewAutoRentalStorage(database)
	service := NewAutoRentalService(rentals, storage.NewAutoStorage(database), storage.NewCurrencyStorage(database))
	service.now = func() time.Time { return time.Date(2026, 2, 15, 12, 0, 0, 0, time.UTC) }
	return service, rentals, storage.NewBillStorage(database), database
}

func TestAutoRentalCreateValidationAndTotal(t *testing.T) {
	service, _, _, _ := newAutoRentalFixture(t)
	ctx := context.Background()

	created, err := service.Create(ctx, &models.AutoRental{
		AutoID:      1,
		StartDate:   "2026-01-30",
		EndDate:     "2026-02-02",
		DailyAmount: 100,
		CurrencyID:  1,
		Status:      models.AutoRentalStatusPaid,
		Tenant:      "  Cliente Demo  ",
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if created.Days != 4 || created.Total != 400 || created.Tenant != "Cliente Demo" {
		t.Fatalf("alquiler = %+v", created)
	}
	if created.PaidAt == nil {
		t.Fatal("un alquiler pagado debe tener paid_at")
	}

	if _, err := service.Create(ctx, &models.AutoRental{
		AutoID: 1, StartDate: "2026-02-05", EndDate: "2026-02-01", DailyAmount: 10, CurrencyID: 1,
	}); err == nil {
		t.Fatal("end_date anterior a start_date debería fallar")
	}
	if _, err := service.Create(ctx, &models.AutoRental{
		AutoID: 1, StartDate: "2026-02-01", EndDate: "2026-02-02", DailyAmount: -1, CurrencyID: 1,
	}); err == nil {
		t.Fatal("daily_amount negativo debería fallar")
	}
}

func TestAutoRentalSummaryProratesByDayAndIncludesServiceBills(t *testing.T) {
	service, _, bills, database := newAutoRentalFixture(t)
	ctx := context.Background()

	if _, err := service.Create(ctx, &models.AutoRental{
		AutoID: 1, StartDate: "2026-01-30", EndDate: "2026-02-02",
		DailyAmount: 100, CurrencyID: 1, Status: models.AutoRentalStatusPaid,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := service.Create(ctx, &models.AutoRental{
		AutoID: 1, StartDate: "2026-02-01", EndDate: "2026-02-03",
		DailyAmount: 50, CurrencyID: 1, Status: models.AutoRentalStatusPending,
	}); err != nil {
		t.Fatal(err)
	}

	autoID := int64(1)
	serviceStore := storage.NewServiceStorage(database)
	svc, err := serviceStore.Create(ctx, &models.Service{
		Scope: models.ScopeAuto, AutoID: &autoID, Name: "Seguro Demo", CurrencyID: 1,
		Frequency: "monthly", SuggestedAmount: 100, IconKey: "insurance", BillingType: "fixed",
		WebhookUUID: "demo-auto-finance",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := bills.Create(ctx, &models.Bill{ServiceID: svc.ID, Year: 2026, Month: 1, Amount: 50, Status: "pending"}); err != nil {
		t.Fatal(err)
	}
	maintenanceResult, err := database.ExecContext(ctx, `
		INSERT INTO auto_maintenances (auto_id, performed_at, mileage, institution_id, description, currency_id)
		VALUES (1, '2026-01-15', 15000, 1, 'Cambio de aceite demo', 1)
	`)
	if err != nil {
		t.Fatal(err)
	}
	maintenanceID, err := maintenanceResult.LastInsertId()
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range []struct {
		kind   string
		amount float64
	}{
		{"labor", 30},
		{"supplies", 20},
	} {
		if _, err := database.ExecContext(ctx, `
			INSERT INTO auto_maintenance_items (maintenance_id, item_type, description, amount)
			VALUES (?, ?, 'Detalle demo', ?)
		`, maintenanceID, item.kind, item.amount); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := database.ExecContext(ctx, `
		INSERT INTO auto_inspections (auto_id, performed_at, inspection_year, institution_id, result, notes, amount, currency_id)
		VALUES (1, '2026-01-20', 2026, 1, 'approved', 'Inspección demo', 40, 1)
	`); err != nil {
		t.Fatal(err)
	}

	jan, err := service.Summary(ctx, 2026, 1)
	if err != nil {
		t.Fatalf("Summary enero: %v", err)
	}
	if len(jan.Autos) != 1 {
		t.Fatalf("autos = %d", len(jan.Autos))
	}
	row := jan.Autos[0]
	if !autoMoneyEqual(row.Income, "NIO", 200) {
		t.Fatalf("ingreso enero = %+v, quiero 200", row.Income)
	}
	if !autoMoneyEqual(row.Expenses, "NIO", 140) || !autoMoneyEqual(row.PendingExpenses, "NIO", 50) {
		t.Fatalf("gastos enero = %+v pendientes=%+v", row.Expenses, row.PendingExpenses)
	}
	if !autoMoneyEqual(row.Net, "NIO", 60) {
		t.Fatalf("neto enero = %+v, quiero 60", row.Net)
	}
	if len(row.PendingIncome) != 0 {
		t.Fatalf("pendientes enero = %+v, quiero ninguno", row.PendingIncome)
	}

	feb, err := service.Summary(ctx, 2026, 2)
	if err != nil {
		t.Fatalf("Summary febrero: %v", err)
	}
	row = feb.Autos[0]
	if !autoMoneyEqual(row.Income, "NIO", 200) {
		t.Fatalf("ingreso febrero = %+v, quiero 200", row.Income)
	}
	if !autoMoneyEqual(row.PendingIncome, "NIO", 150) {
		t.Fatalf("pendiente febrero = %+v, quiero 150", row.PendingIncome)
	}

	detail, err := service.Detail(ctx, 1, 2026, 2)
	if err != nil {
		t.Fatalf("Detail febrero: %v", err)
	}
	if len(detail.Months) != 12 {
		t.Fatalf("meses = %d, quiero 12", len(detail.Months))
	}
	last := detail.Months[len(detail.Months)-1]
	if last.Year != 2026 || last.Month != 2 {
		t.Fatalf("último mes = %d-%d, quiero 2026-2", last.Year, last.Month)
	}
	if !autoMoneyEqual(last.Income, "NIO", 200) {
		t.Fatalf("ingreso del mes = %+v, quiero 200", last.Income)
	}
	if !autoMoneyEqual(detail.PendingIncome, "NIO", 150) {
		t.Fatalf("pendiente del detalle = %+v, quiero 150", detail.PendingIncome)
	}
	if len(detail.Currencies) != 1 || detail.Currencies[0] != "NIO" {
		t.Fatalf("monedas = %+v, quiero NIO", detail.Currencies)
	}
}

func autoMoneyEqual(items []models.AutoFinanceMoney, currency string, amount float64) bool {
	for _, item := range items {
		if item.Currency == currency && item.Amount == amount {
			return true
		}
	}
	return false
}
