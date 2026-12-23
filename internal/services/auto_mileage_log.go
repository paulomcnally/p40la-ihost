package services

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math"
	"os"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/paulomcnally/p40la-ihost/internal/models"
	"github.com/paulomcnally/p40la-ihost/internal/storage"
)

// Errors de los registros de kilometraje (SPEC-192).
var (
	ErrMileageLogNotFound         = errors.New("el registro de kilometraje no existe")
	ErrMileageLogOutOfOrder       = errors.New("el kilometraje no puede ser inferior a un registro anterior ni superior a uno posterior")
	ErrMileageFuelLevelRequired   = errors.New("el nivel de combustible es obligatorio")
	ErrMileageFuelBarsRequired    = errors.New("configurá las barras de combustible del vehículo")
	ErrMileageFuelLevelOutOfRange = errors.New("el nivel de combustible está fuera del rango configurado")
	ErrMileageFuelNotApplicable   = errors.New("el vehículo no registra nivel de combustible")
)

const autoMileageRecordedAtLayout = "2006-01-02T15:04"

// AutoMileageLogService contiene la lógica de negocio de los registros de
// kilometraje y su nivel de combustible (SPEC-192).
type AutoMileageLogService struct {
	storage *storage.AutoMileageLogStorage
	autos   *storage.AutoStorage
	photos  *EntityPhotoService
}

// NewAutoMileageLogService crea un nuevo AutoMileageLogService.
func NewAutoMileageLogService(st *storage.AutoMileageLogStorage, autos *storage.AutoStorage) *AutoMileageLogService {
	return &AutoMileageLogService{storage: st, autos: autos}
}

// SetPhotoService conecta el almacenamiento de fotos de los registros (SPEC-193).
func (s *AutoMileageLogService) SetPhotoService(photos *EntityPhotoService) {
	s.photos = photos
}

// List devuelve los registros de kilometraje de un auto con su porcentaje
// de combustible derivado.
func (s *AutoMileageLogService) List(ctx context.Context, autoID int64) ([]models.AutoMileageLog, error) {
	auto, err := s.requireAuto(ctx, autoID)
	if err != nil {
		return nil, err
	}
	items, err := s.storage.ListByAuto(ctx, autoID)
	if err != nil {
		return nil, err
	}
	for i := range items {
		items[i].FuelPercent = fuelPercent(items[i].FuelLevel, auto.FuelBars)
	}
	return items, nil
}

// Get devuelve un registro de kilometraje.
func (s *AutoMileageLogService) Get(ctx context.Context, autoID, id int64) (*models.AutoMileageLog, error) {
	auto, err := s.requireAuto(ctx, autoID)
	if err != nil {
		return nil, err
	}
	item, err := s.storage.GetByID(ctx, autoID, id)
	if err != nil {
		return nil, err
	}
	if item == nil {
		return nil, ErrMileageLogNotFound
	}
	item.FuelPercent = fuelPercent(item.FuelLevel, auto.FuelBars)
	return item, nil
}

// Create valida y crea un registro de kilometraje.
func (s *AutoMileageLogService) Create(ctx context.Context, autoID int64, input models.AutoMileageLogInput) (*models.AutoMileageLog, error) {
	auto, err := s.requireAuto(ctx, autoID)
	if err != nil {
		return nil, err
	}
	input.RecordedAt = strings.TrimSpace(input.RecordedAt)
	note, err := normalizeMileageNote(input.Note)
	if err != nil {
		return nil, err
	}
	input.Note = note
	if err := validateMileageLogFields(input.Mileage, input.RecordedAt); err != nil {
		return nil, err
	}
	if err := validateMileageFuel(auto, input.FuelLevel); err != nil {
		return nil, err
	}
	if err := s.validateOrder(ctx, autoID, input.RecordedAt, 0, input.Mileage); err != nil {
		return nil, err
	}
	created, err := s.storage.Create(ctx, autoID, input)
	if err != nil {
		return nil, err
	}
	created.FuelPercent = fuelPercent(created.FuelLevel, auto.FuelBars)
	return created, nil
}

