package services

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/paulomcnally/p40la-ihost/internal/models"
	"github.com/paulomcnally/p40la-ihost/internal/storage"
)

// AutoInspectionService contiene la lógica de negocio de las inspecciones
// mecánicas (SPEC-124).
type AutoInspectionService struct {
	storage      *storage.AutoInspectionStorage
	autos        *storage.AutoStorage
	institutions *storage.InstitutionStorage
	currencies   *storage.CurrencyStorage
	attachments  *AutoAttachmentService
	now          func() time.Time
}

// NewAutoInspectionService crea un nuevo AutoInspectionService.
func NewAutoInspectionService(
	st *storage.AutoInspectionStorage,
	autos *storage.AutoStorage,
	institutions *storage.InstitutionStorage,
	currencies *storage.CurrencyStorage,
	attachments *AutoAttachmentService,
) *AutoInspectionService {
	return &AutoInspectionService{
		storage:      st,
		autos:        autos,
		institutions: institutions,
		currencies:   currencies,
		attachments:  attachments,
		now:          time.Now,
	}
}

// List devuelve las inspecciones de un auto y su cronograma calculado.
func (s *AutoInspectionService) List(ctx context.Context, autoID int64) (*models.AutoInspectionList, error) {
	auto, err := s.requireAuto(ctx, autoID)
	if err != nil {
		return nil, err
	}

	items, err := s.storage.ListByAuto(ctx, autoID)
	if err != nil {
		return nil, err
	}
	if err := s.attachFiles(ctx, autoID, items); err != nil {
		return nil, err
	}

	approved, err := s.storage.YearsByResult(ctx, autoID, models.InspectionResultApproved)
	if err != nil {
		return nil, err
	}
	rejected, err := s.storage.YearsByResult(ctx, autoID, models.InspectionResultRejected)
	if err != nil {
		return nil, err
	}
	ignored, err := s.storage.YearsByResult(ctx, autoID, models.InspectionResultIgnored)
	if err != nil {
		return nil, err
	}
	schedule := BuildInspectionSchedule(auto.Year, approved, rejected, ignored, s.now())

	return &models.AutoInspectionList{Items: items, Schedule: schedule}, nil
}

// Get devuelve una inspección con sus adjuntos.
func (s *AutoInspectionService) Get(ctx context.Context, autoID, id int64) (*models.AutoInspectionDetail, error) {
	if _, err := s.requireAuto(ctx, autoID); err != nil {
		return nil, err
	}
	return s.get(ctx, autoID, id)
}

// Create registra una inspección mecánica.
func (s *AutoInspectionService) Create(ctx context.Context, autoID int64, input models.AutoInspectionInput) (*models.AutoInspectionDetail, error) {
	auto, err := s.requireAuto(ctx, autoID)
	if err != nil {
		return nil, err
	}
	if err := ensureVehicleCapability(auto, "inspection"); err != nil {
		return nil, err
	}
	if err := s.validate(ctx, auto, &input); err != nil {
		return nil, err
	}

	created, err := s.storage.Create(
		ctx, autoID, input.PerformedAt, input.InspectionYear, input.InstitutionID, input.Result, input.Notes,
		input.Amount, input.CurrencyID,
	)
	if err != nil {
		return nil, err
	}
	return s.get(ctx, autoID, created.ID)
}

// Ignore registra un año como inspección ignorada (SPEC-169).
func (s *AutoInspectionService) Ignore(ctx context.Context, autoID int64, input models.AutoInspectionIgnoreInput) (*models.AutoInspectionDetail, error) {
	auto, err := s.requireAuto(ctx, autoID)
	if err != nil {
		return nil, err
	}
	if err := ensureVehicleCapability(auto, "inspection"); err != nil {
		return nil, err
	}

	minYear := auto.Year + 2
	currentYear := int64(s.now().Year())
	if input.InspectionYear < minYear {
		return nil, fmt.Errorf("el año de inspección no puede ser anterior a %d", minYear)
	}
	if input.InspectionYear > currentYear {
		return nil, fmt.Errorf("el año de inspección no puede ser posterior a %d", currentYear)
	}

	approved, err := s.storage.HasApprovedYear(ctx, autoID, input.InspectionYear)
	if err != nil {
		return nil, err
	}
	if approved {
		return nil, fmt.Errorf("%w: el año %d", ErrInspectionYearApproved, input.InspectionYear)
	}

	ignored, err := s.storage.IgnoredExists(ctx, autoID, input.InspectionYear)
	if err != nil {
		return nil, err
	}
	if ignored {
		return nil, fmt.Errorf("%w: el año %d", ErrInspectionIgnoredExists, input.InspectionYear)
	}

	created, err := s.storage.CreateIgnored(ctx, autoID, input.InspectionYear, strings.TrimSpace(input.Reason))
	if err != nil {
		if errors.Is(err, storage.ErrInspectionIgnoredConflict) {
			return nil, fmt.Errorf("%w: el año %d", ErrInspectionIgnoredExists, input.InspectionYear)
		}
		return nil, err
	}
	return s.get(ctx, autoID, created.ID)
}

// Update actualiza una inspección mecánica.
func (s *AutoInspectionService) Update(ctx context.Context, autoID, id int64, input models.AutoInspectionInput) (*models.AutoInspectionDetail, error) {
	auto, err := s.requireAuto(ctx, autoID)
	if err != nil {
		return nil, err
	}
	current, err := s.storage.GetByID(ctx, autoID, id)
	if err != nil {
		return nil, err
	}
	if current == nil {
		return nil, ErrInspectionNotFound
	}
	if current.Result == models.InspectionResultIgnored {
		return nil, ErrInspectionIgnoredReadOnly
	}
	if err := s.validate(ctx, auto, &input); err != nil {
		return nil, err
	}

	exists, err := s.storage.Update(
		ctx, autoID, id, input.PerformedAt, input.InspectionYear, input.InstitutionID, input.Result, input.Notes,
		input.Amount, input.CurrencyID,
	)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, ErrInspectionNotFound
	}
	return s.get(ctx, autoID, id)
}

