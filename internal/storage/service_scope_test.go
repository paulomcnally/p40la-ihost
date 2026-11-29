package storage

import (
	"context"
	"testing"

	"github.com/paulomcnally/p40la-ihost/internal/db"
	"github.com/paulomcnally/p40la-ihost/internal/models"
)

func newScopeTestDB(t *testing.T) (*ServiceStorage, *BillStorage, *InstitutionStorage) {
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
	mustExec("INSERT INTO institutions (name, scope) VALUES ('Aseguradora Demo', 'home')")

	return NewServiceStorage(database), NewBillStorage(database), NewInstitutionStorage(database)
}

func TestServiceCreateWithPolicyIsTransactional(t *testing.T) {
	services, _, _ := newScopeTestDB(t)
	ctx := context.Background()
	autoID := int64(1)
	svc := &models.Service{
		Scope:           models.ScopeAuto,
		AutoID:          &autoID,
		Name:            "Seguro Demo",
		CurrencyID:      1,
		Frequency:       "yearly",
		SuggestedAmount: 300,
		Active:          false,
		IconKey:         "insurance",
		BillingType:     "fixed",
	}
	created, err := services.CreateWithPolicy(ctx, svc, &models.AutoServicePolicy{
		CoverageType:  "full_cover",
		PolicyNumber:  "POL-DEMO-001",
		InsurerNumber: "ASE-DEMO-001",
	})
	if err != nil {
		t.Fatalf("CreateWithPolicy: %v", err)
	}
	if created.Scope != models.ScopeAuto || created.HomeID != nil || created.AutoID == nil || *created.AutoID != autoID {
		t.Fatalf("servicio creado inesperado: %+v", created)
	}

	var policies int
	if err := services.db.QueryRow("SELECT COUNT(*) FROM auto_services WHERE service_id = ?", created.ID).Scan(&policies); err != nil {
		t.Fatal(err)
	}
	if policies != 1 {
		t.Fatalf("auto_services = %d, quiero 1", policies)
	}

	// Rollback: el CHECK de auto_services rechaza coverage_type inválido y no
	// debe quedar el servicio.
	before := countServices(t, services)
	_, err = services.CreateWithPolicy(ctx, &models.Service{
		Scope:           models.ScopeAuto,
		AutoID:          &autoID,
		Name:            "Seguro Inválido",
		CurrencyID:      1,
		Frequency:       "yearly",
		SuggestedAmount: 100,
		IconKey:         "insurance",
		BillingType:     "fixed",
	}, &models.AutoServicePolicy{
		CoverageType:  "invalido",
		PolicyNumber:  "POL-DEMO-002",
		InsurerNumber: "ASE-DEMO-002",
	})
	if err == nil {
		t.Fatal("la póliza inválida debería fallar")
	}
	if after := countServices(t, services); after != before {
		t.Fatalf("rollback dejó %d servicios (antes %d)", after, before)
	}
}

func countServices(t *testing.T, store *ServiceStorage) int {
	t.Helper()
	var count int
	if err := store.db.QueryRow("SELECT COUNT(*) FROM services").Scan(&count); err != nil {
		t.Fatal(err)
	}
	return count
}