// Update aplica un merge parcial y valida el registro.
func (s *AutoMileageLogService) Update(ctx context.Context, autoID, id int64, input models.AutoMileageLogUpdateInput) (*models.AutoMileageLog, error) {
	auto, err := s.requireAuto(ctx, autoID)
	if err != nil {
		return nil, err
	}
	current, err := s.storage.GetByID(ctx, autoID, id)
	if err != nil {
		return nil, err
	}
	if current == nil {
		return nil, ErrMileageLogNotFound
	}
	merged := models.AutoMileageLogInput{
		Mileage:    current.Mileage,
		RecordedAt: current.RecordedAt,
		FuelLevel:  current.FuelLevel,
		Note:       current.Note,
	}
	if input.Mileage != nil {
		merged.Mileage = *input.Mileage
	}
	if input.RecordedAt != nil {
		merged.RecordedAt = strings.TrimSpace(*input.RecordedAt)
	}
	if input.FuelLevel != nil {
		merged.FuelLevel = input.FuelLevel
	}
	if input.Note != nil {
		note, err := normalizeMileageNote(input.Note)
		if err != nil {
			return nil, err
		}
		merged.Note = note
	}
	if err := validateMileageLogFields(merged.Mileage, merged.RecordedAt); err != nil {
		return nil, err
	}
	if err := validateMileageFuel(auto, merged.FuelLevel); err != nil {
		return nil, err
	}
	if err := s.validateOrder(ctx, autoID, merged.RecordedAt, id, merged.Mileage); err != nil {
		return nil, err
	}
	updated, err := s.storage.Update(ctx, autoID, id, merged)
	if err != nil {
		return nil, err
	}
	if updated == nil {
		return nil, ErrMileageLogNotFound
	}
	updated.FuelPercent = fuelPercent(updated.FuelLevel, auto.FuelBars)
	return updated, nil
}

// Delete elimina un registro de kilometraje.
func (s *AutoMileageLogService) Delete(ctx context.Context, autoID, id int64) error {
	if _, err := s.requireAuto(ctx, autoID); err != nil {
		return err
	}
	ok, err := s.storage.Delete(ctx, autoID, id)
	if err != nil {
		return err
	}
	if !ok {
		return ErrMileageLogNotFound
	}
	if s.photos != nil {
		if err := s.photos.Delete(EntityPhotoMileageLog, id); err != nil {
			slog.Warn("no se pudo eliminar la foto del registro de kilometraje", "log_id", id, "error", err)
		}
	}
	return nil
}

// SavePhoto guarda o reemplaza la foto opcional de un registro de kilometraje.
func (s *AutoMileageLogService) SavePhoto(ctx context.Context, autoID, logID int64, reader io.Reader) (*models.AutoMileageLog, error) {
	auto, err := s.requireAuto(ctx, autoID)
	if err != nil {
		return nil, err
	}
	current, err := s.storage.GetByID(ctx, autoID, logID)
	if err != nil {
		return nil, err
	}
	if current == nil {
		return nil, ErrMileageLogNotFound
	}
	if s.photos == nil {
		return nil, fmt.Errorf("el almacenamiento de fotos no está configurado")
	}
	updatedAt, err := s.photos.Save(EntityPhotoMileageLog, logID, reader)
	if err != nil {
		return nil, err
	}
	updated, err := s.storage.UpdatePhoto(ctx, autoID, logID, &updatedAt)
	if err != nil {
		return nil, err
	}
	if updated == nil {
		return nil, ErrMileageLogNotFound
	}
	updated.FuelPercent = fuelPercent(updated.FuelLevel, auto.FuelBars)
	return updated, nil
}

// DeletePhoto elimina la foto opcional de un registro y limpia su marca.
func (s *AutoMileageLogService) DeletePhoto(ctx context.Context, autoID, logID int64) (*models.AutoMileageLog, error) {
	auto, err := s.requireAuto(ctx, autoID)
	if err != nil {
		return nil, err
	}
	current, err := s.storage.GetByID(ctx, autoID, logID)
	if err != nil {
		return nil, err
	}
	if current == nil {
		return nil, ErrMileageLogNotFound
	}
	if s.photos != nil {
		if err := s.photos.Delete(EntityPhotoMileageLog, logID); err != nil {
			return nil, err
		}
	}
	updated, err := s.storage.UpdatePhoto(ctx, autoID, logID, nil)
	if err != nil {
		return nil, err
	}
	if updated == nil {
		return nil, ErrMileageLogNotFound
	}
	updated.FuelPercent = fuelPercent(updated.FuelLevel, auto.FuelBars)
	return updated, nil
}

