package api

import (
	"context"
	"fmt"
	"net/http"
)

// AutosAPI es el contrato de autos que consumen las tools. Permite usar una
// API falsa en tests sin arrastrar los métodos de facturas.
type AutosAPI interface {
	ListAutos(ctx context.Context) ([]Auto, error)
	GetAuto(ctx context.Context, id int64) (*Auto, error)
	CreateAuto(ctx context.Context, req AutoRequest) (*Auto, error)
	UpdateAuto(ctx context.Context, id int64, req AutoRequest) (*Auto, error)
	DeleteAuto(ctx context.Context, id int64) error
	ListAvailableServices(ctx context.Context, autoID int64) ([]AvailableService, error)
	CreateMaintenance(ctx context.Context, autoID int64, req MaintenanceRequest) (*Maintenance, error)
	GetMaintenance(ctx context.Context, autoID, maintenanceID int64) (*Maintenance, error)
	ListMaintenances(ctx context.Context, autoID int64) (*MaintenanceList, error)
	UpdateMaintenance(ctx context.Context, autoID, maintenanceID int64, req MaintenanceRequest) (*Maintenance, error)
	DeleteMaintenance(ctx context.Context, autoID, maintenanceID int64) error
	CreateMaintenanceItem(ctx context.Context, autoID, maintenanceID int64, req MaintenanceItemRequest) (*MaintenanceItem, error)
	ListClaims(ctx context.Context, autoID int64) ([]Claim, error)
	GetClaim(ctx context.Context, autoID, claimID int64) (*ClaimDetail, error)
	CreateClaim(ctx context.Context, autoID int64, req ClaimRequest) (*ClaimDetail, error)
	UpdateClaim(ctx context.Context, autoID, claimID int64, req ClaimRequest) (*ClaimDetail, error)
	DeleteClaim(ctx context.Context, autoID, claimID int64) error
	ListClaimEvents(ctx context.Context, autoID, claimID int64) ([]ClaimEvent, error)
	GetClaimEvent(ctx context.Context, autoID, claimID, eventID int64) (*ClaimEvent, error)
	CreateClaimEvent(ctx context.Context, autoID, claimID int64, req ClaimEventRequest) (*ClaimEvent, error)
	UpdateClaimEvent(ctx context.Context, autoID, claimID, eventID int64, req ClaimEventRequest) (*ClaimEvent, error)
	DeleteClaimEvent(ctx context.Context, autoID, claimID, eventID int64) error
	ListClaimEventAttachments(ctx context.Context, autoID, claimID, eventID int64) ([]ClaimEventAttachment, error)
	AddClaimEventAttachment(ctx context.Context, autoID, claimID, eventID int64, fileName string, data []byte) (*ClaimEventAttachment, error)
	DeleteClaimEventAttachment(ctx context.Context, autoID, claimID, eventID, attachmentID int64) error
	CreateInspection(ctx context.Context, autoID int64, req InspectionRequest) (*Inspection, error)
	IgnoreInspection(ctx context.Context, autoID int64, req InspectionIgnoreRequest) (*Inspection, error)
	ListInspections(ctx context.Context, autoID int64) (*InspectionList, error)
	ListInsurances(ctx context.Context, autoID int64) ([]InsuranceDetail, error)
	CreateInsurance(ctx context.Context, autoID int64, req InsuranceRequest) (*Insurance, error)
	ListFuelLogs(ctx context.Context, autoID int64) ([]AutoFuelLog, error)
	CreateFuelLog(ctx context.Context, autoID int64, req AutoFuelLogRequest) (*AutoFuelLog, error)
	UpdateFuelLog(ctx context.Context, autoID, logID int64, req AutoFuelLogRequest) (*AutoFuelLog, error)
	DeleteFuelLog(ctx context.Context, autoID, logID int64) error
	ListMileageLogs(ctx context.Context, autoID int64) ([]AutoMileageLog, error)
	CreateMileageLog(ctx context.Context, autoID int64, req AutoMileageLogRequest) (*AutoMileageLog, error)
	UpdateMileageLog(ctx context.Context, autoID, logID int64, req AutoMileageLogRequest) (*AutoMileageLog, error)
	DeleteMileageLog(ctx context.Context, autoID, logID int64) error
}

// FullAPI es la unión de contratos que monta el servidor MCP.
type FullAPI interface {
	API
	AutosAPI
	ReadAPI
	DebtBillsAPI
	HomeMaintenanceAPI
	HomeWorkRequestAPI
	BudgetAPI
	PensionAPI
	ResidentialAPI
	HomesAPI
	HomeDeviceAPI
}

