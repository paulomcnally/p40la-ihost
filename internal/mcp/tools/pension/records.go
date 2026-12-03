package pension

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

const (
	maxRecordNotes    = 500
	maxPaymentRef     = 255
	maxEvidenceNotes  = 1000
	periodLayoutShort = "2006-01-02"
)

// registerRecords monta las seis tools de registros de pensión (SPEC-179).
func (t *Toolset) registerRecords(server *mcp.Server, openWorld bool) {
	destructive := true
	nonDestructive := false

	mcp.AddTool(server, &mcp.Tool{
		Name: "pension_records_create",
		Description: "Crea UN registro de pensión alimenticia (support_records) para un hijo, una categoría de pensión " +
			"y un período, con monto y moneda. Antes de escribir valida que el mes esté abierto y que no exista ya un " +
			"registro para ese hijo, categoría y período; si existe devuelve duplicate_record con su id. " +
			"Flujo recomendado: pension_catalogs_list para obtener ids y formas de pago, llamar con dry_run=true, " +
			"mostrar la vista previa al usuario y pedir confirmación, y recién entonces repetir con dry_run=false. " +
			"dry_run viene activado por defecto; para escribir se requiere P40LA_MCP_ALLOW_WRITES=true.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: false, DestructiveHint: &nonDestructive, IdempotentHint: false, OpenWorldHint: &openWorld},
	}, t.recordCreate)

	mcp.AddTool(server, &mcp.Tool{
		Name: "pension_records_list",
		Description: "Lista los registros de pensión de un período con filtros opcionales por hijo y estado " +
			"(pending, paid o rejected), con totales por moneda. Es el listado CRUD filtrable; para el resumen agregado " +
			"del mes con salarios, cierre y totales usá pension_month_summary. Para un rango de meses o agregados por " +
			"categoría/hijo usá pension_finance_summary. Solo lectura.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: &openWorld},
	}, t.recordList)

	mcp.AddTool(server, &mcp.Tool{
		Name: "pension_records_get",
		Description: "Devuelve UN registro de pensión por record_id con el nombre del hijo, el de la categoría y " +
			"has_proof. No devuelve el nombre ni la ruta del comprobante. Solo lectura.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: &openWorld},
	}, t.recordGet)

	mcp.AddTool(server, &mcp.Tool{
		Name: "pension_records_update",
		Description: "Edita el monto, la categoría o las notas de UN registro de pensión PENDIENTE, con merge parcial: " +
			"los campos que no envíes conservan su valor actual. No cambia el estado ni registra pagos; para pagar usá " +
			"pension_records_pay. No opera sobre registros pagados o rechazados (esos se reactivan en la web). " +
			"Flujo recomendado: leer con pension_records_get, llamar con dry_run=true, confirmar con el usuario y " +
			"repetir con dry_run=false. dry_run viene activado por defecto.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: false, DestructiveHint: &destructive, IdempotentHint: true, OpenWorldHint: &openWorld},
	}, t.recordUpdate)

	mcp.AddTool(server, &mcp.Tool{
		Name: "pension_records_delete",
		Description: "Elimina UN registro de pensión PENDIENTE de un mes abierto. No borra registros pagados ni " +
			"rechazados: para esos devuelve invalid_status y el camino es la web. Antes de borrar muestra la vista " +
			"previa y pide confirmación al usuario; repetí con dry_run=false para ejecutar. dry_run viene activado por defecto.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: false, DestructiveHint: &destructive, IdempotentHint: true, OpenWorldHint: &openWorld},
	}, t.recordDelete)

	mcp.AddTool(server, &mcp.Tool{
		Name: "pension_records_pay",
		Description: "Marca como PAGADO UN registro de pensión pendiente, por el monto completo del registro, con fecha, " +
			"forma de pago, referencia y notas. No acepta monto propio ni pagos parciales. Si el registro ya estaba pagado " +
			"devuelve status=already_paid sin volver a escribir. El backend dispara una notificación email/Telegram " +
			"best-effort que la tool no espera ni confirma, y no sube comprobantes. Flujo recomendado: leer con " +
			"pension_records_get, llamar con dry_run=true, confirmar con el usuario y repetir con dry_run=false. " +
			"dry_run viene activado por defecto; para escribir se requiere P40LA_MCP_ALLOW_WRITES=true.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: false, DestructiveHint: &destructive, IdempotentHint: true, OpenWorldHint: &openWorld},
	}, t.recordPay)
}

