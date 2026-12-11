package services

import (
	"context"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/paulomcnally/p40la-ihost/internal/models"
	"github.com/paulomcnally/p40la-ihost/internal/storage"
)

// Allowed service frequencies.
const (
	FrequencyMonthly = "monthly"
	FrequencyYearly  = "yearly"
)

// Predefined service icon keys.
var AllowedIconKeys = map[string]bool{
	// Utilidades
	"internet": true, "water": true, "electricity": true, "gas": true,
	"phone": true, "tv": true, "trash": true, "delete": true, "recycling": true,
	"sewer": true, "wifi": true, "cable": true, "satellite": true,
	// Hogar
	"home": true, "apartment": true, "building": true, "key": true,
	"lock": true, "door": true, "window": true, "garden": true,
	"garage": true, "parking": true, "pool": true, "roof": true,
	// Seguridad
	"shield": true, "alarm": true, "camera": true, "fire": true,
	"smoke": true, "extinguisher": true,
	// Limpieza
	"cleaning": true, "broom": true, "mop": true, "laundry": true,
	"dishwasher": true, "vacuum": true,
	// Mantenimiento
	"wrench": true, "hammer": true, "screwdriver": true, "paint": true,
	"plumbing": true, "electrical": true, "pest": true,
	// Salud
	"health": true, "hospital": true, "pharmacy": true, "ambulance": true,
	"medical": true, "dental": true, "vision": true,
	// Educación
	"school": true, "university": true, "library": true, "books": true,
	// Transporte
	"bus": true, "taxi": true, "car": true, "motorcycle": true,
	"bicycle": true, "fuel": true, "toll": true, "insurance_car": true,
	// Finanzas
	"bank": true, "insurance": true, "credit": true, "tax": true,
	"pension": true, "investment": true, "savings": true,
	// Comunicación
	"mail": true, "newspaper": true, "radio": true, "podcast": true,
	// Otros
	"other": true, "star": true, "heart": true, "calendar": true,
	"clock": true, "bell": true, "search": true, "user": true,
	"group": true, "gift": true, "coffee": true, "restaurant": true,
	"shopping": true, "pet": true, "baby": true, "elderly": true,
}

// ServiceValidationError es un error de negocio con código HTTP estable
// (SPEC-167: 400/404/409).
type ServiceValidationError struct {
	Status  int
	Code    string
	Message string
}

func (e *ServiceValidationError) Error() string { return e.Message }

func serviceBadRequest(code, message string) error {
	return &ServiceValidationError{Status: 400, Code: code, Message: message}
}

func serviceNotFound(code, message string) error {
	return &ServiceValidationError{Status: 404, Code: code, Message: message}
}

func serviceConflict(code, message string) error {
	return &ServiceValidationError{Status: 409, Code: code, Message: message}
}

// ServiceService contiene la lógica de negocio para servicios.
type ServiceService struct {
	services     *storage.ServiceStorage
	homes        *storage.HomeStorage
	currencies   *storage.CurrencyStorage
	bills        *storage.BillStorage
	autos        *storage.AutoStorage
	autoServices *storage.AutoServiceStorage
	claims       *storage.AutoClaimStorage
	contracts    *ContractStore
}

// SetClaimStorage inyecta el storage de reclamos para bloquear el borrado
// lógico de servicios con reclamos (SPEC-187).
func (s *ServiceService) SetClaimStorage(st *storage.AutoClaimStorage) {
	s.claims = st
}

// SetAutoStores inyecta los storages de autos y pólizas (SPEC-167).
func (s *ServiceService) SetAutoStores(autos *storage.AutoStorage, autoServices *storage.AutoServiceStorage) {
	s.autos = autos
	s.autoServices = autoServices
}

// NewServiceService crea un nuevo ServiceService.
func NewServiceService(
	services *storage.ServiceStorage,
	homes *storage.HomeStorage,
	currencies *storage.CurrencyStorage,
	bills *storage.BillStorage,
) *ServiceService {
	return &ServiceService{
		services:   services,
		homes:      homes,
		currencies: currencies,
		bills:      bills,
	}
}

