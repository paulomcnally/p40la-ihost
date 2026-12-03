package api

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
)

// HomeDeviceAPI es el contrato del módulo home.device que consumen las tools
// MCP. Envuelve el CRUD de dispositivos por vivienda y el catálogo de tipos
// (SPEC-183); no abre conexiones hacia dispositivos ni guarda secretos.
type HomeDeviceAPI interface {
	ListHomeDeviceTypes(ctx context.Context) ([]HomeDeviceType, error)
	CreateHomeDeviceType(ctx context.Context, req HomeDeviceTypeRequest) (*HomeDeviceType, error)
	ListHomeDevices(ctx context.Context, homeID int64, filter HomeDeviceFilter) (*HomeDeviceList, error)
	GetHomeDevice(ctx context.Context, homeID, deviceID int64) (*HomeDevice, error)
	CreateHomeDevice(ctx context.Context, homeID int64, req HomeDeviceRequest) (*HomeDevice, error)
	UpdateHomeDevice(ctx context.Context, homeID, deviceID int64, req HomeDeviceRequest) (*HomeDevice, error)
	DeleteHomeDevice(ctx context.Context, homeID, deviceID int64) error
	SetHomeDeviceStatus(ctx context.Context, homeID, deviceID int64, status string) (*HomeDevice, error)
}

// HomeDeviceType es una categoría del catálogo abierto de tipos.
type HomeDeviceType struct {
	ID        int64  `json:"id"`
	Slug      string `json:"slug"`
	Name      string `json:"name"`
	Icon      string `json:"icon"`
	IsSystem  bool   `json:"is_system"`
	SortOrder int    `json:"sort_order"`
}

// HomeDeviceTypeRequest es el cuerpo de POST /api/device-types.
type HomeDeviceTypeRequest struct {
	Name string `json:"name"`
	Icon string `json:"icon,omitempty"`
}

// HomeDeviceAttribute es un dato técnico flexible del dispositivo.
type HomeDeviceAttribute struct {
	ID       int64  `json:"id"`
	DeviceID int64  `json:"device_id"`
	Label    string `json:"label"`
	Value    string `json:"value"`
	Unit     string `json:"unit"`
}

// HomeDeviceCapability es una capability declarada del dispositivo.
type HomeDeviceCapability struct {
	Capability string `json:"capability"`
	Source     string `json:"source"`
}

// HomeDevice es un dispositivo del inventario de una vivienda.
type HomeDevice struct {
	ID              int64                  `json:"id"`
	HomeID          int64                  `json:"home_id"`
	TypeID          int64                  `json:"type_id"`
	Type            *HomeDeviceType        `json:"type,omitempty"`
	Name            string                 `json:"name"`
	Brand           string                 `json:"brand"`
	Model           string                 `json:"model"`
	Year            *int                   `json:"year"`
	SerialNumber    string                 `json:"serial_number"`
	Location        string                 `json:"location"`
	Notes           string                 `json:"notes"`
	Protocol        string                 `json:"protocol"`
	Host            string                 `json:"host"`
	MAC             string                 `json:"mac"`
	IntegrationRef  string                 `json:"integration_ref"`
	Status          string                 `json:"status"`
	AttributeCount  int                    `json:"attribute_count"`
	CapabilityCount int                    `json:"capability_count"`
	Attributes      []HomeDeviceAttribute  `json:"attributes,omitempty"`
	Capabilities    []HomeDeviceCapability `json:"capabilities,omitempty"`
	CreatedAt       string                 `json:"created_at"`
	UpdatedAt       string                 `json:"updated_at"`
}

// HomeDeviceAttributeRequest es una fila de dato técnico en el alta/edición.
type HomeDeviceAttributeRequest struct {
	Label string `json:"label"`
	Value string `json:"value"`
	Unit  string `json:"unit"`
}

// HomeDeviceCapabilityRequest es una capability declarada en el alta/edición.
type HomeDeviceCapabilityRequest struct {
	Capability string `json:"capability"`
	Source     string `json:"source"`
}

// HomeDeviceRequest es el cuerpo de POST y PUT de dispositivos. El PUT
// reemplaza el registro completo: la tool envía el estado actual con el merge.
type HomeDeviceRequest struct {
	Name           string                        `json:"name"`
	TypeID         int64                         `json:"type_id"`
	Brand          string                        `json:"brand"`
	Model          string                        `json:"model"`
	Year           *int                          `json:"year"`
	SerialNumber   string                        `json:"serial_number"`
	Location       string                        `json:"location"`
	Notes          string                        `json:"notes"`
	Protocol       string                        `json:"protocol"`
	Host           string                        `json:"host"`
	MAC            string                        `json:"mac"`
	IntegrationRef string                        `json:"integration_ref"`
	Attributes     []HomeDeviceAttributeRequest  `json:"attributes"`
	Capabilities   []HomeDeviceCapabilityRequest `json:"capabilities"`
}

