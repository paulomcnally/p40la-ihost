package debts

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/paulomcnally/p40la-ihost/internal/mcp/api"
	"github.com/paulomcnally/p40la-ihost/internal/mcp/tools/toolkit"
)

// paymentReferenceInput es la entrada de debt_bills_payment_reference_update
// (SPEC-178). Edita solo la referencia de una cuota ya pagada.
type paymentReferenceInput struct {
	DebtID            *int64  `json:"debt_id,omitempty" jsonschema:"ID de la deuda (obligatorio)"`
	BillID            *int64  `json:"bill_id,omitempty" jsonschema:"ID de la cuota dentro de la deuda (obligatorio)"`
	PaymentReference  *string `json:"payment_reference,omitempty" jsonschema:"Referencia nueva (obligatoria; 1 a 255 caracteres, sin controles)"`
	ExpectedReference *string `json:"expected_reference,omitempty" jsonschema:"Referencia actual esperada (opcional; evita pisar cambios)"`
	DryRun            *bool   `json:"dry_run,omitempty" jsonschema:"Si es true solo previsualiza; por defecto true"`
}

type paymentReferenceOutput struct {
	DryRun            bool    `json:"dry_run"`
	Updated           bool    `json:"updated"`
	Unchanged         bool    `json:"unchanged"`
	Status            string  `json:"status"`
	DebtID            int64   `json:"debt_id"`
	BillID            int64   `json:"bill_id"`
	DebtDescription   string  `json:"debt_description,omitempty"`
	InstitutionName   string  `json:"institution_name,omitempty"`
	CurrencyCode      string  `json:"currency_code,omitempty"`
	InstallmentNumber int     `json:"installment_number"`
	DueDate           string  `json:"due_date"`
	Amount            float64 `json:"amount"`
	PaidAt            string  `json:"paid_at,omitempty"`
	PreviousReference string  `json:"previous_reference,omitempty"`
	PaymentReference  string  `json:"payment_reference"`
	HadReference      bool    `json:"had_reference"`
	Message           string  `json:"message,omitempty"`
}

func (t *Toolset) paymentReferenceUpdate(ctx context.Context, _ *mcp.CallToolRequest, input paymentReferenceInput) (*mcp.CallToolResult, any, error) {
	if input.DebtID == nil || *input.DebtID <= 0 {
		return toolkit.ToolError("invalid_request", "debt_id debe ser mayor que cero",
			"Obtené debt_id y bill_id con debt_bills_list y enviá la referencia nueva.")
	}
	if input.BillID == nil || *input.BillID <= 0 {
		return toolkit.ToolError("invalid_request", "bill_id debe ser mayor que cero",
			"Obtené debt_id y bill_id con debt_bills_list y enviá la referencia nueva.")
	}
	if input.PaymentReference == nil {
		return toolkit.ToolError("invalid_request", "payment_reference es obligatorio",
			"Obtené debt_id y bill_id con debt_bills_list y enviá la referencia nueva.")
	}
	debtID := *input.DebtID
	billID := *input.BillID

	reference, ok := normalizeToolReference(*input.PaymentReference)
	if !ok {
		return invalidReferenceError()
	}

	expected := ""
	hasExpected := input.ExpectedReference != nil
	if hasExpected {
		expected = strings.TrimSpace(*input.ExpectedReference)
	}

	bills, err := t.listBills(ctx, debtID)
	if err != nil {
		return toolkit.APIError(err)
	}
	bill := findBill(bills, billID)
	if bill == nil {
		return toolkit.ToolError("invalid_bill",
			fmt.Sprintf("la cuota %d no pertenece a la deuda %d", billID, debtID),
			"Verificá la cuota con debt_bills_list y usá su id.")
	}
	if !strings.EqualFold(bill.Status, "paid") {
		return toolkit.ToolError("bill_not_paid",
			fmt.Sprintf("la cuota %d no está pagada", billID),
			"Solo se edita la referencia de una cuota pagada; para registrar el pago usá debt_bills_pay.")
	}

	previous := strings.TrimSpace(bill.PaymentReference)

	if hasExpected && expected != previous {
		return toolkit.ToolError("reference_conflict",
			"la referencia de la cuota no coincide con expected_reference",
			"La referencia cambió; releé la cuota con debt_bills_list y volvé a intentar.")
	}

	dryRun := true
	if input.DryRun != nil {
		dryRun = *input.DryRun
	}

	output := paymentReferenceBase(bill)
	output.DryRun = dryRun
	output.PreviousReference = previous
	output.PaymentReference = reference
	output.HadReference = previous != ""

	if previous == reference {
		output.Unchanged = true
		output.Message = fmt.Sprintf("La %s ya tenía esa referencia.", billLabelLower(bill))
		return toolkit.JSONResult(output)
	}

	if dryRun {
		output.Message = previewReferenceMessage(bill, previous, reference)
		return toolkit.JSONResult(output)
	}

	if !t.cfg.WritesEnabled() {
		hint := "Definí P40LA_MCP_ALLOW_WRITES=true o repetí con dry_run=true para previsualizar."
		if t.cfg.IsHTTP() {
			hint = "Definí P40LA_MCP_ALLOW_WRITES=true y P40LA_MCP_REMOTE_WRITES=true, o repetí con dry_run=true para previsualizar."
		}
		return toolkit.ToolError("writes_disabled",
			"Las escrituras están deshabilitadas en este servidor MCP.",
			hint)
	}

	request := api.DebtBillPaymentReferenceRequest{PaymentReference: reference}
	if hasExpected {
		request.ExpectedReference = &expected
	}
	result, updateErr := t.client.UpdateDebtBillPaymentReference(ctx, billID, request)
	if updateErr != nil {
		return referenceUpdateAPIError(updateErr)
	}

	output.Updated = true
	output.Status = "paid"
	if result != nil {
		output.PaymentReference = result.PaymentReference
		if output.PaymentReference == "" {
			output.PaymentReference = reference
		}
		output.PaidAt = formatTimestamp(result.PaidAt)
	}
	if output.PaidAt == "" {
		output.PaidAt = formatTimestamp(bill.PaidAt)
	}
	output.Message = fmt.Sprintf("Referencia de la %s actualizada.", billLabelLower(bill))
	return toolkit.JSONResult(output)
}

