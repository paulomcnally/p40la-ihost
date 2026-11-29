package autos

import (
	"context"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/paulomcnally/p40la-ihost/internal/mcp/api"
)

// AutoInspectionsListInput es la entrada de auto_inspections_list.
type AutoInspectionsListInput struct {
	AutoID int64 `json:"auto_id" jsonschema:"ID del auto (obligatorio)"`
}

// AutoInspectionsUpdateInput es la entrada de auto_inspections_update.
type AutoInspectionsUpdateInput struct {
	AutoID         int64    `json:"auto_id" jsonschema:"ID del auto (obligatorio)"`
	InspectionID   int64    `json:"inspection_id" jsonschema:"ID de la inspección (obligatorio)"`
	PerformedAt    *string  `json:"performed_at,omitempty" jsonschema:"Fecha YYYY-MM-DD"`
	InspectionYear *int64   `json:"inspection_year,omitempty" jsonschema:"Año del ciclo"`
	InstitutionID  *int64   `json:"institution_id,omitempty" jsonschema:"ID del centro de inspección"`
	Result         *string  `json:"result,omitempty" jsonschema:"approved o rejected"`
	Notes          *string  `json:"notes,omitempty" jsonschema:"Notas"`
	Amount         *float64 `json:"amount,omitempty" jsonschema:"Costo de la inspección"`
	CurrencyID     *int64   `json:"currency_id,omitempty" jsonschema:"ID de la moneda del costo"`
	DryRun         *bool    `json:"dry_run,omitempty" jsonschema:"Si es true solo previsualiza; por defecto true"`
}

// AutoInspectionsDeleteInput es la entrada de auto_inspections_delete.
type AutoInspectionsDeleteInput struct {
	AutoID       int64 `json:"auto_id" jsonschema:"ID del auto (obligatorio)"`
	InspectionID int64 `json:"inspection_id" jsonschema:"ID de la inspección (obligatorio)"`
	DryRun       *bool `json:"dry_run,omitempty" jsonschema:"Si es true solo previsualiza; por defecto true"`
}

type inspectionsAPI interface {
	ListInspections(ctx context.Context, autoID int64) (*api.InspectionList, error)
	UpdateInspection(ctx context.Context, autoID, inspectionID int64, req api.InspectionRequest) (*api.Inspection, error)
	DeleteInspection(ctx context.Context, autoID, inspectionID int64) error
}

func (t *Toolset) inspectionsClient() (inspectionsAPI, *mcp.CallToolResult, any) {
	client, ok := t.client.(inspectionsAPI)
	if !ok {
		result, output, _ := toolError("unsupported", "El cliente MCP no soporta inspecciones de autos.", "")
		return nil, result, output
	}
	return client, nil, nil
}

func (t *Toolset) autoInspectionsList(ctx context.Context, _ *mcp.CallToolRequest, in AutoInspectionsListInput) (*mcp.CallToolResult, any, error) {
	if in.AutoID <= 0 {
		return toolError("invalid_request", "auto_id debe ser mayor que cero", "")
	}
	client, result, output := t.inspectionsClient()
	if client == nil {
		return result, output, nil
	}
	list, err := client.ListInspections(ctx, in.AutoID)
	if err != nil {
		return apiError(err)
	}
	if list == nil {
		return jsonResult(map[string]any{"auto_id": in.AutoID, "items": []any{}})
	}
	return jsonResult(map[string]any{
		"auto_id":  in.AutoID,
		"count":    len(list.Items),
		"items":    list.Items,
		"schedule": list.Schedule,
	})
}

