package models

// PensionFinanceFilters define el rango y los filtros de la vista de finanzas
// de pensión (SPEC-182). Las fechas ya vienen resueltas como año/mes.
type PensionFinanceFilters struct {
	FromYear   int
	FromMonth  int
	ToYear     int
	ToMonth    int
	ChildID    int64
	CategoryID int64
	Status     string
}

// PensionFinanceRow es una fila agrupada que devuelve el storage. El servicio
// la usa para armar los distintos cortes del resumen.
type PensionFinanceRow struct {
	Year              int
	Month             int
	ChildID           int64
	ChildName         string
	PensionCategoryID int64
	CategoryName      string
	Currency          string
	Status            string
	Total             float64
	Count             int
}

// PensionFinanceRange describe el rango efectivo del resumen.
type PensionFinanceRange struct {
	From   string `json:"from"`
	To     string `json:"to"`
	Months int    `json:"months"`
}

// PensionFinanceFiltersView refleja los filtros aplicados; nil = sin filtro.
type PensionFinanceFiltersView struct {
	ChildID    *int64  `json:"child_id"`
	CategoryID *int64  `json:"category_id"`
	Status     *string `json:"status"`
}

// PensionFinanceTotal agrupa los montos de una moneda por estado.
type PensionFinanceTotal struct {
	Currency string  `json:"currency"`
	Total    float64 `json:"total"`
	Paid     float64 `json:"paid"`
	Pending  float64 `json:"pending"`
	Rejected float64 `json:"rejected"`
	Count    int     `json:"count"`
}

// PensionFinanceCategory agrupa por categoría de pensión y moneda.
type PensionFinanceCategory struct {
	PensionCategoryID int64   `json:"pension_category_id"`
	CategoryName      string  `json:"category_name"`
	Currency          string  `json:"currency"`
	Total             float64 `json:"total"`
	Paid              float64 `json:"paid"`
	Pending           float64 `json:"pending"`
	Rejected          float64 `json:"rejected"`
	Count             int     `json:"count"`
}

// PensionFinanceChild agrupa por hijo y moneda.
type PensionFinanceChild struct {
	ChildID   int64   `json:"child_id"`
	ChildName string  `json:"child_name"`
	Currency  string  `json:"currency"`
	Total     float64 `json:"total"`
	Paid      float64 `json:"paid"`
	Pending   float64 `json:"pending"`
	Rejected  float64 `json:"rejected"`
	Count     int     `json:"count"`
}

// PensionFinanceStatus agrupa por estado y moneda.
type PensionFinanceStatus struct {
	Status   string  `json:"status"`
	Currency string  `json:"currency"`
	Total    float64 `json:"total"`
	Count    int     `json:"count"`
}

// PensionFinanceMonth es un punto de la serie mensual por moneda.
type PensionFinanceMonth struct {
	Period   string  `json:"period"`
	Currency string  `json:"currency"`
	Total    float64 `json:"total"`
	Paid     float64 `json:"paid"`
	Pending  float64 `json:"pending"`
	Rejected float64 `json:"rejected"`
	Count    int     `json:"count"`
}

// PensionFinanceSummary es la respuesta agregada de finanzas de pensión.
type PensionFinanceSummary struct {
	Range        PensionFinanceRange       `json:"range"`
	Filters      PensionFinanceFiltersView `json:"filters"`
	RecordsCount int                       `json:"records_count"`
	Totals       []PensionFinanceTotal     `json:"totals"`
	ByCategory   []PensionFinanceCategory  `json:"by_category"`
	ByChild      []PensionFinanceChild     `json:"by_child"`
	ByStatus     []PensionFinanceStatus    `json:"by_status"`
	ByMonth      []PensionFinanceMonth     `json:"by_month,omitempty"`
}
