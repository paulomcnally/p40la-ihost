// Package devices implementa las tools MCP del inventario de dispositivos por
// vivienda (módulo home.device, SPEC-166): catálogo de tipos, listado, detalle,
// alta, edición con merge parcial, archivo/restauración y baja. Registra
// inventario; no controla dispositivos ni abre conexiones de red.
package devices

import (
	"encoding/json"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/paulomcnally/p40la-ihost/internal/mcp/api"
	"github.com/paulomcnally/p40la-ihost/internal/mcp/config"
	"github.com/paulomcnally/p40la-ihost/internal/mcp/tools/toolkit"
)

const (
	maxListLimit      = 500
	defaultListLimit  = 100
	maxQueryLen       = 120
	maxTypeQueryLen   = 60
	maxNameLen        = 120
	maxBrandLen       = 80
	maxModelLen       = 80
	maxLocationLen    = 80
	maxNotesLen       = 1000
	maxBindingLen     = 120
	maxAttributes     = 30
	maxAttributeLabel = 60
	maxAttributeValue = 200
	maxAttributeUnit  = 20
	minYear           = 1900
	maxTypeNameLen    = 80
	maxIconLen        = 40
)

var validProtocols = []string{
	"manual", "ewelink-ihost", "sony-bravia", "sonoff-diy", "matter", "other",
}

var validCapabilities = []string{
	"power.onoff", "power.toggle", "brightness", "colorTemperature",
	"colorRGB", "percentage", "position", "volume", "mute", "input.source",
	"media.playback", "media.app", "temperature", "humidity", "battery",
	"rssi", "energy.power", "sensor.contact", "sensor.motion", "sensor.leak",
	"sensor.smoke", "lock",
}

var validSources = []string{"template", "manual"}

var validStatuses = []string{"active", "archived"}

var (
	macPattern      = regexp.MustCompile(`^([0-9A-Fa-f]{2}:){5}[0-9A-Fa-f]{2}$`)
	hostnamePattern = regexp.MustCompile(`^[a-zA-Z0-9]([a-zA-Z0-9.-]{0,118}[a-zA-Z0-9])?$`)
)

// listProjection es la allowlist de campos del listado (SEC-NO-PII): no
// devuelve notes, host ni integration_ref.
var listProjection = []string{
	"id", "name", "type_id", "type", "brand", "model", "year", "serial_number",
	"location", "protocol", "mac", "status", "attribute_count",
	"capability_count", "created_at", "updated_at",
}

// Toolset agrupa las dependencias de las tools de dispositivos.
type Toolset struct {
	client api.HomeDeviceAPI
	cfg    config.Config
	now    func() time.Time
}

// New crea un Toolset con el reloj real.
func New(client api.HomeDeviceAPI, cfg config.Config) *Toolset {
	if cfg.Location == nil {
		cfg.Location = time.Local
	}
	return &Toolset{client: client, cfg: cfg, now: time.Now}
}

// Register monta las tools de dispositivos en el servidor MCP.
func Register(server *mcp.Server, client api.HomeDeviceAPI, cfg config.Config) {
	New(client, cfg).Register(server)
}

// Register monta las tools del Toolset.
func (t *Toolset) Register(server *mcp.Server) {
	t.registerTypeList(server)
	t.registerList(server)
	t.registerGet(server)
	t.registerCreate(server)
	t.registerUpdate(server)
	t.registerDelete(server)
	t.registerStatus(server)
	t.registerTypeCreate(server)
}

// SetClock permite fijar el reloj en tests.
func (t *Toolset) SetClock(now func() time.Time) { t.now = now }

// writeMode resuelve dry_run (default true) y aplica la compuerta de escritura.
func (t *Toolset) writeMode(requested *bool) (bool, *mcp.CallToolResult, any) {
	dryRun := true
	if requested != nil {
		dryRun = *requested
	}
	if !dryRun && !t.cfg.WritesEnabled() {
		hint := "Definí P40LA_MCP_ALLOW_WRITES=true o repetí con dry_run=true para previsualizar."
		if t.cfg.IsHTTP() {
			hint = "Definí P40LA_MCP_ALLOW_WRITES=true y P40LA_MCP_REMOTE_WRITES=true, o repetí con dry_run=true para previsualizar."
		}
		result, output, _ := toolkit.ToolError("writes_disabled",
			"Las escrituras están deshabilitadas en este servidor MCP.",
			hint)
		return false, result, output
	}
	return dryRun, nil, nil
}