// List devuelve los servicios activos, opcionalmente filtrados por home_id y
// por ámbito (home|auto).
func (s *ServiceService) List(ctx context.Context, homeID *int64, scope *string) ([]models.Service, error) {
	list, err := s.services.List(ctx, homeID, scope)
	if err != nil {
		return nil, err
	}
	for i := range list {
		s.decorateContract(&list[i])
	}
	return list, nil
}

// GetByID busca un servicio por ID.
func (s *ServiceService) GetByID(ctx context.Context, id int64) (*models.Service, error) {
	svc, err := s.services.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	s.decorateContract(svc)
	return svc, nil
}

// SetContractStore inyecta el almacén de contratos (SPEC-123).
func (s *ServiceService) SetContractStore(store *ContractStore) {
	s.contracts = store
}

// SaveContract valida que el servicio exista y guarda su contrato PDF.
func (s *ServiceService) SaveContract(ctx context.Context, id int64, fileName string, r io.Reader) error {
	svc, err := s.services.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if svc == nil {
		return ErrContractEntityNotFound
	}
	if s.contracts == nil {
		return fmt.Errorf("almacén de contratos no configurado")
	}
	return s.contracts.Save(ContractOwnerService, id, fileName, r)
}

// ContractPath devuelve la ruta del contrato de un servicio existente.
func (s *ServiceService) ContractPath(ctx context.Context, id int64) (string, error) {
	svc, err := s.services.GetByID(ctx, id)
	if err != nil {
		return "", err
	}
	if svc == nil {
		return "", ErrContractEntityNotFound
	}
	if s.contracts == nil {
		return "", ErrContractNotFound
	}
	return s.contracts.Path(ContractOwnerService, id)
}

// DeleteContract elimina el contrato de un servicio existente.
func (s *ServiceService) DeleteContract(ctx context.Context, id int64) error {
	svc, err := s.services.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if svc == nil {
		return ErrContractEntityNotFound
	}
	if s.contracts == nil {
		return ErrContractNotFound
	}
	return s.contracts.Delete(ContractOwnerService, id)
}

// FindByWebhookUUID busca un servicio activo por su webhook_uuid (SPEC-069).
func (s *ServiceService) FindByWebhookUUID(ctx context.Context, uuid string) (*models.Service, error) {
	return s.services.FindByWebhookUUID(ctx, uuid)
}

// Create crea un nuevo servicio y genera su factura inicial si está activo.
func (s *ServiceService) Create(ctx context.Context, svc *models.Service) (*models.Service, error) {
	return s.CreateWithPolicy(ctx, svc, nil)
}

// CreateWithPolicy crea el servicio y, para un servicio de auto con póliza,
// inserta ambos registros en una misma transacción (SPEC-167 REQ-004).
func (s *ServiceService) CreateWithPolicy(ctx context.Context, svc *models.Service, policy *models.AutoServicePolicy) (*models.Service, error) {
	if err := s.validate(ctx, svc); err != nil {
		return nil, err
	}
	if err := s.validateAutoScopeCapability(ctx, nil, svc); err != nil {
		return nil, err
	}
	if err := s.validatePolicy(svc, policy); err != nil {
		return nil, err
	}

	if svc.WebhookUUID == "" {
		uuid, err := NewWebhookUUID()
		if err != nil {
			return nil, err
		}
		svc.WebhookUUID = uuid
	}

	var created *models.Service
	var err error
	if policy != nil && svc.Scope == models.ScopeAuto {
		if s.autoServices == nil {
			return nil, fmt.Errorf("almacén de pólizas no configurado")
		}
		created, err = s.services.CreateWithPolicy(ctx, svc, policy)
	} else {
		created, err = s.services.Create(ctx, svc)
	}
	if err != nil {
		return nil, err
	}

	if created.Active {
		_ = s.generateCurrentBill(ctx, created)
	}
	s.decorateContract(created)

	return created, nil
}

// validateServiceResidential exige que el residencial etiquetado sea el de la
// casa del servicio (SPEC-180, P1).
func validateServiceResidential(svc *models.Service, home *models.Home) error {
	if svc.ResidentialID == nil || *svc.ResidentialID == 0 {
		svc.ResidentialID = nil
		return nil
	}
	if home.ResidentialID == nil || *home.ResidentialID != *svc.ResidentialID {
		return serviceBadRequest("residential_mismatch",
			"el residencial del servicio debe coincidir con el de la casa")
	}
	return nil
}

