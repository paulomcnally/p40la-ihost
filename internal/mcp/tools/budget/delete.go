package budget

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/paulomcnally/p40la-ihost/internal/mcp/tools/toolkit"
)

// deleteInput es la entrada de budget_transactions_delete (SPEC-176).
type deleteInput struct {
	ID      *int64 `json:"id" jsonschema:"ID de la transacción a eliminar (obligatorio)"`
	Confirm *bool  `json:"confirm,omitempty" jsonschema:"Debe ser true para confirmar el borrado lógico"`
	DryRun  *bool  `json:"dry_run,omitempty" jsonschema:"Si es true solo previsualiza; por defecto true"`
}

func (t *Toolset) registerDelete(server *mcp.Server) {
	destructive := true
	notIdempotent := false
	openWorld := false
	mcp.AddTool(server, &mcp.Tool{
		Name: "budget_transactions_delete",
		Description: "Elimina lógicamente una transacción del presupuesto. Exige confirm=true, previsualiza con " +
			"dry_run=true (por defecto) y, con dry_run=false y la compuerta activa, hace el borrado lógico: la fila " +
			"deja de aparecer en los listados y en los cálculos, pero se conserva en la base de datos. " +
			"Es destructiva; usala solo para deshacer un registro erróneo.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: &destructive, IdempotentHint: notIdempotent, OpenWorldHint: &openWorld},
	}, t.transactionsDelete)
}

func (t *Toolset) transactionsDelete(ctx context.Context, _ *mcp.CallToolRequest, input deleteInput) (*mcp.CallToolResult, any, error) {
	if input.ID == nil || *input.ID <= 0 {
		return toolkit.ToolError("invalid_request", "id debe ser mayor que cero",
			"Obtené el id con budget_transactions_list.")
	}
	dryRun, disabled, output := t.writeMode(input.DryRun)
	if disabled != nil {
		return disabled, output, nil
	}
	if input.Confirm == nil || !*input.Confirm {
		return toolkit.ToolError("confirm_required",
			"para eliminar una transacción hay que enviar confirm=true",
			"Mostrá la transacción al usuario y repetí con confirm=true y dry_run=false.")
	}

	transaction, err := t.client.GetTransaction(ctx, *input.ID)
	if err != nil {
		return transactionAPIError(err)
	}
	if transaction == nil {
		return toolkit.ToolError("transaction_not_found",
			"la transacción no existe o ya fue eliminada",
			"Verificá el id con budget_transactions_list.")
	}

	if dryRun {
		return toolkit.JSONResult(map[string]any{
			"status":      "planned",
			"dry_run":     true,
			"transaction": transaction,
			"hint":        "Repetí con confirm=true y dry_run=false para eliminar lógicamente la transacción.",
		})
	}

	if err := t.client.DeleteTransaction(ctx, transaction.ID); err != nil {
		return transactionAPIError(err)
	}
	return toolkit.JSONResult(map[string]any{
		"status":         "deleted",
		"dry_run":        false,
		"transaction_id": transaction.ID,
	})
}
