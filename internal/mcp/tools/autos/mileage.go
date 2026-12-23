package autos

import (
	"context"
	"math"
	"strings"
	"unicode/utf8"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/paulomcnally/p40la-ihost/internal/mcp/api"
)

const maxMileageNoteLength = 1000

// MileageLogListInput es la entrada de auto_mileage_logs_list.
type MileageLogListInput struct {
	AutoID int64  `json:"auto_id" jsonschema:"ID del auto (obligatorio)"`
	LogID  *int64 `json:"log_id,omitempty" jsonschema:"Si se indica, devuelve solo ese registro de kilometraje"`
}

// MileageLogListOutput es la respuesta de auto_mileage_logs_list.
type MileageLogListOutput struct {
	AutoID int64                `json:"auto_id"`
	Count  int                  `json:"count"`
	Items  []api.AutoMileageLog `json:"items"`
}

// MileageLogCreateInput es la entrada de auto_mileage_logs_create.
type MileageLogCreateInput struct {
	AutoID     int64    `json:"auto_id" jsonschema:"ID del auto (obligatorio)"`
	Mileage    int64    `json:"mileage" jsonschema:"Kilometraje del vehículo: entero mayor que cero (obligatorio)"`
	RecordedAt string   `json:"recorded_at" jsonschema:"Fecha y hora local en formato YYYY-MM-DDTHH:MM (obligatorio)"`
	FuelLevel  *float64 `json:"fuel_level,omitempty" jsonschema:"Nivel de combustible en barras, de 1 a fuel_bars en medias barras (por ejemplo 4.5); obligatorio si el auto tiene fuel_bars"`
	Note       *string  `json:"note,omitempty" jsonschema:"Comentario opcional del registro (texto, máximo 1000 caracteres)"`
	DryRun     *bool    `json:"dry_run,omitempty" jsonschema:"Si es true solo previsualiza; por defecto true"`
}

// MileageLogUpdateInput es la entrada de auto_mileage_logs_update.
type MileageLogUpdateInput struct {
	AutoID     int64    `json:"auto_id" jsonschema:"ID del auto (obligatorio)"`
	LogID      int64    `json:"log_id" jsonschema:"ID del registro de kilometraje (obligatorio)"`
	Mileage    *int64   `json:"mileage,omitempty" jsonschema:"Kilometraje entero mayor que cero"`
	RecordedAt *string  `json:"recorded_at,omitempty" jsonschema:"Fecha y hora local en formato YYYY-MM-DDTHH:MM"`
	FuelLevel  *float64 `json:"fuel_level,omitempty" jsonschema:"Nivel de combustible en barras, de 1 a fuel_bars en medias barras; si se omite conserva el actual"`
	Note       *string  `json:"note,omitempty" jsonschema:"Comentario opcional; si se omite conserva el actual y una cadena vacía lo borra (máximo 1000 caracteres)"`
	DryRun     *bool    `json:"dry_run,omitempty" jsonschema:"Si es true solo previsualiza; por defecto true"`
}

// MileageLogDeleteInput es la entrada de auto_mileage_logs_delete.
type MileageLogDeleteInput struct {
	AutoID int64 `json:"auto_id" jsonschema:"ID del auto (obligatorio)"`
	LogID  int64 `json:"log_id" jsonschema:"ID del registro de kilometraje (obligatorio)"`
	DryRun *bool `json:"dry_run,omitempty" jsonschema:"Si es true solo previsualiza; por defecto true"`
}

func (t *Toolset) mileageLogsList(ctx context.Context, _ *mcp.CallToolRequest, input MileageLogListInput) (*mcp.CallToolResult, any, error) {
	if input.AutoID <= 0 {
		return toolError("invalid_request", "auto_id debe ser mayor que cero.", "")
	}
	items, err := t.client.ListMileageLogs(ctx, input.AutoID)
	if err != nil {
		return apiError(err)
	}
	if input.LogID != nil {
		filtered := make([]api.AutoMileageLog, 0, 1)
		for _, item := range items {
			if item.ID == *input.LogID {
				filtered = append(filtered, item)
			}
		}
		items = filtered
	}
	if items == nil {
		items = []api.AutoMileageLog{}
	}
	return jsonResult(MileageLogListOutput{AutoID: input.AutoID, Count: len(items), Items: items})
}

