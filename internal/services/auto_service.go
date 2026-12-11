package services

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/paulomcnally/p40la-ihost/internal/models"
	"github.com/paulomcnally/p40la-ihost/internal/storage"
)

// ErrServiceRequiresAuto indica que no se puede quitar la póliza del vehículo
// que es destino de un servicio de auto (SPEC-167 REQ-012).
var ErrServiceRequiresAuto = errors.New("el servicio tiene este vehículo como destino; cambiá el tipo de servicio antes de quitarlo")

// AutoServiceService contiene la lógica de negocio para seguros de autos.
type AutoServiceService struct {
	autoServiceStorage *storage.AutoServiceStorage
	serviceStorage     *storage.ServiceStorage
	claims             *storage.AutoClaimStorage
	autos              *storage.AutoStorage
}

// NewAutoServiceService crea un nuevo AutoServiceService.
func NewAutoServiceService(st *storage.AutoServiceStorage) *AutoServiceService {
	return &AutoServiceService{autoServiceStorage: st}
}

// SetAutoStorage inyecta el storage de autos para validar la capacidad de
// seguro del tipo de vehículo (SPEC-191).
func (s *AutoServiceService) SetAutoStorage(st *storage.AutoStorage) {
	s.autos = st
}

// SetServiceStorage inyecta el storage de servicios para validar el destino
// del gasto al quitar una póliza (SPEC-167).
func (s *AutoServiceService) SetServiceStorage(st *storage.ServiceStorage) {
	s.serviceStorage = st
}

// SetClaimStorage inyecta el storage de reclamos para bloquear la
// desasociación de pólizas con reclamos (SPEC-187).
func (s *AutoServiceService) SetClaimStorage(st *storage.AutoClaimStorage) {
	s.claims = st
}

// ListByAuto devuelve los seguros de un auto.
func (s *AutoServiceService) ListByAuto(ctx context.Context, autoID int64) ([]models.AutoServiceDetail, error) {
	return s.autoServiceStorage.ListByAuto(ctx, autoID)
}

// ListByService devuelve los autos asociados a un servicio como seguro (SPEC-091).
func (s *AutoServiceService) ListByService(ctx context.Context, serviceID int64) ([]models.ServiceAutoDetail, error) {
	return s.autoServiceStorage.ListByService(ctx, serviceID)
}

// Create asocia un servicio como seguro a un auto.
func (s *AutoServiceService) Create(ctx context.Context, autoID, serviceID int64, coverageType, policyNumber, certificate, insurerNumber string) (*models.AutoService, error) {
	if s.autos != nil {
		auto, err := s.autos.GetByID(ctx, autoID)
		if err != nil {
			return nil, err
		}
		if auto == nil {
			return nil, ErrAutoNotFound
		}
		if err := ensureVehicleCapability(auto, "insurance"); err != nil {
			return nil, err
		}
	}
	if coverageType != "daños_a_terceros" && coverageType != "full_cover" {
		return nil, fmt.Errorf("el tipo de cobertura debe ser 'daños_a_terceros' o 'full_cover'")
	}
	policyNumber = strings.TrimSpace(policyNumber)
	insurerNumber = strings.TrimSpace(insurerNumber)
	certificate = strings.TrimSpace(certificate)
	if policyNumber == "" {
		return nil, fmt.Errorf("el número de póliza es requerido")
	}
	if insurerNumber == "" {
		return nil, fmt.Errorf("el número de aseguradora es requerido")
	}
	return s.autoServiceStorage.Create(ctx, autoID, serviceID, coverageType, policyNumber, certificate, insurerNumber)
}

// Update actualiza los datos de póliza de un seguro asociado a un auto.
func (s *AutoServiceService) Update(ctx context.Context, autoID, serviceID int64, coverageType, policyNumber, certificate, insurerNumber string) error {
	if coverageType != "daños_a_terceros" && coverageType != "full_cover" {
		return fmt.Errorf("el tipo de cobertura debe ser 'daños_a_terceros' o 'full_cover'")
	}
	policyNumber = strings.TrimSpace(policyNumber)
	insurerNumber = strings.TrimSpace(insurerNumber)
	certificate = strings.TrimSpace(certificate)
	if policyNumber == "" {
		return fmt.Errorf("el número de póliza es requerido")
	}
	if insurerNumber == "" {
		return fmt.Errorf("el número de aseguradora es requerido")
	}
	exists, err := s.autoServiceStorage.Update(ctx, autoID, serviceID, coverageType, policyNumber, certificate, insurerNumber)
	if err != nil {
		return err
	}
	if !exists {
		return fmt.Errorf("el seguro no existe")
	}
	return nil
}

// Delete elimina un seguro de un auto. No permite quitar la póliza del
// vehículo que es destino de un servicio de auto (SPEC-167 REQ-012) ni una
// póliza con reclamos (SPEC-187).
func (s *AutoServiceService) Delete(ctx context.Context, autoID, serviceID int64) error {
	if s.claims != nil {
		count, err := s.claims.CountByAutoService(ctx, autoID, serviceID)
		if err != nil {
			return err
		}
		if count > 0 {
			return ErrServiceHasClaims
		}
	}
	if s.serviceStorage != nil {
		svc, err := s.serviceStorage.GetByID(ctx, serviceID)
		if err != nil {
			return err
		}
		if svc != nil && svc.Scope == models.ScopeAuto && svc.AutoID != nil && *svc.AutoID == autoID {
			return ErrServiceRequiresAuto
		}
	}
	return s.autoServiceStorage.Delete(ctx, autoID, serviceID)
}

// ListAvailableServices devuelve servicios disponibles para asociar. Los
// vehículos sin capacidad de seguro no ofrecen servicios (SPEC-191).
func (s *AutoServiceService) ListAvailableServices(ctx context.Context, autoID int64) ([]models.Service, error) {
	if s.autos != nil {
		auto, err := s.autos.GetByID(ctx, autoID)
		if err != nil {
			return nil, err
		}
		if auto != nil && !models.VehicleCapabilitiesFor(auto.VehicleType).Insurance {
			return []models.Service{}, nil
		}
	}
	return s.autoServiceStorage.ListAvailableServices(ctx, autoID)
}