// recordView es el DTO de salida de un registro de pensión. Omite el nombre y
// la ruta del comprobante (SEC-NO-PII) y expone solo has_proof.
type recordView struct {
	ID                int64      `json:"id"`
	ChildID           int64      `json:"child_id"`
	ChildName         string     `json:"child_name,omitempty"`
	PensionCategoryID int64      `json:"pension_category_id"`
	CategoryName      string     `json:"category_name,omitempty"`
	Year              int        `json:"year"`
	Month             int        `json:"month"`
	Period            string     `json:"period"`
	Amount            float64    `json:"amount"`
	Currency          string     `json:"currency"`
	Status            string     `json:"status"`
	PaidAt            *time.Time `json:"paid_at"`
	PaymentMethod     *string    `json:"payment_method"`
	PaymentReference  *string    `json:"payment_reference"`
	EvidenceNotes     *string    `json:"evidence_notes"`
	Notes             *string    `json:"notes"`
	HasProof          bool       `json:"has_proof"`
	OriginalAmount    *float64   `json:"original_amount"`
	OriginalCurrency  *string    `json:"original_currency"`
	ExchangeRate      *float64   `json:"exchange_rate"`
}

// view proyecta el DTO del cliente y calcula has_proof.
func (t *Toolset) view(record api.SupportRecord) recordView {
	return recordView{
		ID:                record.ID,
		ChildID:           record.ChildID,
		ChildName:         record.ChildName,
		PensionCategoryID: record.PensionCategoryID,
		CategoryName:      record.CategoryName,
		Year:              record.Year,
		Month:             record.Month,
		Period:            fmt.Sprintf("%04d-%02d", record.Year, record.Month),
		Amount:            record.Amount,
		Currency:          record.Currency,
		Status:            record.Status,
		PaidAt:            record.PaidAt,
		PaymentMethod:     record.PaymentMethod,
		PaymentReference:  record.PaymentReference,
		EvidenceNotes:     record.EvidenceNotes,
		Notes:             record.Notes,
		HasProof:          record.ProofFileName != nil && *record.ProofFileName != "",
		OriginalAmount:    record.OriginalAmount,
		OriginalCurrency:  record.OriginalCurrency,
		ExchangeRate:      record.ExchangeRate,
	}
}

type createRecordInput struct {
	ChildID           *int64   `json:"child_id" jsonschema:"ID del hijo (obligatorio, mayor que cero)"`
	PensionCategoryID *int64   `json:"pension_category_id" jsonschema:"ID de la categoría de pensión (obligatorio, mayor que cero)"`
	Period            *string  `json:"period,omitempty" jsonschema:"Período YYYY-MM (default: mes actual en P40LA_TIMEZONE)"`
	Amount            *float64 `json:"amount" jsonschema:"Monto del registro (obligatorio, mayor que cero)"`
	Currency          *string  `json:"currency,omitempty" jsonschema:"Código de moneda de 3 letras (default NIO)"`
	Notes             *string  `json:"notes,omitempty" jsonschema:"Notas del registro (máximo 500 caracteres)"`
	DryRun            *bool    `json:"dry_run,omitempty" jsonschema:"Si es true solo previsualiza; por defecto true"`
}

type createRecordOutput struct {
	DryRun            bool        `json:"dry_run"`
	Created           bool        `json:"created"`
	ChildID           int64       `json:"child_id"`
	PensionCategoryID int64       `json:"pension_category_id"`
	Period            string      `json:"period"`
	Year              int         `json:"year"`
	Month             int         `json:"month"`
	Amount            float64     `json:"amount"`
	Currency          string      `json:"currency"`
	Status            string      `json:"status"`
	Notes             string      `json:"notes"`
	MonthClosed       bool        `json:"month_closed"`
	Record            *recordView `json:"record,omitempty"`
	Message           string      `json:"message"`
}