// Auto es el subconjunto de un vehículo que necesita el MCP.
type Auto struct {
	ID       int64  `json:"id"`
	Year     int64  `json:"year"`
	Model    string `json:"model"`
	Brand    string `json:"brand"`
	Color    string `json:"color"`
	Icon     string `json:"icon"`
	Motor    string `json:"motor"`
	Chasis   string `json:"chasis"`
	VIN      string `json:"vin"`
	Placa    string `json:"placa"`
	FuelType string `json:"fuel_type"`
	// FuelBars son las barras del indicador de combustible (SPEC-192).
	FuelBars *int64 `json:"fuel_bars,omitempty"`
	// VehicleType clasifica el vehículo (SPEC-191).
	VehicleType string `json:"vehicle_type"`
}

// AutoRequest es el contrato de POST /api/autos y PUT /api/autos/{id}.
type AutoRequest struct {
	Year        int64  `json:"year"`
	Model       string `json:"model"`
	Brand       string `json:"brand"`
	Color       string `json:"color"`
	Icon        string `json:"icon"`
	Motor       string `json:"motor"`
	Chasis      string `json:"chasis"`
	VIN         string `json:"vin"`
	Placa       string `json:"placa"`
	FuelType    string `json:"fuel_type"`
	FuelBars    *int64 `json:"fuel_bars,omitempty"`
	VehicleType string `json:"vehicle_type"`
}

// MaintenanceRequest es el contrato de POST /api/autos/{id}/maintenances.
type MaintenanceRequest struct {
	PerformedAt   string `json:"performed_at"`
	Mileage       int64  `json:"mileage"`
	InstitutionID int64  `json:"institution_id"`
	Description   string `json:"description"`
	CurrencyID    int64  `json:"currency_id"`
	ClaimID       *int64 `json:"claim_id,omitempty"`
}

// MaintenanceItemRequest es el contrato de POST
// /api/autos/{id}/maintenances/{maintenance_id}/items.
type MaintenanceItemRequest struct {
	ItemType    string  `json:"item_type"`
	Description string  `json:"description"`
	Amount      float64 `json:"amount"`
}

// MaintenanceItem es una línea de mano de obra o insumos.
type MaintenanceItem struct {
	ID            int64   `json:"id"`
	MaintenanceID int64   `json:"maintenance_id"`
	ItemType      string  `json:"item_type"`
	Description   string  `json:"description"`
	Amount        float64 `json:"amount"`
}

// Maintenance es el detalle devuelto por la API al crear un mantenimiento.
type Maintenance struct {
	ID              int64             `json:"id"`
	AutoID          int64             `json:"auto_id"`
	PerformedAt     string            `json:"performed_at"`
	Mileage         int64             `json:"mileage"`
	InstitutionID   int64             `json:"institution_id"`
	InstitutionName string            `json:"institution_name,omitempty"`
	Description     string            `json:"description"`
	CurrencyID      int64             `json:"currency_id"`
	CurrencyCode    string            `json:"currency_code,omitempty"`
	LaborCost       float64           `json:"labor_cost"`
	SuppliesCost    float64           `json:"supplies_cost"`
	TotalCost       float64           `json:"total_cost"`
	Items           []MaintenanceItem `json:"items"`
	ClaimID         *int64            `json:"claim_id,omitempty"`
	ClaimNumber     string            `json:"claim_number,omitempty"`
	ClaimStatus     string            `json:"claim_status,omitempty"`
}

// MaintenanceCurrencyTotal es el total de mantenimientos por moneda.
type MaintenanceCurrencyTotal struct {
	CurrencyID   int64   `json:"currency_id"`
	CurrencyCode string  `json:"currency_code"`
	Total        float64 `json:"total"`
}

// MaintenanceList es la respuesta de GET /api/autos/{id}/maintenances.
type MaintenanceList struct {
	Items            []Maintenance              `json:"items"`
	LatestMileage    int64                      `json:"latest_mileage"`
	TotalsByCurrency []MaintenanceCurrencyTotal `json:"totals_by_currency"`
}

// ClaimRequest es el contrato de POST/PUT /api/autos/{id}/claims.
type ClaimRequest struct {
	ServiceID      int64   `json:"service_id,omitempty"`
	CoverageType   string  `json:"coverage_type,omitempty"`
	ClaimNumber    string  `json:"claim_number,omitempty"`
	OccurredOn     string  `json:"occurred_on,omitempty"`
	SubmittedOn    string  `json:"submitted_on,omitempty"`
	Description    string  `json:"description,omitempty"`
	Status         string  `json:"status,omitempty"`
	ClaimedAmount  float64 `json:"claimed_amount,omitempty"`
	ApprovedAmount float64 `json:"approved_amount,omitempty"`
	CurrencyID     int64   `json:"currency_id,omitempty"`
	ResolvedOn     *string `json:"resolved_on,omitempty"`
	Notes          string  `json:"notes,omitempty"`
}

