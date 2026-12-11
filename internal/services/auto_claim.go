package services

import (
	"context"
	"log/slog"
	"strings"
	"time"

	"github.com/paulomcnally/p40la-ihost/internal/models"
	"github.com/paulomcnally/p40la-ihost/internal/storage"
)

// AutoClaimValidationError describe un error de validación con su código HTTP
// y el código estable que consume la API y el MCP (SPEC-187).
type AutoClaimValidationError struct {
	Status  int
	Code    string
	Message string
}

func (e *AutoClaimValidationError) Error() string { return e.Message }

func claimInvalidRequest(message string) error {
	return &AutoClaimValidationError{Status: 400, Code: "invalid_request", Message: message}
}

func claimInvalidDate(message string) error {
	return &AutoClaimValidationError{Status: 400, Code: "invalid_date", Message: message}
}

func claimInvalidValue(message string) error {
	return &AutoClaimValidationError{Status: 400, Code: "invalid_value", Message: message}
}

// AutoClaimService contiene la lógica de negocio de los reclamos de seguros de
// vehículos (SPEC-187).
type AutoClaimService struct {
	storage      *storage.AutoClaimStorage
	autos        *storage.AutoStorage
	services     *storage.ServiceStorage
	autoServices *storage.AutoServiceStorage
	currencies   *storage.CurrencyStorage
	eventFiles   ClaimEventFilesCleaner
	now          func() time.Time
}

// NewAutoClaimService crea un nuevo AutoClaimService.
func NewAutoClaimService(
	claimStorage *storage.AutoClaimStorage,
	autos *storage.AutoStorage,
	services *storage.ServiceStorage,
	autoServices *storage.AutoServiceStorage,
	currencies *storage.CurrencyStorage,
) *AutoClaimService {
	return &AutoClaimService{
		storage:      claimStorage,
		autos:        autos,
		services:     services,
		autoServices: autoServices,
		currencies:   currencies,
		now:          time.Now,
	}
}

// SetEventFilesCleaner inyecta la limpieza de archivos de los eventos del
// reclamo (SPEC-189). Se invoca después de borrar la fila.
func (s *AutoClaimService) SetEventFilesCleaner(cleaner ClaimEventFilesCleaner) {
	s.eventFiles = cleaner
}

// List devuelve los reclamos de un auto.
func (s *AutoClaimService) List(ctx context.Context, autoID int64) ([]models.AutoClaim, error) {
	if _, err := s.requireAuto(ctx, autoID); err != nil {
		return nil, err
	}
	return s.storage.ListByAuto(ctx, autoID)
}

// Get devuelve un reclamo con sus reparaciones y totales por moneda.
func (s *AutoClaimService) Get(ctx context.Context, autoID, claimID int64) (*models.AutoClaimDetail, error) {
	if _, err := s.requireAuto(ctx, autoID); err != nil {
		return nil, err
	}
	claim, err := s.storage.GetByID(ctx, autoID, claimID)
	if err != nil {
		return nil, err
	}
	if claim == nil {
		return nil, ErrClaimNotFound
	}
	repairs, err := s.storage.ListRepairs(ctx, claimID)
	if err != nil {
		return nil, err
	}
	totals, err := s.storage.TotalsByCurrency(ctx, claimID)
	if err != nil {
		return nil, err
	}
	return &models.AutoClaimDetail{
		AutoClaim:        *claim,
		Repairs:          repairs,
		TotalsByCurrency: totals,
	}, nil
}

// Create registra un reclamo copiando la cobertura de la póliza.
func (s *AutoClaimService) Create(ctx context.Context, autoID int64, input models.AutoClaimInput) (*models.AutoClaimDetail, error) {
	auto, err := s.requireAuto(ctx, autoID)
	if err != nil {
		return nil, err
	}
	if err := ensureVehicleCapability(auto, "insurance"); err != nil {
		return nil, err
	}
	coverage, service, err := s.resolvePolicy(ctx, autoID, input.ServiceID)
	if err != nil {
		return nil, err
	}
	if value := strings.TrimSpace(input.CoverageType); value != "" && value != coverage {
		return nil, claimInvalidRequest("la cobertura la define la póliza y no se puede cambiar")
	}

	occurredOn, submittedOn, err := s.validateDates(input.OccurredOn, input.SubmittedOn)
	if err != nil {
		return nil, err
	}
	input.OccurredOn = occurredOn
	input.SubmittedOn = submittedOn
	input.Description = strings.TrimSpace(input.Description)
	if input.Description == "" {
		return nil, claimInvalidRequest("la descripción del reclamo es requerida")
	}
	input.ClaimNumber = strings.TrimSpace(input.ClaimNumber)
	input.Notes = strings.TrimSpace(input.Notes)
	if input.ClaimedAmount < 0 {
		return nil, claimInvalidValue("el monto reclamado no puede ser negativo")
	}
	if input.ApprovedAmount != 0 {
		return nil, claimInvalidRequest("el monto aprobado solo se registra al aprobar el reclamo")
	}
	if input.CurrencyID <= 0 {
		input.CurrencyID = service.CurrencyID
	}
	if err := s.validateCurrency(ctx, input.CurrencyID); err != nil {
		return nil, err
	}

	input.CoverageType = coverage
	input.Status = models.ClaimStatusInProgress
	input.ResolvedOn = nil
	input.ApprovedAmount = 0

	claim, err := s.storage.Create(ctx, autoID, input)
	if err != nil {
		return nil, err
	}
	return s.Get(ctx, autoID, claim.ID)
}

