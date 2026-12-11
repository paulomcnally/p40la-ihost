package autos

import (
	"context"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/paulomcnally/p40la-ihost/internal/mcp/api"
)

// AutoMaintenancesListInput es la entrada de auto_maintenances_list.
type AutoMaintenancesListInput struct {
	AutoID int64 `json:"auto_id" jsonschema:"ID del auto (obligatorio)"`
}

// AutoMaintenancesGetInput es la entrada de auto_maintenances_get.
type AutoMaintenancesGetInput struct {
	AutoID        int64 `json:"auto_id" jsonschema:"ID del auto (obligatorio)"`
	MaintenanceID int64 `json:"maintenance_id" jsonschema:"ID del mantenimiento (obligatorio)"`
}

// AutoMaintenancesUpdateInput es la entrada de auto_maintenances_update.
type AutoMaintenancesUpdateInput struct {
	AutoID        int64   `json:"auto_id" jsonschema:"ID del auto (obligatorio)"`
	MaintenanceID int64   `json:"maintenance_id" jsonschema:"ID del mantenimiento (obligatorio)"`
	PerformedAt   *string `json:"performed_at,omitempty" jsonschema:"Fecha YYYY-MM-DD, no futura"`
	Mileage       *int64  `json:"mileage,omitempty" jsonschema:"Kilometraje"`
	InstitutionID *int64  `json:"institution_id,omitempty" jsonschema:"ID del taller mecánico"`
	Description   *string `json:"description,omitempty" jsonschema:"Descripción"`
	CurrencyID    *int64  `json:"currency_id,omitempty" jsonschema:"ID de la moneda"`
	ClaimID       *int64  `json:"claim_id,omitempty" jsonschema:"ID de un reclamo aprobado; 0 o null para desasociar"`
	DryRun        *bool   `json:"dry_run,omitempty" jsonschema:"Si es true solo previsualiza; por defecto true"`
}

// AutoMaintenancesDeleteInput es la entrada de auto_maintenances_delete.
type AutoMaintenancesDeleteInput struct {
	AutoID        int64 `json:"auto_id" jsonschema:"ID del auto (obligatorio)"`
	MaintenanceID int64 `json:"maintenance_id" jsonschema:"ID del mantenimiento (obligatorio)"`
	DryRun        *bool `json:"dry_run,omitempty" jsonschema:"Si es true solo previsualiza; por defecto true"`
}

func (t *Toolset) autoMaintenancesList(ctx context.Context, _ *mcp.CallToolRequest, in AutoMaintenancesListInput) (*mcp.CallToolResult, any, error) {
	if in.AutoID <= 0 {
		return toolError("invalid_request", "auto_id debe ser mayor que cero", "")
	}
	list, err := t.client.ListMaintenances(ctx, in.AutoID)
	if err != nil {
		return apiError(err)
	}
	if list == nil {
		return jsonResult(map[string]any{"auto_id": in.AutoID, "items": []any{}})
	}
	return jsonResult(map[string]any{
		"auto_id":            in.AutoID,
		"count":              len(list.Items),
		"items":              list.Items,
		"latest_mileage":     list.LatestMileage,
		"totals_by_currency": list.TotalsByCurrency,
	})
}

func (t *Toolset) autoMaintenancesGet(ctx context.Context, _ *mcp.CallToolRequest, in AutoMaintenancesGetInput) (*mcp.CallToolResult, any, error) {
	if in.AutoID <= 0 || in.MaintenanceID <= 0 {
		return toolError("invalid_request", "auto_id y maintenance_id deben ser mayores que cero", "")
	}
	detail, err := t.client.GetMaintenance(ctx, in.AutoID, in.MaintenanceID)
	if err != nil {
		return apiError(err)
	}
	return jsonResult(map[string]any{"auto_id": in.AutoID, "maintenance": detail})
}

func (t *Toolset) autoMaintenancesUpdate(ctx context.Context, _ *mcp.CallToolRequest, in AutoMaintenancesUpdateInput) (*mcp.CallToolResult, any, error) {
	if in.AutoID <= 0 || in.MaintenanceID <= 0 {
		return toolError("invalid_request", "auto_id y maintenance_id deben ser mayores que cero", "")
	}
	dryRun, disabled, output := t.writeMode(in.DryRun)
	if disabled != nil {
		return disabled, output, nil
	}
	current, err := t.client.GetMaintenance(ctx, in.AutoID, in.MaintenanceID)
	if err != nil {
		return apiError(err)
	}
	req := api.MaintenanceRequest{
		PerformedAt:   current.PerformedAt,
		Mileage:       current.Mileage,
		InstitutionID: current.InstitutionID,
		Description:   current.Description,
		CurrencyID:    current.CurrencyID,
		ClaimID:       current.ClaimID,
	}
	if in.PerformedAt != nil {
		performedAt, err := t.validateDate(*in.PerformedAt, "mantenimiento")
		if err != nil {
			return toolError("invalid_date", err.Error(), "Usá una fecha YYYY-MM-DD que no sea futura.")
		}
		req.PerformedAt = performedAt
	}
	if in.Mileage != nil {
		if *in.Mileage < 0 {
			return toolError("invalid_request", "el kilometraje no puede ser negativo", "")
		}
		req.Mileage = *in.Mileage
	}
	if in.InstitutionID != nil {
		req.InstitutionID = *in.InstitutionID
	}
	if in.Description != nil {
		req.Description = strings.TrimSpace(*in.Description)
	}
	if in.CurrencyID != nil {
		req.CurrencyID = *in.CurrencyID
	}
	if in.ClaimID != nil {
		if *in.ClaimID <= 0 {
			req.ClaimID = nil
		} else {
			value := *in.ClaimID
			req.ClaimID = &value
		}
	}

	if dryRun {
		return jsonResult(WriteOutput{
			Status: "planned",
			DryRun: true,
			Planned: map[string]any{
				"auto_id":        in.AutoID,
				"maintenance_id": in.MaintenanceID,
				"maintenance":    req,
			},
		})
	}
	updated, err := t.client.UpdateMaintenance(ctx, in.AutoID, in.MaintenanceID, req)
	if err != nil {
		return apiError(err)
	}
	return jsonResult(WriteOutput{
		Status:      "updated",
		DryRun:      false,
		Maintenance: updated,
	})
}

func (t *Toolset) autoMaintenancesDelete(ctx context.Context, _ *mcp.CallToolRequest, in AutoMaintenancesDeleteInput) (*mcp.CallToolResult, any, error) {
	if in.AutoID <= 0 || in.MaintenanceID <= 0 {
		return toolError("invalid_request", "auto_id y maintenance_id deben ser mayores que cero", "")
	}
	dryRun, disabled, output := t.writeMode(in.DryRun)
	if disabled != nil {
		return disabled, output, nil
	}
	if _, err := t.client.GetMaintenance(ctx, in.AutoID, in.MaintenanceID); err != nil {
		return apiError(err)
	}
	if dryRun {
		return jsonResult(WriteOutput{
			Status: "planned",
			DryRun: true,
			Planned: map[string]any{
				"auto_id":        in.AutoID,
				"maintenance_id": in.MaintenanceID,
			},
		})
	}
	if err := t.client.DeleteMaintenance(ctx, in.AutoID, in.MaintenanceID); err != nil {
		return apiError(err)
	}
	return jsonResult(WriteOutput{
		Status: "deleted",
		DryRun: false,
		Planned: map[string]any{
			"auto_id":        in.AutoID,
			"maintenance_id": in.MaintenanceID,
		},
	})
}