func (t *Toolset) autoInspectionsUpdate(ctx context.Context, _ *mcp.CallToolRequest, in AutoInspectionsUpdateInput) (*mcp.CallToolResult, any, error) {
	if in.AutoID <= 0 || in.InspectionID <= 0 {
		return toolError("invalid_request", "auto_id e inspection_id deben ser mayores que cero", "")
	}
	dryRun, disabled, output := t.writeMode(in.DryRun)
	if disabled != nil {
		return disabled, output, nil
	}
	client, result, output := t.inspectionsClient()
	if client == nil {
		return result, output, nil
	}
	list, err := client.ListInspections(ctx, in.AutoID)
	if err != nil {
		return apiError(err)
	}
	var current *api.Inspection
	if list != nil {
		for i := range list.Items {
			if list.Items[i].ID == in.InspectionID {
				current = &list.Items[i]
				break
			}
		}
	}
	if current == nil {
		return toolError("not_found", "La inspección no existe para ese auto.", "")
	}
	if current.Result == "ignored" {
		return toolError("invalid_request",
			"Los registros ignorados no se editan.",
			"Borralos con auto_inspections_delete y volvé a crearlos si necesitás cambiar el año o el motivo.")
	}

	req := api.InspectionRequest{
		PerformedAt:    current.PerformedAt,
		InspectionYear: current.InspectionYear,
		InstitutionID:  current.InstitutionID,
		Result:         current.Result,
		Notes:          current.Notes,
		Amount:         current.Amount,
		CurrencyID:     current.CurrencyID,
	}
	if in.PerformedAt != nil {
		performedAt, err := t.validateDate(*in.PerformedAt, "inspección")
		if err != nil {
			return toolError("invalid_date", err.Error(), "Usá una fecha YYYY-MM-DD que no sea futura.")
		}
		req.PerformedAt = performedAt
	}
	if in.InspectionYear != nil {
		req.InspectionYear = *in.InspectionYear
	}
	if in.InstitutionID != nil {
		req.InstitutionID = *in.InstitutionID
	}
	if in.Result != nil {
		req.Result = strings.ToLower(strings.TrimSpace(*in.Result))
	}
	if in.Notes != nil {
		req.Notes = strings.TrimSpace(*in.Notes)
	}
	if in.Amount != nil {
		if *in.Amount < 0 {
			return toolError("invalid_value", "amount no puede ser negativo", "")
		}
		req.Amount = *in.Amount
	}
	if in.CurrencyID != nil {
		req.CurrencyID = in.CurrencyID
	}
	if req.Amount > 0 && (req.CurrencyID == nil || *req.CurrencyID <= 0) {
		return toolError("invalid_request", "currency_id es obligatorio cuando amount > 0", "")
	}
	if req.Amount == 0 {
		req.CurrencyID = nil
	}

	if dryRun {
		return jsonResult(map[string]any{
			"status":     "planned",
			"dry_run":    true,
			"inspection": req,
		})
	}
	updated, err := client.UpdateInspection(ctx, in.AutoID, in.InspectionID, req)
	if err != nil {
		return apiError(err)
	}
	return jsonResult(map[string]any{
		"status":     "updated",
		"dry_run":    false,
		"inspection": updated,
	})
}

func (t *Toolset) autoInspectionsDelete(ctx context.Context, _ *mcp.CallToolRequest, in AutoInspectionsDeleteInput) (*mcp.CallToolResult, any, error) {
	if in.AutoID <= 0 || in.InspectionID <= 0 {
		return toolError("invalid_request", "auto_id e inspection_id deben ser mayores que cero", "")
	}
	dryRun, disabled, output := t.writeMode(in.DryRun)
	if disabled != nil {
		return disabled, output, nil
	}
	client, result, output := t.inspectionsClient()
	if client == nil {
		return result, output, nil
	}
	list, err := client.ListInspections(ctx, in.AutoID)
	if err != nil {
		return apiError(err)
	}
	var current *api.Inspection
	if list != nil {
		for i := range list.Items {
			if list.Items[i].ID == in.InspectionID {
				current = &list.Items[i]
				break
			}
		}
	}
	if current == nil {
		return toolError("not_found", "La inspección no existe para ese auto.", "")
	}
	if dryRun {
		return jsonResult(map[string]any{
			"status":     "planned",
			"dry_run":    true,
			"inspection": current,
		})
	}
	if err := client.DeleteInspection(ctx, in.AutoID, in.InspectionID); err != nil {
		return apiError(err)
	}
	return jsonResult(map[string]any{
		"status":        "deleted",
		"dry_run":       false,
		"inspection_id": in.InspectionID,
	})
}
