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

const maxPaymentReference = 255

// payInput es la entrada de debt_bills_pay (SPEC-177).
type payInput struct {
	DebtID           *int64  `json:"debt_id,omitempty" jsonschema:"ID de la deuda (obligatorio)"`
	BillID           *int64  `json:"bill_id,omitempty" jsonschema:"ID de la cuota dentro de la deuda (obligatorio)"`
	PaidAt           *string `json:"paid_at,omitempty" jsonschema:"Fecha de pago YYYY-MM-DD (default hoy; no puede ser futura)"`
	PaymentReference *string `json:"payment_reference,omitempty" jsonschema:"Referencia del pago (máximo 255 caracteres)"`
	DryRun           *bool   `json:"dry_run,omitempty" jsonschema:"Si es true solo previsualiza; por defecto true"`
}

type payOutput struct {
	DryRun            bool    `json:"dry_run"`
	Paid              bool    `json:"paid"`
	Status            string  `json:"status"`
	DebtID            int64   `json:"debt_id"`
	BillID            int64   `json:"bill_id"`
	DebtDescription   string  `json:"debt_description,omitempty"`
	InstitutionName   string  `json:"institution_name,omitempty"`
	CurrencyCode      string  `json:"currency_code,omitempty"`
	DebtStatus        string  `json:"debt_status,omitempty"`
	InstallmentNumber int     `json:"installment_number"`
	DueDate           string  `json:"due_date"`
	Amount            float64 `json:"amount"`
	PaidAt            string  `json:"paid_at,omitempty"`
	PaymentReference  string  `json:"payment_reference,omitempty"`
	Message           string  `json:"message,omitempty"`
}

