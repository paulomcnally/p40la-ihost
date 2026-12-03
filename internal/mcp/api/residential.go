package api

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// Residential es un residencial del sistema (SPEC-180).
type Residential struct {
	ID           int64  `json:"id"`
	Name         string `json:"name"`
	Address      string `json:"address,omitempty"`
	Notes        string `json:"notes,omitempty"`
	Active       bool   `json:"active"`
	HomeCount    int64  `json:"home_count"`
	ExpenseCount int64  `json:"expense_count"`
}

// ResidentialRequest es el contrato de POST/PUT de un residencial.
type ResidentialRequest struct {
	Name    *string `json:"name,omitempty"`
	Address *string `json:"address,omitempty"`
	Notes   *string `json:"notes,omitempty"`
	Active  *bool   `json:"active,omitempty"`
}

// ResidentialExpense es un gasto común del residencial (SPEC-180).
type ResidentialExpense struct {
	ID            int64   `json:"id"`
	ResidentialID int64   `json:"residential_id"`
	HomeID        *int64  `json:"home_id"`
	HomeName      string  `json:"home_name,omitempty"`
	Concept       string  `json:"concept"`
	Kind          string  `json:"kind"`
	Amount        float64 `json:"amount"`
	CurrencyID    int64   `json:"currency_id"`
	CurrencyCode  string  `json:"currency_code,omitempty"`
	ExpenseDate   string  `json:"expense_date"`
	Paid          bool    `json:"paid"`
	PaidAt        string  `json:"paid_at,omitempty"`
	Notes         string  `json:"notes,omitempty"`
}

// ResidentialMoney es un total por moneda.
type ResidentialMoney struct {
	Currency string  `json:"currency"`
	Amount   float64 `json:"amount"`
}

// ResidentialTotals separa los totales pagados y pendientes.
type ResidentialTotals struct {
	Paid    []ResidentialMoney `json:"paid"`
	Pending []ResidentialMoney `json:"pending"`
}

// ResidentialExpenseList es la respuesta del listado de gastos comunes.
type ResidentialExpenseList struct {
	Items  []ResidentialExpense `json:"items"`
	Totals ResidentialTotals    `json:"totals"`
}

// ResidentialExpenseRequest es el contrato de POST/PUT de un gasto común.
type ResidentialExpenseRequest struct {
	ResidentialID *int64   `json:"residential_id,omitempty"`
	HomeID        *int64   `json:"home_id,omitempty"`
	Concept       *string  `json:"concept,omitempty"`
	Kind          *string  `json:"kind,omitempty"`
	Amount        *float64 `json:"amount,omitempty"`
	CurrencyID    *int64   `json:"currency_id,omitempty"`
	ExpenseDate   *string  `json:"expense_date,omitempty"`
	Paid          *bool    `json:"paid,omitempty"`
	Notes         *string  `json:"notes,omitempty"`
	ClearHome     bool     `json:"clear_home,omitempty"`
}

// ResidentialExpenseFilter filtra el listado de gastos comunes.
type ResidentialExpenseFilter struct {
	ResidentialID *int64
	HomeID        *int64
	Year          int
	Kind          string
	Paid          *bool
}

// ResidentialAPI es el contrato de las tools de residenciales y gastos comunes
// (SPEC-180).
type ResidentialAPI interface {
	ListResidentials(ctx context.Context, activeOnly bool, query string) ([]Residential, error)
	GetResidential(ctx context.Context, id int64) (*Residential, error)
	CreateResidential(ctx context.Context, req ResidentialRequest) (*Residential, error)
	UpdateResidential(ctx context.Context, id int64, req ResidentialRequest) (*Residential, error)
	DeleteResidential(ctx context.Context, id int64) error

	ListResidentialExpenses(ctx context.Context, filter ResidentialExpenseFilter) (*ResidentialExpenseList, error)
	GetResidentialExpense(ctx context.Context, id int64) (*ResidentialExpense, error)
	CreateResidentialExpense(ctx context.Context, req ResidentialExpenseRequest) (*ResidentialExpense, error)
	UpdateResidentialExpense(ctx context.Context, id int64, req ResidentialExpenseRequest) (*ResidentialExpense, error)
	DeleteResidentialExpense(ctx context.Context, id int64) error
}

// ListResidentials consulta GET /api/residentials.
func (c *Client) ListResidentials(ctx context.Context, activeOnly bool, query string) ([]Residential, error) {
	values := url.Values{}
	if !activeOnly {
		values.Set("active", "0")
	}
	if strings.TrimSpace(query) != "" {
		values.Set("q", strings.TrimSpace(query))
	}
	path := "/api/residentials"
	if encoded := values.Encode(); encoded != "" {
		path += "?" + encoded
	}
	var items []Residential
	if err := c.doJSON(ctx, http.MethodGet, path, nil, &items, nil); err != nil {
		return nil, err
	}
	return items, nil
}