func contains(values []string, value string) bool {
	for _, candidate := range values {
		if candidate == value {
			return true
		}
	}
	return false
}

// normalizeText deja el texto en minúsculas, sin acentos y con espacios
// colapsados, para comparar búsquedas y valores sin distinguir mayúsculas.
func normalizeText(value string) string {
	replacer := strings.NewReplacer(
		"á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u", "ü", "u", "ñ", "n",
	)
	return strings.Join(strings.Fields(replacer.Replace(strings.ToLower(value))), " ")
}

func validHost(host string) bool {
	if host == "" {
		return true
	}
	if ip := parseIPv4(host); ip {
		return true
	}
	return hostnamePattern.MatchString(host)
}

// parseIPv4 valida una IPv4 sin resolver DNS.
func parseIPv4(value string) bool {
	parts := strings.Split(value, ".")
	if len(parts) != 4 {
		return false
	}
	for _, part := range parts {
		if part == "" || len(part) > 3 {
			return false
		}
		number := 0
		for _, r := range part {
			if r < '0' || r > '9' {
				return false
			}
			number = number*10 + int(r-'0')
		}
		if number > 255 || (len(part) > 1 && part[0] == '0') {
			return false
		}
	}
	return true
}

func runeLen(value string) int { return utf8.RuneCountInString(value) }

// requestFromDevice construye el cuerpo del PUT a partir del registro actual,
// para que la edición conserve los campos omitidos (ADR-004).
func requestFromDevice(current *api.HomeDevice) api.HomeDeviceRequest {
	request := api.HomeDeviceRequest{
		Name:           current.Name,
		TypeID:         current.TypeID,
		Brand:          current.Brand,
		Model:          current.Model,
		Year:           current.Year,
		SerialNumber:   current.SerialNumber,
		Location:       current.Location,
		Notes:          current.Notes,
		Protocol:       current.Protocol,
		Host:           current.Host,
		MAC:            current.MAC,
		IntegrationRef: current.IntegrationRef,
		Attributes:     make([]api.HomeDeviceAttributeRequest, 0, len(current.Attributes)),
		Capabilities:   make([]api.HomeDeviceCapabilityRequest, 0, len(current.Capabilities)),
	}
	for _, attribute := range current.Attributes {
		request.Attributes = append(request.Attributes, api.HomeDeviceAttributeRequest{
			Label: attribute.Label,
			Value: attribute.Value,
			Unit:  attribute.Unit,
		})
	}
	for _, capability := range current.Capabilities {
		request.Capabilities = append(request.Capabilities, api.HomeDeviceCapabilityRequest{
			Capability: capability.Capability,
			Source:     capability.Source,
		})
	}
	return request
}

// requestSnapshot devuelve la vista estable de los campos editables.
func requestSnapshot(request api.HomeDeviceRequest) map[string]any {
	attributes := make([]map[string]any, 0, len(request.Attributes))
	for _, attribute := range request.Attributes {
		attributes = append(attributes, map[string]any{
			"label": attribute.Label,
			"value": attribute.Value,
			"unit":  attribute.Unit,
		})
	}
	capabilities := make([]map[string]any, 0, len(request.Capabilities))
	for _, capability := range request.Capabilities {
		capabilities = append(capabilities, map[string]any{
			"capability": capability.Capability,
			"source":     capability.Source,
		})
	}
	return map[string]any{
		"name":            request.Name,
		"type_id":         request.TypeID,
		"brand":           request.Brand,
		"model":           request.Model,
		"year":            request.Year,
		"serial_number":   request.SerialNumber,
		"location":        request.Location,
		"notes":           request.Notes,
		"protocol":        request.Protocol,
		"host":            request.Host,
		"mac":             request.MAC,
		"integration_ref": request.IntegrationRef,
		"attributes":      attributes,
		"capabilities":    capabilities,
	}
}

