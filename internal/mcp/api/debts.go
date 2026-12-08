package api

import (
	"context"
	"fmt"
	"net/http"
	"time"
)

// DebtBillsAPI es el contrato de cuotas de deuda que consumen las tools de
// deudas (SPEC-177, SPEC-178). Embebe ReadAPI para validar la pertenencia de la
// cuota sin agregar métodos a API.
type DebtBillsAPI interface {
	ReadAPI
	PayDebtBill(ctx context.Context, billID int64, req DebtBillPayRequest) (*DebtBillPayResult, error)
	UpdateDebtBillPaymentReference(ctx context.Context, billID int64, req DebtBillPaymentReferenceRequest) (*DebtBillPayResult, error)
	UpdateDebtBillPaidAt(ctx context.Context, billID int64, req DebtBillPaidAtRequest) (*DebtBillPayResult, error)
}

// DebtBillPaidAtRequest es el contrato de
// PUT /api/debt-bills/{id}/paid-at (SPEC-185).
type DebtBillPaidAtRequest struct {
	PaidAt         string  `json:"paid_at"`
	ExpectedPaidAt *string `json:"expected_paid_at,omitempty"`
}

// DebtBillPaymentReferenceRequest es el contrato de
// PUT /api/debt-bills/{id}/payment-reference (SPEC-178).
type DebtBillPaymentReferenceRequest struct {
	PaymentReference  string  `json:"payment_reference"`
	ExpectedReference *string `json:"expected_reference,omitempty"`
}

// DebtBillPayRequest es el contrato de PUT /api/debt-bills/{id}/pay.
type DebtBillPayRequest struct {
	PaidAt           string `json:"paid_at"`
	PaymentReference string `json:"payment_reference,omitempty"`
}

// DebtBillPayResult es el subconjunto de una cuota de deuda que necesita el
// MCP. Se usa tanto para leer las cuotas de la deuda como para el pago.
type DebtBillPayResult struct {
	ID                int64      `json:"id"`
	DebtID            int64      `json:"debt_id"`
	DebtDescription   string     `json:"debt_description,omitempty"`
	InstitutionName   string     `json:"institution_name,omitempty"`
	CurrencyCode      string     `json:"currency_code,omitempty"`
	DebtStatus        string     `json:"debt_status,omitempty"`
	InstallmentNumber int        `json:"installment_number"`
	DueDate           string     `json:"due_date"`
	Amount            float64    `json:"amount"`
	Status            string     `json:"status"`
	PaidAt            *time.Time `json:"paid_at,omitempty"`
	PaymentReference  string     `json:"payment_reference,omitempty"`
}

// PayDebtBill marca como pagada una cuota de deuda concreta.
func (c *Client) PayDebtBill(ctx context.Context, billID int64, req DebtBillPayRequest) (*DebtBillPayResult, error) {
	var result DebtBillPayResult
	path := fmt.Sprintf("/api/debt-bills/%d/pay", billID)
	if err := c.doJSON(ctx, http.MethodPut, path, req, &result, sourceHeaders()); err != nil {
		return nil, err
	}
	return &result, nil
}

// UpdateDebtBillPaymentReference edita solo la referencia de pago de una cuota
// pagada (SPEC-178).
func (c *Client) UpdateDebtBillPaymentReference(ctx context.Context, billID int64, req DebtBillPaymentReferenceRequest) (*DebtBillPayResult, error) {
	var result DebtBillPayResult
	path := fmt.Sprintf("/api/debt-bills/%d/payment-reference", billID)
	if err := c.doJSON(ctx, http.MethodPut, path, req, &result, sourceHeaders()); err != nil {
		return nil, err
	}
	return &result, nil
}

// UpdateDebtBillPaidAt corrige solo la fecha de pago de una cuota pagada
// (SPEC-185).
func (c *Client) UpdateDebtBillPaidAt(ctx context.Context, billID int64, req DebtBillPaidAtRequest) (*DebtBillPayResult, error) {
	var result DebtBillPayResult
	path := fmt.Sprintf("/api/debt-bills/%d/paid-at", billID)
	if err := c.doJSON(ctx, http.MethodPut, path, req, &result, sourceHeaders()); err != nil {
		return nil, err
	}
	return &result, nil
}
