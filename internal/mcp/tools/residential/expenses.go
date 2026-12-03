package residential

import (
	"context"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/paulomcnally/p40la-ihost/internal/mcp/api"
	"github.com/paulomcnally/p40la-ihost/internal/mcp/tools/toolkit"
)

var expenseKinds = map[string]bool{
	"maintenance": true,
	"security":    true,
	"cleaning":    true,
	"fee":         true,
	"other":       true,
}

type expenseListInput struct {
	ResidentialID *int64 `json:"residential_id,omitempty" jsonschema:"ID del residencial; usá residential_id o residential"`
	Residential   string `json:"residential,omitempty" jsonschema:"Nombre del residencial; usá residential_id o residential"`
	HomeID        *int64 `json:"home_id,omitempty" jsonschema:"ID de la casa que asume el gasto (opcional)"`
	Year          int    `json:"year,omitempty" jsonschema:"Año YYYY (opcional)"`
	Kind          string `json:"kind,omitempty" jsonschema:"Tipo: maintenance, security, cleaning, fee u other"`
	Paid          *bool  `json:"paid,omitempty" jsonschema:"Filtra pagados (true) o pendientes (false)"`
}

type expenseGetInput struct {
	ExpenseID int64 `json:"expense_id" jsonschema:"ID del gasto común (obligatorio)"`
}

type expenseCreateInput struct {
	ResidentialID *int64  `json:"residential_id,omitempty" jsonschema:"ID del residencial; usá residential_id o residential"`
	Residential   string  `json:"residential,omitempty" jsonschema:"Nombre del residencial; usá residential_id o residential"`
	HomeID        *int64  `json:"home_id,omitempty" jsonschema:"ID de la casa que asume el gasto; omitido = general del residencial"`
	Concept       string  `json:"concept" jsonschema:"Concepto del gasto (obligatorio)"`
	Kind          string  `json:"kind,omitempty" jsonschema:"Tipo: maintenance, security, cleaning, fee u other (default other)"`
	Amount        float64 `json:"amount" jsonschema:"Monto mayor que cero (obligatorio)"`
	CurrencyID    int64   `json:"currency_id" jsonschema:"ID de la moneda (obligatorio)"`
	ExpenseDate   string  `json:"expense_date" jsonschema:"Fecha YYYY-MM-DD (obligatoria)"`
	Paid          *bool   `json:"paid,omitempty" jsonschema:"Si ya está pagado; por defecto false"`
	Notes         *string `json:"notes,omitempty" jsonschema:"Notas (opcional)"`
	DryRun        *bool   `json:"dry_run,omitempty" jsonschema:"Si es true solo previsualiza; por defecto true"`
}

type expenseUpdateInput struct {
	ExpenseID   int64    `json:"expense_id" jsonschema:"ID del gasto común (obligatorio)"`
	HomeID      *int64   `json:"home_id,omitempty" jsonschema:"Casa que asume el gasto; si se omite se conserva"`
	ClearHome   bool     `json:"clear_home,omitempty" jsonschema:"Si es true desasigna la casa (gasto general)"`
	Concept     *string  `json:"concept,omitempty" jsonschema:"Concepto nuevo"`
	Kind        *string  `json:"kind,omitempty" jsonschema:"Tipo nuevo"`
	Amount      *float64 `json:"amount,omitempty" jsonschema:"Monto nuevo mayor que cero"`
	CurrencyID  *int64   `json:"currency_id,omitempty" jsonschema:"Moneda nueva"`
	ExpenseDate *string  `json:"expense_date,omitempty" jsonschema:"Fecha nueva YYYY-MM-DD"`
	Paid        *bool    `json:"paid,omitempty" jsonschema:"Marcar pagado (fija paid_at) o pendiente (lo limpia)"`
	Notes       *string  `json:"notes,omitempty" jsonschema:"Notas nuevas"`
	DryRun      *bool    `json:"dry_run,omitempty" jsonschema:"Si es true solo previsualiza; por defecto true"`
}

type expenseDeleteInput struct {
	ExpenseID int64 `json:"expense_id" jsonschema:"ID del gasto común (obligatorio)"`
	DryRun    *bool `json:"dry_run,omitempty" jsonschema:"Si es true solo previsualiza; por defecto true"`
}