// changedFields devuelve los campos editables que difieren, en orden estable.
func changedFields(current, proposed api.HomeDeviceRequest) []string {
	changed := make([]string, 0)
	if current.Name != proposed.Name {
		changed = append(changed, "name")
	}
	if current.TypeID != proposed.TypeID {
		changed = append(changed, "type_id")
	}
	if current.Brand != proposed.Brand {
		changed = append(changed, "brand")
	}
	if current.Model != proposed.Model {
		changed = append(changed, "model")
	}
	if !sameYear(current.Year, proposed.Year) {
		changed = append(changed, "year")
	}
	if current.SerialNumber != proposed.SerialNumber {
		changed = append(changed, "serial_number")
	}
	if current.Location != proposed.Location {
		changed = append(changed, "location")
	}
	if current.Notes != proposed.Notes {
		changed = append(changed, "notes")
	}
	if current.Protocol != proposed.Protocol {
		changed = append(changed, "protocol")
	}
	if current.Host != proposed.Host {
		changed = append(changed, "host")
	}
	if current.MAC != proposed.MAC {
		changed = append(changed, "mac")
	}
	if current.IntegrationRef != proposed.IntegrationRef {
		changed = append(changed, "integration_ref")
	}
	if !sameAttributes(current.Attributes, proposed.Attributes) {
		changed = append(changed, "attributes")
	}
	if !sameCapabilities(current.Capabilities, proposed.Capabilities) {
		changed = append(changed, "capabilities")
	}
	return changed
}

func sameYear(current, proposed *int) bool {
	if current == nil || proposed == nil {
		return current == nil && proposed == nil
	}
	return *current == *proposed
}

func sameAttributes(current, proposed []api.HomeDeviceAttributeRequest) bool {
	if len(current) != len(proposed) {
		return false
	}
	for index := range current {
		if current[index] != proposed[index] {
			return false
		}
	}
	return true
}

func sameCapabilities(current, proposed []api.HomeDeviceCapabilityRequest) bool {
	if len(current) != len(proposed) {
		return false
	}
	for index := range current {
		if current[index] != proposed[index] {
			return false
		}
	}
	return true
}

// validateAttributes normaliza y valida los datos técnicos; descarta filas
// totalmente vacías y aplica el límite de 30.
func validateAttributes(input []api.HomeDeviceAttributeRequest) ([]api.HomeDeviceAttributeRequest, *mcp.CallToolResult, any) {
	attributes := make([]api.HomeDeviceAttributeRequest, 0, len(input))
	for _, attribute := range input {
		label := strings.TrimSpace(attribute.Label)
		value := strings.TrimSpace(attribute.Value)
		unit := strings.TrimSpace(attribute.Unit)
		if label == "" && value == "" && unit == "" {
			continue
		}
		if label == "" {
			result, output, _ := toolkit.ToolError("invalid_request",
				"Cada dato técnico necesita una etiqueta", "Usá label con hasta 60 caracteres.")
			return nil, result, output
		}
		if runeLen(label) > maxAttributeLabel {
			result, output, _ := toolkit.ToolError("invalid_request",
				"La etiqueta del dato técnico no puede superar los 60 caracteres", "")
			return nil, result, output
		}
		if runeLen(value) > maxAttributeValue {
			result, output, _ := toolkit.ToolError("invalid_request",
				"El valor del dato técnico no puede superar los 200 caracteres", "")
			return nil, result, output
		}
		if runeLen(unit) > maxAttributeUnit {
			result, output, _ := toolkit.ToolError("invalid_request",
				"La unidad del dato técnico no puede superar los 20 caracteres", "")
			return nil, result, output
		}
		attributes = append(attributes, api.HomeDeviceAttributeRequest{Label: label, Value: value, Unit: unit})
	}
	if len(attributes) > maxAttributes {
		result, output, _ := toolkit.ToolError("too_many_attributes",
			"Un dispositivo admite hasta 30 datos técnicos", "")
		return nil, result, output
	}
	return attributes, nil, nil
}

// validateCapabilities valida el vocabulario, el origen y los duplicados.
func validateCapabilities(input []api.HomeDeviceCapabilityRequest) ([]api.HomeDeviceCapabilityRequest, *mcp.CallToolResult, any) {
	capabilities := make([]api.HomeDeviceCapabilityRequest, 0, len(input))
	seen := make(map[string]struct{}, len(input))
	for _, capability := range input {
		name := strings.TrimSpace(capability.Capability)
		source := strings.TrimSpace(capability.Source)
		if name == "" || !contains(validCapabilities, name) {
			result, output, _ := toolkit.ToolError("invalid_capability",
				"La capability no pertenece al vocabulario permitido",
				"Consultá las capabilities válidas en la documentación de home_device_create.")
			return nil, result, output
		}
		if source == "" {
			source = "template"
		}
		if !contains(validSources, source) {
			result, output, _ := toolkit.ToolError("invalid_capability",
				"El origen de la capability debe ser template o manual", "")
			return nil, result, output
		}
		if _, exists := seen[name]; exists {
			result, output, _ := toolkit.ToolError("invalid_capability",
				"La capability está duplicada", "")
			return nil, result, output
		}
		seen[name] = struct{}{}
		capabilities = append(capabilities, api.HomeDeviceCapabilityRequest{Capability: name, Source: source})
	}
	return capabilities, nil, nil
}

