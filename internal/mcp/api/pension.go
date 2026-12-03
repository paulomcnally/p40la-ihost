package api

import (
	"context"
	"fmt"
	"net/http"
	"time"
)

// PensionAPI es el contrato de registros de pensión que consumen las tools
// (SPEC-179). Embebe ReadAPI para listar y leer el detalle sin agregar métodos
// a API.
type PensionAPI interface {
	ReadAPI
	CreateSupportRecord(ctx context.Context, req SupportRecordCreateRequest) (*SupportRecord, error)
	UpdateSupportRecord(ctx context.Context, id int64, req SupportRecordUpdateRequest) (*SupportRecord, error)
	DeleteSupportRecord(ctx context.Context, id int64) error
	PaySupportRecord(ctx context.Context, id int64, req SupportRecordPayRequest) (*SupportRecord, error)
}

// SupportRecordCreateRequest es el contrato de POST /api/pension/records.
type SupportRecordCreateRequest struct {
	ChildID           int64   `json:"child_id"`
	PensionCategoryID int64   `json:"pension_category_id"`
	Year              int     `json:"year"`
	Month             int     `json:"month"`
	Amount            float64 `json:"amount"`
	Currency          string  `json:"currency"`
	Notes             string  `json:"notes,omitempty"`
}

// SupportRecordUpdateRequest es el contrato de PUT /api/pension/records/{id}.
// El backend reemplaza notes por el valor recibido, por eso la tool siempre
// envía los tres campos resueltos con merge parcial.
type SupportRecordUpdateRequest struct {
	Amount            float64 `json:"amount"`
	PensionCategoryID int64   `json:"pension_category_id"`
	Notes             *string `json:"notes"`
}

// SupportRecordPayRequest es el contrato de
// POST /api/pension/records/{id}/mark-paid.
type SupportRecordPayRequest struct {
	PaidAt           string   `json:"paid_at,omitempty"`
	PaymentMethod    string   `json:"payment_method,omitempty"`
	PaymentReference string   `json:"payment_reference,omitempty"`
	EvidenceNotes    string   `json:"evidence_notes,omitempty"`
	OriginalAmount   *float64 `json:"original_amount,omitempty"`
	OriginalCurrency string   `json:"original_currency,omitempty"`
	ExchangeRate     *float64 `json:"exchange_rate,omitempty"`
}

// SupportRecord es el subconjunto de un registro de manutención que necesita
// el MCP. No se expone proof_file_name en las tools.
type SupportRecord struct {
	ID                int64      `json:"id"`
	ChildID           int64      `json:"child_id"`
	ChildName         string     `json:"child_name,omitempty"`
	PensionCategoryID int64      `json:"pension_category_id"`
	CategoryName      string     `json:"category_name,omitempty"`
	Year              int        `json:"year"`
	Month             int        `json:"month"`
	Amount            float64    `json:"amount"`
	Currency          string     `json:"currency"`
	Status            string     `json:"status"`
	PaidAt            *time.Time `json:"paid_at,omitempty"`
	PaymentMethod     *string    `json:"payment_method,omitempty"`
	PaymentReference  *string    `json:"payment_reference,omitempty"`
	EvidenceNotes     *string    `json:"evidence_notes,omitempty"`
	Notes             *string    `json:"notes,omitempty"`
	ProofFileName     *string    `json:"proof_file_name,omitempty"`
	OriginalAmount    *float64   `json:"original_amount,omitempty"`
	OriginalCurrency  *string    `json:"original_currency,omitempty"`
	ExchangeRate      *float64   `json:"exchange_rate,omitempty"`
}

// CreateSupportRecord crea un registro de manutención.
func (c *Client) CreateSupportRecord(ctx context.Context, req SupportRecordCreateRequest) (*SupportRecord, error) {
	var record SupportRecord
	if err := c.doJSON(ctx, http.MethodPost, "/api/pension/records", req, &record, sourceHeaders()); err != nil {
		return nil, err
	}
	return &record, nil
}

// UpdateSupportRecord actualiza monto, categoría y notas de un registro.
func (c *Client) UpdateSupportRecord(ctx context.Context, id int64, req SupportRecordUpdateRequest) (*SupportRecord, error) {
	var record SupportRecord
	path := fmt.Sprintf("/api/pension/records/%d", id)
	if err := c.doJSON(ctx, http.MethodPut, path, req, &record, sourceHeaders()); err != nil {
		return nil, err
	}
	return &record, nil
}

// DeleteSupportRecord elimina un registro pendiente.
func (c *Client) DeleteSupportRecord(ctx context.Context, id int64) error {
	path := fmt.Sprintf("/api/pension/records/%d", id)
	return c.doJSON(ctx, http.MethodDelete, path, nil, nil, sourceHeaders())
}

// PaySupportRecord marca un registro como pagado.
func (c *Client) PaySupportRecord(ctx context.Context, id int64, req SupportRecordPayRequest) (*SupportRecord, error) {
	var record SupportRecord
	path := fmt.Sprintf("/api/pension/records/%d/mark-paid", id)
	if err := c.doJSON(ctx, http.MethodPost, path, req, &record, sourceHeaders()); err != nil {
		return nil, err
	}
	return &record, nil
}