// PhotoPath devuelve la ruta de la foto del registro si existe.
func (s *AutoMileageLogService) PhotoPath(ctx context.Context, autoID, logID int64) (string, error) {
	if _, err := s.requireAuto(ctx, autoID); err != nil {
		return "", err
	}
	current, err := s.storage.GetByID(ctx, autoID, logID)
	if err != nil {
		return "", err
	}
	if current == nil {
		return "", ErrMileageLogNotFound
	}
	if s.photos == nil {
		return "", ErrEntityPhotoNotFound
	}
	path := s.photos.Path(EntityPhotoMileageLog, logID)
	if _, err := os.Stat(path); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "", ErrEntityPhotoNotFound
		}
		return "", fmt.Errorf("verificar foto del registro de kilometraje: %w", err)
	}
	return path, nil
}

// DeleteAutoPhotos elimina las fotos de los registros de kilometraje de un auto.
func (s *AutoMileageLogService) DeleteAutoPhotos(ctx context.Context, autoID int64) error {
	if s.photos == nil {
		return nil
	}
	items, err := s.storage.ListByAuto(ctx, autoID)
	if err != nil {
		return err
	}
	var firstErr error
	for _, item := range items {
		if err := s.photos.Delete(EntityPhotoMileageLog, item.ID); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}

func normalizeMileageNote(note *string) (*string, error) {
	if note == nil {
		return nil, nil
	}
	trimmed := strings.TrimSpace(*note)
	if trimmed == "" {
		return nil, nil
	}
	if utf8.RuneCountInString(trimmed) > models.MaxAutoMileageNoteLength {
		return nil, serviceBadRequest("invalid_request", "el comentario no puede superar los 1000 caracteres")
	}
	return &trimmed, nil
}

func (s *AutoMileageLogService) requireAuto(ctx context.Context, autoID int64) (*models.Auto, error) {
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

func validateMileageLogFields(mileage int64, recordedAt string) error {
	if mileage <= 0 {
		return serviceBadRequest("invalid_request", "el kilometraje debe ser un entero mayor que cero")
	}
	if _, err := time.Parse(autoMileageRecordedAtLayout, recordedAt); err != nil {
		return serviceBadRequest("invalid_request", "la fecha y hora deben tener formato YYYY-MM-DDTHH:MM")
	}
	return nil
}

func validateMileageFuel(auto *models.Auto, fuelLevel *float64) error {
	applicable := models.VehicleCapabilitiesFor(auto.VehicleType).FuelLogs && auto.FuelType != models.AutoFuelTypeElectric
	if fuelLevel == nil {
		if auto.FuelBars != nil {
			return serviceBadRequest("fuel_level_required", ErrMileageFuelLevelRequired.Error())
		}
		return nil
	}
	if !applicable {
		return serviceBadRequest("capability_not_applicable", ErrMileageFuelNotApplicable.Error())
	}
	if auto.FuelBars == nil {
		return serviceBadRequest("fuel_bars_required", ErrMileageFuelBarsRequired.Error())
	}
	value := *fuelLevel
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return serviceBadRequest("invalid_request", "el nivel de combustible debe ser un número finito")
	}
	if math.Abs(value*2-math.Round(value*2)) > 1e-9 {
		return serviceBadRequest("invalid_request", "el nivel de combustible debe ser múltiplo de 0.5")
	}
	if value < 1 || value > float64(*auto.FuelBars) {
		return serviceBadRequest("fuel_level_out_of_range",
			fmt.Sprintf("el nivel de combustible debe estar entre 1 y %d barras", *auto.FuelBars))
	}
	return nil
}

// validateOrder verifica que la secuencia ordenada por (recorded_at, id) sea
// no decreciente en mileage. id es 0 en el alta: el nuevo registro se ubica
// después de los existentes con la misma fecha/hora.
func (s *AutoMileageLogService) validateOrder(ctx context.Context, autoID int64, recordedAt string, id, mileage int64) error {
	orderID := id
	if orderID == 0 {
		orderID = math.MaxInt64
	}
	prev, err := s.storage.GetPrevious(ctx, autoID, recordedAt, orderID)
	if err != nil {
		return err
	}
	if prev != nil && mileage < prev.Mileage {
		return serviceBadRequest("mileage_out_of_order", ErrMileageLogOutOfOrder.Error())
	}
	next, err := s.storage.GetNext(ctx, autoID, recordedAt, orderID)
	if err != nil {
		return err
	}
	if next != nil && mileage > next.Mileage {
		return serviceBadRequest("mileage_out_of_order", ErrMileageLogOutOfOrder.Error())
	}
	return nil
}

func fuelPercent(fuelLevel *float64, fuelBars *int64) *float64 {
	if fuelLevel == nil || fuelBars == nil || *fuelBars <= 0 {
		return nil
	}
	value := math.Round((*fuelLevel/float64(*fuelBars))*100*100) / 100
	return &value
}
