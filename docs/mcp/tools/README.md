---
title: "Catálogo de tools"
sidebar_position: 1
description: "Convenciones y listado de tools MCP disponibles"
---

# Catálogo de tools

## Convención de nombres

- `snake_case`, con el dominio primero: `bills_list`, `entities_search`, `autos_maintenance_register`, `bank_accounts_search`, `budget_transactions_create`.
- El prefijo del dominio separa conceptos homónimos: las cuentas del presupuesto son `budget_accounts_list` (tabla `accounts`) y las cuentas bancarias son `bank_accounts_search` (tabla `bank_accounts`).
- Verbo al final: `list`/`search` (lectura), `create` (alta), `update` (edición), `delete` (baja), `generate` (alta masiva), `pay` (acción), `register` (registro de un hecho).
- Las tools de escritura respetan `P40LA_MCP_ALLOW_WRITES`. Facturas, autos (incluidos los alquileres diarios, las cargas de combustible, el kilometraje con nivel de combustible, las inspecciones ignoradas, el historial de reclamos y su evidencia y el borrado de vehículos con `autos_delete`), presupuesto, reparaciones del hogar, reportes de vivienda, deudas, pensión (registros: alta, edición, borrado y pago) y dispositivos (`home_device_create`/`update`/`delete`/`status`/`type_create`) declaran `dry_run`; también lo declaran `services_delete`, `institutions_delete`, `homes_delete`, los borrados de residenciales y los gastos comunes (`residential_expenses_create`/`update`/`delete`). Las altas de entidades, las ediciones `homes_update`/`services_update`/`institutions_update` y las de banca no previsualizan: escriben en una sola llamada. Las altas de entidades y banca verifican duplicados antes del POST; las ediciones de entidades hacen merge parcial. Las de banca resuelven banco y moneda por nombre/código; las de reparaciones incluyen el alta de la reparación vacía, el registro de líneas —que resuelve o crea el mantenimiento del día y deduplica por línea—, la edición de la cabecera y de cada línea, el borrado de una línea —que nunca borra la cabecera— y el movimiento de líneas entre reparaciones del mismo hogar; las de reportes de vivienda dan de alta un reporte en estado `reported`, editan su cabecera con merge parcial, lo convierten en una reparación vacía o lo descartan/reactivan, y suman las tools de evidencia que listan, enlazan la carga, agregan y borran fotos o videos; las de presupuesto resuelven la categoría por ID o por nombre exacto, la cuenta por ID, vínculo de la categoría o primera activa, y deduplican el gasto por referencia de documento en todos los meses o, sin referencia, por fecha, categoría, monto y `payee`. Las **56 tools de lectura** no dependen de la compuerta: búsquedas (`entities_search`, `bank_accounts_search`, `credit_cards_search`, `autos_list`), alquileres, finanzas, cargas de autos y kilometraje e historial de reclamos (`auto_rentals_list`, `autos_finance_summary`, `auto_fuel_logs_list`, `auto_mileage_logs_list`, `auto_claim_events_list`, `auto_claim_events_get`, `auto_claim_event_attachment_list`), deudas (`debt_bills_list`), dispositivos (`home_device_type_list`, `home_device_list`, `home_device_get`), residenciales y gastos comunes (`residentials_list`/`get`, `residential_expenses_list`/`get`, `homes_get`) y las vistas y detalles agregados en SPEC-154, SPEC-159, SPEC-163, SPEC-165, SPEC-167, SPEC-176, SPEC-179, SPEC-180 y SPEC-182 (pensión, alquileres, deudas, estados de cuenta, reparaciones, reportes de vivienda, facturas por mes, alertas, configuración, presupuesto —incluido el detalle de una transacción— y finanzas de autos), más el resumen financiero de pensión por rango de SPEC-182 (`pension_finance_summary`).

## Tools actuales

El catálogo tiene **135 tools**: 56 de lectura y 79 de escritura.

