package services

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/paulomcnally/p40la-ihost/internal/models"
	"github.com/paulomcnally/p40la-ihost/internal/storage"
)

// Errors de las cargas de combustible (SPEC-175).
var (
	ErrFuelLogNotFound         = errors.New("la carga de combustible no existe")
	ErrFuelLogInstitution      = errors.New("la institución no es una gasolinera")
	ErrFuelLogElectricVehicle  = errors.New("un auto eléctrico no registra combustible")
	ErrFuelLogFuelTypeRequired = errors.New("el tipo de combustible es requerido")
	ErrFuelLogStationRequired  = errors.New("la gasolinera es requerida")
	ErrFuelLogCurrencyRequired = errors.New("la moneda es requerida")
	ErrFuelLogCurrencyNotFound = errors.New("la moneda no existe")
	ErrFuelLogInvalidDate      = errors.New("la fecha debe tener formato YYYY-MM-DD")
	ErrFuelLogInvalidFuelType  = errors.New("el tipo de combustible debe ser gasoline o diesel")
	ErrFuelLogInvalidUnit      = errors.New("la unidad debe ser liters o gallons")
	ErrFuelLogInvalidQuantity  = errors.New("la cantidad debe ser mayor que cero")
	ErrFuelLogInvalidAmount    = errors.New("el monto debe ser mayor que cero")
)

// AutoFuelLogService contiene la lógica de negocio de las cargas de combustible.
type AutoFuelLogService struct {
	storage      *storage.AutoFuelLogStorage
	autos        *storage.AutoStorage
	institutions *storage.InstitutionStorage
	currencies   *storage.CurrencyStorage
}

// NewAutoFuelLogService crea un nuevo AutoFuelLogService.
func NewAutoFuelLogService(
	st *storage.AutoFuelLogStorage,
	autos *storage.AutoStorage,
	institutions *storage.InstitutionStorage,
	currencies *storage.CurrencyStorage,
) *AutoFuelLogService {
	return &AutoFuelLogService{storage: st, autos: autos, institutions: institutions, currencies: currencies}
}

// List devuelve las cargas de un auto.
func (s *AutoFuelLogService) List(ctx context.Context, autoID int64) ([]models.AutoFuelLog, error) {
	if _, err := s.requireAuto(ctx, autoID); err != nil {
		return nil, err
	}
	return s.storage.ListByAuto(ctx, autoID)
}

// Create valida y crea una carga de combustible.
func (s *AutoFuelLogService) Create(ctx context.Context, autoID int64, input models.AutoFuelLogInput) (*models.AutoFuelLog, error) {
	auto, err := s.requireAuto(ctx, autoID)
	if err != nil {
		return nil, err
	}
	if err := ensureVehicleCapability(auto, "fuel_logs"); err != nil {
		return nil, err
	}
	if err := s.applyDefaults(ctx, auto, &input); err != nil {
		return nil, err
	}
	if err := s.validate(ctx, input, true); err != nil {
		return nil, err
	}
	return s.storage.Create(ctx, autoID, input)
}

// Update aplica un merge parcial y valida la carga.
func (s *AutoFuelLogService) Update(ctx context.Context, autoID, id int64, input models.AutoFuelLogUpdateInput) (*models.AutoFuelLog, error) {
	auto, err := s.requireAuto(ctx, autoID)
	if err != nil {
		return nil, err
	}
	current, err := s.storage.GetByID(ctx, autoID, id)
	if err != nil {
		return nil, err
	}
	if current == nil {
		return nil, ErrFuelLogNotFound
	}

	merged := models.AutoFuelLogInput{
		FilledOn:      current.FilledOn,
		FuelType:      current.FuelType,
		Quantity:      current.Quantity,
		Unit:          current.Unit,
		Amount:        current.Amount,
		CurrencyID:    current.CurrencyID,
		InstitutionID: current.InstitutionID,
	}
	if input.FilledOn != nil {
		merged.FilledOn = *input.FilledOn
	}
	if input.FuelType != nil {
		merged.FuelType = *input.FuelType
	}
	if input.Quantity != nil {
		merged.Quantity = *input.Quantity
	}
	if input.Unit != nil {
		merged.Unit = *input.Unit
	}
	if input.Amount != nil {
		merged.Amount = *input.Amount
	}
	if input.CurrencyID != nil {
		merged.CurrencyID = *input.CurrencyID
	}
	if input.InstitutionID != nil {
		merged.InstitutionID = *input.InstitutionID
	}

	// La categoría de la institución solo se revalida si cambia; así una carga
	// histórica sigue siendo editable si el proveedor cambió de categoría.
	validateInstitution := input.InstitutionID != nil && *input.InstitutionID != current.InstitutionID
	if err := s.applyDefaults(ctx, auto, &merged); err != nil {
		return nil, err
	}
	if err := s.validate(ctx, merged, validateInstitution); err != nil {
		return nil, err
	}
	updated, err := s.storage.Update(ctx, autoID, id, merged)
	if err != nil {
		return nil, err
	}
	if updated == nil {
		return nil, ErrFuelLogNotFound
	}
	return updated, nil
}