// Update reemplaza los campos editables de un reclamo.
func (s *AutoClaimService) Update(ctx context.Context, autoID, claimID int64, input models.AutoClaimInput) (*models.AutoClaimDetail, error) {
	if _, err := s.requireAuto(ctx, autoID); err != nil {
		return nil, err
	}
	existing, err := s.storage.GetByID(ctx, autoID, claimID)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, ErrClaimNotFound
	}
	if input.ServiceID != 0 && input.ServiceID != existing.ServiceID {
		return nil, claimInvalidRequest("la póliza de un reclamo no se puede cambiar")
	}

	occurredOn, submittedOn, err := s.validateDates(input.OccurredOn, input.SubmittedOn)
	if err != nil {
		return nil, err
	}
	input.OccurredOn = occurredOn
	input.SubmittedOn = submittedOn
	input.Description = strings.TrimSpace(input.Description)
	if input.Description == "" {
		return nil, claimInvalidRequest("la descripción del reclamo es requerida")
	}
	input.ClaimNumber = strings.TrimSpace(input.ClaimNumber)
	input.Notes = strings.TrimSpace(input.Notes)
	if input.ClaimedAmount < 0 {
		return nil, claimInvalidValue("el monto reclamado no puede ser negativo")
	}
	if input.ApprovedAmount < 0 {
		return nil, claimInvalidValue("el monto aprobado no puede ser negativo")
	}

	status := strings.TrimSpace(input.Status)
	if status == "" {
		status = existing.Status
	}
	if !isClaimStatus(status) {
		return nil, claimInvalidValue("el estado del reclamo es inválido")
	}
	if status != models.ClaimStatusApproved && input.ApprovedAmount > 0 {
		return nil, claimInvalidRequest("el monto aprobado solo se registra cuando el reclamo está aprobado")
	}
	if existing.Status == models.ClaimStatusApproved && status != models.ClaimStatusApproved {
		repairs, err := s.storage.CountRepairs(ctx, claimID)
		if err != nil {
			return nil, err
		}
		if repairs > 0 {
			return nil, ErrClaimHasRepairs
		}
	}

	resolvedOn, err := s.validateResolution(status, submittedOn, input.ResolvedOn)
	if err != nil {
		return nil, err
	}
	if status == models.ClaimStatusInProgress {
		input.ApprovedAmount = 0
	}

	if input.CurrencyID <= 0 {
		input.CurrencyID = existing.CurrencyID
	}
	if err := s.validateCurrency(ctx, input.CurrencyID); err != nil {
		return nil, err
	}

	input.ServiceID = existing.ServiceID
	input.CoverageType = existing.CoverageType
	input.Status = status
	input.ResolvedOn = resolvedOn

	updated, err := s.storage.Update(ctx, autoID, claimID, input)
	if err != nil {
		return nil, err
	}
	if !updated {
		return nil, ErrClaimNotFound
	}
	return s.Get(ctx, autoID, claimID)
}

// Delete elimina un reclamo sin reparaciones asociadas.
func (s *AutoClaimService) Delete(ctx context.Context, autoID, claimID int64) error {
	if _, err := s.requireAuto(ctx, autoID); err != nil {
		return err
	}
	existing, err := s.storage.GetByID(ctx, autoID, claimID)
	if err != nil {
		return err
	}
	if existing == nil {
		return ErrClaimNotFound
	}
	repairs, err := s.storage.CountRepairs(ctx, claimID)
	if err != nil {
		return err
	}
	if repairs > 0 {
		return ErrClaimHasRepairs
	}
	exists, err := s.storage.Delete(ctx, autoID, claimID)
	if err != nil {
		return err
	}
	if !exists {
		return ErrClaimNotFound
	}
	if s.eventFiles != nil {
		if err := s.eventFiles.DeleteClaimFiles(autoID, claimID); err != nil {
			slog.Warn("no se pudo eliminar la evidencia del reclamo", "claim_id", claimID, "error", err)
		}
	}
	return nil
}

