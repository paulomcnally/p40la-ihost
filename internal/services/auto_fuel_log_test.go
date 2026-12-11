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

type fuelLogFixture struct {
	db           *sql.DB
	service      *AutoFuelLogService
	auto         *models.Auto
	electric     *models.Auto
	gasStation   *models.Institution
	otherStation *models.Institution
	currencyID   int64
}

func newFuelLogFixture(t *testing.T) *fuelLogFixture {
	t.Helper()
	database, err := db.OpenDB(":memory:", "../../migrations")
	if err != nil {
		t.Fatalf("abrir db de prueba: %v", err)
	}
	t.Cleanup(func() { database.Close() })

	ctx := context.Background()
	autoStorage := storage.NewAutoStorage(database)
	institutionStorage := storage.NewInstitutionStorage(database)
	categoryStorage := storage.NewInstitutionCategoryStorage(database)
	currencyStorage := storage.NewCurrencyStorage(database)

	auto, err := autoStorage.Create(ctx, 2024, "Hilux Demo", "Toyota Demo", "white", "vehicle", "", "", "", "DEMO-001", models.AutoFuelTypeDiesel, models.VehicleTypeCar)
	if err != nil {
		t.Fatalf("crear auto diésel: %v", err)
	}
	electric, err := autoStorage.Create(ctx, 2025, "Leaf Demo", "Nissan Demo", "blue", "vehicle", "", "", "", "DEMO-002", models.AutoFuelTypeElectric, models.VehicleTypeCar)
	if err != nil {
		t.Fatalf("crear auto eléctrico: %v", err)
	}

	gasCategory, err := categoryStorage.GetByKey(ctx, "gas_station")
	if err != nil || gasCategory == nil {
		t.Fatalf("categoría gas_station: %v", err)
	}
	workshopCategory, err := categoryStorage.GetByKey(ctx, "workshop")
	if err != nil || workshopCategory == nil {
		t.Fatalf("categoría workshop: %v", err)
	}
	gasStation, err := institutionStorage.Create(ctx, &models.Institution{
		Name:       "Estación Demo",
		CategoryID: &gasCategory.ID,
		Scope:      models.InstitutionScopeAuto,
	})
	if err != nil {
		t.Fatalf("crear gasolinera: %v", err)
	}
	otherStation, err := institutionStorage.Create(ctx, &models.Institution{
		Name:       "Taller Demo",
		CategoryID: &workshopCategory.ID,
		Scope:      models.InstitutionScopeAuto,
	})
	if err != nil {
		t.Fatalf("crear taller: %v", err)
	}

	service := NewAutoFuelLogService(
		storage.NewAutoFuelLogStorage(database),
		autoStorage,
		institutionStorage,
		currencyStorage,
	)
	return &fuelLogFixture{
		db:           database,
		service:      service,
		auto:         auto,
		electric:     electric,
		gasStation:   gasStation,
		otherStation: otherStation,
		currencyID:   1,
	}
}

func (f *fuelLogFixture) input() models.AutoFuelLogInput {
	return models.AutoFuelLogInput{
		FilledOn:      "2026-11-15",
		Quantity:      40,
		Unit:          models.AutoFuelUnitLiters,
		Amount:        45.5,
		CurrencyID:    f.currencyID,
		InstitutionID: f.gasStation.ID,
	}
}

func TestAutoFuelLogCreateDefaultsFuelTypeFromAuto(t *testing.T) {
	f := newFuelLogFixture(t)
	ctx := context.Background()

	item, err := f.service.Create(ctx, f.auto.ID, f.input())
	if err != nil {
		t.Fatalf("crear carga: %v", err)
	}
	if item.FuelType != models.AutoFuelTypeDiesel {
		t.Errorf("fuel_type: esperado diesel, got %q", item.FuelType)
	}
	if item.InstitutionName != "Estación Demo" {
		t.Errorf("institution_name: %q", item.InstitutionName)
	}
	if item.InstitutionID != f.gasStation.ID {
		t.Errorf("institution_id: %d", item.InstitutionID)
	}
}

func TestAutoFuelLogUpdateAndDelete(t *testing.T) {
	f := newFuelLogFixture(t)
	ctx := context.Background()

	item, err := f.service.Create(ctx, f.auto.ID, f.input())
	if err != nil {
		t.Fatalf("crear carga: %v", err)
	}
	amount := 50.0
	updated, err := f.service.Update(ctx, f.auto.ID, item.ID, models.AutoFuelLogUpdateInput{Amount: &amount})
	if err != nil {
		t.Fatalf("actualizar carga: %v", err)
	}
	if updated.Amount != 50 {
		t.Errorf("amount: %v", updated.Amount)
	}
	if updated.FuelType != models.AutoFuelTypeDiesel {
		t.Errorf("fuel_type se perdió: %q", updated.FuelType)
	}
	if err := f.service.Delete(ctx, f.auto.ID, item.ID); err != nil {
		t.Fatalf("eliminar carga: %v", err)
	}
	if _, err := f.service.Update(ctx, f.auto.ID, item.ID, models.AutoFuelLogUpdateInput{Amount: &amount}); !errors.Is(err, ErrFuelLogNotFound) {
		t.Fatalf("update tras borrar: %v", err)
	}
}

