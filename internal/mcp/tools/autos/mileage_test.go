package autos

import (
	"context"
	"strings"
	"testing"

	"github.com/paulomcnally/p40la-ihost/internal/mcp/api"
)

func TestMileageLogsListAndFilter(t *testing.T) {
	fake := &fakeAPI{mileageLogs: []api.AutoMileageLog{
		{ID: 1, AutoID: 3, Mileage: 15000},
		{ID: 2, AutoID: 3, Mileage: 15200},
	}}
	tool := newToolset(fake, false)

	_, output, err := tool.mileageLogsList(context.Background(), nil, MileageLogListInput{AutoID: 3})
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if got := output.(MileageLogListOutput); got.Count != 2 {
		t.Fatalf("count: %d", got.Count)
	}
	logID := int64(2)
	_, output, err = tool.mileageLogsList(context.Background(), nil, MileageLogListInput{AutoID: 3, LogID: &logID})
	if err != nil {
		t.Fatalf("list filtrado: %v", err)
	}
	got := output.(MileageLogListOutput)
	if got.Count != 1 || got.Items[0].ID != 2 {
		t.Fatalf("filtro log_id: %+v", got)
	}
}

func TestMileageLogsCreateUpdateDelete(t *testing.T) {
	fake := &fakeAPI{}
	tool := newToolset(fake, true)
	level := 4.5

	_, output, err := tool.mileageLogsCreate(context.Background(), nil, MileageLogCreateInput{
		AutoID: 1, Mileage: 15200, RecordedAt: "2026-12-20T09:30", FuelLevel: &level, DryRun: boolPtr(false),
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	created := output.(WriteOutput)
	if created.Status != "created" || created.MileageLog == nil || created.MileageLog.Mileage != 15200 {
		t.Fatalf("create output: %+v", created)
	}
	if fake.mileageCreateReq == nil || fake.mileageCreateReq.FuelLevel == nil || *fake.mileageCreateReq.FuelLevel != 4.5 {
		t.Fatalf("request create: %+v", fake.mileageCreateReq)
	}

	newMileage := int64(15400)
	_, output, err = tool.mileageLogsUpdate(context.Background(), nil, MileageLogUpdateInput{
		AutoID: 1, LogID: 41, Mileage: &newMileage, DryRun: boolPtr(false),
	})
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	if updated := output.(WriteOutput); updated.Status != "updated" || updated.MileageLog == nil {
		t.Fatalf("update output: %+v", updated)
	}
	if fake.mileageUpdateReq == nil || fake.mileageUpdateReq.Mileage != 15400 {
		t.Fatalf("request update: %+v", fake.mileageUpdateReq)
	}

	_, _, err = tool.mileageLogsDelete(context.Background(), nil, MileageLogDeleteInput{AutoID: 1, LogID: 41, DryRun: boolPtr(false)})
	if err != nil {
		t.Fatalf("delete: %v", err)
	}
	if fake.mileageDeletedID == nil || *fake.mileageDeletedID != 41 {
		t.Fatalf("delete id: %v", fake.mileageDeletedID)
	}
}

func TestMileageLogsDryRunAndValidation(t *testing.T) {
	fake := &fakeAPI{}
	tool := newToolset(fake, false)
	level := 4.5

	_, output, err := tool.mileageLogsCreate(context.Background(), nil, MileageLogCreateInput{
		AutoID: 1, Mileage: 15200, RecordedAt: "2026-12-20T09:30", FuelLevel: &level, DryRun: boolPtr(true),
	})
	if err != nil {
		t.Fatalf("dry run: %v", err)
	}
	if planned := output.(WriteOutput); planned.Status != "planned" || !planned.DryRun {
		t.Fatalf("dry run output: %+v", planned)
	}
	if fake.mileageCreateReq != nil {
		t.Fatal("dry run no debe llamar a la API")
	}

	// Sin P40LA_MCP_ALLOW_WRITES, dry_run=false devuelve writes_disabled.
	result, _, _ := tool.mileageLogsCreate(context.Background(), nil, MileageLogCreateInput{
		AutoID: 1, Mileage: 15200, RecordedAt: "2026-12-20T09:30", FuelLevel: &level, DryRun: boolPtr(false),
	})
	if result == nil || !result.IsError {
		t.Fatalf("write gate: %+v", result)
	}

	quarter := 4.25
	result, _, _ = tool.mileageLogsCreate(context.Background(), nil, MileageLogCreateInput{
		AutoID: 1, Mileage: 15200, RecordedAt: "2026-12-20T09:30", FuelLevel: &quarter,
	})
	if result == nil || !result.IsError {
		t.Fatalf("validación de fuel_level: %+v", result)
	}
	result, _, _ = tool.mileageLogsCreate(context.Background(), nil, MileageLogCreateInput{
		AutoID: 1, Mileage: 0, RecordedAt: "2026-12-20T09:30",
	})
	if result == nil || !result.IsError {
		t.Fatalf("validación de mileage: %+v", result)
	}
	result, _, _ = tool.mileageLogsUpdate(context.Background(), nil, MileageLogUpdateInput{AutoID: 1, LogID: 2})
	if result == nil || !result.IsError {
		t.Fatalf("update sin campos: %+v", result)
	}
}

func TestAutoFuelBarsTools(t *testing.T) {
	fake := &fakeAPI{}
	tool := newToolset(fake, true)
	eight := int64(8)
	gas := "gasoline"
	vehicle := "car"

	_, output, err := tool.create(context.Background(), nil, CreateInput{
		Year: 2024, Brand: "Marca Demo", Model: "Modelo Demo", Color: "white",
		FuelType: &gas, FuelBars: &eight, VehicleType: &vehicle, DryRun: boolPtr(false),
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if created := output.(WriteOutput); created.Status != "created" || created.Auto == nil || created.Auto.FuelBars == nil || *created.Auto.FuelBars != 8 {
		t.Fatalf("create output: %+v", created)
	}
	if fake.createReq == nil || fake.createReq.FuelBars == nil || *fake.createReq.FuelBars != 8 {
		t.Fatalf("request create: %+v", fake.createReq)
	}

	one := int64(1)
	result, _, _ := tool.create(context.Background(), nil, CreateInput{
		Year: 2024, Brand: "Marca Demo", Model: "Modelo Demo", Color: "white",
		FuelType: &gas, FuelBars: &one, VehicleType: &vehicle,
	})
	if result == nil || !result.IsError {
		t.Fatalf("fuel_bars=1 debería fallar: %+v", result)
	}

	fake.get = &api.Auto{ID: 1, Year: 2024, Brand: "Marca Demo", Model: "Modelo Demo", Color: "white", FuelType: "gasoline", VehicleType: "car", FuelBars: &eight}
	_, _, err = tool.update(context.Background(), nil, UpdateInput{
		AutoID: 1, Year: 2024, Brand: "Marca Demo", Model: "Modelo Demo", Color: "white",
		FuelType: &gas, DryRun: boolPtr(false),
	})
	if err != nil {
		t.Fatalf("update conserva fuel_bars: %v", err)
	}
	if fake.updateReq == nil || fake.updateReq.FuelBars == nil || *fake.updateReq.FuelBars != 8 {
		t.Fatalf("fuel_bars omitido debe conservarse: %+v", fake.updateReq)
	}

	clear := true
	_, _, err = tool.update(context.Background(), nil, UpdateInput{
		AutoID: 1, Year: 2024, Brand: "Marca Demo", Model: "Modelo Demo", Color: "white",
		FuelType: &gas, ClearFuelBars: &clear, DryRun: boolPtr(false),
	})
	if err != nil {
		t.Fatalf("update clear_fuel_bars: %v", err)
	}
	if fake.updateReq == nil || fake.updateReq.FuelBars != nil {
		t.Fatalf("clear_fuel_bars debe limpiar: %+v", fake.updateReq)
	}

	result, _, _ = tool.update(context.Background(), nil, UpdateInput{
		AutoID: 1, Year: 2024, Brand: "Marca Demo", Model: "Modelo Demo", Color: "white",
		FuelType: &gas, FuelBars: &eight, ClearFuelBars: &clear,
	})
	if result == nil || !result.IsError {
		t.Fatalf("fuel_bars + clear_fuel_bars debería fallar: %+v", result)
	}
}

func TestMileageLogsPropagateDomainErrors(t *testing.T) {
	fake := &fakeAPI{}
	tool := newToolset(fake, true)
	fake.mileageCreateErr = &api.APIError{Status: 400, Code: "mileage_out_of_order", Message: "orden"}
	result, _, err := tool.mileageLogsCreate(context.Background(), nil, MileageLogCreateInput{
		AutoID: 1, Mileage: 15100, RecordedAt: "2026-12-20T09:30", DryRun: boolPtr(false),
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if result == nil || !result.IsError {
		t.Fatalf("se esperaba error de dominio propagado: %+v", result)
	}
	if len(result.Content) == 0 {
		t.Fatalf("el error debe incluir mensaje: %+v", result)
	}
}

func TestMileageLogsNoteCreateUpdateList(t *testing.T) {
	note := "Demo: cambio de aceite"
	fake := &fakeAPI{mileageLogs: []api.AutoMileageLog{{ID: 7, AutoID: 1, Mileage: 15200, Note: &note}}}
	tool := newToolset(fake, true)

	_, output, err := tool.mileageLogsList(context.Background(), nil, MileageLogListInput{AutoID: 1})
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if got := output.(MileageLogListOutput); len(got.Items) != 1 || got.Items[0].Note == nil || *got.Items[0].Note != note {
		t.Fatalf("list note: %+v", got)
	}

	_, output, err = tool.mileageLogsCreate(context.Background(), nil, MileageLogCreateInput{
		AutoID: 1, Mileage: 15400, RecordedAt: "2026-12-21T09:30", Note: &note, DryRun: boolPtr(false),
	})
	if err != nil {
		t.Fatalf("create con note: %v", err)
	}
	if created := output.(WriteOutput); created.Status != "created" || fake.mileageCreateReq == nil ||
		fake.mileageCreateReq.Note == nil || *fake.mileageCreateReq.Note != note {
		t.Fatalf("create note: %+v %+v", created, fake.mileageCreateReq)
	}

	empty := ""
	_, output, err = tool.mileageLogsUpdate(context.Background(), nil, MileageLogUpdateInput{
		AutoID: 1, LogID: 7, Note: &empty, DryRun: boolPtr(false),
	})
	if err != nil {
		t.Fatalf("update solo note: %v", err)
	}
	if updated := output.(WriteOutput); updated.Status != "updated" || fake.mileageUpdateReq == nil ||
		fake.mileageUpdateReq.Note == nil || *fake.mileageUpdateReq.Note != "" {
		t.Fatalf("update note vacío: %+v %+v", updated, fake.mileageUpdateReq)
	}

	tooLong := strings.Repeat("x", 1001)
	result, _, _ := tool.mileageLogsUpdate(context.Background(), nil, MileageLogUpdateInput{
		AutoID: 1, LogID: 7, Note: &tooLong, DryRun: boolPtr(false),
	})
	if result == nil || !result.IsError {
		t.Fatalf("note > 1000 debería fallar: %+v", result)
	}
}
