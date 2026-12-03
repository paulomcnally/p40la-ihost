package residential

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/paulomcnally/p40la-ihost/internal/db"
	"github.com/paulomcnally/p40la-ihost/internal/models"
)

func newTestService(t *testing.T) (*Service, *sql.DB) {
	t.Helper()
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "residential.db")
	database, err := sql.Open("sqlite", "file:"+dbPath+"?_pragma=foreign_keys(1)")
	if err != nil {
		t.Fatalf("abrir db: %v", err)
	}
	t.Cleanup(func() { _ = database.Close() })

	migrationsDir, err := filepath.Abs("../../../../migrations")
	if err != nil {
		t.Fatalf("ruta de migraciones: %v", err)
	}
	if err := db.Migrate(database, migrationsDir); err != nil {
		t.Fatalf("migrar: %v", err)
	}

	service := NewService(NewStorage(database))
	service.now = func() time.Time { return time.Date(2026, 11, 15, 12, 0, 0, 0, time.UTC) }
	return service, database
}

func insertHome(t *testing.T, database *sql.DB, name string, residentialID *int64) int64 {
	t.Helper()
	res, err := database.Exec(`INSERT INTO homes (name, residential_id) VALUES (?, ?)`, name, residentialID)
	if err != nil {
		t.Fatalf("insertar casa: %v", err)
	}
	id, _ := res.LastInsertId()
	return id
}

func currencyID(t *testing.T, database *sql.DB, code string) int64 {
	t.Helper()
	var id int64
	if err := database.QueryRow(`SELECT id FROM currencies WHERE code = ?`, code).Scan(&id); err != nil {
		t.Fatalf("moneda %s: %v", code, err)
	}
	return id
}

func ptr[T any](value T) *T { return &value }