| Tool | Dominio | Tipo | Documentación |
|---|---|---|---|
| `bills_list` | Facturas | Lectura | [bills.md](bills.md) |
| `bills_by_month` | Facturas | Lectura | [bills.md](bills.md) |
| `bills_summary` | Facturas | Lectura | [bills.md](bills.md) |
| `bills_projection` | Facturas | Lectura | [bills.md](bills.md) |
| `entities_search` | Entidades | Lectura | [entities.md](entities.md) |
| `services_get` | Servicios | Lectura | [entities.md](entities.md) |
| `homes_get` | Hogares | Lectura | [entities.md](entities.md) |
| `residentials_list` | Residenciales | Lectura | [residential.md](residential.md) |
| `residentials_get` | Residenciales | Lectura | [residential.md](residential.md) |
| `residential_expenses_list` | Residenciales | Lectura | [residential.md](residential.md) |
| `residential_expenses_get` | Residenciales | Lectura | [residential.md](residential.md) |
| `autos_list` | Autos | Lectura | [autos.md](autos.md) |
| `autos_inspection_alerts` | Autos | Lectura | [autos.md](autos.md) |
| `auto_inspections_list` | Autos | Lectura | [autos.md](autos.md) |
| `auto_rentals_list` | Autos | Lectura | [autos.md](autos.md) |
| `autos_finance_summary` | Autos | Lectura | [autos.md](autos.md) |
| `auto_fuel_logs_list` | Autos | Lectura | [autos.md](autos.md) |
| `auto_mileage_logs_list` | Autos | Lectura | [autos.md](autos.md) |
| `auto_maintenances_list` | Autos | Lectura | [autos.md](autos.md) |
| `auto_maintenances_get` | Autos | Lectura | [autos.md](autos.md) |
| `auto_claims_list` | Autos | Lectura | [autos.md](autos.md) |
| `auto_claims_get` | Autos | Lectura | [autos.md](autos.md) |
| `auto_claim_events_list` | Autos | Lectura | [autos.md](autos.md) |
| `auto_claim_events_get` | Autos | Lectura | [autos.md](autos.md) |
| `auto_claim_event_attachment_list` | Autos | Lectura | [autos.md](autos.md) |
| `bank_accounts_search` | Banca | Lectura | [banking.md](banking.md) |
| `credit_cards_search` | Banca | Lectura | [banking.md](banking.md) |
| `credit_card_statements_list` | Banca | Lectura | [cards.md](cards.md) |
| `credit_card_statements_get` | Banca | Lectura | [cards.md](cards.md) |
| `pension_month_summary` | Pensión | Lectura | [pension.md](pension.md) |
| `pension_finance_summary` | Pensión | Lectura | [pension.md](pension.md) |
| `pension_catalogs_list` | Pensión | Lectura | [pension.md](pension.md) |
| `pension_records_list` | Pensión | Lectura | [pension.md](pension.md) |
| `pension_records_get` | Pensión | Lectura | [pension.md](pension.md) |
| `rental_leases_list` | Alquileres | Lectura | [rental.md](rental.md) |
| `rental_lease_get` | Alquileres | Lectura | [rental.md](rental.md) |
| `rental_home_status` | Alquileres | Lectura | [rental.md](rental.md) |
| `rental_portfolio_summary` | Alquileres | Lectura | [rental.md](rental.md) |
| `debt_bills_list` | Deudas | Lectura | [debts.md](debts.md) |
| `home_maintenance_list` | Reparaciones | Lectura | [home-maintenance.md](home-maintenance.md) |
| `home_maintenance_get` | Reparaciones | Lectura | [home-maintenance.md](home-maintenance.md) |
| `home_work_request_list` | Reportes | Lectura | [home-work-requests.md](home-work-requests.md) |
| `home_work_request_get` | Reportes | Lectura | [home-work-requests.md](home-work-requests.md) |
| `home_work_request_attachment_list` | Reportes | Lectura | [home-work-requests.md](home-work-requests.md) |
| `home_device_type_list` | Dispositivos | Lectura | [home-devices.md](home-devices.md) |
| `home_device_list` | Dispositivos | Lectura | [home-devices.md](home-devices.md) |
| `home_device_get` | Dispositivos | Lectura | [home-devices.md](home-devices.md) |
| `automation_accounts_list` | Automatizaciones | Lectura | [automation.md](automation.md) |
| `automation_runs_list` | Automatizaciones | Lectura | [automation.md](automation.md) |
| `alerts_list` | Alertas | Lectura | [alerts.md](alerts.md) |
| `settings_status` | Configuración | Lectura | [settings.md](settings.md) |
| `budget_categories_list` | Presupuesto | Lectura | [budget.md](budget.md) |
| `budget_accounts_list` | Presupuesto | Lectura | [budget.md](budget.md) |
| `budget_transactions_list` | Presupuesto | Lectura | [budget.md](budget.md) |
| `budget_transactions_get` | Presupuesto | Lectura | [budget.md](budget.md) |
| `budget_month_view` | Presupuesto | Lectura | [budget.md](budget.md) |
| `bills_generate` | Facturas | Escritura | [bills.md](bills.md) |
| `bills_pay` | Facturas | Escritura | [bills.md](bills.md) |
| `debt_bills_pay` | Deudas | Escritura | [debts.md](debts.md) |
| `debt_bills_payment_reference_update` | Deudas | Escritura | [debts.md](debts.md) |
| `debt_bills_payment_date_update` | Deudas | Escritura | [debts.md](debts.md) |
| `pension_records_create` | Pensión | Escritura | [pension.md](pension.md) |
| `pension_records_update` | Pensión | Escritura | [pension.md](pension.md) |
| `pension_records_delete` | Pensión | Escritura | [pension.md](pension.md) |
| `pension_records_pay` | Pensión | Escritura | [pension.md](pension.md) |
| `autos_create` | Autos | Escritura | [autos.md](autos.md) |
| `autos_update` | Autos | Escritura | [autos.md](autos.md) |
| `autos_delete` | Autos | Escritura | [autos.md](autos.md) |
| `autos_maintenance_register` | Autos | Escritura | [autos.md](autos.md) |
| `autos_inspection_register` | Autos | Escritura | [autos.md](autos.md) |
| `auto_inspections_ignore` | Autos | Escritura | [autos.md](autos.md) |
| `auto_inspections_update` | Autos | Escritura | [autos.md](autos.md) |
| `auto_inspections_delete` | Autos | Escritura | [autos.md](autos.md) |
| `autos_insurance_register` | Autos | Escritura | [autos.md](autos.md) |
| `auto_maintenances_update` | Autos | Escritura | [autos.md](autos.md) |
| `auto_maintenances_delete` | Autos | Escritura | [autos.md](autos.md) |
| `auto_claims_create` | Autos | Escritura | [autos.md](autos.md) |
| `auto_claims_update` | Autos | Escritura | [autos.md](autos.md) |
| `auto_claims_delete` | Autos | Escritura | [autos.md](autos.md) |
| `auto_claim_events_create` | Autos | Escritura | [autos.md](autos.md) |
| `auto_claim_events_update` | Autos | Escritura | [autos.md](autos.md) |
| `auto_claim_events_delete` | Autos | Escritura | [autos.md](autos.md) |
| `auto_claim_event_attachment_add` | Autos | Escritura | [autos.md](autos.md) |
| `auto_claim_event_attachment_delete` | Autos | Escritura | [autos.md](autos.md) |
| `auto_rentals_create` | Autos | Escritura | [autos.md](autos.md) |
| `auto_rentals_update` | Autos | Escritura | [autos.md](autos.md) |
| `auto_rentals_delete` | Autos | Escritura | [autos.md](autos.md) |
| `auto_fuel_logs_create` | Autos | Escritura | [autos.md](autos.md) |
| `auto_fuel_logs_update` | Autos | Escritura | [autos.md](autos.md) |
| `auto_fuel_logs_delete` | Autos | Escritura | [autos.md](autos.md) |
| `auto_mileage_logs_create` | Autos | Escritura | [autos.md](autos.md) |
| `auto_mileage_logs_update` | Autos | Escritura | [autos.md](autos.md) |
| `auto_mileage_logs_delete` | Autos | Escritura | [autos.md](autos.md) |
| `home_maintenance_create` | Reparaciones | Escritura | [home-maintenance.md](home-maintenance.md) |
| `home_maintenance_update` | Reparaciones | Escritura | [home-maintenance.md](home-maintenance.md) |
| `home_maintenance_labor_register` | Reparaciones | Escritura | [home-maintenance.md](home-maintenance.md) |
| `home_maintenance_supplies_register` | Reparaciones | Escritura | [home-maintenance.md](home-maintenance.md) |
| `home_maintenance_item_update` | Reparaciones | Escritura | [home-maintenance.md](home-maintenance.md) |
| `home_maintenance_item_delete` | Reparaciones | Escritura | [home-maintenance.md](home-maintenance.md) |
| `home_maintenance_item_move` | Reparaciones | Escritura | [home-maintenance.md](home-maintenance.md) |
| `home_work_request_create` | Reportes | Escritura | [home-work-requests.md](home-work-requests.md) |
| `home_work_request_update` | Reportes | Escritura | [home-work-requests.md](home-work-requests.md) |
| `home_work_request_convert` | Reportes | Escritura | [home-work-requests.md](home-work-requests.md) |
| `home_work_request_status` | Reportes | Escritura | [home-work-requests.md](home-work-requests.md) |
| `home_work_request_attachment_upload_link` | Reportes | Escritura | [home-work-requests.md](home-work-requests.md) |
| `home_work_request_attachment_add` | Reportes | Escritura | [home-work-requests.md](home-work-requests.md) |
| `home_work_request_attachment_delete` | Reportes | Escritura | [home-work-requests.md](home-work-requests.md) |
| `homes_create` | Hogares | Escritura | [entities.md](entities.md) |
| `homes_update` | Hogares | Escritura | [entities.md](entities.md) |
| `homes_delete` | Hogares | Escritura | [entities.md](entities.md) |
| `institutions_create` | Instituciones | Escritura | [entities.md](entities.md) |
| `institutions_update` | Instituciones | Escritura | [entities.md](entities.md) |
| `institutions_delete` | Instituciones | Escritura | [entities.md](entities.md) |
| `banks_create` | Bancos | Escritura | [entities.md](entities.md) |
| `services_create` | Servicios | Escritura | [entities.md](entities.md) |
| `services_update` | Servicios | Escritura | [entities.md](entities.md) |
| `services_delete` | Servicios | Escritura | [entities.md](entities.md) |
| `residentials_create` | Residenciales | Escritura | [residential.md](residential.md) |
| `residentials_update` | Residenciales | Escritura | [residential.md](residential.md) |
| `residentials_delete` | Residenciales | Escritura | [residential.md](residential.md) |
| `residential_expenses_create` | Residenciales | Escritura | [residential.md](residential.md) |
| `residential_expenses_update` | Residenciales | Escritura | [residential.md](residential.md) |
| `residential_expenses_delete` | Residenciales | Escritura | [residential.md](residential.md) |
| `bank_accounts_create` | Banca | Escritura | [banking.md](banking.md) |
| `bank_accounts_update` | Banca | Escritura | [banking.md](banking.md) |
| `credit_cards_create` | Banca | Escritura | [banking.md](banking.md) |
| `credit_cards_update` | Banca | Escritura | [banking.md](banking.md) |
| `budget_transactions_create` | Presupuesto | Escritura | [budget.md](budget.md) |
| `budget_transactions_update` | Presupuesto | Escritura | [budget.md](budget.md) |
| `budget_transactions_delete` | Presupuesto | Escritura | [budget.md](budget.md) |
| `home_device_create` | Dispositivos | Escritura | [home-devices.md](home-devices.md) |
| `home_device_update` | Dispositivos | Escritura | [home-devices.md](home-devices.md) |
| `home_device_delete` | Dispositivos | Escritura | [home-devices.md](home-devices.md) |
| `home_device_status` | Dispositivos | Escritura | [home-devices.md](home-devices.md) |
| `home_device_type_create` | Dispositivos | Escritura | [home-devices.md](home-devices.md) |