func TestServiceListFiltersByScopeAndHome(t *testing.T) {
	services, _, _ := newScopeTestDB(t)
	ctx := context.Background()
	homeID := int64(1)
	autoID := int64(1)
	if _, err := services.Create(ctx, &models.Service{
		Scope: models.ScopeHome, HomeID: &homeID, Name: "Internet Demo", WebhookUUID: "demo-home-1",
		CurrencyID: 1, Frequency: "monthly", SuggestedAmount: 50, IconKey: "internet", BillingType: "fixed",
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := services.Create(ctx, &models.Service{
		Scope: models.ScopeAuto, AutoID: &autoID, Name: "Seguro Demo", WebhookUUID: "demo-auto-1",
		CurrencyID: 1, Frequency: "yearly", SuggestedAmount: 300, IconKey: "insurance", BillingType: "fixed",
	}); err != nil {
		t.Fatal(err)
	}

	scopeAuto := models.ScopeAuto
	autoList, err := services.List(ctx, nil, &scopeAuto)
	if err != nil || len(autoList) != 1 || autoList[0].Name != "Seguro Demo" {
		t.Fatalf("List auto = %+v, err=%v", autoList, err)
	}
	if autoList[0].HomeID != nil || autoList[0].AutoID == nil || *autoList[0].AutoID != autoID {
		t.Fatalf("destino auto inesperado: %+v", autoList[0])
	}

	homeList, err := services.List(ctx, &homeID, nil)
	if err != nil || len(homeList) != 1 || homeList[0].Name != "Internet Demo" {
		t.Fatalf("List home = %+v, err=%v", homeList, err)
	}
	if homeList[0].HomeID == nil || *homeList[0].HomeID != homeID {
		t.Fatalf("home_id inesperado: %+v", homeList[0])
	}
}

func TestInstitutionScopeFiltersAndDefaults(t *testing.T) {
	_, _, institutions := newScopeTestDB(t)
	ctx := context.Background()

	created, err := institutions.Create(ctx, &models.Institution{Name: "Aseguradora Auto Demo", Scope: models.InstitutionScopeAuto})
	if err != nil {
		t.Fatal(err)
	}
	if created.Scope != models.InstitutionScopeAuto {
		t.Fatalf("scope = %q", created.Scope)
	}
	defaulted, err := institutions.Create(ctx, &models.Institution{Name: "Proveedor Demo"})
	if err != nil {
		t.Fatal(err)
	}
	if defaulted.Scope != models.InstitutionScopeBoth {
		t.Fatalf("scope default = %q, quiero both", defaulted.Scope)
	}

	scopeAuto := models.ScopeAuto
	autoList, err := institutions.List(ctx, &scopeAuto)
	if err != nil {
		t.Fatal(err)
	}
	for _, inst := range autoList {
		if inst.Scope != models.InstitutionScopeAuto && inst.Scope != models.InstitutionScopeBoth {
			t.Fatalf("institución %q con scope %q no debería aparecer en auto", inst.Name, inst.Scope)
		}
	}
	if len(autoList) != 2 {
		t.Fatalf("instituciones auto/both = %d, quiero 2", len(autoList))
	}
}

func TestRecurringProjectionHandlesAutoService(t *testing.T) {
	services, bills, _ := newScopeTestDB(t)
	ctx := context.Background()
	autoID := int64(1)
	if _, err := services.Create(ctx, &models.Service{
		Scope: models.ScopeAuto, AutoID: &autoID, Name: "Seguro Recurrente Demo",
		WebhookUUID: "demo-auto-recurring", CurrencyID: 1, Frequency: "yearly",
		SuggestedAmount: 300, IconKey: "insurance", BillingType: "fixed", Active: true, IsRecurring: true,
	}); err != nil {
		t.Fatal(err)
	}
	rows, err := bills.ListRecurringServicesForProjection(ctx, nil)
	if err != nil {
		t.Fatalf("ListRecurringServicesForProjection: %v", err)
	}
	if len(rows) != 1 || rows[0].HomeID != nil {
		t.Fatalf("proyección = %+v, quiero un servicio auto con home_id nil", rows)
	}
}

func TestServiceBillDetailsIncludeAutoTarget(t *testing.T) {
	services, bills, _ := newScopeTestDB(t)
	ctx := context.Background()
	homeID := int64(1)
	autoID := int64(1)
	homeService, err := services.Create(ctx, &models.Service{
		Scope: models.ScopeHome, HomeID: &homeID, Name: "Internet Demo", WebhookUUID: "demo-home-1",
		CurrencyID: 1, Frequency: "monthly", SuggestedAmount: 50, IconKey: "internet", BillingType: "fixed",
	})
	if err != nil {
		t.Fatal(err)
	}
	autoService, err := services.Create(ctx, &models.Service{
		Scope: models.ScopeAuto, AutoID: &autoID, Name: "Seguro Demo", WebhookUUID: "demo-auto-1",
		CurrencyID: 1, Frequency: "yearly", SuggestedAmount: 300, IconKey: "insurance", BillingType: "fixed",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := bills.Create(ctx, &models.Bill{ServiceID: homeService.ID, Year: 2026, Month: 11, Amount: 50, Status: "pending"}); err != nil {
		t.Fatal(err)
	}
	if _, err := bills.Create(ctx, &models.Bill{ServiceID: autoService.ID, Year: 2026, Month: 11, Amount: 300, Status: "pending"}); err != nil {
		t.Fatal(err)
	}

	all, err := bills.ListServiceBillsByPeriod(ctx, 2026, 11, nil)
	if err != nil {
		t.Fatalf("ListServiceBillsByPeriod: %v", err)
	}
	if len(all) != 2 {
		t.Fatalf("facturas = %d, quiero 2", len(all))
	}
	var auto *models.ServiceBillDetail
	for i := range all {
		if all[i].ServiceID == autoService.ID {
			auto = &all[i]
		}
	}
	if auto == nil {
		t.Fatal("no se encontró la factura del servicio auto")
	}
	if auto.HomeID != nil || auto.HomeName != "" {
		t.Fatalf("home del auto = %v/%q, quiero nil/vacío", auto.HomeID, auto.HomeName)
	}
	if auto.TargetType != models.ScopeAuto || auto.TargetLabel != "Toyota Demo Hilux Demo (DEMO-001)" {
		t.Fatalf("target = %q/%q", auto.TargetType, auto.TargetLabel)
	}

	onlyHome, err := bills.ListServiceBillsByPeriod(ctx, 2026, 11, &homeID)
	if err != nil {
		t.Fatal(err)
	}
	if len(onlyHome) != 1 || onlyHome[0].ServiceID != homeService.ID {
		t.Fatalf("filtro por casa = %+v", onlyHome)
	}

	pending, err := bills.ListPendingWithDetails(ctx)
	if err != nil {
		t.Fatalf("ListPendingWithDetails: %v", err)
	}
	if len(pending) != 2 {
		t.Fatalf("pendientes = %d, quiero 2", len(pending))
	}
	for _, detail := range pending {
		if detail.ServiceID != autoService.ID {
			continue
		}
		if detail.TargetType != models.ScopeAuto || detail.HomeName != "Toyota Demo Hilux Demo (DEMO-001)" || detail.HomeID != 0 {
			t.Fatalf("pendiente auto = %+v", detail)
		}
	}
}
