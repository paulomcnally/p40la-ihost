package budget

import (
	"errors"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/paulomcnally/p40la-ihost/internal/mcp/api"
	"github.com/paulomcnally/p40la-ihost/internal/mcp/tools/toolkit"
)

// transactionAPIError traduce los errores de /api/budget/transactions a
// códigos accionables de las tools (SPEC-176).
func transactionAPIError(err error) (*mcp.CallToolResult, any, error) {
	var apiErr *api.APIError
	if errors.As(err, &apiErr) {
		switch apiErr.Code {
		case "not_found":
			return toolkit.ToolError("transaction_not_found", apiErr.Message,
				"Verificá el id con budget_transactions_list.")
		case "invalid_document_ref":
			return toolkit.ToolError("invalid_document_ref", apiErr.Message,
				"Usá una referencia de hasta 64 caracteres sin saltos de línea ni caracteres de control.")
		case "invalid_id":
			return toolkit.ToolError("invalid_request", apiErr.Message,
				"Obtené el id con budget_transactions_list.")
		}
	}
	return toolkit.APIError(err)
}