Las **9 tools de SPEC-167** completan el CRUD MCP de servicios e instituciones y agregan alquileres diarios y finanzas por vehículo. `services_update`/`services_delete` e `institutions_update`/`institutions_delete` cierran el CRUD; `auto_rentals_list`/`create`/`update`/`delete` cubren los alquileres diarios y `autos_finance_summary` el resumen mensual. SPEC-169 suma `auto_inspections_ignore`: marca un año como atendido/ignorado sin fecha, centro, costo ni moneda, lo refleja en `auto_inspections_list` y en el cronograma, y se revierte con `auto_inspections_delete`. La regla **DELIV-MCP-CRUD** exige que toda entidad CRUD creada o modificada por una spec tenga tools de crear, leer/listar, editar y eliminar, y se declare en [`crud-coverage.json`](crud-coverage.json); `./scripts/check-mcp-crud-coverage.sh --staged` lo valida en el hook.

Las **4 tools de SPEC-175** agregan el CRUD de cargas de combustible (`auto_fuel_logs_list`/`create`/`update`/`delete`) y el `fuel_type` (`gasoline`, `diesel`, `electric` o vacío) en `autos_list`/`create`/`update`. Las cargas usan `institution_id` de una institución con categoría `gas_station` y devuelven `institution_id` e `institution_name`; un auto `electric` no registra combustible. `institutions_create`/`institutions_update` no cambian de schema, pero validan que una gasolinera use `scope=auto`, y `institutions_delete` devuelve `institution_in_use` si la gasolinera tiene cargas. El detalle está en [autos.md](autos.md) y [entities.md](entities.md).