// HomeDeviceFilter acota el listado de dispositivos de una vivienda.
type HomeDeviceFilter struct {
	Status string
	TypeID int64
	Query  string
	Limit  int
}

// HomeDeviceList es la respuesta de GET /api/homes/{id}/devices.
type HomeDeviceList struct {
	Items         []HomeDevice `json:"items"`
	Total         int          `json:"total"`
	ActiveCount   int          `json:"active_count"`
	ArchivedCount int          `json:"archived_count"`
}

// ListHomeDeviceTypes devuelve el catálogo completo de tipos de dispositivo.
func (c *Client) ListHomeDeviceTypes(ctx context.Context) ([]HomeDeviceType, error) {
	var payload struct {
		Items []HomeDeviceType `json:"items"`
	}
	if err := c.doJSON(ctx, http.MethodGet, "/api/device-types", nil, &payload, nil); err != nil {
		return nil, err
	}
	return payload.Items, nil
}

// CreateHomeDeviceType registra un tipo propio del catálogo.
func (c *Client) CreateHomeDeviceType(ctx context.Context, req HomeDeviceTypeRequest) (*HomeDeviceType, error) {
	var item HomeDeviceType
	if err := c.doJSON(ctx, http.MethodPost, "/api/device-types", req, &item, sourceHeaders()); err != nil {
		return nil, err
	}
	return &item, nil
}

// ListHomeDevices devuelve los dispositivos de una vivienda con sus conteos.
func (c *Client) ListHomeDevices(ctx context.Context, homeID int64, filter HomeDeviceFilter) (*HomeDeviceList, error) {
	query := url.Values{}
	if filter.Status != "" {
		query.Set("status", filter.Status)
	}
	if filter.TypeID > 0 {
		query.Set("type_id", fmt.Sprintf("%d", filter.TypeID))
	}
	if filter.Query != "" {
		query.Set("q", filter.Query)
	}
	if filter.Limit > 0 {
		query.Set("limit", fmt.Sprintf("%d", filter.Limit))
	}
	path := fmt.Sprintf("/api/homes/%d/devices", homeID)
	if encoded := query.Encode(); encoded != "" {
		path += "?" + encoded
	}
	var list HomeDeviceList
	if err := c.doJSON(ctx, http.MethodGet, path, nil, &list, nil); err != nil {
		return nil, err
	}
	return &list, nil
}

// GetHomeDevice devuelve el detalle completo de un dispositivo de la vivienda.
func (c *Client) GetHomeDevice(ctx context.Context, homeID, deviceID int64) (*HomeDevice, error) {
	var item HomeDevice
	path := fmt.Sprintf("/api/homes/%d/devices/%d", homeID, deviceID)
	if err := c.doJSON(ctx, http.MethodGet, path, nil, &item, nil); err != nil {
		return nil, err
	}
	return &item, nil
}

// CreateHomeDevice registra un dispositivo activo en la vivienda.
func (c *Client) CreateHomeDevice(ctx context.Context, homeID int64, req HomeDeviceRequest) (*HomeDevice, error) {
	var item HomeDevice
	path := fmt.Sprintf("/api/homes/%d/devices", homeID)
	if err := c.doJSON(ctx, http.MethodPost, path, req, &item, sourceHeaders()); err != nil {
		return nil, err
	}
	return &item, nil
}

// UpdateHomeDevice reemplaza el registro completo del dispositivo.
func (c *Client) UpdateHomeDevice(ctx context.Context, homeID, deviceID int64, req HomeDeviceRequest) (*HomeDevice, error) {
	var item HomeDevice
	path := fmt.Sprintf("/api/homes/%d/devices/%d", homeID, deviceID)
	if err := c.doJSON(ctx, http.MethodPut, path, req, &item, sourceHeaders()); err != nil {
		return nil, err
	}
	return &item, nil
}

// DeleteHomeDevice borra el dispositivo y sus hijos en cascada.
func (c *Client) DeleteHomeDevice(ctx context.Context, homeID, deviceID int64) error {
	path := fmt.Sprintf("/api/homes/%d/devices/%d", homeID, deviceID)
	return c.doJSON(ctx, http.MethodDelete, path, nil, nil, sourceHeaders())
}

// SetHomeDeviceStatus archiva o restaura un dispositivo.
func (c *Client) SetHomeDeviceStatus(ctx context.Context, homeID, deviceID int64, status string) (*HomeDevice, error) {
	var item HomeDevice
	path := fmt.Sprintf("/api/homes/%d/devices/%d/status", homeID, deviceID)
	payload := struct {
		Status string `json:"status"`
	}{Status: status}
	if err := c.doJSON(ctx, http.MethodPost, path, payload, &item, sourceHeaders()); err != nil {
		return nil, err
	}
	return &item, nil
}
