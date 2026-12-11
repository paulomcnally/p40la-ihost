package services

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/paulomcnally/p40la-ihost/internal/db"
	"github.com/paulomcnally/p40la-ihost/internal/models"
	"github.com/paulomcnally/p40la-ihost/internal/storage"
)

type autoClaimServiceFixture struct {
	claims       *AutoClaimService
	maintenance  *AutoMaintenanceService
	autoServices *AutoServiceService
	services     *ServiceService
	events       *AutoClaimEventService
	dataDir      string
	autoID       int64
	serviceID    int64
	currencyID   int64
	workshopID   int64
}

func newAutoClaimServiceFixture(t *testing.T) *autoClaimServiceFixture {
	t.Helper()
	database, err := db.OpenDB(":memory:", "../../migrations")
	if err != nil {
		t.Fatalf("abrir db de prueba: %v", err)
	}
	t.Cleanup(func() { database.Close() })
	ctx := context.Background()

	autoStorage := storage.NewAutoStorage(database)
	serviceStorage := storage.NewServiceStorage(database)
	autoServiceStorage := storage.NewAutoServiceStorage(database)
	currencyStorage := storage.NewCurrencyStorage(database)
	institutionStorage := storage.NewInstitutionStorage(database)
	categoryStorage := storage.NewInstitutionCategoryStorage(database)
	claimStorage := storage.NewAutoClaimStorage(database)
	maintenanceStorage := storage.NewAutoMaintenanceStorage(database)
	homeStorage := storage.NewHomeStorage(database)
	billStorage := storage.NewBillStorage(database)
	attachmentStorage := storage.NewAutoAttachmentStorage(database)

	auto, err := autoStorage.Create(ctx, 2024, "Hilux Demo", "Toyota Demo", "white", "vehicle", "", "", "", "DEMO-001", "", models.VehicleTypeCar)
	if err != nil {
		t.Fatalf("crear auto: %v", err)
	}
	currencies, err := currencyStorage.List(ctx)
	if err != nil || len(currencies) == 0 {
		t.Fatalf("listar monedas: %v", err)
	}
	workshopCategory, err := categoryStorage.GetByKey(ctx, institutionCategoryWorkshop)
	if err != nil || workshopCategory == nil {
		t.Fatalf("categoría workshop: %v", err)
	}
	workshop, err := institutionStorage.Create(ctx, &models.Institution{Name: "Taller Demo", CategoryID: &workshopCategory.ID})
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

	fixedNow := time.Date(2026, time.December, 10, 12, 0, 0, 0, time.UTC)
	claims := NewAutoClaimService(claimStorage, autoStorage, serviceStorage, autoServiceStorage, currencyStorage)
	claims.now = func() time.Time { return fixedNow }
	dataDir := t.TempDir()
	events := NewAutoClaimEventService(storage.NewAutoClaimEventStorage(database), claimStorage, autoStorage, dataDir)
	events.now = func() time.Time { return fixedNow }
	claims.SetEventFilesCleaner(events)
	attachments := NewAutoAttachmentService(attachmentStorage, autoStorage, t.TempDir())
	maintenance := NewAutoMaintenanceService(maintenanceStorage, autoStorage, institutionStorage, currencyStorage, attachments)
	maintenance.SetClaimStorage(claimStorage)
	maintenance.now = func() time.Time { return fixedNow }
	autoServices := NewAutoServiceService(autoServiceStorage)
	autoServices.SetServiceStorage(serviceStorage)
	autoServices.SetClaimStorage(claimStorage)
	services := NewServiceService(serviceStorage, homeStorage, currencyStorage, billStorage)
	services.SetClaimStorage(claimStorage)

	return &autoClaimServiceFixture{
		claims:       claims,
		maintenance:  maintenance,
		autoServices: autoServices,
		services:     services,
		events:       events,
		dataDir:      dataDir,
		autoID:       auto.ID,
		serviceID:    service.ID,
		currencyID:   currencies[0].ID,
		workshopID:   workshop.ID,
	}
}