func (t *Toolset) mileageLogsCreate(ctx context.Context, _ *mcp.CallToolRequest, input MileageLogCreateInput) (*mcp.CallToolResult, any, error) {
	if input.AutoID <= 0 {
		return toolError("invalid_request", "auto_id debe ser mayor que cero.", "")
	}
	if input.Mileage <= 0 {
		return toolError("invalid_request", "mileage debe ser un entero mayor que cero.", "")
	}
	recordedAt := strings.TrimSpace(input.RecordedAt)
	if recordedAt == "" {
		return toolError("invalid_request", "recorded_at es obligatorio.", "")
	}
	if err := validateFuelLevelForm(input.FuelLevel); err != nil {
		return toolError("invalid_request", err.Error(), "")
	}
	if err := validateMileageNoteForm(input.Note); err != nil {
		return toolError("invalid_request", err.Error(), "")
	}
	dryRun, disabled, output := t.writeMode(input.DryRun)
	if disabled != nil {
		return disabled, output, nil
	}
	req := api.AutoMileageLogRequest{
		Mileage:    input.Mileage,
		RecordedAt: recordedAt,
		FuelLevel:  input.FuelLevel,
		Note:       input.Note,
	}
	if dryRun {
		return jsonResult(WriteOutput{
			Status:  "planned",
			DryRun:  true,
			Planned: req,
		})
	}
	item, err := t.client.CreateMileageLog(ctx, input.AutoID, req)
	if err != nil {
		return apiError(err)
	}
	return jsonResult(WriteOutput{Status: "created", DryRun: false, MileageLog: item})
}

func (t *Toolset) mileageLogsUpdate(ctx context.Context, _ *mcp.CallToolRequest, input MileageLogUpdateInput) (*mcp.CallToolResult, any, error) {
	if input.AutoID <= 0 || input.LogID <= 0 {
		return toolError("invalid_request", "auto_id y log_id deben ser mayores que cero.", "")
	}
	if input.Mileage == nil && input.RecordedAt == nil && input.FuelLevel == nil && input.Note == nil {
		return toolError("invalid_request", "enviá al menos uno de mileage, recorded_at, fuel_level o note.", "")
	}
	if input.Mileage != nil && *input.Mileage <= 0 {
		return toolError("invalid_request", "mileage debe ser un entero mayor que cero.", "")
	}
	if input.RecordedAt != nil && strings.TrimSpace(*input.RecordedAt) == "" {
		return toolError("invalid_request", "recorded_at no puede quedar vacío.", "")
	}
	if err := validateFuelLevelForm(input.FuelLevel); err != nil {
		return toolError("invalid_request", err.Error(), "")
	}
	if err := validateMileageNoteForm(input.Note); err != nil {
		return toolError("invalid_request", err.Error(), "")
	}
	dryRun, disabled, output := t.writeMode(input.DryRun)
	if disabled != nil {
		return disabled, output, nil
	}
	req := api.AutoMileageLogRequest{}
	if input.Mileage != nil {
		req.Mileage = *input.Mileage
	}
	if input.RecordedAt != nil {
		req.RecordedAt = strings.TrimSpace(*input.RecordedAt)
	}
	if input.FuelLevel != nil {
		req.FuelLevel = input.FuelLevel
	}
	if input.Note != nil {
		req.Note = input.Note
	}
	if dryRun {
		return jsonResult(WriteOutput{Status: "planned", DryRun: true, Planned: req})
	}
	item, err := t.client.UpdateMileageLog(ctx, input.AutoID, input.LogID, req)
	if err != nil {
		return apiError(err)
	}
	return jsonResult(WriteOutput{Status: "updated", DryRun: false, MileageLog: item})
}

func (t *Toolset) mileageLogsDelete(ctx context.Context, _ *mcp.CallToolRequest, input MileageLogDeleteInput) (*mcp.CallToolResult, any, error) {
	if input.AutoID <= 0 || input.LogID <= 0 {
		return toolError("invalid_request", "auto_id y log_id deben ser mayores que cero.", "")
	}
	dryRun, disabled, output := t.writeMode(input.DryRun)
	if disabled != nil {
		return disabled, output, nil
	}
	if dryRun {
		return jsonResult(WriteOutput{
			Status:  "planned",
			DryRun:  true,
			Planned: map[string]any{"auto_id": input.AutoID, "log_id": input.LogID},
		})
	}
	if err := t.client.DeleteMileageLog(ctx, input.AutoID, input.LogID); err != nil {
		return apiError(err)
	}
	return jsonResult(map[string]any{"status": "deleted", "dry_run": false, "auto_id": input.AutoID, "log_id": input.LogID})
}

func validateMileageNoteForm(note *string) error {
	if note == nil {
		return nil
	}
	if utf8.RuneCountInString(strings.TrimSpace(*note)) > maxMileageNoteLength {
		return errInvalidMileageNote
	}
	return nil
}

type mileageNoteError string

func (e mileageNoteError) Error() string { return string(e) }

const errInvalidMileageNote mileageNoteError = "note no puede superar los 1000 caracteres."

func validateFuelLevelForm(fuelLevel *float64) error {
	if fuelLevel == nil {
		return nil
	}
	value := *fuelLevel
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return errInvalidFuelLevel
	}
	if value < 1 {
		return errInvalidFuelLevel
	}
	if math.Abs(value*2-math.Round(value*2)) > 1e-9 {
		return errInvalidFuelLevel
	}
	return nil
}

type fuelLevelError string

func (e fuelLevelError) Error() string { return string(e) }

const errInvalidFuelLevel fuelLevelError = "fuel_level debe ser un número mayor o igual a 1 y múltiplo de 0.5 (por ejemplo 4.5)."