func TestResidentialCRUDAndInUse(t *testing.T) {
	ctx := context.Background()
	service, database := newTestService(t)

	created, err := service.Create(ctx, ResidentialInput{Name: ptr("Residencial Demo"), Address: ptr("Calle Demo 100")})
	if err != nil {
		t.Fatalf("crear residencial: %v", err)
	}
	if created.Name != "Residencial Demo" || !created.Active {
		t.Fatalf("residencial inesperado: %+v", created)
	}

	if _, err := service.Create(ctx, ResidentialInput{Name: ptr("residencial demo")}); !errors.Is(err, ErrResidentialExists) {
		t.Fatalf("duplicado: esperaba ErrResidentialExists, obtuve %v", err)
	}

	updated, err := service.Update(ctx, created.ID, ResidentialInput{Notes: ptr("Notas demo")})
	if err != nil {
		t.Fatalf("editar residencial: %v", err)
	}
	if updated.Notes != "Notas demo" || updated.Name != "Residencial Demo" {
		t.Fatalf("edición inesperada: %+v", updated)
	}

	list, err := service.List(ctx, true, "demo")
	if err != nil {
		t.Fatalf("listar residenciales: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("residenciales = %d, esperaba 1", len(list))
	}

	insertHome(t, database, "Casa Demo", &created.ID)
	if err := service.Delete(ctx, created.ID); !errors.Is(err, ErrResidentialInUse) {
		t.Fatalf("borrar en uso: esperaba ErrResidentialInUse, obtuve %v", err)
	}

	if _, err := database.Exec(`UPDATE homes SET residential_id = NULL`); err != nil {
		t.Fatalf("desasignar casa: %v", err)
	}
	if err := service.Delete(ctx, created.ID); err != nil {
		t.Fatalf("borrar residencial: %v", err)
	}
	if _, err := service.Get(ctx, created.ID); !errors.Is(err, ErrResidentialNotFound) {
		t.Fatalf("residencial borrado: esperaba ErrResidentialNotFound, obtuve %v", err)
	}
}

func TestExpenseValidationTotalsAndPaid(t *testing.T) {
	ctx := context.Background()
	service, database := newTestService(t)

	residential, err := service.Create(ctx, ResidentialInput{Name: ptr("Residencial Demo")})
	if err != nil {
		t.Fatalf("crear residencial: %v", err)
	}
	homeID := insertHome(t, database, "Casa Demo", &residential.ID)
	otherHomeID := insertHome(t, database, "Casa Demo 2", nil)
	nio := currencyID(t, database, "NIO")

	expense, err := service.CreateExpense(ctx, ExpenseInput{
		ResidentialID: &residential.ID,
		HomeID:        &homeID,
		Concept:       ptr("Reparación de portón demo"),
		Kind:          ptr("maintenance"),
		Amount:        ptr(1000.0),
		CurrencyID:    &nio,
		ExpenseDate:   ptr("2026-11-15"),
		Paid:          ptr(true),
		Notes:         ptr("Sintético"),
	})
	if err != nil {
		t.Fatalf("crear gasto: %v", err)
	}
	if !expense.Paid || expense.PaidAt == nil {
		t.Fatalf("el gasto pagado debe fijar paid_at: %+v", expense)
	}
	if expense.HomeName != "Casa Demo" || expense.CurrencyCode != "NIO" {
		t.Fatalf("datos expandidos inesperados: %+v", expense)
	}

	if _, err := service.CreateExpense(ctx, ExpenseInput{
		ResidentialID: &residential.ID,
		HomeID:        &otherHomeID,
		Concept:       ptr("Cuota demo"),
		Amount:        ptr(10.0),
		CurrencyID:    &nio,
		ExpenseDate:   ptr("2026-11-15"),
	}); !errors.Is(err, ErrHomeNotInResidential) {
		t.Fatalf("casa de otro residencial: esperaba ErrHomeNotInResidential, obtuve %v", err)
	}

	if _, err := service.CreateExpense(ctx, ExpenseInput{
		ResidentialID: &residential.ID,
		Concept:       ptr("Monto inválido demo"),
		Amount:        ptr(0.0),
		CurrencyID:    &nio,
		ExpenseDate:   ptr("2026-11-15"),
	}); !errors.Is(err, ErrInvalidExpense) {
		t.Fatalf("monto inválido: esperaba ErrInvalidExpense, obtuve %v", err)
	}

	general, err := service.CreateExpense(ctx, ExpenseInput{
		ResidentialID: &residential.ID,
		Concept:       ptr("Cuota general demo"),
		Kind:          ptr("fee"),
		Amount:        ptr(500.0),
		CurrencyID:    &nio,
		ExpenseDate:   ptr("2026-11-20"),
	})
	if err != nil {
		t.Fatalf("crear gasto general: %v", err)
	}
	if general.HomeID != nil {
		t.Fatalf("el gasto general no debe tener casa: %+v", general)
	}

	list, err := service.ListExpenses(ctx, ExpenseFilter{ResidentialID: &residential.ID, Year: 2026})
	if err != nil {
		t.Fatalf("listar gastos: %v", err)
	}
	if len(list.Items) != 2 {
		t.Fatalf("gastos = %d, esperaba 2", len(list.Items))
	}
	if len(list.Totals.Paid) != 1 || list.Totals.Paid[0].Amount != 1000 {
		t.Fatalf("total pagado inesperado: %+v", list.Totals.Paid)
	}
	if len(list.Totals.Pending) != 1 || list.Totals.Pending[0].Amount != 500 {
		t.Fatalf("total pendiente inesperado: %+v", list.Totals.Pending)
	}

	unpaid := false
	updated, err := service.UpdateExpense(ctx, expense.ID, ExpenseInput{
		Paid:      &unpaid,
		ClearHome: true,
	})
	if err != nil {
		t.Fatalf("editar gasto: %v", err)
	}
	if updated.Paid || updated.PaidAt != nil {
		t.Fatalf("desmarcar pago debe limpiar paid_at: %+v", updated)
	}
	if updated.HomeID != nil {
		t.Fatalf("clear_home debe desasignar la casa: %+v", updated)
	}

	if got, err := service.ExpensesByHome(ctx, homeID, "2026-11-01", "2026-11-30"); err != nil {
		t.Fatalf("gastos por casa: %v", err)
	} else if len(got) != 0 {
		t.Fatalf("el gasto desasignado no debe sumar a la casa: %+v", got)
	}
}

func TestListServicesTaggedForResidential(t *testing.T) {
	ctx := context.Background()
	service, database := newTestService(t)

	residential, err := service.Create(ctx, ResidentialInput{Name: ptr("Residencial Demo")})
	if err != nil {
		t.Fatalf("crear residencial: %v", err)
	}
	homeID := insertHome(t, database, "Casa Demo", &residential.ID)
	nio := currencyID(t, database, "NIO")
	if _, err := database.Exec(`
		INSERT INTO services (scope, home_id, residential_id, name, currency_id, frequency, suggested_amount, icon_key)
		VALUES ('home', ?, ?, 'Seguridad Demo', ?, 'monthly', 500, 'shield')`,
		homeID, residential.ID, nio); err != nil {
		t.Fatalf("insertar servicio: %v", err)
	}

	services, err := service.ListServices(ctx, residential.ID)
	if err != nil {
		t.Fatalf("listar servicios: %v", err)
	}
	if len(services) != 1 || services[0].Name != "Seguridad Demo" || services[0].HomeName != "Casa Demo" {
		t.Fatalf("servicios inesperados: %+v", services)
	}
	if services[0].CurrencyCode != "NIO" {
		t.Fatalf("moneda del servicio inesperada: %+v", services[0])
	}
}

func TestResidentialDefaultsForExpenseKind(t *testing.T) {
	ctx := context.Background()
	service, database := newTestService(t)
	residential, err := service.Create(ctx, ResidentialInput{Name: ptr("Residencial Demo")})
	if err != nil {
		t.Fatalf("crear residencial: %v", err)
	}
	nio := currencyID(t, database, "NIO")
	expense, err := service.CreateExpense(ctx, ExpenseInput{
		ResidentialID: &residential.ID,
		Concept:       ptr("Gasto demo"),
		Amount:        ptr(100.0),
		CurrencyID:    &nio,
		ExpenseDate:   ptr("2026-11-15"),
	})
	if err != nil {
		t.Fatalf("crear gasto: %v", err)
	}
	if expense.Kind != models.ResidentialExpenseOther {
		t.Fatalf("kind default = %q, esperaba other", expense.Kind)
	}
}
