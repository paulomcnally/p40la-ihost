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

// ErrHomeHasActiveRental indica que no se puede cambiar el uso de una vivienda
// mientras tenga un contrato o una reserva activa (SPEC-143).
var ErrHomeHasActiveRental = errors.New("la vivienda tiene un alquiler o reserva activa")

// ErrInvalidHomeUsage indica un valor de uso no permitido (SPEC-143).
var ErrInvalidHomeUsage = errors.New("uso inválido")

// ErrResidentialNotFound indica que el residencial asignado no existe (SPEC-180).
var ErrResidentialNotFound = errors.New("residencial no encontrado")

// HomeRentalGuard consulta el estado de alquiler de una vivienda. Lo implementa
// el módulo realestate.rental y lo inyecta main.go (SPEC-143).
type HomeRentalGuard interface {
	HasActiveRental(ctx context.Context, homeID int64) (bool, error)
}

// HomeService contiene la lógica de negocio para hogares.
type HomeService struct {
	storage     *storage.HomeStorage
	rentalGuard HomeRentalGuard
	photos      *EntityPhotoService
}

// NewHomeService crea un nuevo HomeService.
func NewHomeService(st *storage.HomeStorage) *HomeService {
	return &HomeService{storage: st}
}

// SetRentalGuard conecta el guard de alquileres (SPEC-143).
func (s *HomeService) SetRentalGuard(guard HomeRentalGuard) {
	s.rentalGuard = guard
}

// SetPhotoService conecta el almacenamiento de fotos de la casa.
func (s *HomeService) SetPhotoService(photos *EntityPhotoService) {
	s.photos = photos
}

// SavePhoto guarda la foto recortada y actualiza su versión.
func (s *HomeService) SavePhoto(ctx context.Context, id int64, reader io.Reader) (*models.Home, error) {
	home, err := s.storage.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if home == nil {
		return nil, nil
	}
	if s.photos == nil {
		return nil, fmt.Errorf("el almacenamiento de fotos no está configurado")
	}
	updatedAt, err := s.photos.Save(EntityPhotoHome, id, reader)
	if err != nil {
		return nil, err
	}
	return s.storage.UpdatePhoto(ctx, id, &updatedAt)
}

// DeletePhoto elimina la foto de la casa y limpia su versión.
func (s *HomeService) DeletePhoto(ctx context.Context, id int64) (*models.Home, error) {
	home, err := s.storage.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if home == nil {
		return nil, nil
	}
	if s.photos != nil {
		if err := s.photos.Delete(EntityPhotoHome, id); err != nil {
			return nil, err
		}
	}
	return s.storage.UpdatePhoto(ctx, id, nil)
}

// PhotoPath devuelve la ruta de la foto de la casa si existe.
func (s *HomeService) PhotoPath(ctx context.Context, id int64) (string, error) {
	home, err := s.storage.GetByID(ctx, id)
	if err != nil {
		return "", err
	}
	if home == nil {
		return "", ErrEntityPhotoNotFound
	}
	if s.photos == nil {
		return "", ErrEntityPhotoNotFound
	}
	path := s.photos.Path(EntityPhotoHome, id)
	if _, err := os.Stat(path); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "", ErrEntityPhotoNotFound
		}
		return "", fmt.Errorf("verificar foto del hogar: %w", err)
	}
	return path, nil
}

// List devuelve todos los hogares activos.
func (s *HomeService) List(ctx context.Context) ([]models.Home, error) {
	return s.storage.List(ctx)
}

// GetByID busca un hogar por ID.
func (s *HomeService) GetByID(ctx context.Context, id int64) (*models.Home, error) {
	return s.storage.GetByID(ctx, id)
}

// Count devuelve la cantidad de hogares activos.
func (s *HomeService) Count(ctx context.Context) (int64, error) {
	return s.storage.Count(ctx)
}

// Create crea un nuevo hogar.
func (s *HomeService) Create(ctx context.Context, name, address string, usage ...string) (*models.Home, error) {
	normalized := models.HomeUsageRental
	if len(usage) > 0 {
		var err error
		normalized, err = normalizeHomeUsage(usage[0])
		if err != nil {
			return nil, err
		}
	}
	return s.CreateWithResidential(ctx, name, address, normalized, nil)
}

