package autos

import (
	"context"
	"testing"

	"github.com/paulomcnally/p40la-ihost/internal/mcp/api"
)

func TestMaintenancesListAndGet(t *testing.T) {
	fake := &fakeAPI{
		maintenanceList: &api.MaintenanceList{
			Items:            []api.Maintenance{{ID: 7, TotalCost: 900, ClaimID: int64Ptr(3)}},
			LatestMileage:    45000,
			TotalsByCurrency: []api.MaintenanceCurrencyTotal{{CurrencyID: 1, CurrencyCode: "USD", Total: 900}},
		},
		maintDetail: &api.Maintenance{ID: 7, TotalCost: 900, ClaimID: int64Ptr(3)},
	}
	toolset := newToolset(fake, false)

	_, output, err := toolset.autoMaintenancesList(context.Background(), nil, AutoMaintenancesListInput{AutoID: 1})
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	payload := output.(map[string]any)
	if payload["count"] != 1 || payload["latest_mileage"] != int64(45000) {
		t.Fatalf("listado inesperado: %+v", payload)
	}

	_, output, err = toolset.autoMaintenancesGet(context.Background(), nil, AutoMaintenancesGetInput{AutoID: 1, MaintenanceID: 7})
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	maintenance := output.(map[string]any)["maintenance"].(*api.Maintenance)
	if maintenance.ClaimID == nil || *maintenance.ClaimID != 3 {
		t.Fatalf("claim_id inesperado: %+v", maintenance.ClaimID)
	}
}

func TestMaintenancesUpdateMergesAndUnlinksClaim(t *testing.T) {
	fake := &fakeAPI{maintDetail: &api.Maintenance{
		ID: 7, AutoID: 1, PerformedAt: "2026-11-20", Mileage: 45000, InstitutionID: 2,
		Description: "Reparación demo", CurrencyID: 1, ClaimID: int64Ptr(3),
	}}
	toolset := newToolset(fake, true)

	_, output, err := toolset.autoMaintenancesUpdate(context.Background(), nil, AutoMaintenancesUpdateInput{
		AutoID: 1, MaintenanceID: 7, Mileage: int64Ptr(46000), DryRun: boolPtr(false),
	})
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	if output.(WriteOutput).Status != "updated" {
		t.Fatalf("resultado inesperado: %+v", output)
	}
	if fake.maintenanceUpdateReq == nil || fake.maintenanceUpdateReq.Mileage != 46000 {
		t.Fatalf("request inesperado: %+v", fake.maintenanceUpdateReq)
	}
	if fake.maintenanceUpdateReq.ClaimID == nil || *fake.maintenanceUpdateReq.ClaimID != 3 {
		t.Fatalf("debe conservar el reclamo actual: %+v", fake.maintenanceUpdateReq.ClaimID)
	}

	_, output, err = toolset.autoMaintenancesUpdate(context.Background(), nil, AutoMaintenancesUpdateInput{
		AutoID: 1, MaintenanceID: 7, ClaimID: int64Ptr(0), DryRun: boolPtr(false),
	})
	if err != nil {
		t.Fatalf("unlink: %v", err)
	}
	if fake.maintenanceUpdateReq.ClaimID != nil {
		t.Fatalf("claim_id 0 debe desasociar: %+v", fake.maintenanceUpdateReq.ClaimID)
	}
}

func TestMaintenancesDeleteDryRunAndWrite(t *testing.T) {
	fake := &fakeAPI{}
	toolset := newToolset(fake, true)

	_, output, err := toolset.autoMaintenancesDelete(context.Background(), nil, AutoMaintenancesDeleteInput{AutoID: 1, MaintenanceID: 7})
	if err != nil {
		t.Fatalf("delete dry_run: %v", err)
	}
	if output.(WriteOutput).Status != "planned" || fake.maintenanceDeleted != nil {
		t.Fatalf("dry_run inesperado: %+v", output)
	}

	_, output, err = toolset.autoMaintenancesDelete(context.Background(), nil, AutoMaintenancesDeleteInput{
		AutoID: 1, MaintenanceID: 7, DryRun: boolPtr(false),
	})
	if err != nil {
		t.Fatalf("delete: %v", err)
	}
	if output.(WriteOutput).Status != "deleted" || fake.maintenanceDeleted == nil || *fake.maintenanceDeleted != 7 {
		t.Fatalf("borrado inesperado: %+v", output)
	}
}

func TestMaintenanceRegisterPassesClaimID(t *testing.T) {
	fake := &fakeAPI{}
	toolset := newToolset(fake, true)
	claimID := int64(3)

	_, output, err := toolset.maintenanceRegister(context.Background(), nil, MaintenanceInput{
		AutoID: 1, PerformedAt: "2026-11-20", Mileage: 45000, InstitutionID: 2, CurrencyID: 1,
		ClaimID: &claimID, DryRun: boolPtr(false),
	})
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	if fake.maintReq == nil || fake.maintReq.ClaimID == nil || *fake.maintReq.ClaimID != claimID {
		t.Fatalf("claim_id no enviado: %+v", fake.maintReq)
	}
	if output.(WriteOutput).Status != "created" {
		t.Fatalf("resultado inesperado: %+v", output)
	}
}
