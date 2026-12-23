package autos

import (
	"errors"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/paulomcnally/p40la-ihost/internal/mcp/api"
	"github.com/paulomcnally/p40la-ihost/internal/mcp/tools/toolkit"
)

// jsonResult y toolError delegan en el toolkit compartido para que todas las
// tools devuelvan el mismo formato.
var (
	jsonResult = toolkit.JSONResult
	toolError  = toolkit.ToolError
)

// AutoOutput es un auto resumido para las respuestas del MCP.
type AutoOutput struct {
	ID          int64  `json:"id"`
	Year        int64  `json:"year"`
	Brand       string `json:"brand"`
	Model       string `json:"model"`
	Color       string `json:"color"`
	Icon        string `json:"icon"`
	Motor       string `json:"motor,omitempty"`
	Chasis      string `json:"chasis,omitempty"`
	VIN         string `json:"vin,omitempty"`
	Placa       string `json:"placa,omitempty"`
	FuelType    string `json:"fuel_type,omitempty"`
	FuelBars    *int64 `json:"fuel_bars,omitempty"`
	VehicleType string `json:"vehicle_type,omitempty"`
}

// WriteOutput es la respuesta común de las tools de escritura.
type WriteOutput struct {
	Status      string                  `json:"status"`
	DryRun      bool                    `json:"dry_run"`
	Auto        *AutoOutput             `json:"auto,omitempty"`
	Planned     any                     `json:"planned,omitempty"`
	Maintenance *api.Maintenance        `json:"maintenance,omitempty"`
	Items       []api.MaintenanceItem   `json:"items,omitempty"`
	Partial     bool                    `json:"partial,omitempty"`
	Warnings    []string                `json:"warnings,omitempty"`
	Inspection  *api.Inspection         `json:"inspection,omitempty"`
	Schedule    *api.InspectionSchedule `json:"schedule,omitempty"`
	Insurance   *api.Insurance          `json:"insurance,omitempty"`
	FuelLog     *api.AutoFuelLog        `json:"fuel_log,omitempty"`
	MileageLog  *api.AutoMileageLog     `json:"mileage_log,omitempty"`
	Claim       *api.ClaimDetail        `json:"claim,omitempty"`
}

func autoOutput(auto *api.Auto) *AutoOutput {
	if auto == nil {
		return nil
	}
	return &AutoOutput{
		ID:          auto.ID,
		Year:        auto.Year,
		Brand:       auto.Brand,
		Model:       auto.Model,
		Color:       auto.Color,
		Icon:        auto.Icon,
		Motor:       auto.Motor,
		Chasis:      auto.Chasis,
		VIN:         auto.VIN,
		Placa:       auto.Placa,
		FuelType:    auto.FuelType,
		FuelBars:    auto.FuelBars,
		VehicleType: auto.VehicleType,
	}
}

func apiError(err error) (*mcp.CallToolResult, any, error) {
	var apiErr *api.APIError
	if errors.As(err, &apiErr) {
		code := apiErr.Code
		hint := hintForCode(code)
		message := apiErr.Message
		if code == "invalid_request" && strings.Contains(strings.ToLower(message), "unique") {
			code = "already_exists"
			hint = "El auto ya tiene asociado ese servicio; usá autos_list para verificarlo."
		}
		return toolError(code, message, hint)
	}
	return toolkit.APIError(err)
}

func hintForCode(code string) string {
	switch code {
	case "auth_failed":
		return "Revisá P40LA_API_KEY y que scripts/create-api-key.sh haya provisionado la key."
	case "not_found":
		return "Verificá el auto_id, maintenance_id o service_id en la UI o con autos_list."
	case "institution_category":
		return "El mantenimiento requiere un taller y la inspección un centro de inspección mecánica."
	case "writes_disabled":
		return "Definí P40LA_MCP_ALLOW_WRITES=true para ejecutar cambios."
	case "inspection_year_conflict":
		return "Ese año ya tiene una inspección aprobada o un registro ignorado; usá auto_inspections_list para verificarlo."
	case "inspection_ignored_read_only":
		return "Los registros ignorados no se editan; borralos con auto_inspections_delete y volvé a crearlos."
	case "claim_not_approved":
		return "Solo se pueden asociar reparaciones a un reclamo aprobado; usá auto_claims_get para verificarlo."
	case "claim_has_repairs":
		return "El reclamo tiene reparaciones asociadas; desasociá o borrá las reparaciones antes de eliminarlo o desaprobarlo."
	case "service_has_claims":
		return "La póliza tiene reclamos asociados; no se puede desasociar ni eliminar mientras existan."
	case "capability_not_applicable":
		return "La función no aplica al tipo de vehículo. Revisá vehicle_type con autos_list; solo car y motorcycle admiten combustible, seguro e inspección."
	case "auto_has_dependencies":
		return "El vehículo tiene pólizas o alquileres asociados. Eliminá esos registros antes de borrarlo."
	case "vehicle_type_invalid":
		return "vehicle_type debe ser car, motorcycle, bicycle, e_scooter u other."
	case "fuel_bars_invalid":
		return "fuel_bars debe ser un entero entre 2 y 20; solo aplica a car y motorcycle no eléctricos."
	case "fuel_bars_in_use":
		return "El vehículo tiene registros de kilometraje con nivel de combustible; no se pueden quitar las barras."
	case "fuel_bars_below_recorded_level":
		return "El nuevo fuel_bars no puede ser menor que el máximo fuel_level ya registrado; revisá auto_mileage_logs_list."
	case "fuel_level_required":
		return "El vehículo tiene fuel_bars configurado: enviá fuel_level entre 1 y fuel_bars (en medios, por ejemplo 4.5)."
	case "fuel_bars_required":
		return "Configurá fuel_bars en el vehículo con autos_update antes de registrar fuel_level."
	case "fuel_level_out_of_range":
		return "fuel_level debe estar entre 1 y fuel_bars (en medios, por ejemplo 4.5)."
	case "mileage_out_of_order":
		return "El kilometraje debe ser no decreciente en el tiempo: revisá auto_mileage_logs_list."
	default:
		return ""
	}
}