La **tool de SPEC-191** agrega `autos_delete` y el `vehicle_type` (`car`, `motorcycle`, `bicycle`, `e_scooter`, `other`) en `autos_list`/`create`/`update`. `autos_delete` borra el vehículo y arrastra su historial, con `dry_run=true` por defecto, `auto_has_dependencies` (409) si tiene pólizas o alquileres y `not_found` en el segundo intento. La matriz de capacidades limita cargas, seguro e inspección a `car` y `motorcycle`; las altas o movimientos no aplicables devuelven `capability_not_applicable`. La UI los llama **Vehículos**, pero las tools conservan `autos_*`. El detalle está en [autos.md](autos.md).

Las **8 tools de SPEC-189** agregan el historial cronológico de los reclamos de seguros (`auto_claim_events_list`/`get`/`create`/`update`/`delete`) y su evidencia (`auto_claim_event_attachment_list`/`add`/`delete`). Un evento tiene fecha, título, descripción opcional y formato abierto, sin categorías; la fecha no puede ser futura ni anterior al hecho del reclamo. `auto_claim_event_attachment_add` acepta hasta **512 KiB decodificados** en base64, valida la firma real, deduplica por `sha256` y limita a 20 adjuntos por evento; los videos y archivos grandes se suben desde la UI. Las cinco de escritura declaran `dry_run` (`true` por defecto) y la compuerta de escritura. Los binarios viven en el volumen de datos (`DATA_DIR/autos/{autoID}/claims/{claimID}/events/{eventID}/`), nunca en SQLite, y se descargan por HTTP con soporte de `Range`. El detalle está en [autos.md](autos.md).

Las **4 tools de SPEC-192** agregan el kilometraje por vehículo y el nivel de combustible en barras (`auto_mileage_logs_list`/`create`/`update`/`delete`) y amplían `autos_create`/`autos_update`/`autos_list`/`autos_delete` con `fuel_bars` (`clear_fuel_bars` en la edición, `2..20`, solo `car`/`motorcycle` no eléctricos). La migración `0079_auto_mileage_logs` crea `auto_mileage_logs` y agrega la columna nullable `autos.fuel_bars`; `fuel_level` va de `1` a `fuel_bars` en medias barras y `fuel_percent = round(fuel_level / fuel_bars * 100, 2)` es derivado y no se persiste. El `mileage` debe ser no decreciente por `(recorded_at, id)` (`mileage_out_of_order`); con `fuel_bars` configurado, `fuel_level` es obligatorio (`fuel_level_required`) y fuera de rango devuelve `fuel_level_out_of_range`; sin `fuel_bars`, `fuel_level` devuelve `fuel_bars_required`; bajar `fuel_bars` bajo el máximo registrado devuelve `fuel_bars_below_recorded_level` y limpiarlo con historial devuelve `fuel_bars_in_use` (409). Las tres de escritura declaran `dry_run` (`true` por defecto) y la compuerta. `autos_delete` arrastra también los registros de kilometraje. SPEC-193 suma `note` opcional (máximo 1000 caracteres, recortado; vacío se guarda como `NULL`; en la edición, omitido conserva y `""` limpia) a `auto_mileage_logs_create`/`update`/`list` y la migración `0080_auto_mileage_log_note` (que también agrega `photo_updated_at` nullable); la foto opcional es solo UI/HTTP (`/api/autos/{id}/mileage-logs/{log_id}/photo`) y el MCP no la administra, sin nuevas tools ni contadores. El detalle está en [autos.md](autos.md).

`debt_bills_pay` (SPEC-177) fue la primera escritura del toolset de deudas: registra el pago de **una** cuota por el monto completo, exige `debt_id` + `bill_id`, valida que la cuota pertenezca a la deuda, no acepta fechas futuras ni pagos parciales y previsualiza con `dry_run=true` por defecto. `debt_bills_payment_reference_update` (SPEC-178) es la segunda: edita **solo** `payment_reference` de una cuota **ya pagada**, sin tocar `status`, `paid_at`, monto ni fecha, con `dry_run=true` por defecto, `expected_reference` opcional para detectar carreras y errores accionables (`bill_not_paid`, `reference_in_use`, `reference_conflict`). `debt_bills_payment_date_update` (SPEC-185) es la tercera: corrige **solo** `paid_at` de una cuota **ya pagada**, acepta `debt_id` opcional para validar pertenencia y estado, exige una fecha de calendario no futura, admite `expected_paid_at` como control de concurrencia y devuelve `days_vs_due` (días de calendario contra el vencimiento). Registra la fecha real de la transacción, no la de la carga. Ninguna de las tres paga facturas de servicios: para esas está `bills_pay`, y las descripciones se remiten entre sí. El detalle está en [debts.md](debts.md).

Las **6 tools de SPEC-179** convierten el toolset de pensión en **lectura + escritura**: `pension_records_create`, `pension_records_list`, `pension_records_get`, `pension_records_update`, `pension_records_delete` y `pension_records_pay`, sobre la entidad `support_records`. El alta valida mes cerrado y duplicado antes de escribir y devuelve `duplicate_record` con el `id` existente; el listado filtra por `period`, `child_id` y `status` y devuelve totales por moneda; el detalle expone `has_proof` sin el comprobante; la edición hace merge parcial y solo opera sobre `pending`; el borrado usa el endpoint nuevo `DELETE /api/pension/records/{id}` y solo acepta `pending` de meses abiertos; y el pago lleva un registro `pending` a `paid` por el monto completo, con `already_paid` como resultado no-error. Las cuatro de escritura declaran `dry_run` (`true` por defecto) y la compuerta. `pension_catalogs_list` suma `payment_methods` (cinco formas con `value` y `label`) y `description` en las categorías. El detalle está en [pension.md](pension.md).

