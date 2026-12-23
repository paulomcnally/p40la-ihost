package services

import (
	"context"
	"database/sql"
	"errors"
	"math"
	"testing"

	"github.com/paulomcnally/p40la-ihost/internal/db"
	"github.com/paulomcnally/p40la-ihost/internal/models"
	"github.com/paulomcnally/p40la-ihost/internal/storage"
)

type mileageFixture struct {
	db       *sql.DB
	service  *AutoMileageLogService
	autos    *AutoService
	auto     *models.Auto
	noBars   *models.Auto
	electric *models.Auto
	bicycle  *models.Auto
}

func newMileageFixture(t *testing.T) *mileageFixture {
	t.Helper()
	database, err := db.OpenDB(":memory:", "../../migrations")
	if err != nil {
		t.Fatalf("abrir db de prueba: %v", err)
	}
	t.Cleanup(func() { database.Close() })

	ctx := context.Background()
	autoStorage := storage.NewAutoStorage(database)
	autoService := NewAutoService(autoStorage)
	fuelBars := int64(8)

	auto, err := autoService.Create(ctx, 2024, "Hilux Demo", "Toyota Demo", "white", "vehicle", "", "", "", "DEMO-001", models.AutoFuelTypeDiesel, models.VehicleTypeCar, &fuelBars)
	if err != nil {
		t.Fatalf("crear auto con barras: %v", err)
	}
	noBars, err := autoService.Create(ctx, 2024, "Corolla Demo", "Toyota Demo", "white", "vehicle", "", "", "", "DEMO-002", models.AutoFuelTypeGasoline, models.VehicleTypeCar, nil)
	if err != nil {
		t.Fatalf("crear auto sin barras: %v", err)
	}
	electric, err := autoService.Create(ctx, 2025, "Leaf Demo", "Nissan Demo", "blue", "vehicle", "", "", "", "DEMO-003", models.AutoFuelTypeElectric, models.VehicleTypeCar, nil)
	if err != nil {
		t.Fatalf("crear auto eléctrico: %v", err)
	}
	bicycle, err := autoService.Create(ctx, 2025, "Bici Demo", "Marca Demo", "black", "bicycle", "", "", "", "", "", models.VehicleTypeBicycle, nil)
	if err != nil {
		t.Fatalf("crear bici: %v", err)
	}

	service := NewAutoMileageLogService(storage.NewAutoMileageLogStorage(database), autoStorage)
	return &mileageFixture{db: database, service: service, autos: autoService, auto: auto, noBars: noBars, electric: electric, bicycle: bicycle}
}

func TestMileageCreateWithFuelLevelAndList(t *testing.T) {
	f := newMileageFixture(t)
	ctx := context.Background()
	level := 4.5

	created, err := f.service.Create(ctx, f.auto.ID, models.AutoMileageLogInput{
		Mileage: 15200, RecordedAt: "2026-12-20T09:30", FuelLevel: &level,
	})
	if err != nil {
		t.Fatalf("crear kilometraje: %v", err)
	}
	if created.FuelLevel == nil || *created.FuelLevel != 4.5 {
		t.Fatalf("fuel_level: %v", created.FuelLevel)
	}
	if created.FuelPercent == nil || *created.FuelPercent != 56.25 {
		t.Fatalf("fuel_percent esperado 56.25, got %v", created.FuelPercent)
	}
	items, err := f.service.List(ctx, f.auto.ID)
	if err != nil || len(items) != 1 || items[0].FuelPercent == nil || *items[0].FuelPercent != 56.25 {
		t.Fatalf("listar: %v %+v", err, items)
	}
}

