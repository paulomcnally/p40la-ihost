package models

import "time"

type Institution struct {
	ID         int64     `json:"id"`
	Name       string    `json:"name"`
	CategoryID *int64    `json:"category_id,omitempty"`
	Scope      string    `json:"scope"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// Ámbitos de visibilidad de una institución (SPEC-167).
const (
	InstitutionScopeHome = "home"
	InstitutionScopeAuto = "auto"
	InstitutionScopeBoth = "both"
)

type InstitutionAnalyzer struct {
	ID            int64     `json:"id"`
	InstitutionID int64     `json:"institution_id"`
	AnalyzerID    string    `json:"analyzer_id"`
	CreatedAt     time.Time `json:"created_at"`
}
