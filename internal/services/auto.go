package services

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"strings"

	"github.com/paulomcnally/p40la-ihost/internal/models"
	"github.com/paulomcnally/p40la-ihost/internal/storage"
)

// AutoColors son los códigos canónicos de color admitidos para un auto
// (SPEC-118). Debe coincidir con frontend/src/constants/autoColors.ts.
var AutoColors = []string{
	"white",
	"black",
	"gray",
	"silver",
	"red",
	"blue",
	"green",
	"yellow",
	"orange",
	"brown",
	"beige",
	"gold",
	"burgundy",
	"light_blue",
	"pink",
	"purple",
}

var autoColorSet = func() map[string]struct{} {
	set := make(map[string]struct{}, len(AutoColors))
	for _, c := range AutoColors {
		set[c] = struct{}{}
	}
	return set
}()

// normalizeAutoColor valida el color contra la paleta canónica y devuelve el
// código en minúsculas. El color es obligatorio (SPEC-118 REQ-004).
func normalizeAutoColor(color string) (string, error) {
	color = strings.ToLower(strings.TrimSpace(color))
	if color == "" {
		return "", fmt.Errorf("el color es requerido")
	}
	if _, ok := autoColorSet[color]; !ok {
		return "", fmt.Errorf("el color no es válido")
	}
	return color, nil
}

// normalizeAutoFuelType valida el tipo de combustible del auto (SPEC-175).
// El vacío se conserva para autos legados creados antes de la migración 0070.
func normalizeAutoFuelType(fuelType string) (string, error) {
	fuelType = strings.ToLower(strings.TrimSpace(fuelType))
	switch fuelType {
	case "", models.AutoFuelTypeGasoline, models.AutoFuelTypeDiesel, models.AutoFuelTypeElectric:
		return fuelType, nil
	default:
		return "", fmt.Errorf("el tipo de combustible debe ser gasoline, diesel o electric")
	}
}

// normalizeAutoVehicleType valida el tipo de vehículo (SPEC-191). El vacío
// devuelve car; el update conserva el tipo actual antes de llamar acá.
func normalizeAutoVehicleType(vehicleType string) (string, error) {
	vehicleType = strings.ToLower(strings.TrimSpace(vehicleType))
	if vehicleType == "" {
		return models.VehicleTypeCar, nil
	}
	if !models.IsValidVehicleType(vehicleType) {
		return "", serviceBadRequest("vehicle_type_invalid", "el tipo de vehículo debe ser car, motorcycle, bicycle, e_scooter u other")
	}
	return vehicleType, nil
}

// capabilityNotApplicable devuelve un 400 estable cuando la operación no
// aplica al tipo de vehículo (SPEC-191 REQ-006).
func capabilityNotApplicable(capability string) error {
	return serviceBadRequest("capability_not_applicable",
		fmt.Sprintf("no aplica para este tipo de vehículo: %s", models.VehicleCapabilityLabel(capability)))
}

// validateFuelBars valida la cantidad de barras del indicador de combustible
// (SPEC-192). nil significa "no configurado".
func validateFuelBars(fuelBars *int64) error {
	if fuelBars == nil {
		return nil
	}
	if *fuelBars < models.AutoFuelBarsMin || *fuelBars > models.AutoFuelBarsMax {
		return serviceBadRequest("fuel_bars_invalid",
			fmt.Sprintf("las barras de combustible deben ser un entero entre %d y %d", models.AutoFuelBarsMin, models.AutoFuelBarsMax))
	}
	return nil
}

// fuelBarsApply indica si el vehículo puede configurar barras de combustible:
// requiere capacidad fuel_logs y un tipo de combustible distinto de electric.
func fuelBarsApply(vehicleType, fuelType string) bool {
	return models.VehicleCapabilitiesFor(vehicleType).FuelLogs && fuelType != models.AutoFuelTypeElectric
}

// ensureVehicleCapability valida una capacidad contra el tipo del auto.
func ensureVehicleCapability(auto *models.Auto, capability string) error {
	if auto == nil {
		return ErrAutoNotFound
	}
	caps := models.VehicleCapabilitiesFor(auto.VehicleType)
	var applies bool
	switch capability {
	case "fuel_logs":
		applies = caps.FuelLogs
	case "insurance":
		applies = caps.Insurance
	case "inspection":
		applies = caps.Inspection
	default:
		return nil
	}
	if !applies {
		return capabilityNotApplicable(capability)
	}
	return nil
}

// AutoFilesCleaner elimina los archivos asociados a un auto.
type AutoFilesCleaner interface {
	DeleteAutoFiles(autoID int64) error
}

// AutoMileagePhotoCleaner elimina las fotos de los registros de kilometraje
// de un auto (SPEC-193).
type AutoMileagePhotoCleaner interface {
	DeleteAutoPhotos(ctx context.Context, autoID int64) error
}

