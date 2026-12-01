package models

// Unidades admitidas para una carga de combustible (SPEC-175).
const (
	AutoFuelUnitLiters  = "liters"
	AutoFuelUnitGallons = "gallons"
)

// AutoFuelLog representa una carga de combustible asociada a un auto.
type AutoFuelLog struct {
	ID              int64   `json:"id"`
	AutoID          int64   `json:"auto_id"`
	FilledOn        string  `json:"filled_on"`
	FuelType        string  `json:"fuel_type"`
	Quantity        float64 `json:"quantity"`
	Unit            string  `json:"unit"`
	Amount          float64 `json:"amount"`
	CurrencyID      int64   `json:"currency_id"`
	InstitutionID   int64   `json:"institution_id"`
	InstitutionName string  `json:"institution_name"`
	CreatedAt       string  `json:"created_at"`
	UpdatedAt       string  `json:"updated_at"`
}

// AutoFuelLogInput es el payload de POST /api/autos/{id}/fuel-logs.
type AutoFuelLogInput struct {
	FilledOn      string  `json:"filled_on"`
	FuelType      string  `json:"fuel_type,omitempty"`
	Quantity      float64 `json:"quantity"`
	Unit          string  `json:"unit"`
	Amount        float64 `json:"amount"`
	CurrencyID    int64   `json:"currency_id"`
	InstitutionID int64   `json:"institution_id"`
}

// AutoFuelLogUpdateInput es el payload de PUT con merge parcial. Los campos
// omitidos conservan su valor actual.
type AutoFuelLogUpdateInput struct {
	FilledOn      *string  `json:"filled_on,omitempty"`
	FuelType      *string  `json:"fuel_type,omitempty"`
	Quantity      *float64 `json:"quantity,omitempty"`
	Unit          *string  `json:"unit,omitempty"`
	Amount        *float64 `json:"amount,omitempty"`
	CurrencyID    *int64   `json:"currency_id,omitempty"`
	InstitutionID *int64   `json:"institution_id,omitempty"`
}
