package services

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/paulomcnally/p40la-ihost/internal/analyzers"
	"github.com/paulomcnally/p40la-ihost/internal/models"
	"github.com/paulomcnally/p40la-ihost/internal/storage"
)

const institutionCategoryGasStation = "gas_station"

// ErrInstitutionInUse indica que la institución tiene registros asociados.
var ErrInstitutionInUse = errors.New("la institución tiene registros asociados")

// ErrInstitutionGasStationScope indica que una gasolinera solo puede ser de auto.
var ErrInstitutionGasStationScope = errors.New("las gasolineras solo pueden tener ámbito auto")

type InstitutionService struct {
	instStorage *storage.InstitutionStorage
	categories  *storage.InstitutionCategoryStorage
}

func NewInstitutionService(instStorage *storage.InstitutionStorage) *InstitutionService {
	return &InstitutionService{instStorage: instStorage}
}

// SetCategoryStorage inyecta el storage de categorías para validar
// gasolineras (SPEC-175). No cambia la firma del constructor.
func (s *InstitutionService) SetCategoryStorage(categories *storage.InstitutionCategoryStorage) {
	s.categories = categories
}

// categoryKey devuelve la clave de la categoría o vacío si no hay categoría.
func (s *InstitutionService) categoryKey(ctx context.Context, categoryID *int64) (string, error) {
	if categoryID == nil || s.categories == nil {
		return "", nil
	}
	category, err := s.categories.GetByID(ctx, *categoryID)
	if err != nil {
		return "", err
	}
	if category == nil {
		return "", fmt.Errorf("la categoría no existe")
	}
	return category.Key, nil
}

// validateGasStationScope exige ámbito auto para la categoría Gasolineras.
func validateGasStationScope(key, scope string) error {
	if key != institutionCategoryGasStation {
		return nil
	}
	if scope == "" {
		return nil
	}
	if scope != models.InstitutionScopeAuto {
		return ErrInstitutionGasStationScope
	}
	return nil
}

func (s *InstitutionService) List(ctx context.Context, scope *string) ([]models.Institution, error) {
	return s.instStorage.List(ctx, scope)
}

func normalizeInstitutionScope(scope string) (string, error) {
	switch scope {
	case "":
		return models.InstitutionScopeBoth, nil
	case models.InstitutionScopeHome, models.InstitutionScopeAuto, models.InstitutionScopeBoth:
		return scope, nil
	default:
		return "", fmt.Errorf("el ámbito de la institución debe ser home, auto o both")
	}
}

func (s *InstitutionService) GetByID(ctx context.Context, id int64) (*models.Institution, error) {
	return s.instStorage.GetByID(ctx, id)
}

func (s *InstitutionService) Create(ctx context.Context, inst *models.Institution) (*models.Institution, error) {
	inst.Name = strings.TrimSpace(inst.Name)
	if inst.Name == "" {
		return nil, fmt.Errorf("el nombre de la institución es requerido")
	}
	key, err := s.categoryKey(ctx, inst.CategoryID)
	if err != nil {
		return nil, err
	}
	rawScope := strings.TrimSpace(inst.Scope)
	if key == institutionCategoryGasStation && rawScope == "" {
		rawScope = models.InstitutionScopeAuto
	}
	scope, err := normalizeInstitutionScope(rawScope)
	if err != nil {
		return nil, err
	}
	if err := validateGasStationScope(key, scope); err != nil {
		return nil, err
	}
	inst.Scope = scope
	return s.instStorage.Create(ctx, inst)
}

func (s *InstitutionService) Update(ctx context.Context, inst *models.Institution) (*models.Institution, error) {
	inst.Name = strings.TrimSpace(inst.Name)
	if inst.Name == "" {
		return nil, fmt.Errorf("el nombre de la institución es requerido")
	}
	current, err := s.instStorage.GetByID(ctx, inst.ID)
	if err != nil {
		return nil, err
	}
	if current == nil {
		return nil, nil
	}
	if inst.CategoryID == nil {
		inst.CategoryID = current.CategoryID
	}
	if strings.TrimSpace(inst.Scope) == "" {
		inst.Scope = current.Scope
	}
	key, err := s.categoryKey(ctx, inst.CategoryID)
	if err != nil {
		return nil, err
	}
	if key == institutionCategoryGasStation && strings.TrimSpace(inst.Scope) == "" {
		inst.Scope = models.InstitutionScopeAuto
	}
	scope, err := normalizeInstitutionScope(strings.TrimSpace(inst.Scope))
	if err != nil {
		return nil, err
	}
	if err := validateGasStationScope(key, scope); err != nil {
		return nil, err
	}
	inst.Scope = scope
	return s.instStorage.Update(ctx, inst)
}

func (s *InstitutionService) Delete(ctx context.Context, id int64) error {
	if err := s.instStorage.Delete(ctx, id); err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "foreign key") {
			return ErrInstitutionInUse
		}
		return err
	}
	return nil
}

func (s *InstitutionService) SetAnalyzers(ctx context.Context, institutionID int64, analyzerIDs []string) error {
	for _, aid := range analyzerIDs {
		if _, ok := analyzers.Get(aid); !ok {
			return fmt.Errorf("analyzer %q no está registrado", aid)
		}
	}
	return s.instStorage.SetAnalyzers(ctx, institutionID, analyzerIDs)
}

func (s *InstitutionService) GetAnalyzers(ctx context.Context, institutionID int64) ([]models.InstitutionAnalyzer, error) {
	return s.instStorage.GetAnalyzers(ctx, institutionID)
}