func (t *Toolset) recordCreate(ctx context.Context, _ *mcp.CallToolRequest, input createRecordInput) (*mcp.CallToolResult, any, error) {
	if input.ChildID == nil || *input.ChildID <= 0 {
		return toolkit.ToolError("invalid_request", "child_id debe ser mayor que cero",
			"Obtené el child_id con pension_catalogs_list.")
	}
	if input.PensionCategoryID == nil || *input.PensionCategoryID <= 0 {
		return toolkit.ToolError("invalid_request", "pension_category_id debe ser mayor que cero",
			"Obtené el pension_category_id con pension_catalogs_list.")
	}
	if input.Amount == nil || *input.Amount <= 0 {
		return toolkit.ToolError("invalid_request", "amount debe ser mayor que cero",
			"Indicá el monto mensual del registro.")
	}
	year, month, err := t.periodOf(input.Period)
	if err != nil {
		return toolkit.ToolError("invalid_period", err.Error(),
			"Usá el formato YYYY-MM con año 2000–2100, por ejemplo 2026-12.")
	}
	currency, err := normalizeCurrencyCode(input.Currency)
	if err != nil {
		return toolkit.ToolError("invalid_currency", err.Error(),
			"Usá un código de moneda de 3 letras, por ejemplo NIO.")
	}
	notes := ""
	if input.Notes != nil {
		notes = strings.TrimSpace(*input.Notes)
		if len([]rune(notes)) > maxRecordNotes {
			return toolkit.ToolError("invalid_request",
				fmt.Sprintf("notes no puede superar %d caracteres", maxRecordNotes), "Acortá las notas o dejálas vacías.")
		}
	}

	closed, err := t.monthClosed(ctx, year, month)
	if err != nil {
		return toolkit.APIError(err)
	}
	period := fmt.Sprintf("%04d-%02d", year, month)
	if closed {
		return monthClosedError(period)
	}

	records, err := t.listRecords(ctx, year, month, *input.ChildID)
	if err != nil {
		return toolkit.APIError(err)
	}
	for _, existing := range records {
		if existing.PensionCategoryID == *input.PensionCategoryID {
			hint := fmt.Sprintf("Ya existe el registro %d para ese hijo, categoría y período; usá pension_records_pay para pagarlo o pension_records_update para editarlo.", existing.ID)
			return toolkit.ToolError("duplicate_record", "ya existe un registro para este hijo, categoría y período", hint)
		}
	}

	dryRun := resolveDryRun(input.DryRun)
	output := createRecordOutput{
		DryRun:            dryRun,
		ChildID:           *input.ChildID,
		PensionCategoryID: *input.PensionCategoryID,
		Period:            period,
		Year:              year,
		Month:             month,
		Amount:            *input.Amount,
		Currency:          currency,
		Status:            "pending",
		Notes:             notes,
		MonthClosed:       false,
	}
	if dryRun {
		output.Message = fmt.Sprintf("Se creará un registro de %s para el hijo %d y la categoría %d en %s.",
			formatMoney(*input.Amount, currency), *input.ChildID, *input.PensionCategoryID, period)
		return toolkit.JSONResult(output)
	}
	if !t.cfg.WritesEnabled() {
		return t.writesDisabled()
	}

	created, err := t.client.CreateSupportRecord(ctx, api.SupportRecordCreateRequest{
		ChildID:           *input.ChildID,
		PensionCategoryID: *input.PensionCategoryID,
		Year:              year,
		Month:             month,
		Amount:            *input.Amount,
		Currency:          currency,
		Notes:             notes,
	})
	if err != nil {
		return mapRecordAPIError(err)
	}
	view := t.view(*created)
	output.Created = true
	output.Status = created.Status
	output.Record = &view
	output.Message = fmt.Sprintf("Registro de %s para %s de %s creado por %s.",
		view.CategoryName, view.ChildName, view.Period, formatMoney(view.Amount, view.Currency))
	return toolkit.JSONResult(output)
}

type listRecordsInput struct {
	Period  *string `json:"period,omitempty" jsonschema:"Período YYYY-MM (default: mes actual)"`
	ChildID *int64  `json:"child_id,omitempty" jsonschema:"Filtra por hijo (opcional, mayor que cero)"`
	Status  *string `json:"status,omitempty" jsonschema:"Filtra por estado: pending, paid o rejected (vacío = todos)"`
}

type listRecordsOutput struct {
	Period  string                  `json:"period"`
	Year    int                     `json:"year"`
	Month   int                     `json:"month"`
	Count   int                     `json:"count"`
	Records []recordView            `json:"records"`
	Totals  []toolkit.CurrencyTotal `json:"totals"`
}

func (t *Toolset) recordList(ctx context.Context, _ *mcp.CallToolRequest, input listRecordsInput) (*mcp.CallToolResult, any, error) {
	year, month, err := t.periodOf(input.Period)
	if err != nil {
		return toolkit.ToolError("invalid_period", err.Error(),
			"Usá el formato YYYY-MM con año 2000–2100, por ejemplo 2026-12.")
	}
	var childID int64
	if input.ChildID != nil {
		if *input.ChildID <= 0 {
			return toolkit.ToolError("invalid_request", "child_id debe ser mayor que cero",
				"Omití child_id o usá un id de pension_catalogs_list.")
		}
		childID = *input.ChildID
	}
	status := ""
	if input.Status != nil {
		status = strings.ToLower(strings.TrimSpace(*input.Status))
		if status != "" && !validStatuses[status] {
			return toolkit.ToolError("invalid_request",
				fmt.Sprintf("status debe ser pending, paid o rejected (recibido %q)", *input.Status),
				"Omití status para listar todos los estados.")
		}
	}

	records, err := t.listRecords(ctx, year, month, childID)
	if err != nil {
		return toolkit.APIError(err)
	}

	views := make([]recordView, 0, len(records))
	for _, record := range records {
		if status != "" && record.Status != status {
			continue
		}
		views = append(views, t.view(record))
	}
	totalsInput := make([]map[string]any, 0, len(views))
	for _, view := range views {
		totalsInput = append(totalsInput, map[string]any{"currency": view.Currency, "amount": view.Amount})
	}

	return toolkit.JSONResult(listRecordsOutput{
		Period:  fmt.Sprintf("%04d-%02d", year, month),
		Year:    year,
		Month:   month,
		Count:   len(views),
		Records: views,
		Totals:  toolkit.TotalsByCurrency(totalsInput, "currency", "amount"),
	})
}