// validateAutoScopeCapability rechaza crear o mover un servicio scope=auto a
// un vehículo sin capacidad de seguro (SPEC-191 REQ-016). Los servicios
// existentes de un vehículo no asegurable se conservan y se pueden editar sin
// cambiar el vehículo.
func (s *ServiceService) validateAutoScopeCapability(ctx context.Context, existing, updated *models.Service) error {
	if updated.Scope != models.ScopeAuto || updated.AutoID == nil || *updated.AutoID == 0 {
		return nil
	}
	if existing != nil && existing.Scope == models.ScopeAuto && existing.AutoID != nil && *existing.AutoID == *updated.AutoID {
		return nil
	}
	if s.autos == nil {
		return fmt.Errorf("almacén de autos no configurado")
	}
	auto, err := s.autos.GetByID(ctx, *updated.AutoID)
	if err != nil {
		return fmt.Errorf("validar auto: %w", err)
	}
	if auto == nil {
		return serviceNotFound("not_found", "el auto seleccionado no existe")
	}
	if !models.VehicleCapabilitiesFor(auto.VehicleType).Insurance {
		return serviceBadRequest("capability_not_applicable",
			"no aplica para este tipo de vehículo: seguros y reclamos")
	}
	return nil
}

func (s *ServiceService) validatePolicy(svc *models.Service, policy *models.AutoServicePolicy) error {
	if policy == nil || svc.Scope != models.ScopeAuto {
		return nil
	}
	policy.CoverageType = strings.TrimSpace(policy.CoverageType)
	if policy.CoverageType == "" {
		policy.CoverageType = "daños_a_terceros"
	}
	if policy.CoverageType != "daños_a_terceros" && policy.CoverageType != "full_cover" {
		return serviceBadRequest("invalid_value", "coverage_type inválido")
	}
	policy.PolicyNumber = strings.TrimSpace(policy.PolicyNumber)
	policy.InsurerNumber = strings.TrimSpace(policy.InsurerNumber)
	if policy.Certificate != nil {
		certificate := strings.TrimSpace(*policy.Certificate)
		if certificate == "" {
			policy.Certificate = nil
		} else {
			policy.Certificate = &certificate
		}
	}
	return nil
}

// EnsureWebhookUUIDs asigna un webhook_uuid a todos los servicios que no lo
// tengan (backfill de servicios existentes, REQ-010 SPEC-069).
func (s *ServiceService) EnsureWebhookUUIDs(ctx context.Context) error {
	list, err := s.services.List(ctx, nil, nil)
	if err != nil {
		return err
	}
	for _, svc := range list {
		if svc.WebhookUUID != "" {
			continue
		}
		uuid, err := NewWebhookUUID()
		if err != nil {
			return err
		}
		if err := s.services.SetWebhookUUID(ctx, svc.ID, uuid); err != nil {
			return err
		}
	}
	return nil
}

// RegenerateWebhookUUID reemplaza el webhook_uuid de un servicio (REQ-007).
func (s *ServiceService) RegenerateWebhookUUID(ctx context.Context, id int64) (*models.Service, error) {
	svc, err := s.services.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if svc == nil {
		return nil, nil
	}
	uuid, err := NewWebhookUUID()
	if err != nil {
		return nil, err
	}
	if err := s.services.SetWebhookUUID(ctx, id, uuid); err != nil {
		return nil, err
	}
	return s.services.GetByID(ctx, id)
}

// Update actualiza un servicio existente.
func (s *ServiceService) Update(ctx context.Context, svc *models.Service) (*models.Service, error) {
	return s.UpdateWithPolicy(ctx, svc, nil)
}

