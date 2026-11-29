package autos

import (
	"context"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/paulomcnally/p40la-ihost/internal/mcp/api"
)

// AutoRentalsListInput es la entrada de auto_rentals_list.
type AutoRentalsListInput struct {
	AutoID int64 `json:"auto_id" jsonschema:"ID del auto (obligatorio)"`
}

// AutoRentalsCreateInput es la entrada de auto_rentals_create.
type AutoRentalsCreateInput struct {
	AutoID      int64   `json:"auto_id" jsonschema:"ID del auto (obligatorio)"`
	StartDate   string  `json:"start_date" jsonschema:"Fecha de inicio YYYY-MM-DD (obligatorio)"`
	EndDate     string  `json:"end_date" jsonschema:"Fecha de fin YYYY-MM-DD, inclusiva (obligatorio)"`
	DailyAmount float64 `json:"daily_amount" jsonschema:"Monto por día (obligatorio)"`
	CurrencyID  int64   `json:"currency_id" jsonschema:"ID de la moneda (obligatorio)"`
	Status      string  `json:"status,omitempty" jsonschema:"pending (default) o paid"`
	Tenant      string  `json:"tenant,omitempty" jsonschema:"Nombre del inquilino (opcional)"`
	Notes       string  `json:"notes,omitempty" jsonschema:"Notas (opcional)"`
	DryRun      *bool   `json:"dry_run,omitempty" jsonschema:"Si es true solo previsualiza; por defecto true"`
}

// AutoRentalsUpdateInput es la entrada de auto_rentals_update.
type AutoRentalsUpdateInput struct {
	AutoID      int64    `json:"auto_id" jsonschema:"ID del auto (obligatorio)"`
	RentalID    int64    `json:"rental_id" jsonschema:"ID del alquiler (obligatorio)"`
	StartDate   *string  `json:"start_date,omitempty" jsonschema:"Fecha de inicio YYYY-MM-DD"`
	EndDate     *string  `json:"end_date,omitempty" jsonschema:"Fecha de fin YYYY-MM-DD, inclusiva"`
	DailyAmount *float64 `json:"daily_amount,omitempty" jsonschema:"Monto por día"`
	CurrencyID  *int64   `json:"currency_id,omitempty" jsonschema:"ID de la moneda"`
	Status      *string  `json:"status,omitempty" jsonschema:"pending o paid"`
	Tenant      *string  `json:"tenant,omitempty" jsonschema:"Nombre del inquilino"`
	Notes       *string  `json:"notes,omitempty" jsonschema:"Notas"`
	DryRun      *bool    `json:"dry_run,omitempty" jsonschema:"Si es true solo previsualiza; por defecto true"`
}

// AutoRentalsDeleteInput es la entrada de auto_rentals_delete.
type AutoRentalsDeleteInput struct {
	AutoID   int64 `json:"auto_id" jsonschema:"ID del auto (obligatorio)"`
	RentalID int64 `json:"rental_id" jsonschema:"ID del alquiler (obligatorio)"`
	DryRun   *bool `json:"dry_run,omitempty" jsonschema:"Si es true solo previsualiza; por defecto true"`
}

// AutoFinanceSummaryInput es la entrada de autos_finance_summary.
type AutoFinanceSummaryInput struct {
	Year  *int `json:"year,omitempty" jsonschema:"Año (default: actual)"`
	Month *int `json:"month,omitempty" jsonschema:"Mes 1..12 (default: actual)"`
}

type rentalsAPI interface {
	ListAutoRentals(ctx context.Context, autoID int64) ([]api.AutoRental, error)
	CreateAutoRental(ctx context.Context, autoID int64, req api.AutoRentalRequest) (*api.AutoRental, error)
	UpdateAutoRental(ctx context.Context, autoID, rentalID int64, req api.AutoRentalRequest) (*api.AutoRental, error)
	DeleteAutoRental(ctx context.Context, autoID, rentalID int64) error
	GetAutoFinanceSummary(ctx context.Context, year, month int) (*api.AutoFinanceSummary, error)
}

func (t *Toolset) rentalsClient() (rentalsAPI, *mcp.CallToolResult, any) {
	client, ok := t.client.(rentalsAPI)
	if !ok {
		result, output, _ := toolError("unsupported", "El cliente MCP no soporta alquileres de autos.", "")
		return nil, result, output
	}
	return client, nil, nil
}