La **tool de SPEC-182** agrega el resumen financiero por rango: `pension_finance_summary` es de **solo lectura**, no requiere `dry_run` ni la compuerta, y consulta `GET /api/pension/finance/summary` en una sola llamada. Acepta `from`/`to` (`YYYY-MM`, por defecto los últimos 12 meses, máximo 60), `child_id`, `category_id`, `status` e `include_series`, y devuelve totales por moneda con desgloses por categoría, hijo, estado y mes. Nunca suma monedas distintas. Complementa a `pension_month_summary` (un mes con salarios y cierre) y a `pension_records_list` (listado CRUD de un mes); sus descripciones remiten entre sí. El detalle está en [pension.md](pension.md).


Las **12 tools de SPEC-180** agregan residenciales y gastos comunes y cierran el CRUD de `homes`. `residentials_create`/`get`/`list`/`update`/`delete` cubren el CRUD de `residentials`; `residential_expenses_create`/`get`/`list`/`update`/`delete` el de `residential_expenses` (gastos de un solo pago, imputados a una casa o generales del residencial); y `homes_get`/`homes_delete` completan la lectura y el borrado lógico de casas. `homes_create`/`homes_update` aceptan `residential`/`residential_id` (`homes_update` además `clear_residential`); `services_create`/`services_update` etiquetan un servicio recurrente como gasto común con `residential`/`residential_id` solo con `scope=home` y validan que coincida con el residencial de la casa (`services_update` acepta `clear_residential`); `entities_search` acepta `entity=residential` y devuelve `residential_id`/`residential_name` en casas y `residential_id` en servicios. `residentials_create`/`residentials_update` no tienen `dry_run`; `residentials_delete`, `residential_expenses_create`/`update`/`delete` y `homes_delete` previsualizan con `dry_run=true` por defecto. El detalle está en [residential.md](residential.md) y [entities.md](entities.md).

Las **8 tools de SPEC-183** agregan el inventario de dispositivos por vivienda sobre el módulo `home.device` de SPEC-166. `home_device_type_list`, `home_device_list` y `home_device_get` son de **lectura**; `home_device_create`, `home_device_update`, `home_device_delete`, `home_device_status` y `home_device_type_create` escriben y previsualizan con `dry_run=true` por defecto. Las tools **registran inventario**, no controlan el dispositivo: no abren conexiones, no resuelven DNS y no aceptan tokens ni contraseñas. `home_device_update` hace merge parcial (omitir conserva, `year: 0` y las cadenas vacías limpian, `attributes: []`/`capabilities: []` vacían la lista); `home_device_status` archiva o restaura sin borrar datos y `home_device_delete` es el último recurso con `dry_run=true` por defecto. `home_device_list` no devuelve `notes`, `host` ni `integration_ref`; solo `home_device_get` y las respuestas de escritura los exponen. El detalle está en [home-devices.md](home-devices.md).

Las **19 tools de la Ola 1 de SPEC-154** son de solo lectura, reutilizan endpoints existentes y no agregan la compuerta de escritura. Las que pueden devolver datos personales o secretos aplican una lista de omisión o una allowlist: `alerts_list` omite `speech`, `settings_status` expone solo una allowlist (sin secretos, emails ni chat IDs), `automation_accounts_list` y `automation_runs_list` omiten `identifier`, `webhook_url` y payloads, y las `rental_*` omiten emails y teléfonos de primer nivel.

Las **7 tools de escritura de reparaciones del hogar** respetan `dry_run` y la compuerta: `home_maintenance_create` (SPEC-157) da de alta la reparación vacía; `home_maintenance_update` (SPEC-159) edita la cabecera con merge parcial y no toca las líneas; `home_maintenance_labor_register` y `home_maintenance_supplies_register` (SPEC-155) resuelven o crean el mantenimiento del día y deduplican por línea; `home_maintenance_item_update` (SPEC-159) edita una línea y devuelve los totales recalculados; `home_maintenance_item_delete` (SPEC-159) borra una línea sin borrar la cabecera; y `home_maintenance_item_move` (SPEC-157) mueve líneas a otra reparación del mismo hogar, con destino existente o creado en la misma transacción. `home_maintenance_list` y `home_maintenance_get` (SPEC-159) son de lectura.

El **toolset de reportes de vivienda** (SPEC-165) agrega tres tools de lectura y siete de escritura sobre el módulo `home.workrequest` de SPEC-164. `home_work_request_list`, `home_work_request_get` y `home_work_request_attachment_list` consultan los reportes pendientes, convertidos y descartados, con el conteo de evidencia y, en el detalle, los metadatos de fotos y videos, incluido `sha256`. `home_work_request_create` da de alta un reporte en estado `reported`, sin costos, y acepta `client_request_id` para reintentos idempotentes; `home_work_request_update` edita la cabecera con merge parcial sin cambiar el estado; `home_work_request_convert` lo convierte en una reparación vacía de `home.maintenance`; y `home_work_request_status` lo descarta o reactiva. Las tools de evidencia permiten emitir un link de carga con token HMAC (`attachment_upload_link`), cargar archivos pequeños en base64 (`attachment_add`) y borrar adjuntos (`attachment_delete`). Las siete de escritura respetan `dry_run` (`true` por defecto) y la compuerta. La web conserva su flujo de carga y descarga; el video se almacena pero el agente no lo analiza ni lo describe. El detalle está en [home-work-requests.md](home-work-requests.md).

El **toolset de presupuesto** (SPEC-163) agrega cuatro tools de lectura y una de escritura sobre el módulo estilo YNAB de SPEC-093. Las lecturas no dependen de la compuerta y sirven para que el agente mapee un gasto a su categoría y su cuenta: `budget_categories_list` devuelve los grupos con sus categorías activas, `budget_accounts_list` las cuentas del presupuesto con su moneda y saldo calculado, `budget_transactions_list` las transacciones de un mes y `budget_month_view` la vista mensual con `assigned`, `activity` y `available` por moneda. `budget_transactions_create` registra un gasto (`outflow`), deriva el mes de la fecha y la moneda de la cuenta, resuelve la categoría por ID o por nombre exacto y deduplica por fecha, categoría, monto y `payee`; respeta `dry_run` y la compuerta.