type getRecordInput struct {
	RecordID *int64 `json:"record_id" jsonschema:"ID del registro de pensión (obligatorio, mayor que cero)"`
}

func (t *Toolset) recordGet(ctx context.Context, _ *mcp.CallToolRequest, input getRecordInput) (*mcp.CallToolResult, any, error) {
	if input.RecordID == nil || *input.RecordID <= 0 {
		return toolkit.ToolError("invalid_request", "record_id debe ser mayor que cero",
			"Obtené record_id con pension_records_list.")
	}
	record, err := t.fetchRecord(ctx, *input.RecordID)
	if err != nil {
		return mapRecordAPIError(err)
	}
	return toolkit.JSONResult(t.view(*record))
}

type updateRecordInput struct {
	RecordID          *int64   `json:"record_id" jsonschema:"ID del registro de pensión (obligatorio, mayor que cero)"`
	Amount            *float64 `json:"amount,omitempty" jsonschema:"Nuevo monto (mayor que cero; si se omite conserva el actual)"`
	PensionCategoryID *int64   `json:"pension_category_id,omitempty" jsonschema:"Nueva categoría de pensión (si se omite conserva la actual)"`
	Notes             *string  `json:"notes,omitempty" jsonschema:"Nuevas notas; enviar cadena vacía las borra (máximo 500)"`
	DryRun            *bool    `json:"dry_run,omitempty" jsonschema:"Si es true solo previsualiza; por defecto true"`
}

type updateRecordBefore struct {
	Amount       float64 `json:"amount"`
	CategoryName string  `json:"category_name,omitempty"`
	Notes        *string `json:"notes"`
}

type updateRecordOutput struct {
	DryRun   bool               `json:"dry_run"`
	Updated  bool               `json:"updated"`
	RecordID int64              `json:"record_id"`
	Before   updateRecordBefore `json:"before"`
	After    recordView         `json:"after"`
	Message  string             `json:"message"`
}

func (t *Toolset) recordUpdate(ctx context.Context, _ *mcp.CallToolRequest, input updateRecordInput) (*mcp.CallToolResult, any, error) {
	if input.RecordID == nil || *input.RecordID <= 0 {
		return toolkit.ToolError("invalid_request", "record_id debe ser mayor que cero",
			"Obtené record_id con pension_records_list.")
	}
	if input.Amount == nil && input.PensionCategoryID == nil && input.Notes == nil {
		return toolkit.ToolError("invalid_request", "enviá al menos un campo editable: amount, pension_category_id o notes",
			"Hacé una lectura previa con pension_records_get para ver los valores actuales.")
	}
	if input.Amount != nil && *input.Amount <= 0 {
		return toolkit.ToolError("invalid_request", "amount debe ser mayor que cero", "Indicá el monto corregido.")
	}
	if input.PensionCategoryID != nil && *input.PensionCategoryID <= 0 {
		return toolkit.ToolError("invalid_request", "pension_category_id debe ser mayor que cero",
			"Obtené un pension_category_id válido con pension_catalogs_list.")
	}
	var requestedNotes *string
	if input.Notes != nil {
		trimmed := strings.TrimSpace(*input.Notes)
		if len([]rune(trimmed)) > maxRecordNotes {
			return toolkit.ToolError("invalid_request",
				fmt.Sprintf("notes no puede superar %d caracteres", maxRecordNotes), "Acortá las notas.")
		}
		if trimmed == "" {
			requestedNotes = nil
		} else {
			requestedNotes = &trimmed
		}
	}

	record, err := t.fetchRecord(ctx, *input.RecordID)
	if err != nil {
		return mapRecordAPIError(err)
	}
	if record.Status != "pending" {
		return invalidStatusError(record.Status, "editar")
	}
	closed, err := t.monthClosed(ctx, record.Year, record.Month)
	if err != nil {
		return toolkit.APIError(err)
	}
	period := fmt.Sprintf("%04d-%02d", record.Year, record.Month)
	if closed {
		return monthClosedError(period)
	}

	amount := record.Amount
	if input.Amount != nil {
		amount = *input.Amount
	}
	categoryID := record.PensionCategoryID
	if input.PensionCategoryID != nil {
		categoryID = *input.PensionCategoryID
	}
	notes := record.Notes
	if input.Notes != nil {
		notes = requestedNotes
	}

	dryRun := resolveDryRun(input.DryRun)
	before := updateRecordBefore{Amount: record.Amount, CategoryName: record.CategoryName, Notes: record.Notes}
	afterView := t.view(*record)
	afterView.Amount = amount
	afterView.PensionCategoryID = categoryID
	if categoryID != record.PensionCategoryID {
		afterView.CategoryName = ""
	}
	afterView.Notes = notes

	output := updateRecordOutput{
		DryRun:   dryRun,
		RecordID: record.ID,
		Before:   before,
		After:    afterView,
	}
	if dryRun {
		output.Message = fmt.Sprintf("Se actualizará el registro %d de %s: monto %s, categoría %d.",
			record.ID, period, formatMoney(amount, record.Currency), categoryID)
		return toolkit.JSONResult(output)
	}
	if !t.cfg.WritesEnabled() {
		return t.writesDisabled()
	}

	updated, err := t.client.UpdateSupportRecord(ctx, record.ID, api.SupportRecordUpdateRequest{
		Amount:            amount,
		PensionCategoryID: categoryID,
		Notes:             notes,
	})
	if err != nil {
		return mapRecordAPIError(err)
	}
	output.Updated = true
	output.After = t.view(*updated)
	output.Message = fmt.Sprintf("Registro %d de %s actualizado a %s.",
		updated.ID, period, formatMoney(updated.Amount, updated.Currency))
	return toolkit.JSONResult(output)
}