func (t *Toolset) autoRentalsList(ctx context.Context, _ *mcp.CallToolRequest, in AutoRentalsListInput) (*mcp.CallToolResult, any, error) {
	if in.AutoID <= 0 {
		return toolError("invalid_request", "auto_id debe ser mayor que cero", "")
	}
	client, result, output := t.rentalsClient()
	if client == nil {
		return result, output, nil
	}
	items, err := client.ListAutoRentals(ctx, in.AutoID)
	if err != nil {
		return apiError(err)
	}
	return jsonResult(map[string]any{
		"auto_id": in.AutoID,
		"count":   len(items),
		"items":   items,
	})
}

func (t *Toolset) autoRentalsCreate(ctx context.Context, _ *mcp.CallToolRequest, in AutoRentalsCreateInput) (*mcp.CallToolResult, any, error) {
	if in.AutoID <= 0 {
		return toolError("invalid_request", "auto_id debe ser mayor que cero", "")
	}
	if err := validateRentalRange(in.StartDate, in.EndDate); err != nil {
		return toolError("invalid_date", err.Error(), "Usá YYYY-MM-DD y end_date >= start_date.")
	}
	if in.DailyAmount < 0 {
		return toolError("invalid_value", "daily_amount no puede ser negativo", "")
	}
	if in.CurrencyID <= 0 {
		return toolError("invalid_request", "currency_id debe ser mayor que cero", "")
	}
	status := strings.ToLower(strings.TrimSpace(in.Status))
	if status == "" {
		status = "pending"
	}
	if status != "pending" && status != "paid" {
		return toolError("invalid_value", "status debe ser pending o paid", "Valores válidos: pending, paid.")
	}

	client, result, output := t.rentalsClient()
	if client == nil {
		return result, output, nil
	}
	dryRun, disabled, output := t.writeMode(in.DryRun)
	if disabled != nil {
		return disabled, output, nil
	}
	req := api.AutoRentalRequest{
		StartDate:   in.StartDate,
		EndDate:     in.EndDate,
		DailyAmount: in.DailyAmount,
		CurrencyID:  in.CurrencyID,
		Status:      status,
		Tenant:      strings.TrimSpace(in.Tenant),
		Notes:       strings.TrimSpace(in.Notes),
	}
	if dryRun {
		return jsonResult(map[string]any{
			"status":  "planned",
			"dry_run": true,
			"rental":  req,
		})
	}
	created, err := client.CreateAutoRental(ctx, in.AutoID, req)
	if err != nil {
		return apiError(err)
	}
	return jsonResult(map[string]any{
		"status":  "created",
		"dry_run": false,
		"rental":  created,
	})
}

