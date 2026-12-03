package residential

// ModuleID es el identificador canónico del módulo (ARCH-MODULES).
const (
	ModuleID      = "home.residential"
	ModuleVersion = "1.0.0"
)

// ResidentialInput es el contrato de alta y edición de un residencial.
// En la edición, los punteros nulos conservan el valor actual.
type ResidentialInput struct {
	Name    *string `json:"name,omitempty"`
	Address *string `json:"address,omitempty"`
	Notes   *string `json:"notes,omitempty"`
	Active  *bool   `json:"active,omitempty"`
}

// ExpenseInput es el contrato de alta y edición de un gasto común.
// En la edición, los punteros nulos conservan el valor actual.
type ExpenseInput struct {
	ResidentialID *int64   `json:"residential_id,omitempty"`
	HomeID        *int64   `json:"home_id,omitempty"`
	Concept       *string  `json:"concept,omitempty"`
	Kind          *string  `json:"kind,omitempty"`
	Amount        *float64 `json:"amount,omitempty"`
	CurrencyID    *int64   `json:"currency_id,omitempty"`
	ExpenseDate   *string  `json:"expense_date,omitempty"`
	Paid          *bool    `json:"paid,omitempty"`
	Notes         *string  `json:"notes,omitempty"`
	// ClearHome desasigna la casa en una edición (home_id = NULL).
	ClearHome bool `json:"clear_home,omitempty"`
}

// ExpenseFilter filtra el listado de gastos comunes.
type ExpenseFilter struct {
	ResidentialID *int64
	HomeID        *int64
	Year          int
	Kind          string
	Paid          *bool
}