type deleteRecordInput struct {
	RecordID *int64 `json:"record_id" jsonschema:"ID del registro de pensión (obligatorio, mayor que cero)"`
	DryRun   *bool  `json:"dry_run,omitempty" jsonschema:"Si es true solo previsualiza; por defecto true"`
}

type deleteRecordOutput struct {
	DryRun   bool    `json:"dry_run"`
	Deleted  bool    `json:"deleted"`
	RecordID int64   `json:"record_id"`
	Period   string  `json:"period"`
	Status   string  `json:"status"`
	Amount   float64 `json:"amount"`
	Currency string  `json:"currency"`
	Notes    *string `json:"notes"`
	Message  string  `json:"message"`
}

func (t *Toolset) recordDelete(ctx context.Context, _ *mcp.CallToolRequest, input deleteRecordInput) (*mcp.CallToolResult, any, error) {
	if input.RecordID == nil || *input.RecordID <= 0 {
		return toolkit.ToolError("invalid_request", "record_id debe ser mayor que cero",
			"Obtené record_id con pension_records_list.")
	}
	record, err := t.fetchRecord(ctx, *input.RecordID)
	if err != nil {
		return mapRecordAPIError(err)
	}
	if record.Status != "pending" {
		return invalidStatusError(record.Status, "borrar")
	}
	closed, err := t.monthClosed(ctx, record.Year, record.Month)
	if err != nil {
		return toolkit.APIError(err)
	}
	period := fmt.Sprintf("%04d-%02d", record.Year, record.Month)
	if closed {
		return monthClosedError(period)
	}

	dryRun := resolveDryRun(input.DryRun)
	output := deleteRecordOutput{
		DryRun:   dryRun,
		RecordID: record.ID,
		Period:   period,
		Status:   record.Status,
		Amount:   record.Amount,
		Currency: record.Currency,
		Notes:    record.Notes,
	}
	if dryRun {
		output.Message = fmt.Sprintf("Se eliminará el registro pendiente %d de %s por %s.",
			record.ID, period, formatMoney(record.Amount, record.Currency))
		return toolkit.JSONResult(output)
	}
	if !t.cfg.WritesEnabled() {
		return t.writesDisabled()
	}

	if err := t.client.DeleteSupportRecord(ctx, record.ID); err != nil {
		return mapRecordAPIError(err)
	}
	output.Deleted = true
	output.Message = fmt.Sprintf("Registro %d de %s eliminado.", record.ID, period)
	return toolkit.JSONResult(output)
}

