package autos

import (
	"context"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/paulomcnally/p40la-ihost/internal/mcp/api"
)

// UpdateInput es la entrada de autos_update.
type UpdateInput struct {
	AutoID        int64   `json:"auto_id" jsonschema:"ID del auto a actualizar (obligatorio)"`
	Year          int64   `json:"year" jsonschema:"Año del auto, entre 1900 y 2100 (obligatorio)"`
	Brand         string  `json:"brand" jsonschema:"Marca del auto (obligatorio)"`
	Model         string  `json:"model" jsonschema:"Modelo del auto (obligatorio)"`
	Color         string  `json:"color" jsonschema:"Color canónico del auto (obligatorio)"`
	Icon          *string `json:"icon,omitempty" jsonschema:"Ícono del auto; si se omite conserva el actual"`
	Motor         *string `json:"motor,omitempty" jsonschema:"Número de motor; vacío para limpiarlo"`
	Chasis        *string `json:"chasis,omitempty" jsonschema:"Número de chasis; vacío para limpiarlo"`
	VIN           *string `json:"vin,omitempty" jsonschema:"VIN; vacío para limpiarlo"`
	Placa         *string `json:"placa,omitempty" jsonschema:"Placa; vacío para limpiarla"`
	FuelType      *string `json:"fuel_type,omitempty" jsonschema:"Tipo de combustible: gasoline, diesel o electric; vacío para limpiarlo"`
	FuelBars      *int64  `json:"fuel_bars,omitempty" jsonschema:"Cantidad de barras del indicador de combustible (entero 2 a 20); si se omite conserva la actual"`
	ClearFuelBars *bool   `json:"clear_fuel_bars,omitempty" jsonschema:"Si es true limpia fuel_bars; no se puede combinar con fuel_bars"`
	VehicleType   *string `json:"vehicle_type,omitempty" jsonschema:"Tipo de vehículo: car, motorcycle, bicycle, e_scooter u other; si se omite conserva el actual"`
	DryRun        *bool   `json:"dry_run,omitempty" jsonschema:"Si es true solo previsualiza; por defecto true"`
}

func (t *Toolset) update(ctx context.Context, _ *mcp.CallToolRequest, input UpdateInput) (*mcp.CallToolResult, any, error) {
	if input.AutoID <= 0 {
		return toolError("invalid_request", "auto_id debe ser mayor que cero", "")
	}
	req := autoRequest(input.Year, input.Brand, input.Model, input.Color, input.Icon, input.Motor, input.Chasis, input.VIN, input.Placa, input.FuelType, input.VehicleType, input.FuelBars)
	// En update el tipo omitido se envía vacío para que la API conserve el
	// actual; solo se valida el enum cuando el cliente lo informa.
	req.VehicleType = strings.ToLower(strings.TrimSpace(stringValue(input.VehicleType, "")))
	if req.VehicleType != "" && !validVehicleType(req.VehicleType) {
		return toolError("invalid_request", "el tipo de vehículo debe ser car, motorcycle, bicycle, e_scooter u other", "")
	}
	if err := validateAutoRequest(req); err != nil {
		return toolError("invalid_request", err.Error(), autoValidationHint())
	}
	if input.ClearFuelBars != nil && *input.ClearFuelBars && input.FuelBars != nil {
		return toolError("invalid_request", "no se puede enviar fuel_bars y clear_fuel_bars=true a la vez", autoValidationHint())
	}

	current, err := t.client.GetAuto(ctx, input.AutoID)
	if err != nil {
		return apiError(err)
	}
	effectiveType := req.VehicleType
	if effectiveType == "" && current != nil {
		effectiveType = current.VehicleType
	}
	if effectiveType == "" {
		effectiveType = "car"
	}
	if !vehicleHasFuelLogs(effectiveType) && req.FuelType != "" {
		return toolError("capability_not_applicable", "el tipo de combustible no aplica a este tipo de vehículo", autoValidationHint())
	}
	clearFuelBars := input.ClearFuelBars != nil && *input.ClearFuelBars
	if input.FuelBars != nil {
		req.FuelBars = input.FuelBars
	} else if clearFuelBars {
		req.FuelBars = nil
	} else if current != nil {
		req.FuelBars = current.FuelBars
	}
	if req.FuelBars != nil && (!vehicleHasFuelLogs(effectiveType) || req.FuelType == "electric") {
		return toolError("capability_not_applicable", "fuel_bars no aplica a este tipo de vehículo", "Solo car y motorcycle no eléctricos admiten fuel_bars; usá clear_fuel_bars=true al cambiar a otro tipo o a electric.")
	}
	if input.Icon == nil {
		if current != nil && strings.TrimSpace(current.Icon) != "" {
			req.Icon = current.Icon
		} else {
			req.Icon = defaultVehicleIcon(effectiveType)
		}
	}

	dryRun, disabled, output := t.writeMode(input.DryRun)
	if disabled != nil {
		return disabled, output, nil
	}

	plannedType := req.VehicleType
	if plannedType == "" {
		plannedType = effectiveType
	}

	if dryRun {
		planned := api.Auto{
			ID:          input.AutoID,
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
			VehicleType: plannedType,
		}
		return jsonResult(WriteOutput{
			Status:  "planned",
			DryRun:  true,
			Planned: autoOutput(&planned),
		})
	}

	auto, err := t.client.UpdateAuto(ctx, input.AutoID, req)
	if err != nil {
		return apiError(err)
	}
	return jsonResult(WriteOutput{
		Status: "updated",
		DryRun: false,
		Auto:   autoOutput(auto),
	})
}