func (t *Toolset) registerExpenses(server *mcp.Server) {
	destructive := true
	openWorld := false

	mcp.AddTool(server, &mcp.Tool{
		Name: "residential_expenses_create",
		Description: "Crea un gasto común de un solo pago. Requiere un residencial (residential_id o residential), " +
			"concept, amount, currency_id y expense_date; kind, home_id, paid y notes son opcionales. " +
			"Sin home_id el gasto es general del residencial y no se imputa a una casa. " +
			"dry_run viene activado por defecto; para escribir se requiere P40LA_MCP_ALLOW_WRITES=true.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: &destructive, OpenWorldHint: &openWorld},
	}, t.expensesCreate)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "residential_expenses_get",
		Description: "Devuelve un gasto común por expense_id. Solo lectura.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: &openWorld},
	}, t.expensesGet)

	mcp.AddTool(server, &mcp.Tool{
		Name: "residential_expenses_list",
		Description: "Lista gastos comunes y sus totales pagados/pendientes por moneda. " +
			"Filtros opcionales: residential_id o residential, home_id, year, kind y paid. Solo lectura.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: &openWorld},
	}, t.expensesList)

	mcp.AddTool(server, &mcp.Tool{
		Name: "residential_expenses_update",
		Description: "Edita un gasto común. Requiere expense_id; los campos omitidos conservan su valor. " +
			"home_id reasigna la casa, clear_home=true la desasigna y paid fija o limpia paid_at. " +
			"dry_run viene activado por defecto; para escribir se requiere P40LA_MCP_ALLOW_WRITES=true.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: &destructive, IdempotentHint: true, OpenWorldHint: &openWorld},
	}, t.expensesUpdate)

	mcp.AddTool(server, &mcp.Tool{
		Name: "residential_expenses_delete",
		Description: "Elimina lógicamente un gasto común. Requiere expense_id. dry_run viene activado por " +
			"defecto; con false exige P40LA_MCP_ALLOW_WRITES.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: &destructive, OpenWorldHint: &openWorld},
	}, t.expensesDelete)
}

func (t *Toolset) expensesList(ctx context.Context, _ *mcp.CallToolRequest, in expenseListInput) (*mcp.CallToolResult, any, error) {
	filter := api.ResidentialExpenseFilter{
		HomeID: in.HomeID,
		Year:   in.Year,
		Kind:   strings.ToLower(strings.TrimSpace(in.Kind)),
		Paid:   in.Paid,
	}
	if in.ResidentialID != nil || strings.TrimSpace(in.Residential) != "" {
		item, err := t.resolveResidential(ctx, in.ResidentialID, in.Residential)
		if err != nil {
			return residentialError(err)
		}
		filter.ResidentialID = &item.ID
	}
	if filter.Kind != "" && !expenseKinds[filter.Kind] {
		return toolkit.ToolError("invalid_request", "kind debe ser maintenance, security, cleaning, fee u other", "")
	}
	result, err := t.client.ListResidentialExpenses(ctx, filter)
	if err != nil {
		return toolkit.APIError(err)
	}
	return toolkit.JSONResult(result)
}

func (t *Toolset) expensesGet(ctx context.Context, _ *mcp.CallToolRequest, in expenseGetInput) (*mcp.CallToolResult, any, error) {
	if in.ExpenseID <= 0 {
		return toolkit.ToolError("invalid_request", "expense_id debe ser mayor que cero", "")
	}
	item, err := t.client.GetResidentialExpense(ctx, in.ExpenseID)
	if err != nil {
		return toolkit.APIError(err)
	}
	return toolkit.JSONResult(item)
}

func (t *Toolset) expensesCreate(ctx context.Context, _ *mcp.CallToolRequest, in expenseCreateInput) (*mcp.CallToolResult, any, error) {
	dryRun, result, output := t.writeMode(in.DryRun)
	if result != nil {
		return result, output, nil
	}
	residential, err := t.resolveResidential(ctx, in.ResidentialID, in.Residential)
	if err != nil {
		return residentialError(err)
	}
	concept := strings.TrimSpace(in.Concept)
	if concept == "" {
		return toolkit.ToolError("invalid_request", "concept es obligatorio", "")
	}
	kind := strings.ToLower(strings.TrimSpace(in.Kind))
	if kind == "" {
		kind = "other"
	}
	if !expenseKinds[kind] {
		return toolkit.ToolError("invalid_request", "kind debe ser maintenance, security, cleaning, fee u other", "")
	}
	if in.Amount <= 0 {
		return toolkit.ToolError("invalid_request", "amount debe ser mayor que cero", "")
	}
	if in.CurrencyID <= 0 {
		return toolkit.ToolError("invalid_request", "currency_id es obligatorio", "")
	}
	date := strings.TrimSpace(in.ExpenseDate)
	if !validDate(date) {
		return toolkit.ToolError("invalid_request", "expense_date debe ser YYYY-MM-DD", "")
	}
	req := api.ResidentialExpenseRequest{
		ResidentialID: &residential.ID,
		Concept:       &concept,
		Kind:          &kind,
		Amount:        &in.Amount,
		CurrencyID:    &in.CurrencyID,
		ExpenseDate:   &date,
		Paid:          in.Paid,
		Notes:         in.Notes,
	}
	homeID := normalizeHomeID(in.HomeID)
	req.HomeID = homeID
	if dryRun {
		return toolkit.JSONResult(map[string]any{
			"status":      "planned",
			"dry_run":     true,
			"residential": residential,
			"planned":     req,
		})
	}
	created, err := t.client.CreateResidentialExpense(ctx, req)
	if err != nil {
		return toolkit.APIError(err)
	}
	return toolkit.JSONResult(map[string]any{"status": "created", "dry_run": false, "expense": created})
}

