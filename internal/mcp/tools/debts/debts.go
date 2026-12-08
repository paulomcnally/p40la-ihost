// Package debts implementa las tools MCP de cuotas de deuda: listado
// (SPEC-154), registro de pago (SPEC-177), edición de la referencia de una
// cuota pagada (SPEC-178) y corrección de la fecha de pago (SPEC-185).
package debts

import (
	"context"
	"fmt"
	"net/url"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/paulomcnally/p40la-ihost/internal/mcp/api"
	"github.com/paulomcnally/p40la-ihost/internal/mcp/config"
	"github.com/paulomcnally/p40la-ihost/internal/mcp/tools/toolkit"
)

// Toolset agrupa las dependencias de las tools de deudas.
type Toolset struct {
	client api.DebtBillsAPI
	cfg    config.Config
	now    func() time.Time
}

// New crea un Toolset con el reloj real.
func New(client api.DebtBillsAPI, cfg config.Config) *Toolset {
	if cfg.Location == nil {
		cfg.Location = time.Local
	}
	return &Toolset{client: client, cfg: cfg, now: time.Now}
}

// Register monta las tools de deudas en el servidor MCP.
func Register(server *mcp.Server, client api.DebtBillsAPI, cfg config.Config) {
	New(client, cfg).Register(server)
}

// Register monta las tools del Toolset.
func (t *Toolset) Register(server *mcp.Server) {
	openWorld := false
	destructive := true
	mcp.AddTool(server, &mcp.Tool{
		Name: "debt_bills_list",
		Description: "Lista cuotas de deuda por deuda (debt_id) o por mes (period YYYY-MM). " +
			"Exactamente uno de los dos modos es obligatorio. No reconcilia deudas ni crea cuotas. Solo lectura.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: &openWorld},
	}, t.billsList)

	mcp.AddTool(server, &mcp.Tool{
		Name: "debt_bills_pay",
		Description: "Registra el pago de UNA cuota de deuda (debt_bills) identificada por debt_id + bill_id, " +
			"por el monto completo de la cuota. NO paga facturas de servicios: para facturas usá bills_pay. " +
			"Verifica que la cuota pertenezca a la deuda y que paid_at (YYYY-MM-DD, default hoy) no sea futuro. " +
			"Si la cuota ya está pagada y solo querés corregir su referencia usá debt_bills_payment_reference_update; " +
			"si necesitás corregir la fecha de pago de una cuota pagada usá debt_bills_payment_date_update. " +
			"dry_run viene activado por defecto; para escribir se requiere P40LA_MCP_ALLOW_WRITES=true. " +
			"Mostrá la vista previa al usuario y pedí confirmación antes de ejecutar con dry_run=false.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: &destructive, IdempotentHint: true, OpenWorldHint: &openWorld},
	}, t.pay)

	mcp.AddTool(server, &mcp.Tool{
		Name: "debt_bills_payment_reference_update",
		Description: "Edita SOLO la referencia de pago (payment_reference) de UNA cuota de deuda ya pagada, " +
			"identificada por debt_id + bill_id. NO registra un pago: la cuota debe estar pagada y para registrar " +
			"un pago se usa debt_bills_pay. Tampoco paga facturas de servicios: para facturas usá bills_pay. " +
			"No cambia estado, fecha de pago, monto ni comprobantes. Valida la pertenencia de la cuota, que la " +
			"referencia no esté en uso por otra cuota y, si enviás expected_reference, que siga siendo la actual. " +
			"dry_run viene activado por defecto; para escribir se requiere P40LA_MCP_ALLOW_WRITES=true. " +
			"Mostrá la vista previa con la referencia anterior y la nueva, y pedí confirmación antes de ejecutar con dry_run=false.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: &destructive, IdempotentHint: true, OpenWorldHint: &openWorld},
	}, t.paymentReferenceUpdate)

	mcp.AddTool(server, &mcp.Tool{
		Name: "debt_bills_payment_date_update",
		Description: "Corrige SOLO la fecha de pago (paid_at) de UNA cuota de deuda ya pagada, identificada por " +
			"bill_id y opcionalmente debt_id. NO registra un pago: la cuota debe estar pagada y para pagar se usa " +
			"debt_bills_pay. Usala cuando la fecha de pago quedó mal cargada (por ejemplo, una carga masiva que " +
			"grabó la fecha de la carga en todas las cuotas). paid_at es la fecha real de la transacción " +
			"(YYYY-MM-DD, no futura). Si enviás expected_paid_at, el UPDATE falla cuando la fecha cambió. " +
			"dry_run viene activado por defecto; para escribir se requiere P40LA_MCP_ALLOW_WRITES=true. " +
			"Mostrá la vista previa y pedí confirmación antes de ejecutar con dry_run=false.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: &destructive, IdempotentHint: true, OpenWorldHint: &openWorld},
	}, t.paymentDateUpdate)
}

type billsListInput struct {
	DebtID *int64  `json:"debt_id,omitempty" jsonschema:"ID de la deuda (modo por deuda)"`
	Period *string `json:"period,omitempty" jsonschema:"Período YYYY-MM (modo por mes)"`
}

type billsListOutput struct {
	Mode   string           `json:"mode"`
	DebtID *int64           `json:"debt_id,omitempty"`
	Period string           `json:"period,omitempty"`
	Count  int              `json:"count"`
	Bills  []map[string]any `json:"bills"`
}

func (t *Toolset) billsList(ctx context.Context, _ *mcp.CallToolRequest, input billsListInput) (*mcp.CallToolResult, any, error) {
	hasDebt := input.DebtID != nil
	hasPeriod := input.Period != nil && *input.Period != ""
	if hasDebt == hasPeriod {
		return toolkit.ToolError("invalid_request",
			"indicá debt_id o period (YYYY-MM), pero no ambos",
			"Ejemplo: debt_id=1 o period=2026-11.")
	}
	if hasDebt && *input.DebtID <= 0 {
		return toolkit.ToolError("invalid_request", "debt_id debe ser mayor que cero", "")
	}

	var items []map[string]any
	output := billsListOutput{}
	if hasDebt {
		output.Mode = "debt"
		output.DebtID = input.DebtID
		if err := t.client.ReadJSON(ctx, fmt.Sprintf("/api/debts/%d/bills", *input.DebtID), &items); err != nil {
			return toolkit.APIError(err)
		}
	} else {
		year, month, err := toolkit.Period(*input.Period)
		if err != nil {
			return toolkit.ToolError("invalid_period", err.Error(), "Usá el formato YYYY-MM, por ejemplo 2026-11.")
		}
		output.Mode = "month"
		output.Period = fmt.Sprintf("%04d-%02d", year, month)
		query := url.Values{}
		query.Set("year", fmt.Sprintf("%d", year))
		query.Set("month", fmt.Sprintf("%d", month))
		if err := t.client.ReadJSON(ctx, toolkit.WithQuery("/api/debt-bills", query), &items); err != nil {
			return toolkit.APIError(err)
		}
	}
	output.Count = len(items)
	output.Bills = toolkit.OmitAll(items, "invoice_file", "receipt_file")
	return toolkit.JSONResult(output)
}

// today devuelve la fecha actual en la zona configurada.
func (t *Toolset) today() string {
	return t.now().In(t.cfg.Location).Format("2006-01-02")
}