// UpdateWithPolicy actualiza un servicio y, si corresponde, su ficha de póliza.
// El cambio de ámbito exige confirmación explícita cuando hay facturas
// (SPEC-167 REQ-011).
func (s *ServiceService) UpdateWithPolicy(ctx context.Context, svc *models.Service, policy *models.AutoServicePolicy) (*models.Service, error) {
	if svc.ID == 0 {
		return nil, fmt.Errorf("id de servicio requerido")
	}

	existing, err := s.services.GetByID(ctx, svc.ID)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, nil
	}

	// El payload de edición no administra estos campos: webhook_uuid se genera
	// y rota con SetWebhookUUID/RegenerateWebhookUUID, y automation_account_id
	// se vincula desde automation. Conservamos lo persistido para que una
	// edición normal no borre el webhook ni desvincule la cuenta.
	svc.WebhookUUID = existing.WebhookUUID
	if svc.AutomationAccountID == nil {
		svc.AutomationAccountID = existing.AutomationAccountID
	}

	normalizedScope, err := normalizeServiceScope(svc.Scope)
	if err != nil {
		return nil, err
	}
	svc.Scope = normalizedScope
	scopeChanged := existing.Scope != svc.Scope
	if scopeChanged {
		if err := s.validateScopeChange(ctx, existing, svc); err != nil {
			return nil, err
		}
	}

	if err := s.validate(ctx, svc); err != nil {
		return nil, err
	}
	if err := s.validateAutoScopeCapability(ctx, existing, svc); err != nil {
		return nil, err
	}
	if err := s.validatePolicy(svc, policy); err != nil {
		return nil, err
	}

	updated, err := s.services.Update(ctx, svc)
	if err != nil {
		return nil, err
	}

	if policy != nil && updated.Scope == models.ScopeAuto && updated.AutoID != nil {
		if s.autoServices == nil {
			return nil, fmt.Errorf("almacén de pólizas no configurado")
		}
		certificate := ""
		if policy.Certificate != nil {
			certificate = *policy.Certificate
		}
		exists, err := s.autoServices.Update(ctx, *updated.AutoID, updated.ID,
			policy.CoverageType, policy.PolicyNumber, certificate, policy.InsurerNumber)
		if err != nil {
			return nil, err
		}
		if !exists {
			if _, err := s.autoServices.Create(ctx, *updated.AutoID, updated.ID,
				policy.CoverageType, policy.PolicyNumber, certificate, policy.InsurerNumber); err != nil {
				return nil, err
			}
		}
	}

	if updated.Active {
		_ = s.generateCurrentBill(ctx, updated)
	}
	s.decorateContract(updated)

	return updated, nil
}

func (s *ServiceService) validateScopeChange(ctx context.Context, existing, updated *models.Service) error {
	billCount, err := s.bills.CountByService(ctx, existing.ID)
	if err != nil {
		return err
	}
	if billCount > 0 && !updated.ConfirmScopeChange {
		return serviceConflict("scope_change_requires_confirmation",
			"el cambio de ámbito recalcula los reportes históricos; enviá confirm_scope_change=true")
	}

	if updated.Scope != models.ScopeAuto {
		return nil
	}
	if s.autoServices == nil {
		return fmt.Errorf("almacén de pólizas no configurado")
	}
	policies, err := s.autoServices.ListByService(ctx, existing.ID)
	if err != nil {
		return err
	}
	if len(policies) > 1 {
		return serviceConflict("service_has_multiple_autos",
			"el servicio tiene pólizas de varios vehículos; quitá las sobrantes antes de cambiar el tipo")
	}
	if len(policies) == 1 && (updated.AutoID == nil || policies[0].AutoID != *updated.AutoID) {
		return serviceConflict("auto_mismatch",
			"la póliza del servicio pertenece a otro vehículo; elegí el auto de la póliza")
	}
	return nil
}

// Delete elimina lógicamente un servicio.
func (s *ServiceService) Delete(ctx context.Context, id int64) error {
	if s.claims != nil {
		count, err := s.claims.CountByService(ctx, id)
		if err != nil {
			return err
		}
		if count > 0 {
			return ErrServiceHasClaims
		}
	}
	return s.services.SoftDelete(ctx, id)
}

// ReconcileBills genera facturas pendientes para el periodo actual de todos los servicios activos.
func (s *ServiceService) ReconcileBills(ctx context.Context) error {
	services, err := s.services.List(ctx, nil, nil)
	if err != nil {
		return err
	}
	for _, svc := range services {
		if svc.Active {
			_ = s.generateCurrentBill(ctx, &svc)
		}
	}
	return nil
}

// decorateContract completa el campo calculado has_contract (SPEC-123).
func (s *ServiceService) decorateContract(svc *models.Service) {
	if svc == nil {
		return
	}
	svc.HasContract = s.contracts != nil && s.contracts.Exists(ContractOwnerService, svc.ID)
}