func (t *Toolset) expensesUpdate(ctx context.Context, _ *mcp.CallToolRequest, in expenseUpdateInput) (*mcp.CallToolResult, any, error) {
	dryRun, result, output := t.writeMode(in.DryRun)
	if result != nil {
		return result, output, nil
	}
	if in.ExpenseID <= 0 {
		return toolkit.ToolError("invalid_request", "expense_id debe ser mayor que cero", "")
	}
	current, err := t.client.GetResidentialExpense(ctx, in.ExpenseID)
	if err != nil {
		return toolkit.APIError(err)
	}
	if in.Kind != nil {
		kind := strings.ToLower(strings.TrimSpace(*in.Kind))
		if !expenseKinds[kind] {
			return toolkit.ToolError("invalid_request", "kind debe ser maintenance, security, cleaning, fee u other", "")
		}
		in.Kind = &kind
	}
	if in.Amount != nil && *in.Amount <= 0 {
		return toolkit.ToolError("invalid_request", "amount debe ser mayor que cero", "")
	}
	if in.ExpenseDate != nil && !validDate(strings.TrimSpace(*in.ExpenseDate)) {
		return toolkit.ToolError("invalid_request", "expense_date debe ser YYYY-MM-DD", "")
	}
	req := api.ResidentialExpenseRequest{
		HomeID:      normalizeHomeID(in.HomeID),
		ClearHome:   in.ClearHome,
		Concept:     in.Concept,
		Kind:        in.Kind,
		Amount:      in.Amount,
		CurrencyID:  in.CurrencyID,
		ExpenseDate: in.ExpenseDate,
		Paid:        in.Paid,
		Notes:       in.Notes,
	}
	if dryRun {
		return toolkit.JSONResult(map[string]any{
			"status":  "planned",
			"dry_run": true,
			"current": current,
			"planned": req,
		})
	}
	updated, err := t.client.UpdateResidentialExpense(ctx, in.ExpenseID, req)
	if err != nil {
		return toolkit.APIError(err)
	}
	return toolkit.JSONResult(map[string]any{"status": "updated", "dry_run": false, "expense": updated})
}

func (t *Toolset) expensesDelete(ctx context.Context, _ *mcp.CallToolRequest, in expenseDeleteInput) (*mcp.CallToolResult, any, error) {
	dryRun, result, output := t.writeMode(in.DryRun)
	if result != nil {
		return result, output, nil
	}
	if in.ExpenseID <= 0 {
		return toolkit.ToolError("invalid_request", "expense_id debe ser mayor que cero", "")
	}
	current, err := t.client.GetResidentialExpense(ctx, in.ExpenseID)
	if err != nil {
		return toolkit.APIError(err)
	}
	if dryRun {
		return toolkit.JSONResult(map[string]any{
			"status":  "planned",
			"dry_run": true,
			"expense": current,
			"hint":    "Repetí con dry_run=false para eliminar.",
		})
	}
	if err := t.client.DeleteResidentialExpense(ctx, in.ExpenseID); err != nil {
		return toolkit.APIError(err)
	}
	return toolkit.JSONResult(map[string]any{
		"status":     "deleted",
		"dry_run":    false,
		"expense_id": in.ExpenseID,
	})
}

func normalizeHomeID(value *int64) *int64 {
	if value == nil || *value <= 0 {
		return nil
	}
	return value
}

func validDate(value string) bool {
	if value == "" {
		return false
	}
	parsed, err := time.Parse("2006-01-02", value)
	return err == nil && parsed.Format("2006-01-02") == value
}
