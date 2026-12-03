package devices

import (
	"context"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/paulomcnally/p40la-ihost/internal/mcp/tools/toolkit"
)

// typeListInput es la entrada de home_device_type_list.
type typeListInput struct {
	Query *string `json:"query,omitempty" jsonschema:"Texto opcional para filtrar por nombre o slug (máximo 60 caracteres)"`
}

func (t *Toolset) registerTypeList(server *mcp.Server) {
	openWorld := false
	mcp.AddTool(server, &mcp.Tool{
		Name: "home_device_type_list",
		Description: "Lista el catálogo abierto de tipos de dispositivo (id, slug, name, icon, is_system, sort_order). " +
			"Usala antes de home_device_create para elegir el type_id. query filtra por nombre o slug sin distinguir " +
			"mayúsculas ni acentos. Solo lectura.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: &openWorld},
	}, t.typeList)
}

func (t *Toolset) typeList(ctx context.Context, _ *mcp.CallToolRequest, input typeListInput) (*mcp.CallToolResult, any, error) {
	query := ""
	if input.Query != nil {
		query = normalizeText(strings.TrimSpace(*input.Query))
		if runeLen(query) > maxTypeQueryLen {
			return toolkit.ToolError("invalid_request", "query no puede superar los 60 caracteres", "")
		}
	}

	types, err := t.client.ListHomeDeviceTypes(ctx)
	if err != nil {
		return toolkit.APIError(err)
	}
	filtered := make([]any, 0, len(types))
	for _, deviceType := range types {
		if query != "" &&
			!strings.Contains(normalizeText(deviceType.Name), query) &&
			!strings.Contains(normalizeText(deviceType.Slug), query) {
			continue
		}
		filtered = append(filtered, deviceType)
	}
	return toolkit.JSONResult(map[string]any{
		"count": len(filtered),
		"total": len(types),
		"types": filtered,
	})
}
