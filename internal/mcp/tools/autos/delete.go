package autos

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// deleteInput es la entrada de autos_delete (SPEC-191).
type deleteInput struct {
	AutoID int64 `json:"auto_id" jsonschema:"ID del vehículo a eliminar (obligatorio)"`
	DryRun *bool `json:"dry_run,omitempty" jsonschema:"Si es true solo previsualiza; por defecto true"`
}

func (t *Toolset) deleteAuto(ctx context.Context, _ *mcp.CallToolRequest, input deleteInput) (*mcp.CallToolResult, any, error) {
	if input.AutoID <= 0 {
		return toolError("invalid_request", "auto_id debe ser mayor que cero", "")
	}

	dryRun, disabled, output := t.writeMode(input.DryRun)
	if disabled != nil {
		return disabled, output, nil
	}

	current, err := t.client.GetAuto(ctx, input.AutoID)
	if err != nil {
		return apiError(err)
	}

	if dryRun {
		return jsonResult(map[string]any{
			"status":  "planned",
			"dry_run": true,
			"auto":    autoOutput(current),
			"warnings": []string{
				"El borrado elimina también los mantenimientos, inspecciones, cargas de combustible, registros de kilometraje y reclamos del vehículo.",
				"Si el vehículo tiene pólizas o alquileres, la API rechaza el borrado con auto_has_dependencies.",
			},
		})
	}

	if err := t.client.DeleteAuto(ctx, input.AutoID); err != nil {
		return apiError(err)
	}
	return jsonResult(map[string]any{
		"status":  "deleted",
		"dry_run": false,
		"auto_id": input.AutoID,
	})
}