// AutoService contiene la lógica de negocio para autos.
type AutoService struct {
	storage       *storage.AutoStorage
	filesCleaner  AutoFilesCleaner
	mileagePhotos AutoMileagePhotoCleaner
	photos        *EntityPhotoService
}

// SetFilesCleaner configura la limpieza de adjuntos al eliminar un auto.
func (s *AutoService) SetFilesCleaner(cleaner AutoFilesCleaner) {
	s.filesCleaner = cleaner
}

// SetPhotoService conecta el almacenamiento de fotos del auto.
func (s *AutoService) SetPhotoService(photos *EntityPhotoService) {
	s.photos = photos
}

// SetMileagePhotoCleaner conecta la limpieza de fotos de kilometraje (SPEC-193).
func (s *AutoService) SetMileagePhotoCleaner(cleaner AutoMileagePhotoCleaner) {
	s.mileagePhotos = cleaner
}

// SavePhoto guarda la foto recortada y actualiza su versión.
func (s *AutoService) SavePhoto(ctx context.Context, id int64, reader io.Reader) (*models.Auto, error) {
	auto, err := s.storage.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if auto == nil {
		return nil, nil
	}
	if s.photos == nil {
		return nil, fmt.Errorf("el almacenamiento de fotos no está configurado")
	}
	updatedAt, err := s.photos.Save(EntityPhotoAuto, id, reader)
	if err != nil {
		return nil, err
	}
	return s.storage.UpdatePhoto(ctx, id, &updatedAt)
}

// DeletePhoto elimina la foto del auto y limpia su versión.
func (s *AutoService) DeletePhoto(ctx context.Context, id int64) (*models.Auto, error) {
	auto, err := s.storage.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if auto == nil {
		return nil, nil
	}
	if s.photos != nil {
		if err := s.photos.Delete(EntityPhotoAuto, id); err != nil {
			return nil, err
		}
	}
	return s.storage.UpdatePhoto(ctx, id, nil)
}

// PhotoPath devuelve la ruta de la foto del auto si existe.
func (s *AutoService) PhotoPath(ctx context.Context, id int64) (string, error) {
	auto, err := s.storage.GetByID(ctx, id)
	if err != nil {
		return "", err
	}
	if auto == nil {
		return "", ErrEntityPhotoNotFound
	}
	if s.photos == nil {
		return "", ErrEntityPhotoNotFound
	}
	path := s.photos.Path(EntityPhotoAuto, id)
	if _, err := os.Stat(path); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "", ErrEntityPhotoNotFound
		}
		return "", fmt.Errorf("verificar foto del auto: %w", err)
	}
	return path, nil
}

// NewAutoService crea un nuevo AutoService.
func NewAutoService(st *storage.AutoStorage) *AutoService {
	return &AutoService{storage: st}
}

// List devuelve todos los autos.
func (s *AutoService) List(ctx context.Context) ([]models.Auto, error) {
	return s.storage.List(ctx)
}

// GetByID busca un auto por ID.
func (s *AutoService) GetByID(ctx context.Context, id int64) (*models.Auto, error) {
	return s.storage.GetByID(ctx, id)
}

// Create crea un nuevo auto. motor, chasis, VIN y placa son opcionales.
func (s *AutoService) Create(ctx context.Context, year int64, model, brand, color, icon, motor, chasis, vin, placa, fuelType, vehicleType string, fuelBars *int64) (*models.Auto, error) {
	model = strings.TrimSpace(model)
	brand = strings.TrimSpace(brand)
	icon = strings.TrimSpace(icon)
	motor = strings.TrimSpace(motor)
	chasis = strings.TrimSpace(chasis)
	vin = strings.TrimSpace(vin)
	placa = strings.TrimSpace(placa)
	fuelType, err := normalizeAutoFuelType(fuelType)
	if err != nil {
		return nil, err
	}
	vehicleType, err = normalizeAutoVehicleType(vehicleType)
	if err != nil {
		return nil, err
	}
	if !models.VehicleCapabilitiesFor(vehicleType).FuelLogs && fuelType != "" {
		return nil, capabilityNotApplicable("fuel_logs")
	}
	if err := validateFuelBars(fuelBars); err != nil {
		return nil, err
	}
	if fuelBars != nil && !fuelBarsApply(vehicleType, fuelType) {
		return nil, capabilityNotApplicable("fuel_logs")
	}

	if model == "" {
		return nil, fmt.Errorf("el modelo es requerido")
	}
	if brand == "" {
		return nil, fmt.Errorf("la marca es requerida")
	}
	normalizedColor, err := normalizeAutoColor(color)
	if err != nil {
		return nil, err
	}
	if year < 1900 || year > 2100 {
		return nil, fmt.Errorf("el año debe estar entre 1900 y 2100")
	}
	if icon == "" {
		icon = models.DefaultVehicleIcon(vehicleType)
	}

	return s.storage.CreateWithFuelBars(ctx, year, model, brand, normalizedColor, icon, motor, chasis, vin, placa, fuelType, vehicleType, fuelBars)
}

