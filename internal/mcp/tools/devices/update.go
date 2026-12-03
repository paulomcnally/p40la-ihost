package devices

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/paulomcnally/p40la-ihost/internal/mcp/api"
	"github.com/paulomcnally/p40la-ihost/internal/mcp/tools/toolkit"
)

// updateInput es la entrada de home_device_update. Los campos editables son
// punteros para distinguir "omitir" (conservar) de "enviar".
type updateInput struct {
	HomeID         int64              `json:"home_id" jsonschema:"ID de la vivienda (obligatorio)"`
	DeviceID       int64              `json:"device_id" jsonschema:"ID del dispositivo (obligatorio)"`
	Name           *string            `json:"name,omitempty" jsonschema:"Nombre; máximo 120; omitir conserva"`
	TypeID         *int64             `json:"type_id,omitempty" jsonschema:"Tipo del catálogo; omitir conserva"`
	Brand          *string            `json:"brand,omitempty" jsonschema:"Marca; vacío limpia; máximo 80; omitir conserva"`
	Model          *string            `json:"model,omitempty" jsonschema:"Modelo; vacío limpia; máximo 80; omitir conserva"`
	Year           *int               `json:"year,omitempty" jsonschema:"Año; 0 limpia; rango 1900..año actual+1; omitir conserva"`
	SerialNumber   *string            `json:"serial_number,omitempty" jsonschema:"Número de serie; vacío limpia; máximo 120; omitir conserva"`
	Location       *string            `json:"location,omitempty" jsonschema:"Ubicación; vacío limpia; máximo 80; omitir conserva"`
	Notes          *string            `json:"notes,omitempty" jsonschema:"Notas; vacío limpia; máximo 1000; omitir conserva"`
	Protocol       *string            `json:"protocol,omitempty" jsonschema:"Protocolo: manual, ewelink-ihost, sony-bravia, sonoff-diy, matter u other; omitir conserva"`
	Host           *string            `json:"host,omitempty" jsonschema:"IPv4 o hostname; vacío limpia; máximo 120; omitir conserva"`
	MAC            *string            `json:"mac,omitempty" jsonschema:"MAC 02:00:00:00:00:01; vacío limpia; omitir conserva"`
	IntegrationRef *string            `json:"integration_ref,omitempty" jsonschema:"Referencia de integración; vacío limpia; máximo 120; omitir conserva"`
	Attributes     *[]attributeInput  `json:"attributes,omitempty" jsonschema:"Reemplaza los datos técnicos; [] los limpia; omitir conserva"`
	Capabilities   *[]capabilityInput `json:"capabilities,omitempty" jsonschema:"Reemplaza las capabilities; [] las limpia; omitir conserva"`
	DryRun         *bool              `json:"dry_run,omitempty" jsonschema:"Si es true solo previsualiza; por defecto true"`
}

func (t *Toolset) registerUpdate(server *mcp.Server) {
	destructive := true
	idempotent := true
	openWorld := false
	mcp.AddTool(server, &mcp.Tool{
		Name: "home_device_update",
		Description: "Edita un dispositivo existente con merge parcial: solo cambia los campos enviados y los " +
			"omitidos conservan su valor. year=0 limpia el año; una cadena vacía limpia el campo de texto; " +
			"attributes=[] y capabilities=[] limpian la lista; una lista nueva reemplaza la completa. No cambia el " +
			"estado (usá home_device_status). Si no hay cambios efectivos devuelve status=unchanged. dry_run viene " +
			"activado por defecto; para escribir se requiere P40LA_MCP_ALLOW_WRITES=true.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: &destructive, IdempotentHint: idempotent, OpenWorldHint: &openWorld},
	}, t.update)
}

