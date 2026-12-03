package devices

import (
	"context"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/paulomcnally/p40la-ihost/internal/mcp/tools/toolkit"
)

// statusInput es la entrada de home_device_status.
type statusInput struct {
	HomeID   int64  `json:"home_id" jsonschema:"ID de la vivienda (obligatorio)"`
	DeviceID int64  `json:"device_id" jsonschema:"ID del dispositivo (obligatorio)"`
	Status   string `json:"status" jsonschema:"Estado destino: archived o active"`
	DryRun   *bool  `json:"dry_run,omitempty" jsonschema:"Si es true solo previsualiza; por defecto true"`
}

func (t *Toolset) registerStatus(server *mcp.Server) {
	destructive := true
	idempotent := true
	openWorld := false
	mcp.AddTool(server, &mcp.Tool{
		Name: "home_device_status",
		Description: "Archiva (archived) o restaura (active) un dispositivo sin borrar sus datos. Archivarlo lo " +
			"oculta de la unicidad de dispositivos activos; restaurarlo vuelve a validarla y puede devolver 409 si " +
			"otro activo ya usa el nombre, el serial o la MAC. Es la alternativa recomendada a home_device_delete. " +
			"dry_run viene activado por defecto; para escribir se requiere P40LA_MCP_ALLOW_WRITES=true.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: &destructive, IdempotentHint: idempotent, OpenWorldHint: &openWorld},
	}, t.status)
}

func (t *Toolset) status(ctx context.Context, _ *mcp.CallToolRequest, input statusInput) (*mcp.CallToolResult, any, error) {
	if input.HomeID <= 0 {
		return toolkit.ToolError("invalid_request", "home_id debe ser mayor que cero", "")
	}
	if input.DeviceID <= 0 {
		return toolkit.ToolError("invalid_request", "device_id debe ser mayor que cero", "")
	}
	status := strings.TrimSpace(input.Status)
	if !contains(validStatuses, status) {
		return toolkit.ToolError("invalid_status", "status debe ser active o archived", "")
	}

	dryRun, disabled, output := t.writeMode(input.DryRun)
	if disabled != nil {
		return disabled, output, nil
	}

	current, err := t.client.GetHomeDevice(ctx, input.HomeID, input.DeviceID)
	if err != nil {
		return toolkit.APIError(err)
	}
	if current.Status == status {
		return toolkit.JSONResult(map[string]any{
			"status":  "unchanged",
			"dry_run": dryRun,
			"device":  current,
		})
	}
	if dryRun {
		return toolkit.JSONResult(map[string]any{
			"status":        "planned",
			"dry_run":       true,
			"target_status": status,
			"device":        current,
		})
	}

	updated, err := t.client.SetHomeDeviceStatus(ctx, input.HomeID, input.DeviceID, status)
	if err != nil {
		return toolkit.APIError(err)
	}
	result := "archived"
	if status == "active" {
		result = "restored"
	}
	return toolkit.JSONResult(map[string]any{
		"status":  result,
		"dry_run": false,
		"device":  updated,
	})
}