func normalizeServiceScope(scope string) (string, error) {
	switch strings.TrimSpace(scope) {
	case "", models.ScopeHome:
		return models.ScopeHome, nil
	case models.ScopeAuto:
		return models.ScopeAuto, nil
	default:
		return "", serviceBadRequest("invalid_request", "scope debe ser home o auto")
	}
}

func (s *ServiceService) validate(ctx context.Context, svc *models.Service) error {
	svc.Name = strings.TrimSpace(svc.Name)
	svc.Institution = strings.TrimSpace(svc.Institution)
	svc.Frequency = strings.ToLower(strings.TrimSpace(svc.Frequency))
	svc.IconKey = strings.ToLower(strings.TrimSpace(svc.IconKey))
	svc.BillingType = strings.ToLower(strings.TrimSpace(svc.BillingType))

	scope, err := normalizeServiceScope(svc.Scope)
	if err != nil {
		return err
	}
	svc.Scope = scope

	if svc.BillingType == "" {
		svc.BillingType = "variable"
	}
	if svc.BillingType != "fixed" && svc.BillingType != "variable" {
		return fmt.Errorf("el tipo de facturación debe ser 'fixed' o 'variable'")
	}
	if svc.BillingDay != nil {
		if *svc.BillingDay < 1 || *svc.BillingDay > 31 {
			svc.BillingDay = nil
		}
	}

	if svc.Name == "" {
		return fmt.Errorf("el nombre del servicio es requerido")
	}
	switch svc.Scope {
	case models.ScopeHome:
		if svc.HomeID == nil || *svc.HomeID == 0 {
			return serviceBadRequest("invalid_request", "scope=home requiere home_id")
		}
		if svc.AutoID != nil {
			return serviceBadRequest("invalid_request", "scope=home no admite auto_id")
		}
		home, err := s.homes.GetByID(ctx, *svc.HomeID)
		if err != nil {
			return fmt.Errorf("validar hogar: %w", err)
		}
		if home == nil {
			return serviceNotFound("not_found", "el hogar seleccionado no existe")
		}
		if err := validateServiceResidential(svc, home); err != nil {
			return err
		}
	case models.ScopeAuto:
		if svc.AutoID == nil || *svc.AutoID == 0 {
			return serviceBadRequest("invalid_request", "scope=auto requiere auto_id")
		}
		if svc.HomeID != nil {
			return serviceBadRequest("invalid_request", "scope=auto no admite home_id")
		}
		if s.autos == nil {
			return fmt.Errorf("almacén de autos no configurado")
		}
		auto, err := s.autos.GetByID(ctx, *svc.AutoID)
		if err != nil {
			return fmt.Errorf("validar auto: %w", err)
		}
		if auto == nil {
			return serviceNotFound("not_found", "el auto seleccionado no existe")
		}
		svc.ResidentialID = nil
	}

	if svc.CurrencyID == 0 {
		return fmt.Errorf("debe seleccionar una moneda")
	}
	if svc.Frequency != FrequencyMonthly && svc.Frequency != FrequencyYearly {
		return fmt.Errorf("la frecuencia debe ser mensual o anual")
	}
	if svc.SuggestedAmount < 0 {
		return fmt.Errorf("el monto sugerido no puede ser negativo")
	}
	if !AllowedIconKeys[svc.IconKey] {
		return fmt.Errorf("el icono seleccionado no es válido")
	}

	currency, err := s.currencies.GetByID(ctx, svc.CurrencyID)
	if err != nil {
		return fmt.Errorf("validar moneda: %w", err)
	}
	if currency == nil {
		return fmt.Errorf("la moneda seleccionada no existe")
	}

	return nil
}

func (s *ServiceService) generateCurrentBill(ctx context.Context, svc *models.Service) error {
	now := time.Now()
	year := now.Year()
	month := int(now.Month())

	if svc.Frequency == FrequencyYearly {
		month = 0
	}

	existing, err := s.bills.FindByServicePeriod(ctx, svc.ID, year, month)
	if err != nil {
		return err
	}
	if existing != nil {
		return nil
	}

	bill := &models.Bill{
		ServiceID: svc.ID,
		Year:      year,
		Month:     month,
		Amount:    svc.SuggestedAmount,
		Status:    "pending",
	}
	_, err = s.bills.Create(ctx, bill)
	return err
}