SPEC-176 amplía ese toolset de **5 a 8 tools** (5 de lectura y 3 de escritura) y agrega la **referencia de documento** (`document_ref`) como identidad de la factura: se guarda normalizada (mayúsculas, espacios colapsados, máximo 64 caracteres) con un índice parcial no único, viaja en las lecturas y en el alta, y se usa para deduplicar en todos los meses. `budget_transactions_get` lee una transacción por `id` sin conocer el mes; `budget_transactions_update` edita con merge parcial —`document_ref` ausente conserva, `""` limpia— y devuelve `before`/`after`; `budget_transactions_delete` exige `confirm=true` y hace borrado lógico. Las dos de escritura previsualizan con `dry_run=true` por defecto y declaran `destructiveHint` según corresponda (`update=false`, `delete=true`). La deduplicación por referencia devuelve `matched_by=document_ref`; la heurística de SPEC-163 sigue vigente con `matched_by=heuristic`, y `allow_duplicate=true` permite el override con `warnings`. `budget_transactions_list` acepta `document_ref` como alternativa a `year`/`month`. El detalle está en [budget.md](budget.md).

## Contrato congelado, manifiesto de impacto y cobertura CRUD

El catálogo se controla con:

- [`impact.json`](impact.json) — manifiesto de dependencias: entrypoints, archivos de backend, endpoints, tests y documentación. Lo valida `./scripts/check-mcp-impact.sh --check-map` y lo exige el hook `pre-commit`. El formato, los comandos y el flujo de trabajo están en [impact.md](impact.md).
- [`crud-coverage.json`](crud-coverage.json) — manifiesto de cobertura CRUD por entidad: `create`, `read`/`list`, `update` y `delete`, cada uno con una tool existente. Lo exige la regla **DELIV-MCP-CRUD**: toda entidad CRUD creada o modificada por una spec debe tener las cuatro operaciones. Lo valida `./scripts/check-mcp-crud-coverage.sh --staged` (o `--check-map`) desde el hook `pre-commit`.
- [`contracts.json`](contracts.json) — golden de `tools/list`: nombres, descripciones, esquemas de entrada/salida y anotaciones. `TestToolContracts` (`internal/mcp/tools/all/contract_test.go`) falla si el contrato cambia sin actualizar el archivo.
- `TestMCPBackendContract` (`internal/api/mcp_backend_contract_test.go`) — sin golden: recorre API key → router → handler → servicio → storage → JSON con una DB temporal y detecta drift de rutas, tags JSON, auth o `source=mcp`.

Un cambio de contrato es intencional solo si la spec lo declara. Para regenerar el golden:

```bash
go test ./internal/mcp/tools/all -run TestToolContracts -update-contracts
```

Después revisá el diff de `contracts.json`, corré el test sin `-update-contracts` y verificá el impacto:

```bash
go test ./internal/mcp/...
go test ./internal/api -run TestMCPBackendContract
./scripts/check-mcp-impact.sh --staged --gate
./scripts/check-mcp-crud-coverage.sh --staged
```

## Mismos tools en stdio y HTTP

El catálogo no cambia según el transporte. `p40la-mcp` monta el mismo `mcp.Server` en stdio (Claude Desktop/Code local, OpenCode) y en Streamable HTTP (`/mcp`, claude.ai). No hay tools “remotas” ni permisos distintos por cliente: la API key global tiene todos los permisos y el `subject` OAuth (`owner`) es solo un identificador de auditoría.

Lo que cambia es la **compuerta de escritura**:

| Transporte | Lectura (las 56 tools de solo lectura) | Escritura (`dry_run=false` en facturas, deudas, autos —incluidos alquileres, cargas de combustible, kilometraje con nivel de combustible, inspecciones ignoradas, historial de reclamos y evidencia—, presupuesto —alta, edición y borrado—, reparaciones, reportes, pensión —alta, edición, borrado y pago—, borrado de residenciales, gastos comunes —alta, edición y borrado—, dispositivos —alta, edición, borrado, estado y tipo— y borrados de entidades —incluido `homes_delete`—; altas y ediciones de entidades, altas y ediciones de residenciales y banca sin `dry_run`) |
|---|---|---|
| stdio | Siempre disponible | Requiere `P40LA_MCP_ALLOW_WRITES=true` |
| HTTP | Siempre disponible | Requiere `P40LA_MCP_ALLOW_WRITES=true` **y** `P40LA_MCP_REMOTE_WRITES=true` |

Si falta la compuerta remota, la tool responde:

```json
{
  "error": "writes_disabled",
  "message": "Las escrituras están deshabilitadas en este servidor MCP.",
  "hint": "Definí P40LA_MCP_ALLOW_WRITES=true y P40LA_MCP_REMOTE_WRITES=true, o repetí con dry_run=true para previsualizar."
}
```

En las tools de banca, que no tienen `dry_run`, el `hint` omite esa alternativa y solo indica las variables de la compuerta.

El modo HTTP no agrega tools nuevas ni cambia los schemas de entrada. Los límites de body (1 MiB), rate limit y auditoría son del servidor, no de cada tool. Ver [http.md](../http.md), [oauth.md](../oauth.md) y [security.md](../security.md).

En las tools sin `dry_run` (altas, `homes_update`, `services_update`, `institutions_update`, `residentials_create`, `residentials_update` y banca) el `hint` solo pide habilitar las variables, porque no existe previsualización. La compuerta se evalúa antes de validar la entrada: sin permisos, la tool no llama al backend.

## Respuestas

Las tools devuelven contenido de texto JSON y `structuredContent` con el mismo objeto. Los errores de negocio usan `isError=true` y un objeto:

