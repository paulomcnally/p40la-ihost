package devices

import (
	"context"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/paulomcnally/p40la-ihost/internal/mcp/api"
	"github.com/paulomcnally/p40la-ihost/internal/mcp/tools/toolkit"
)

// attributeInput es una fila de dato técnico en el alta.
type attributeInput struct {
	Label string  `json:"label" jsonschema:"Etiqueta del dato técnico (obligatoria si la fila no está vacía; máximo 60)"`
	Value *string `json:"value,omitempty" jsonschema:"Valor del dato técnico (máximo 200)"`
	Unit  *string `json:"unit,omitempty" jsonschema:"Unidad del dato técnico (máximo 20)"`
}

// capabilityInput es una capability declarada en el alta.
type capabilityInput struct {
	Capability string  `json:"capability" jsonschema:"Nombre de la capability del vocabulario permitido"`
	Source     *string `json:"source,omitempty" jsonschema:"Origen: template (por defecto) o manual"`
}

// createInput es la entrada de home_device_create.
type createInput struct {
	HomeID         int64             `json:"home_id" jsonschema:"ID de la vivienda (obligatorio)"`
	Name           string            `json:"name" jsonschema:"Nombre visible del dispositivo; obligatorio, máximo 120 caracteres"`
	TypeID         int64             `json:"type_id" jsonschema:"Tipo del catálogo; obligatorio (ver home_device_type_list)"`
	Brand          *string           `json:"brand,omitempty" jsonschema:"Marca (máximo 80)"`
	Model          *string           `json:"model,omitempty" jsonschema:"Modelo (máximo 80)"`
	Year           *int              `json:"year,omitempty" jsonschema:"Año de fabricación (1900..año actual+1)"`
	SerialNumber   *string           `json:"serial_number,omitempty" jsonschema:"Número de serie no secreto (máximo 120); único entre activos de la vivienda"`
	Location       *string           `json:"location,omitempty" jsonschema:"Ubicación dentro de la vivienda (máximo 80)"`
	Notes          *string           `json:"notes,omitempty" jsonschema:"Notas libres (máximo 1000)"`
	Protocol       *string           `json:"protocol,omitempty" jsonschema:"Protocolo: manual, ewelink-ihost, sony-bravia, sonoff-diy, matter u other; por defecto manual"`
	Host           *string           `json:"host,omitempty" jsonschema:"IPv4 o hostname de integración no secreto (máximo 120); no se resuelve DNS"`
	MAC            *string           `json:"mac,omitempty" jsonschema:"MAC con formato 02:00:00:00:00:01; única entre activos de la vivienda"`
	IntegrationRef *string           `json:"integration_ref,omitempty" jsonschema:"Referencia de integración no secreta (máximo 120)"`
	Attributes     []attributeInput  `json:"attributes,omitempty" jsonschema:"Datos técnicos libres (máximo 30)"`
	Capabilities   []capabilityInput `json:"capabilities,omitempty" jsonschema:"Capabilities declaradas (vocabulario fijo, máximo 22)"`
	DryRun         *bool             `json:"dry_run,omitempty" jsonschema:"Si es true solo previsualiza; por defecto true"`
}

func (t *Toolset) registerCreate(server *mcp.Server) {
	destructive := false
	notIdempotent := false
	openWorld := false
	mcp.AddTool(server, &mcp.Tool{
		Name: "home_device_create",
		Description: "Registra un dispositivo activo en una vivienda. Requiere home_id, name y type_id (resolvé el " +
			"tipo con home_device_type_list). Acepta marca, modelo, año, serial, ubicación, notas, protocolo, host, " +
			"MAC, integration_ref, datos técnicos y capabilities. Registra inventario, no controla el dispositivo: no " +
			"abre conexiones ni acepta tokens o contraseñas. dry_run viene activado por defecto; para escribir se " +
			"requiere P40LA_MCP_ALLOW_WRITES=true.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: &destructive, IdempotentHint: notIdempotent, OpenWorldHint: &openWorld},
	}, t.create)
}

func (t *Toolset) create(ctx context.Context, _ *mcp.CallToolRequest, input createInput) (*mcp.CallToolResult, any, error) {
	if input.HomeID <= 0 {
		return toolkit.ToolError("invalid_request", "home_id debe ser mayor que cero", "")
	}

	request := api.HomeDeviceRequest{
		Name:         input.Name,
		TypeID:       input.TypeID,
		Year:         input.Year,
		Attributes:   make([]api.HomeDeviceAttributeRequest, 0, len(input.Attributes)),
		Capabilities: make([]api.HomeDeviceCapabilityRequest, 0, len(input.Capabilities)),
	}
	request.Brand = stringValue(input.Brand)
	request.Model = stringValue(input.Model)
	request.SerialNumber = stringValue(input.SerialNumber)
	request.Location = stringValue(input.Location)
	request.Notes = stringValue(input.Notes)
	request.Protocol = stringValue(input.Protocol)
	request.Host = stringValue(input.Host)
	request.MAC = stringValue(input.MAC)
	request.IntegrationRef = stringValue(input.IntegrationRef)

	for _, attribute := range input.Attributes {
		request.Attributes = append(request.Attributes, api.HomeDeviceAttributeRequest{
			Label: attribute.Label,
			Value: stringValue(attribute.Value),
			Unit:  stringValue(attribute.Unit),
		})
	}
	for _, capability := range input.Capabilities {
		request.Capabilities = append(request.Capabilities, api.HomeDeviceCapabilityRequest{
			Capability: capability.Capability,
			Source:     stringValue(capability.Source),
		})
	}

	if result, output := t.validateShared(&request); result != nil {
		return result, output, nil
	}
	attributes, result, output := validateAttributes(request.Attributes)
	if result != nil {
		return result, output, nil
	}
	request.Attributes = attributes
	capabilities, result, output := validateCapabilities(request.Capabilities)
	if result != nil {
		return result, output, nil
	}
	request.Capabilities = capabilities

	dryRun, disabled, output := t.writeMode(input.DryRun)
	if disabled != nil {
		return disabled, output, nil
	}

	if dryRun {
		return toolkit.JSONResult(map[string]any{
			"status":  "planned",
			"dry_run": true,
			"planned": map[string]any{
				"name":             request.Name,
				"type_id":          request.TypeID,
				"protocol":         request.Protocol,
				"attribute_count":  len(request.Attributes),
				"capability_count": len(request.Capabilities),
			},
		})
	}

	created, err := t.client.CreateHomeDevice(ctx, input.HomeID, request)
	if err != nil {
		return toolkit.APIError(err)
	}
	return toolkit.JSONResult(map[string]any{
		"status":  "created",
		"dry_run": false,
		"device":  created,
	})
}

func stringValue(value *string) string {
	if value == nil {
		return ""
	}
	return strings.TrimSpace(*value)
}