// GetResidential consulta GET /api/residentials/{id}.
func (c *Client) GetResidential(ctx context.Context, id int64) (*Residential, error) {
	var item Residential
	if err := c.doJSON(ctx, http.MethodGet, fmt.Sprintf("/api/residentials/%d", id), nil, &item, nil); err != nil {
		return nil, err
	}
	return &item, nil
}

// CreateResidential crea un residencial.
func (c *Client) CreateResidential(ctx context.Context, req ResidentialRequest) (*Residential, error) {
	var item Residential
	headers := map[string]string{sourceHeader: sourceMCP}
	if err := c.doJSON(ctx, http.MethodPost, "/api/residentials", req, &item, headers); err != nil {
		return nil, err
	}
	return &item, nil
}

// UpdateResidential edita un residencial.
func (c *Client) UpdateResidential(ctx context.Context, id int64, req ResidentialRequest) (*Residential, error) {
	var item Residential
	headers := map[string]string{sourceHeader: sourceMCP}
	if err := c.doJSON(ctx, http.MethodPut, fmt.Sprintf("/api/residentials/%d", id), req, &item, headers); err != nil {
		return nil, err
	}
	return &item, nil
}

// DeleteResidential elimina lógicamente un residencial.
func (c *Client) DeleteResidential(ctx context.Context, id int64) error {
	headers := map[string]string{sourceHeader: sourceMCP}
	return c.doJSON(ctx, http.MethodDelete, fmt.Sprintf("/api/residentials/%d", id), nil, nil, headers)
}

// ListResidentialExpenses consulta GET /api/residential-expenses.
func (c *Client) ListResidentialExpenses(ctx context.Context, filter ResidentialExpenseFilter) (*ResidentialExpenseList, error) {
	values := url.Values{}
	if filter.ResidentialID != nil {
		values.Set("residential_id", strconv.FormatInt(*filter.ResidentialID, 10))
	}
	if filter.HomeID != nil {
		values.Set("home_id", strconv.FormatInt(*filter.HomeID, 10))
	}
	if filter.Year > 0 {
		values.Set("year", strconv.Itoa(filter.Year))
	}
	if filter.Kind != "" {
		values.Set("kind", filter.Kind)
	}
	if filter.Paid != nil {
		if *filter.Paid {
			values.Set("paid", "1")
		} else {
			values.Set("paid", "0")
		}
	}
	path := "/api/residential-expenses"
	if encoded := values.Encode(); encoded != "" {
		path += "?" + encoded
	}
	var result ResidentialExpenseList
	if err := c.doJSON(ctx, http.MethodGet, path, nil, &result, nil); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetResidentialExpense consulta GET /api/residential-expenses/{id}.
func (c *Client) GetResidentialExpense(ctx context.Context, id int64) (*ResidentialExpense, error) {
	var item ResidentialExpense
	if err := c.doJSON(ctx, http.MethodGet, fmt.Sprintf("/api/residential-expenses/%d", id), nil, &item, nil); err != nil {
		return nil, err
	}
	return &item, nil
}

// CreateResidentialExpense crea un gasto común.
func (c *Client) CreateResidentialExpense(ctx context.Context, req ResidentialExpenseRequest) (*ResidentialExpense, error) {
	var item ResidentialExpense
	headers := map[string]string{sourceHeader: sourceMCP}
	if err := c.doJSON(ctx, http.MethodPost, "/api/residential-expenses", req, &item, headers); err != nil {
		return nil, err
	}
	return &item, nil
}

// UpdateResidentialExpense edita un gasto común.
func (c *Client) UpdateResidentialExpense(ctx context.Context, id int64, req ResidentialExpenseRequest) (*ResidentialExpense, error) {
	var item ResidentialExpense
	headers := map[string]string{sourceHeader: sourceMCP}
	if err := c.doJSON(ctx, http.MethodPut, fmt.Sprintf("/api/residential-expenses/%d", id), req, &item, headers); err != nil {
		return nil, err
	}
	return &item, nil
}

// DeleteResidentialExpense elimina lógicamente un gasto común.
func (c *Client) DeleteResidentialExpense(ctx context.Context, id int64) error {
	headers := map[string]string{sourceHeader: sourceMCP}
	return c.doJSON(ctx, http.MethodDelete, fmt.Sprintf("/api/residential-expenses/%d", id), nil, nil, headers)
}
