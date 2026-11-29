package services

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/paulomcnally/p40la-ihost/internal/db"
	"github.com/paulomcnally/p40la-ihost/internal/models"
	"github.com/paulomcnally/p40la-ihost/internal/storage"
)

type scopeFixture struct {
	db           *sql.DB
	services     *ServiceService
	serviceStore *storage.ServiceStorage
	autoServices *storage.AutoServiceStorage
	bills        *storage.BillStorage
}

func newScopeFixture(t *testing.T) *scopeFixture {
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
	mustExec("INSERT INTO homes (name) VALUES ('Casa Demo')")
	mustExec("INSERT INTO autos (year, model, brand, color, placa) VALUES (2024, 'Hilux Demo', 'Toyota Demo', 'white', 'DEMO-001')")
	mustExec("INSERT INTO autos (year, model, brand, color, placa) VALUES (2025, 'Corolla Demo', 'Toyota Demo', 'gray', 'DEMO-002')")
	mustExec("INSERT INTO institutions (name, scope) VALUES ('Aseguradora Demo', 'auto')")

	serviceStore := storage.NewServiceStorage(database)
	autoServices := storage.NewAutoServiceStorage(database)
	billStore := storage.NewBillStorage(database)
	svc := NewServiceService(serviceStore, storage.NewHomeStorage(database), storage.NewCurrencyStorage(database), billStore)
	svc.SetAutoStores(storage.NewAutoStorage(database), autoServices)

	return &scopeFixture{
		db:           database,
		services:     svc,
		serviceStore: serviceStore,
		autoServices: autoServices,
		bills:        billStore,
	}
}

func (f *scopeFixture) createHomeService(t *testing.T, name string, active bool) *models.Service {
	t.Helper()
	homeID := int64(1)
	svc, err := f.services.Create(context.Background(), &models.Service{
		Scope: models.ScopeHome, HomeID: &homeID, Name: name, CurrencyID: 1,
		Frequency: FrequencyMonthly, SuggestedAmount: 50, Active: active,
		IconKey: "internet", BillingType: "fixed",
	})
	if err != nil {
		t.Fatalf("crear servicio de casa: %v", err)
	}
	return svc
}

func validationCode(t *testing.T, err error) string {
	t.Helper()
	var validation *ServiceValidationError
	if !errors.As(err, &validation) {
		t.Fatalf("error = %v, quiero ServiceValidationError", err)
	}
	return validation.Code
}

func TestServiceCreateAutoRequiresAutoID(t *testing.T) {
	f := newScopeFixture(t)
	_, err := f.services.Create(context.Background(), &models.Service{
		Scope: models.ScopeAuto, Name: "Seguro Demo", CurrencyID: 1,
		Frequency: FrequencyYearly, SuggestedAmount: 100, IconKey: "insurance", BillingType: "fixed",
	})
	if code := validationCode(t, err); code != "invalid_request" {
		t.Fatalf("code = %q", code)
	}
}

func TestServiceCreateAutoWithPolicy(t *testing.T) {
	f := newScopeFixture(t)
	ctx := context.Background()
	autoID := int64(1)
	created, err := f.services.CreateWithPolicy(ctx, &models.Service{
		Scope: models.ScopeAuto, AutoID: &autoID, Name: "Seguro Demo", CurrencyID: 1,
		Frequency: FrequencyYearly, SuggestedAmount: 300, Active: false,
		IconKey: "insurance", BillingType: "fixed", InstitutionID: ptrInt64(1),
	}, &models.AutoServicePolicy{
		PolicyNumber: "POL-DEMO-001", InsurerNumber: "ASE-DEMO-001",
	})
	if err != nil {
		t.Fatalf("CreateWithPolicy: %v", err)
	}
	if created.HomeID != nil || created.AutoID == nil || *created.AutoID != autoID {
		t.Fatalf("servicio = %+v", created)
	}
	var coverage string
	if err := f.db.QueryRow(
		"SELECT coverage_type FROM auto_services WHERE service_id = ? AND auto_id = ?",
		created.ID, autoID,
	).Scan(&coverage); err != nil {
		t.Fatal(err)
	}
	if coverage != "daños_a_terceros" {
		t.Fatalf("coverage default = %q", coverage)
	}

	_, err = f.services.CreateWithPolicy(ctx, &models.Service{
		Scope: models.ScopeAuto, AutoID: &autoID, Name: "Seguro Inválido", CurrencyID: 1,
		Frequency: FrequencyYearly, SuggestedAmount: 300, Active: false,
		IconKey: "insurance", BillingType: "fixed",
	}, &models.AutoServicePolicy{CoverageType: "otro", PolicyNumber: "X", InsurerNumber: "Y"})
	if code := validationCode(t, err); code != "invalid_value" {
		t.Fatalf("coverage inválido code = %q", code)
	}
}