// Delete elimina una inspección y sus adjuntos.
func (s *AutoInspectionService) Delete(ctx context.Context, autoID, id int64) error {
	if _, err := s.requireAuto(ctx, autoID); err != nil {
		return err
	}
	exists, err := s.storage.Delete(ctx, autoID, id)
	if err != nil {
		return err
	}
	if !exists {
		return ErrInspectionNotFound
	}
	return s.attachments.DeleteByOwner(ctx, autoID, models.AutoAttachmentOwnerInspection, id)
}

// Alerts devuelve el estado de inspección de todos los autos.
func (s *AutoInspectionService) Alerts(ctx context.Context) ([]models.AutoInspectionAlert, error) {
	autos, err := s.autos.List(ctx)
	if err != nil {
		return nil, err
	}
	approvedYears, err := s.storage.ApprovedYearsByAuto(ctx)
	if err != nil {
		return nil, err
	}
	ignoredYears, err := s.storage.IgnoredYearsByAuto(ctx)
	if err != nil {
		return nil, err
	}

	alerts := make([]models.AutoInspectionAlert, 0, len(autos))
	for _, auto := range autos {
		if !models.VehicleCapabilitiesFor(auto.VehicleType).Inspection {
			continue
		}
		schedule := BuildInspectionSchedule(auto.Year, approvedYears[auto.ID], nil, ignoredYears[auto.ID], s.now())
		alerts = append(alerts, models.AutoInspectionAlert{
			AutoID:       auto.ID,
			NextDueYear:  schedule.NextDueYear,
			NextDueDate:  schedule.NextDueDate,
			Status:       schedule.Status,
			DaysUntilDue: schedule.DaysUntilDue,
		})
	}
	return alerts, nil
}

func (s *AutoInspectionService) validate(ctx context.Context, auto *models.Auto, input *models.AutoInspectionInput) error {
	performedAt, err := parseDateOnly(strings.TrimSpace(input.PerformedAt))
	if err != nil {
		return err
	}
	if isFutureDate(performedAt, s.now()) {
		return fmt.Errorf("la fecha de la inspección no puede ser futura")
	}
	if input.Result != models.InspectionResultApproved && input.Result != models.InspectionResultRejected {
		return fmt.Errorf("el resultado debe ser approved o rejected")
	}

	minYear := auto.Year + 2
	maxYear := int64(performedAt.Year()) + 1
	if input.InspectionYear < minYear {
		return fmt.Errorf("la inspección no puede ser anterior a %d", minYear)
	}
	if input.InspectionYear > maxYear {
		return fmt.Errorf("el año de inspección no puede superar %d", maxYear)
	}

	if input.InstitutionID <= 0 {
		return ErrInstitutionNotFound
	}
	institution, err := s.institutions.GetByID(ctx, input.InstitutionID)
	if err != nil {
		return err
	}
	if institution == nil {
		return ErrInstitutionNotFound
	}
	key, exists, err := s.institutions.GetCategoryKey(ctx, input.InstitutionID)
	if err != nil {
		return err
	}
	if !exists || key != institutionCategoryMechanicalInspection {
		return fmt.Errorf("%w: se esperaba un centro de inspección mecánica", ErrInstitutionCategory)
	}

	if input.Amount < 0 {
		return fmt.Errorf("el costo de la inspección no puede ser negativo")
	}
	if input.Amount > 0 {
		if input.CurrencyID == nil || *input.CurrencyID <= 0 {
			return fmt.Errorf("la moneda es requerida cuando la inspección tiene costo")
		}
		currency, err := s.currencies.GetByID(ctx, *input.CurrencyID)
		if err != nil {
			return err
		}
		if currency == nil {
			return fmt.Errorf("la moneda seleccionada no existe")
		}
	} else {
		input.CurrencyID = nil
	}

	input.PerformedAt = performedAt.Format("2006-01-02")
	input.Notes = strings.TrimSpace(input.Notes)
	return nil
}

func (s *AutoInspectionService) requireAuto(ctx context.Context, autoID int64) (*models.Auto, error) {
	auto, err := s.autos.GetByID(ctx, autoID)
	if err != nil {
		return nil, err
	}
	if auto == nil {
		return nil, ErrAutoNotFound
	}
	return auto, nil
}

func (s *AutoInspectionService) get(ctx context.Context, autoID, id int64) (*models.AutoInspectionDetail, error) {
	item, err := s.storage.GetByID(ctx, autoID, id)
	if err != nil {
		return nil, err
	}
	if item == nil {
		return nil, ErrInspectionNotFound
	}
	attachments, err := s.attachments.ListByOwner(ctx, models.AutoAttachmentOwnerInspection, item.ID)
	if err != nil {
		return nil, err
	}
	if attachments == nil {
		attachments = []models.AutoAttachment{}
	}
	item.Attachments = attachments
	return item, nil
}

func (s *AutoInspectionService) attachFiles(ctx context.Context, autoID int64, items []models.AutoInspectionDetail) error {
	all, err := s.attachments.ListByAuto(ctx, autoID)
	if err != nil {
		return err
	}
	grouped := make(map[int64][]models.AutoAttachment)
	for _, att := range all {
		if att.OwnerType == models.AutoAttachmentOwnerInspection {
			grouped[att.OwnerID] = append(grouped[att.OwnerID], att)
		}
	}
	for index := range items {
		if attachments, ok := grouped[items[index].ID]; ok {
			items[index].Attachments = attachments
		}
	}
	return nil
}