// paymentReferenceBase completa el contexto de la cuota en el resultado.
func paymentReferenceBase(bill *api.DebtBillPayResult) paymentReferenceOutput {
	return paymentReferenceOutput{
		Status:            "paid",
		DebtID:            bill.DebtID,
		BillID:            bill.ID,
		DebtDescription:   bill.DebtDescription,
		InstitutionName:   bill.InstitutionName,
		CurrencyCode:      bill.CurrencyCode,
		InstallmentNumber: bill.InstallmentNumber,
		DueDate:           bill.DueDate,
		Amount:            bill.Amount,
		PaidAt:            formatTimestamp(bill.PaidAt),
	}
}

func previewReferenceMessage(bill *api.DebtBillPayResult, previous, reference string) string {
	if previous == "" {
		return fmt.Sprintf("Vista previa: se agregará la referencia %s a la %s.", reference, billLabelLower(bill))
	}
	return fmt.Sprintf("Vista previa: la referencia de la %s cambiará de %s a %s.",
		billLabelLower(bill), previous, reference)
}

func invalidReferenceError() (*mcp.CallToolResult, any, error) {
	return toolkit.ToolError("invalid_reference",
		fmt.Sprintf("payment_reference debe tener entre 1 y %d caracteres, sin caracteres de control", maxPaymentReference),
		"Usá una referencia de 1 a 255 caracteres, sin saltos de línea ni caracteres de control.")
}

// referenceUpdateAPIError traduce los errores del endpoint a códigos
// accionables. Los hints nunca incluyen el valor de la referencia.
func referenceUpdateAPIError(err error) (*mcp.CallToolResult, any, error) {
	var apiErr *api.APIError
	if errors.As(err, &apiErr) {
		switch apiErr.Code {
		case "not_found":
			return toolkit.ToolError("not_found", apiErr.Message,
				"La cuota ya no existe; actualizá con debt_bills_list.")
		case "bill_not_paid":
			return toolkit.ToolError("bill_not_paid", apiErr.Message,
				"Solo se edita la referencia de una cuota pagada; para registrar el pago usá debt_bills_pay.")
		case "reference_in_use":
			return toolkit.ToolError("reference_in_use", apiErr.Message,
				"Revisá con debt_bills_list qué cuota ya usa esa referencia y corregí la que corresponda.")
		case "reference_conflict":
			return toolkit.ToolError("reference_conflict", apiErr.Message,
				"La referencia cambió; releé la cuota con debt_bills_list y volvé a intentar.")
		case "invalid_reference":
			return toolkit.ToolError("invalid_reference", apiErr.Message,
				"Usá una referencia de 1 a 255 caracteres, sin saltos de línea ni caracteres de control.")
		case "invalid_request", "invalid_id":
			return toolkit.ToolError("invalid_request", apiErr.Message,
				"Obtené debt_id y bill_id con debt_bills_list y enviá la referencia nueva.")
		}
	}
	return toolkit.APIError(err)
}

// normalizeToolReference recorta y valida la referencia antes de llamar a la API.
func normalizeToolReference(raw string) (string, bool) {
	reference := strings.TrimSpace(raw)
	if reference == "" || !utf8.ValidString(reference) {
		return "", false
	}
	if utf8.RuneCountInString(reference) > maxPaymentReference {
		return "", false
	}
	for _, r := range reference {
		if unicode.IsControl(r) || isBidiControlRune(r) {
			return "", false
		}
	}
	return reference, true
}

// isBidiControlRune detecta controles bidireccionales que alteran la
// presentación del texto.
func isBidiControlRune(r rune) bool {
	return (r >= 0x202A && r <= 0x202E) || (r >= 0x2066 && r <= 0x2069)
}