func (f *autoClaimServiceFixture) input() models.AutoClaimInput {
	return models.AutoClaimInput{
		ServiceID:     f.serviceID,
		ClaimNumber:   "SIN-DEMO-001",
		OccurredOn:    "2026-11-20",
		SubmittedOn:   "2026-11-21",
		Description:   "Daño demo en paragolpes",
		ClaimedAmount: 120000,
		CurrencyID:    f.currencyID,
	}
}

func TestAutoClaimServiceCreateCopiesCoverage(t *testing.T) {
	f := newAutoClaimServiceFixture(t)
	ctx := context.Background()

	claim, err := f.claims.Create(ctx, f.autoID, f.input())
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if claim.CoverageType != "full_cover" {
		t.Fatalf("cobertura copiada: %q", claim.CoverageType)
	}
	if claim.Status != models.ClaimStatusInProgress {
		t.Fatalf("estado inicial: %q", claim.Status)
	}
	if claim.ResolvedOn != nil || claim.ApprovedAmount != 0 {
		t.Fatalf("un reclamo nuevo no debe tener resolución ni monto aprobado: %+v", claim)
	}
	if claim.Repairs == nil || len(claim.Repairs) != 0 {
		t.Fatalf("reparaciones vacías: %+v", claim.Repairs)
	}

	// El estado inicial se fuerza aunque el cliente envíe otro.
	forced := f.input()
	forced.Status = models.ClaimStatusApproved
	other, err := f.claims.Create(ctx, f.autoID, forced)
	if err != nil {
		t.Fatalf("Create con estado explícito: %v", err)
	}
	if other.Status != models.ClaimStatusInProgress {
		t.Fatalf("el alta debe forzar in_progress, got %q", other.Status)
	}
}

func TestAutoClaimServiceValidation(t *testing.T) {
	f := newAutoClaimServiceFixture(t)
	ctx := context.Background()

	cases := []struct {
		name      string
		mutate    func(*models.AutoClaimInput)
		wantCode  string
		wantError error
	}{
		{name: "póliza no asociada", mutate: func(in *models.AutoClaimInput) { in.ServiceID = 999999 }, wantCode: "invalid_request"},
		{name: "fecha del hecho futura", mutate: func(in *models.AutoClaimInput) {
			in.OccurredOn = "2027-01-01"
			in.SubmittedOn = "2027-01-02"
		}, wantCode: "invalid_date"},
		{name: "presentación anterior al hecho", mutate: func(in *models.AutoClaimInput) { in.SubmittedOn = "2026-11-19" }, wantCode: "invalid_date"},
		{name: "descripción vacía", mutate: func(in *models.AutoClaimInput) { in.Description = "   " }, wantCode: "invalid_request"},
		{name: "monto negativo", mutate: func(in *models.AutoClaimInput) { in.ClaimedAmount = -1 }, wantCode: "invalid_value"},
		{name: "monto aprobado en alta", mutate: func(in *models.AutoClaimInput) { in.ApprovedAmount = 10 }, wantCode: "invalid_request"},
		{name: "cobertura distinta", mutate: func(in *models.AutoClaimInput) { in.CoverageType = "daños_a_terceros" }, wantCode: "invalid_request"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			input := f.input()
			tc.mutate(&input)
			_, err := f.claims.Create(ctx, f.autoID, input)
			var validation *AutoClaimValidationError
			if err == nil {
				t.Fatalf("se esperaba error %s", tc.wantCode)
			}
			if tc.wantError != nil {
				if !errors.Is(err, tc.wantError) {
					t.Fatalf("error inesperado: %v", err)
				}
				return
			}
			if !errors.As(err, &validation) || validation.Code != tc.wantCode {
				t.Fatalf("se esperaba código %s, got %v", tc.wantCode, err)
			}
		})
	}

	if _, err := f.claims.Create(ctx, 999999, f.input()); !errors.Is(err, ErrAutoNotFound) {
		t.Fatalf("auto inexistente: %v", err)
	}
}

