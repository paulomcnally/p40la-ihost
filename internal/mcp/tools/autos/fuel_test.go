package autos

import (
	"context"
	"testing"

	"github.com/paulomcnally/p40la-ihost/internal/mcp/api"
)

func TestFuelLogsListAndFilter(t *testing.T) {
	fake := &fakeAPI{fuelLogs: []api.AutoFuelLog{
		{ID: 1, AutoID: 3, InstitutionName: "Estación Demo"},
		{ID: 2, AutoID: 3, InstitutionName: "Otra Estación Demo"},
	}}
	tool := newToolset(fake, false)

	_, output, err := tool.fuelLogsList(context.Background(), nil, FuelLogListInput{AutoID: 3})
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if got := output.(FuelLogListOutput); got.Count != 2 {
		t.Fatalf("count: %d", got.Count)
	}

	logID := int64(2)
	_, output, err = tool.fuelLogsList(context.Background(), nil, FuelLogListInput{AutoID: 3, LogID: &logID})
	if err != nil {
		t.Fatalf("list filtrado: %v", err)
	}
	got := output.(FuelLogListOutput)
	if got.Count != 1 || got.Items[0].ID != 2 {
		t.Fatalf("filtro log_id: %+v", got)
	}
}

func TestFuelLogsCreateUpdateDelete(t *testing.T) {
	fake := &fakeAPI{}
	tool := newToolset(fake, true)
	fuelType := "diesel"

	_, output, err := tool.fuelLogsCreate(context.Background(), nil, FuelLogCreateInput{
		AutoID: 1, FilledOn: "2026-11-15", FuelType: &fuelType, Quantity: 40,
		Unit: "liters", Amount: 45.5, CurrencyID: 1, InstitutionID: 7, DryRun: boolPtr(false),
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	created := output.(WriteOutput)
	if created.Status != "created" || created.FuelLog == nil || created.FuelLog.InstitutionID != 7 {
		t.Fatalf("create output: %+v", created)
	}
	if fake.fuelCreateReq == nil || fake.fuelCreateReq.FuelType != "diesel" {
		t.Fatalf("request de create: %+v", fake.fuelCreateReq)
	}

	amount := 50.0
	_, output, err = tool.fuelLogsUpdate(context.Background(), nil, FuelLogUpdateInput{
		AutoID: 1, LogID: 31, Amount: &amount, DryRun: boolPtr(false),
	})
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	if updated := output.(WriteOutput); updated.Status != "updated" || updated.FuelLog == nil {
		t.Fatalf("update output: %+v", updated)
	}

	_, _, err = tool.fuelLogsDelete(context.Background(), nil, FuelLogDeleteInput{AutoID: 1, LogID: 31, DryRun: boolPtr(false)})
	if err != nil {
		t.Fatalf("delete: %v", err)
	}
	if fake.fuelDeletedID == nil || *fake.fuelDeletedID != 31 {
		t.Fatalf("delete id: %v", fake.fuelDeletedID)
	}
}

func TestFuelLogsCreateDryRunAndValidation(t *testing.T) {
	fake := &fakeAPI{}
	tool := newToolset(fake, false)

	_, output, err := tool.fuelLogsCreate(context.Background(), nil, FuelLogCreateInput{
		AutoID: 1, FilledOn: "2026-11-15", Quantity: 40, Unit: "liters",
		Amount: 45.5, CurrencyID: 1, InstitutionID: 7, DryRun: boolPtr(true),
	})
	if err != nil {
		t.Fatalf("dry run: %v", err)
	}
	if planned := output.(WriteOutput); planned.Status != "planned" || !planned.DryRun {
		t.Fatalf("dry run output: %+v", planned)
	}
	if fake.fuelCreateReq != nil {
		t.Fatal("dry run no debe llamar a la API")
	}

	result, _, _ := tool.fuelLogsCreate(context.Background(), nil, FuelLogCreateInput{
		AutoID: 1, FilledOn: "2026-11-15", Quantity: 0, Unit: "liters",
		Amount: 45.5, CurrencyID: 1, InstitutionID: 7,
	})
	if result == nil || !result.IsError {
		t.Fatalf("validación de cantidad: %+v", result)
	}
}
