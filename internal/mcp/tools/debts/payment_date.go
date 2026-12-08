package debts

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/paulomcnally/p40la-ihost/internal/mcp/api"
	"github.com/paulomcnally/p40la-ihost/internal/mcp/tools/toolkit"
)

// paidAtInput es la entrada de debt_bills_payment_date_update (SPEC-185).
// Corrige solo la fecha de pago de una cuota ya pagada.
type paidAtInput struct {
	DebtID         *int64  `json:"debt_id,omitempty" jsonschema:"ID de la deuda (opcional; si se envía valida la pertenencia de la cuota)"`
	BillID         *int64  `json:"bill_id,omitempty" jsonschema:"ID de la cuota dentro de la deuda (obligatorio)"`
	PaidAt         *string `json:"paid_at,omitempty" jsonschema:"Fecha real de la transacción YYYY-MM-DD (obligatoria; no puede ser futura)"`
	ExpectedPaidAt *string `json:"expected_paid_at,omitempty" jsonschema:"Fecha de pago actual esperada YYYY-MM-DD (opcional; evita pisar cambios)"`
	DryRun         *bool   `json:"dry_run,omitempty" jsonschema:"Si es true solo previsualiza; por defecto true"`
}

type paidAtOutput struct {
	DryRun            bool    `json:"dry_run"`
	Updated           bool    `json:"updated"`
	Unchanged         bool    `json:"unchanged"`
	Status            string  `json:"status"`
	DebtID            int64   `json:"debt_id"`
	BillID            int64   `json:"bill_id"`
	DebtDescription   string  `json:"debt_description,omitempty"`
	InstitutionName   string  `json:"institution_name,omitempty"`
	CurrencyCode      string  `json:"currency_code,omitempty"`
	InstallmentNumber int     `json:"installment_number,omitempty"`
	DueDate           string  `json:"due_date,omitempty"`
	Amount            float64 `json:"amount,omitempty"`
	PreviousPaidAt    string  `json:"previous_paid_at,omitempty"`
	PaidAt            string  `json:"paid_at,omitempty"`
	DaysVsDue         *int    `json:"days_vs_due,omitempty"`
	HadPaidAt         bool    `json:"had_paid_at"`
	Message           string  `json:"message,omitempty"`
}