// Claim es un reclamo de seguro de vehículo.
type Claim struct {
	ID              int64   `json:"id"`
	AutoID          int64   `json:"auto_id"`
	ServiceID       int64   `json:"service_id"`
	CoverageType    string  `json:"coverage_type"`
	ClaimNumber     string  `json:"claim_number"`
	OccurredOn      string  `json:"occurred_on"`
	SubmittedOn     string  `json:"submitted_on"`
	Description     string  `json:"description"`
	Status          string  `json:"status"`
	ClaimedAmount   float64 `json:"claimed_amount"`
	ApprovedAmount  float64 `json:"approved_amount"`
	CurrencyID      int64   `json:"currency_id"`
	CurrencyCode    string  `json:"currency_code"`
	ResolvedOn      *string `json:"resolved_on"`
	Notes           string  `json:"notes"`
	ServiceName     string  `json:"service_name"`
	InstitutionName string  `json:"institution_name"`
	PolicyNumber    string  `json:"policy_number"`
	RepairCount     int64   `json:"repair_count"`
	CreatedAt       string  `json:"created_at"`
	UpdatedAt       string  `json:"updated_at"`
}

// ClaimRepair es una reparación vinculada al reclamo.
type ClaimRepair struct {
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

// ClaimCurrencyTotal es el total de reparaciones por moneda.
type ClaimCurrencyTotal struct {
	CurrencyID   int64   `json:"currency_id"`
	CurrencyCode string  `json:"currency_code"`
	LaborCost    float64 `json:"labor_cost"`
	SuppliesCost float64 `json:"supplies_cost"`
	Total        float64 `json:"total"`
}

// ClaimDetail agrega reparaciones y totales al reclamo.
type ClaimDetail struct {
	Claim
	Repairs          []ClaimRepair        `json:"repairs"`
	TotalsByCurrency []ClaimCurrencyTotal `json:"totals_by_currency"`
}

// ClaimEvent es un hecho cronológico de un reclamo (SPEC-189).
type ClaimEvent struct {
	ID          int64                  `json:"id"`
	ClaimID     int64                  `json:"claim_id"`
	EventOn     string                 `json:"event_on"`
	Title       string                 `json:"title"`
	Description string                 `json:"description"`
	CreatedAt   string                 `json:"created_at"`
	UpdatedAt   string                 `json:"updated_at"`
	Attachments []ClaimEventAttachment `json:"attachments"`
}

// ClaimEventRequest es el contrato de POST/PUT de eventos de reclamo.
type ClaimEventRequest struct {
	EventOn     string `json:"event_on"`
	Title       string `json:"title"`
	Description string `json:"description"`
}

// ClaimEventAttachment es la evidencia adjunta a un evento de reclamo.
type ClaimEventAttachment struct {
	ID        int64  `json:"id"`
	EventID   int64  `json:"event_id"`
	MediaType string `json:"media_type"`
	FileName  string `json:"file_name"`
	MimeType  string `json:"mime_type"`
	SizeBytes int64  `json:"size_bytes"`
	SHA256    string `json:"sha256"`
	CreatedAt string `json:"created_at"`
}

// InspectionRequest es el contrato de POST /api/autos/{id}/inspections.
type InspectionRequest struct {
	PerformedAt    string  `json:"performed_at"`
	InspectionYear int64   `json:"inspection_year"`
	InstitutionID  int64   `json:"institution_id"`
	Result         string  `json:"result"`
	Notes          string  `json:"notes"`
	Amount         float64 `json:"amount"`
	CurrencyID     *int64  `json:"currency_id,omitempty"`
}

// InspectionIgnoreRequest es el contrato de
// POST /api/autos/{id}/inspections/ignored (SPEC-169).
type InspectionIgnoreRequest struct {
	InspectionYear int64  `json:"inspection_year"`
	Reason         string `json:"reason,omitempty"`
}

// Inspection es una inspección mecánica registrada.
type Inspection struct {
	ID              int64   `json:"id"`
	AutoID          int64   `json:"auto_id"`
	PerformedAt     string  `json:"performed_at"`
	InspectionYear  int64   `json:"inspection_year"`
	InstitutionID   int64   `json:"institution_id"`
	InstitutionName string  `json:"institution_name,omitempty"`
	Result          string  `json:"result"`
	Notes           string  `json:"notes"`
	Amount          float64 `json:"amount"`
	CurrencyID      *int64  `json:"currency_id,omitempty"`
	CurrencyCode    string  `json:"currency_code,omitempty"`
}

// InspectionSchedule es el cronograma calculado por el backend.
type InspectionSchedule struct {
	FirstDueYear  int64   `json:"first_due_year"`
	NextDueYear   int64   `json:"next_due_year"`
	NextDueDate   string  `json:"next_due_date"`
	Status        string  `json:"status"`
	DaysUntilDue  int64   `json:"days_until_due"`
	ApprovedYears []int64 `json:"approved_years"`
	RejectedYears []int64 `json:"rejected_years"`
	IgnoredYears  []int64 `json:"ignored_years"`
}

// InspectionList es la respuesta de GET /api/autos/{id}/inspections.
type InspectionList struct {
	Items    []Inspection       `json:"items"`
	Schedule InspectionSchedule `json:"schedule"`
}

// InsuranceRequest es el contrato de POST /api/autos/{id}/services.
type InsuranceRequest struct {
	ServiceID     int64  `json:"service_id"`
	CoverageType  string `json:"coverage_type"`
	PolicyNumber  string `json:"policy_number"`
	Certificate   string `json:"certificate"`
	InsurerNumber string `json:"insurer_number"`
}

// Insurance es la asociación entre un auto y un servicio de seguro.
type Insurance struct {
	ID            int64   `json:"id"`
	AutoID        int64   `json:"auto_id"`
	ServiceID     int64   `json:"service_id"`
	CoverageType  string  `json:"coverage_type"`
	PolicyNumber  string  `json:"policy_number"`
	Certificate   *string `json:"certificate,omitempty"`
	InsurerNumber string  `json:"insurer_number"`
}

// InsuranceDetail agrega los datos del servicio a la asociación.
type InsuranceDetail struct {
	Insurance
	ServiceName     string  `json:"service_name"`
	InstitutionName string  `json:"institution_name"`
	CurrencyID      int64   `json:"currency_id"`
	SuggestedAmount float64 `json:"suggested_amount"`
	Frequency       string  `json:"frequency"`
	Active          bool    `json:"active"`
	StartDate       *string `json:"start_date,omitempty"`
	EndDate         *string `json:"end_date,omitempty"`
}

// AutoRentalRequest es el contrato de POST/PUT /api/autos/{id}/rentals.
type AutoRentalRequest struct {
	StartDate   string  `json:"start_date"`
	EndDate     string  `json:"end_date"`
	DailyAmount float64 `json:"daily_amount"`
	CurrencyID  int64   `json:"currency_id"`
	Status      string  `json:"status"`
	Tenant      string  `json:"tenant"`
	Notes       string  `json:"notes"`
}

// AutoRental es un alquiler diario de un vehículo.
type AutoRental struct {
	ID          int64   `json:"id"`
	AutoID      int64   `json:"auto_id"`
	StartDate   string  `json:"start_date"`
	EndDate     string  `json:"end_date"`
	DailyAmount float64 `json:"daily_amount"`
	CurrencyID  int64   `json:"currency_id"`
	Status      string  `json:"status"`
	Tenant      string  `json:"tenant"`
	Notes       string  `json:"notes"`
	Days        int     `json:"days"`
	Total       float64 `json:"total"`
}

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

// AutoFinanceSummary es la respuesta de /api/autos/finance/summary.
type AutoFinanceSummary struct {
	Year   int               `json:"year"`
	Month  int               `json:"month"`
	Autos  []AutoFinanceRow  `json:"autos"`
	Totals AutoFinanceTotals `json:"totals"`
}

// AvailableService es el subconjunto de un servicio que puede asociarse como
// seguro a un auto.
type AvailableService struct {
	ID              int64   `json:"id"`
	Name            string  `json:"name"`
	Institution     string  `json:"institution,omitempty"`
	CurrencyID      int64   `json:"currency_id"`
	SuggestedAmount float64 `json:"suggested_amount"`
	Frequency       string  `json:"frequency"`
	Active          bool    `json:"active"`
	IsInsurance     bool    `json:"is_insurance"`
}

// ListAutos devuelve todos los autos.
func (c *Client) ListAutos(ctx context.Context) ([]Auto, error) {
	var autos []Auto
	if err := c.doJSON(ctx, "GET", "/api/autos", nil, &autos, nil); err != nil {
		return nil, err
	}
	return autos, nil
}

// GetAuto devuelve un auto por ID.
func (c *Client) GetAuto(ctx context.Context, id int64) (*Auto, error) {
	var auto Auto
	if err := c.doJSON(ctx, "GET", fmt.Sprintf("/api/autos/%d", id), nil, &auto, nil); err != nil {
		return nil, err
	}
	return &auto, nil
}

// CreateAuto crea un auto.
func (c *Client) CreateAuto(ctx context.Context, req AutoRequest) (*Auto, error) {
	var auto Auto
	if err := c.doJSON(ctx, "POST", "/api/autos", req, &auto, sourceHeaders()); err != nil {
		return nil, err
	}
	return &auto, nil
}

// UpdateAuto actualiza un auto existente.
func (c *Client) UpdateAuto(ctx context.Context, id int64, req AutoRequest) (*Auto, error) {
	var auto Auto
	if err := c.doJSON(ctx, "PUT", fmt.Sprintf("/api/autos/%d", id), req, &auto, sourceHeaders()); err != nil {
		return nil, err
	}
	return &auto, nil
}

// DeleteAuto elimina un vehículo.
func (c *Client) DeleteAuto(ctx context.Context, id int64) error {
	return c.doJSON(ctx, "DELETE", fmt.Sprintf("/api/autos/%d", id), nil, nil, sourceHeaders())
}

// ListAvailableServices devuelve los servicios que pueden asociarse al auto.
func (c *Client) ListAvailableServices(ctx context.Context, autoID int64) ([]AvailableService, error) {
	var services []AvailableService
	if err := c.doJSON(ctx, "GET", fmt.Sprintf("/api/autos/%d/available-services", autoID), nil, &services, nil); err != nil {
		return nil, err
	}
	return services, nil
}

// CreateMaintenance registra un mantenimiento.
func (c *Client) CreateMaintenance(ctx context.Context, autoID int64, req MaintenanceRequest) (*Maintenance, error) {
	var maintenance Maintenance
	path := fmt.Sprintf("/api/autos/%d/maintenances", autoID)
	if err := c.doJSON(ctx, "POST", path, req, &maintenance, sourceHeaders()); err != nil {
		return nil, err
	}
	return &maintenance, nil
}

// GetMaintenance devuelve el detalle de un mantenimiento.
func (c *Client) GetMaintenance(ctx context.Context, autoID, maintenanceID int64) (*Maintenance, error) {
	var maintenance Maintenance
	path := fmt.Sprintf("/api/autos/%d/maintenances/%d", autoID, maintenanceID)
	if err := c.doJSON(ctx, "GET", path, nil, &maintenance, nil); err != nil {
		return nil, err
	}
	return &maintenance, nil
}

// CreateMaintenanceItem agrega una línea de mano de obra o insumos.
func (c *Client) CreateMaintenanceItem(ctx context.Context, autoID, maintenanceID int64, req MaintenanceItemRequest) (*MaintenanceItem, error) {
	var item MaintenanceItem
	path := fmt.Sprintf("/api/autos/%d/maintenances/%d/items", autoID, maintenanceID)
	if err := c.doJSON(ctx, "POST", path, req, &item, sourceHeaders()); err != nil {
		return nil, err
	}
	return &item, nil
}

// ListMaintenances devuelve los mantenimientos de un auto con sus totales.
func (c *Client) ListMaintenances(ctx context.Context, autoID int64) (*MaintenanceList, error) {
	var list MaintenanceList
	path := fmt.Sprintf("/api/autos/%d/maintenances", autoID)
	if err := c.doJSON(ctx, "GET", path, nil, &list, nil); err != nil {
		return nil, err
	}
	return &list, nil
}

// UpdateMaintenance actualiza un mantenimiento existente.
func (c *Client) UpdateMaintenance(ctx context.Context, autoID, maintenanceID int64, req MaintenanceRequest) (*Maintenance, error) {
	var maintenance Maintenance
	path := fmt.Sprintf("/api/autos/%d/maintenances/%d", autoID, maintenanceID)
	if err := c.doJSON(ctx, http.MethodPut, path, req, &maintenance, sourceHeaders()); err != nil {
		return nil, err
	}
	return &maintenance, nil
}

// DeleteMaintenance elimina un mantenimiento.
func (c *Client) DeleteMaintenance(ctx context.Context, autoID, maintenanceID int64) error {
	path := fmt.Sprintf("/api/autos/%d/maintenances/%d", autoID, maintenanceID)
	return c.doJSON(ctx, http.MethodDelete, path, nil, nil, sourceHeaders())
}

// ListClaims devuelve los reclamos de un auto.
func (c *Client) ListClaims(ctx context.Context, autoID int64) ([]Claim, error) {
	var items []Claim
	path := fmt.Sprintf("/api/autos/%d/claims", autoID)
	if err := c.doJSON(ctx, http.MethodGet, path, nil, &items, nil); err != nil {
		return nil, err
	}
	return items, nil
}

// GetClaim devuelve el detalle de un reclamo.
func (c *Client) GetClaim(ctx context.Context, autoID, claimID int64) (*ClaimDetail, error) {
	var claim ClaimDetail
	path := fmt.Sprintf("/api/autos/%d/claims/%d", autoID, claimID)
	if err := c.doJSON(ctx, http.MethodGet, path, nil, &claim, nil); err != nil {
		return nil, err
	}
	return &claim, nil
}

// CreateClaim registra un reclamo.
func (c *Client) CreateClaim(ctx context.Context, autoID int64, req ClaimRequest) (*ClaimDetail, error) {
	var claim ClaimDetail
	path := fmt.Sprintf("/api/autos/%d/claims", autoID)
	if err := c.doJSON(ctx, http.MethodPost, path, req, &claim, sourceHeaders()); err != nil {
		return nil, err
	}
	return &claim, nil
}

// UpdateClaim actualiza un reclamo.
func (c *Client) UpdateClaim(ctx context.Context, autoID, claimID int64, req ClaimRequest) (*ClaimDetail, error) {
	var claim ClaimDetail
	path := fmt.Sprintf("/api/autos/%d/claims/%d", autoID, claimID)
	if err := c.doJSON(ctx, http.MethodPut, path, req, &claim, sourceHeaders()); err != nil {
		return nil, err
	}
	return &claim, nil
}

// DeleteClaim elimina un reclamo.
func (c *Client) DeleteClaim(ctx context.Context, autoID, claimID int64) error {
	path := fmt.Sprintf("/api/autos/%d/claims/%d", autoID, claimID)
	return c.doJSON(ctx, http.MethodDelete, path, nil, nil, sourceHeaders())
}

// ListClaimEvents devuelve los eventos de un reclamo.
func (c *Client) ListClaimEvents(ctx context.Context, autoID, claimID int64) ([]ClaimEvent, error) {
	var items []ClaimEvent
	path := fmt.Sprintf("/api/autos/%d/claims/%d/events", autoID, claimID)
	if err := c.doJSON(ctx, http.MethodGet, path, nil, &items, nil); err != nil {
		return nil, err
	}
	return items, nil
}

// GetClaimEvent devuelve un evento con su evidencia.
func (c *Client) GetClaimEvent(ctx context.Context, autoID, claimID, eventID int64) (*ClaimEvent, error) {
	var item ClaimEvent
	path := fmt.Sprintf("/api/autos/%d/claims/%d/events/%d", autoID, claimID, eventID)
	if err := c.doJSON(ctx, http.MethodGet, path, nil, &item, nil); err != nil {
		return nil, err
	}
	return &item, nil
}

// CreateClaimEvent registra un evento en el reclamo.
func (c *Client) CreateClaimEvent(ctx context.Context, autoID, claimID int64, req ClaimEventRequest) (*ClaimEvent, error) {
	var item ClaimEvent
	path := fmt.Sprintf("/api/autos/%d/claims/%d/events", autoID, claimID)
	if err := c.doJSON(ctx, http.MethodPost, path, req, &item, sourceHeaders()); err != nil {
		return nil, err
	}
	return &item, nil
}

// UpdateClaimEvent actualiza un evento del reclamo.
func (c *Client) UpdateClaimEvent(ctx context.Context, autoID, claimID, eventID int64, req ClaimEventRequest) (*ClaimEvent, error) {
	var item ClaimEvent
	path := fmt.Sprintf("/api/autos/%d/claims/%d/events/%d", autoID, claimID, eventID)
	if err := c.doJSON(ctx, http.MethodPut, path, req, &item, sourceHeaders()); err != nil {
		return nil, err
	}
	return &item, nil
}

// DeleteClaimEvent elimina un evento y su evidencia.
func (c *Client) DeleteClaimEvent(ctx context.Context, autoID, claimID, eventID int64) error {
	path := fmt.Sprintf("/api/autos/%d/claims/%d/events/%d", autoID, claimID, eventID)
	return c.doJSON(ctx, http.MethodDelete, path, nil, nil, sourceHeaders())
}

// ListClaimEventAttachments devuelve la evidencia de un evento.
func (c *Client) ListClaimEventAttachments(ctx context.Context, autoID, claimID, eventID int64) ([]ClaimEventAttachment, error) {
	var items []ClaimEventAttachment
	path := fmt.Sprintf("/api/autos/%d/claims/%d/events/%d/attachments", autoID, claimID, eventID)
	if err := c.doJSON(ctx, http.MethodGet, path, nil, &items, nil); err != nil {
		return nil, err
	}
	return items, nil
}

// AddClaimEventAttachment sube un archivo pequeño como evidencia.
func (c *Client) AddClaimEventAttachment(ctx context.Context, autoID, claimID, eventID int64, fileName string, data []byte) (*ClaimEventAttachment, error) {
	var item ClaimEventAttachment
	path := fmt.Sprintf("/api/autos/%d/claims/%d/events/%d/attachments", autoID, claimID, eventID)
	if err := c.postMultipart(ctx, path, fileName, data, &item); err != nil {
		return nil, err
	}
	return &item, nil
}

// DeleteClaimEventAttachment elimina la evidencia de un evento.
func (c *Client) DeleteClaimEventAttachment(ctx context.Context, autoID, claimID, eventID, attachmentID int64) error {
	path := fmt.Sprintf("/api/autos/%d/claims/%d/events/%d/attachments/%d", autoID, claimID, eventID, attachmentID)
	return c.doJSON(ctx, http.MethodDelete, path, nil, nil, sourceHeaders())
}

// CreateInspection registra una inspección mecánica.
func (c *Client) CreateInspection(ctx context.Context, autoID int64, req InspectionRequest) (*Inspection, error) {
	var inspection Inspection
	path := fmt.Sprintf("/api/autos/%d/inspections", autoID)
	if err := c.doJSON(ctx, "POST", path, req, &inspection, sourceHeaders()); err != nil {
		return nil, err
	}
	return &inspection, nil
}

// IgnoreInspection registra un año como inspección ignorada.
func (c *Client) IgnoreInspection(ctx context.Context, autoID int64, req InspectionIgnoreRequest) (*Inspection, error) {
	var inspection Inspection
	path := fmt.Sprintf("/api/autos/%d/inspections/ignored", autoID)
	if err := c.doJSON(ctx, "POST", path, req, &inspection, sourceHeaders()); err != nil {
		return nil, err
	}
	return &inspection, nil
}

// UpdateInspection actualiza una inspección existente.
func (c *Client) UpdateInspection(ctx context.Context, autoID, inspectionID int64, req InspectionRequest) (*Inspection, error) {
	var inspection Inspection
	path := fmt.Sprintf("/api/autos/%d/inspections/%d", autoID, inspectionID)
	if err := c.doJSON(ctx, http.MethodPut, path, req, &inspection, sourceHeaders()); err != nil {
		return nil, err
	}
	return &inspection, nil
}

// DeleteInspection elimina una inspección.
func (c *Client) DeleteInspection(ctx context.Context, autoID, inspectionID int64) error {
	path := fmt.Sprintf("/api/autos/%d/inspections/%d", autoID, inspectionID)
	return c.doJSON(ctx, http.MethodDelete, path, nil, nil, sourceHeaders())
}

// ListInspections devuelve las inspecciones y el cronograma de un auto.
func (c *Client) ListInspections(ctx context.Context, autoID int64) (*InspectionList, error) {
	var list InspectionList
	path := fmt.Sprintf("/api/autos/%d/inspections", autoID)
	if err := c.doJSON(ctx, "GET", path, nil, &list, nil); err != nil {
		return nil, err
	}
	return &list, nil
}

// ListInsurances devuelve los seguros asociados a un auto.
func (c *Client) ListInsurances(ctx context.Context, autoID int64) ([]InsuranceDetail, error) {
	var insurances []InsuranceDetail
	path := fmt.Sprintf("/api/autos/%d/services", autoID)
	if err := c.doJSON(ctx, "GET", path, nil, &insurances, nil); err != nil {
		return nil, err
	}
	return insurances, nil
}

// CreateInsurance asocia un servicio como seguro a un auto.
func (c *Client) CreateInsurance(ctx context.Context, autoID int64, req InsuranceRequest) (*Insurance, error) {
	var insurance Insurance
	path := fmt.Sprintf("/api/autos/%d/services", autoID)
	if err := c.doJSON(ctx, "POST", path, req, &insurance, sourceHeaders()); err != nil {
		return nil, err
	}
	return &insurance, nil
}

// AutoFuelLogRequest es el contrato de POST/PUT /api/autos/{id}/fuel-logs.
type AutoFuelLogRequest struct {
	FilledOn      string  `json:"filled_on,omitempty"`
	FuelType      string  `json:"fuel_type,omitempty"`
	Quantity      float64 `json:"quantity,omitempty"`
	Unit          string  `json:"unit,omitempty"`
	Amount        float64 `json:"amount,omitempty"`
	CurrencyID    int64   `json:"currency_id,omitempty"`
	InstitutionID int64   `json:"institution_id,omitempty"`
}

// AutoFuelLog es una carga de combustible (SPEC-175).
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

// ListFuelLogs devuelve las cargas de combustible de un auto.
func (c *Client) ListFuelLogs(ctx context.Context, autoID int64) ([]AutoFuelLog, error) {
	var items []AutoFuelLog
	path := fmt.Sprintf("/api/autos/%d/fuel-logs", autoID)
	if err := c.doJSON(ctx, http.MethodGet, path, nil, &items, nil); err != nil {
		return nil, err
	}
	return items, nil
}

// CreateFuelLog registra una carga de combustible.
func (c *Client) CreateFuelLog(ctx context.Context, autoID int64, req AutoFuelLogRequest) (*AutoFuelLog, error) {
	var item AutoFuelLog
	path := fmt.Sprintf("/api/autos/%d/fuel-logs", autoID)
	if err := c.doJSON(ctx, http.MethodPost, path, req, &item, sourceHeaders()); err != nil {
		return nil, err
	}
	return &item, nil
}

// UpdateFuelLog actualiza una carga de combustible.
func (c *Client) UpdateFuelLog(ctx context.Context, autoID, logID int64, req AutoFuelLogRequest) (*AutoFuelLog, error) {
	var item AutoFuelLog
	path := fmt.Sprintf("/api/autos/%d/fuel-logs/%d", autoID, logID)
	if err := c.doJSON(ctx, http.MethodPut, path, req, &item, sourceHeaders()); err != nil {
		return nil, err
	}
	return &item, nil
}

// DeleteFuelLog elimina una carga de combustible.
func (c *Client) DeleteFuelLog(ctx context.Context, autoID, logID int64) error {
	path := fmt.Sprintf("/api/autos/%d/fuel-logs/%d", autoID, logID)
	return c.doJSON(ctx, http.MethodDelete, path, nil, nil, sourceHeaders())
}

// AutoMileageLogRequest es el contrato de POST/PUT /api/autos/{id}/mileage-logs.
type AutoMileageLogRequest struct {
	Mileage    int64    `json:"mileage,omitempty"`
	RecordedAt string   `json:"recorded_at,omitempty"`
	FuelLevel  *float64 `json:"fuel_level,omitempty"`
	Note       *string  `json:"note,omitempty"`
}

// AutoMileageLog es un registro de kilometraje con nivel de combustible (SPEC-192).
type AutoMileageLog struct {
	ID          int64    `json:"id"`
	AutoID      int64    `json:"auto_id"`
	Mileage     int64    `json:"mileage"`
	RecordedAt  string   `json:"recorded_at"`
	FuelLevel   *float64 `json:"fuel_level"`
	FuelPercent *float64 `json:"fuel_percent"`
	Note        *string  `json:"note"`
	CreatedAt   string   `json:"created_at"`
	UpdatedAt   string   `json:"updated_at"`
}

// ListMileageLogs devuelve los registros de kilometraje de un auto.
func (c *Client) ListMileageLogs(ctx context.Context, autoID int64) ([]AutoMileageLog, error) {
	var items []AutoMileageLog
	path := fmt.Sprintf("/api/autos/%d/mileage-logs", autoID)
	if err := c.doJSON(ctx, http.MethodGet, path, nil, &items, nil); err != nil {
		return nil, err
	}
	return items, nil
}

// CreateMileageLog registra un kilometraje.
func (c *Client) CreateMileageLog(ctx context.Context, autoID int64, req AutoMileageLogRequest) (*AutoMileageLog, error) {
	var item AutoMileageLog
	path := fmt.Sprintf("/api/autos/%d/mileage-logs", autoID)
	if err := c.doJSON(ctx, http.MethodPost, path, req, &item, sourceHeaders()); err != nil {
		return nil, err
	}
	return &item, nil
}

// UpdateMileageLog actualiza un registro de kilometraje.
func (c *Client) UpdateMileageLog(ctx context.Context, autoID, logID int64, req AutoMileageLogRequest) (*AutoMileageLog, error) {
	var item AutoMileageLog
	path := fmt.Sprintf("/api/autos/%d/mileage-logs/%d", autoID, logID)
	if err := c.doJSON(ctx, http.MethodPut, path, req, &item, sourceHeaders()); err != nil {
		return nil, err
	}
	return &item, nil
}

// DeleteMileageLog elimina un registro de kilometraje.
func (c *Client) DeleteMileageLog(ctx context.Context, autoID, logID int64) error {
	path := fmt.Sprintf("/api/autos/%d/mileage-logs/%d", autoID, logID)
	return c.doJSON(ctx, http.MethodDelete, path, nil, nil, sourceHeaders())
}

// ListAutoRentals devuelve los alquileres de un auto.
func (c *Client) ListAutoRentals(ctx context.Context, autoID int64) ([]AutoRental, error) {
	var items []AutoRental
	path := fmt.Sprintf("/api/autos/%d/rentals", autoID)
	if err := c.doJSON(ctx, http.MethodGet, path, nil, &items, nil); err != nil {
		return nil, err
	}
	return items, nil
}

// CreateAutoRental crea un alquiler diario.
func (c *Client) CreateAutoRental(ctx context.Context, autoID int64, req AutoRentalRequest) (*AutoRental, error) {
	var item AutoRental
	path := fmt.Sprintf("/api/autos/%d/rentals", autoID)
	if err := c.doJSON(ctx, http.MethodPost, path, req, &item, sourceHeaders()); err != nil {
		return nil, err
	}
	return &item, nil
}

// UpdateAutoRental actualiza un alquiler existente.
func (c *Client) UpdateAutoRental(ctx context.Context, autoID, rentalID int64, req AutoRentalRequest) (*AutoRental, error) {
	var item AutoRental
	path := fmt.Sprintf("/api/autos/%d/rentals/%d", autoID, rentalID)
	if err := c.doJSON(ctx, http.MethodPut, path, req, &item, sourceHeaders()); err != nil {
		return nil, err
	}
	return &item, nil
}

// DeleteAutoRental elimina un alquiler.
func (c *Client) DeleteAutoRental(ctx context.Context, autoID, rentalID int64) error {
	path := fmt.Sprintf("/api/autos/%d/rentals/%d", autoID, rentalID)
	return c.doJSON(ctx, http.MethodDelete, path, nil, nil, sourceHeaders())
}

// GetAutoFinanceSummary devuelve el resumen mensual de ingresos y gastos.
func (c *Client) GetAutoFinanceSummary(ctx context.Context, year, month int) (*AutoFinanceSummary, error) {
	var summary AutoFinanceSummary
	path := fmt.Sprintf("/api/autos/finance/summary?year=%d&month=%d", year, month)
	if err := c.doJSON(ctx, http.MethodGet, path, nil, &summary, nil); err != nil {
		return nil, err
	}
	return &summary, nil
}

func sourceHeaders() map[string]string {
	return map[string]string{sourceHeader: sourceMCP}
}
