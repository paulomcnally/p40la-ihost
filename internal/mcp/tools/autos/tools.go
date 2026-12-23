// Package autos implementa las tools MCP de autos, mantenimientos,
// inspecciones y seguros de p40la-ihost.
package autos

import (
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/paulomcnally/p40la-ihost/internal/mcp/api"
	"github.com/paulomcnally/p40la-ihost/internal/mcp/config"
)

// Toolset agrupa las dependencias de las tools de autos.
type Toolset struct {
	client api.AutosAPI
	cfg    config.Config
	now    func() time.Time
}

// New crea un Toolset con el reloj real.
func New(client api.AutosAPI, cfg config.Config) *Toolset {
	if cfg.Location == nil {
		cfg.Location = time.Local
	}
	return &Toolset{client: client, cfg: cfg, now: time.Now}
}

// Register monta las tools de autos en el servidor MCP.
func Register(server *mcp.Server, client api.AutosAPI, cfg config.Config) {
	New(client, cfg).Register(server)
}

// Register monta las tools del Toolset.
func (t *Toolset) Register(server *mcp.Server) {
	destructive := false
	openWorld := false
	idempotent := true
	notIdempotent := false

	mcp.AddTool(server, &mcp.Tool{
		Name: "auto_rentals_list",
		Description: "Lista los alquileres diarios de un auto: rango inclusivo, monto por día, moneda, estado, " +
			"inquilino, días y total calculado. Solo lectura.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: &openWorld},
	}, t.autoRentalsList)

	mcp.AddTool(server, &mcp.Tool{
		Name: "auto_rentals_create",
		Description: "Crea un alquiler diario de un auto. Requiere auto_id, start_date, end_date (inclusivo), " +
			"daily_amount y currency_id; status es pending (default) o paid, tenant y notes son opcionales. " +
			"dry_run viene activado por defecto; con false exige P40LA_MCP_ALLOW_WRITES.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: &destructive, OpenWorldHint: &openWorld},
	}, t.autoRentalsCreate)

	mcp.AddTool(server, &mcp.Tool{
		Name: "auto_rentals_update",
		Description: "Edita un alquiler diario existente. Requiere auto_id y rental_id; los campos omitidos conservan " +
			"su valor actual. dry_run viene activado por defecto; con false exige P40LA_MCP_ALLOW_WRITES.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: &destructive, IdempotentHint: idempotent, OpenWorldHint: &openWorld},
	}, t.autoRentalsUpdate)

	mcp.AddTool(server, &mcp.Tool{
		Name: "auto_rentals_delete",
		Description: "Elimina un alquiler diario. Requiere auto_id y rental_id. dry_run viene activado por defecto; " +
			"con false exige P40LA_MCP_ALLOW_WRITES.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: &destructive, OpenWorldHint: &openWorld},
	}, t.autoRentalsDelete)

	mcp.AddTool(server, &mcp.Tool{
		Name: "autos_finance_summary",
		Description: "Resume por auto los ingresos de alquileres diarios (prorrateados por día), los gastos de " +
			"servicios auto, el neto y los pendientes del mes. year y month son opcionales (default: mes actual). Solo lectura.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: &openWorld},
	}, t.autosFinanceSummary)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "autos_list",
		Description: "Lista los autos registrados. Permite filtrar por texto en marca, modelo, placa o VIN, o pedir un auto por ID; cada auto incluye fuel_bars cuando está configurado. Solo lectura; no modifica datos.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: &openWorld},
	}, t.list)

	mcp.AddTool(server, &mcp.Tool{
		Name: "autos_create",
		Description: "Crea un auto con año, marca, modelo, color, ícono, tipo de combustible opcional (gasoline, diesel o electric), " +
			"fuel_bars opcional (barras del indicador de combustible, entero 2 a 20; solo car y motorcycle no eléctricos) " +
			"y datos opcionales de motor, chasis, VIN y placa. " +
			"dry_run viene activado por defecto; para escribir se requiere P40LA_MCP_ALLOW_WRITES=true. " +
			"Mostrá el resumen al usuario y pedí confirmación antes de ejecutar con dry_run=false.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: &destructive, IdempotentHint: notIdempotent, OpenWorldHint: &openWorld},
	}, t.create)

	mcp.AddTool(server, &mcp.Tool{
		Name: "autos_update",
		Description: "Actualiza los datos de un auto existente, incluido fuel_type (gasoline, diesel o electric) y fuel_bars " +
			"(barras del indicador de combustible, entero 2 a 20; si se omite conserva la actual y clear_fuel_bars=true la limpia). " +
			"PUT reemplaza el registro, por eso se envían todos los campos; " +
			"motor, chasis, VIN, placa e ícono pueden ir vacíos. " +
			"dry_run viene activado por defecto; para escribir se requiere P40LA_MCP_ALLOW_WRITES=true.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: &destructive, IdempotentHint: idempotent, OpenWorldHint: &openWorld},
	}, t.update)

	destructiveDelete := true
	mcp.AddTool(server, &mcp.Tool{
		Name: "autos_delete",
		Description: "Elimina un vehículo y su historial (mantenimientos, inspecciones, cargas, registros de kilometraje y reclamos). " +
			"Requiere auto_id. Con pólizas o alquileres asociados devuelve auto_has_dependencies (409). " +
			"dry_run viene activado por defecto y la vista previa advierte qué historial se arrastra; para borrar se " +
			"requiere dry_run=false y P40LA_MCP_ALLOW_WRITES=true.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: &destructiveDelete, OpenWorldHint: &openWorld},
	}, t.deleteAuto)

	mcp.AddTool(server, &mcp.Tool{
		Name: "autos_maintenance_register",
		Description: "Registra un mantenimiento de un auto con fecha, kilometraje, taller, moneda y descripción; " +
			"acepta líneas opcionales de mano de obra e insumos y un claim_id opcional de un reclamo aprobado. " +
			"dry_run viene activado por defecto; para escribir se requiere P40LA_MCP_ALLOW_WRITES=true.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: &destructive, IdempotentHint: notIdempotent, OpenWorldHint: &openWorld},
	}, t.maintenanceRegister)

	mcp.AddTool(server, &mcp.Tool{
		Name: "auto_maintenances_list",
		Description: "Lista los mantenimientos (reparaciones) de un auto con fecha, kilometraje, taller, moneda, " +
			"mano de obra, insumos, total y el reclamo vinculado si existe. Solo lectura.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: &openWorld},
	}, t.autoMaintenancesList)

	mcp.AddTool(server, &mcp.Tool{
		Name: "auto_maintenances_get",
		Description: "Devuelve un mantenimiento con sus líneas de mano de obra e insumos, costos y el reclamo " +
			"vinculado. Requiere auto_id y maintenance_id. Solo lectura.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: &openWorld},
	}, t.autoMaintenancesGet)

	mcp.AddTool(server, &mcp.Tool{
		Name: "auto_maintenances_update",
		Description: "Edita un mantenimiento con merge parcial: fecha, kilometraje, taller, descripción, moneda y " +
			"claim_id (0 para desasociar). Requiere auto_id y maintenance_id. dry_run viene activado por defecto; " +
			"con false exige P40LA_MCP_ALLOW_WRITES.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: &destructive, IdempotentHint: idempotent, OpenWorldHint: &openWorld},
	}, t.autoMaintenancesUpdate)

	mcp.AddTool(server, &mcp.Tool{
		Name: "auto_maintenances_delete",
		Description: "Elimina un mantenimiento y sus líneas. Requiere auto_id y maintenance_id. dry_run viene " +
			"activado por defecto; con false exige P40LA_MCP_ALLOW_WRITES.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: &destructive, OpenWorldHint: &openWorld},
	}, t.autoMaintenancesDelete)

	mcp.AddTool(server, &mcp.Tool{
		Name: "auto_claims_list",
		Description: "Lista los reclamos de seguro de un auto con estado, cobertura, póliza, aseguradora, fechas, " +
			"montos y cantidad de reparaciones. Solo lectura.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: &openWorld},
	}, t.autoClaimsList)

	mcp.AddTool(server, &mcp.Tool{
		Name: "auto_claims_get",
		Description: "Devuelve un reclamo con sus reparaciones asociadas y los totales de mano de obra, insumos y " +
			"total por moneda. Requiere auto_id y claim_id. Solo lectura.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: &openWorld},
	}, t.autoClaimsGet)

	mcp.AddTool(server, &mcp.Tool{
		Name: "auto_claims_create",
		Description: "Presenta un reclamo contra una póliza del auto. Requiere auto_id, service_id, occurred_on, " +
			"submitted_on y description; la cobertura se copia de la póliza. claim_number y montos son opcionales. " +
			"El estado inicial es in_progress (En progreso) y no se envía. " +
			"dry_run viene activado por defecto; con false exige P40LA_MCP_ALLOW_WRITES.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: &destructive, IdempotentHint: notIdempotent, OpenWorldHint: &openWorld},
	}, t.autoClaimsCreate)

	mcp.AddTool(server, &mcp.Tool{
		Name: "auto_claims_update",
		Description: "Edita un reclamo con merge parcial: número, fechas, descripción, estado, montos, moneda y " +
			"notas. Los estados son in_progress, cancelled y approved; al aprobar o cancelar exige resolved_on. " +
			"Requiere auto_id y claim_id. dry_run viene activado por defecto; con false exige P40LA_MCP_ALLOW_WRITES.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: &destructive, IdempotentHint: idempotent, OpenWorldHint: &openWorld},
	}, t.autoClaimsUpdate)

	mcp.AddTool(server, &mcp.Tool{
		Name: "auto_claims_delete",
		Description: "Elimina un reclamo. Falla con claim_has_repairs si tiene reparaciones asociadas. Requiere " +
			"auto_id y claim_id. dry_run viene activado por defecto; con false exige P40LA_MCP_ALLOW_WRITES.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: &destructive, OpenWorldHint: &openWorld},
	}, t.autoClaimsDelete)

	t.registerClaimEvents(server)

	mcp.AddTool(server, &mcp.Tool{
		Name: "autos_inspection_register",
		Description: "Registra una inspección mecánica de un auto con fecha, año del ciclo, centro de inspección, resultado y notas. " +
			"dry_run viene activado por defecto; para escribir se requiere P40LA_MCP_ALLOW_WRITES=true.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: &destructive, IdempotentHint: notIdempotent, OpenWorldHint: &openWorld},
	}, t.inspectionRegister)

	mcp.AddTool(server, &mcp.Tool{
		Name: "auto_inspections_ignore",
		Description: "Marca un año de inspección como atendido/ignorado, sin fecha, centro, costo ni moneda; " +
			"el año deja de figurar como pendiente y el cronograma se recalcula. Requiere auto_id e inspection_year; " +
			"reason es opcional. dry_run viene activado por defecto; para escribir se requiere P40LA_MCP_ALLOW_WRITES=true.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: &destructive, IdempotentHint: notIdempotent, OpenWorldHint: &openWorld},
	}, t.inspectionIgnore)

	mcp.AddTool(server, &mcp.Tool{
		Name: "auto_inspections_list",
		Description: "Lista las inspecciones mecánicas de un auto con su cronograma, resultado, institución, " +
			"costo y moneda. Solo lectura.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: &openWorld},
	}, t.autoInspectionsList)

	mcp.AddTool(server, &mcp.Tool{
		Name: "auto_inspections_update",
		Description: "Edita una inspección existente con merge parcial: fecha, año, centro, resultado, notas, " +
			"costo y moneda. Requiere auto_id e inspection_id. dry_run viene activado por defecto; con false " +
			"exige P40LA_MCP_ALLOW_WRITES.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: &destructive, IdempotentHint: idempotent, OpenWorldHint: &openWorld},
	}, t.autoInspectionsUpdate)

	mcp.AddTool(server, &mcp.Tool{
		Name: "auto_inspections_delete",
		Description: "Elimina una inspección y sus adjuntos. Requiere auto_id e inspection_id. dry_run viene " +
			"activado por defecto; con false exige P40LA_MCP_ALLOW_WRITES.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: &destructive, OpenWorldHint: &openWorld},
	}, t.autoInspectionsDelete)

	mcp.AddTool(server, &mcp.Tool{
		Name: "autos_insurance_register",
		Description: "Asocia un seguro a un auto con servicio, tipo de cobertura, póliza, número de aseguradora y certificado opcional. " +
			"Verifica que el servicio esté disponible para el auto. " +
			"dry_run viene activado por defecto; para escribir se requiere P40LA_MCP_ALLOW_WRITES=true.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: &destructive, IdempotentHint: notIdempotent, OpenWorldHint: &openWorld},
	}, t.insuranceRegister)

	mcp.AddTool(server, &mcp.Tool{
		Name: "auto_fuel_logs_list",
		Description: "Lista las cargas de combustible de un auto con fecha, litros o galones, monto, moneda, " +
			"gasolinera (institution_id e institution_name) y tipo de combustible. Solo lectura.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: &openWorld},
	}, t.fuelLogsList)

	mcp.AddTool(server, &mcp.Tool{
		Name: "auto_fuel_logs_create",
		Description: "Registra una carga de combustible. Requiere auto_id, filled_on, quantity, unit (liters|gallons), " +
			"amount, currency_id e institution_id de una gasolinera (categoría gas_station). fuel_type es opcional " +
			"y por defecto toma el del auto. dry_run viene activado por defecto; con false exige P40LA_MCP_ALLOW_WRITES.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: &destructive, IdempotentHint: notIdempotent, OpenWorldHint: &openWorld},
	}, t.fuelLogsCreate)

	mcp.AddTool(server, &mcp.Tool{
		Name: "auto_fuel_logs_update",
		Description: "Edita una carga de combustible existente con merge parcial. Requiere auto_id y log_id; " +
			"los campos omitidos conservan su valor. institution_id debe ser una gasolinera si se cambia. " +
			"dry_run viene activado por defecto; con false exige P40LA_MCP_ALLOW_WRITES.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: &destructive, IdempotentHint: idempotent, OpenWorldHint: &openWorld},
	}, t.fuelLogsUpdate)

	mcp.AddTool(server, &mcp.Tool{
		Name: "auto_fuel_logs_delete",
		Description: "Elimina una carga de combustible. Requiere auto_id y log_id. dry_run viene activado por defecto; " +
			"con false exige P40LA_MCP_ALLOW_WRITES.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: &destructive, OpenWorldHint: &openWorld},
	}, t.fuelLogsDelete)

	mcp.AddTool(server, &mcp.Tool{
		Name: "auto_mileage_logs_list",
		Description: "Lista los registros de kilometraje de un auto con fecha y hora, kilometraje, nivel de combustible " +
			"en barras (fuel_level), porcentaje derivado (fuel_percent) y comentario opcional (note). Si se indica log_id " +
			"devuelve solo ese registro. Solo lectura.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: &openWorld},
	}, t.mileageLogsList)

	mcp.AddTool(server, &mcp.Tool{
		Name: "auto_mileage_logs_create",
		Description: "Registra el kilometraje de un auto con auto_id, mileage (entero mayor que cero), recorded_at " +
			"(fecha y hora local YYYY-MM-DDTHH:MM), note opcional (comentario de hasta 1000 caracteres) y fuel_level " +
			"opcional en barras, de 1 a fuel_bars en medias barras (por ejemplo 4.5 entre la barra 4 y 5); fuel_level es " +
			"obligatorio si el auto tiene fuel_bars configurado. Un kilometraje no puede ser inferior a un registro " +
			"anterior. dry_run viene activado por defecto; con false exige P40LA_MCP_ALLOW_WRITES.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: &destructive, IdempotentHint: notIdempotent, OpenWorldHint: &openWorld},
	}, t.mileageLogsCreate)

	mcp.AddTool(server, &mcp.Tool{
		Name: "auto_mileage_logs_update",
		Description: "Edita un registro de kilometraje con merge parcial: mileage, recorded_at, fuel_level en barras " +
			"(de 1 a fuel_bars en medias barras; si se omite conserva el actual) y note (comentario opcional; si se omite " +
			"conserva el actual y una cadena vacía lo borra). Requiere auto_id y log_id; los campos omitidos conservan su " +
			"valor y se revalidan el orden y el rango de combustible. dry_run viene activado por defecto; con false exige " +
			"P40LA_MCP_ALLOW_WRITES.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: &destructive, IdempotentHint: idempotent, OpenWorldHint: &openWorld},
	}, t.mileageLogsUpdate)

	mcp.AddTool(server, &mcp.Tool{
		Name: "auto_mileage_logs_delete",
		Description: "Elimina un registro de kilometraje. Requiere auto_id y log_id. dry_run viene activado por defecto; " +
			"con false exige P40LA_MCP_ALLOW_WRITES.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: &destructive, OpenWorldHint: &openWorld},
	}, t.mileageLogsDelete)
}

// writeMode resuelve dry_run (default true) y aplica la compuerta de escritura.
func (t *Toolset) writeMode(requested *bool) (bool, *mcp.CallToolResult, any) {
	dryRun := true
	if requested != nil {
		dryRun = *requested
	}
	if !dryRun && !t.cfg.WritesEnabled() {
		hint := "Definí P40LA_MCP_ALLOW_WRITES=true o repetí con dry_run=true para previsualizar."
		if t.cfg.IsHTTP() {
			hint = "Definí P40LA_MCP_ALLOW_WRITES=true y P40LA_MCP_REMOTE_WRITES=true, o repetí con dry_run=true para previsualizar."
		}
		result, output, _ := toolError("writes_disabled",
			"Las escrituras están deshabilitadas en este servidor MCP.",
			hint)
		return false, result, output
	}
	return dryRun, nil, nil
}

// today devuelve la fecha actual en la zona configurada, sin hora.
func (t *Toolset) today() string {
	return t.now().In(t.cfg.Location).Format("2006-01-02")
}
