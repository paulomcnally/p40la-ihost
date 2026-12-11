package autos

import (
	"context"
	"testing"

	"github.com/paulomcnally/p40la-ihost/internal/mcp/api"
)

func TestClaimsListAndGet(t *testing.T) {
	fake := &fakeAPI{
		claims: []api.Claim{{ID: 3, AutoID: 1, Status: "in_progress", CoverageType: "full_cover"}},
		claimDetail: &api.ClaimDetail{
			Claim:   api.Claim{ID: 3, AutoID: 1, Status: "approved", CoverageType: "full_cover"},
			Repairs: []api.ClaimRepair{{ID: 5, TotalCost: 900}},
		},
	}
	toolset := newToolset(fake, false)

	_, output, err := toolset.autoClaimsList(context.Background(), nil, AutoClaimsListInput{AutoID: 1})
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if got := output.(map[string]any)["count"]; got != 1 {
		t.Fatalf("count inesperado: %v", got)
	}

	_, output, err = toolset.autoClaimsGet(context.Background(), nil, AutoClaimsGetInput{AutoID: 1, ClaimID: 3})
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	detail := output.(map[string]any)["claim"].(*api.ClaimDetail)
	if len(detail.Repairs) != 1 || detail.Repairs[0].TotalCost != 900 {
		t.Fatalf("reparaciones: %+v", detail.Repairs)
	}
}

func TestClaimsCreateDryRunAndWrite(t *testing.T) {
	fake := &fakeAPI{
		insurances: []api.InsuranceDetail{{Insurance: api.Insurance{ServiceID: 9, CoverageType: "full_cover"}}},
	}
	toolset := newToolset(fake, true)
	input := AutoClaimsCreateInput{
		AutoID: 1, ServiceID: 9, OccurredOn: "2026-11-20", SubmittedOn: "2026-11-21",
		Description: "Daño demo", ClaimedAmount: floatPtr(1000),
	}

	_, output, err := toolset.autoClaimsCreate(context.Background(), nil, input)
	if err != nil {
		t.Fatalf("create dry_run: %v", err)
	}
	planned := output.(WriteOutput)
	if planned.Status != "planned" || !planned.DryRun {
		t.Fatalf("esperaba planned: %+v", planned)
	}
	if fake.claimCreateReq != nil {
		t.Fatal("dry_run no debe crear el reclamo")
	}

	input.DryRun = boolPtr(false)
	_, output, err = toolset.autoClaimsCreate(context.Background(), nil, input)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	created := output.(WriteOutput)
	if created.Status != "created" || created.Claim == nil || created.Claim.Status != "in_progress" {
		t.Fatalf("alta inesperada: %+v", created)
	}
	if fake.claimCreateReq == nil || fake.claimCreateReq.ServiceID != 9 || fake.claimCreateReq.CoverageType != "" {
		t.Fatalf("request inesperado: %+v", fake.claimCreateReq)
	}
}

