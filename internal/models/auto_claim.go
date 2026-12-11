package models

import "time"

// Estados de un reclamo de seguro de vehículo (SPEC-188).
const (
	ClaimStatusInProgress = "in_progress"
	ClaimStatusCancelled  = "cancelled"
	ClaimStatusApproved   = "approved"
)

// ClaimStatuses enumera los estados admitidos de un reclamo.
var ClaimStatuses = []string{ClaimStatusInProgress, ClaimStatusCancelled, ClaimStatusApproved}

// AutoClaim representa un reclamo (siniestro) presentado contra la póliza de
// un vehículo. La cobertura es un snapshot de la póliza al momento del hecho.
type AutoClaim struct {
	ID              int64     `json:"id"`
	AutoID          int64     `json:"auto_id"`
	ServiceID       int64     `json:"service_id"`
	CoverageType    string    `json:"coverage_type"`
	ClaimNumber     string    `json:"claim_number"`
	OccurredOn      string    `json:"occurred_on"`
	SubmittedOn     string    `json:"submitted_on"`
	Description     string    `json:"description"`
	Status          string    `json:"status"`
	ClaimedAmount   float64   `json:"claimed_amount"`
	ApprovedAmount  float64   `json:"approved_amount"`
	CurrencyID      int64     `json:"currency_id"`
	CurrencyCode    string    `json:"currency_code"`
	ResolvedOn      *string   `json:"resolved_on"`
	Notes           string    `json:"notes"`
	ServiceName     string    `json:"service_name"`
	InstitutionName string    `json:"institution_name"`
	PolicyNumber    string    `json:"policy_number"`
	RepairCount     int64     `json:"repair_count"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// AutoClaimRepair es una reparación (auto_maintenances) vinculada al reclamo,
// con los costos de mano de obra e insumos calculados desde sus líneas.
type AutoClaimRepair struct {
	ID              int64   `json:"id"`
	PerformedAt     string  `json:"performed_at"`
	InstitutionName string  `json:"institution_name"`
	Description     string  `json:"description"`
	LaborCost       float64 `json:"labor_cost"`
	SuppliesCost    float64 `json:"supplies_cost"`
	TotalCost       float64 `json:"total_cost"`
	CurrencyID      int64   `json:"currency_id"`
	CurrencyCode    string  `json:"currency_code"`
}

// AutoClaimCurrencyTotal agrega los costos de reparaciones por moneda.
type AutoClaimCurrencyTotal struct {
	CurrencyID   int64   `json:"currency_id"`
	CurrencyCode string  `json:"currency_code"`
	LaborCost    float64 `json:"labor_cost"`
	SuppliesCost float64 `json:"supplies_cost"`
	Total        float64 `json:"total"`
}

// AutoClaimDetail agrega las reparaciones y sus totales al reclamo.
type AutoClaimDetail struct {
	AutoClaim
	Repairs          []AutoClaimRepair        `json:"repairs"`
	TotalsByCurrency []AutoClaimCurrencyTotal `json:"totals_by_currency"`
}

// AutoClaimInput es el payload de creación y edición de un reclamo.
type AutoClaimInput struct {
	ServiceID      int64   `json:"service_id"`
	CoverageType   string  `json:"coverage_type"`
	ClaimNumber    string  `json:"claim_number"`
	OccurredOn     string  `json:"occurred_on"`
	SubmittedOn    string  `json:"submitted_on"`
	Description    string  `json:"description"`
	Status         string  `json:"status"`
	ClaimedAmount  float64 `json:"claimed_amount"`
	ApprovedAmount float64 `json:"approved_amount"`
	CurrencyID     int64   `json:"currency_id"`
	ResolvedOn     *string `json:"resolved_on"`
	Notes          string  `json:"notes"`
}
