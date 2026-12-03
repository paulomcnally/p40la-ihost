package pension

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/paulomcnally/p40la-ihost/internal/mcp/tools/toolkit"
)

// registerFinance monta la tool de solo lectura del resumen financiero por
// rango (SPEC-182).
func (t *Toolset) registerFinance(server *mcp.Server, openWorld bool) {
	mcp.AddTool(server, &mcp.Tool{
		Name: "pension_finance_summary",
		Description: "Resume las finanzas de pensión en un rango de meses: totales por moneda, " +
			"desglose por categoría, por hijo, por estado y serie mensual. Es de solo lectura y no " +
			"modifica datos. Usala para consultar varios meses o comparar categorías; para un único " +
			"mes con salarios y cierre usá pension_month_summary.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: &openWorld},
	}, t.financeSummary)
}

type financeSummaryInput struct {
	From          *string `json:"from,omitempty" jsonschema:"Desde YYYY-MM (default: 11 meses antes del actual)"`
	To            *string `json:"to,omitempty" jsonschema:"Hasta YYYY-MM (default: mes actual)"`
	ChildID       *int64  `json:"child_id,omitempty" jsonschema:"Filtra por hijo (opcional, mayor que cero)"`
	CategoryID    *int64  `json:"category_id,omitempty" jsonschema:"Filtra por categoría de pensión (opcional, mayor que cero)"`
	Status        *string `json:"status,omitempty" jsonschema:"Filtra por estado: pending, paid o rejected (vacío = todos)"`
	IncludeSeries *bool   `json:"include_series,omitempty" jsonschema:"Si es false omite la serie mensual (default true)"`
}

func (t *Toolset) financeSummary(ctx context.Context, _ *mcp.CallToolRequest, input financeSummaryInput) (*mcp.CallToolResult, any, error) {
	query := url.Values{}

	if input.From != nil || input.To != nil {
		if input.From == nil || input.To == nil {
			return toolkit.ToolError("invalid_range", "from y to deben enviarse juntos",
				"Mandá ambos en formato YYYY-MM o ninguno para usar los últimos 12 meses.")
		}
		if _, _, err := toolkit.Period(*input.From); err != nil {
			return toolkit.ToolError("invalid_range", "from inválido",
				"Usá el formato YYYY-MM, por ejemplo 2026-01.")
		}
		if _, _, err := toolkit.Period(*input.To); err != nil {
			return toolkit.ToolError("invalid_range", "to inválido",
				"Usá el formato YYYY-MM, por ejemplo 2026-12.")
		}
		query.Set("from", strings.TrimSpace(*input.From))
		query.Set("to", strings.TrimSpace(*input.To))
	}

	if input.ChildID != nil {
		if *input.ChildID <= 0 {
			return toolkit.ToolError("invalid_filter", "child_id debe ser mayor que cero",
				"Obtené child_id con pension_catalogs_list.")
		}
		query.Set("child_id", strconv.FormatInt(*input.ChildID, 10))
	}
	if input.CategoryID != nil {
		if *input.CategoryID <= 0 {
			return toolkit.ToolError("invalid_filter", "category_id debe ser mayor que cero",
				"Obtené pension_category_id con pension_catalogs_list.")
		}
		query.Set("category_id", strconv.FormatInt(*input.CategoryID, 10))
	}
	if input.Status != nil {
		status := strings.ToLower(strings.TrimSpace(*input.Status))
		if status != "" && status != "pending" && status != "paid" && status != "rejected" {
			return toolkit.ToolError("invalid_filter", fmt.Sprintf("status inválido: %q", *input.Status),
				"Usá pending, paid o rejected, o omití el campo para todos.")
		}
		if status != "" {
			query.Set("status", status)
		}
	}
	if input.IncludeSeries != nil {
		query.Set("include_series", strconv.FormatBool(*input.IncludeSeries))
	}

	var output map[string]any
	if err := t.client.ReadJSON(ctx, toolkit.WithQuery("/api/pension/finance/summary", query), &output); err != nil {
		return toolkit.APIError(err)
	}
	return toolkit.JSONResult(output)
}
