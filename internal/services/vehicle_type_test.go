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

func newVehicleTestDB(t *testing.T) *sql.DB {
	t.Helper()
	database, err := db.OpenDB(":memory:", "../../migrations")
	if err != nil {
		t.Fatalf("abrir db de prueba: %v", err)
	}
	t.Cleanup(func() { database.Close() })
	return database
}

func requireServiceCode(t *testing.T, err error, want string) {
	t.Helper()
	var validation *ServiceValidationError
	if !errors.As(err, &validation) {
		t.Fatalf("esperado ServiceValidationError %q, got %v", want, err)
	}
	if validation.Code != want {
		t.Fatalf("código esperado %q, got %q (%s)", want, validation.Code, validation.Message)
	}
}

func TestVehicleCapabilitiesMatrix(t *testing.T) {
	for _, vehicleType := range models.VehicleTypes {
		caps := models.VehicleCapabilitiesFor(vehicleType)
		motorized := vehicleType == models.VehicleTypeCar || vehicleType == models.VehicleTypeMotorcycle
		if caps.FuelLogs != motorized || caps.Insurance != motorized || caps.Inspection != motorized || caps.Plate != motorized {
			t.Fatalf("matriz inesperada para %s: %+v", vehicleType, caps)
		}
	}
	if !models.IsValidVehicleType("bicycle") || models.IsValidVehicleType("plane") {
		t.Fatal("validación del enum incorrecta")
	}
	if models.DefaultVehicleIcon(models.VehicleTypeEScooter) != "scooter" {
		t.Fatal("ícono por defecto de e_scooter incorrecto")
	}
}

func TestAutoServiceVehicleTypeBehaviors(t *testing.T) {
	database := newVehicleTestDB(t)
	svc := NewAutoService(storage.NewAutoStorage(database))
	ctx := context.Background()

	created, err := svc.Create(ctx, 2024, "Modelo Demo", "Marca Demo", "white", "", "", "", "", "", "", "", nil)
	if err != nil {
		t.Fatalf("crear sin tipo: %v", err)
	}
	if created.VehicleType != models.VehicleTypeCar {
		t.Fatalf("default esperado car, got %q", created.VehicleType)
	}

	bicycle, err := svc.Create(ctx, 2024, "Bici Demo", "Marca Demo", "blue", "", "", "", "", "", "", "bicycle", nil)
	if err != nil {
		t.Fatalf("crear bici: %v", err)
	}
	if bicycle.VehicleType != models.VehicleTypeBicycle || bicycle.Icon != "bicycle" {
		t.Fatalf("bici inesperada: %+v", bicycle)
	}

	if _, err := svc.Create(ctx, 2024, "X", "Marca Demo", "white", "", "", "", "", "", "", "plane", nil); err == nil {
		t.Fatal("el tipo desconocido debería fallar")
	} else {
		requireServiceCode(t, err, "vehicle_type_invalid")
	}

	if _, err := svc.Create(ctx, 2024, "X", "Marca Demo", "white", "", "", "", "", "", "gasoline", "bicycle", nil); err == nil {
		t.Fatal("el combustible en una bici debería fallar")
	} else {
		requireServiceCode(t, err, "capability_not_applicable")
	}

	preserved, err := svc.Update(ctx, bicycle.ID, 2024, "Bici Demo", "Marca Demo", "blue", "", "", "", "", "", "", "", nil)
	if err != nil {
		t.Fatalf("update sin tipo: %v", err)
	}
	if preserved.VehicleType != models.VehicleTypeBicycle {
		t.Fatalf("update debía conservar bicycle, got %q", preserved.VehicleType)
	}

	changed, err := svc.Update(ctx, bicycle.ID, 2024, "Bici Demo", "Marca Demo", "blue", "", "", "", "", "", "", "motorcycle", nil)
	if err != nil {
		t.Fatalf("cambiar tipo: %v", err)
	}
	if changed.VehicleType != models.VehicleTypeMotorcycle {
		t.Fatalf("tipo esperado motorcycle, got %q", changed.VehicleType)
	}

	if err := svc.Delete(ctx, bicycle.ID); err != nil {
		t.Fatalf("borrar sin dependencias: %v", err)
	}
	if err := svc.Delete(ctx, bicycle.ID); !errors.Is(err, ErrAutoNotFound) {
		t.Fatalf("segundo borrado debía ser ErrAutoNotFound, got %v", err)
	}
}