// Update actualiza un auto existente. motor, chasis, VIN y placa son opcionales
// y pueden limpiarse enviando cadena vacía. Sin vehicle_type conserva el tipo
// actual (SPEC-191 REQ-005). fuel_bars nil limpia la configuración (SPEC-192).
func (s *AutoService) Update(ctx context.Context, id int64, year int64, model, brand, color, icon, motor, chasis, vin, placa, fuelType, vehicleType string, fuelBars *int64) (*models.Auto, error) {
	model = strings.TrimSpace(model)
	brand = strings.TrimSpace(brand)
	icon = strings.TrimSpace(icon)
	motor = strings.TrimSpace(motor)
	chasis = strings.TrimSpace(chasis)
	vin = strings.TrimSpace(vin)
	placa = strings.TrimSpace(placa)
	fuelType, err := normalizeAutoFuelType(fuelType)
	if err != nil {
		return nil, err
	}

	current, err := s.storage.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if current == nil {
		return nil, nil
	}

	vehicleType = strings.ToLower(strings.TrimSpace(vehicleType))
	if vehicleType == "" {
		vehicleType = current.VehicleType
	} else if !models.IsValidVehicleType(vehicleType) {
		return nil, serviceBadRequest("vehicle_type_invalid", "el tipo de vehículo debe ser car, motorcycle, bicycle, e_scooter u other")
	}
	if !models.VehicleCapabilitiesFor(vehicleType).FuelLogs && fuelType != "" {
		return nil, capabilityNotApplicable("fuel_logs")
	}
	if err := validateFuelBars(fuelBars); err != nil {
		return nil, err
	}
	if fuelBars != nil && !fuelBarsApply(vehicleType, fuelType) {
		return nil, capabilityNotApplicable("fuel_logs")
	}
	if fuelBars == nil {
		maxLevel, err := s.storage.MaxMileageFuelLevel(ctx, id)
		if err != nil {
			return nil, err
		}
		if maxLevel != nil {
			return nil, serviceConflict("fuel_bars_in_use", "no se pueden quitar las barras de combustible porque hay registros de nivel")
		}
	} else {
		maxLevel, err := s.storage.MaxMileageFuelLevel(ctx, id)
		if err != nil {
			return nil, err
		}
		if maxLevel != nil && float64(*fuelBars) < *maxLevel {
			return nil, serviceBadRequest("fuel_bars_below_recorded_level",
				fmt.Sprintf("las barras de combustible no pueden ser menores que el máximo nivel registrado (%g)", *maxLevel))
		}
	}

	if model == "" {
		return nil, fmt.Errorf("el modelo es requerido")
	}
	if brand == "" {
		return nil, fmt.Errorf("la marca es requerida")
	}
	normalizedColor, err := normalizeAutoColor(color)
	if err != nil {
		return nil, err
	}
	if year < 1900 || year > 2100 {
		return nil, fmt.Errorf("el año debe estar entre 1900 y 2100")
	}
	if icon == "" {
		icon = models.DefaultVehicleIcon(vehicleType)
	}

	return s.storage.UpdateWithFuelBars(ctx, id, year, model, brand, normalizedColor, icon, motor, chasis, vin, placa, fuelType, vehicleType, fuelBars)
}

// Delete elimina un auto y sus archivos adjuntos (SPEC-124). Rechaza el
// borrado con dependencias (SPEC-191 REQ-012).
func (s *AutoService) Delete(ctx context.Context, id int64) error {
	hasDeps, err := s.storage.HasDependencies(ctx, id)
	if err != nil {
		return err
	}
	if hasDeps {
		return ErrAutoHasDependencies
	}
	existing, err := s.storage.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if existing == nil {
		return ErrAutoNotFound
	}
	if s.mileagePhotos != nil {
		if err := s.mileagePhotos.DeleteAutoPhotos(ctx, id); err != nil {
			slog.Warn("no se pudieron eliminar las fotos de kilometraje del auto", "auto_id", id, "error", err)
		}
	}
	deleted, err := s.storage.Delete(ctx, id)
	if err != nil {
		return err
	}
	if !deleted {
		return ErrAutoNotFound
	}
	if s.filesCleaner != nil {
		if err := s.filesCleaner.DeleteAutoFiles(id); err != nil {
			slog.Warn("no se pudieron eliminar los adjuntos del auto", "auto_id", id, "error", err)
		}
	}
	if s.photos != nil {
		if err := s.photos.Delete(EntityPhotoAuto, id); err != nil {
			slog.Warn("no se pudo eliminar la foto del auto", "auto_id", id, "error", err)
		}
	}
	return nil
}