func TestAutoFuelLogRejectsElectricAndNonGasStation(t *testing.T) {
	f := newFuelLogFixture(t)
	ctx := context.Background()

	if _, err := f.service.Create(ctx, f.electric.ID, f.input()); !errors.Is(err, ErrFuelLogElectricVehicle) {
		t.Fatalf("auto eléctrico: %v", err)
	}
	input := f.input()
	input.InstitutionID = f.otherStation.ID
	if _, err := f.service.Create(ctx, f.auto.ID, input); !errors.Is(err, ErrFuelLogInstitution) {
		t.Fatalf("institución no gasolinera: %v", err)
	}
}

func TestAutoFuelLogValidations(t *testing.T) {
	f := newFuelLogFixture(t)
	ctx := context.Background()

	cases := []struct {
		name   string
		mutate func(*models.AutoFuelLogInput)
		want   error
	}{
		{"fecha", func(input *models.AutoFuelLogInput) { input.FilledOn = "15/11/2026" }, ErrFuelLogInvalidDate},
		{"tipo", func(input *models.AutoFuelLogInput) { input.FuelType = "nafta" }, ErrFuelLogInvalidFuelType},
		{"unidad", func(input *models.AutoFuelLogInput) { input.Unit = "kg" }, ErrFuelLogInvalidUnit},
		{"cantidad", func(input *models.AutoFuelLogInput) { input.Quantity = 0 }, ErrFuelLogInvalidQuantity},
		{"monto", func(input *models.AutoFuelLogInput) { input.Amount = 0 }, ErrFuelLogInvalidAmount},
		{"moneda", func(input *models.AutoFuelLogInput) { input.CurrencyID = 999 }, ErrFuelLogCurrencyNotFound},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			input := f.input()
			tc.mutate(&input)
			if _, err := f.service.Create(ctx, f.auto.ID, input); !errors.Is(err, tc.want) {
				t.Fatalf("esperado %v, got %v", tc.want, err)
			}
		})
	}
}

func TestInstitutionGasStationRequiresAutoScope(t *testing.T) {
	f := newFuelLogFixture(t)
	ctx := context.Background()
	categoryStorage := storage.NewInstitutionCategoryStorage(f.db)
	category, err := categoryStorage.GetByKey(ctx, "gas_station")
	if err != nil || category == nil {
		t.Fatalf("categoría gas_station: %v", err)
	}
	svc := NewInstitutionService(storage.NewInstitutionStorage(f.db))
	svc.SetCategoryStorage(categoryStorage)

	created, err := svc.Create(ctx, &models.Institution{Name: "Gasolinera Demo", CategoryID: &category.ID})
	if err != nil {
		t.Fatalf("crear gasolinera sin scope: %v", err)
	}
	if created.Scope != models.InstitutionScopeAuto {
		t.Errorf("scope: esperado auto, got %q", created.Scope)
	}
	_, err = svc.Create(ctx, &models.Institution{Name: "Gasolinera Casa", CategoryID: &category.ID, Scope: models.InstitutionScopeHome})
	if !errors.Is(err, ErrInstitutionGasStationScope) {
		t.Fatalf("gasolinera home: %v", err)
	}
}

func TestGasStationCategoryAndInstitutionDeleteProtection(t *testing.T) {
	f := newFuelLogFixture(t)
	ctx := context.Background()
	categoryStorage := storage.NewInstitutionCategoryStorage(f.db)
	category, err := categoryStorage.GetByKey(ctx, "gas_station")
	if err != nil || category == nil {
		t.Fatalf("categoría gas_station: %v", err)
	}
	categoryService := NewInstitutionCategoryService(categoryStorage)
	if err := categoryService.Delete(ctx, category.ID); !errors.Is(err, ErrSystemCategory) {
		t.Fatalf("borrar categoría: %v", err)
	}

	if _, err := f.service.Create(ctx, f.auto.ID, f.input()); err != nil {
		t.Fatalf("crear carga: %v", err)
	}
	institutionService := NewInstitutionService(storage.NewInstitutionStorage(f.db))
	if err := institutionService.Delete(ctx, f.gasStation.ID); !errors.Is(err, ErrInstitutionInUse) {
		t.Fatalf("borrar gasolinera con cargas: %v", err)
	}
}