func TestMileageFuelLevelValidation(t *testing.T) {
	f := newMileageFixture(t)
	ctx := context.Background()

	if _, err := f.service.Create(ctx, f.auto.ID, models.AutoMileageLogInput{Mileage: 100, RecordedAt: "2026-12-20T09:30"}); err == nil {
		t.Fatal("sin fuel_level con fuel_bars debería fallar")
	} else {
		requireServiceCode(t, err, "fuel_level_required")
	}

	low := 0.5
	if _, err := f.service.Create(ctx, f.auto.ID, models.AutoMileageLogInput{Mileage: 100, RecordedAt: "2026-12-20T09:30", FuelLevel: &low}); err == nil {
		t.Fatal("fuel_level 0.5 debería fallar")
	} else {
		requireServiceCode(t, err, "fuel_level_out_of_range")
	}
	high := 8.5
	if _, err := f.service.Create(ctx, f.auto.ID, models.AutoMileageLogInput{Mileage: 100, RecordedAt: "2026-12-20T09:30", FuelLevel: &high}); err == nil {
		t.Fatal("fuel_level 8.5 debería fallar")
	} else {
		requireServiceCode(t, err, "fuel_level_out_of_range")
	}
	quarter := 4.25
	if _, err := f.service.Create(ctx, f.auto.ID, models.AutoMileageLogInput{Mileage: 100, RecordedAt: "2026-12-20T09:30", FuelLevel: &quarter}); err == nil {
		t.Fatal("fuel_level 4.25 debería fallar")
	} else {
		requireServiceCode(t, err, "invalid_request")
	}

	if _, err := f.service.Create(ctx, f.noBars.ID, models.AutoMileageLogInput{Mileage: 100, RecordedAt: "2026-12-20T09:30", FuelLevel: &quarter}); err == nil {
		t.Fatal("fuel_level sin fuel_bars debería fallar")
	} else {
		requireServiceCode(t, err, "fuel_bars_required")
	}
	if _, err := f.service.Create(ctx, f.noBars.ID, models.AutoMileageLogInput{Mileage: 100, RecordedAt: "2026-12-20T09:30"}); err != nil {
		t.Fatalf("auto sin barras puede registrar kilometraje sin nivel: %v", err)
	}
	level := 4.0
	if _, err := f.service.Create(ctx, f.electric.ID, models.AutoMileageLogInput{Mileage: 100, RecordedAt: "2026-12-20T09:30", FuelLevel: &level}); err == nil {
		t.Fatal("fuel_level en eléctrico debería fallar")
	} else {
		requireServiceCode(t, err, "capability_not_applicable")
	}
	if _, err := f.service.Create(ctx, f.bicycle.ID, models.AutoMileageLogInput{Mileage: 10, RecordedAt: "2026-12-20T09:30", FuelLevel: &level}); err == nil {
		t.Fatal("fuel_level en bici debería fallar")
	} else {
		requireServiceCode(t, err, "capability_not_applicable")
	}
}

func TestMileageOrdering(t *testing.T) {
	f := newMileageFixture(t)
	ctx := context.Background()
	full := 8.0

	first, err := f.service.Create(ctx, f.auto.ID, models.AutoMileageLogInput{Mileage: 15200, RecordedAt: "2026-12-20T09:30", FuelLevel: &full})
	if err != nil {
		t.Fatalf("crear primero: %v", err)
	}
	if _, err := f.service.Create(ctx, f.auto.ID, models.AutoMileageLogInput{Mileage: 15100, RecordedAt: "2026-12-21T09:30", FuelLevel: &full}); err == nil {
		t.Fatal("kilometraje menor a uno anterior debería fallar")
	} else {
		requireServiceCode(t, err, "mileage_out_of_order")
	}
	second, err := f.service.Create(ctx, f.auto.ID, models.AutoMileageLogInput{Mileage: 16000, RecordedAt: "2026-12-22T09:30", FuelLevel: &full})
	if err != nil {
		t.Fatalf("crear segundo: %v", err)
	}
	if _, err := f.service.Create(ctx, f.auto.ID, models.AutoMileageLogInput{Mileage: 16500, RecordedAt: "2026-12-21T12:00", FuelLevel: &full}); err == nil {
		t.Fatal("kilometraje mayor a un registro posterior debería fallar")
	} else {
		requireServiceCode(t, err, "mileage_out_of_order")
	}
	mid, err := f.service.Create(ctx, f.auto.ID, models.AutoMileageLogInput{Mileage: 15500, RecordedAt: "2026-12-21T12:00", FuelLevel: &full})
	if err != nil {
		t.Fatalf("crear intermedio: %v", err)
	}
	// Mismo fecha/hora que el primero: se desempata por id y debe ser >= 15200.
	if _, err := f.service.Create(ctx, f.auto.ID, models.AutoMileageLogInput{Mileage: 15150, RecordedAt: "2026-12-20T09:30", FuelLevel: &full}); err == nil {
		t.Fatal("mismo timestamp con valor anterior debería fallar")
	} else {
		requireServiceCode(t, err, "mileage_out_of_order")
	}

	total, err := f.service.List(ctx, f.auto.ID)
	if err != nil || len(total) != 3 {
		t.Fatalf("listar: %v len=%d", err, len(total))
	}
	_ = first
	_ = second
	_ = mid
}

