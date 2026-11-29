package models

import "time"

// AutoRental es un alquiler de vehículo por días: el rango es inclusivo y el
// total se calcula como daily_amount × días (SPEC-167 ampliación).
type AutoRental struct {
	ID          int64      `json:"id"`
	AutoID      int64      `json:"auto_id"`
	StartDate   string     `json:"start_date"`
	EndDate     string     `json:"end_date"`
	DailyAmount float64    `json:"daily_amount"`
	CurrencyID  int64      `json:"currency_id"`
	Status      string     `json:"status"`
	Tenant      string     `json:"tenant"`
	Notes       string     `json:"notes"`
	PaidAt      *time.Time `json:"paid_at,omitempty"`
	Days        int        `json:"days"`
	Total       float64    `json:"total"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

const (
	AutoRentalStatusPending = "pending"
	AutoRentalStatusPaid    = "paid"
)

// AutoFinanceMoney es un importe en una moneda.
type AutoFinanceMoney struct {
	Currency string  `json:"currency"`
	Amount   float64 `json:"amount"`
}

// AutoFinanceRow es el resumen mensual de un vehículo.
type AutoFinanceRow struct {
	AutoID          int64              `json:"auto_id"`
	Name            string             `json:"name"`
	Income          []AutoFinanceMoney `json:"income"`
	Expenses        []AutoFinanceMoney `json:"expenses"`
	Net             []AutoFinanceMoney `json:"net"`
	PendingIncome   []AutoFinanceMoney `json:"pending_income"`
	PendingExpenses []AutoFinanceMoney `json:"pending_expenses"`
}

// AutoFinanceTotals agrega el resumen de todos los vehículos.
type AutoFinanceTotals struct {
	Income          []AutoFinanceMoney `json:"income"`
	Expenses        []AutoFinanceMoney `json:"expenses"`
	Net             []AutoFinanceMoney `json:"net"`
	PendingIncome   []AutoFinanceMoney `json:"pending_income"`
	PendingExpenses []AutoFinanceMoney `json:"pending_expenses"`
}

// AutoFinanceSummary es la respuesta del resumen mensual de vehículos.
type AutoFinanceSummary struct {
	Year   int               `json:"year"`
	Month  int               `json:"month"`
	Autos  []AutoFinanceRow  `json:"autos"`
	Totals AutoFinanceTotals `json:"totals"`
}

// AutoFinanceMonth es un punto de la serie mensual de un vehículo.
type AutoFinanceMonth struct {
	Year     int                `json:"year"`
	Month    int                `json:"month"`
	Income   []AutoFinanceMoney `json:"income"`
	Expenses []AutoFinanceMoney `json:"expenses"`
	Net      []AutoFinanceMoney `json:"net"`
}

// AutoFinanceDetail es el detalle financiero de un vehículo: el mes elegido,
// la serie de 12 meses y las monedas presentes.
type AutoFinanceDetail struct {
	AutoID          int64              `json:"auto_id"`
	Name            string             `json:"name"`
	Year            int                `json:"year"`
	Month           int                `json:"month"`
	Currencies      []string           `json:"currencies"`
	Income          []AutoFinanceMoney `json:"income"`
	Expenses        []AutoFinanceMoney `json:"expenses"`
	Net             []AutoFinanceMoney `json:"net"`
	PendingIncome   []AutoFinanceMoney `json:"pending_income"`
	PendingExpenses []AutoFinanceMoney `json:"pending_expenses"`
	Months          []AutoFinanceMonth `json:"months"`
}