func TestAutoClaimServiceStatusTransitions(t *testing.T) {
	f := newAutoClaimServiceFixture(t)
	ctx := context.Background()
	claim, err := f.claims.Create(ctx, f.autoID, f.input())
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	_, err = f.claims.Update(ctx, f.autoID, claim.ID, models.AutoClaimInput{
		OccurredOn: claim.OccurredOn, SubmittedOn: claim.SubmittedOn, Description: claim.Description,
		Status: models.ClaimStatusApproved, CurrencyID: f.currencyID, ClaimedAmount: 120000,
	})
	var validation *AutoClaimValidationError
	if !errors.As(err, &validation) || validation.Code != "invalid_request" {
		t.Fatalf("aprobar sin resolución debería fallar: %v", err)
	}

	resolved := "2026-11-30"
	updated, err := f.claims.Update(ctx, f.autoID, claim.ID, models.AutoClaimInput{
		OccurredOn: claim.OccurredOn, SubmittedOn: claim.SubmittedOn, Description: claim.Description,
		Status: models.ClaimStatusApproved, CurrencyID: f.currencyID, ClaimedAmount: 120000,
		ApprovedAmount: 100000, ResolvedOn: &resolved,
	})
	if err != nil {
		t.Fatalf("aprobar: %v", err)
	}
	if updated.Status != models.ClaimStatusApproved || updated.ApprovedAmount != 100000 || updated.ResolvedOn == nil {
		t.Fatalf("reclamo aprobado inesperado: %+v", updated)
	}

	back, err := f.claims.Update(ctx, f.autoID, claim.ID, models.AutoClaimInput{
		OccurredOn: claim.OccurredOn, SubmittedOn: claim.SubmittedOn, Description: claim.Description,
		Status: models.ClaimStatusInProgress, CurrencyID: f.currencyID, ClaimedAmount: 120000,
	})
	if err != nil {
		t.Fatalf("volver a en progreso: %v", err)
	}
	if back.ResolvedOn != nil || back.ApprovedAmount != 0 {
		t.Fatalf("volver a en progreso debe limpiar resolución y monto aprobado: %+v", back)
	}

	_, err = f.claims.Update(ctx, f.autoID, claim.ID, models.AutoClaimInput{
		OccurredOn: claim.OccurredOn, SubmittedOn: claim.SubmittedOn, Description: claim.Description,
		Status: models.ClaimStatusInProgress, CurrencyID: f.currencyID, ResolvedOn: &resolved,
	})
	if !errors.As(err, &validation) || validation.Code != "invalid_request" {
		t.Fatalf("en progreso con resolución debería fallar: %v", err)
	}

	cancelled, err := f.claims.Update(ctx, f.autoID, claim.ID, models.AutoClaimInput{
		OccurredOn: claim.OccurredOn, SubmittedOn: claim.SubmittedOn, Description: claim.Description,
		Status: models.ClaimStatusCancelled, CurrencyID: f.currencyID, ClaimedAmount: 120000,
		ResolvedOn: &resolved,
	})
	if err != nil {
		t.Fatalf("cancelar: %v", err)
	}
	if cancelled.Status != models.ClaimStatusCancelled || cancelled.ResolvedOn == nil || cancelled.ApprovedAmount != 0 {
		t.Fatalf("reclamo cancelado inesperado: %+v", cancelled)
	}

	_, err = f.claims.Update(ctx, f.autoID, claim.ID, models.AutoClaimInput{
		OccurredOn: claim.OccurredOn, SubmittedOn: claim.SubmittedOn, Description: claim.Description,
		Status: models.ClaimStatusCancelled, CurrencyID: f.currencyID, ApprovedAmount: 10,
	})
	if !errors.As(err, &validation) || validation.Code != "invalid_request" {
		t.Fatalf("monto aprobado sin aprobación debería fallar: %v", err)
	}

	_, err = f.claims.Update(ctx, f.autoID, claim.ID, models.AutoClaimInput{
		OccurredOn: claim.OccurredOn, SubmittedOn: claim.SubmittedOn, Description: claim.Description,
		Status: "submitted", CurrencyID: f.currencyID, ClaimedAmount: 120000,
	})
	if !errors.As(err, &validation) || validation.Code != "invalid_value" {
		t.Fatalf("un estado viejo debería responder invalid_value: %v", err)
	}
}