// Delete elimina una carga.
func (s *AutoFuelLogService) Delete(ctx context.Context, autoID, id int64) error {
	if _, err := s.requireAuto(ctx, autoID); err != nil {
		return err
	}
	ok, err := s.storage.Delete(ctx, autoID, id)
	if err != nil {
		return err
	}
	if !ok {
		return ErrFuelLogNotFound
	}
	return nil
}

func (s *AutoFuelLogService) requireAuto(ctx context.Context, autoID int64) (*models.Auto, error) {
	if autoID <= 0 {
		return nil, ErrAutoNotFound
	}
	auto, err := s.autos.GetByID(ctx, autoID)
	if err != nil {
		return nil, err
	}
	if auto == nil {
		return nil, ErrAutoNotFound
	}
	return auto, nil
}

func (s *AutoFuelLogService) applyDefaults(ctx context.Context, auto *models.Auto, input *models.AutoFuelLogInput) error {
	input.FilledOn = strings.TrimSpace(input.FilledOn)
	input.FuelType = strings.ToLower(strings.TrimSpace(input.FuelType))
	input.Unit = strings.ToLower(strings.TrimSpace(input.Unit))

	if auto.FuelType == models.AutoFuelTypeElectric {
		return ErrFuelLogElectricVehicle
	}
	if input.FuelType == "" {
		input.FuelType = auto.FuelType
	}
	if input.FuelType == "" {
		return ErrFuelLogFuelTypeRequired
	}
	if input.InstitutionID <= 0 {
		return ErrFuelLogStationRequired
	}
	if input.CurrencyID <= 0 {
		return ErrFuelLogCurrencyRequired
	}
	return nil
}

func (s *AutoFuelLogService) validate(ctx context.Context, input models.AutoFuelLogInput, validateInstitution bool) error {
	if _, err := time.Parse("2006-01-02", input.FilledOn); err != nil {
		return ErrFuelLogInvalidDate
	}
	if input.FuelType != models.AutoFuelTypeGasoline && input.FuelType != models.AutoFuelTypeDiesel {
		return ErrFuelLogInvalidFuelType
	}
	if input.Unit != models.AutoFuelUnitLiters && input.Unit != models.AutoFuelUnitGallons {
		return ErrFuelLogInvalidUnit
	}
	if input.Quantity <= 0 {
		return ErrFuelLogInvalidQuantity
	}
	if input.Amount <= 0 {
		return ErrFuelLogInvalidAmount
	}
	if input.CurrencyID <= 0 {
		return ErrFuelLogCurrencyRequired
	}
	currency, err := s.currencies.GetByID(ctx, input.CurrencyID)
	if err != nil {
		return err
	}
	if currency == nil {
		return ErrFuelLogCurrencyNotFound
	}
	if validateInstitution {
		institution, err := s.institutions.GetByID(ctx, input.InstitutionID)
		if err != nil {
			return err
		}
		if institution == nil {
			return ErrFuelLogInstitution
		}
		key, found, err := s.institutions.GetCategoryKey(ctx, input.InstitutionID)
		if err != nil {
			return err
		}
		if !found || key != "gas_station" || (institution.Scope != models.InstitutionScopeAuto && institution.Scope != models.InstitutionScopeBoth) {
			return ErrFuelLogInstitution
		}
	}
	return nil
}