type payRecordInput struct {
	RecordID         *int64   `json:"record_id" jsonschema:"ID del registro de pensión (obligatorio, mayor que cero)"`
	PaidAt           *string  `json:"paid_at,omitempty" jsonschema:"Fecha de pago YYYY-MM-DD (default hoy; no puede ser futura)"`
	PaymentMethod    *string  `json:"payment_method,omitempty" jsonschema:"Forma de pago: bank_transfer, cash, check, mobile u other"`
	PaymentReference *string  `json:"payment_reference,omitempty" jsonschema:"Referencia del pago (máximo 255 caracteres)"`
	EvidenceNotes    *string  `json:"evidence_notes,omitempty" jsonschema:"Notas de evidencia del pago (máximo 1000 caracteres)"`
	OriginalAmount   *float64 `json:"original_amount,omitempty" jsonschema:"Monto en la moneda original (mayor que cero; exige original_currency)"`
	OriginalCurrency *string  `json:"original_currency,omitempty" jsonschema:"Moneda original de 3 letras (obligatoria si hay original_amount)"`
	ExchangeRate     *float64 `json:"exchange_rate,omitempty" jsonschema:"Tipo de cambio usado en la conversión (mayor que cero)"`
	DryRun           *bool    `json:"dry_run,omitempty" jsonschema:"Si es true solo previsualiza; por defecto true"`
}

type payRecordOutput struct {
	DryRun           bool       `json:"dry_run"`
	Paid             bool       `json:"paid"`
	Status           string     `json:"status"`
	Record           recordView `json:"record"`
	PaidAt           string     `json:"paid_at,omitempty"`
	PaymentMethod    string     `json:"payment_method,omitempty"`
	PaymentReference string     `json:"payment_reference,omitempty"`
	Message          string     `json:"message"`
}

func (t *Toolset) recordPay(ctx context.Context, _ *mcp.CallToolRequest, input payRecordInput) (*mcp.CallToolResult, any, error) {
	if input.RecordID == nil || *input.RecordID <= 0 {
		return toolkit.ToolError("invalid_request", "record_id debe ser mayor que cero",
			"Obtené record_id con pension_records_list.")
	}
	paidAt, err := t.paidDate(input.PaidAt)
	if err != nil {
		return toolkit.ToolError("invalid_paid_at", err.Error(),
			fmt.Sprintf("Usá YYYY-MM-DD; hoy es %s.", t.today()))
	}
	paymentMethod := ""
	if input.PaymentMethod != nil {
		paymentMethod = strings.ToLower(strings.TrimSpace(*input.PaymentMethod))
		if paymentMethod != "" && !validPaymentMethods[paymentMethod] {
			return toolkit.ToolError("invalid_payment_method",
				fmt.Sprintf("payment_method inválido: %q", *input.PaymentMethod),
				"Usá bank_transfer, cash, check, mobile u other (ver pension_catalogs_list).")
		}
	}
	reference := strings.TrimSpace(stringPtr(input.PaymentReference))
	if len([]rune(reference)) > maxPaymentRef {
		return toolkit.ToolError("invalid_request",
			fmt.Sprintf("payment_reference no puede superar %d caracteres", maxPaymentRef),
			"Acortá la referencia o dejá el campo vacío.")
	}
	evidence := strings.TrimSpace(stringPtr(input.EvidenceNotes))
	if len([]rune(evidence)) > maxEvidenceNotes {
		return toolkit.ToolError("invalid_request",
			fmt.Sprintf("evidence_notes no puede superar %d caracteres", maxEvidenceNotes),
			"Acortá las notas de evidencia.")
	}
	originalCurrency := ""
	if input.OriginalAmount != nil {
		if *input.OriginalAmount <= 0 {
			return toolkit.ToolError("invalid_request", "original_amount debe ser mayor que cero", "")
		}
		if input.OriginalCurrency == nil || strings.TrimSpace(*input.OriginalCurrency) == "" {
			return toolkit.ToolError("invalid_request", "original_amount exige original_currency",
				"Indicá la moneda original de 3 letras, por ejemplo USD.")
		}
	}
	if input.OriginalCurrency != nil && strings.TrimSpace(*input.OriginalCurrency) != "" {
		normalized, err := normalizeCurrencyCode(input.OriginalCurrency)
		if err != nil {
			return toolkit.ToolError("invalid_currency", err.Error(),
				"Usá un código de moneda de 3 letras, por ejemplo USD.")
		}
		originalCurrency = normalized
	}
	if input.ExchangeRate != nil && *input.ExchangeRate <= 0 {
		return toolkit.ToolError("invalid_request", "exchange_rate debe ser mayor que cero", "")
	}

	record, err := t.fetchRecord(ctx, *input.RecordID)
	if err != nil {
		return mapRecordAPIError(err)
	}
	dryRun := resolveDryRun(input.DryRun)
	if record.Status == "paid" {
		view := t.view(*record)
		output := payRecordOutput{
			DryRun:           dryRun,
			Paid:             false,
			Status:           "already_paid",
			Record:           view,
			PaidAt:           formatPaidDate(record.PaidAt),
			PaymentMethod:    stringPtr(record.PaymentMethod),
			PaymentReference: stringPtr(record.PaymentReference),
		}
		if output.PaidAt != "" {
			output.Message = fmt.Sprintf("El registro %d ya estaba pagado el %s.", record.ID, output.PaidAt)
		} else {
			output.Message = fmt.Sprintf("El registro %d ya estaba pagado.", record.ID)
		}
		return toolkit.JSONResult(output)
	}
	if record.Status != "pending" {
		return invalidStatusError(record.Status, "pagar")
	}
	closed, err := t.monthClosed(ctx, record.Year, record.Month)
	if err != nil {
		return toolkit.APIError(err)
	}
	period := fmt.Sprintf("%04d-%02d", record.Year, record.Month)
	if closed {
		return monthClosedError(period)
	}

	output := payRecordOutput{
		DryRun:           dryRun,
		Status:           record.Status,
		Record:           t.view(*record),
		PaidAt:           paidAt,
		PaymentMethod:    paymentMethod,
		PaymentReference: reference,
	}
	if dryRun {
		output.Message = fmt.Sprintf("Se marcará como pagado el registro %d (%s, %s) el %s.",
			record.ID, record.CategoryName, period, paidAt)
		return toolkit.JSONResult(output)
	}
	if !t.cfg.WritesEnabled() {
		return t.writesDisabled()
	}

	paid, err := t.client.PaySupportRecord(ctx, record.ID, api.SupportRecordPayRequest{
		PaidAt:           paidAt,
		PaymentMethod:    paymentMethod,
		PaymentReference: reference,
		EvidenceNotes:    evidence,
		OriginalAmount:   input.OriginalAmount,
		OriginalCurrency: originalCurrency,
		ExchangeRate:     input.ExchangeRate,
	})
	if err != nil {
		return mapRecordAPIError(err)
	}
	output.Paid = true
	output.Status = "paid"
	output.Record = t.view(*paid)
	output.PaidAt = formatPaidDate(paid.PaidAt)
	if output.PaidAt == "" {
		output.PaidAt = paidAt
	}
	output.PaymentMethod = stringPtr(paid.PaymentMethod)
	output.PaymentReference = stringPtr(paid.PaymentReference)
	output.Message = fmt.Sprintf("Registro %d (%s, %s) marcado como pagado el %s.",
		paid.ID, paid.CategoryName, period, output.PaidAt)
	return toolkit.JSONResult(output)
}