// CountByService expone el conteo de reclamos para bloquear el borrado lógico.
func (s *AutoClaimService) CountByService(ctx context.Context, serviceID int64) (int64, error) {
	return s.storage.CountByService(ctx, serviceID)
}

// CanLinkMaintenance valida que una reparación pueda asociarse al reclamo.
func (s *AutoClaimService) CanLinkMaintenance(ctx context.Context, autoID, claimID int64) error {
	claim, err := s.storage.GetByID(ctx, autoID, claimID)
	if err != nil {
		return err
	}
	if claim == nil {
		return ErrClaimNotFound
	}
	if claim.Status != models.ClaimStatusApproved {
		return ErrClaimNotApproved
	}
	return nil
}

// resolvePolicy valida la póliza asociada al auto y devuelve su cobertura y
// el servicio con la moneda por defecto.
func (s *AutoClaimService) resolvePolicy(ctx context.Context, autoID, serviceID int64) (string, *models.Service, error) {
	if serviceID <= 0 {
		return "", nil, claimInvalidRequest("la póliza es requerida")
	}
	service, err := s.services.GetByID(ctx, serviceID)
	if err != nil {
		return "", nil, err
	}
	if service == nil || service.Scope != models.ScopeAuto {
		return "", nil, claimInvalidRequest("la póliza no está asociada al auto")
	}
	coverage, ok, err := s.autoServices.GetCoverage(ctx, autoID, serviceID)
	if err != nil {
		return "", nil, err
	}
	if !ok {
		return "", nil, claimInvalidRequest("la póliza no está asociada al auto")
	}
	return coverage, service, nil
}

func (s *AutoClaimService) validateDates(occurredRaw, submittedRaw string) (string, string, error) {
	occurred, err := parseDateOnly(strings.TrimSpace(occurredRaw))
	if err != nil {
		return "", "", claimInvalidDate("la fecha del hecho debe tener formato YYYY-MM-DD")
	}
	if isFutureDate(occurred, s.now()) {
		return "", "", claimInvalidDate("la fecha del hecho no puede ser futura")
	}
	submitted, err := parseDateOnly(strings.TrimSpace(submittedRaw))
	if err != nil {
		return "", "", claimInvalidDate("la fecha de presentación debe tener formato YYYY-MM-DD")
	}
	if isFutureDate(submitted, s.now()) {
		return "", "", claimInvalidDate("la fecha de presentación no puede ser futura")
	}
	if submitted.Before(occurred) {
		return "", "", claimInvalidDate("la fecha de presentación no puede ser anterior a la del hecho")
	}
	return occurred.Format("2006-01-02"), submitted.Format("2006-01-02"), nil
}

func (s *AutoClaimService) validateResolution(status, submittedOn string, resolvedRaw *string) (*string, error) {
	if resolvedRaw != nil && strings.TrimSpace(*resolvedRaw) == "" {
		resolvedRaw = nil
	}
	if status == models.ClaimStatusInProgress {
		if resolvedRaw != nil {
			return nil, claimInvalidRequest("un reclamo en progreso no puede tener fecha de resolución")
		}
		return nil, nil
	}
	if resolvedRaw == nil {
		return nil, claimInvalidRequest("la fecha de resolución es requerida al aprobar o cancelar")
	}
	resolved, err := parseDateOnly(strings.TrimSpace(*resolvedRaw))
	if err != nil {
		return nil, claimInvalidDate("la fecha de resolución debe tener formato YYYY-MM-DD")
	}
	if isFutureDate(resolved, s.now()) {
		return nil, claimInvalidDate("la fecha de resolución no puede ser futura")
	}
	submitted, _ := parseDateOnly(submittedOn)
	if resolved.Before(submitted) {
		return nil, claimInvalidDate("la fecha de resolución no puede ser anterior a la de presentación")
	}
	value := resolved.Format("2006-01-02")
	return &value, nil
}

func (s *AutoClaimService) validateCurrency(ctx context.Context, currencyID int64) error {
	if currencyID <= 0 {
		return claimInvalidValue("la moneda es requerida")
	}
	currency, err := s.currencies.GetByID(ctx, currencyID)
	if err != nil {
		return err
	}
	if currency == nil {
		return claimInvalidValue("la moneda no existe")
	}
	return nil
}

func (s *AutoClaimService) requireAuto(ctx context.Context, autoID int64) (*models.Auto, error) {
	auto, err := s.autos.GetByID(ctx, autoID)
	if err != nil {
		return nil, err
	}
	if auto == nil {
		return nil, ErrAutoNotFound
	}
	return auto, nil
}

func isClaimStatus(status string) bool {
	for _, candidate := range models.ClaimStatuses {
		if status == candidate {
			return true
		}
	}
	return false
}
