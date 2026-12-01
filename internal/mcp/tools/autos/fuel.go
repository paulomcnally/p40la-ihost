package autos

import (
	"context"
	"fmt"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/paulomcnally/p40la-ihost/internal/mcp/api"
)

// FuelLogListInput es la entrada de auto_fuel_logs_list.
type FuelLogListInput struct {
	AutoID int64  `json:"auto_id" jsonschema:"ID del auto (obligatorio)"`
	LogID  *int64 `json:"log_id,omitempty" jsonschema:"Si se indica, devuelve solo esa carga"`
}

// FuelLogListOutput es la respuesta de auto_fuel_logs_list.
type FuelLogListOutput struct {
	AutoID int64             `json:"auto_id"`
	Count  int               `json:"count"`
	Items  []api.AutoFuelLog `json:"items"`
}

// FuelLogCreateInput es la entrada de auto_fuel_logs_create.
type FuelLogCreateInput struct {
	AutoID        int64   `json:"auto_id" jsonschema:"ID del auto (obligatorio)"`
	FilledOn      string  `json:"filled_on" jsonschema:"Fecha de la carga en formato YYYY-MM-DD (obligatorio)"`
	FuelType      *string `json:"fuel_type,omitempty" jsonschema:"gasoline o diesel; si se omite usa el tipo del auto"`
	Quantity      float64 `json:"quantity" jsonschema:"Cantidad cargada, mayor que cero (obligatorio)"`
	Unit          string  `json:"unit" jsonschema:"Unidad: liters o gallons (obligatorio)"`
	Amount        float64 `json:"amount" jsonschema:"Monto pagado, mayor que cero (obligatorio)"`
	CurrencyID    int64   `json:"currency_id" jsonschema:"ID de la moneda (obligatorio)"`
	InstitutionID int64   `json:"institution_id" jsonschema:"ID de la institución gasolinera (obligatorio)"`
	DryRun        *bool   `json:"dry_run,omitempty" jsonschema:"Si es true solo previsualiza; por defecto true"`
}

// FuelLogUpdateInput es la entrada de auto_fuel_logs_update.
type FuelLogUpdateInput struct {
	AutoID        int64    `json:"auto_id" jsonschema:"ID del auto (obligatorio)"`
	LogID         int64    `json:"log_id" jsonschema:"ID de la carga (obligatorio)"`
	FilledOn      *string  `json:"filled_on,omitempty" jsonschema:"Fecha YYYY-MM-DD"`
	FuelType      *string  `json:"fuel_type,omitempty" jsonschema:"gasoline o diesel"`
	Quantity      *float64 `json:"quantity,omitempty" jsonschema:"Cantidad cargada"`
	Unit          *string  `json:"unit,omitempty" jsonschema:"liters o gallons"`
	Amount        *float64 `json:"amount,omitempty" jsonschema:"Monto pagado"`
	CurrencyID    *int64   `json:"currency_id,omitempty" jsonschema:"ID de la moneda"`
	InstitutionID *int64   `json:"institution_id,omitempty" jsonschema:"ID de la gasolinera"`
	DryRun        *bool    `json:"dry_run,omitempty" jsonschema:"Si es true solo previsualiza; por defecto true"`
}

// FuelLogDeleteInput es la entrada de auto_fuel_logs_delete.
type FuelLogDeleteInput struct {
	AutoID int64 `json:"auto_id" jsonschema:"ID del auto (obligatorio)"`
	LogID  int64 `json:"log_id" jsonschema:"ID de la carga (obligatorio)"`
	DryRun *bool `json:"dry_run,omitempty" jsonschema:"Si es true solo previsualiza; por defecto true"`
}

func (t *Toolset) fuelLogsList(ctx context.Context, _ *mcp.CallToolRequest, input FuelLogListInput) (*mcp.CallToolResult, any, error) {
	if input.AutoID <= 0 {
		return toolError("invalid_request", "auto_id debe ser mayor que cero.", "")
	}
	items, err := t.client.ListFuelLogs(ctx, input.AutoID)
	if err != nil {
		return apiError(err)
	}
	if input.LogID != nil {
		filtered := make([]api.AutoFuelLog, 0, 1)
		for _, item := range items {
			if item.ID == *input.LogID {
				filtered = append(filtered, item)
			}
		}
		items = filtered
	}
	if items == nil {
		items = []api.AutoFuelLog{}
	}
	return jsonResult(FuelLogListOutput{AutoID: input.AutoID, Count: len(items), Items: items})
}

