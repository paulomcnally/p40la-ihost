package devices

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/paulomcnally/p40la-ihost/internal/mcp/tools/toolkit"
)

// deleteInput es la entrada de home_device_delete.
type deleteInput struct {
	HomeID   int64 `json:"home_id" jsonschema:"ID de la vivienda (obligatorio)"`
	DeviceID int64 `json:"device_id" jsonschema:"ID del dispositivo (obligatorio)"`
	DryRun   *bool `json:"dry_run,omitempty" jsonschema:"Si es true solo previsualiza; por defecto true"`
}

func (t *Toolset) registerDelete(server *mcp.Server) {
	destructive := true
	idempotent := true
	openWorld := false
	mcp.AddTool(server, &mcp.Tool{
		Name: "home_device_delete",
		Description: "Elimina un dispositivo y sus atributos y capabilities en cascada. Es destructivo e " +
			"irreversible: se recomienda archivar antes con home_device_status. dry_run viene activado por " +
			"defecto y la vista previa devuelve la identificación y los conteos; para borrar se requiere " +
			"dry_run=false y P40LA_MCP_ALLOW_WRITES=true.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: &destructive, IdempotentHint: idempotent, OpenWorldHint: &openWorld},
	}, t.delete)
}

func (t *Toolset) delete(ctx context.Context, _ *mcp.CallToolRequest, input deleteInput) (*mcp.CallToolResult, any, error) {
	if input.HomeID <= 0 {
		return toolkit.ToolError("invalid_request", "home_id debe ser mayor que cero", "")
	}
	if input.DeviceID <= 0 {
		return toolkit.ToolError("invalid_request", "device_id debe ser mayor que cero", "")
	}

	dryRun, disabled, output := t.writeMode(input.DryRun)
	if disabled != nil {
		return disabled, output, nil
	}

	if dryRun {
		current, err := t.client.GetHomeDevice(ctx, input.HomeID, input.DeviceID)
		if err != nil {
			return toolkit.APIError(err)
		}
		return toolkit.JSONResult(map[string]any{
			"status":  "planned",
			"dry_run": true,
			"device": map[string]any{
				"id":               current.ID,
				"name":             current.Name,
				"status":           current.Status,
				"attribute_count":  current.AttributeCount,
				"capability_count": current.CapabilityCount,
			},
		})
	}

	if err := t.client.DeleteHomeDevice(ctx, input.HomeID, input.DeviceID); err != nil {
		return toolkit.APIError(err)
	}
	return toolkit.JSONResult(map[string]any{
		"status":    "deleted",
		"dry_run":   false,
		"device_id": input.DeviceID,
	})
}