var validStatuses = map[string]bool{"pending": true, "paid": true, "rejected": true}

var validPaymentMethods = func() map[string]bool {
	methods := make(map[string]bool, len(paymentMethods))
	for _, method := range paymentMethods {
		methods[method.Value] = true
	}
	return methods
}()

// periodOf resuelve un período YYYY-MM con el rango del servicio (2000–2100).
func (t *Toolset) periodOf(raw *string) (int, int, error) {
	if raw == nil || strings.TrimSpace(*raw) == "" {
		year, month := toolkit.CurrentPeriod(t.cfg.Location)
		return year, month, nil
	}
	year, month, err := toolkit.Period(*raw)
	if err != nil {
		return 0, 0, err
	}
	if year < 2000 || year > 2100 {
		return 0, 0, fmt.Errorf("el año debe estar entre 2000 y 2100")
	}
	return year, month, nil
}

// today devuelve la fecha actual en la zona configurada.
func (t *Toolset) today() string {
	now := time.Now()
	if t.now != nil {
		now = t.now()
	}
	if t.cfg.Location != nil {
		now = now.In(t.cfg.Location)
	}
	return now.Format(periodLayoutShort)
}

// paidDate valida paid_at (YYYY-MM-DD, no futuro) con default hoy.
func (t *Toolset) paidDate(raw *string) (string, error) {
	today := t.today()
	todayDate, err := time.ParseInLocation(periodLayoutShort, today, t.cfg.Location)
	if err != nil {
		return "", fmt.Errorf("no se pudo resolver la fecha de hoy")
	}
	if raw == nil || strings.TrimSpace(*raw) == "" {
		return today, nil
	}
	value := strings.TrimSpace(*raw)
	parsed, err := time.ParseInLocation(periodLayoutShort, value, t.cfg.Location)
	if err != nil {
		return "", fmt.Errorf("paid_at debe tener formato YYYY-MM-DD")
	}
	if parsed.After(todayDate) {
		return "", fmt.Errorf("paid_at no puede ser una fecha futura")
	}
	return value, nil
}

