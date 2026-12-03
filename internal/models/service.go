package models

import "time"

type Service struct {
	ID                    int64      `json:"id"`
	Scope                 string     `json:"scope"`
	HomeID                *int64     `json:"home_id"`
	AutoID                *int64     `json:"auto_id,omitempty"`
	ResidentialID         *int64     `json:"residential_id,omitempty"`
	Name                  string     `json:"name"`
	Institution           string     `json:"institution,omitempty"`
	CurrencyID            int64      `json:"currency_id"`
	Frequency             string     `json:"frequency"`
	SuggestedAmount       float64    `json:"suggested_amount"`
	Active                bool       `json:"active"`
	IconKey               string     `json:"icon_key"`
	BillingType           string     `json:"billing_type"`
	BillingDay            *int       `json:"billing_day"`
	AutoGenerate          bool       `json:"auto_generate"`
	InstitutionID         *int64     `json:"institution_id,omitempty"`
	InstitutionAnalyzerID *int64     `json:"institution_analyzer_id,omitempty"`
	StartDate             *string    `json:"start_date,omitempty"`
	EndDate               *string    `json:"end_date,omitempty"`
	IsRecurring           bool       `json:"is_recurring"`
	IsInsurance           bool       `json:"is_insurance"`
	WebhookUUID           string     `json:"webhook_uuid,omitempty"`
	LastWebhookRequest    *time.Time `json:"last_webhook_request,omitempty"`
	AutomationAccountID   *int64     `json:"automation_account_id,omitempty"`
	LatestBillStatus      *string    `json:"latest_bill_status"`
	// HasContract indica si existe un contrato PDF en el volumen (SPEC-123).
	// Es calculado, no se persiste.
	HasContract bool       `json:"has_contract"`
	DeletedAt   *time.Time `json:"deleted_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`

	// ConfirmScopeChange no se persiste: es el flag de REQ-011 que exige el
	// cliente al cambiar el ámbito de un servicio con facturas.
	ConfirmScopeChange bool `json:"-"`
}

// ScopeHome y ScopeAuto son los destinos posibles de un servicio (SPEC-167).
const (
	ScopeHome = "home"
	ScopeAuto = "auto"
)