func TestClaimsCreateRejectsUnassociatedPolicy(t *testing.T) {
	fake := &fakeAPI{insurances: []api.InsuranceDetail{}}
	toolset := newToolset(fake, true)

	result, output, err := toolset.autoClaimsCreate(context.Background(), nil, AutoClaimsCreateInput{
		AutoID: 1, ServiceID: 9, OccurredOn: "2026-11-20", SubmittedOn: "2026-11-21", Description: "Daño demo",
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if result == nil || !result.IsError {
		t.Fatal("esperaba prerequisite_missing")
	}
	if output.(map[string]any)["error"] != "prerequisite_missing" {
		t.Fatalf("error inesperado: %+v", output)
	}
}

func TestClaimsCreateValidatesDates(t *testing.T) {
	toolset := newToolset(&fakeAPI{}, true)
	result, output, err := toolset.autoClaimsCreate(context.Background(), nil, AutoClaimsCreateInput{
		AutoID: 1, ServiceID: 9, OccurredOn: "2026-12-01", SubmittedOn: "2026-12-02", Description: "Daño demo",
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if result == nil || !result.IsError || output.(map[string]any)["error"] != "invalid_date" {
		t.Fatalf("esperaba invalid_date: %+v", output)
	}
}

func TestClaimsUpdateMergesAndClearsOnInProgress(t *testing.T) {
	resolved := "2026-11-23"
	fake := &fakeAPI{claimDetail: &api.ClaimDetail{Claim: api.Claim{
		ID: 3, AutoID: 1, ServiceID: 9, Status: "approved", CoverageType: "full_cover",
		OccurredOn: "2026-11-20", SubmittedOn: "2026-11-21", Description: "Daño demo",
		ClaimedAmount: 1000, ApprovedAmount: 900, CurrencyID: 1, ResolvedOn: &resolved,
	}}}
	toolset := newToolset(fake, true)

	_, output, err := toolset.autoClaimsUpdate(context.Background(), nil, AutoClaimsUpdateInput{
		AutoID: 1, ClaimID: 3, Status: strPtr("in_progress"), DryRun: boolPtr(false),
	})
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	if output.(WriteOutput).Status != "updated" {
		t.Fatalf("resultado inesperado: %+v", output)
	}
	if fake.claimUpdateReq == nil {
		t.Fatal("esperaba request de actualización")
	}
	if fake.claimUpdateReq.Status != "in_progress" || fake.claimUpdateReq.ResolvedOn != nil || fake.claimUpdateReq.ApprovedAmount != 0 {
		t.Fatalf("volver a en progreso debe limpiar resolución y monto: %+v", fake.claimUpdateReq)
	}
	if fake.claimUpdateReq.ServiceID != 9 || fake.claimUpdateReq.OccurredOn != "2026-11-20" {
		t.Fatalf("merge parcial inesperado: %+v", fake.claimUpdateReq)
	}
}

func TestClaimsUpdateValidatesStatuses(t *testing.T) {
	fake := &fakeAPI{claimDetail: &api.ClaimDetail{Claim: api.Claim{
		ID: 3, AutoID: 1, ServiceID: 9, Status: "in_progress", CoverageType: "full_cover",
		OccurredOn: "2026-11-20", SubmittedOn: "2026-11-21", Description: "Daño demo",
		ClaimedAmount: 1000, CurrencyID: 1,
	}}}
	toolset := newToolset(fake, true)

	// approved/cancelled exigen resolved_on antes de llamar al backend.
	for _, status := range []string{"approved", "cancelled"} {
		result, output, err := toolset.autoClaimsUpdate(context.Background(), nil, AutoClaimsUpdateInput{
			AutoID: 1, ClaimID: 3, Status: strPtr(status), DryRun: boolPtr(false),
		})
		if err != nil {
			t.Fatalf("update %s: %v", status, err)
		}
		if result == nil || !result.IsError || output.(map[string]any)["error"] != "invalid_request" {
			t.Fatalf("%s sin resolved_on debería fallar: %+v", status, output)
		}
		if fake.claimUpdateReq != nil {
			t.Fatalf("%s no debe llamar al backend sin resolved_on", status)
		}
	}

	// Los estados retirados se rechazan con invalid_value.
	for _, status := range []string{"submitted", "rejected"} {
		result, output, err := toolset.autoClaimsUpdate(context.Background(), nil, AutoClaimsUpdateInput{
			AutoID: 1, ClaimID: 3, Status: strPtr(status), DryRun: boolPtr(false),
		})
		if err != nil {
			t.Fatalf("update %s: %v", status, err)
		}
		if result == nil || !result.IsError || output.(map[string]any)["error"] != "invalid_value" {
			t.Fatalf("%s debería responder invalid_value: %+v", status, output)
		}
	}

	// Aprobar con resolución y monto conserva ambos campos.
	resolved := "2026-11-23"
	_, output, err := toolset.autoClaimsUpdate(context.Background(), nil, AutoClaimsUpdateInput{
		AutoID: 1, ClaimID: 3, Status: strPtr("approved"), ResolvedOn: &resolved,
		ApprovedAmount: floatPtr(900), DryRun: boolPtr(false),
	})
	if err != nil {
		t.Fatalf("aprobar: %v", err)
	}
	if output.(WriteOutput).Status != "updated" {
		t.Fatalf("resultado inesperado: %+v", output)
	}
	if fake.claimUpdateReq == nil || fake.claimUpdateReq.Status != "approved" || fake.claimUpdateReq.ResolvedOn == nil || fake.claimUpdateReq.ApprovedAmount != 900 {
		t.Fatalf("request de aprobación inesperado: %+v", fake.claimUpdateReq)
	}
}

func TestClaimsDeleteDryRun(t *testing.T) {
	fake := &fakeAPI{}
	toolset := newToolset(fake, true)

	_, output, err := toolset.autoClaimsDelete(context.Background(), nil, AutoClaimsDeleteInput{AutoID: 1, ClaimID: 3})
	if err != nil {
		t.Fatalf("delete: %v", err)
	}
	if output.(WriteOutput).Status != "planned" {
		t.Fatalf("esperaba planned: %+v", output)
	}
	if fake.claimDeleted != nil {
		t.Fatal("dry_run no debe borrar el reclamo")
	}
}

func floatPtr(value float64) *float64 { return &value }
