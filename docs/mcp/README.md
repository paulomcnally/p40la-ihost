---
title: "MCP de p40la-ihost"
sidebar_position: 1
description: "Servidor MCP y tools para operar p40la-ihost desde agentes"
---

# MCP de p40la-ihost

`p40la-mcp` es un servidor [Model Context Protocol](https://modelcontextprotocol.io/) escrito en Go que expone tools para operar p40la-ihost desde un agente (OpenCode, Claude Desktop, claude.ai u otro cliente MCP). Usa la **API HTTP** del sistema con una **API key global**; no accede a SQLite ni al volumen de datos.

El binario tiene dos transportes con el mismo catálogo de tools:

| Modo | Transporte | Cliente | Exposición |
|---|---|---|---|
| Local (default) | `stdio` | OpenCode, Claude Code y Claude Desktop local | Ninguna |
| Remoto | Streamable HTTP en `/mcp` | claude.ai, Claude móvil, Cowork | HTTPS 443 vía Tailscale Funnel + OAuth 2.1 |

El modo remoto está pensado para conectores que Anthropic ejecuta desde su infraestructura: exige HTTPS público, OAuth 2.1 y una contraseña de administración. El modo local no necesita nada de eso. Ver [http.md](http.md), [oauth.md](oauth.md) y [funnel.md](funnel.md).

El catálogo tiene **135 tools**: 56 de lectura y 79 de escritura. Cubre facturas de servicios, autos, entidades base, banca y, desde SPEC-154, pensión, alquileres, deudas, estados de cuenta, reparaciones del hogar, automatizaciones, alertas y configuración; SPEC-155 suma el registro de mano de obra e insumos de esas reparaciones, SPEC-156 la edición de hogares, SPEC-157 el alta de la reparación vacía y el movimiento de líneas entre reparaciones, SPEC-159 el detalle de una reparación, la edición de la cabecera y de cada línea y el borrado de líneas, SPEC-163 el toolset de presupuesto, SPEC-165 el toolset de reportes de vivienda, ampliado con evidencia (fotos y videos) por MCP, SPEC-167 el CRUD de servicios e instituciones, los alquileres diarios, las finanzas por auto y el costo de las inspecciones mecánicas con sus tools `auto_inspections_list`, `auto_inspections_update` y `auto_inspections_delete`, SPEC-169 la omisión de años de inspección con `auto_inspections_ignore`, SPEC-175 el tipo de combustible y las cargas de combustible con `auto_fuel_logs_list`, `auto_fuel_logs_create`, `auto_fuel_logs_update` y `auto_fuel_logs_delete`, SPEC-176 la referencia de documento (`document_ref`), el detalle de una transacción y su edición y borrado con `budget_transactions_get`, `budget_transactions_update` y `budget_transactions_delete`, SPEC-177 el pago de cuotas de deuda con `debt_bills_pay`, que convierte al toolset de deudas en lectura + escritura, SPEC-178 la edición de la referencia de pago de una cuota pagada con `debt_bills_payment_reference_update`, SPEC-185 la corrección de la fecha de pago de una cuota pagada con `debt_bills_payment_date_update` y SPEC-179 los registros de pensión con `pension_records_create`, `pension_records_list`, `pension_records_get`, `pension_records_update`, `pension_records_delete` y `pension_records_pay`, que convierten al toolset de pensión en lectura + escritura y amplían `pension_catalogs_list` con `payment_methods`, SPEC-182 el resumen financiero de pensión por rango con `pension_finance_summary`, y SPEC-180 los residenciales y gastos comunes con `residentials_*`, `residential_expenses_*`, `homes_get` y `homes_delete`, y SPEC-183 el inventario de dispositivos por vivienda, con `home_device_type_list`, `home_device_list`, `home_device_get`, `home_device_create`, `home_device_update`, `home_device_delete`, `home_device_status` y `home_device_type_create`, y SPEC-187 los reclamos de seguros de vehículos (`auto_claims_*`) con el vínculo a reparaciones (`auto_maintenances_*` y `claim_id` en `autos_maintenance_register`), y SPEC-189 el historial cronológico de cada reclamo con su evidencia (`auto_claim_events_*` y `auto_claim_event_attachment_*`), y SPEC-191 la clasificación de vehículos con `vehicle_type` (`car`, `motorcycle`, `bicycle`, `e_scooter` u `other`) y el borrado de un vehículo con su historial mediante `autos_delete`, y SPEC-192 el kilometraje con nivel de combustible: `fuel_bars` en `autos_list`/`autos_create`/`autos_update` (`clear_fuel_bars` en la edición) y el CRUD `auto_mileage_logs_list`, `auto_mileage_logs_create`, `auto_mileage_logs_update` y `auto_mileage_logs_delete`, ampliado por SPEC-193 con el comentario opcional `note` (la foto es solo UI/HTTP y no suma tools). Las **20 tools originales** son:

| Tool | Tipo | Qué hace |
|---|---|---|
| `bills_list` | lectura | Lista facturas de un servicio con filtros de período y estado |
| `entities_search` | lectura | Busca hogares, servicios, bancos o instituciones por nombre y devuelve sus IDs; filtra servicios e instituciones por ámbito |
| `autos_list` | lectura | Lista y filtra autos por marca, modelo, placa o VIN, o pide uno por ID |
| `bills_generate` | escritura | Genera facturas de un rango de meses (por ejemplo, enero a la fecha) |
| `bills_pay` | escritura | Paga una factura, un mes, un rango o todas las pendientes hasta una fecha |
| `autos_create` | escritura | Crea un auto |
| `autos_update` | escritura | Reemplaza los datos de un auto existente |
| `autos_maintenance_register` | escritura | Registra un mantenimiento y sus líneas de mano de obra e insumos |
| `autos_inspection_register` | escritura | Registra una inspección mecánica y devuelve el cronograma |
| `autos_insurance_register` | escritura | Asocia un servicio de seguro a un auto |
| `homes_create` | escritura | Crea un hogar con nombre, dirección y uso |
| `institutions_create` | escritura | Crea una institución o proveedor, resuelve su categoría y declara su visibilidad (`home`, `auto` o `both`) |
| `banks_create` | escritura | Crea un banco con código corto, país y estado |
| `services_create` | escritura | Crea un servicio en una casa o en un auto, con moneda e institución por nombre o ID; acepta una póliza opcional para autos |
| `bank_accounts_search` | lectura | Busca cuentas bancarias por alias, número, beneficiario o banco |
| `bank_accounts_create` | escritura | Crea una cuenta bancaria y resuelve el banco y la moneda |
| `bank_accounts_update` | escritura | Edita una cuenta existente sin cambiar el banco |
| `credit_cards_search` | lectura | Busca tarjetas por alias, últimos cuatro dígitos, titular o banco |
| `credit_cards_create` | escritura | Crea una tarjeta de crédito con los defaults del sistema |
| `credit_cards_update` | escritura | Edita una tarjeta existente sin cambiar el banco |

### CRUD de entidades, alquileres y finanzas de autos (SPEC-167, 9 tools)

SPEC-167 completa el CRUD MCP de servicios e instituciones y suma el CRUD de alquileres diarios y el resumen financiero por vehículo:

| Tool | Tipo | Qué hace |
|---|---|---|
| `services_update` | escritura | Edita un servicio con merge parcial y permite cambiar el ámbito; exige `confirm_scope_change` si hay facturas y puede devolver `409` de ámbito |
| `services_delete` | escritura | Borra lógicamente un servicio; `dry_run=true` por defecto |
| `institutions_update` | escritura | Edita una institución con merge parcial de nombre, categoría y visibilidad |
| `institutions_delete` | escritura | Borra una institución; `dry_run=true` por defecto y la API rechaza si tiene registros asociados |
| `auto_rentals_list` | lectura | Lista los alquileres diarios de un auto con rango inclusivo, días y total |
| `auto_rentals_create` | escritura | Crea un alquiler diario; `dry_run=true` por defecto |
| `auto_rentals_update` | escritura | Edita un alquiler diario con merge parcial; `dry_run=true` por defecto |
| `auto_rentals_delete` | escritura | Elimina un alquiler diario; `dry_run=true` por defecto |
| `autos_finance_summary` | lectura | Resumen mensual por auto: ingresos prorrateados, gastos de servicios auto, neto y pendientes |

Las tools de alquiler y los borrados de entidades usan `dry_run=true` por defecto; `services_update` e `institutions_update` no tienen `dry_run`. La regla **DELIV-MCP-CRUD** exige que toda entidad CRUD creada o modificada por una spec tenga tools de crear, leer/listar, editar y eliminar y se declare en [`tools/crud-coverage.json`](tools/crud-coverage.json); `./scripts/check-mcp-crud-coverage.sh --staged` lo valida en el hook `pre-commit`.

### Ola 1 de SPEC-154 (19 tools de lectura)

SPEC-154 agregó 19 tools de **solo lectura** sobre funcionalidades que ya existían en la web. Reutilizan endpoints HTTP, no agregan escrituras ni migraciones y **no dependen de la compuerta** `P40LA_MCP_ALLOW_WRITES`:

| Dominio | Tools | Documentación |
|---|---|---|
| Pensión | `pension_month_summary`, `pension_catalogs_list` | [tools/pension.md](tools/pension.md) |
| Alquileres | `rental_leases_list`, `rental_lease_get`, `rental_home_status`, `rental_portfolio_summary` | [tools/rental.md](tools/rental.md) |
| Deudas | `debt_bills_list` | [tools/debts.md](tools/debts.md) |
| Estados de cuenta | `credit_card_statements_list`, `credit_card_statements_get` | [tools/cards.md](tools/cards.md) |
| Reparaciones | `home_maintenance_list` | [tools/home-maintenance.md](tools/home-maintenance.md) |
| Facturas (vistas) | `bills_by_month`, `bills_summary`, `bills_projection` | [tools/bills.md](tools/bills.md) |
| Autos | `autos_inspection_alerts` | [tools/autos.md](tools/autos.md) |
| Entidades | `services_get` | [tools/entities.md](tools/entities.md) |
| Automatizaciones | `automation_accounts_list`, `automation_runs_list` | [tools/automation.md](tools/automation.md) |
| Alertas | `alerts_list` | [tools/alerts.md](tools/alerts.md) |
| Configuración | `settings_status` | [tools/settings.md](tools/settings.md) |

Las tools que pueden devolver datos personales o secretos aplican omisión o allowlist de campos: `alerts_list` omite el texto de voz, `settings_status` omite secretos, emails y chat IDs, `automation_*` omite identificadores de cuenta, URLs de webhook y payloads, y `rental_*` omite emails y teléfonos de primer nivel. El detalle de cada tool, con parámetros, ejemplos y errores, está en el [catálogo de tools](tools/README.md).

### Pago de cuotas de deuda (SPEC-177, 1 tool de escritura)

SPEC-177 agrega `debt_bills_pay`, la primera tool de **escritura** del toolset de deudas, que hasta entonces era de solo lectura. Registra el pago de **una** cuota de `debt_bills` identificada por `debt_id` + `bill_id`, por el monto completo de la cuota:

| Tool | Tipo | Qué hace |
|---|---|---|
| `debt_bills_pay` | escritura | Verifica que la cuota pertenezca a la deuda (`GET /api/debts/{id}/bills`), previsualiza con `dry_run=true` (default) y, con `dry_run=false` y la compuerta activa, paga con `PUT /api/debt-bills/{id}/pay` |

Exige `debt_id` y `bill_id` mayores que `0`, acepta `paid_at` (`YYYY-MM-DD`, default hoy en `P40LA_TIMEZONE`, no futuro) y `payment_reference` opcional de hasta 255 caracteres. No acepta monto, pagos parciales ni PDFs de factura o comprobante, y no paga facturas de servicios: para esas está `bills_pay`. Repetir una cuota ya pagada devuelve `status=already_paid` con `paid=false`, sin error. Declara `destructiveHint=true`, `idempotentHint=true` y `openWorldHint=false`. Detalle en [tools/debts.md](tools/debts.md).

### Edición de la referencia de una cuota pagada (SPEC-178, 1 tool de escritura)

SPEC-178 agrega `debt_bills_payment_reference_update`, la segunda tool de **escritura** del toolset de deudas. Corrige **solo** `payment_reference` de **una** cuota de `debt_bills` **ya pagada**, identificada por `debt_id` + `bill_id`:

| Tool | Tipo | Qué hace |
|---|---|---|
| `debt_bills_payment_reference_update` | escritura | Verifica pertenencia y estado con `GET /api/debts/{id}/bills`, previsualiza con `dry_run=true` (default) y, con `dry_run=false` y la compuerta activa, edita la referencia con `PUT /api/debt-bills/{id}/payment-reference` |

Exige una `payment_reference` de 1 a 255 caracteres tras el recorte, sin caracteres de control ni de formato bidireccional, y acepta `expected_reference` opcional para detectar cambios concurrentes (`reference_conflict`). **No registra pagos**: no cambia `status`, `paid_at`, monto ni fecha, y no revierte el pago. Si la cuota no está pagada devuelve `bill_not_paid` y remite a `debt_bills_pay`; para facturas de servicios está `bills_pay`. Repetir la misma referencia devuelve `unchanged` sin escribir. Declara `destructiveHint=true`, `idempotentHint=true` y `openWorldHint=false`. Detalle en [tools/debts.md](tools/debts.md).

### Corrección de la fecha de pago de una cuota (SPEC-185, 1 tool de escritura)

SPEC-185 agrega `debt_bills_payment_date_update`, la tercera tool de **escritura** del toolset de deudas. Corrige **solo** `paid_at` de **una** cuota de `debt_bills` **ya pagada**, identificada por `bill_id` y, opcionalmente, `debt_id`:

| Tool | Tipo | Qué hace |
|---|---|---|
| `debt_bills_payment_date_update` | escritura | Con `debt_id` valida pertenencia y estado con `GET /api/debts/{id}/bills`; previsualiza con `dry_run=true` (default) y, con `dry_run=false` y la compuerta activa, corrige la fecha con `PUT /api/debt-bills/{id}/paid-at` |

Exige `paid_at` (`YYYY-MM-DD`, no futura) y acepta `expected_paid_at` opcional para detectar cambios concurrentes (`paid_at_conflict`). **No registra pagos**: no cambia `status`, monto, vencimiento ni `payment_reference`, y no revierte el pago. Existe porque `paid_at` es la **fecha real de la transacción bancaria**, no la de la carga: una carga masiva puede dejar muchas cuotas con la misma fecha y el badge de puntualidad (`paid_at − due_date`) muestra atrasos falsos. La salida incluye `previous_paid_at` y `days_vs_due`. Declara `destructiveHint=true`, `idempotentHint=true` y `openWorldHint=false`. Detalle y auditoría (`scripts/sql/audit-debt-paid-at.sql`) en [tools/debts.md](tools/debts.md).

### Registros de pensión y pago (SPEC-179, 6 tools)

SPEC-179 convierte el toolset de pensión en **lectura + escritura** y cubre el CRUD de `support_records` (`DELIV-MCP-CRUD`). Reutiliza los endpoints existentes de registros y cierre, y agrega el único endpoint nuevo `DELETE /api/pension/records/{id}`. No hay migraciones ni cambios de esquema:

| Tool | Tipo | Qué hace |
|---|---|---|
| `pension_records_create` | escritura | Crea un registro para un hijo, categoría y período; pre-valida mes cerrado y duplicado (con el `id` existente en el `hint`); `dry_run=true` por defecto |
| `pension_records_list` | lectura | Listado CRUD del período con filtros `child_id` y `status`, DTO completo y `totals` por moneda |
| `pension_records_get` | lectura | Detalle de un registro con `child_name`, `category_name` y `has_proof`, sin `proof_file_name` ni rutas |
| `pension_records_update` | escritura | Merge parcial de `amount`, `pension_category_id` y `notes`; solo registros `pending`; `dry_run=true` por defecto |
| `pension_records_delete` | escritura | Borra un registro `pending` de un mes abierto con `DELETE /api/pension/records/{id}`; `dry_run=true` por defecto |
| `pension_records_pay` | escritura | Marca como pagado un registro `pending` por el monto completo, con fecha, forma de pago, referencia y conversión opcional; `dry_run=true` por defecto |

`pension_catalogs_list` suma `payment_methods` (las cinco formas de pago con `value` y `label`) y `description` en las categorías. `pension_month_summary` no cambia de schema (SPEC-182 actualiza solo su descripción para remitir al resumen por rango). El pago dispara una notificación email/Telegram best-effort que la tool no espera ni confirma; `already_paid` es un resultado no-error que no escribe; y el borrado solo aplica a `pending` de meses abiertos. Las cuatro de escritura respetan `dry_run` y la compuerta. El detalle está en [tools/pension.md](tools/pension.md).

### Finanzas de pensión por rango (SPEC-182, 1 tool de lectura)

SPEC-182 agrega `pension_finance_summary`, una tool de **solo lectura** que resume varios meses de pensión. Consulta el endpoint nuevo `GET /api/pension/finance/summary` en una sola llamada, no requiere `dry_run` ni la compuerta de escritura y no agrega migraciones ni entidades CRUD:

| Tool | Tipo | Qué hace |
|---|---|---|
| `pension_finance_summary` | lectura | Totales por moneda y desgloses por categoría, hijo, estado y mes en un rango inclusivo de hasta 60 meses; filtros `child_id`, `category_id` y `status`; `include_series=false` omite la serie mensual |

Acepta `from` y `to` (`YYYY-MM`, juntos, por defecto los últimos 12 meses), `child_id`, `category_id`, `status` (`pending`, `paid` o `rejected`) e `include_series` (`true` por defecto). **Nunca suma monedas distintas**: cada corte trae una fila por moneda. Complementa a `pension_month_summary` (un mes con pagos de salario y cierre) y a `pension_records_list` (listado CRUD de un mes); las tres descripciones remiten entre sí. Declara `readOnlyHint=true` y `openWorldHint=false`, y su contrato queda congelado en `contracts.json`. Detalle en [tools/pension.md](tools/pension.md).

### Residenciales y gastos comunes (SPEC-180, 12 tools)

SPEC-180 agrega el CRUD de `residentials` y `residential_expenses` y cierra el CRUD de `homes` (`DELIV-MCP-CRUD`). Un residencial agrupa casas; un gasto común es de un solo pago y se imputa a una casa o queda general del residencial. El detalle está en [tools/residential.md](tools/residential.md) y los cambios de casas y servicios en [tools/entities.md](tools/entities.md):

| Tool | Tipo | Qué hace |
|---|---|---|
| `residentials_create` | escritura | Crea un residencial; sin `dry_run`, verifica duplicados por nombre y exige la compuerta |
| `residentials_get` | lectura | Detalle con `home_count` y `expense_count` |
| `residentials_list` | lectura | Lista activos (default) o todos, con búsqueda por nombre |
| `residentials_update` | escritura | Merge parcial de nombre, dirección, notas y estado; sin `dry_run` y con compuerta |
| `residentials_delete` | escritura | Borrado lógico; `dry_run=true` por defecto y `residential_in_use` si tiene casas o gastos |
| `residential_expenses_create` | escritura | Crea un gasto con concepto, tipo, monto, moneda y fecha; `home_id` opcional; `dry_run=true` por defecto |
| `residential_expenses_get` | lectura | Detalle de un gasto |
| `residential_expenses_list` | lectura | Filtros por residencial, casa, año, tipo y estado; totales pagados/pendientes por moneda |
| `residential_expenses_update` | escritura | Merge parcial; `paid` fija o limpia `paid_at` y `clear_home` lo hace general; `dry_run=true` por defecto |
| `residential_expenses_delete` | escritura | Borrado lógico; `dry_run=true` por defecto |
| `homes_get` | lectura | Detalle de una casa con `residential_id` y `residential_name` |
| `homes_delete` | escritura | Borrado lógico de una casa; `dry_run=true` por defecto |

`homes_create`/`homes_update` aceptan `residential`/`residential_id` (`homes_update` además `clear_residential`); `services_create`/`services_update` etiquetan un servicio recurrente como gasto común solo con `scope=home` y validan que el residencial coincida con el de la casa; y `entities_search` acepta `entity=residential`. Las finanzas de la casa incluyen los gastos imputados con la categoría `residential`, pero `rental_portfolio_summary` no cambia de contrato (ver [tools/rental.md](tools/rental.md)).

### Registro de reparaciones del hogar (SPEC-155, 2 tools de escritura)

SPEC-155 agrega dos tools de **escritura** sobre el módulo `home.maintenance`. Resuelven el mantenimiento del mismo día (lo reutilizan o lo crean con la línea en una sola transacción), deduplican por línea antes de escribir y respetan `dry_run` y la compuerta:

| Tool | Qué registra | Documentación |
|---|---|---|
| `home_maintenance_labor_register` | Una línea de mano de obra (`item_type=labor`) | [tools/home-maintenance.md](tools/home-maintenance.md) |
| `home_maintenance_supplies_register` | Una línea de insumos (`item_type=supplies`) con cantidad y unidad | [tools/home-maintenance.md](tools/home-maintenance.md) |

`home_maintenance_list` sigue siendo de lectura: gana los filtros `date`, `item_type`, `query` e `include_items` y el campo `truncated` para revisar lo existente antes de registrar.

### Alta y movimiento de reparaciones del hogar (SPEC-157, 2 tools de escritura)

SPEC-157 suma dos tools de **escritura** al módulo `home.maintenance`. `home_maintenance_create` da de alta la reparación **vacía** (sin líneas) y `home_maintenance_item_move` mueve líneas entre reparaciones del mismo hogar, con destino existente o creado en la misma transacción. Ambas respetan `dry_run` y la compuerta:

| Tool | Qué hace | Documentación |
|---|---|---|
| `home_maintenance_create` | Crea la reparación sin líneas; las líneas se agregan con las tools de registro o con un movimiento | [tools/home-maintenance.md](tools/home-maintenance.md) |
| `home_maintenance_item_move` | Mueve 1–100 líneas `labor` y/o `supplies`; puede crear el destino y borrar el origen vacío con `delete_source_if_empty=true` | [tools/home-maintenance.md](tools/home-maintenance.md) |

El backend crea el destino y mueve las líneas en una sola transacción: si el `UPDATE` no afecta todas las líneas devuelve `move_conflict` y revierte todo. `home_maintenance_create` no deduplica: repetir el alta crea otra reparación.

### Consulta, edición y borrado de reparaciones del hogar (SPEC-159, 1 tool de lectura y 3 de escritura)

SPEC-159 suma cuatro tools al módulo `home.maintenance`: el detalle de una reparación, la edición parcial de la cabecera, la edición parcial de una línea y el borrado de una línea. Las tres de escritura respetan `dry_run` y la compuerta; el detalle no:

| Tool | Tipo | Qué hace | Documentación |
|---|---|---|---|
| `home_maintenance_get` | lectura | Detalle de una reparación con sus líneas y `totals_by_currency`, sin los topes del listado | [tools/home-maintenance.md](tools/home-maintenance.md) |
| `home_maintenance_update` | escritura | Edita la cabecera con merge parcial sobre los cinco campos; `institution_id=0` limpia la institución, `description` vacía limpia la descripción y sin cambios devuelve `status=unchanged` | [tools/home-maintenance.md](tools/home-maintenance.md) |
| `home_maintenance_item_update` | escritura | Edita una línea con merge parcial sobre los siete campos; `labor` fuerza `quantity=1` y `unit=unit` y devuelve los totales recalculados | [tools/home-maintenance.md](tools/home-maintenance.md) |
| `home_maintenance_item_delete` | escritura | Borra una línea; **no** borra la cabecera y avisa con `maintenance_empty=true` cuando queda sin líneas | [tools/home-maintenance.md](tools/home-maintenance.md) |

Las ediciones hacen `GET` del detalle y envían el cuerpo completo (`PUT`), porque el backend usa semántica de reemplazo. `home_maintenance_item_delete` solo elimina la línea: la reparación vacía sigue visible en `home_maintenance_list`.

### Edición de hogares (SPEC-156, 1 tool de escritura)

SPEC-156 agrega `homes_update`, que reutiliza `PUT /api/homes/{id}`. Resuelve el hogar por `home_id` o por nombre y hace **edición parcial**: `name`, `address` y `usage` son opcionales y lo omitido conserva su valor actual. No tiene `dry_run` y depende de la compuerta de escritura.

| Tool | Tipo | Qué hace |
|---|---|---|
| `homes_update` | escritura | Edita un hogar existente; `address` vacío limpia la dirección, `usage` acepta `rental`, `inhabited` o `unused` y un contrato o reserva activa bloquea el cambio de uso |

### Toolset de presupuesto (SPEC-163, 4 tools de lectura y 1 de escritura)

SPEC-163 agrega el toolset `budget` sobre el módulo de presupuesto estilo YNAB (SPEC-093). Reutiliza los endpoints `/api/budget/*`, no agrega migraciones ni dependencias y usa el prefijo `budget_` para no confundir las cuentas del presupuesto (`accounts`) con las cuentas bancarias (`bank_accounts`):

| Tool | Tipo | Qué hace |
|---|---|---|
| `budget_categories_list` | lectura | Grupos de categorías con sus categorías activas, ícono y objetivo opcional |
| `budget_accounts_list` | lectura | Cuentas activas del presupuesto con su moneda y saldo calculado |
| `budget_transactions_list` | lectura | Transacciones de un mes del presupuesto |
| `budget_month_view` | lectura | Vista mensual por grupo y categoría: `assigned`, `activity` y `available` por moneda |
| `budget_transactions_create` | escritura | Registra un gasto (`outflow`); el mes se deriva de la fecha y la moneda de la cuenta, resuelve la categoría por ID o nombre exacto y deduplica por fecha, categoría, monto y `payee` |

`budget_transactions_create` fue la única tool de escritura del toolset hasta SPEC-176: exige `date` y `amount` positivos, no acepta fechas futuras, respeta `dry_run` (`true` por defecto) y la compuerta, y devuelve `status=planned`, `status=created` o `status=duplicate`. La deduplicación es de aplicación, no un índice único: dos escrituras concurrentes podrían pasar el chequeo. El detalle está en [tools/budget.md](tools/budget.md).

### Referencia de documento y CRUD de transacciones (SPEC-176, 3 tools nuevas)

SPEC-176 agrega `document_ref` a las transacciones del presupuesto y completa el CRUD por MCP. La referencia de la factura se normaliza (mayúsculas, espacios colapsados, máximo 64 caracteres) y se guarda con un índice parcial **no único**, porque una factura puede separarse en varias líneas y dos emisores pueden compartir numeración. La deduplicación por referencia tiene prioridad y busca en todos los meses; si no hay coincidencia se aplica la heurística de SPEC-163 por fecha, categoría, monto y `payee`:

| Tool | Tipo | Qué hace |
|---|---|---|
| `budget_transactions_get` | lectura | Devuelve una transacción activa por `id` con cuenta, categoría, moneda y `document_ref`; `transaction_not_found` si no existe |
| `budget_transactions_update` | escritura | Edita con merge parcial (`date`, `amount`, `category*`, `account_id`, `payee`, `memo`, `document_ref`, `cleared`); `dry_run=true` por defecto y `before`/`after`; una referencia de otra transacción devuelve `status=duplicate` salvo `allow_duplicate=true` |
| `budget_transactions_delete` | escritura | Borrado lógico con `confirm=true` obligatorio y `dry_run=true` por defecto; sin confirmación devuelve `confirm_required` |

`budget_transactions_create` y `budget_transactions_list` cambian su contrato: el alta acepta `document_ref` y devuelve `matched_by=document_ref|heuristic`; la lista acepta `document_ref` como alternativa a `year`/`month` y devuelve las transacciones de esa referencia en cualquier mes. `document_ref` ausente en una edición **conserva** la referencia existente y `""` la limpia, de modo que el `PUT` de la web no la borra. El detalle está en [tools/budget.md](tools/budget.md).

### Reportes de vivienda (SPEC-165, 10 tools)

SPEC-165 agrega el toolset `home_work_request_*` sobre el módulo `home.workrequest` de SPEC-164. Tres tools de lectura y siete de escritura consultan y operan los reportes de problemas y trabajos deseados de una vivienda, que nacen en estado `reported` y pueden convertirse en una reparación vacía de `home.maintenance`, descartarse o reactivarse. Las siete de escritura respetan `dry_run` (`true` por defecto) y la compuerta; las de lectura no:

| Tool | Tipo | Qué hace |
|---|---|---|
| `home_work_request_list` | lectura | Lista reportes de una vivienda con filtros de estado y categoría; devuelve `pending_count`, `truncated` y `attachment_count` |
| `home_work_request_get` | lectura | Detalle del reporte con `maintenance_id`/`converted_at` y metadatos de evidencia, sin binarios |
| `home_work_request_create` | escritura | Crea un reporte en estado `reported` sin costos; default `category=repair`, `priority=normal`, `reported_at=hoy`; `client_request_id` opcional para reintentos idempotentes |
| `home_work_request_update` | escritura | Edita con merge parcial; `description` vacía limpia, el estado no cambia y sin cambios devuelve `unchanged` |
| `home_work_request_convert` | escritura | Convierte un reporte `reported` en una reparación vacía; default `kind=corrective`, `area=other`; devuelve `maintenance_id` |
| `home_work_request_status` | escritura | Descarta (`dismissed`) o reactiva (`reported`); no admite `converted` |
| `home_work_request_attachment_list` | lectura | Lista la evidencia con `sha256`, cupo usado, máximo de 10 adjuntos y 25 MB por archivo |
| `home_work_request_attachment_upload_link` | escritura | Emite un token HMAC de corta vida (1..10 archivos, 1..30 min) y un `upload_url` para cargar con `curl`; `dry_run=true` no emite token |
| `home_work_request_attachment_add` | escritura | Carga inline hasta 256 KiB reales en base64; el backend valida la firma y deduplica por `sha256` |
| `home_work_request_attachment_delete` | escritura | Borra un adjunto y su archivo; `dry_run=true` por defecto; doble borrado devuelve `unchanged` |

La evidencia se consulta como metadatos y también se puede cargar por MCP. La vía principal es `attachment_upload_link` + `curl` contra `POST /api/work-request-uploads`, autenticado con el token en el header `Authorization`; la vía inline (`attachment_add`) es para archivos pequeños inyectados por el cliente. La web conserva su flujo de carga y descarga. El video se almacena pero el agente no lo analiza ni lo describe. El detalle de cada tool está en [tools/home-work-requests.md](tools/home-work-requests.md).

### Combustible de autos (SPEC-175, 4 tools)

SPEC-175 agrega el `fuel_type` (`gasoline`, `diesel`, `electric` o vacío) a `autos_list`/`create`/`update` y el CRUD de cargas de combustible sobre la tabla `auto_fuel_logs`. Las cargas usan `institution_id` de una institución con categoría `gas_station` (gasolinera, ámbito `auto`) y devuelven `institution_id` e `institution_name`; un auto `electric` no registra combustible:

| Tool | Tipo | Qué hace |
|---|---|---|
| `auto_fuel_logs_list` | lectura | Lista las cargas de un auto con fecha, cantidad, unidad, monto, moneda y gasolinera |
| `auto_fuel_logs_create` | escritura | Registra una carga; `dry_run=true` por defecto |
| `auto_fuel_logs_update` | escritura | Edita una carga con merge parcial; `dry_run=true` por defecto |
| `auto_fuel_logs_delete` | escritura | Elimina una carga; `dry_run=true` por defecto y repetir devuelve `not_found` |

Las tres de escritura respetan la compuerta y `dry_run`. `institutions_create`/`institutions_update` no cambian de schema, pero validan que `category=gas_station` use `scope=auto`; `institutions_delete` devuelve `institution_in_use` si la gasolinera tiene cargas. El detalle está en [tools/autos.md](tools/autos.md) y [tools/entities.md](tools/entities.md).

### Clasificación de vehículos y borrado (SPEC-191, 1 tool nueva)

SPEC-191 agrega `autos.vehicle_type` (migración `0078_add_auto_vehicle_type`) con los valores `car`, `motorcycle`, `bicycle`, `e_scooter` y `other`. La UI llama a la entidad **Vehículos**/**Vehicles**, pero la tabla, las rutas `/api/autos` y las tools `autos_*` conservan «autos» (ADR-002). Las capacidades dependen del tipo: `car` y `motorcycle` admiten cargas de combustible, seguro (póliza y reclamos), inspección y placa; `bicycle`, `e_scooter` y `other` no. Mantenimiento, alquiler, finanzas, foto y VIN aplican a todos. `autos_create`, `autos_update` y `autos_list` suman `vehicle_type` (crear sin tipo usa `car`; omitirlo en la edición conserva el actual; el listado lo devuelve y lo incluye en la búsqueda), y las altas o movimientos no aplicables devuelven `capability_not_applicable`:

| Tool | Tipo | Qué hace |
|---|---|---|
| `autos_delete` | escritura | Elimina un vehículo y arrastra mantenimientos, inspecciones, cargas y reclamos; `dry_run=true` por defecto, `auto_has_dependencies` (409) si tiene pólizas o alquileres y `not_found` en el segundo intento |

El ícono por defecto también depende del tipo (`vehicle`, `moto`, `bicycle`, `scooter`, `vehicle`). El borrado exige la compuerta de escritura y advierte en `dry_run` qué historial elimina. El detalle y la matriz completa están en [tools/autos.md](tools/autos.md).

### Kilometraje y nivel de combustible (SPEC-192 / SPEC-193, 4 tools)

SPEC-192 agrega el kilometraje por vehículo y el nivel de combustible en barras. La migración `0079_auto_mileage_logs` suma la columna nullable `autos.fuel_bars` (entero 2..20 o `NULL`; solo aplica a `car` y `motorcycle` con `fuel_type` distinto de `electric`) y crea la tabla `auto_mileage_logs` (`mileage` entero positivo, `recorded_at` local `YYYY-MM-DDTHH:MM`, `fuel_level` en barras con medias barras, FK en cascada). El porcentaje `fuel_percent = round(fuel_level / fuel_bars * 100, 2)` se deriva en lectura y no se persiste. La secuencia de `mileage` por auto debe ser no decreciente (`mileage_out_of_order`). `autos_create`, `autos_update` y `autos_list` suman `fuel_bars` (`autos_update` conserva el valor si se omite y lo limpia con `clear_fuel_bars=true`), y `autos_delete` incluye los registros en su descripción y warnings. SPEC-193 agrega a `auto_mileage_logs` el comentario opcional `note` (nullable, recortado, máximo 1000 caracteres; vacío se guarda como `NULL`; en la edición, omitido conserva y `""` limpia) mediante la migración `0080_auto_mileage_log_note`, que también suma `photo_updated_at` nullable; la foto opcional es solo UI/HTTP (`POST`/`GET`/`DELETE /api/autos/{id}/mileage-logs/{log_id}/photo`) y el MCP no la sube ni la administra:

| Tool | Tipo | Qué hace |
|---|---|---|
| `auto_mileage_logs_list` | lectura | Lista los registros de kilometraje de un auto con `note`, `fuel_level` y `fuel_percent`; `log_id` opcional filtra uno |
| `auto_mileage_logs_create` | escritura | Registra `mileage`, `recorded_at`, `note` opcional y `fuel_level` (obligatorio si el auto tiene `fuel_bars`; 1..`fuel_bars` en medias barras); `dry_run=true` por defecto |
| `auto_mileage_logs_update` | escritura | Edita con merge parcial (`mileage`, `recorded_at`, `fuel_level`, `note`; `""` limpia el comentario); revalida orden y rango; `dry_run=true` por defecto |
| `auto_mileage_logs_delete` | escritura | Elimina un registro de kilometraje y su foto en disco; `dry_run=true` por defecto y repetir devuelve `not_found` |

Errores de dominio: `mileage_out_of_order`, `fuel_level_required`, `fuel_bars_required`, `fuel_level_out_of_range` (400), `fuel_bars_invalid`, `fuel_bars_below_recorded_level` (400), `fuel_bars_in_use` (409) y `capability_not_applicable`. Las tres de escritura respetan `dry_run` y la compuerta `P40LA_MCP_ALLOW_WRITES`. El detalle está en [tools/autos.md](tools/autos.md).

### Dispositivos por vivienda (SPEC-183, 8 tools)

SPEC-183 agrega el toolset `home_device_*` sobre el módulo `home.device` de SPEC-166. Es un **inventario, no un control**: las tools registran y mantienen los datos de un dispositivo, pero no se conectan a él, no resuelven DNS y no aceptan tokens ni contraseñas. Tres tools son de lectura y cinco de escritura; las de escritura previsualizan con `dry_run=true` por defecto y respetan la compuerta:

| Tool | Tipo | Qué hace |
|---|---|---|
| `home_device_type_list` | lectura | Lista el catálogo de tipos con filtro opcional por nombre o slug |
| `home_device_list` | lectura | Lista los dispositivos de una vivienda con filtros y una proyección acotada (sin `notes`, `host` ni `integration_ref`) |
| `home_device_get` | lectura | Detalle completo de un dispositivo |
| `home_device_create` | escritura | Registra un dispositivo `active`; `dry_run=true` por defecto |
| `home_device_update` | escritura | Edita con merge parcial (omitir conserva, `year: 0` y vacíos limpian); `dry_run=true` por defecto |
| `home_device_delete` | escritura | Borra el dispositivo y sus hijos en cascada; `dry_run=true` por defecto y recomienda archivar antes |
| `home_device_status` | escritura | Archiva (`archived`) o restaura (`active`) sin borrar datos; `dry_run=true` por defecto |
| `home_device_type_create` | escritura (P1) | Crea un tipo propio del catálogo; `dry_run=true` por defecto |

El flujo mínimo es resolver la vivienda (`entities_search` con `entity=home` o `homes_get`), resolver el tipo (`home_device_type_list`), crear (`home_device_create`) y verificar (`home_device_get` o `home_device_list`). `home_devices` se promueve a `kind: crud` en [`tools/crud-coverage.json`](tools/crud-coverage.json). El detalle está en [tools/home-devices.md](tools/home-devices.md).

## Requisitos

- Go 1.26 o superior para compilar.
- Acceso HTTP al servidor de p40la-ihost (`http://ihost.local:8088` por defecto).
- Una **API key global** del sistema. Se crea una vez con `scripts/create-api-key.sh` o desde `POST /api/api-key/regenerate` con una sesión autenticada.
- Opcional para el modo local: `P40LA_MCP_ALLOW_WRITES=true` para habilitar las tools que escriben.
- Opcional para links de carga de evidencia: `P40LA_UPLOAD_PUBLIC_URL` con el origen público del backend (ver [configuration.md](configuration.md)); el backend necesita `UPLOAD_TOKEN_SECRET` para emitir links.
- Para el modo remoto: una URL HTTPS pública (`P40LA_MCP_PUBLIC_URL`), un hash bcrypt (`p40la-mcp -hash-password`) y, si se publica desde el iHost, Tailscale Funnel habilitado por el usuario.

La key es global y tiene **todos los permisos**. No uses la contraseña del dashboard en la configuración del MCP: solo se necesita para provisionar la key. El modo remoto usa además una **contraseña de administración propia**, distinta de la del dashboard, que solo se guarda como hash bcrypt.

## Inicio rápido (local)

```bash
# 1. Compilar el binario
go build -o bin/p40la-mcp ./cmd/mcp-server

# 2. Crear/rotar la API key global (una sola vez; la contraseña no queda en el MCP)
EMAIL="demo@example.com" PASSWORD="demo-password" ./scripts/create-api-key.sh

# 3. Exportar la key y arrancar el MCP
export P40LA_API_KEY="p40la_..."
export P40LA_BASE_URL="http://ihost.local:8088"
./bin/p40la-mcp
```

Configuración típica en OpenCode (ver [configuration.md](configuration.md)):

```json
{
  "mcp": {
    "p40la": {
      "type": "local",
      "command": ["/home/demo/bin/p40la-mcp"],
      "environment": {
        "P40LA_BASE_URL": "http://ihost.local:8088",
        "P40LA_API_KEY": "{env:P40LA_API_KEY}",
        "P40LA_MCP_ALLOW_WRITES": "false"
      }
    }
  }
}
```

## Inicio rápido (remoto)

Para claude.ai o Claude móvil no se configura un comando local: se publica `https://demo-node.example.ts.net/mcp` y se agrega como conector. El resumen es:

```bash
# 1. Hash de la contraseña de administración
read -rs -p "Contraseña: " P40LA_MCP_PASSWORD; echo
HASH=$(printf '%s\n' "$P40LA_MCP_PASSWORD" | ./bin/p40la-mcp -hash-password)
unset P40LA_MCP_PASSWORD

# 2. Arrancar en modo HTTP (solo loopback)
P40LA_BASE_URL="http://ihost.local:8088" \
P40LA_API_KEY="demo-api-key" \
P40LA_MCP_TRANSPORT=http \
P40LA_MCP_PUBLIC_URL="https://demo-node.example.ts.net" \
P40LA_MCP_OAUTH_PASSWORD_HASH="$HASH" \
P40LA_MCP_REMOTE_WRITES=false \
./bin/p40la-mcp

# 3. Publicar 443 → 127.0.0.1:8090 (requiere Funnel habilitado en la tailnet)
tailscale funnel --bg 8090
```

El paso 3 es una decisión explícita del usuario y deja el endpoint en Internet. Seguí el runbook de [funnel.md](funnel.md) y el checklist de [security.md](security.md). En el iHost, el paso 3 se hace en el nodo dedicado, **nunca** en el nodo del dashboard: ver [ihost.md](ihost.md). Claude Desktop local sigue usando **stdio**: el modo HTTP es para conectores remotos.

La carga de evidencia por link requiere que el sandbox del agente alcance `upload_url`. En un despliegue remoto, `P40LA_BASE_URL` suele ser `http://127.0.0.1:8088`, que el sandbox no alcanza; en ese caso `reachability=private` y el agente debe entregar `report_url` para que el usuario cargue los archivos desde la web. `P40LA_UPLOAD_PUBLIC_URL` solo compone la URL y clasifica la alcanzabilidad: no publica el endpoint ni crea un Funnel.

Si corrés el binario fuera del contenedor, definí `P40LA_MCP_STATE_DIR` en un directorio escribible por tu usuario (por ejemplo `/tmp/p40la-mcp-state`); el default `/data` es para la imagen Docker.

## Despliegue 24/7 en el iHost

Para dejarlo corriendo sin depender de una laptop, el MCP se despliega en el iHost con un **nodo Tailscale dedicado**. El nodo que ya sirve el dashboard (`ihost.example.ts.net`) conserva su Serve en 443 y **no se modifica**; el MCP usa otro hostname (`p40la-mcp.example.ts.net`) con su propio Funnel y su propio estado.

El runbook completo —prerrequisitos, API key, hash OAuth, volúmenes, alta por UI, verificación, conector de claude.ai y rollback— está en [ihost.md](ihost.md). Los assets de referencia viven en [`deploy/mcp/`](https://github.com/paulomcnally/p40la-ihost/tree/main/deploy/mcp).

## Flujo seguro de escritura

1. En facturas, autos (incluidos alquileres, cargas de combustible, kilometraje y nivel de combustible y el borrado de vehículos), deudas, presupuesto, reparaciones del hogar, reportes de vivienda, pensión y borrados de entidades, el agente llama la tool de escritura con `dry_run=true` (el valor por defecto) y muestra el resumen: períodos, montos, datos del registro, ítems omitidos y, en reparaciones, las líneas que ya existen ese día, los `changed_fields` con `current` y `proposed` en una edición, `would_delete`, `remaining_item_count` y si la reparación quedaría vacía en un borrado, y las líneas que se mueven, las que quedan y si el origen se borraría en un movimiento. En deudas, muestra la deuda, la cuota, el vencimiento, el monto, la moneda y la fecha de pago propuesta; si la cuota ya está pagada, lo informa con `status=already_paid` y la fecha existente. Al editar la referencia de una cuota pagada, muestra la referencia actual (`previous_reference`) y la propuesta. Al corregir la fecha de una cuota pagada, muestra la fecha anterior (`previous_paid_at`), la propuesta y `days_vs_due`. En pensión, muestra hijo, categoría, período, monto, moneda y estado, y si el mes está cerrado o el registro ya existe; en el pago, la fecha, la forma de pago y la referencia; y en una edición, los valores de `before` y `after`. En reportes de vivienda, muestra el reporte planificado o los `changed_fields` con `current` y `proposed`, la reparación que se crearía al convertir o el cambio de estado proyectado; en evidencia, muestra el link planificado (cupo, TTL, `reachability`, `report_url`) o el resumen del archivo inline antes de cargarlo. En dispositivos, muestra el tipo resuelto, el resumen planificado y, en una edición, los `changed_fields` con `current` y `proposed`. En presupuesto, muestra la cuenta, la categoría, la fecha, el monto, la moneda y la `document_ref` resueltos, y si se detectó un duplicado; en una edición, los campos que cambian entre `before` y `after`; y en un borrado, la transacción que se eliminaría. En alquileres, muestra fechas, monto diario, moneda, estado, días y total. En las altas y ediciones de entidades y en banca, que no tienen `dry_run`, muestra antes la entidad, el banco y la moneda resueltos, el cuerpo que se enviará y si ya existe un duplicado. En `homes_update`, `services_update` e `institutions_update`, muestra el registro resuelto y los campos que cambian: la tool completa los omitidos con el valor actual.
2. El usuario confirma.
3. El agente ejecuta: en facturas, autos (incluidos alquileres, cargas de combustible, kilometraje y nivel de combustible y el borrado de vehículos), deudas, presupuesto, reparaciones, reportes de vivienda, pensión y borrados de entidades repite con `dry_run=false`; en evidencia, emite el link y sube los archivos con `curl`, o usa la vía inline si el archivo es pequeño; las altas y ediciones de entidades y las tools de banca se llaman directamente. La compuerta `P40LA_MCP_ALLOW_WRITES=true` debe estar activa; si el transporte es HTTP, también `P40LA_MCP_REMOTE_WRITES=true`.
4. El agente reporta el resultado y verifica con una lectura.

En facturas, las operaciones son idempotentes por período: repetir una generación no duplica facturas y pagar una factura ya pagada devuelve `skipped`. En deudas, `debt_bills_pay` es idempotente: repetir una cuota ya pagada devuelve `status=already_paid` con `paid=false` y no vuelve a escribir. `debt_bills_payment_reference_update` también es idempotente: repetir la misma referencia devuelve `unchanged=true` y no escribe. `debt_bills_payment_date_update` es idempotente: repetir la misma fecha devuelve `unchanged=true` y no escribe. En pensión, `pension_records_create` detecta el duplicado por hijo, categoría y período y no crea otro; `pension_records_update` reenvía el mismo estado final y `pension_records_delete` repetido devuelve `not_found`; `pension_records_pay` repetido devuelve `status=already_paid` con `paid=false` sin escribir. En autos, `autos_update`, `auto_rentals_update`, `auto_fuel_logs_update` y `auto_mileage_logs_update` son idempotentes: repetir un alta de auto, mantenimiento, inspección, alquiler, carga de combustible o registro de kilometraje crea otro registro; repetir un seguro devuelve `already_exists`, repetir el borrado de un alquiler, de una carga o de un registro de kilometraje devuelve `not_found` y repetir `autos_delete` devuelve `not_found`. En reparaciones del hogar, las tools de registro buscan líneas equivalentes del mismo día: repetir devuelve `duplicate` con el registro existente y no crea otra fila, salvo `allow_duplicate=true`; dos escrituras concurrentes podrían pasar el chequeo. `home_maintenance_create` no deduplica: repetir crea otra reparación. `home_maintenance_item_move` no es idempotente: repetir el mismo movimiento devuelve `item_not_found` porque las líneas ya están en el destino. Las ediciones `home_maintenance_update` y `home_maintenance_item_update` son idempotentes: repetir la misma edición devuelve `status=unchanged` y no ejecuta el `PUT`; `home_maintenance_item_delete` deja el mismo estado final, pero el segundo intento sobre la misma línea devuelve `item_not_found`. En reportes de vivienda, `home_work_request_create` deduplica por `client_request_id` cuando se envía: repetir el alta devuelve `status=existing` con el mismo reporte, y sin la clave crea otro; `home_work_request_update` es idempotente y repetir la misma edición devuelve `status=unchanged`; `home_work_request_status` también es idempotente y repetir el estado destino devuelve `status=unchanged`; `home_work_request_convert` no es idempotente: repetir devuelve `already_converted`. La evidencia subida por token o por `attachment_add` deduplica por `sha256` (repetir devuelve `duplicate`), `attachment_upload_link` emite un token nuevo en cada llamada y `attachment_delete` repetido devuelve `status=unchanged`. En entidades y banca, las ediciones (`homes_update`, `services_update`, `institutions_update`, `bank_accounts_update`, `credit_cards_update`) son idempotentes y las altas comprueban duplicados: repetir un alta devuelve `already_exists` con el `id` existente, sin crear otro registro. Los borrados no son idempotentes: repetir `services_delete` o `institutions_delete` devuelve `not_found`. En presupuesto, `budget_transactions_create` deduplica primero por `document_ref` en todos los meses y después por fecha, categoría, monto y `payee` normalizado: repetir el mismo gasto —o la misma factura con otro `payee`— devuelve `status=duplicate` con el registro existente y no crea una segunda fila, salvo `allow_duplicate=true`, que la crea y agrega `warnings` (`document_ref_duplicate_overridden` o `possible_duplicate`). `budget_transactions_update` no es idempotente en el sentido estricto: repetir la misma edición deja el mismo estado final, pero vuelve a escribir; con `document_ref` de otra transacción devuelve `status=duplicate` y no escribe salvo `allow_duplicate=true`. `budget_transactions_delete` es de borrado lógico: el segundo intento devuelve `transaction_not_found` porque la transacción ya no está activa.

Antes de un alta, edición o borrado, `entities_search` permite verificar si la entidad ya existe y obtener su `id`; es de solo lectura y no requiere la compuerta.

Las tools de alta (`homes_create`, `institutions_create`, `banks_create`, `services_create`) **no tienen `dry_run`**: escriben en una sola llamada. Mostrá al usuario los datos que se van a crear y pedí confirmación antes de invocarlas; si el nombre ya existe (en servicios, dentro del mismo destino: casa o auto), devuelven `already_exists` con el `id` de la entidad existente. `homes_update`, `services_update` e `institutions_update` tampoco tienen `dry_run`: la edición es parcial, se ejecuta en una sola llamada después de la compuerta y conserva lo omitido. `homes_update` además rechaza un nombre que ya pertenece a otro hogar y, si el hogar tiene un contrato o reserva activa, el cambio de uso devuelve `home_has_active_rental`; `name` y `address` se pueden editar sin cambiar `usage`. `services_update` puede devolver los `409` de cambio de ámbito. `services_delete` e `institutions_delete` sí previsualizan con `dry_run=true` por defecto. Ver [tools/entities.md](tools/entities.md).

## Documentación

- [API key global](api-key.md)
- [Configuración](configuration.md)
- [Arquitectura](architecture.md)
- [Seguridad](security.md)
- [Operación](operations.md)
- [Desarrollo de nuevas tools](development.md)
- [Servidor HTTP remoto](http.md)
- [OAuth 2.1](oauth.md)
- [Tailscale Funnel](funnel.md)
- [Despliegue 24/7 en el iHost](ihost.md)
- [Catálogo de tools](tools/README.md)
- [Tools de facturas](tools/bills.md)
- [Tools de autos](tools/autos.md)
- [Tools de entidades](tools/entities.md)
- [Tools de banca](tools/banking.md)
- [Tools de pensión](tools/pension.md)
- [Tools de alquileres](tools/rental.md)
- [Tools de deudas](tools/debts.md)
- [Tools de estados de cuenta](tools/cards.md)
- [Tools de mantenimiento del hogar](tools/home-maintenance.md)
- [Tools de reportes de vivienda](tools/home-work-requests.md)
- [Tools de dispositivos](tools/home-devices.md)
- [Tools de presupuesto](tools/budget.md)
- [Tools de automatizaciones](tools/automation.md)
- [Tools de alertas](tools/alerts.md)
- [Tools de configuración](tools/settings.md)
- [Impacto y contrato de tools](tools/impact.md) — manifiesto `tools/impact.json`, golden `tools/contracts.json`, cobertura CRUD `tools/crud-coverage.json` y test backend↔MCP

## Publicación web

Esta carpeta es Markdown plano con frontmatter de Docusaurus (`title`, `sidebar_position`, `description`) y `_category_.json`. Para publicarla, un sitio Docusaurus puede usar `docs/mcp` como `path` de un plugin de docs o copiar la carpeta dentro de su `docs/`. No se requiere build de Node en este repositorio.
