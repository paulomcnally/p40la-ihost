// Package entities implementa las tools MCP de alta de hogares, instituciones,
// bancos y servicios (SPEC-146).
package entities

import (
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/paulomcnally/p40la-ihost/internal/mcp/api"
	"github.com/paulomcnally/p40la-ihost/internal/mcp/config"
	"github.com/paulomcnally/p40la-ihost/internal/mcp/tools/toolkit"
)

// Toolset agrupa las dependencias de las tools de entidades.
type Toolset struct {
	client       api.API
	residentials api.ResidentialAPI
	cfg          config.Config
}

// New crea un Toolset. Si el cliente implementa ResidentialAPI, las tools de
// hogares y servicios pueden resolver residenciales (SPEC-180).
func New(client api.API, cfg config.Config) *Toolset {
	t := &Toolset{client: client, cfg: cfg}
	if residentials, ok := client.(api.ResidentialAPI); ok {
		t.residentials = residentials
	}
	return t
}

// Register monta las cuatro tools de alta en el servidor MCP.
func Register(server *mcp.Server, client api.API, cfg config.Config) {
	New(client, cfg).Register(server)
}

// Register monta las tools del Toolset.
func (t *Toolset) Register(server *mcp.Server) {
	destructive := true
	openWorld := false
	idempotent := true

	mcp.AddTool(server, &mcp.Tool{
		Name: "homes_create",
		Description: "Crea un hogar. Requiere name; address, usage y residential/residential_id son opcionales. " +
			"usage: rental (default), inhabited o unused. " +
			"residential permite asociarlo a un residencial por nombre o ID. " +
			"Si ya existe un hogar con el mismo nombre devuelve already_exists con el id existente.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: &destructive, OpenWorldHint: &openWorld},
	}, t.homesCreate)

	mcp.AddTool(server, &mcp.Tool{
		Name: "homes_update",
		Description: "Edita un hogar existente. Identificalo con home_id o home (nombre); si vienen ambos gana home_id. " +
			"name, address, usage y residential/residential_id son opcionales: lo que se omite conserva su valor actual. " +
			"clear_residential=true desasocia el residencial. " +
			"address vacío limpia la dirección. usage acepta rental, inhabited o unused. " +
			"No se puede cambiar el uso fuera de rental si hay un contrato o reserva activa " +
			"(home_has_active_rental). Si el nombre nuevo ya existe en otro hogar devuelve already_exists. " +
			"Devuelve el hogar actualizado.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: &destructive, IdempotentHint: idempotent, OpenWorldHint: &openWorld},
	}, t.homesUpdate)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "homes_get",
		Description: "Devuelve un hogar por home_id o home (nombre), con su residencial cuando lo tiene. Solo lectura.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: &openWorld},
	}, t.homesGet)

	mcp.AddTool(server, &mcp.Tool{
		Name: "homes_delete",
		Description: "Elimina lógicamente un hogar. Requiere home_id o home. dry_run viene activado por defecto; " +
			"con false exige P40LA_MCP_ALLOW_WRITES. No borra sus servicios ni historial.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: &destructive, OpenWorldHint: &openWorld},
	}, t.homesDelete)

	mcp.AddTool(server, &mcp.Tool{
		Name: "institutions_create",
		Description: "Crea una institución/proveedor. Requiere name; category_id o category son opcionales. " +
			"category acepta la clave o el nombre de la categoría. Para gasolineras usá category=gas_station " +
			"y scope=auto (si se omite, se asume auto); home/both se rechazan. " +
			"Si ya existe una institución con el mismo nombre devuelve already_exists.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: &destructive, OpenWorldHint: &openWorld},
	}, t.institutionsCreate)

	mcp.AddTool(server, &mcp.Tool{
		Name: "institutions_update",
		Description: "Edita una institución existente. Requiere institution_id; name, category/category_id y scope son opcionales " +
			"y lo omitido conserva su valor actual. scope: home, auto o both; una institución gas_station exige auto. " +
			"Devuelve la institución actualizada.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: &destructive, IdempotentHint: idempotent, OpenWorldHint: &openWorld},
	}, t.institutionsUpdate)

	mcp.AddTool(server, &mcp.Tool{
		Name: "institutions_delete",
		Description: "Elimina una institución. Requiere institution_id. dry_run viene activado por defecto; con false exige " +
			"P40LA_MCP_ALLOW_WRITES. Si tiene servicios u otros registros asociados, la API rechaza la eliminación.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: &destructive, OpenWorldHint: &openWorld},
	}, t.institutionsDelete)

	mcp.AddTool(server, &mcp.Tool{
		Name: "banks_create",
		Description: "Crea un banco. Requiere name; short_code, country ISO-2, notes y active son opcionales. " +
			"Si ya existe un banco con el mismo nombre devuelve already_exists.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: &destructive, OpenWorldHint: &openWorld},
	}, t.banksCreate)

	mcp.AddTool(server, &mcp.Tool{
		Name: "entities_search",
		Description: "Busca servicios, hogares, bancos o instituciones por nombre y devuelve sus IDs. " +
			"No distingue mayúsculas ni acentos; ordena exacto, prefijo y contenido. " +
			"entity: service, home, bank, institution o residential. query vacía lista las primeras entidades. " +
			"Para service, home/home_id filtra por hogar. Solo lectura.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: &openWorld},
	}, t.entitiesSearch)

	mcp.AddTool(server, &mcp.Tool{
		Name: "services_create",
		Description: "Crea un servicio. Requiere name y un hogar (home o home_id) y una moneda (currency o currency_id). " +
			"institution/institution_id, frequency, suggested_amount, icon_key, billing_type, billing_day, active, " +
			"auto_generate, is_recurring, start_date, end_date y residential/residential_id son opcionales. " +
			"Con active=true (default) el backend genera la factura del período actual. " +
			"Si ya existe un servicio con el mismo nombre en el hogar devuelve already_exists.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: &destructive, OpenWorldHint: &openWorld},
	}, t.servicesCreate)

	mcp.AddTool(server, &mcp.Tool{
		Name: "services_update",
		Description: "Edita un servicio existente. Requiere service_id; los campos omitidos conservan su valor actual. " +
			"Permite cambiar el destino con scope (home|auto) y home/home_id o auto/auto_id. " +
			"Si cambia el ámbito y hay facturas, exige confirm_scope_change=true; puede devolver " +
			"scope_change_requires_confirmation, service_has_multiple_autos o auto_mismatch. " +
			"residential/residential_id solo aplica a scope=home y debe coincidir con el residencial de la casa. " +
			"El bloque policy solo aplica a scope=auto. Devuelve el servicio actualizado.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: &destructive, IdempotentHint: idempotent, OpenWorldHint: &openWorld},
	}, t.servicesUpdate)

	mcp.AddTool(server, &mcp.Tool{
		Name: "services_delete",
		Description: "Elimina lógicamente un servicio. Requiere service_id. dry_run viene activado por defecto; con false " +
			"exige P40LA_MCP_ALLOW_WRITES. Devuelve el servicio previsualizado o el resultado del borrado.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: &destructive, OpenWorldHint: &openWorld},
	}, t.servicesDelete)
}

// checkWrites aplica la compuerta de escritura antes de cualquier llamada.
func (t *Toolset) checkWrites() (*mcp.CallToolResult, any, error) {
	if t.cfg.WritesEnabled() {
		return nil, nil, nil
	}
	hint := "Definí P40LA_MCP_ALLOW_WRITES=true para ejecutar cambios."
	if t.cfg.IsHTTP() {
		hint = "Definí P40LA_MCP_ALLOW_WRITES=true y P40LA_MCP_REMOTE_WRITES=true para ejecutar altas."
	}
	return toolkit.ToolError("writes_disabled", "Las escrituras están deshabilitadas en este servidor MCP.", hint)
}