func (t *Toolset) listRecords(ctx context.Context, year, month int, childID int64) ([]api.SupportRecord, error) {
	path := fmt.Sprintf("/api/pension/records?year=%d&month=%d", year, month)
	if childID > 0 {
		path += fmt.Sprintf("&child_id=%d", childID)
	}
	var records []api.SupportRecord
	if err := t.client.ReadJSON(ctx, path, &records); err != nil {
		return nil, err
	}
	return records, nil
}

func (t *Toolset) fetchRecord(ctx context.Context, id int64) (*api.SupportRecord, error) {
	var record api.SupportRecord
	if err := t.client.ReadJSON(ctx, fmt.Sprintf("/api/pension/records/%d", id), &record); err != nil {
		return nil, err
	}
	return &record, nil
}

func (t *Toolset) monthClosed(ctx context.Context, year, month int) (bool, error) {
	var closing struct {
		Closed bool `json:"closed"`
	}
	if err := t.client.ReadJSON(ctx, fmt.Sprintf("/api/pension/closing/%d/%d", year, month), &closing); err != nil {
		return false, err
	}
	return closing.Closed, nil
}

func (t *Toolset) writesDisabled() (*mcp.CallToolResult, any, error) {
	hint := "Definí P40LA_MCP_ALLOW_WRITES=true o repetí con dry_run=true para previsualizar."
	if t.cfg.IsHTTP() {
		hint = "Definí P40LA_MCP_ALLOW_WRITES=true y P40LA_MCP_REMOTE_WRITES=true, o repetí con dry_run=true para previsualizar."
	}
	return toolkit.ToolError("writes_disabled",
		"Las escrituras están deshabilitadas en este servidor MCP.", hint)
}

func monthClosedError(period string) (*mcp.CallToolResult, any, error) {
	return toolkit.ToolError("month_closed",
		fmt.Sprintf("el mes %s está cerrado y no puede modificarse", period),
		"Reabrí el mes desde la web antes de modificar registros.")
}

func invalidStatusError(status, action string) (*mcp.CallToolResult, any, error) {
	return toolkit.ToolError("invalid_status",
		fmt.Sprintf("no se puede %s un registro en estado %s", action, status),
		"Solo los registros pendientes se editan, pagan o borran por MCP; reactivá el registro desde la web.")
}

// mapRecordAPIError traduce errores del backend a códigos accionables.
func mapRecordAPIError(err error) (*mcp.CallToolResult, any, error) {
	var apiErr *api.APIError
	if errors.As(err, &apiErr) {
		switch apiErr.Code {
		case "not_found":
			return toolkit.ToolError(apiErr.Code, apiErr.Message,
				"Verificá record_id con pension_records_list o pension_records_get.")
		case "invalid_status":
			return toolkit.ToolError(apiErr.Code, apiErr.Message,
				"Solo los registros pendientes se editan, pagan o borran por MCP; reactivá el registro desde la web.")
		case "duplicate_record":
			return toolkit.ToolError(apiErr.Code, apiErr.Message,
				"Ya existe un registro para ese hijo, categoría y período; usá pension_records_list o pension_records_get.")
		case "invalid_child":
			return toolkit.ToolError(apiErr.Code, apiErr.Message,
				"Obtené un child_id válido con pension_catalogs_list.")
		case "invalid_category":
			return toolkit.ToolError(apiErr.Code, apiErr.Message,
				"Obtené un pension_category_id válido con pension_catalogs_list.")
		case "month_closed":
			return toolkit.ToolError(apiErr.Code, apiErr.Message,
				"El mes está cerrado; reabrilo desde la web antes de modificar registros.")
		}
	}
	return toolkit.APIError(err)
}

// normalizeCurrencyCode valida y normaliza una moneda de 3 letras ASCII.
func normalizeCurrencyCode(raw *string) (string, error) {
	code := "NIO"
	if raw != nil && strings.TrimSpace(*raw) != "" {
		code = strings.ToUpper(strings.TrimSpace(*raw))
	}
	if len(code) != 3 {
		return "", fmt.Errorf("la moneda debe tener 3 letras")
	}
	for _, r := range code {
		if r < 'A' || r > 'Z' {
			return "", fmt.Errorf("la moneda debe tener 3 letras ASCII")
		}
	}
	return code, nil
}

func resolveDryRun(raw *bool) bool {
	if raw == nil {
		return true
	}
	return *raw
}

func stringPtr(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func formatPaidDate(value *time.Time) string {
	if value == nil {
		return ""
	}
	return value.Format(periodLayoutShort)
}

func formatMoney(amount float64, currency string) string {
	formatted := fmt.Sprintf("%.2f", amount)
	if currency == "" {
		return formatted
	}
	return formatted + " " + currency
}