// CreateWithResidential crea un hogar con su residencial opcional (SPEC-180).
func (s *HomeService) CreateWithResidential(ctx context.Context, name, address, usage string, residentialID *int64) (*models.Home, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, fmt.Errorf("el nombre del hogar es requerido")
	}
	normalized, err := normalizeHomeUsage(usage)
	if err != nil {
		return nil, err
	}
	if err := s.validateResidential(ctx, residentialID); err != nil {
		return nil, err
	}
	return s.storage.CreateWithResidential(ctx, name, strings.TrimSpace(address), normalized, residentialID)
}

// Update actualiza un hogar existente conservando su residencial.
func (s *HomeService) Update(ctx context.Context, id int64, name, address string, usage ...string) (*models.Home, error) {
	current, err := s.storage.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if current == nil {
		return nil, nil
	}
	normalized := current.Usage
	if len(usage) > 0 && usage[0] != "" {
		normalized, err = normalizeHomeUsage(usage[0])
		if err != nil {
			return nil, err
		}
	}
	return s.UpdateWithResidential(ctx, id, name, address, normalized, current.ResidentialID)
}

// UpdateWithResidential actualiza un hogar y su residencial (SPEC-180). Si no
// se indica uso, conserva el actual.
func (s *HomeService) UpdateWithResidential(ctx context.Context, id int64, name, address string, usage string, residentialID *int64) (*models.Home, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, fmt.Errorf("el nombre del hogar es requerido")
	}

	current, err := s.storage.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if current == nil {
		return nil, nil
	}

	normalized := current.Usage
	if usage != "" {
		normalized, err = normalizeHomeUsage(usage)
		if err != nil {
			return nil, err
		}
	}
	if err := s.validateResidential(ctx, residentialID); err != nil {
		return nil, err
	}

	// Cambiar el uso fuera de «rental» mientras hay contrato o reserva activa
	// dejaría datos contradictorios (ADR-003).
	if normalized != models.HomeUsageRental && normalized != current.Usage && s.rentalGuard != nil {
		active, err := s.rentalGuard.HasActiveRental(ctx, id)
		if err != nil {
			return nil, err
		}
		if active {
			return nil, ErrHomeHasActiveRental
		}
	}

	return s.storage.UpdateWithResidential(ctx, id, name, strings.TrimSpace(address), normalized, residentialID)
}

// validateResidential verifica que el residencial exista cuando se asigna.
func (s *HomeService) validateResidential(ctx context.Context, residentialID *int64) error {
	if residentialID == nil || *residentialID <= 0 {
		return nil
	}
	exists, err := s.storage.ResidentialExists(ctx, *residentialID)
	if err != nil {
		return err
	}
	if !exists {
		return ErrResidentialNotFound
	}
	return nil
}

// Delete elimina lógicamente un hogar y su foto.
func (s *HomeService) Delete(ctx context.Context, id int64) error {
	if err := s.storage.SoftDelete(ctx, id); err != nil {
		return err
	}
	if s.photos != nil {
		if err := s.photos.Delete(EntityPhotoHome, id); err != nil {
			slog.Warn("no se pudo eliminar la foto del hogar", "home_id", id, "error", err)
		}
	}
	return nil
}

// Reorder persiste el orden de los hogares según el array de IDs recibido.
func (s *HomeService) Reorder(ctx context.Context, ids []int64) error {
	if len(ids) == 0 {
		return fmt.Errorf("la lista de IDs es requerida")
	}
	seen := make(map[int64]bool, len(ids))
	for _, id := range ids {
		if seen[id] {
			return fmt.Errorf("ID duplicado en la lista: %d", id)
		}
		seen[id] = true
	}
	return s.storage.Reorder(ctx, ids)
}

// normalizeHomeUsage valida y normaliza el uso de una vivienda. Vacío equivale
// a «rental», el estado inicial de toda casa nueva.
func normalizeHomeUsage(usage string) (string, error) {
	usage = strings.ToLower(strings.TrimSpace(usage))
	if usage == "" {
		return models.HomeUsageRental, nil
	}
	for _, valid := range models.HomeUsages {
		if usage == valid {
			return usage, nil
		}
	}
	return "", fmt.Errorf("%w: %s", ErrInvalidHomeUsage, usage)
}
