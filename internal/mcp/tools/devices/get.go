package devices

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/paulomcnally/p40la-ihost/internal/mcp/tools/toolkit"
)

// getInput es la entrada de home_device_get.
type getInput struct {
	HomeID   int64 `json:"home_id" jsonschema:"ID de la vivienda (obligatorio)"`
	DeviceID int64 `json:"device_id" jsonschema:"ID del dispositivo (obligatorio)"`
}

func (t *Toolset) registerGet(server *mcp.Server) {
	openWorld := false
	mcp.AddTool(server, &mcp.Tool{
		Name: "home_device_get",
		Description: "Devuelve el detalle completo de un dispositivo de una vivienda: identificación, tipo, " +
			"atributos técnicos, capabilities, protocolo, host, MAC, integration_ref, estado y marcas de tiempo. " +
			"Solo lectura.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: &openWorld},
	}, t.get)
}

func (t *Toolset) get(ctx context.Context, _ *mcp.CallToolRequest, input getInput) (*mcp.CallToolResult, any, error) {
	if input.HomeID <= 0 {
		return toolkit.ToolError("invalid_request", "home_id debe ser mayor que cero", "")
	}
	if input.DeviceID <= 0 {
		return toolkit.ToolError("invalid_request", "device_id debe ser mayor que cero", "")
	}
	device, err := t.client.GetHomeDevice(ctx, input.HomeID, input.DeviceID)
	if err != nil {
		return toolkit.APIError(err)
	}
	return toolkit.JSONResult(map[string]any{"device": device})
}
