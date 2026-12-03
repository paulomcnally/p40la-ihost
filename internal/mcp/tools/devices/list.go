package devices

import (
	"context"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/paulomcnally/p40la-ihost/internal/mcp/api"
	"github.com/paulomcnally/p40la-ihost/internal/mcp/tools/toolkit"
)

// listInput es la entrada de home_device_list.
type listInput struct {
	HomeID int64   `json:"home_id" jsonschema:"ID de la vivienda (obligatorio)"`
	Status *string `json:"status,omitempty" jsonschema:"Filtra por estado: active o archived"`
	TypeID *int64  `json:"type_id,omitempty" jsonschema:"Filtra por tipo de dispositivo (mayor que cero)"`
	Query  *string `json:"query,omitempty" jsonschema:"Texto en nombre, marca, modelo o número de serie (máximo 120)"`
	Limit  *int    `json:"limit,omitempty" jsonschema:"Máximo de dispositivos a devolver (1-500; por defecto 100)"`
}

func (t *Toolset) registerList(server *mcp.Server) {
	openWorld := false
	mcp.AddTool(server, &mcp.Tool{
		Name: "home_device_list",
		Description: "Lista los dispositivos de una vivienda con filtros de estado, tipo y texto. Devuelve una " +
			"proyección acotada (sin notes, host ni integration_ref) con los conteos del hogar. " +
			"Usá home_device_get para el detalle completo. Solo lectura.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: &openWorld},
	}, t.list)
}

func (t *Toolset) list(ctx context.Context, _ *mcp.CallToolRequest, input listInput) (*mcp.CallToolResult, any, error) {
	if input.HomeID <= 0 {
		return toolkit.ToolError("invalid_request", "home_id debe ser mayor que cero", "")
	}
	filter := api.HomeDeviceFilter{}
	if input.Status != nil && strings.TrimSpace(*input.Status) != "" {
		status := strings.TrimSpace(*input.Status)
		if !contains(validStatuses, status) {
			return toolkit.ToolError("invalid_status", "status debe ser active o archived", "")
		}
		filter.Status = status
	}
	if input.TypeID != nil {
		if *input.TypeID <= 0 {
			return toolkit.ToolError("invalid_request", "type_id debe ser mayor que cero", "")
		}
		filter.TypeID = *input.TypeID
	}
	if input.Query != nil {
		query := strings.TrimSpace(*input.Query)
		if runeLen(query) > maxQueryLen {
			return toolkit.ToolError("invalid_request", "query no puede superar los 120 caracteres", "")
		}
		filter.Query = query
	}
	limit := defaultListLimit
	if input.Limit != nil {
		if *input.Limit < 1 || *input.Limit > maxListLimit {
			return toolkit.ToolError("invalid_request", "limit debe estar entre 1 y 500", "")
		}
		limit = *input.Limit
	}
	filter.Limit = limit

	result, err := t.client.ListHomeDevices(ctx, input.HomeID, filter)
	if err != nil {
		return toolkit.APIError(err)
	}
	devices := make([]map[string]any, 0, len(result.Items))
	for _, item := range result.Items {
		devices = append(devices, projectDevice(item))
	}
	return toolkit.JSONResult(map[string]any{
		"home_id":        input.HomeID,
		"count":          len(devices),
		"home_total":     result.Total,
		"active_count":   result.ActiveCount,
		"archived_count": result.ArchivedCount,
		"truncated":      len(result.Items) == limit,
		"devices":        devices,
	})
}