func TestAutoDeleteRejectsDependencies(t *testing.T) {
	database := newVehicleTestDB(t)
	svc := NewAutoService(storage.NewAutoStorage(database))
	ctx := context.Background()

	auto, err := svc.Create(ctx, 2024, "Modelo Demo", "Marca Demo", "white", "", "", "", "", "", "", "car", nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := database.Exec(`
		INSERT INTO auto_rentals (auto_id, start_date, end_date, daily_amount, currency_id)
		VALUES (?, '2026-12-01', '2026-12-02', 10, (SELECT id FROM currencies LIMIT 1))
	`, auto.ID); err != nil {
		t.Fatalf("sembrar alquiler: %v", err)
	}
	if err := svc.Delete(ctx, auto.ID); !errors.Is(err, ErrAutoHasDependencies) {
		t.Fatalf("esperado ErrAutoHasDependencies, got %v", err)
	}
	if _, err := database.Exec(`DELETE FROM auto_rentals WHERE auto_id = ?`, auto.ID); err != nil {
		t.Fatal(err)
	}
	if err := svc.Delete(ctx, auto.ID); err != nil {
		t.Fatalf("borrar tras limpiar dependencias: %v", err)
	}
}

func TestCapabilitiesBlockNewRecords(t *testing.T) {
	database := newVehicleTestDB(t)
	ctx := context.Background()
	autoStorage := storage.NewAutoStorage(database)

	car, err := autoStorage.Create(ctx, 2024, "Auto Demo", "Marca Demo", "white", "vehicle", "", "", "", "DEMO-001", "", models.VehicleTypeCar)
	if err != nil {
		t.Fatal(err)
	}
	bicycle, err := autoStorage.Create(ctx, 2024, "Bici Demo", "Marca Demo", "blue", "bicycle", "", "", "", "", "", models.VehicleTypeBicycle)
	if err != nil {
		t.Fatal(err)
	}

	fuel := NewAutoFuelLogService(nil, autoStorage, nil, nil)
	if _, err := fuel.Create(ctx, bicycle.ID, models.AutoFuelLogInput{}); err == nil {
		t.Fatal("la carga en bici debería fallar")
	} else {
		requireServiceCode(t, err, "capability_not_applicable")
	}
	if _, err := fuel.Create(ctx, car.ID, models.AutoFuelLogInput{}); err == nil {
		t.Fatal("la carga en auto debería fallar por validación, no por capacidad")
	} else {
		var validation *ServiceValidationError
		if errors.As(err, &validation) && validation.Code == "capability_not_applicable" {
			t.Fatal("un auto sí admite cargas de combustible")
		}
	}

	inspections := NewAutoInspectionService(nil, autoStorage, nil, nil, nil)
	if _, err := inspections.Create(ctx, bicycle.ID, models.AutoInspectionInput{}); err == nil {
		t.Fatal("la inspección en bici debería fallar")
	} else {
		requireServiceCode(t, err, "capability_not_applicable")
	}
	if _, err := inspections.Ignore(ctx, bicycle.ID, models.AutoInspectionIgnoreInput{}); err == nil {
		t.Fatal("ignorar inspección en bici debería fallar")
	} else {
		requireServiceCode(t, err, "capability_not_applicable")
	}

	insurance := NewAutoServiceService(nil)
	insurance.SetAutoStorage(autoStorage)
	if _, err := insurance.Create(ctx, bicycle.ID, 1, "full_cover", "POL-DEMO-001", "", "INS-DEMO-001"); err == nil {
		t.Fatal("la póliza en bici debería fallar")
	} else {
		requireServiceCode(t, err, "capability_not_applicable")
	}
	if available, err := insurance.ListAvailableServices(ctx, bicycle.ID); err != nil || len(available) != 0 {
		t.Fatalf("available-services de bici debe ser vacío: %v %+v", err, available)
	}

	claims := NewAutoClaimService(nil, autoStorage, nil, nil, nil)
	if _, err := claims.Create(ctx, bicycle.ID, models.AutoClaimInput{}); err == nil {
		t.Fatal("el reclamo en bici debería fallar")
	} else {
		requireServiceCode(t, err, "capability_not_applicable")
	}
}

func TestAlertsFilterByVehicleType(t *testing.T) {
	database := newVehicleTestDB(t)
	ctx := context.Background()
	autoStorage := storage.NewAutoStorage(database)

	if _, err := autoStorage.Create(ctx, 2024, "Auto Demo", "Marca Demo", "white", "vehicle", "", "", "", "DEMO-001", "", models.VehicleTypeCar); err != nil {
		t.Fatal(err)
	}
	if _, err := autoStorage.Create(ctx, 2024, "Bici Demo", "Marca Demo", "blue", "bicycle", "", "", "", "", "", models.VehicleTypeBicycle); err != nil {
		t.Fatal(err)
	}

	withoutInsurance, err := autoStorage.ListWithoutInsurance(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(withoutInsurance) != 1 || withoutInsurance[0].Brand != "Marca Demo" {
		t.Fatalf("alertas sin seguro esperadas solo del auto: %+v", withoutInsurance)
	}

	// Una póliza vencida del auto aparece; la de la bici queda filtrada.
	var currencyID int64
	if err := database.QueryRow(`SELECT id FROM currencies LIMIT 1`).Scan(&currencyID); err != nil {
		t.Fatal(err)
	}
	for _, autoID := range []int64{1, 2} {
		result, err := database.Exec(`
			INSERT INTO services (scope, auto_id, name, currency_id, frequency, suggested_amount, active, icon_key, billing_type, is_recurring, end_date)
			VALUES ('auto', ?, 'Seguro Demo', ?, 'yearly', 100, 1, 'insurance', 'fixed', 1, '2020-01-01')
		`, autoID, currencyID)
		if err != nil {
			t.Fatalf("sembrar servicio: %v", err)
		}
		serviceID, _ := result.LastInsertId()
		if _, err := database.Exec(`
			INSERT INTO auto_services (auto_id, service_id, coverage_type, policy_number, insurer_number)
			VALUES (?, ?, 'full_cover', 'POL-DEMO-001', 'INS-DEMO-001')
		`, autoID, serviceID); err != nil {
			t.Fatalf("sembrar póliza: %v", err)
		}
	}
	expired, err := autoStorage.ListWithExpiredInsurance(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(expired) != 1 {
		t.Fatalf("alertas vencidas esperadas solo del auto, got %+v", expired)
	}
}

func TestServiceScopeAutoRequiresInsuranceCapability(t *testing.T) {
	database := newVehicleTestDB(t)
	ctx := context.Background()
	autoStorage := storage.NewAutoStorage(database)
	serviceStorage := storage.NewServiceStorage(database)
	currencyStorage := storage.NewCurrencyStorage(database)
	billStorage := storage.NewBillStorage(database)
	homeStorage := storage.NewHomeStorage(database)
	svc := NewServiceService(serviceStorage, homeStorage, currencyStorage, billStorage)
	svc.SetAutoStores(autoStorage, storage.NewAutoServiceStorage(database))

	bicycle, err := autoStorage.Create(ctx, 2024, "Bici Demo", "Marca Demo", "blue", "bicycle", "", "", "", "", "", models.VehicleTypeBicycle)
	if err != nil {
		t.Fatal(err)
	}
	currencies, err := currencyStorage.List(ctx)
	if err != nil || len(currencies) == 0 {
		t.Fatal("monedas demo ausentes")
	}
	payload := func(autoID int64) *models.Service {
		return &models.Service{
			Scope:           models.ScopeAuto,
			AutoID:          &autoID,
			Name:            "Servicio Demo",
			CurrencyID:      currencies[0].ID,
			Frequency:       FrequencyYearly,
			SuggestedAmount: 10,
			Active:          false,
			IconKey:         "insurance",
			BillingType:     "fixed",
		}
	}
	if _, err := svc.Create(ctx, payload(bicycle.ID)); err == nil {
		t.Fatal("un servicio scope=auto sobre una bici debería fallar")
	} else {
		requireServiceCode(t, err, "capability_not_applicable")
	}

	// Un servicio existente de la bici se conserva y se puede editar sin
	// cambiar el vehículo.
	existing := payload(bicycle.ID)
	existing.WebhookUUID = "demo-webhook-0001"
	created, err := serviceStorage.CreateWithPolicy(ctx, existing, nil)
	if err != nil {
		t.Fatalf("sembrar servicio existente: %v", err)
	}
	if _, err := svc.Update(ctx, created); err != nil {
		t.Fatalf("editar un servicio existente de bici debe conservarse: %v", err)
	}
}

func TestChangingVehicleTypePreservesHistory(t *testing.T) {
	database := newVehicleTestDB(t)
	ctx := context.Background()
	autoStorage := storage.NewAutoStorage(database)
	autoServiceStorage := storage.NewAutoServiceStorage(database)
	serviceStorage := storage.NewServiceStorage(database)
	currencyStorage := storage.NewCurrencyStorage(database)
	svc := NewAutoService(autoStorage)

	auto, err := autoStorage.Create(ctx, 2024, "Auto Demo", "Marca Demo", "white", "vehicle", "", "", "", "DEMO-001", "", models.VehicleTypeCar)
	if err != nil {
		t.Fatal(err)
	}
	currencies, err := currencyStorage.List(ctx)
	if err != nil || len(currencies) == 0 {
		t.Fatal("monedas demo ausentes")
	}
	policy, err := serviceStorage.CreateWithPolicy(ctx, &models.Service{
		Scope:           models.ScopeAuto,
		AutoID:          &auto.ID,
		Name:            "Seguro Demo",
		CurrencyID:      currencies[0].ID,
		Frequency:       FrequencyYearly,
		SuggestedAmount: 100,
		Active:          false,
		IconKey:         "insurance",
		BillingType:     "fixed",
	}, &models.AutoServicePolicy{
		CoverageType:  "full_cover",
		PolicyNumber:  "POL-DEMO-001",
		InsurerNumber: "INS-DEMO-001",
	})
	if err != nil {
		t.Fatalf("crear póliza: %v", err)
	}

	updated, err := svc.Update(ctx, auto.ID, 2024, "Auto Demo", "Marca Demo", "white", "bicycle", "", "", "", "", "", "bicycle", nil)
	if err != nil {
		t.Fatalf("cambiar tipo con historia: %v", err)
	}
	if updated.VehicleType != models.VehicleTypeBicycle {
		t.Fatalf("tipo esperado bicycle, got %q", updated.VehicleType)
	}
	policies, err := autoServiceStorage.ListByAuto(ctx, auto.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(policies) != 1 || policies[0].ServiceID != policy.ID {
		t.Fatalf("la póliza histórica debe conservarse: %+v", policies)
	}
}
