package budget

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/paulomcnally/p40la-ihost/internal/mcp/tools/toolkit"
)

// getInput es la entrada de budget_transactions_get (SPEC-176).
type getInput struct {
	ID *int64 `json:"id" jsonschema:"ID de la transacción del presupuesto (obligatorio)"`
}

func (t *Toolset) registerGet(server *mcp.Server) {
	openWorld := false
	readOnly := &mcp.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: &openWorld}

	mcp.AddTool(server, &mcp.Tool{
		Name: "budget_transactions_get",
		Description: "Devuelve una transacción activa del presupuesto por su id, con cuenta, categoría, " +
			"moneda, fecha, payee, memo, document_ref, montos y estado de conciliación. " +
			"Sirve para leer un gasto puntual sin conocer su mes. Solo lectura.",
		Annotations: readOnly,
	}, t.transactionsGet)
}

func (t *Toolset) transactionsGet(ctx context.Context, _ *mcp.CallToolRequest, input getInput) (*mcp.CallToolResult, any, error) {
	if input.ID == nil || *input.ID <= 0 {
		return toolkit.ToolError("invalid_request", "id debe ser mayor que cero",
			"Obtené el id con budget_transactions_list o budget_transactions_create.")
	}
	transaction, err := t.client.GetTransaction(ctx, *input.ID)
	if err != nil {
		return transactionAPIError(err)
	}
	if transaction == nil {
		return toolkit.ToolError("transaction_not_found",
			"la transacción no existe o fue eliminada",
			"Verificá el id con budget_transactions_list.")
	}
	return toolkit.JSONResult(transaction)
}