func (t *Toolset) pay(ctx context.Context, _ *mcp.CallToolRequest, input payInput) (*mcp.CallToolResult, any, error) {
	if input.DebtID == nil || *input.DebtID <= 0 {
		return toolkit.ToolError("invalid_request", "debt_id debe ser mayor que cero",
			"Obtené debt_id y bill_id con debt_bills_list.")
	}
	if input.BillID == nil || *input.BillID <= 0 {
		return toolkit.ToolError("invalid_request", "bill_id debe ser mayor que cero",
			"Obtené debt_id y bill_id con debt_bills_list.")
	}
	debtID := *input.DebtID
	billID := *input.BillID

	reference := ""
	if input.PaymentReference != nil {
		reference = strings.TrimSpace(*input.PaymentReference)
		if len([]rune(reference)) > maxPaymentReference {
			return toolkit.ToolError("invalid_request",
				fmt.Sprintf("payment_reference no puede superar %d caracteres", maxPaymentReference),
				"Acortá la referencia o dejá el campo vacío.")
		}
	}

	paidAt := t.today()
	today, err := time.ParseInLocation("2006-01-02", paidAt, t.cfg.Location)
	if err != nil {
		return toolkit.ToolError("invalid_paid_at", "no se pudo resolver la fecha de hoy", "")
	}
	if input.PaidAt != nil && strings.TrimSpace(*input.PaidAt) != "" {
		raw := strings.TrimSpace(*input.PaidAt)
		parsed, parseErr := time.ParseInLocation("2006-01-02", raw, t.cfg.Location)
		if parseErr != nil {
			return toolkit.ToolError("invalid_paid_at",
				"paid_at debe tener formato YYYY-MM-DD",
				fmt.Sprintf("Usá YYYY-MM-DD; hoy es %s.", paidAt))
		}
		if parsed.After(today) {
			return toolkit.ToolError("invalid_paid_at",
				"paid_at no puede ser una fecha futura",
				fmt.Sprintf("Usá YYYY-MM-DD; hoy es %s.", paidAt))
		}
		paidAt = raw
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

	dryRun := true
	if input.DryRun != nil {
		dryRun = *input.DryRun
	}

	if strings.EqualFold(bill.Status, "paid") {
		return toolkit.JSONResult(alreadyPaidOutput(bill, dryRun, ""))
	}
	if bill.Status != "" && !strings.EqualFold(bill.Status, "pending") {
		return toolkit.ToolError("invalid_bill",
			fmt.Sprintf("la cuota tiene un estado inesperado (%s)", bill.Status),
			"Verificá la cuota con debt_bills_list y usá su id.")
	}

	if dryRun {
		output := baseOutput(bill, true)
		output.PaidAt = paidAt
		output.PaymentReference = reference
		output.Message = previewMessage(bill, paidAt)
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

	result, payErr := t.client.PayDebtBill(ctx, billID, api.DebtBillPayRequest{
		PaidAt:           paidAt,
		PaymentReference: reference,
	})
	if payErr != nil {
		var apiErr *api.APIError
		if errors.As(payErr, &apiErr) {
			switch apiErr.Code {
			case "already_paid":
				// Carrera entre la lectura previa y el PUT: se informa como
				// resultado no-error con la fecha real si se puede releer.
				refreshed, refreshErr := t.listBills(ctx, debtID)
				if refreshErr != nil {
					return toolkit.ToolError("upstream_error",
						"no se pudo verificar la cuota tras detectar un pago duplicado: "+refreshErr.Error(),
						"Verificá P40LA_BASE_URL y que GET /health responda.")
				}
				if current := findBill(refreshed, billID); current != nil {
					return toolkit.JSONResult(alreadyPaidOutput(current, dryRun, ""))
				}
				return toolkit.JSONResult(alreadyPaidOutput(bill, dryRun,
					"Consultá debt_bills_list para ver la fecha de pago registrada."))
			case "not_found":
				return toolkit.ToolError("not_found", apiErr.Message,
					"La cuota ya no existe; actualizá con debt_bills_list.")
			}
		}
		return toolkit.APIError(payErr)
	}

	output := baseOutput(result, false)
	output.Status = "paid"
	output.Paid = true
	output.PaidAt = formatTimestamp(result.PaidAt)
	if output.PaidAt == "" {
		output.PaidAt = paidAt
	}
	output.PaymentReference = result.PaymentReference
	output.Message = paidMessage(result, paidAt)
	return toolkit.JSONResult(output)
}

// listBills lee las cuotas de una deuda.
func (t *Toolset) listBills(ctx context.Context, debtID int64) ([]api.DebtBillPayResult, error) {
	var bills []api.DebtBillPayResult
	if err := t.client.ReadJSON(ctx, fmt.Sprintf("/api/debts/%d/bills", debtID), &bills); err != nil {
		return nil, err
	}
	return bills, nil
}

// findBill ubica una cuota por ID dentro del listado de la deuda.
func findBill(bills []api.DebtBillPayResult, billID int64) *api.DebtBillPayResult {
	for i := range bills {
		if bills[i].ID == billID {
			return &bills[i]
		}
	}
	return nil
}

func baseOutput(bill *api.DebtBillPayResult, dryRun bool) payOutput {
	return payOutput{
		DryRun:            dryRun,
		Status:            bill.Status,
		DebtID:            bill.DebtID,
		BillID:            bill.ID,
		DebtDescription:   bill.DebtDescription,
		InstitutionName:   bill.InstitutionName,
		CurrencyCode:      bill.CurrencyCode,
		DebtStatus:        bill.DebtStatus,
		InstallmentNumber: bill.InstallmentNumber,
		DueDate:           bill.DueDate,
		Amount:            bill.Amount,
	}
}

func alreadyPaidOutput(bill *api.DebtBillPayResult, dryRun bool, extra string) payOutput {
	output := baseOutput(bill, dryRun)
	output.Status = "already_paid"
	output.Paid = false
	output.PaidAt = formatTimestamp(bill.PaidAt)
	output.PaymentReference = bill.PaymentReference
	label := billLabelLower(bill)
	if output.PaidAt != "" {
		output.Message = fmt.Sprintf("La %s ya estaba pagada el %s.", label, paidDate(bill.PaidAt))
	} else {
		output.Message = fmt.Sprintf("La %s ya estaba pagada.", label)
	}
	if extra != "" {
		output.Message += " " + extra
	}
	return output
}

func previewMessage(bill *api.DebtBillPayResult, paidAt string) string {
	return fmt.Sprintf("%s por %s, vence el %s. Vista previa: se registraría el pago el %s.",
		billLabel(bill), money(bill.Amount, bill.CurrencyCode), bill.DueDate, paidAt)
}

func paidMessage(bill *api.DebtBillPayResult, paidAt string) string {
	return fmt.Sprintf("%s marcada como pagada el %s.", billLabel(bill), paidAt)
}

func billLabel(bill *api.DebtBillPayResult) string {
	return fmt.Sprintf("Cuota %d de %s", bill.InstallmentNumber, billName(bill))
}

func billLabelLower(bill *api.DebtBillPayResult) string {
	return fmt.Sprintf("cuota %d de %s", bill.InstallmentNumber, billName(bill))
}

func billName(bill *api.DebtBillPayResult) string {
	name := strings.TrimSpace(bill.DebtDescription)
	if name == "" {
		return fmt.Sprintf("deuda %d", bill.DebtID)
	}
	return name
}

func money(amount float64, currency string) string {
	formatted := fmt.Sprintf("%.2f", amount)
	if currency == "" {
		return formatted
	}
	return formatted + " " + currency
}

// formatTimestamp serializa una marca de tiempo como RFC 3339 en UTC.
func formatTimestamp(value *time.Time) string {
	if value == nil {
		return ""
	}
	return value.UTC().Format(time.RFC3339)
}

// paidDate devuelve solo la fecha (YYYY-MM-DD) de una marca de tiempo.
func paidDate(value *time.Time) string {
	if value == nil {
		return ""
	}
	return value.Format("2006-01-02")
}
