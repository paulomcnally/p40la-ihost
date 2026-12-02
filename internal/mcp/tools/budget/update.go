package budget

import (
	"context"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/paulomcnally/p40la-ihost/internal/mcp/api"
	"github.com/paulomcnally/p40la-ihost/internal/mcp/tools/toolkit"
)

// updateInput es la entrada de budget_transactions_update (SPEC-176). Todos los
// campos salvo id son opcionales: se aplica un merge parcial sobre la
// transacción actual.
type updateInput struct {
	ID             *int64   `json:"id" jsonschema:"ID de la transacción a editar (obligatorio)"`
	Date           *string  `json:"date,omitempty" jsonschema:"Nueva fecha YYYY-MM-DD, no futura"`
	Amount         *float64 `json:"amount,omitempty" jsonschema:"Nuevo monto del gasto (outflow), mayor que cero"`
	CategoryID     *int64   `json:"category_id,omitempty" jsonschema:"Nueva categoría por ID"`
	Category       *string  `json:"category,omitempty" jsonschema:"Nueva categoría por nombre exacto normalizado"`
	AccountID      *int64   `json:"account_id,omitempty" jsonschema:"Nueva cuenta del presupuesto; la moneda se deriva de ella"`
	Payee          *string  `json:"payee,omitempty" jsonschema:"Nuevo beneficiario o comercio"`
	Memo           *string  `json:"memo,omitempty" jsonschema:"Nueva nota libre"`
	DocumentRef    *string  `json:"document_ref,omitempty" jsonschema:"Nueva referencia de documento; una cadena vacía la limpia, ausente la conserva"`
	Cleared        *bool    `json:"cleared,omitempty" jsonschema:"Estado de conciliación"`
	AllowDuplicate *bool    `json:"allow_duplicate,omitempty" jsonschema:"Si es true permite que otra transacción comparta la misma referencia de documento; por defecto false"`
	DryRun         *bool    `json:"dry_run,omitempty" jsonschema:"Si es true solo previsualiza; por defecto true"`
}

func (t *Toolset) registerUpdate(server *mcp.Server) {
	destructive := false
	notIdempotent := false
	openWorld := false
	mcp.AddTool(server, &mcp.Tool{
		Name: "budget_transactions_update",
		Description: "Edita una transacción del presupuesto con merge parcial: solo cambia los campos enviados y " +
			"conserva el resto. Lee la transacción actual, valida fecha, monto, categoría, cuenta y moneda y devuelve " +
			"before/after; con dry_run=true (por defecto) no escribe. Si la nueva document_ref pertenece a otra " +
			"transacción devuelve status=duplicate salvo allow_duplicate=true. Para escribir se requiere " +
			"P40LA_MCP_ALLOW_WRITES=true.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: &destructive, IdempotentHint: notIdempotent, OpenWorldHint: &openWorld},
	}, t.transactionsUpdate)
}