// validateShared valida los campos comunes del alta y la edición. Devuelve el
// request normalizado o un ToolError listo para responder.
func (t *Toolset) validateShared(request *api.HomeDeviceRequest) (*mcp.CallToolResult, any) {
	request.Name = strings.TrimSpace(request.Name)
	if request.Name == "" {
		result, output, _ := toolkit.ToolError("invalid_request", "name es obligatorio", "")
		return result, output
	}
	if runeLen(request.Name) > maxNameLen {
		result, output, _ := toolkit.ToolError("invalid_request",
			"name no puede superar los 120 caracteres", "")
		return result, output
	}
	if request.TypeID <= 0 {
		result, output, _ := toolkit.ToolError("invalid_type",
			"Elegí un tipo de dispositivo válido", "Listá los tipos con home_device_type_list.")
		return result, output
	}
	request.Brand = strings.TrimSpace(request.Brand)
	request.Model = strings.TrimSpace(request.Model)
	request.Location = strings.TrimSpace(request.Location)
	request.Notes = strings.TrimSpace(request.Notes)
	request.SerialNumber = strings.TrimSpace(request.SerialNumber)
	request.Host = strings.TrimSpace(request.Host)
	request.MAC = strings.ToUpper(strings.TrimSpace(request.MAC))
	request.IntegrationRef = strings.TrimSpace(request.IntegrationRef)
	request.Protocol = strings.ToLower(strings.TrimSpace(request.Protocol))
	if request.Protocol == "" {
		request.Protocol = "manual"
	}

	if runeLen(request.Brand) > maxBrandLen {
		result, output, _ := toolkit.ToolError("invalid_request", "brand no puede superar los 80 caracteres", "")
		return result, output
	}
	if runeLen(request.Model) > maxModelLen {
		result, output, _ := toolkit.ToolError("invalid_request", "model no puede superar los 80 caracteres", "")
		return result, output
	}
	if runeLen(request.Location) > maxLocationLen {
		result, output, _ := toolkit.ToolError("invalid_request", "location no puede superar los 80 caracteres", "")
		return result, output
	}
	if runeLen(request.Notes) > maxNotesLen {
		result, output, _ := toolkit.ToolError("invalid_request", "notes no puede superar los 1000 caracteres", "")
		return result, output
	}
	for _, value := range []string{request.SerialNumber, request.Host, request.MAC, request.IntegrationRef} {
		if runeLen(value) > maxBindingLen {
			result, output, _ := toolkit.ToolError("invalid_request",
				"serial_number, host, mac e integration_ref admiten hasta 120 caracteres", "")
			return result, output
		}
	}
	if request.Year != nil {
		maxYear := t.now().Year() + 1
		if *request.Year < minYear || *request.Year > maxYear {
			result, output, _ := toolkit.ToolError("invalid_year",
				"year debe estar entre 1900 y el año actual + 1", "")
			return result, output
		}
	}
	if request.MAC != "" && !macPattern.MatchString(request.MAC) {
		result, output, _ := toolkit.ToolError("invalid_mac",
			"mac debe tener el formato 02:00:00:00:00:01", "")
		return result, output
	}
	if !validHost(request.Host) {
		result, output, _ := toolkit.ToolError("invalid_host",
			"host debe ser una IPv4 o un nombre de host válido", "")
		return result, output
	}
	if !contains(validProtocols, request.Protocol) {
		result, output, _ := toolkit.ToolError("invalid_request",
			"protocol debe ser manual, ewelink-ihost, sony-bravia, sonoff-diy, matter u other", "")
		return result, output
	}
	return nil, nil
}

// projectDevice aplica la allowlist del listado.
func projectDevice(item api.HomeDevice) map[string]any {
	encoded, err := jsonMap(item)
	if err != nil {
		return map[string]any{}
	}
	return toolkit.Project(encoded, listProjection...)
}

// jsonMap convierte un valor a map[string]any vía JSON, para aplicar allowlists.
func jsonMap(value any) (map[string]any, error) {
	raw, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}
	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return out, nil
}
