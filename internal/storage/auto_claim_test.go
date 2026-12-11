package storage

import (
	"context"
	"testing"

	"github.com/paulomcnally/p40la-ihost/internal/db"
	"github.com/paulomcnally/p40la-ihost/internal/models"
)

type autoClaimFixture struct {
	claims       *AutoClaimStorage
	maintenances *AutoMaintenanceStorage
	autoID       int64
	serviceID    int64
	currencyID   int64
	institution  int64
}

func newAutoClaimFixture(t *testing.T) *autoClaimFixture {
	t.Helper()
	database, err := db.OpenDB(":memory:", "../../migrations")
	if err != nil {
		t.Fatalf("abrir db de prueba: %v", err)
	}
	t.Cleanup(func() { database.Close() })
	ctx := context.Background()

	autoStorage := NewAutoStorage(database)
	serviceStorage := NewServiceStorage(database)
	institutionStorage := NewInstitutionStorage(database)
	categoryStorage := NewInstitutionCategoryStorage(database)
	currencyStorage := NewCurrencyStorage(database)

	auto, err := autoStorage.Create(ctx, 2024, "Hilux Demo", "Toyota Demo", "white", "vehicle", "", "", "", "DEMO-001", "", models.VehicleTypeCar)
	if err != nil {
		t.Fatalf("crear auto: %v", err)
	}
	currencies, err := currencyStorage.List(ctx)
	if err != nil || len(currencies) == 0 {
		t.Fatalf("listar monedas: %v", err)
	}
	workshopCategory, err := categoryStorage.GetByKey(ctx, "workshop")
	if err != nil || workshopCategory == nil {
		t.Fatalf("categoría workshop: %v", err)
	}
	institution, err := institutionStorage.Create(ctx, &models.Institution{Name: "Taller Demo", CategoryID: &workshopCategory.ID})
	if err != nil {
		t.Fatalf("crear taller: %v", err)
	}
	service, err := serviceStorage.CreateWithPolicy(ctx, &models.Service{
		Scope:           models.ScopeAuto,
		AutoID:          &auto.ID,
		Name:            "Seguro Todo Riesgo Demo",
		CurrencyID:      currencies[0].ID,
		Frequency:       "yearly",
		SuggestedAmount: 100,
		Active:          true,
		IconKey:         "insurance",
		BillingType:     "fixed",
		IsRecurring:     true,
	}, &models.AutoServicePolicy{
		CoverageType:  "full_cover",
		PolicyNumber:  "POL-DEMO-001",
		InsurerNumber: "INS-DEMO-001",
	})
	if err != nil {
		t.Fatalf("crear servicio con póliza: %v", err)
	}
	return &autoClaimFixture{
		claims:       NewAutoClaimStorage(database),
		maintenances: NewAutoMaintenanceStorage(database),
		autoID:       auto.ID,
		serviceID:    service.ID,
		currencyID:   currencies[0].ID,
		institution:  institution.ID,
	}
}

func (f *autoClaimFixture) createClaim(t *testing.T, occurredOn, status string) *models.AutoClaim {
	t.Helper()
	resolved := (*string)(nil)
	approved := 0.0
	if status == models.ClaimStatusApproved {
		value := "2026-12-05"
		resolved = &value
		approved = 900
	}
	claim, err := f.claims.Create(context.Background(), f.autoID, models.AutoClaimInput{
		ServiceID:      f.serviceID,
		CoverageType:   "full_cover",
		ClaimNumber:    "SIN-DEMO-" + occurredOn,
		OccurredOn:     occurredOn,
		SubmittedOn:    occurredOn,
		Description:    "Reclamo demo",
		Status:         status,
		ClaimedAmount:  1000,
		ApprovedAmount: approved,
		CurrencyID:     f.currencyID,
		ResolvedOn:     resolved,
		Notes:          "",
	})
	if err != nil {
		t.Fatalf("crear reclamo: %v", err)
	}
	return claim
}