func (t *Toolset) transactionsUpdate(ctx context.Context, _ *mcp.CallToolRequest, input updateInput) (*mcp.CallToolResult, any, error) {
	if input.ID == nil || *input.ID <= 0 {
		return toolkit.ToolError("invalid_request", "id debe ser mayor que cero",
			"Obtené el id con budget_transactions_list.")
	}
	dryRun, disabled, output := t.writeMode(input.DryRun)
	if disabled != nil {
		return disabled, output, nil
	}

	current, err := t.client.GetTransaction(ctx, *input.ID)
	if err != nil {
		return transactionAPIError(err)
	}
	if current == nil {
		return toolkit.ToolError("transaction_not_found",
			"la transacción no existe o fue eliminada",
			"Verificá el id con budget_transactions_list.")
	}

	date := dateOnly(current.Date)
	if input.Date != nil {
		date, err = t.validateDate(*input.Date)
		if err != nil {
			return toolkit.ToolError("invalid_date", err.Error(), "")
		}
	}

	amount := current.Outflow
	amountChanged := false
	if input.Amount != nil {
		amount, err = validateAmount(*input.Amount)
		if err != nil {
			return toolkit.ToolError("invalid_amount", err.Error(), "")
		}
		if current.Inflow > 0 {
			return toolkit.ToolError("invalid_amount",
				"una transacción con inflow no puede convertirse en gasto desde esta tool",
				"Esta tool edita gastos (outflow); los ingresos se editan desde la web.")
		}
		amountChanged = true
	}

	categoryID := current.CategoryID
	categoryName := current.CategoryName
	if input.CategoryID != nil || input.Category != nil {
		groups, err := t.client.ListCategoryGroups(ctx)
		if err != nil {
			return toolkit.APIError(err)
		}
		requestedID := input.CategoryID
		if requestedID != nil && *requestedID <= 0 {
			requestedID = nil
		}
		requestedName := strings.TrimSpace(stringValue(input.Category))
		category, code, candidates := resolveCategory(groups, requestedID, requestedName)
		switch code {
		case "":
			categoryID = &category.ID
			categoryName = category.Name
		case "ambiguous_category":
			return ambiguousCategoryResult(candidates, groups, dryRun)
		case "invalid_request":
			return toolkit.ToolError("invalid_request",
				"category y category_id apuntan a categorías distintas",
				"Pasá solo uno de los dos, o repetí con el nombre exacto de la categoría elegida.")
		default:
			return categoryNotFoundResult(groups, requestedName, dryRun)
		}
	}

	accountID := current.AccountID
	accountName := current.AccountName
	currencyID := current.CurrencyID
	currencyCode := current.CurrencyCode
	if input.AccountID != nil {
		if *input.AccountID <= 0 {
			return toolkit.ToolError("invalid_request", "account_id debe ser mayor que cero",
				"Consultá budget_accounts_list para obtener el id de la cuenta.")
		}
		accounts, err := t.client.ListAccounts(ctx)
		if err != nil {
			return toolkit.APIError(err)
		}
		account, ok := resolveAccount(accounts, input.AccountID, nil)
		if !ok {
			return toolkit.ToolError("account_not_found",
				"el account_id no corresponde a una cuenta activa del presupuesto",
				"Consultá budget_accounts_list para obtener el id de la cuenta.")
		}
		if account.CurrencyID == 0 {
			return toolkit.ToolError("invalid_request",
				"la cuenta resuelta no tiene moneda configurada",
				"Revisá la cuenta en Presupuesto.")
		}
		accountID = account.ID
		accountName = account.Name
		currencyID = account.CurrencyID
		currencyCode = account.CurrencyCode
	}

	payee := current.Payee
	if input.Payee != nil {
		payee = strings.TrimSpace(*input.Payee)
	}
	memo := current.Memo
	if input.Memo != nil {
		memo = strings.TrimSpace(*input.Memo)
	}
	cleared := current.Cleared
	if input.Cleared != nil {
		cleared = *input.Cleared
	}

	documentRef := current.DocumentRef
	documentRefProvided := input.DocumentRef != nil
	if documentRefProvided {
		documentRef, err = normalizeToolDocumentRef(*input.DocumentRef)
		if err != nil {
			return toolkit.ToolError("invalid_document_ref", err.Error(),
				"Usá una referencia de hasta 64 caracteres sin saltos de línea ni caracteres de control.")
		}
	}

	allowDuplicate := input.AllowDuplicate != nil && *input.AllowDuplicate
	warnings := make([]string, 0, 1)
	if documentRef != "" && documentRef != current.DocumentRef {
		matches, err := t.client.ListTransactionsByDocumentRef(ctx, documentRef)
		if err != nil {
			return toolkit.APIError(err)
		}
		for i := range matches {
			if matches[i].ID == current.ID {
				continue
			}
			if !allowDuplicate {
				return toolkit.JSONResult(duplicateResult(matches[i], "document_ref", dryRun))
			}
			warnings = append(warnings, "document_ref_duplicate_overridden")
			break
		}
	}

	before := map[string]any{
		"date":          dateOnly(current.Date),
		"amount":        current.Outflow,
		"category_id":   current.CategoryID,
		"category_name": current.CategoryName,
		"account_id":    current.AccountID,
		"account_name":  current.AccountName,
		"payee":         current.Payee,
		"memo":          current.Memo,
		"document_ref":  current.DocumentRef,
		"cleared":       current.Cleared,
	}
	after := map[string]any{
		"date":          date,
		"amount":        amount,
		"category_id":   categoryID,
		"category_name": categoryName,
		"account_id":    accountID,
		"account_name":  accountName,
		"currency_id":   currencyID,
		"currency_code": currencyCode,
		"payee":         payee,
		"memo":          memo,
		"document_ref":  documentRef,
		"cleared":       cleared,
	}

	if dryRun {
		result := map[string]any{
			"status":  "planned",
			"dry_run": true,
			"before":  before,
			"after":   after,
		}
		if len(warnings) > 0 {
			result["warnings"] = warnings
		}
		return toolkit.JSONResult(result)
	}

	request := api.TransactionRequest{
		AccountID:  accountID,
		CategoryID: categoryID,
		CurrencyID: currencyID,
		Date:       date,
		Payee:      payee,
		Memo:       memo,
		Outflow:    amount,
		Inflow:     current.Inflow,
		Cleared:    cleared,
	}
	if documentRefProvided {
		request.DocumentRef = &documentRef
	}

	updated, err := t.client.UpdateTransaction(ctx, current.ID, request)
	if err != nil {
		return transactionAPIError(err)
	}
	if updated == nil {
		return toolkit.ToolError("transaction_not_found",
			"la transacción no existe o fue eliminada",
			"Verificá el id con budget_transactions_list.")
	}

	result := map[string]any{
		"status":      "updated",
		"dry_run":     false,
		"transaction": updated,
	}
	if amountChanged {
		result["amount"] = amount
	}
	if len(warnings) > 0 {
		result["warnings"] = warnings
	}
	return toolkit.JSONResult(result)
}