func (t *Toolset) fuelLogsCreate(ctx context.Context, _ *mcp.CallToolRequest, input FuelLogCreateInput) (*mcp.CallToolResult, any, error) {
	if err := validateFuelLogFields(input.FilledOn, input.FuelType, input.Quantity, input.Unit, input.Amount, input.CurrencyID, input.InstitutionID); err != nil {
		return toolError("invalid_request", err.Error(), fuelLogHint())
	}
	dryRun, disabled, output := t.writeMode(input.DryRun)
	if disabled != nil {
		return disabled, output, nil
	}
	req := api.AutoFuelLogRequest{
		FilledOn:      strings.TrimSpace(input.FilledOn),
		FuelType:      stringValue(input.FuelType, ""),
		Quantity:      input.Quantity,
		Unit:          strings.ToLower(strings.TrimSpace(input.Unit)),
		Amount:        input.Amount,
		CurrencyID:    input.CurrencyID,
		InstitutionID: input.InstitutionID,
	}
	if dryRun {
		return jsonResult(WriteOutput{
			Status:  "planned",
			DryRun:  true,
			Planned: req,
		})
	}
	item, err := t.client.CreateFuelLog(ctx, input.AutoID, req)
	if err != nil {
		return apiError(err)
	}
	return jsonResult(WriteOutput{Status: "created", DryRun: false, FuelLog: item})
}

func (t *Toolset) fuelLogsUpdate(ctx context.Context, _ *mcp.CallToolRequest, input FuelLogUpdateInput) (*mcp.CallToolResult, any, error) {
	if input.AutoID <= 0 || input.LogID <= 0 {
		return toolError("invalid_request", "auto_id y log_id deben ser mayores que cero.", "")
	}
	if input.FilledOn != nil && strings.TrimSpace(*input.FilledOn) == "" {
		return toolError("invalid_request", "filled_on no puede quedar vacío.", "")
	}
	if input.Quantity != nil && *input.Quantity <= 0 {
		return toolError("invalid_request", "quantity debe ser mayor que cero.", "")
	}
	if input.Amount != nil && *input.Amount <= 0 {
		return toolError("invalid_request", "amount debe ser mayor que cero.", "")
	}
	dryRun, disabled, output := t.writeMode(input.DryRun)
	if disabled != nil {
		return disabled, output, nil
	}
	req := api.AutoFuelLogRequest{}
	if input.FilledOn != nil {
		req.FilledOn = strings.TrimSpace(*input.FilledOn)
	}
	if input.FuelType != nil {
		req.FuelType = strings.ToLower(strings.TrimSpace(*input.FuelType))
	}
	if input.Quantity != nil {
		req.Quantity = *input.Quantity
	}
	if input.Unit != nil {
		req.Unit = strings.ToLower(strings.TrimSpace(*input.Unit))
	}
	if input.Amount != nil {
		req.Amount = *input.Amount
	}
	if input.CurrencyID != nil {
		req.CurrencyID = *input.CurrencyID
	}
	if input.InstitutionID != nil {
		req.InstitutionID = *input.InstitutionID
	}
	if dryRun {
		return jsonResult(WriteOutput{Status: "planned", DryRun: true, Planned: req})
	}
	item, err := t.client.UpdateFuelLog(ctx, input.AutoID, input.LogID, req)
	if err != nil {
		return apiError(err)
	}
	return jsonResult(WriteOutput{Status: "updated", DryRun: false, FuelLog: item})
}

func (t *Toolset) fuelLogsDelete(ctx context.Context, _ *mcp.CallToolRequest, input FuelLogDeleteInput) (*mcp.CallToolResult, any, error) {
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
	if err := t.client.DeleteFuelLog(ctx, input.AutoID, input.LogID); err != nil {
		return apiError(err)
	}
	return jsonResult(map[string]any{"status": "deleted", "dry_run": false, "auto_id": input.AutoID, "log_id": input.LogID})
}

func validateFuelLogFields(filledOn string, fuelType *string, quantity float64, unit string, amount float64, currencyID, institutionID int64) error {
	if strings.TrimSpace(filledOn) == "" {
		return fmt.Errorf("filled_on es obligatorio")
	}
	if fuelType != nil {
		value := strings.ToLower(strings.TrimSpace(*fuelType))
		if value != "" && value != "gasoline" && value != "diesel" {
			return fmt.Errorf("fuel_type debe ser gasoline o diesel")
		}
	}
	if quantity <= 0 {
		return fmt.Errorf("quantity debe ser mayor que cero")
	}
	unit = strings.ToLower(strings.TrimSpace(unit))
	if unit != "liters" && unit != "gallons" {
		return fmt.Errorf("unit debe ser liters o gallons")
	}
	if amount <= 0 {
		return fmt.Errorf("amount debe ser mayor que cero")
	}
	if currencyID <= 0 {
		return fmt.Errorf("currency_id es obligatorio")
	}
	if institutionID <= 0 {
		return fmt.Errorf("institution_id es obligatorio")
	}
	return nil
}

func fuelLogHint() string {
	return "Usá entities_search con entity=institution para obtener el ID de una gasolinera y autos_list para el auto. La gasolinera debe tener categoría gas_station."
}
