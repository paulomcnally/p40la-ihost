package models

import "strings"

// Tipos canónicos de vehículo (SPEC-191). La matriz de capacidades es la
// fuente de verdad del backend; el frontend replica la misma tabla en
// frontend/src/constants/vehicleTypes.ts y ambos lados tienen un test que la
// fija.
const (
	VehicleTypeCar        = "car"
	VehicleTypeMotorcycle = "motorcycle"
	VehicleTypeBicycle    = "bicycle"
	VehicleTypeEScooter   = "e_scooter"
	VehicleTypeOther      = "other"
)

// VehicleTypes son los tipos admitidos en autos.vehicle_type.
var VehicleTypes = []string{
	VehicleTypeCar,
	VehicleTypeMotorcycle,
	VehicleTypeBicycle,
	VehicleTypeEScooter,
	VehicleTypeOther,
}

// VehicleCapabilities indica qué módulos aplican a un tipo de vehículo.
type VehicleCapabilities struct {
	FuelLogs   bool
	Insurance  bool
	Inspection bool
	Plate      bool
}

// validVehicleTypeSet permite validar el tipo sin recorrer el slice.
var validVehicleTypeSet = func() map[string]struct{} {
	set := make(map[string]struct{}, len(VehicleTypes))
	for _, t := range VehicleTypes {
		set[t] = struct{}{}
	}
	return set
}()

// IsValidVehicleType indica si el valor pertenece al enum canónico.
func IsValidVehicleType(t string) bool {
	_, ok := validVehicleTypeSet[strings.ToLower(strings.TrimSpace(t))]
	return ok
}

// VehicleCapabilitiesFor devuelve la matriz de capacidades del tipo. Los
// tipos desconocidos se tratan como vehículos sin capacidades de automotor.
func VehicleCapabilitiesFor(t string) VehicleCapabilities {
	t = strings.ToLower(strings.TrimSpace(t))
	switch t {
	case VehicleTypeCar, VehicleTypeMotorcycle:
		return VehicleCapabilities{FuelLogs: true, Insurance: true, Inspection: true, Plate: true}
	default:
		return VehicleCapabilities{}
	}
}

// DefaultVehicleIcon devuelve el ícono propuesto para el tipo.
func DefaultVehicleIcon(t string) string {
	switch strings.ToLower(strings.TrimSpace(t)) {
	case VehicleTypeMotorcycle:
		return "moto"
	case VehicleTypeBicycle:
		return "bicycle"
	case VehicleTypeEScooter:
		return "scooter"
	default:
		return "vehicle"
	}
}

// VehicleCapabilityLabel devuelve el nombre legible de la capacidad para los
// mensajes de error de la API. Coincide con las claves i18n de la UI.
func VehicleCapabilityLabel(capability string) string {
	switch capability {
	case "fuel_logs":
		return "cargas de combustible"
	case "insurance":
		return "seguros y reclamos"
	case "inspection":
		return "inspecciones"
	default:
		return capability
	}
}