func (t *Toolset) autoRentalsUpdate(ctx context.Context, _ *mcp.CallToolRequest, in AutoRentalsUpdateInput) (*mcp.CallToolResult, any, error) {
	if in.AutoID <= 0 || in.RentalID <= 0 {
		return toolError("invalid_request", "auto_id y rental_id deben ser mayores que cero", "")
	}
	dryRun, disabled, output := t.writeMode(in.DryRun)
	if disabled != nil {
		return disabled, output, nil
	}
	client, result, output := t.rentalsClient()
	if client == nil {
		return result, output, nil
	}
	items, err := client.ListAutoRentals(ctx, in.AutoID)
	if err != nil {
		return apiError(err)
	}
	var current *api.AutoRental
	for i := range items {
		if items[i].ID == in.RentalID {
			current = &items[i]
			break
		}
	}
	if current == nil {
		return toolError("not_found", "El alquiler no existe para ese auto.", "")
	}

	req := api.AutoRentalRequest{
		StartDate:   current.StartDate,
		EndDate:     current.EndDate,
		DailyAmount: current.DailyAmount,
		CurrencyID:  current.CurrencyID,
		Status:      current.Status,
		Tenant:      current.Tenant,
		Notes:       current.Notes,
	}
	if in.StartDate != nil {
		req.StartDate = strings.TrimSpace(*in.StartDate)
	}
	if in.EndDate != nil {
		req.EndDate = strings.TrimSpace(*in.EndDate)
	}
	if err := validateRentalRange(req.StartDate, req.EndDate); err != nil {
		return toolError("invalid_date", err.Error(), "Usá YYYY-MM-DD y end_date >= start_date.")
	}
	if in.DailyAmount != nil {
		if *in.DailyAmount < 0 {
			return toolError("invalid_value", "daily_amount no puede ser negativo", "")
		}
		req.DailyAmount = *in.DailyAmount
	}
	if in.CurrencyID != nil {
		if *in.CurrencyID <= 0 {
			return toolError("invalid_request", "currency_id debe ser mayor que cero", "")
		}
		req.CurrencyID = *in.CurrencyID
	}
	if in.Status != nil {
		status := strings.ToLower(strings.TrimSpace(*in.Status))
		if status != "pending" && status != "paid" {
			return toolError("invalid_value", "status debe ser pending o paid", "Valores válidos: pending, paid.")
		}
		req.Status = status
	}
	if in.Tenant != nil {
		req.Tenant = strings.TrimSpace(*in.Tenant)
	}
	if in.Notes != nil {
		req.Notes = strings.TrimSpace(*in.Notes)
	}

	if dryRun {
		return jsonResult(map[string]any{
			"status":  "planned",
			"dry_run": true,
			"rental":  req,
		})
	}
	updated, err := client.UpdateAutoRental(ctx, in.AutoID, in.RentalID, req)
	if err != nil {
		return apiError(err)
	}
	return jsonResult(map[string]any{
		"status":  "updated",
		"dry_run": false,
		"rental":  updated,
	})
}

func (t *Toolset) autoRentalsDelete(ctx context.Context, _ *mcp.CallToolRequest, in AutoRentalsDeleteInput) (*mcp.CallToolResult, any, error) {
	if in.AutoID <= 0 || in.RentalID <= 0 {
		return toolError("invalid_request", "auto_id y rental_id deben ser mayores que cero", "")
	}
	dryRun, disabled, output := t.writeMode(in.DryRun)
	if disabled != nil {
		return disabled, output, nil
	}
	client, result, output := t.rentalsClient()
	if client == nil {
		return result, output, nil
	}
	items, err := client.ListAutoRentals(ctx, in.AutoID)
	if err != nil {
		return apiError(err)
	}
	var current *api.AutoRental
	for i := range items {
		if items[i].ID == in.RentalID {
			current = &items[i]
			break
		}
	}
	if current == nil {
		return toolError("not_found", "El alquiler no existe para ese auto.", "")
	}
	if dryRun {
		return jsonResult(map[string]any{
			"status":  "planned",
			"dry_run": true,
			"rental":  current,
		})
	}
	if err := client.DeleteAutoRental(ctx, in.AutoID, in.RentalID); err != nil {
		return apiError(err)
	}
	return jsonResult(map[string]any{
		"status":    "deleted",
		"dry_run":   false,
		"rental_id": in.RentalID,
	})
}

func (t *Toolset) autosFinanceSummary(ctx context.Context, _ *mcp.CallToolRequest, in AutoFinanceSummaryInput) (*mcp.CallToolResult, any, error) {
	now := t.now().In(t.cfg.Location)
	year, month := now.Year(), int(now.Month())
	if in.Year != nil {
		year = *in.Year
	}
	if in.Month != nil {
		month = *in.Month
	}
	if year < 2000 || year > 2100 || month < 1 || month > 12 {
		return toolError("invalid_period", "year debe estar entre 2000 y 2100 y month entre 1 y 12", "")
	}
	client, result, output := t.rentalsClient()
	if client == nil {
		return result, output, nil
	}
	summary, err := client.GetAutoFinanceSummary(ctx, year, month)
	if err != nil {
		return apiError(err)
	}
	return jsonResult(summary)
}

func validateRentalRange(start, end string) error {
	startDate, err := time.Parse("2006-01-02", strings.TrimSpace(start))
	if err != nil {
		return err
	}
	endDate, err := time.Parse("2006-01-02", strings.TrimSpace(end))
	if err != nil {
		return err
	}
	if endDate.Before(startDate) {
		return &dateRangeError{}
	}
	return nil
}

type dateRangeError struct{}

func (e *dateRangeError) Error() string { return "end_date no puede ser anterior a start_date" }
