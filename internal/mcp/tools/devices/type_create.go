package devices

import (
	"context"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/paulomcnally/p40la-ihost/internal/mcp/api"
	"github.com/paulomcnally/p40la-ihost/internal/mcp/tools/toolkit"
)

// typeCreateInput es la entrada de home_device_type_create.
type typeCreateInput struct {
	Name   string  `json:"name" jsonschema:"Nombre del tipo; obligatorio, máximo 80 caracteres"`
	Icon   *string `json:"icon,omitempty" jsonschema:"Ícono del catálogo (máximo 40); por defecto other"`
	DryRun *bool   `json:"dry_run,omitempty" jsonschema:"Si es true solo previsualiza; por defecto true"`
}

func (t *Toolset) registerTypeCreate(server *mcp.Server) {
	destructive := false
	notIdempotent := false
	openWorld := false
	mcp.AddTool(server, &mcp.Tool{
		Name: "home_device_type_create",
		Description: "Crea un tipo propio en el catálogo de dispositivos, para registrar un dispositivo de un tipo " +
			"que no está entre las categorías semilla. El slug se genera del nombre; si ya existe devuelve " +
			"type_exists y hay que elegirlo con home_device_type_list (el catálogo no se deduplica). dry_run viene " +
			"activado por defecto; para escribir se requiere P40LA_MCP_ALLOW_WRITES=true.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: &destructive, IdempotentHint: notIdempotent, OpenWorldHint: &openWorld},
	}, t.typeCreate)
}

func (t *Toolset) typeCreate(ctx context.Context, _ *mcp.CallToolRequest, input typeCreateInput) (*mcp.CallToolResult, any, error) {
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return toolkit.ToolError("invalid_request", "name es obligatorio", "")
	}
	if runeLen(name) > maxTypeNameLen {
		return toolkit.ToolError("invalid_request", "name no puede superar los 80 caracteres", "")
	}
	icon := "other"
	if input.Icon != nil {
		if value := strings.TrimSpace(*input.Icon); value != "" {
			icon = value
		}
	}
	if runeLen(icon) > maxIconLen {
		return toolkit.ToolError("invalid_request", "icon no puede superar los 40 caracteres", "")
	}

	dryRun, disabled, output := t.writeMode(input.DryRun)
	if disabled != nil {
		return disabled, output, nil
	}

	if dryRun {
		return toolkit.JSONResult(map[string]any{
			"status":  "planned",
			"dry_run": true,
			"planned": map[string]any{
				"name": name,
				"icon": icon,
			},
		})
	}

	created, err := t.client.CreateHomeDeviceType(ctx, api.HomeDeviceTypeRequest{Name: name, Icon: icon})
	if err != nil {
		return toolkit.APIError(err)
	}
	return toolkit.JSONResult(map[string]any{
		"status":  "created",
		"dry_run": false,
		"type":    created,
	})
}
