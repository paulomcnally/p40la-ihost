package models

import "time"

// Tipos de gasto común del residencial (SPEC-180).
const (
	ResidentialExpenseMaintenance = "maintenance"
	ResidentialExpenseSecurity    = "security"
	ResidentialExpenseCleaning    = "cleaning"
	ResidentialExpenseFee         = "fee"
	ResidentialExpenseOther       = "other"
)

// ResidentialExpenseKinds contiene los tipos de gasto válidos.
var ResidentialExpenseKinds = []string{
	ResidentialExpenseMaintenance,
	ResidentialExpenseSecurity,
	ResidentialExpenseCleaning,
	ResidentialExpenseFee,
	ResidentialExpenseOther,
}

// Residential agrupa casas que comparten áreas comunes y gastos (SPEC-180).
type Residential struct {
	ID           int64      `json:"id"`
	Name         string     `json:"name"`
	Address      string     `json:"address,omitempty"`
	Notes        string     `json:"notes,omitempty"`
	Active       bool       `json:"active"`
	HomeCount    int64      `json:"home_count"`
	ExpenseCount int64      `json:"expense_count"`
	DeletedAt    *time.Time `json:"deleted_at,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

// ResidentialExpense es un gasto de un solo pago de las áreas comunes.
// HomeID es opcional: identifica la casa que asume el gasto. Sin casa, el
// gasto es general del residencial y no se imputa a ninguna vivienda.
type ResidentialExpense struct {
	ID            int64      `json:"id"`
	ResidentialID int64      `json:"residential_id"`
	HomeID        *int64     `json:"home_id"`
	HomeName      string     `json:"home_name,omitempty"`
	Concept       string     `json:"concept"`
	Kind          string     `json:"kind"`
	Amount        float64    `json:"amount"`
	CurrencyID    int64      `json:"currency_id"`
	CurrencyCode  string     `json:"currency_code,omitempty"`
	ExpenseDate   string     `json:"expense_date"`
	Paid          bool       `json:"paid"`
	PaidAt        *time.Time `json:"paid_at,omitempty"`
	Notes         string     `json:"notes,omitempty"`
	DeletedAt     *time.Time `json:"deleted_at,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

// ResidentialMoney es un total por moneda.
type ResidentialMoney struct {
	Currency string  `json:"currency"`
	Amount   float64 `json:"amount"`
}

// ResidentialExpenseTotals separa los totales pagados y pendientes.
type ResidentialExpenseTotals struct {
	Paid    []ResidentialMoney `json:"paid"`
	Pending []ResidentialMoney `json:"pending"`
}

// ResidentialExpenseList es la respuesta del listado de gastos comunes.
type ResidentialExpenseList struct {
	Items  []ResidentialExpense     `json:"items"`
	Totals ResidentialExpenseTotals `json:"totals"`
}

// ResidentialService es un servicio recurrente etiquetado como gasto común del
// residencial (P1). El servicio sigue perteneciendo a una casa.
type ResidentialService struct {
	ID              int64   `json:"id"`
	Name            string  `json:"name"`
	HomeID          *int64  `json:"home_id"`
	HomeName        string  `json:"home_name,omitempty"`
	Frequency       string  `json:"frequency"`
	SuggestedAmount float64 `json:"suggested_amount"`
	CurrencyID      int64   `json:"currency_id"`
	CurrencyCode    string  `json:"currency_code,omitempty"`
	Active          bool    `json:"active"`
}
