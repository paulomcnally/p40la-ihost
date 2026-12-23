package autos

import (
	"context"
	"fmt"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/paulomcnally/p40la-ihost/internal/mcp/api"
)

// CreateInput es la entrada de autos_create.
type CreateInput struct {
	Year        int64   `json:"year" jsonschema:"Año del auto, entre 1900 y 2100 (obligatorio)"`
	Brand       string  `json:"brand" jsonschema:"Marca del auto (obligatorio)"`
	Model       string  `json:"model" jsonschema:"Modelo del auto (obligatorio)"`
	Color       string  `json:"color" jsonschema:"Color canónico del auto, por ejemplo white o black (obligatorio)"`
	Icon        *string `json:"icon,omitempty" jsonschema:"Ícono del auto; por defecto el del tipo de vehículo"`
	Motor       *string `json:"motor,omitempty" jsonschema:"Número de motor (opcional)"`
	Chasis      *string `json:"chasis,omitempty" jsonschema:"Número de chasis (opcional)"`
	VIN         *string `json:"vin,omitempty" jsonschema:"VIN (opcional)"`
	Placa       *string `json:"placa,omitempty" jsonschema:"Placa (opcional)"`
	FuelType    *string `json:"fuel_type,omitempty" jsonschema:"Tipo de combustible: gasoline, diesel o electric (opcional; solo aplica a car y motorcycle)"`
	FuelBars    *int64  `json:"fuel_bars,omitempty" jsonschema:"Cantidad de barras del indicador de combustible (entero 2 a 20); solo aplica a car y motorcycle no eléctricos"`
	VehicleType *string `json:"vehicle_type,omitempty" jsonschema:"Tipo de vehículo: car, motorcycle, bicycle, e_scooter u other; por defecto car"`
	DryRun      *bool   `json:"dry_run,omitempty" jsonschema:"Si es true solo previsualiza; por defecto true"`
}

func (t *Toolset) create(ctx context.Context, _ *mcp.CallToolRequest, input CreateInput) (*mcp.CallToolResult, any, error) {
	req := autoRequest(input.Year, input.Brand, input.Model, input.Color, input.Icon, input.Motor, input.Chasis, input.VIN, input.Placa, input.FuelType, input.VehicleType, input.FuelBars)
	if err := validateAutoRequest(req); err != nil {
		return toolError("invalid_request", err.Error(), autoValidationHint())
	}

	dryRun, disabled, output := t.writeMode(input.DryRun)
	if disabled != nil {
		return disabled, output, nil
	}

	if dryRun {
		planned := api.Auto{
			Year:        req.Year,
			Brand:       req.Brand,
			Model:       req.Model,
			Color:       req.Color,
			Icon:        req.Icon,
			Motor:       req.Motor,
			Chasis:      req.Chasis,
			VIN:         req.VIN,
			Placa:       req.Placa,
			FuelType:    req.FuelType,
			FuelBars:    req.FuelBars,
			VehicleType: req.VehicleType,
		}
		return jsonResult(WriteOutput{
			Status:  "planned",
			DryRun:  true,
			Planned: autoOutput(&planned),
		})
	}

	auto, err := t.client.CreateAuto(ctx, req)
	if err != nil {
		return apiError(err)
	}
	return jsonResult(WriteOutput{
		Status: "created",
		DryRun: false,
		Auto:   autoOutput(auto),
	})
}

func autoRequest(year int64, brand, model, color string, icon, motor, chasis, vin, placa, fuelType, vehicleType *string, fuelBars *int64) api.AutoRequest {
	vehicle := strings.ToLower(stringValue(vehicleType, "car"))
	return api.AutoRequest{
		Year:        year,
		Brand:       strings.TrimSpace(brand),
		Model:       strings.TrimSpace(model),
		Color:       strings.ToLower(strings.TrimSpace(color)),
		Icon:        stringValue(icon, defaultVehicleIcon(vehicle)),
		Motor:       stringValue(motor, ""),
		Chasis:      stringValue(chasis, ""),
		VIN:         stringValue(vin, ""),
		Placa:       stringValue(placa, ""),
		FuelType:    strings.ToLower(stringValue(fuelType, "")),
		FuelBars:    fuelBars,
		VehicleType: vehicle,
	}
}

// defaultVehicleIcon replica models.DefaultVehicleIcon para que el cliente
// MCP proponga el ícono del tipo cuando no se envía uno (SPEC-191).
func defaultVehicleIcon(vehicleType string) string {
	switch vehicleType {
	case "motorcycle":
		return "moto"
	case "bicycle":
		return "bicycle"
	case "e_scooter":
		return "scooter"
	default:
		return "vehicle"
	}
}

// validVehicleType replica models.IsValidVehicleType en el cliente.
func validVehicleType(value string) bool {
	switch value {
	case "car", "motorcycle", "bicycle", "e_scooter", "other":
		return true
	default:
		return false
	}
}

// vehicleHasFuelLogs replica la matriz de capacidades para el tipo.
func vehicleHasFuelLogs(value string) bool {
	return value == "car" || value == "motorcycle"
}

func validateAutoRequest(req api.AutoRequest) error {
	if req.Brand == "" {
		return fmt.Errorf("la marca es requerida")
	}
	if req.Model == "" {
		return fmt.Errorf("el modelo es requerido")
	}
	if req.Color == "" {
		return fmt.Errorf("el color es requerido")
	}
	if req.Year < 1900 || req.Year > 2100 {
		return fmt.Errorf("el año debe estar entre 1900 y 2100")
	}
	if req.VehicleType != "" && !validVehicleType(req.VehicleType) {
		return fmt.Errorf("el tipo de vehículo debe ser car, motorcycle, bicycle, e_scooter u other")
	}
	switch req.FuelType {
	case "", "gasoline", "diesel", "electric":
	default:
		return fmt.Errorf("el tipo de combustible debe ser gasoline, diesel o electric")
	}
	if req.VehicleType != "" && !vehicleHasFuelLogs(req.VehicleType) && req.FuelType != "" {
		return fmt.Errorf("el tipo de combustible no aplica a este tipo de vehículo")
	}
	if req.FuelBars != nil {
		if *req.FuelBars < 2 || *req.FuelBars > 20 {
			return fmt.Errorf("fuel_bars debe ser un entero entre 2 y 20")
		}
		if req.VehicleType != "" && (!vehicleHasFuelLogs(req.VehicleType) || req.FuelType == "electric") {
			return fmt.Errorf("fuel_bars no aplica a este tipo de vehículo")
		}
	}
	return nil
}

func autoValidationHint() string {
	return "El color debe ser un código de la paleta canónica (white, black, gray, silver, red, blue, green, yellow, orange, brown, beige, gold, burgundy, light_blue, pink, purple)."
}

func stringValue(value *string, fallback string) string {
	if value == nil {
		return fallback
	}
	trimmed := strings.TrimSpace(*value)
	if trimmed == "" {
		return fallback
	}
	return trimmed
}