func TestMileageUpdatePartialAndDelete(t *testing.T) {
	f := newMileageFixture(t)
	ctx := context.Background()
	level := 4.5
	created, err := f.service.Create(ctx, f.auto.ID, models.AutoMileageLogInput{Mileage: 15200, RecordedAt: "2026-12-20T09:30", FuelLevel: &level})
	if err != nil {
		t.Fatalf("crear: %v", err)
	}
	newMileage := int64(15400)
	updated, err := f.service.Update(ctx, f.auto.ID, created.ID, models.AutoMileageLogUpdateInput{Mileage: &newMileage})
	if err != nil {
		t.Fatalf("actualizar: %v", err)
	}
	if updated.Mileage != 15400 || updated.FuelLevel == nil || *updated.FuelLevel != 4.5 || *updated.FuelPercent != 56.25 {
		t.Fatalf("merge parcial inesperado: %+v", updated)
	}
	newLevel := 4.0
	updated, err = f.service.Update(ctx, f.auto.ID, created.ID, models.AutoMileageLogUpdateInput{FuelLevel: &newLevel})
	if err != nil {
		t.Fatalf("actualizar nivel: %v", err)
	}
	if *updated.FuelPercent != 50 {
		t.Fatalf("fuel_percent esperado 50, got %v", *updated.FuelPercent)
	}
	if err := f.service.Delete(ctx, f.auto.ID, created.ID); err != nil {
		t.Fatalf("eliminar: %v", err)
	}
	if err := f.service.Delete(ctx, f.auto.ID, created.ID); err == nil {
		t.Fatal("eliminar repetido debería fallar")
	} else if !errors.Is(err, ErrMileageLogNotFound) {
		t.Fatalf("error inesperado: %v", err)
	}
}

func TestAutoFuelBarsValidationAndInvariants(t *testing.T) {
	f := newMileageFixture(t)
	ctx := context.Background()

	one := int64(1)
	if _, err := f.autos.Create(ctx, 2024, "X", "Marca Demo", "white", "", "", "", "", "", models.AutoFuelTypeGasoline, models.VehicleTypeCar, &one); err == nil {
		t.Fatal("fuel_bars=1 debería fallar")
	} else {
		requireServiceCode(t, err, "fuel_bars_invalid")
	}
	twentyOne := int64(21)
	if _, err := f.autos.Create(ctx, 2024, "X", "Marca Demo", "white", "", "", "", "", "", models.AutoFuelTypeGasoline, models.VehicleTypeCar, &twentyOne); err == nil {
		t.Fatal("fuel_bars=21 debería fallar")
	} else {
		requireServiceCode(t, err, "fuel_bars_invalid")
	}
	eight := int64(8)
	if _, err := f.autos.Create(ctx, 2024, "X", "Marca Demo", "white", "", "", "", "", "", models.AutoFuelTypeElectric, models.VehicleTypeCar, &eight); err == nil {
		t.Fatal("fuel_bars en eléctrico debería fallar")
	} else {
		requireServiceCode(t, err, "capability_not_applicable")
	}
	if _, err := f.autos.Create(ctx, 2024, "X", "Marca Demo", "white", "", "", "", "", "", "", models.VehicleTypeBicycle, &eight); err == nil {
		t.Fatal("fuel_bars en bici debería fallar")
	} else {
		requireServiceCode(t, err, "capability_not_applicable")
	}

	level := 4.5
	if _, err := f.service.Create(ctx, f.auto.ID, models.AutoMileageLogInput{Mileage: 1000, RecordedAt: "2026-12-20T09:30", FuelLevel: &level}); err != nil {
		t.Fatalf("crear kilometraje: %v", err)
	}
	four := int64(4)
	if _, err := f.autos.Update(ctx, f.auto.ID, f.auto.Year, f.auto.Model, f.auto.Brand, f.auto.Color, f.auto.Icon, f.auto.Motor, f.auto.Chasis, f.auto.VIN, f.auto.Placa, f.auto.FuelType, f.auto.VehicleType, &four); err == nil {
		t.Fatal("bajar fuel_bars por debajo del máximo debería fallar")
	} else {
		requireServiceCode(t, err, "fuel_bars_below_recorded_level")
	}
	if _, err := f.autos.Update(ctx, f.auto.ID, f.auto.Year, f.auto.Model, f.auto.Brand, f.auto.Color, f.auto.Icon, f.auto.Motor, f.auto.Chasis, f.auto.VIN, f.auto.Placa, f.auto.FuelType, f.auto.VehicleType, nil); err == nil {
		t.Fatal("quitar fuel_bars con historial debería fallar")
	} else {
		var validation *ServiceValidationError
		if !errors.As(err, &validation) || validation.Code != "fuel_bars_in_use" || validation.Status != 409 {
			t.Fatalf("error esperado 409 fuel_bars_in_use, got %v", err)
		}
	}
	six := int64(6)
	updated, err := f.autos.Update(ctx, f.auto.ID, f.auto.Year, f.auto.Model, f.auto.Brand, f.auto.Color, f.auto.Icon, f.auto.Motor, f.auto.Chasis, f.auto.VIN, f.auto.Placa, f.auto.FuelType, f.auto.VehicleType, &six)
	if err != nil {
		t.Fatalf("subir fuel_bars: %v", err)
	}
	if updated.FuelBars == nil || *updated.FuelBars != 6 {
		t.Fatalf("fuel_bars: %v", updated.FuelBars)
	}
	items, err := f.service.List(ctx, f.auto.ID)
	if err != nil || len(items) != 1 || math.Abs(*items[0].FuelPercent-75) > 1e-9 {
		t.Fatalf("porcentaje recalculado: %v %+v", err, items)
	}
}