func TestAutoClaimStorageCRUDAndOrder(t *testing.T) {
	f := newAutoClaimFixture(t)
	ctx := context.Background()

	first := f.createClaim(t, "2026-11-10", models.ClaimStatusInProgress)
	f.createClaim(t, "2026-11-20", models.ClaimStatusApproved)
	f.createClaim(t, "2026-11-15", models.ClaimStatusCancelled)

	items, err := f.claims.ListByAuto(ctx, f.autoID)
	if err != nil {
		t.Fatalf("ListByAuto: %v", err)
	}
	if len(items) != 3 {
		t.Fatalf("se esperaban 3 reclamos, got %d", len(items))
	}
	if items[0].OccurredOn != "2026-11-20" || items[1].OccurredOn != "2026-11-15" || items[2].OccurredOn != "2026-11-10" {
		t.Fatalf("orden inesperado: %s, %s, %s", items[0].OccurredOn, items[1].OccurredOn, items[2].OccurredOn)
	}
	if items[0].ServiceName != "Seguro Todo Riesgo Demo" || items[0].PolicyNumber != "POL-DEMO-001" {
		t.Fatalf("datos de póliza: %+v", items[0])
	}

	detail, err := f.claims.GetByID(ctx, f.autoID, first.ID)
	if err != nil || detail == nil {
		t.Fatalf("GetByID: %v, %+v", err, detail)
	}
	if detail.Status != models.ClaimStatusInProgress || detail.RepairCount != 0 {
		t.Fatalf("detalle inesperado: %+v", detail)
	}

	updated, err := f.claims.Update(ctx, f.autoID, first.ID, models.AutoClaimInput{
		ClaimNumber:    "SIN-DEMO-EDIT",
		OccurredOn:     "2026-11-10",
		SubmittedOn:    "2026-11-11",
		Description:    "Reclamo editado",
		Status:         models.ClaimStatusApproved,
		ClaimedAmount:  1200,
		ApprovedAmount: 1100,
		CurrencyID:     f.currencyID,
		ResolvedOn:     claimStrPtr("2026-11-30"),
	})
	if err != nil || !updated {
		t.Fatalf("Update: %v, updated=%v", err, updated)
	}
	detail, _ = f.claims.GetByID(ctx, f.autoID, first.ID)
	if detail.Status != models.ClaimStatusApproved || detail.ApprovedAmount != 1100 {
		t.Fatalf("update no aplicado: %+v", detail)
	}

	deleted, err := f.claims.Delete(ctx, f.autoID, first.ID)
	if err != nil || !deleted {
		t.Fatalf("Delete: %v, deleted=%v", err, deleted)
	}
	detail, _ = f.claims.GetByID(ctx, f.autoID, first.ID)
	if detail != nil {
		t.Fatal("el reclamo debería estar borrado")
	}
}

func TestAutoClaimStorageRepairsAndTotals(t *testing.T) {
	f := newAutoClaimFixture(t)
	ctx := context.Background()
	claim := f.createClaim(t, "2026-11-20", models.ClaimStatusApproved)

	maintenance, err := f.maintenances.Create(ctx, f.autoID, "2026-12-01", 45000, f.institution, "Reparación demo", f.currencyID, &claim.ID)
	if err != nil {
		t.Fatalf("crear reparación: %v", err)
	}
	if maintenance.ClaimID == nil || *maintenance.ClaimID != claim.ID {
		t.Fatalf("claim_id no persistido: %+v", maintenance)
	}
	if maintenance.ClaimNumber == "" || maintenance.ClaimStatus != models.ClaimStatusApproved {
		t.Fatalf("datos del reclamo no expuestos: %+v", maintenance)
	}
	if _, err := f.maintenances.CreateItem(ctx, maintenance.ID, models.AutoMaintenanceItemInput{ItemType: "labor", Description: "Mano de obra demo", Amount: 600}); err != nil {
		t.Fatalf("crear mano de obra: %v", err)
	}
	if _, err := f.maintenances.CreateItem(ctx, maintenance.ID, models.AutoMaintenanceItemInput{ItemType: "supplies", Description: "Insumos demo", Amount: 300}); err != nil {
		t.Fatalf("crear insumos: %v", err)
	}

	count, err := f.claims.CountRepairs(ctx, claim.ID)
	if err != nil || count != 1 {
		t.Fatalf("CountRepairs: %v, count=%d", err, count)
	}
	repairs, err := f.claims.ListRepairs(ctx, claim.ID)
	if err != nil || len(repairs) != 1 {
		t.Fatalf("ListRepairs: %v, %+v", err, repairs)
	}
	if repairs[0].LaborCost != 600 || repairs[0].SuppliesCost != 300 || repairs[0].TotalCost != 900 {
		t.Fatalf("costos de reparación: %+v", repairs[0])
	}
	totals, err := f.claims.TotalsByCurrency(ctx, claim.ID)
	if err != nil || len(totals) != 1 {
		t.Fatalf("TotalsByCurrency: %v, %+v", err, totals)
	}
	if totals[0].LaborCost != 600 || totals[0].SuppliesCost != 300 || totals[0].Total != 900 {
		t.Fatalf("totales por moneda: %+v", totals[0])
	}

	if _, err := f.maintenances.Update(ctx, f.autoID, maintenance.ID, "2026-12-02", 46000, f.institution, "Reparación editada", f.currencyID, nil); err != nil {
		t.Fatalf("desasociar reparación: %v", err)
	}
	count, _ = f.claims.CountRepairs(ctx, claim.ID)
	if count != 0 {
		t.Fatalf("la reparación debería quedar desasociada, count=%d", count)
	}
}

func TestAutoMaintenanceStorageHistoricalClaimNull(t *testing.T) {
	f := newAutoClaimFixture(t)
	ctx := context.Background()

	maintenance, err := f.maintenances.Create(ctx, f.autoID, "2026-12-01", 45000, f.institution, "Reparación histórica", f.currencyID, nil)
	if err != nil {
		t.Fatalf("crear reparación sin reclamo: %v", err)
	}
	if maintenance.ClaimID != nil || maintenance.ClaimNumber != "" || maintenance.ClaimStatus != "" {
		t.Fatalf("la reparación histórica debería tener claim_id NULL: %+v", maintenance)
	}
	detail, err := f.maintenances.GetByID(ctx, f.autoID, maintenance.ID)
	if err != nil || detail == nil || detail.ClaimID != nil {
		t.Fatalf("GetByID: %v, %+v", err, detail)
	}
}

func claimStrPtr(value string) *string { return &value }