func TestServiceUpdateScopeRequiresConfirmationWithBills(t *testing.T) {
	f := newScopeFixture(t)
	ctx := context.Background()
	svc := f.createHomeService(t, "Internet Demo", true)
	autoID := int64(1)

	updated := *svc
	updated.Scope = models.ScopeAuto
	updated.HomeID = nil
	updated.AutoID = &autoID
	_, err := f.services.Update(ctx, &updated)
	if code := validationCode(t, err); code != "scope_change_requires_confirmation" {
		t.Fatalf("code = %q", code)
	}

	updated.ConfirmScopeChange = true
	result, err := f.services.Update(ctx, &updated)
	if err != nil {
		t.Fatalf("Update con confirmación: %v", err)
	}
	if result.Scope != models.ScopeAuto || result.HomeID != nil || result.AutoID == nil || *result.AutoID != autoID {
		t.Fatalf("servicio actualizado = %+v", result)
	}
}

func TestServiceUpdateScopeRejectsMultiplePolicies(t *testing.T) {
	f := newScopeFixture(t)
	ctx := context.Background()
	svc := f.createHomeService(t, "Seguro Legacy Demo", false)
	if _, err := f.autoServices.Create(ctx, 1, svc.ID, "full_cover", "POL-1", "", "ASE-1"); err != nil {
		t.Fatal(err)
	}
	if _, err := f.autoServices.Create(ctx, 2, svc.ID, "full_cover", "POL-2", "", "ASE-2"); err != nil {
		t.Fatal(err)
	}

	autoID := int64(1)
	updated := *svc
	updated.Scope = models.ScopeAuto
	updated.HomeID = nil
	updated.AutoID = &autoID
	updated.ConfirmScopeChange = true
	_, err := f.services.Update(ctx, &updated)
	if code := validationCode(t, err); code != "service_has_multiple_autos" {
		t.Fatalf("code = %q", code)
	}

	// Con una sola póliza, el auto debe coincidir.
	if _, err := f.db.Exec("DELETE FROM auto_services WHERE auto_id = 2 AND service_id = ?", svc.ID); err != nil {
		t.Fatal(err)
	}
	autoID = 2
	updated.AutoID = &autoID
	_, err = f.services.Update(ctx, &updated)
	if code := validationCode(t, err); code != "auto_mismatch" {
		t.Fatalf("code = %q", code)
	}

	autoID = 1
	updated.AutoID = &autoID
	if _, err := f.services.Update(ctx, &updated); err != nil {
		t.Fatalf("Update con póliza coincidente: %v", err)
	}
}

func TestAutoServiceDeleteRequiresScopeChange(t *testing.T) {
	f := newScopeFixture(t)
	ctx := context.Background()
	autoID := int64(1)
	svc, err := f.services.CreateWithPolicy(ctx, &models.Service{
		Scope: models.ScopeAuto, AutoID: &autoID, Name: "Seguro Demo", CurrencyID: 1,
		Frequency: FrequencyYearly, SuggestedAmount: 300, Active: false,
		IconKey: "insurance", BillingType: "fixed",
	}, &models.AutoServicePolicy{PolicyNumber: "POL-DEMO-001", InsurerNumber: "ASE-DEMO-001"})
	if err != nil {
		t.Fatal(err)
	}

	autoSvc := NewAutoServiceService(f.autoServices)
	autoSvc.SetServiceStorage(f.serviceStore)
	if err := autoSvc.Delete(ctx, autoID, svc.ID); !errors.Is(err, ErrServiceRequiresAuto) {
		t.Fatalf("Delete = %v, quiero ErrServiceRequiresAuto", err)
	}
}

func ptrInt64(v int64) *int64 { return &v }