func TestAutoClaimServiceRepairsIntegrity(t *testing.T) {
	f := newAutoClaimServiceFixture(t)
	ctx := context.Background()
	claim, err := f.claims.Create(ctx, f.autoID, f.input())
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	// No se puede vincular una reparación a un reclamo en progreso.
	_, err = f.maintenance.Create(ctx, f.autoID, models.AutoMaintenanceInput{
		PerformedAt: "2026-12-01", Mileage: 45000, InstitutionID: f.workshopID,
		Description: "Reparación demo", CurrencyID: f.currencyID, ClaimID: &claim.ID,
	})
	if !errors.Is(err, ErrClaimNotApproved) {
		t.Fatalf("vínculo a reclamo en progreso: %v", err)
	}

	resolved := "2026-11-30"
	approved, err := f.claims.Update(ctx, f.autoID, claim.ID, models.AutoClaimInput{
		OccurredOn: claim.OccurredOn, SubmittedOn: claim.SubmittedOn, Description: claim.Description,
		Status: models.ClaimStatusApproved, CurrencyID: f.currencyID, ClaimedAmount: 120000,
		ResolvedOn: &resolved,
	})
	if err != nil {
		t.Fatalf("aprobar: %v", err)
	}

	maintenance, err := f.maintenance.Create(ctx, f.autoID, models.AutoMaintenanceInput{
		PerformedAt: "2026-12-01", Mileage: 45000, InstitutionID: f.workshopID,
		Description: "Reparación demo", CurrencyID: f.currencyID, ClaimID: &claim.ID,
	})
	if err != nil {
		t.Fatalf("vincular reparación: %v", err)
	}
	if maintenance.ClaimID == nil || *maintenance.ClaimID != approved.ID {
		t.Fatalf("claim_id: %+v", maintenance.ClaimID)
	}

	if err := f.claims.Delete(ctx, f.autoID, claim.ID); !errors.Is(err, ErrClaimHasRepairs) {
		t.Fatalf("borrar reclamo con reparaciones: %v", err)
	}
	_, err = f.claims.Update(ctx, f.autoID, claim.ID, models.AutoClaimInput{
		OccurredOn: claim.OccurredOn, SubmittedOn: claim.SubmittedOn, Description: claim.Description,
		Status: models.ClaimStatusCancelled, CurrencyID: f.currencyID, ResolvedOn: &resolved,
	})
	if !errors.Is(err, ErrClaimHasRepairs) {
		t.Fatalf("cancelar reclamo con reparaciones: %v", err)
	}

	// Desasociar la reparación y volver a borrar el reclamo.
	if _, err := f.maintenance.Update(ctx, f.autoID, maintenance.ID, models.AutoMaintenanceInput{
		PerformedAt: maintenance.PerformedAt, Mileage: maintenance.Mileage, InstitutionID: maintenance.InstitutionID,
		Description: maintenance.Description, CurrencyID: maintenance.CurrencyID, ClaimID: nil,
	}); err != nil {
		t.Fatalf("desasociar reparación: %v", err)
	}
	if err := f.claims.Delete(ctx, f.autoID, claim.ID); err != nil {
		t.Fatalf("borrar reclamo sin reparaciones: %v", err)
	}
}

func TestAutoClaimServiceBlocksPolicyDelete(t *testing.T) {
	f := newAutoClaimServiceFixture(t)
	ctx := context.Background()
	if _, err := f.claims.Create(ctx, f.autoID, f.input()); err != nil {
		t.Fatalf("Create: %v", err)
	}
	if err := f.autoServices.Delete(ctx, f.autoID, f.serviceID); !errors.Is(err, ErrServiceHasClaims) {
		t.Fatalf("desasociar póliza con reclamos: %v", err)
	}
	if err := f.services.Delete(ctx, f.serviceID); !errors.Is(err, ErrServiceHasClaims) {
		t.Fatalf("borrar servicio con reclamos: %v", err)
	}
}