```json
{
  "error": "invalid_range",
  "message": "el período final no puede ser anterior al inicial",
  "hint": "Usá from y to en formato YYYY-MM"
}
```

## Anotaciones MCP

- Lectura: las **56 tools de solo lectura** (`bills_list`, `entities_search`, `services_get`, `homes_get`, `residentials_list`, `residentials_get`, `residential_expenses_list`, `residential_expenses_get`, `autos_list`, `autos_inspection_alerts`, `auto_inspections_list`, `auto_rentals_list`, `auto_fuel_logs_list`, `auto_mileage_logs_list`, `autos_finance_summary`, `auto_claim_events_list`, `auto_claim_events_get`, `auto_claim_event_attachment_list`, `bank_accounts_search`, `credit_cards_search`, las vistas de facturas y las de pensión —incluidas `pension_finance_summary`, `pension_records_list` y `pension_records_get`—, alquileres, deudas (`debt_bills_list`), estados de cuenta, reparaciones y reportes de vivienda —incluidos `home_maintenance_get`, `home_work_request_list`, `home_work_request_get` y `home_work_request_attachment_list`—, dispositivos (`home_device_type_list`, `home_device_list`, `home_device_get`), automatizaciones, alertas, configuración y presupuesto —incluido `budget_transactions_get`—) usan `readOnlyHint=true` y `openWorldHint=false`. Ninguna declara `destructiveHint` ni modifica datos.
- Escritura idempotente de facturas y autos: `bills_generate`, `bills_pay`, `autos_update`, `auto_rentals_update`, `auto_fuel_logs_update` y `auto_mileage_logs_update` usan `destructiveHint=false`, `idempotentHint=true`, `openWorldHint=false`.
- Deudas: `debt_bills_pay` declara `readOnlyHint=false`, `destructiveHint=true` (el pago no se revierte desde la API ni por MCP), `idempotentHint=true` (repetir no duplica y devuelve `status=already_paid`, que no es error) y `openWorldHint=false`. `debt_bills_payment_reference_update` declara `readOnlyHint=false`, `destructiveHint=true` (sobrescribe la referencia anterior, que no se conserva), `idempotentHint=true` (repetir la misma referencia devuelve `unchanged`) y `openWorldHint=false`. `debt_bills_payment_date_update` declara `readOnlyHint=false`, `destructiveHint=true` (sobrescribe la fecha de pago anterior, que no se conserva), `idempotentHint=true` (repetir la misma fecha devuelve `unchanged`) y `openWorldHint=false`. Sus anotaciones quedan congeladas en `contracts.json`.
- Pensión: `pension_finance_summary`, `pension_records_list` y `pension_records_get` declaran `readOnlyHint=true` y `openWorldHint=false`. `pension_records_create` declara `destructiveHint=false` e `idempotentHint=false`; `pension_records_update`, `pension_records_delete` y `pension_records_pay` declaran `destructiveHint=true` e `idempotentHint=true` (la edición y el borrado reenvían el mismo estado final; el pago repetido devuelve `already_paid`); todas con `openWorldHint=false`. Sus anotaciones quedan congeladas en `contracts.json`.
- Autos (altas y kilometraje): `autos_create`, `autos_maintenance_register`, `autos_inspection_register`, `autos_insurance_register` y `auto_mileage_logs_create` usan `destructiveHint=false`, `idempotentHint=false`, `openWorldHint=false`. `auto_mileage_logs_delete` declara `destructiveHint=false`, `idempotentHint=false`, `openWorldHint=false`.
- Borrado de vehículos: `autos_delete` declara `destructiveHint=true`, `idempotentHint=false` y `openWorldHint=false`; elimina el vehículo y su historial, exige `dry_run` y la compuerta, y repetir devuelve `not_found`.
- Inspecciones ignoradas: `auto_inspections_ignore` declara `destructiveHint=false`, `idempotentHint=false` y `openWorldHint=false`; agrega un registro sin fecha, centro, costo ni moneda y repetir devuelve `inspection_year_conflict`. `auto_inspections_update` declara `idempotentHint=true`; `auto_inspections_delete` declara `idempotentHint=false` y ambos mantienen `destructiveHint=false` y `openWorldHint=false`.
- Alquileres de autos: `auto_rentals_create` y `auto_rentals_delete` declaran `destructiveHint=false`, `idempotentHint=false`, `openWorldHint=false`; `auto_rentals_update` declara `destructiveHint=false`, `idempotentHint=true`, `openWorldHint=false`. Sus anotaciones quedan congeladas en `contracts.json`.
- Cargas de combustible: `auto_fuel_logs_list` declara `readOnlyHint=true` y `openWorldHint=false`. `auto_fuel_logs_create` y `auto_fuel_logs_delete` declaran `destructiveHint=false`, `idempotentHint=false`, `openWorldHint=false`; `auto_fuel_logs_update` declara `destructiveHint=false`, `idempotentHint=true`, `openWorldHint=false`. Sus anotaciones quedan congeladas en `contracts.json`.
- Historial de reclamos y evidencia: `auto_claim_events_list`, `auto_claim_events_get` y `auto_claim_event_attachment_list` declaran `readOnlyHint=true` y `openWorldHint=false`. `auto_claim_events_create` declara `destructiveHint=false`, `idempotentHint=false` y `openWorldHint=false`; `auto_claim_events_update` y `auto_claim_event_attachment_add` declaran `destructiveHint=false`, `idempotentHint=true` y `openWorldHint=false`; `auto_claim_events_delete` y `auto_claim_event_attachment_delete` declaran `destructiveHint=false` y `openWorldHint=false`, sin `idempotentHint`. Sus anotaciones quedan congeladas en `contracts.json`.
- Reparaciones del hogar: `home_maintenance_create`, `home_maintenance_labor_register` y `home_maintenance_supplies_register` son aditivas y declaran `destructiveHint=false`, `idempotentHint=false`, `openWorldHint=false`; el alta no deduplica y las de registro deduplican por día antes de escribir, pero dos llamadas concurrentes podrían crear líneas distintas. `home_maintenance_item_move` declara `destructiveHint=true` (con `delete_source_if_empty=true` puede borrar la reparación de origen), `idempotentHint=false` y `openWorldHint=false`. Las ediciones `home_maintenance_update` y `home_maintenance_item_update` declaran `destructiveHint=true` (reemplazan la cabecera o la línea completa), `idempotentHint=true` y `openWorldHint=false`. `home_maintenance_item_delete` declara `destructiveHint=true`, `idempotentHint=true` (repetir el borrado no cambia el estado, aunque el segundo intento devuelve `item_not_found`) y `openWorldHint=false`. Sus anotaciones quedan congeladas en `contracts.json`.
- Reportes de vivienda: `home_work_request_list`, `home_work_request_get` y `home_work_request_attachment_list` declaran `readOnlyHint=true` y `openWorldHint=false`. `home_work_request_create` es aditiva y declara `destructiveHint=false`, `idempotentHint=false` y `openWorldHint=false`: con `client_request_id` evita duplicados, pero sin la clave repetir crea otro reporte. `home_work_request_update` y `home_work_request_status` declaran `destructiveHint=true`, `idempotentHint=true` y `openWorldHint=false`; `home_work_request_convert` declara `destructiveHint=true`, `idempotentHint=false` y `openWorldHint=false` porque crea una reparación y enlaza el reporte. `home_work_request_attachment_upload_link` declara `destructiveHint=false`, `idempotentHint=false` y `openWorldHint=true` porque emite una URL y un token de corta vida hacia el origen del backend. `home_work_request_attachment_add` declara `destructiveHint=false`, `idempotentHint=true` y `openWorldHint=false` (deduplica por `sha256`). `home_work_request_attachment_delete` declara `destructiveHint=true`, `idempotentHint=true` y `openWorldHint=false`. Sus anotaciones quedan congeladas en `contracts.json`.
- Altas de entidades: `homes_create`, `institutions_create`, `banks_create` y `services_create` usan `destructiveHint=true`, `openWorldHint=false`. No declaran `idempotentHint`.
- Ediciones de entidades: `homes_update`, `services_update` e `institutions_update` usan `destructiveHint=true`, `idempotentHint=true`, `openWorldHint=false`. No tienen `dry_run`.
- Borrados de entidades: `homes_delete`, `services_delete` e `institutions_delete` usan `destructiveHint=true`, `idempotentHint=false`, `openWorldHint=false`. Previsualizan con `dry_run=true` por defecto.
- Residenciales y gastos comunes: `residentials_create` y `residential_expenses_create` declaran `destructiveHint=true`, `idempotentHint=false` y `openWorldHint=false`; `residentials_update` y `residential_expenses_update` declaran `destructiveHint=true`, `idempotentHint=true` y `openWorldHint=false`; `residentials_delete` y `residential_expenses_delete` declaran `destructiveHint=true`, `idempotentHint=false` y `openWorldHint=false`. Las seis escrituras dependen de la compuerta; los borrados y las tres tools de gastos previsualizan con `dry_run=true`. Sus anotaciones quedan congeladas en `contracts.json`.
- Escritura de banca: las altas y ediciones usan `destructiveHint=true` y `openWorldHint=false`. Las ediciones (`*_update`) usan `idempotentHint=true`; las altas (`*_create`) usan `idempotentHint=false`.
- Dispositivos por vivienda: `home_device_type_list`, `home_device_list` y `home_device_get` declaran `readOnlyHint=true` y `openWorldHint=false`. `home_device_create` declara `destructiveHint=false`, `idempotentHint=false`, `openWorldHint=false`; `home_device_update`, `home_device_delete` y `home_device_status` declaran `destructiveHint=true`, `idempotentHint=true`, `openWorldHint=false`; `home_device_type_create` declara `destructiveHint=false`, `idempotentHint=false`, `openWorldHint=false`. Ninguna abre conexiones hacia dispositivos. Sus anotaciones quedan congeladas en `contracts.json`.
- Presupuesto: las cinco tools de lectura (`budget_categories_list`, `budget_accounts_list`, `budget_transactions_list`, `budget_transactions_get` y `budget_month_view`) declaran `readOnlyHint=true` y `openWorldHint=false`. `budget_transactions_create` y `budget_transactions_update` declaran `destructiveHint=false`, `idempotentHint=false` y `openWorldHint=false`; `budget_transactions_delete` declara `destructiveHint=true`, `idempotentHint=false` y `openWorldHint=false` porque elimina el registro. El alta busca duplicados por referencia y por heurística, y la edición por referencia, antes de escribir, pero dos llamadas concurrentes podrían crear dos filas. Sus anotaciones quedan congeladas en `contracts.json`.

`destructiveHint=false` en facturas y en la mayoría de las tools de autos significa que son aditivas o actualizan estado, no borran datos. `auto_rentals_delete`, `auto_inspections_delete`, `auto_fuel_logs_delete`, `auto_mileage_logs_delete`, `auto_claim_events_delete` y `auto_claim_event_attachment_delete` declaran `false` aunque eliminen el registro o el archivo; por eso exigen `dry_run` y no son idempotentes. `autos_delete` declara `true` de forma conservadora porque borra el vehículo con su historial. En pensión, el alta es la única no destructiva; la edición, el borrado y el pago declaran `true` de forma conservadora. En las altas, ediciones y borrados de entidades y en banca el valor es `true` de forma conservadora: las altas y ediciones no garantizan ser seguras ante reintentos y las ediciones o borrados modifican datos existentes. La confirmación humana sigue siendo obligatoria por el impacto en los datos. `autos_insurance_register` declara `idempotentHint=false`; repetir con el mismo `service_id` devuelve `already_exists` y no crea un duplicado.