func (t *Toolset) update(ctx context.Context, _ *mcp.CallToolRequest, input updateInput) (*mcp.CallToolResult, any, error) {
	if input.HomeID <= 0 {
		return toolkit.ToolError("invalid_request", "home_id debe ser mayor que cero", "")
	}
	if input.DeviceID <= 0 {
		return toolkit.ToolError("invalid_request", "device_id debe ser mayor que cero", "")
	}
	if input.Name == nil && input.TypeID == nil && input.Brand == nil && input.Model == nil &&
		input.Year == nil && input.SerialNumber == nil && input.Location == nil && input.Notes == nil &&
		input.Protocol == nil && input.Host == nil && input.MAC == nil && input.IntegrationRef == nil &&
		input.Attributes == nil && input.Capabilities == nil {
		return toolkit.ToolError("invalid_request", "Enviá al menos un campo para editar", "")
	}

	dryRun, disabled, output := t.writeMode(input.DryRun)
	if disabled != nil {
		return disabled, output, nil
	}

	current, err := t.client.GetHomeDevice(ctx, input.HomeID, input.DeviceID)
	if err != nil {
		return toolkit.APIError(err)
	}
	proposed := requestFromDevice(current)

	if input.Name != nil {
		proposed.Name = *input.Name
	}
	if input.TypeID != nil {
		proposed.TypeID = *input.TypeID
	}
	if input.Brand != nil {
		proposed.Brand = *input.Brand
	}
	if input.Model != nil {
		proposed.Model = *input.Model
	}
	if input.Year != nil {
		if *input.Year == 0 {
			proposed.Year = nil
		} else {
			year := *input.Year
			proposed.Year = &year
		}
	}
	if input.SerialNumber != nil {
		proposed.SerialNumber = *input.SerialNumber
	}
	if input.Location != nil {
		proposed.Location = *input.Location
	}
	if input.Notes != nil {
		proposed.Notes = *input.Notes
	}
	if input.Protocol != nil {
		proposed.Protocol = *input.Protocol
	}
	if input.Host != nil {
		proposed.Host = *input.Host
	}
	if input.MAC != nil {
		proposed.MAC = *input.MAC
	}
	if input.IntegrationRef != nil {
		proposed.IntegrationRef = *input.IntegrationRef
	}
	if input.Attributes != nil {
		attributes := make([]api.HomeDeviceAttributeRequest, 0, len(*input.Attributes))
		for _, attribute := range *input.Attributes {
			attributes = append(attributes, api.HomeDeviceAttributeRequest{
				Label: attribute.Label,
				Value: stringValue(attribute.Value),
				Unit:  stringValue(attribute.Unit),
			})
		}
		proposed.Attributes = attributes
	}
	if input.Capabilities != nil {
		capabilities := make([]api.HomeDeviceCapabilityRequest, 0, len(*input.Capabilities))
		for _, capability := range *input.Capabilities {
			capabilities = append(capabilities, api.HomeDeviceCapabilityRequest{
				Capability: capability.Capability,
				Source:     stringValue(capability.Source),
			})
		}
		proposed.Capabilities = capabilities
	}

	if result, output := t.validateShared(&proposed); result != nil {
		return result, output, nil
	}
	attributes, result, output := validateAttributes(proposed.Attributes)
	if result != nil {
		return result, output, nil
	}
	proposed.Attributes = attributes
	capabilities, result, output := validateCapabilities(proposed.Capabilities)
	if result != nil {
		return result, output, nil
	}
	proposed.Capabilities = capabilities

	changed := changedFields(requestFromDevice(current), proposed)
	if len(changed) == 0 {
		return toolkit.JSONResult(map[string]any{
			"status":         "unchanged",
			"dry_run":        dryRun,
			"changed_fields": []string{},
			"device":         current,
		})
	}

	response := map[string]any{
		"changed_fields": changed,
		"dry_run":        dryRun,
	}
	if dryRun {
		response["status"] = "planned"
		response["current"] = requestSnapshot(requestFromDevice(current))
		response["proposed"] = requestSnapshot(proposed)
		return toolkit.JSONResult(response)
	}

	updated, err := t.client.UpdateHomeDevice(ctx, input.HomeID, input.DeviceID, proposed)
	if err != nil {
		return toolkit.APIError(err)
	}
	response["status"] = "updated"
	response["device"] = updated
	return toolkit.JSONResult(response)
}
