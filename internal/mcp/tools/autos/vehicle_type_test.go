package autos

import (
	"context"
	"testing"

	"github.com/paulomcnally/p40la-ihost/internal/mcp/api"
)

func TestCreateDefaultVehicleType(t *testing.T) {
	fake := &fakeAPI{}
	tool := newToolset(fake, true)

	if _, _, err := tool.create(context.Background(), nil, CreateInput{
		Year: 2024, Brand: "Marca Demo", Model: "Modelo Demo", Color: "white", DryRun: boolPtr(false),
	}); err != nil {
		t.Fatalf("create: %v", err)
	}
	if fake.createReq == nil || fake.createReq.VehicleType != "car" || fake.createReq.Icon != "vehicle" {
		t.Fatalf("default de tipo/ícono inesperado: %+v", fake.createReq)
	}
}

func TestCreateBicycleUsesTypeIcon(t *testing.T) {
	fake := &fakeAPI{}
	tool := newToolset(fake, true)
	vehicleType := "bicycle"

	if _, _, err := tool.create(context.Background(), nil, CreateInput{
		Year: 2024, Brand: "Marca Demo", Model: "Modelo Demo", Color: "blue", VehicleType: &vehicleType, DryRun: boolPtr(false),
	}); err != nil {
		t.Fatalf("create bici: %v", err)
	}
	if fake.createReq == nil || fake.createReq.VehicleType != "bicycle" || fake.createReq.Icon != "bicycle" {
		t.Fatalf("tipo/ícono de bici inesperado: %+v", fake.createReq)
	}
}

func TestCreateBicycleRejectsFuelType(t *testing.T) {
	fake := &fakeAPI{}
	tool := newToolset(fake, true)
	vehicleType := "bicycle"
	fuelType := "gasoline"

	result, _, err := tool.create(context.Background(), nil, CreateInput{
		Year: 2024, Brand: "Marca Demo", Model: "Modelo Demo", Color: "blue",
		VehicleType: &vehicleType, FuelType: &fuelType, DryRun: boolPtr(false),
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if result == nil || !result.IsError {
		t.Fatal("una bici con combustible debe rechazarse antes de llamar a la API")
	}
	if fake.createReq != nil {
		t.Fatal("no debe llamar CreateAuto")
	}
}

func TestUpdatePreservesVehicleTypeWhenOmitted(t *testing.T) {
	fake := &fakeAPI{get: &api.Auto{ID: 1, VehicleType: "bicycle", Icon: "bicycle"}}
	tool := newToolset(fake, true)

	if _, _, err := tool.update(context.Background(), nil, UpdateInput{
		AutoID: 1, Year: 2024, Brand: "Marca Demo", Model: "Modelo Demo", Color: "blue", DryRun: boolPtr(false),
	}); err != nil {
		t.Fatalf("update: %v", err)
	}
	if fake.updateReq == nil {
		t.Fatal("update no llamó a la API")
	}
	if fake.updateReq.VehicleType != "" {
		t.Fatalf("vehicle_type omitido debe enviarse vacío para conservar, got %q", fake.updateReq.VehicleType)
	}
	if fake.updateReq.Icon != "bicycle" {
		t.Fatalf("el ícono debe conservarse, got %q", fake.updateReq.Icon)
	}
}

func TestUpdateRejectsFuelOnNonFuelType(t *testing.T) {
	fake := &fakeAPI{get: &api.Auto{ID: 1, VehicleType: "bicycle"}}
	tool := newToolset(fake, true)
	fuelType := "gasoline"

	result, _, err := tool.update(context.Background(), nil, UpdateInput{
		AutoID: 1, Year: 2024, Brand: "Marca Demo", Model: "Modelo Demo", Color: "blue",
		FuelType: &fuelType, DryRun: boolPtr(false),
	})
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	if result == nil || !result.IsError {
		t.Fatal("el combustible en bici debe rechazarse")
	}
	if fake.updateReq != nil {
		t.Fatal("no debe llamar UpdateAuto")
	}
}

func TestListIncludesVehicleType(t *testing.T) {
	fake := &fakeAPI{autos: []api.Auto{
		{ID: 1, Brand: "Marca Demo", Model: "Bici", VehicleType: "bicycle"},
	}}
	tool := newToolset(fake, false)

	_, output, err := tool.list(context.Background(), nil, ListInput{})
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if got := output.(ListOutput).Autos[0].VehicleType; got != "bicycle" {
		t.Fatalf("vehicle_type esperado bicycle, got %q", got)
	}
}

func TestDeleteAutoDryRunAndWrite(t *testing.T) {
	fake := &fakeAPI{get: &api.Auto{ID: 7, Brand: "Marca Demo", VehicleType: "bicycle"}, deleteErr: nil}
	tool := newToolset(fake, true)

	_, output, err := tool.deleteAuto(context.Background(), nil, deleteInput{AutoID: 7})
	if err != nil {
		t.Fatalf("delete dry-run: %v", err)
	}
	if fake.deletedID != nil {
		t.Fatal("dry_run no debe borrar")
	}
	planned := output.(map[string]any)
	if planned["status"] != "planned" {
		t.Fatalf("estado inesperado: %+v", planned)
	}

	if _, _, err := tool.deleteAuto(context.Background(), nil, deleteInput{AutoID: 7, DryRun: boolPtr(false)}); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if fake.deletedID == nil || *fake.deletedID != 7 {
		t.Fatalf("no borró el id esperado: %+v", fake.deletedID)
	}
}

func TestDeleteAutoRequiresWriteGate(t *testing.T) {
	fake := &fakeAPI{get: &api.Auto{ID: 7}}
	tool := newToolset(fake, false)

	result, _, err := tool.deleteAuto(context.Background(), nil, deleteInput{AutoID: 7, DryRun: boolPtr(false)})
	if err != nil {
		t.Fatalf("delete: %v", err)
	}
	if result == nil || !result.IsError {
		t.Fatal("sin P40LA_MCP_ALLOW_WRITES debe devolver writes_disabled")
	}
	if fake.deletedID != nil {
		t.Fatal("no debe borrar sin write gate")
	}
}