func (t *Toolset) paymentDateUpdate(ctx context.Context, _ *mcp.CallToolRequest, input paidAtInput) (*mcp.CallToolResult, any, error) {
	if input.BillID == nil || *input.BillID <= 0 {
		return toolkit.ToolError("invalid_request", "bill_id debe ser mayor que cero",
			"Obtené debt_id y bill_id con debt_bills_list.")
	}
	if input.DebtID != nil && *input.DebtID <= 0 {
		return toolkit.ToolError("invalid_request", "debt_id debe ser mayor que cero",
			"Omití debt_id o enviá el ID de la deuda que devuelve debt_bills_list.")
	}
	if input.PaidAt == nil || strings.TrimSpace(*input.PaidAt) == "" {
		return toolkit.ToolError("invalid_request", "paid_at es obligatorio",
			"Enviá la fecha real de la transacción en formato YYYY-MM-DD.")
	}

	billID := *input.BillID
	paidAt := strings.TrimSpace(*input.PaidAt)

	today := t.today()
	todayDate, err := time.ParseInLocation("2006-01-02", today, t.cfg.Location)
	if err != nil {
		return toolkit.ToolError("invalid_paid_at", "no se pudo resolver la fecha de hoy", "")
	}
	parsed, parseErr := time.ParseInLocation("2006-01-02", paidAt, t.cfg.Location)
	if parseErr != nil {
		return toolkit.ToolError("invalid_paid_at",
			"paid_at debe tener formato YYYY-MM-DD",
			fmt.Sprintf("Usá YYYY-MM-DD; hoy es %s.", today))
	}
	if parsed.After(todayDate) {
		return toolkit.ToolError("invalid_paid_at",
			"paid_at no puede ser una fecha futura",
			fmt.Sprintf("Usá YYYY-MM-DD; hoy es %s.", today))
	}

	expected := ""
	hasExpected := input.ExpectedPaidAt != nil && strings.TrimSpace(*input.ExpectedPaidAt) != ""
	if hasExpected {
		expected = strings.TrimSpace(*input.ExpectedPaidAt)
		if _, parseErr := time.ParseInLocation("2006-01-02", expected, t.cfg.Location); parseErr != nil {
			return toolkit.ToolError("invalid_paid_at",
				"expected_paid_at debe tener formato YYYY-MM-DD",
				"Enviá la fecha de pago actual que devuelve debt_bills_list.")
		}
	}

	dryRun := true
	if input.DryRun != nil {
		dryRun = *input.DryRun
	}

	output := paidAtOutput{
		DryRun: dryRun,
		PaidAt: paidAt,
		BillID: billID,
	}

	var bill *api.DebtBillPayResult
	if input.DebtID != nil {
		bills, err := t.listBills(ctx, *input.DebtID)
		if err != nil {
			return toolkit.APIError(err)
		}
		bill = findBill(bills, billID)
		if bill == nil {
			return toolkit.ToolError("invalid_bill",
				fmt.Sprintf("la cuota %d no pertenece a la deuda %d", billID, *input.DebtID),
				"Verificá la cuota con debt_bills_list y usá su id.")
		}
		if !strings.EqualFold(bill.Status, "paid") {
			return toolkit.ToolError("bill_not_paid",
				fmt.Sprintf("la cuota %d no está pagada", billID),
				"Solo se corrige la fecha de una cuota pagada; para registrar el pago usá debt_bills_pay.")
		}
		fillPaidAtOutput(&output, bill, true)
		if hasExpected && output.PreviousPaidAt != expected {
			return toolkit.ToolError("paid_at_conflict",
				"la fecha de pago de la cuota no coincide con expected_paid_at",
				"La fecha cambió; releé la cuota con debt_bills_list y volvé a intentar.")
		}
		if output.PreviousPaidAt == paidAt {
			output.Unchanged = true
			output.Message = fmt.Sprintf("La %s ya tenía esa fecha de pago.", billLabelLower(bill))
			return toolkit.JSONResult(output)
		}
	} else if hasExpected {
		output.PreviousPaidAt = expected
		output.HadPaidAt = true
	}

	if dryRun {
		output.Message = paidAtPreviewMessage(bill, paidAt)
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

	request := api.DebtBillPaidAtRequest{PaidAt: paidAt}
	if hasExpected {
		request.ExpectedPaidAt = &expected
	}
	result, updateErr := t.client.UpdateDebtBillPaidAt(ctx, billID, request)
	if updateErr != nil {
		var apiErr *api.APIError
		if errors.As(updateErr, &apiErr) {
			switch apiErr.Code {
			case "not_found":
				return toolkit.ToolError("not_found", apiErr.Message,
					"La cuota ya no existe; actualizá con debt_bills_list.")
			case "bill_not_paid":
				return toolkit.ToolError("bill_not_paid", apiErr.Message,
					"Solo se corrige la fecha de una cuota pagada; para registrar el pago usá debt_bills_pay.")
			case "paid_at_conflict":
				return toolkit.ToolError("paid_at_conflict", apiErr.Message,
					"La fecha cambió; releé la cuota con debt_bills_list y volvé a intentar.")
			case "invalid_paid_at":
				return toolkit.ToolError("invalid_paid_at", apiErr.Message,
					fmt.Sprintf("Usá YYYY-MM-DD; hoy es %s.", today))
			case "invalid_id", "invalid_request":
				return toolkit.ToolError("invalid_request", apiErr.Message,
					"Obtené debt_id y bill_id con debt_bills_list.")
			}
		}
		return toolkit.APIError(updateErr)
	}

	output.Updated = true
	output.Status = "paid"
	if result != nil {
		fillPaidAtOutput(&output, result, false)
	}
	if output.PaidAt == "" {
		output.PaidAt = paidAt
	}
	if bill == nil && result != nil {
		bill = result
	}
	output.Message = fmt.Sprintf("Fecha de pago de la %s corregida al %s.", billLabelLower(bill), paidAt)
	return toolkit.JSONResult(output)
}

// fillPaidAtOutput completa el contexto de la cuota y la diferencia contra el
// vencimiento. includePrevious solo se usa con la lectura previa: la respuesta
// del PUT ya trae la fecha nueva.
func fillPaidAtOutput(output *paidAtOutput, bill *api.DebtBillPayResult, includePrevious bool) {
	if bill == nil {
		return
	}
	output.Status = "paid"
	output.DebtID = bill.DebtID
	output.BillID = bill.ID
	output.DebtDescription = bill.DebtDescription
	output.InstitutionName = bill.InstitutionName
	output.CurrencyCode = bill.CurrencyCode
	output.InstallmentNumber = bill.InstallmentNumber
	output.DueDate = bill.DueDate
	output.Amount = bill.Amount
	if includePrevious {
		previous := paidDate(bill.PaidAt)
		output.PreviousPaidAt = previous
		output.HadPaidAt = previous != ""
	}
	if days, ok := daysVsDue(output.PaidAt, bill.DueDate); ok {
		output.DaysVsDue = &days
	}
}

// previewPaidAtMessage describe la vista previa de la corrección.
func paidAtPreviewMessage(bill *api.DebtBillPayResult, paidAt string) string {
	if bill == nil {
		return fmt.Sprintf("Vista previa: se corregiría la fecha de pago al %s. "+
			"Enviá debt_id para ver la cuota y la fecha actual.", paidAt)
	}
	label := billLabelLower(bill)
	previous := paidDate(bill.PaidAt)
	if previous == "" {
		return fmt.Sprintf("Vista previa: la %s pasaría a tener fecha de pago %s.", label, paidAt)
	}
	return fmt.Sprintf("Vista previa: la fecha de pago de la %s cambiaría de %s a %s.",
		label, previous, paidAt)
}

// daysVsDue calcula la diferencia de días de calendario entre el pago y el
// vencimiento. Positivo = pagó después del vencimiento.
func daysVsDue(paidAt, dueDate string) (int, bool) {
	paid, err := time.Parse("2006-01-02", paidAt)
	if err != nil {
		return 0, false
	}
	due, err := time.Parse("2006-01-02", dueDate)
	if err != nil {
		return 0, false
	}
	return int(paid.Sub(due).Hours() / 24), true
}
