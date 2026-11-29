package device

import (
	"errors"
	"time"
)

// ModuleID es el identificador canónico del módulo (ARCH-MODULES).
const (
	ModuleID      = "home.device"
	ModuleVersion = "1.0.0"
)

// Estados del dispositivo. El archivado es explícito: no hay deleted_at.
const (
	StatusActive   = "active"
	StatusArchived = "archived"
)

// Statuses contiene los estados válidos.
var Statuses = []string{StatusActive, StatusArchived}

// Protocols contiene los protocolos de integración aceptados (solo metadata
// en la etapa 1; no se abre ninguna conexión).
var Protocols = []string{
	"manual", "ewelink-ihost", "sony-bravia", "sonoff-diy", "matter", "other",
}

// Capabilities es el vocabulario fijo declarado por el dispositivo. La etapa 2
// (módulos de control) consume este contrato; la etapa 1 no ejecuta nada.
var Capabilities = []string{
	"power.onoff", "power.toggle", "brightness", "colorTemperature",
	"colorRGB", "percentage", "position", "volume", "mute", "input.source",
	"media.playback", "media.app", "temperature", "humidity", "battery",
	"rssi", "energy.power", "sensor.contact", "sensor.motion", "sensor.leak",
	"sensor.smoke", "lock",
}

// Sources válidos en la API de escritura. "observed" queda reservado para la
// etapa 2 y no se acepta.
const (
	SourceTemplate = "template"
	SourceManual   = "manual"
)

// Límites de validación (REQ-004, REQ-005).
const (
	MaxNameLen        = 120
	MaxBrandLen       = 80
	MaxModelLen       = 80
	MaxLocationLen    = 80
	MaxNotesLen       = 1000
	MaxBindingLen     = 120
	MaxAttributes     = 30
	MaxAttributeLabel = 60
	MaxAttributeValue = 200
	MaxAttributeUnit  = 20
	MaxListItems      = 500
	MinYear           = 1900
)

// Errores de dominio.
var (
	ErrHomeNotFound   = errors.New("vivienda no encontrada")
	ErrDeviceNotFound = errors.New("dispositivo no encontrado")
	ErrTypeNotFound   = errors.New("tipo de dispositivo no encontrado")
)

// ValidationError describe un error de validación con código estable. Status
// permite fijar un HTTP status específico (por ejemplo 409 para conflictos).
type ValidationError struct {
	Code    string
	Message string
	Status  int
}

func (e *ValidationError) Error() string { return e.Message }

func invalid(code, message string) error {
	return &ValidationError{Code: code, Message: message}
}

func conflict(code, message string) error {
	return &ValidationError{Code: code, Message: message, Status: 409}
}

// DeviceType es una categoría del catálogo abierto. Los tipos del sistema
// (is_system = 1) se traducen por i18n; los propios muestran su nombre.
type DeviceType struct {
	ID        int64  `json:"id"`
	Slug      string `json:"slug"`
	Name      string `json:"name"`
	Icon      string `json:"icon"`
	IsSystem  bool   `json:"is_system"`
	SortOrder int    `json:"sort_order"`
}

// Device es un dispositivo de inventario de una vivienda.
type Device struct {
	ID              int64        `json:"id"`
	HomeID          int64        `json:"home_id"`
	TypeID          int64        `json:"type_id"`
	Type            *DeviceType  `json:"type,omitempty"`
	Name            string       `json:"name"`
	NameNormalized  string       `json:"-"`
	Brand           string       `json:"brand"`
	Model           string       `json:"model"`
	Year            *int         `json:"year"`
	SerialNumber    string       `json:"serial_number"`
	Location        string       `json:"location"`
	Notes           string       `json:"notes"`
	Protocol        string       `json:"protocol"`
	Host            string       `json:"host"`
	MAC             string       `json:"mac"`
	IntegrationRef  string       `json:"integration_ref"`
	Status          string       `json:"status"`
	AttributeCount  int          `json:"attribute_count"`
	CapabilityCount int          `json:"capability_count"`
	Attributes      []Attribute  `json:"attributes,omitempty"`
	Capabilities    []Capability `json:"capabilities,omitempty"`
	CreatedAt       time.Time    `json:"created_at"`
	UpdatedAt       time.Time    `json:"updated_at"`
}

// Attribute es un dato técnico flexible (label/value/unit).
type Attribute struct {
	ID        int64  `json:"id"`
	DeviceID  int64  `json:"device_id"`
	Label     string `json:"label"`
	Value     string `json:"value"`
	Unit      string `json:"unit"`
	SortOrder int    `json:"-"`
}

// Capability es una capacidad declarada del dispositivo.
type Capability struct {
	Capability string `json:"capability"`
	Source     string `json:"source"`
}

// Input es el cuerpo para crear o actualizar un dispositivo.
type Input struct {
	Name           string            `json:"name"`
	TypeID         int64             `json:"type_id"`
	Brand          string            `json:"brand"`
	Model          string            `json:"model"`
	Year           *int              `json:"year"`
	SerialNumber   string            `json:"serial_number"`
	Location       string            `json:"location"`
	Notes          string            `json:"notes"`
	Protocol       string            `json:"protocol"`
	Host           string            `json:"host"`
	MAC            string            `json:"mac"`
	IntegrationRef string            `json:"integration_ref"`
	Attributes     []AttributeInput  `json:"attributes"`
	Capabilities   []CapabilityInput `json:"capabilities"`
}

// AttributeInput es una fila de dato técnico en la API.
type AttributeInput struct {
	Label string `json:"label"`
	Value string `json:"value"`
	Unit  string `json:"unit"`
}

// CapabilityInput es una capability declarada en la API.
type CapabilityInput struct {
	Capability string `json:"capability"`
	Source     string `json:"source"`
}

// TypeInput es el cuerpo de alta de un tipo propio.
type TypeInput struct {
	Name string `json:"name"`
	Icon string `json:"icon"`
}

// StatusInput es el cuerpo de POST .../status.
type StatusInput struct {
	Status string `json:"status"`
}

// Filter restringe el listado por estado, tipo y búsqueda. Limit es interno.
type Filter struct {
	Status string
	TypeID int64
	Query  string
	Limit  int
}

// List es la respuesta del listado por vivienda.
type List struct {
	Items         []Device `json:"items"`
	Total         int      `json:"total"`
	ActiveCount   int      `json:"active_count"`
	ArchivedCount int      `json:"archived_count"`
}
