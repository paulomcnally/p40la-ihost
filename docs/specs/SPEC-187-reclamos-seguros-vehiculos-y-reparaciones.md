---
title: "Reclamos en seguros de vehículos y vínculo con reparaciones"
id: "SPEC-187"
status: "released"
author: "opencode"
created: "2026-12-10"
updated: "2026-12-10"
release: "v0.5.42 — 2026-12-10 — app https://github.com/paulomcnally/p40la-ihost/actions/runs/48721832917 — MCP mcp-v0.6.16 https://github.com/paulomcnally/p40la-ihost/actions/runs/48721836823 — merge 9cca6779 — bump 1a74c3cf"
github_issue: 190
---

# Reclamos en seguros de vehículos y vínculo con reparaciones

**ID**: SPEC-187  
**Estado**: released  
**Autor**: opencode  
**Creado**: 2026-12-10  
**Actualizado**: 2026-12-10  
**Release**: app `v0.5.42` (2026-12-10, [workflow 48721832917](https://github.com/paulomcnally/p40la-ihost/actions/runs/48721832917)) · MCP `mcp-v0.6.16` ([workflow 48721836823](https://github.com/paulomcnally/p40la-ihost/actions/runs/48721836823)) · merge `9cca6779` · bump `1a74c3cf`

---

## 1. Resumen Ejecutivo

Hoy el detalle de un vehículo muestra sus pólizas en la pestaña **Seguros**, pero no existe ninguna forma de registrar un **reclamo** (siniestro) contra una póliza. Tampoco hay vínculo entre un reclamo y una reparación del vehículo, aunque el producto ya registra reparaciones con **mano de obra** e **insumos** en la pestaña **Mantenimientos** (`auto_maintenances` + `auto_maintenance_items`). El usuario cree que la sección ya existe; la investigación confirma que **no existe**: no hay tabla, endpoint, tool MCP, texto i18n ni componente de reclamos en el repo. Lo que sí existe y debe reutilizarse es la póliza (`services` con `scope='auto'` + `auto_services.coverage_type`) y la reparación (`auto_maintenances` con líneas `labor`/`supplies`).

Esta spec agrega una sección **Reclamos** dentro de la pestaña Seguros del vehículo. Cada reclamo se asocia a una póliza y a su **cobertura** (el producto modela una sola cobertura por póliza: `daños_a_terceros` o `full_cover`), registra fecha del hecho, fecha de presentación, número de siniestro opcional, descripción, estado (`submitted`, `approved`, `rejected`) y montos opcionales reclamado/aprobado. Cuando el reclamo se aprueba, se puede **registrar una reparación** (o asociar una existente) mediante una nueva columna nullable `auto_maintenances.claim_id`. Los costos de mano de obra e insumos siguen viviendo en la reparación —donde realmente se incurren— y el detalle del reclamo los muestra agregados por moneda. No se duplica el CRUD de reparaciones ni el de pólizas.

El impacto en el iHost es bajo: una tabla nueva pequeña, una columna nullable con índice y una migración aditiva/reversible. No se agregan dependencias de Go ni de frontend, no se suman procesos y los cálculos de totales son consultas indexadas. El cambio respeta las capas `handler → service → storage`, las reglas de UI/UX del proyecto y la cobertura MCP obligatoria: se agregan las tools CRUD de reclamos y se completan las tools CRUD de mantenimientos que faltaban, porque esta spec modifica esa entidad (`DELIV-MCP-CRUD`).

> **No se copian reglas en la spec.** Se citan por ID desde `docs/rules/` y se declaran en la sección 2.

---

## 2. Cumplimiento de reglas

Reglas del proyecto aplicables a esta spec (índice: `docs/rules/00-index.md`).

| Regla | Cómo la cumple la spec | Criterio |
|---|---|---|
| `ARCH-STACK` | Go + SQLite + React/Tailwind existentes; sin dependencias nuevas | `CA-NF-002` |
| `ARCH-FOLDERS` / `ARCH-LAYERS` | Archivos nuevos en `models`, `storage`, `services`, `api`; SQL solo en `storage`; el handler solo parsea y responde | `CA-ARCH-LAYERS` |
| `ARCH-MODULES` | N/A: la feature se integra al dominio autos existente (`internal/{models,storage,services,api}`), no crea un módulo con namespace | — |
| `ARCH-IHOST` | Una tabla, una columna y tres índices; sin procesos ni cachés nuevos | `CA-ARCH-IHOST` |
| `ARCH-GO` | `gofmt`, errores explícitos, nombres en inglés, `log/slog` solo si hace falta | `CA-TEST-LOCAL` |
| `ARCH-MCP-TOOLS-MAP` | Las tools nuevas se registran con `mcp.AddTool` y nombre literal; `impact.json` se actualiza; `--check-map` pasa | `CA-DELIV-MCP-IMPACT` |
| `UI-SELECT` | Póliza, estado, moneda y reclamo (en el mantenimiento) usan `components/Select.tsx`; moneda y reclamo son `searchable` | `CA-UI-SELECT` |
| `UI-SELECT-ADD` | N/A: los selectores de póliza y reclamo listan entidades existentes; no crean entidades desde el dropdown | — |
| `UI-NUMBER-INPUT` | Monto reclamado y monto aprobado usan `NumberInput`; no se agregan archivos a `number-input-legacy.txt` | `CA-UI-NUMBER-INPUT` |
| `UI-PHONE-INPUT` | N/A: no se agregan campos de teléfono | — |
| `UI-INPUT-TOKENS` | Inputs y textareas del modal usan `bg-card`, `text-text`, `border-border` y `min-h-[44px]` | `CA-UI-DARKMODE` |
| `UI-DARKMODE` | Sub-pestaña, cards, modal y detalle se verifican en tema claro y oscuro | `CA-UI-DARKMODE` |
| `UI-TOGGLE` | N/A: el estado del reclamo es un enum de 3 valores, no un booleano | — |
| `UI-LIST-PATTERN` | Reclamos se listan en cards con `CardMenu`; no hay formularios inline | `CA-UI-LIST-PATTERN` |
| `UI-CREATE-MENU` | El alta de reclamo vive en el `CardMenu` de la sub-pestaña y en el estado vacío; no hay botón «+» ni «Crear» suelto | `CA-UI-CREATE-MENU` |
| `UI-EDIT-LABEL` | Editar/Eliminar usan `app.edit` / `app.delete` | `CA-UI-EDIT-LABEL` |
| `UI-TABS` | Las sub-pestañas Vigentes/Vencidos/Reclamos usan `components/Tabs.tsx`; el estado del reclamo usa `Select`; no hay roles a mano | `CA-UI-TABS` |
| `UI-I18N` | Todas las claves nuevas existen en `frontend/public/i18n/{es,en}.json` con paridad | `CA-UI-I18N` |
| `UI-STYLE` | Tokens `rounded-ios`, `shadow-ios`, `bg-card`, `text-text-secondary`; patrón iOS | `CA-UI-STYLE` |
| `UI-GUARDRAIL` | `check:ui`, `check:i18n`, `check:numbers` y `npm run build` pasan | `CA-UI-GUARDRAIL` |
| `UX-BACK` | El detalle de reclamo se registra en `BACK_ROUTES` y vuelve a `/autos/{id}?tab=seguros&view=claims`; no hay link «←» en el contenido | `CA-UX-BACK` |
| `UX-MODAL` | `ClaimModal` y el modal de reparación usan `z-[60]`, no cierran por click fuera y siempre muestran X/Cancelar | `CA-UX-MODAL` |
| `UX-MODAL-CONFIRM` | El borrado de reclamos reutiliza `DeleteModal`, que ya enfoca el input y acepta Enter con la palabra válida; no se crea otro modal de confirmación | `CA-UX-MODAL-CONFIRM` |
| `UX-DETAIL-ACTIONS` | Editar, Eliminar y Registrar reparación viven en el `CardMenu` del detalle de reclamo | `CA-UX-DETAIL-ACTIONS` |
| `UX-DETAIL-READONLY` | El detalle del reclamo es de solo lectura; los cambios se hacen en `ClaimModal` desde Editar | `CA-UX-DETAIL-READONLY` |
| `UX-PREREQ` | Un reclamo exige una póliza del auto; una reparación solo se asocia a un reclamo aprobado. Se valida en backend (400/404) y en frontend (aviso y acción oculta) | `CA-UX-PREREQ` |
| `UX-EMPTY` | Sin reclamos se muestra un estado vacío explicativo con el menú de alta; sin pólizas se mantiene el estado vacío de Seguros | `CA-UX-EMPTY` |
| `UX-LOADING` | Spinner al cargar y botón Guardar deshabilitado mientras guarda | `CA-UX-LOADING` |
| `UX-FEEDBACK` | Alta/edición/borrado muestran toast de éxito o error; los errores de validación se ven junto al campo | `CA-UX-FEEDBACK` |
| `UX-FORMS` | El modal tiene una acción primaria (Guardar) y una secundaria (Cancelar); valida antes de enviar | `CA-UX-FORMS` |
| `DATA-SQLITE` | SQL crudo con `database/sql`; WAL se mantiene | `CA-DATA-MIGRATIONS` |
| `DATA-MIGRATIONS` | `0075_auto_claims.up.sql` / `.down.sql`, reversibles; se prueban sobre copia de producción en `/tmp` | `CA-DATA-MIGRATIONS` |
| `DATA-NO-DROP` | No se toca `data/app.db`; las pruebas usan `/tmp/test-app.db` o copia de producción en `/tmp` | `CA-DATA-PRODCOPY` |
| `DATA-PRODCOPY` | Migración y consultas se validan contra una copia de producción en `/tmp`, con conteos, y la copia se borra | `CA-DATA-PRODCOPY` |
| `DATA-PROTECTED-SCHEMA` | N/A: no se modifica `debts` ni `debt_bills` | — |
| `SEC-NO-PII` | Sin patentes, pólizas, siniestros, montos ni talleres reales en spec, tests o commits; ejemplos `demo-*` | `CA-SEC-SYNTHETIC` |
| `SEC-SYNTHETIC` | Ejemplos con `Póliza Demo`, `SIN-DEMO-001`, `Taller Demo`, `Aseguradora Demo`, montos ficticios | `CA-SEC-SYNTHETIC` |
| `SEC-COMMIT` / `SEC-HOOKS` | `git diff --cached` revisado; hooks instalados; sin `--no-verify` | `CA-SEC-COMMIT` |
| `SEC-INCIDENT` | N/A si no hay incidente; protocolo vigente | — |
| `TEST-LOCAL` / `TEST-CHECKLIST` | `go build`, `go test`, `npm test`, `npm run check:*`, `npm run build` y prueba manual en local | `CA-TEST-LOCAL` |
| `TEST-MCP-CONTRACT` | `contracts.json` regenerado con intención; `go test ./internal/mcp/...` y `TestMCPBackendContract` verdes | `CA-TEST-MCP-CONTRACT` |
| `TEST-SERVER` / `TEST-TESTUSER` | Server local verificado con `check-server.sh` y usuario de prueba de `create-test-user.sh` | `CA-TEST-SERVER` |
| `TEST-KILLALL` | Nunca `pkill`; en sesiones paralelas se detiene solo el PID propio (receta R-004) | `CA-TEST-SERVER` |
| `TEST-USER-FLOW` | No se marca la spec como terminada sin confirmación manual del usuario (🤖) | `CA-TEST-USER-FLOW` |
| `DELIV-WORKTREE` | Todo el trabajo ocurre en `/home/paulomcnally/github/p40la-ihost-spec-187`, rama `feature/SPEC-187` | `CA-DELIV-WORKTREE` |
| `DELIV-CONFIRM` | Merge y push solo con confirmación explícita; sin `--force` | `CA-DELIV-CONFIRM` |
| `DELIV-COMMIT` | Commits `SPEC-187: ...` | `CA-DELIV-COMMIT` |
| `DELIV-HOOKS` | Hooks instalados; sin `--no-verify` | `CA-DELIV-HOOKS` |
| `DELIV-LABELS` | Issue con `spec/draft`; transiciones con labels válidos | `CA-DELIV-LABELS` |
| `DELIV-MCP-DOCS` / `DELIV-MCP-DOCS-SUBAGENT` | `docs/mcp/tools/autos.md`, `contracts.json`, `impact.json`, `crud-coverage.json` actualizados y redactados/revisados por un subagente | `CA-DELIV-MCP-DOCS` |
| `DELIV-MCP-IMPACT` / `DELIV-MCP-IMPACT-SUBAGENT` | Sección 6 completa, cada tool afectada con ruta de dependencia y contrato, y `Validación subagente:` registrada | `CA-DELIV-MCP-IMPACT` |
| `DELIV-MCP-CRUD` | `auto_claims` declarada como `crud` con create/read/list/update/delete; `auto_maintenances` declarada como `crud` y se completan sus tools list/get/update/delete en el mismo ciclo | `CA-DELIV-MCP-CRUD` |

---

## 3. Requerimientos

### 3.1 Requerimientos Funcionales (P0 — Obligatorios)

1. **REQ-001 — Entidad reclamo.** Crear la tabla `auto_claims` con: `id`, `auto_id`, `service_id` (póliza), `coverage_type` (snapshot de la cobertura), `claim_number`, `occurred_on` (fecha del hecho), `submitted_on` (fecha de presentación), `description`, `status` (`submitted|approved|rejected`), `claimed_amount`, `approved_amount`, `currency_id`, `resolved_on`, `notes`, `created_at`, `updated_at`. Agregar `auto_maintenances.claim_id` nullable con FK a `auto_claims(id)` e índice. La migración es `0075_auto_claims`.
2. **REQ-002 — CRUD HTTP.** Exponer `GET/POST /api/autos/{id}/claims` y `GET/PUT/DELETE /api/autos/{id}/claims/{claim_id}`, detrás de `authMiddleware`, con el envelope de errores existente `{error, message}`. La lista devuelve los reclamos ordenados por `occurred_on DESC, id DESC` e incluye `repair_count`.
3. **REQ-003 — Asociación a póliza y cobertura.** Al crear, el cliente envía `service_id`; el backend verifica que el servicio exista, que no esté borrado lógicamente, que tenga `scope='auto'` y que exista una fila en `auto_services` para `(auto_id, service_id)`. Luego copia `coverage_type` desde esa fila. El cliente **no** puede enviar ni cambiar `coverage_type`; si lo envía, se ignora (o se rechaza con `400 invalid_request` si difiere). La cobertura queda congelada como snapshot del hecho.
4. **REQ-004 — Presentación y estados.** Todo reclamo nuevo nace en `submitted` (Presentado). El `PUT` permite cambiar a `approved` o `rejected` y volver a `submitted`. `resolved_on` es obligatorio cuando el estado es `approved`/`rejected`, debe ser `>= submitted_on` y no futuro; en `submitted` debe quedar vacío. Al aprobar o rechazar, el frontend precarga la fecha de hoy.
5. **REQ-005 — Reparación asociada.** Una reparación es un `auto_maintenance` existente. Se asocia a un reclamo con `claim_id`. Se permite crear una reparación desde el detalle del reclamo (con `claim_id` precargado) o asociar/desasociar una existente desde el modal de mantenimiento (selector «Reclamo»). Solo se ofrecen reclamos `approved` del mismo auto; el backend rechaza con `400 claim_not_approved` cualquier vínculo a un reclamo no aprobado.
6. **REQ-006 — Costos de mano de obra e insumos.** Los costos siguen viviendo en `auto_maintenance_items` (`labor`/`supplies`) y se calculan como hoy (`labor_cost`, `supplies_cost`, `total_cost`). El detalle del reclamo lista sus reparaciones y muestra `totals_by_currency` con mano de obra, insumos y total **por moneda**, sin sumar monedas distintas. El reclamo no duplica ni recalcula esos costos.
7. **REQ-007 — Integridad del vínculo.** Borrar un reclamo con reparaciones asociadas responde `409 claim_has_repairs`. Pasar un reclamo con reparaciones de `approved` a `submitted`/`rejected` responde `409 claim_has_repairs`. Desasociar la póliza del auto (`DELETE /api/autos/{id}/services/{service_id}`) o eliminar el servicio con reclamos responde `409 service_has_claims`. Borrar una reparación asociada se permite y el reclamo deja de listarla; la FK `auto_maintenances.claim_id` usa `ON DELETE SET NULL` como red de seguridad, pero el servicio bloquea el borrado del reclamo con reparaciones.
8. **REQ-008 — Sub-pestaña Reclamos.** La pestaña **Seguros** del detalle del auto suma la sub-pestaña **Reclamos** (con ícono `shield` y contador). Solo se muestra si el auto tiene al menos una póliza. Orden: `Vigentes`, `Vencidos` (si hay vencidos) y `Reclamos`. El estado se refleja en `?tab=seguros&view=claims` para que el retorno desde el detalle funcione.
9. **REQ-009 — Listado y alta.** La sub-pestaña lista cards de reclamo ordenadas por fecha del hecho descendente. Cada card muestra estado (badge), cobertura, póliza/aseguradora, número de reclamo si existe, fecha del hecho, cantidad de reparaciones y monto reclamado si existe. El alta se hace desde el `CardMenu` («Presentar reclamo»); el estado vacío explica qué es un reclamo y mantiene el menú. No hay botón azul ni formulario inline.
10. **REQ-010 — Modal de reclamo.** `ClaimModal` crea y edita. Campos: póliza (`Select` de las pólizas del auto; obligatoria), cobertura (solo lectura, derivada de la póliza), número de reclamo/siniestro (opcional), fecha del hecho (obligatoria, no futura), fecha de presentación (obligatoria, default hoy, no futura y `>=` fecha del hecho), descripción (obligatoria), monto reclamado (`NumberInput`, opcional), moneda (`Select` searchable, default la de la póliza), notas (opcional) y estado (`Select`, solo en edición). Si el estado es `approved`, muestra monto aprobado (`NumberInput`, opcional) y fecha de resolución; si es `rejected`, solo fecha de resolución.
11. **REQ-011 — Detalle de reclamo.** `AutoClaimShowPage` en `/autos/:id/claims/:claimId` muestra en modo lectura: encabezado con estado y cobertura, datos de la póliza, fechas, montos, notas y la sección **Reparaciones asociadas** con una card por reparación (fecha, taller, mano de obra, insumos, total y enlace al detalle del mantenimiento). El `CardMenu` del detalle tiene Editar, Eliminar y —solo si el reclamo está aprobado— «Registrar reparación».
12. **REQ-012 — Reparación desde el reclamo.** «Registrar reparación» abre `MaintenanceModal` con `autoId` y el reclamo preseleccionado (selector bloqueado). Al guardar, la reparación queda vinculada y aparece en el detalle del reclamo; el usuario agrega mano de obra e insumos desde el detalle de la reparación, como hoy.
13. **REQ-013 — Indicador en mantenimientos.** El modal de mantenimiento (alta y edición) suma un `Select` «Reclamo» con los reclamos aprobados del auto y la opción «Sin reclamo». El listado y el detalle de un mantenimiento muestran un chip/enlace al reclamo cuando `claim_id` existe.
14. **REQ-014 — Validaciones del reclamo.** Ver §5.5. En resumen: auto existente (404), póliza asociada (400), fechas válidas y coherentes, descripción no vacía, estado válido, `resolved_on` coherente, montos `>= 0`, moneda existente (default la de la póliza) y reglas de integridad de REQ-007.
15. **REQ-015 — i18n y accesibilidad.** Todas las claves nuevas (`autos.claims.*`) existen en `es` y `en`; los badges tienen texto además del color; el modal tiene labels asociados y cierre accesible; las cards son navegables por teclado.
16. **REQ-016 — Migración y rollback.** `0075_auto_claims.up.sql` crea `auto_claims`, agrega `auto_maintenances.claim_id` y los índices. `.down.sql` elimina el índice y la columna, y luego la tabla. La migración no reescribe datos existentes; las reparaciones históricas quedan con `claim_id NULL`.
17. **REQ-017 — MCP de reclamos.** Agregar `auto_claims_list`, `auto_claims_get`, `auto_claims_create`, `auto_claims_update` y `auto_claims_delete`, con `dry_run` en las de escritura y validación de formulario antes de llamar al backend. `autos_maintenance_register` acepta `claim_id` opcional. Se actualizan manifiesto, contrato, cobertura CRUD, documentación y tests en el mismo ciclo.
18. **REQ-018 — MCP de mantenimientos (cobertura CRUD).** Como esta spec modifica `auto_maintenances`, completar las tools faltantes para cumplir `DELIV-MCP-CRUD`: `auto_maintenances_list`, `auto_maintenances_get`, `auto_maintenances_update` y `auto_maintenances_delete`. `auto_maintenances_update` permite cambiar `claim_id` (o quitarlo con `null`/`0`) y valida las mismas reglas que la API.
19. **REQ-019 — Sin regresiones.** Se conservan el alta/edición/borrado de pólizas, la separación Vigentes/Vencidos, la agrupación por institución, el alta/edición de mantenimientos con mano de obra e insumos, los adjuntos y el resumen financiero del auto (los reclamos **no** entran en finanzas).

### 3.2 Requerimientos Funcionales (P1 — Importantes)

1. **REQ-020 — Montos del reclamo.** `claimed_amount` y `approved_amount` son opcionales (default 0) y se muestran en el detalle y en la card cuando son mayores que cero. No se derivan del costo de las reparaciones: son datos declarados por el usuario.
2. **REQ-021 — Filtro por estado.** La sub-pestaña Reclamos permite filtrar por `Todos`, `Presentados`, `Aprobados` y `Rechazados` con un `Select` o chips; el default es `Todos`.
3. **REQ-022 — Atajo desde la póliza.** El `CardMenu` de `AutoInsuranceCard` agrega «Presentar reclamo», que abre `ClaimModal` con esa póliza preseleccionada y bloqueada. Es un atajo del mismo flujo, no un formulario distinto.
4. **REQ-023 — Resumen por moneda en el detalle.** La sección de reparaciones muestra `totals_by_currency` (mano de obra, insumos y total) y el conteo de reparaciones; si no hay reparaciones, muestra el estado vacío correspondiente.
5. **REQ-024 — Número de reclamo visible.** Si `claim_number` está vacío, la card y el detalle usan la fecha del hecho como título; si existe, se muestra como identificador principal.

### 3.3 Requerimientos Funcionales (P2 — Deseables)

1. **REQ-025 — Adjuntos del reclamo.** Fotos, denuncia, presupuesto o carta de rechazo. Requiere ampliar `auto_attachments.owner_type` con `claim`; queda fuera de esta spec para no rebuildear una tabla con datos.
2. **REQ-026 — Múltiples coberturas por reclamo.** El producto modela una cobertura por póliza; un reclamo que afecte varias coberturas requeriría un catálogo y una tabla puente. Fuera de alcance.
3. **REQ-027 — Pagos/indemnización.** Registrar el pago de la aseguradora, el recupero de franquicia y el resultado económico. Fuera de alcance; los reclamos no se integran a `autos_finance_summary`.
4. **REQ-028 — Historial de estados.** Auditoría append-only de transiciones con nota. Fuera de alcance; alcanza `status` + `resolved_on` + `updated_at`.
5. **REQ-029 — Reclamos de seguros de casa.** La sección se limita a seguros de vehículo. Un seguro `scope='home'` no ofrece reclamos en esta spec.
6. **REQ-030 — Validación de vigencia.** Rechazar un reclamo cuya fecha del hecho quede fuera de `start_date`/`end_date` de la póliza. Fuera de alcance porque hay pólizas legacy sin fechas y la regla no fue expresada por el usuario.

### 3.4 Requerimientos No Funcionales

- **Rendimiento**: la lista de reclamos se sirve con una consulta indexada `(auto_id, occurred_on DESC, id DESC)`; con 500 reclamos por auto debe responder por debajo de 150 ms en el iHost. El detalle hace una consulta de reparaciones y una de totales; sin N+1.
- **Memoria**: `auto_claims` ocupa ~250 bytes por fila; 500 reclamos ≈ 125 KB. Sin cachés ni workers nuevos.
- **Seguridad**: todos los endpoints nuevos pasan por `authMiddleware`; las tools MCP respetan `dry_run` y `P40LA_MCP_ALLOW_WRITES`. No se guardan datos de tarjetas, documentos ni PII.
- **Almacenamiento**: migración aditiva y reversible; no se reescriben tablas existentes salvo `ALTER TABLE auto_maintenances ADD COLUMN`.
- **Disponibilidad**: sin cambios en el health check ni en el arranque; si la migración falla, el server no levanta (comportamiento actual) y se restaura la copia previa.
- **iHost**: sin dependencias nuevas de Go ni npm; el binario no crece de forma apreciable.

---

## 4. Investigación y Decisiones Técnicas

### 4.1 Contexto investigado

**Código actual (verificado en `main` al 2026-12-10):**

- **No existe reclamos.** `grep -ri "reclamo|siniestro|claim"` solo devuelve falsos positivos de OAuth (`UploadClaims` en `internal/modules/home/workrequest/token.go`) y `clients.claim()` de la PWA. No hay tabla, modelo, ruta, tool MCP, componente ni clave i18n de reclamos.
- **La póliza** es un `service` con `scope='auto'` (`services.auto_id`) más una ficha en `auto_services` con `coverage_type`, `policy_number`, `certificate` e `insurer_number` (SPEC-167). `coverage_type` solo admite `daños_a_terceros` y `full_cover` (`internal/services/auto_service.go:46`, `internal/services/service.go:258`). La lista del auto se obtiene con `GET /api/autos/{id}/services` (`AutoServiceStorage.ListByAuto`, ordenada por vigencia desde SPEC-175).
- **La reparación** existe como `auto_maintenances` + `auto_maintenance_items` (`labor`/`supplies`) con costos calculados en `AutoMaintenanceService.applyMaintenanceTotals` (`internal/services/auto_maintenance.go:307`). Tiene endpoints CRUD, adjuntos y una tool MCP de alta (`autos_maintenance_register`). No tiene `claim_id` ni tools MCP de list/get/update/delete.
- **La UI** del auto tiene tabs `finanzas`, `alquileres`, `mantenimientos`, `inspecciones`, `seguros`, `combustible` (`AutoShowPage.tsx:40`). La pestaña Seguros tiene sub-tabs Vigentes/Vencidos (SPEC-175) y cards `AutoInsuranceCard` con `CardMenu`. El mantenimiento tiene detalle propio (`AutoMaintenanceShowPage.tsx`) con tabs Mano de obra / Insumos / Facturas.
- **El MCP** expone `autos_insurance_register`, `autos_maintenance_register`, `auto_inspections_*`, `auto_fuel_logs_*` y alquileres. El manifiesto `impact.json` y la cobertura `crud-coverage.json` no declaran `auto_maintenances`.

**Fuentes externas consultadas:**

- SSN — [Seguros patrimoniales](https://www.argentina.gob.ar/superintendencia-de-seguros/conciencia-aseguradora/que-es-un-seguro/seguros-de-patrimoniales) y [preguntas frecuentes de automotor](https://www.argentina.gob.ar/superintendencia-de-seguros/portal-ciudadano/preguntas-frecuentes/automotor): coberturas típicas (RC, casco, robo, granizo) y distinción entre hecho, denuncia y reclamo.
- [Ley 17.418 de Seguros](https://www.argentina.gob.ar/normativa/nacional/ley-17418-39520/actualizacion): arts. 46 (denuncia), 56 (pronunciamiento) y 58 (prescripción). Se usan solo como contexto; la spec no implementa plazos legales.
- Salesforce — [Insurance Claims data model](https://trailhead.salesforce.com/content/learn/modules/insurance-for-financial-services-cloud-data-model/say-hello-to-insurance-claims): patrón de coberturas múltiples por siniestro y separación de montos.
- Allianz Argentina — [¿Qué es una franquicia?](https://www.allianz.com.ar/blog-allianz/franquicia.html): separación entre cobertura, franquicia y costo de reparación.

**Conclusión de la investigación externa:** el núcleo mínimo es un reclamo con **fecha del hecho distinta de la fecha de presentación**, estado explícito, moneda y montos separados; la reparación lleva el vínculo (no una tabla puente) y los costos se cargan en la reparación. Se adopta ese núcleo, recortado al alcance del producto existente.

### 4.2 Opciones evaluadas — dónde vive el reclamo

| Opción | Pros | Contras | Decisión |
|---|---|---|---|
| A. Reutilizar `home_work_request` como “reclamo” | Ya tiene estados y conversión a reparación | Es de **casa**, no de auto; no tiene póliza/cobertura/montos; mezclar dominios rompe reportes y permisos | ❌ Rechazada |
| B. Crear `auto_claims` y vincular `auto_maintenances` | Modelo correcto, reutiliza póliza y reparación, migración aditiva | Una entidad nueva y CRUD MCP | ✅ Seleccionada |
| C. Guardar reclamos como notas/campos en `auto_services` | Cero tablas nuevas | No permite varios reclamos por póliza, ni estados, ni reparaciones múltiples | ❌ Rechazada |

### 4.3 Opciones evaluadas — relación reclamo ↔ reparación

| Opción | Pros | Contras | Decisión |
|---|---|---|---|
| A. `auto_maintenances.claim_id` nullable | Simple, una reparación pertenece a un reclamo, consultas directas, `ON DELETE SET NULL` | Requiere `ALTER TABLE` y completar MCP de mantenimientos | ✅ Seleccionada |
| B. Tabla puente `auto_claim_repairs` | Permite N:M | El caso real es 1:N (un reclamo, varias reparaciones); una reparación no se reparte entre reclamos; más JOINs y endpoints | ❌ Rechazada |
| C. Duplicar una entidad `auto_repairs` | “Reclamo” y “reparación” quedan juntos | Duplica costos, líneas, adjuntos y tools que ya existen en mantenimientos | ❌ Rechazada |

### 4.4 Decisiones arquitectónicas (ADRs)

**ADR-001 — “Reclamo” es una entidad nueva; no se reutiliza el reporte de casa**
- **Contexto**: el usuario cree que la sección ya existe. La investigación confirma que no hay nada de reclamos de auto. `home_work_request` es un reporte de problema de una vivienda con conversión a reparación de casa, sin póliza, cobertura ni montos.
- **Decisión**: crear `auto_claims` en el dominio autos y reutilizar `auto_maintenances` como reparación.
- **Consecuencias**: no se contamina el dominio casa; el reclamo puede crecer (pagos, adjuntos) sin afectar reportes de vivienda.

**ADR-002 — La cobertura se toma de la póliza y se congela en el reclamo**
- **Contexto**: el usuario habla de “coaliciones”; en el dominio no existe “coalición”. El producto modela una sola `coverage_type` por póliza (`daños_a_terceros` o `full_cover`), y las aseguradoras reales suelen tener varias coberturas por póliza.
- **Decisión**: interpretar “coaliciones” como **coberturas**. El reclamo guarda `coverage_type` como snapshot de la póliza al momento del hecho; el cliente no lo elige. No se crea catálogo de coberturas ni tabla puente.
- **Consecuencias**: se cumple “reclamo asociado a una cobertura” con el modelo actual. Un reclamo multi-cobertura queda como P2. Si el usuario realmente quiso otra cosa, el supuesto está marcado en §10.

**ADR-003 — Los costos de mano de obra e insumos viven en la reparación**
- **Contexto**: `auto_maintenances` ya tiene `auto_maintenance_items` con `labor`/`supplies`, cálculo de totales, adjuntos y una tool MCP de alta. Duplicar los costos en el reclamo los desincroniza.
- **Decisión**: el reclamo solo lista y agrega las reparaciones; los costos se cargan en la reparación. El detalle del reclamo muestra `totals_by_currency` calculados desde las líneas.
- **Consecuencias**: una sola fuente de verdad; si mañana se agregan repuestos/pintura, se extiende la reparación, no el reclamo.

**ADR-004 — Tres estados y una fecha de resolución**
- **Contexto**: el usuario solo expresa “si se aprueba”. La investigación recomienda 6 estados, pero `en_evaluación`, `pagado` y `cerrado` no fueron pedidos y agregan workflow.
- **Decisión**: `submitted`, `approved`, `rejected`; `resolved_on` obligatorio al resolver. El estado se edita a mano; no hay historial append-only.
- **Consecuencias**: flujo claro y testeable. Pagos, historial y “silencio administrativo” quedan como P2.

**ADR-005 — El reclamo no entra en finanzas**
- **Contexto**: `autos_finance_summary` suma alquileres, servicios, mantenimientos e inspecciones. Un reclamo aprobado no es un gasto ni un ingreso del vehículo; el costo real ya está en la reparación.
- **Decisión**: no tocar `autos_finance_summary` ni los reportes. Los montos del reclamo son informativos.
- **Consecuencias**: no se envenenan los reportes con signos opuestos; una integración de recuperos queda para una spec posterior.

**ADR-006 — No se modela “reclamante” ni roles**
- **Contexto**: “el dueño del seguro presenta la solicitud”. La app es unipersonal y no tiene roles por entidad; el usuario autenticado es el dueño.
- **Decisión**: no se agrega entidad de partes ni campo `claimant`. El alta del reclamo representa la presentación.
- **Consecuencias**: menos tablas y permisos. Si la app se vuelve multiusuario, se agrega `user_id` y permisos, no una entidad “reclamante”.

**ADR-007 — Se completan las tools MCP de mantenimientos**
- **Contexto**: `DELIV-MCP-CRUD` exige CRUD MCP para toda entidad modificada. `auto_maintenances` solo tiene `autos_maintenance_register` (create) y no está declarada en `crud-coverage.json`.
- **Decisión**: agregar `auto_maintenances_list/get/update/delete` en esta spec y declarar `auto_maintenances` como `crud` con la migración `0075`.
- **Consecuencias**: el vínculo `claim_id` se puede gestionar por MCP y la cobertura queda completa. La spec crece en tools, pero no en UI.

**ADR-008 — Terminología: “Reclamo” en la UI, `occurred_on` para el hecho**
- **Contexto**: las aseguradoras argentinas usan “siniestro” para el hecho y “denuncia” para presentarlo; el usuario pide “reclamos”.
- **Decisión**: la UI y la entidad usan “Reclamo” (`auto_claims`), el campo `occurred_on` es la fecha del hecho y `submitted_on` la de presentación. El número se rotula “N.º de siniestro / reclamo”.
- **Consecuencias**: se respeta el vocabulario del usuario sin fusionar fechas ni perder el término de la aseguradora.

---

## 5. Diseño Técnico

### 5.1 Diagrama de arquitectura

```
[AutoShowPage · pestaña Seguros]
  └─ Tabs Vigentes / Vencidos / Reclamos
        └─ AutoClaimCard ──> AutoClaimShowPage
              │                    ├─ CardMenu Editar/Eliminar/Registrar reparación
              │                    ├─ ClaimModal ──> POST/PUT /api/autos/{id}/claims
              │                    └─ MaintenanceModal (claim preseleccionado)
              │
              ▼
[api.autos.claims.*] ──HTTP──> [AutoClaimHandlers] ──> [AutoClaimService] ──> [AutoClaimStorage] ──> SQLite
                                                    └─> [AutoMaintenanceStorage] (repairs/totals)
[AutoMaintenanceHandlers] ──> [AutoMaintenanceService] ──> valida claim_id ──> [AutoClaimStorage]
[MCP] auto_claims_* / auto_maintenances_* / autos_maintenance_register
       └──HTTP──> mismos endpoints ──> mismas capas
```

### 5.2 Componentes

#### 5.2.1 Backend — migración y modelos

- **Ubicación**:
  - `migrations/0075_auto_claims.up.sql` / `.down.sql`
  - `internal/models/auto_claim.go` (nuevo): `AutoClaim`, `AutoClaimDetail`, `AutoClaimInput`, `AutoClaimRepair`, `AutoClaimCurrencyTotal`, constantes de estado.
  - `internal/models/auto_maintenance.go`: `ClaimID *int64`, `ClaimNumber string`, `ClaimStatus string`.
- **Constantes**:
  - `ClaimStatusSubmitted = "submitted"`, `ClaimStatusApproved = "approved"`, `ClaimStatusRejected = "rejected"`.
  - `ClaimStatuses = []string{...}`.
- **Errores de dominio** (en `internal/services/auto_claim.go`): `ErrClaimNotFound`, `ErrClaimNotApproved`, `ErrClaimHasRepairs`, `ErrServiceHasClaims`; reutilizar `ErrAutoNotFound` y `ErrCurrencyNotFound`.

#### 5.2.2 Backend — storage

- **Ubicación**:
  - `internal/storage/auto_claim.go` (nuevo): `ListByAuto`, `GetByID`, `Create`, `Update`, `Delete`, `CountByService`, `CountRepairs`, `ListRepairs`, `TotalsByCurrency`.
  - `internal/storage/auto_maintenance.go`: incluir `claim_id` en `SELECT`/`INSERT`/`UPDATE`, `scan` tolerante a `NULL`, y `LEFT JOIN auto_claims` para exponer `claim_number`/`claim_status`.
  - `internal/storage/auto_service.go`: `CountClaimsByAutoService` para el bloqueo de desasociación.
  - `internal/storage/service.go`: `HasClaims` o reutilizar el conteo anterior para el borrado lógico.
- **Consulta de lista**:
  ```sql
  SELECT c.id, c.auto_id, c.service_id, c.coverage_type, c.claim_number,
         c.occurred_on, c.submitted_on, c.description, c.status,
         c.claimed_amount, c.approved_amount, c.currency_id, cur.code,
         c.resolved_on, c.notes, c.created_at, c.updated_at,
         s.name, COALESCE(i.name, ''), COALESCE(asv.policy_number, ''),
         (SELECT COUNT(*) FROM auto_maintenances m WHERE m.claim_id = c.id) AS repair_count
  FROM auto_claims c
  JOIN services s ON s.id = c.service_id
  JOIN currencies cur ON cur.id = c.currency_id
  LEFT JOIN institutions i ON i.id = s.institution_id
  LEFT JOIN auto_services asv ON asv.auto_id = c.auto_id AND asv.service_id = c.service_id
  WHERE c.auto_id = ?
  ORDER BY c.occurred_on DESC, c.id DESC
  ```
- **Consulta de reparaciones**:
  ```sql
  SELECT m.id, m.performed_at, COALESCE(i.name, ''), m.description,
         m.currency_id, cur.code
  FROM auto_maintenances m
  LEFT JOIN institutions i ON i.id = m.institution_id
  JOIN currencies cur ON cur.id = m.currency_id
  WHERE m.claim_id = ?
  ORDER BY m.performed_at DESC, m.id DESC
  ```
  Los totales de mano de obra/insumos se calculan con `GROUP BY m.currency_id` sobre `auto_maintenance_items` (o reutilizando `applyMaintenanceTotals` en el servicio).

#### 5.2.3 Backend — service

- **Ubicación**:
  - `internal/services/auto_claim.go` (nuevo): `List`, `Get`, `Create`, `Update`, `Delete`, `CanLinkMaintenance`, `CountByService`.
  - `internal/services/auto_maintenance.go`: `SetClaimStorage`; en `Create`/`Update` validar `ClaimID`; en `Get`/`List` completar `claim_number`/`claim_status`.
  - `internal/services/auto_service.go`: `SetClaimStorage`; en `Delete` bloquear si hay reclamos (`ErrServiceHasClaims`).
  - `internal/services/service.go`: `SetClaimStorage`; en `Delete` (soft delete) bloquear si hay reclamos.
- **Reglas de `Create`**:
  - `auto` existente; el servicio existe, no está borrado lógicamente, tiene `scope='auto'` y hay fila en `auto_services` para `(auto_id, service_id)`. `AutoClaimService` recibe `AutoServiceStorage` (cobertura/póliza) y `ServiceStorage` (scope/moneda por defecto).
  - Copiar `coverage_type` de `auto_services`; ignorar el valor del cliente.
  - `occurred_on`/`submitted_on` con `time.Parse("2006-01-02")`; no futuras; `submitted_on >= occurred_on`.
  - `description` no vacía (trim).
  - `status` forzado a `submitted`; `resolved_on = nil`; `approved_amount = 0`.
  - `currency_id`: si viene 0, usar `services.currency_id`; validar que exista.
  - `claimed_amount >= 0`; `approved_amount >= 0`.
- **Reglas de `Update`**: el `PUT` HTTP envía todos los campos editables y reemplaza el registro; el tool MCP `auto_claims_update` hace merge parcial y luego envía el PUT completo.
  - `service_id` inmutable: si viene distinto, `400 invalid_request`.
  - Mismas validaciones de fechas/descripción/montos/moneda.
  - `status` válido. Si pasa a `approved`/`rejected`: `resolved_on` obligatorio, `>= submitted_on`, no futuro. Si vuelve a `submitted`: `resolved_on = nil` y `approved_amount = 0`.
  - Si el estado actual es `approved` y tiene reparaciones, no se puede pasar a `submitted`/`rejected` (`ErrClaimHasRepairs`).
  - `approved_amount` solo se acepta si el estado final es `approved`; si no, `400 invalid_request`.
- **Reglas de `Delete`**: si `CountRepairs > 0` → `ErrClaimHasRepairs`.
- **Reglas de vínculo** (`CanLinkMaintenance`): el reclamo existe, pertenece al auto, está `approved`; si no, `ErrClaimNotApproved`/`ErrClaimNotFound`. El mantenimiento debe pertenecer al mismo auto.

#### 5.2.4 Backend — API y rutas

- **Ubicación**:
  - `internal/api/auto_claim_handlers.go` (nuevo): `ListClaims`, `GetClaim`, `CreateClaim`, `UpdateClaim`, `DeleteClaim`.
  - `internal/api/auto_maintenance_handlers.go`: el request suma `claim_id *int64`; traducir errores de reclamo a `400`/`404`/`409`.
  - `internal/api/auto_service_handlers.go` / `service_handlers.go`: traducir `ErrServiceHasClaims` a `409 service_has_claims`.
  - `internal/api/handlers.go`: campo `autoClaim *AutoClaimHandlers` y `SetAutoClaimHandlers`.
  - `internal/api/routes.go`: rutas bajo `authMiddleware`.
  - `cmd/server/main.go`: construir `AutoClaimStorage`, `AutoClaimService` y handler; inyectar el storage de reclamos en `AutoMaintenanceService`, `AutoServiceService` y `ServiceService`.
- **Rutas**:
  - `GET /api/autos/{id}/claims`
  - `POST /api/autos/{id}/claims`
  - `GET /api/autos/{id}/claims/{claim_id}`
  - `PUT /api/autos/{id}/claims/{claim_id}`
  - `DELETE /api/autos/{id}/claims/{claim_id}`

#### 5.2.5 Frontend — tipos, API y helpers

- **Ubicación**:
  - `frontend/src/types/index.ts`: `AutoClaimStatus = 'submitted' | 'approved' | 'rejected'`; `AutoClaim`, `AutoClaimDetail`, `AutoClaimInput`, `AutoClaimRepair`, `AutoClaimCurrencyTotal`; `AutoMaintenance.claim_id?`, `claim_number?`, `claim_status?`; `AutoMaintenanceInput.claim_id?`.
  - `frontend/src/api/index.ts`: `autos.claims.list/get/create/update/delete`.
  - `frontend/src/utils/autoClaim.ts` (nuevo): `claimStatusTone`, `claimTitle`, `claimRepairTotals`, `claimDateLabel`.
  - `frontend/tests/autoClaim.test.ts` (nuevo): títulos, tonos y totales por moneda con datos `demo-*`.
- **`claimTitle(claim)`**: `claim.claim_number` si no está vacío; si no, `occurred_on`. Sin PII.
- **`claimRepairTotals(repairs)`**: agrupa por `currency_id` y devuelve `labor`, `supplies`, `total` por moneda, sin sumar monedas distintas.

#### 5.2.6 Frontend — detalle del auto y reclamos

- **`AutoShowPage.tsx`**:
  - `TabKey` no cambia; la pestaña sigue siendo `seguros`.
  - `insuranceView: 'active' | 'expired' | 'claims'`; leer `view=claims|expired` de la URL al montar.
  - Estado `claims`, `claimsLoading`, `showClaimModal`, `editClaim`, `deleteClaimTarget`, `claimPresetServiceId`.
  - `loadClaims` se suma al `Promise.all` inicial.
  - Sub-tabs: `Vigentes`, `Vencidos` (solo si `expiredInsurance.length > 0`), `Reclamos` (si `insurance.length > 0`) con `count: claims.length` e ícono `shield`.
  - Vista Reclamos: `CardMenu` con «Presentar reclamo»; cards; estado vacío con `Icon shield`, título, descripción y el mismo `CardMenu`; filtro por estado (P1).
  - Al crear/editar/borrar: `loadClaims()` y toast.
- **`AutoClaimCard.tsx`** (nuevo): card clickeable que navega al detalle; muestra badge de estado, chip de cobertura, póliza/aseguradora, `claimTitle`, fecha del hecho, `repair_count` y monto reclamado si `> 0`; `CardMenu` con Editar/Eliminar (detiene la propagación).
- **`ClaimStatusBadge.tsx`** (nuevo): `submitted` → `info` («Presentado»), `approved` → `success` («Aprobado»), `rejected` → `danger` («Rechazado»). Texto siempre visible.
- **`ClaimModal.tsx`** (nuevo): alta/edición con los campos de REQ-010. Carga las pólizas con `api.autos.listServices(autoId)` y las monedas con `loadCurrencies()`; si hay una sola póliza, la preselecciona. Al elegir póliza, muestra la cobertura como chip de solo lectura (reutiliza `services.coverage_third_party`/`services.coverage_full`) y precarga la moneda. En edición, la póliza se muestra bloqueada y aparece el `Select` de estado; si el estado es `approved`, muestra monto aprobado y fecha de resolución; si es `rejected`, solo fecha de resolución. El botón primario dice «Presentar reclamo» en alta y «Guardar» en edición. Al volver a `submitted`, el modal limpia `approved_amount` y `resolved_on`. `z-[60]`, sin cierre por overlay, X y Cancelar visibles. `submitting` deshabilita Guardar.
- **`AutoClaimShowPage.tsx`** (nuevo): encabezado con `claimTitle`, badge de estado, chip de cobertura y `CardMenu` (Editar, Eliminar, Registrar reparación si `approved`); card de datos (póliza, aseguradora, fechas, montos, notas); card de reparaciones con `AutoClaimRepairRow` (o markup equivalente) y enlace a `/autos/{id}/maintenances/{maintenanceId}`; `totals_by_currency`; estado vacío «Sin reparaciones asociadas» con explicación y, si está aprobado, el `CardMenu` de alta. `MaintenanceModal` con `claimId` al registrar.
- **`AutoInsuranceCard.tsx`**: opción «Presentar reclamo» en el `CardMenu` (P1), callback `onClaim`.
- **`MaintenanceModal.tsx`**: nueva prop `claimId?: number`; carga `api.autos.claims.list(autoId)` y arma el `Select` «Reclamo» con los `approved` + «Sin reclamo». Si viene `claimId`, lo fija y bloquea el selector. Incluye `claim_id` en el body.
- **`AutoMaintenanceShowPage.tsx`**: si `maintenance.claim_id`, muestra una fila «Reclamo» con `claim_number`/fecha y enlace al detalle del reclamo.
- **`AutoShowPage.tsx` (tab Mantenimientos)**: chip «Reclamo» en la card cuando `item.claim_id`.
- **`App.tsx`**: ruta `autos/:id/claims/:claimId` → `AutoClaimShowPage`.
- **`DashboardLayout.tsx`**: `BACK_ROUTES` con `/autos/{id}/claims/{claimId}` → `/autos/{id}?tab=seguros&view=claims` y `desktopBack: true`.

#### 5.2.7 Frontend — i18n

Claves nuevas en `frontend/public/i18n/{es,en}.json` (misma estructura en ambos):

- `autos.claims.tab` («Reclamos» / «Claims»), `autos.claims.count`, `autos.claims.add` («Presentar reclamo»), `autos.claims.submit` («Presentar reclamo»), `autos.claims.empty_title`, `autos.claims.empty_hint`, `autos.claims.no_policy_hint`.
- `autos.claims.fields.*`: `policy`, `coverage`, `claim_number`, `occurred_on`, `submitted_on`, `description`, `claimed_amount`, `approved_amount`, `currency`, `notes`, `status`, `resolved_on`.
- `autos.claims.status.submitted|approved|rejected` («Presentado/Aprobado/Rechazado»).
- `autos.claims.toasts.*`: `created`, `updated`, `deleted`, `save_error`, `delete_error`.
- `autos.claims.errors.*`: `policy_required`, `date_required`, `date_order`, `date_future`, `description_required`, `resolved_required`, `amount_invalid`, `claim_not_approved`, `claim_has_repairs`, `service_has_claims`.
- `autos.claims.repairs.*`: `title`, `empty`, `empty_approved_hint`, `register`, `labor`, `supplies`, `total`, `view`, `not_approved_hint`.
- `autos.claims.detail.*`: `title`, `policy`, `insurer`, `coverage`, `occurred_on`, `submitted_on`, `resolved_on`, `claimed_amount`, `approved_amount`, `notes`, `not_found`.
- `autos.claims.filter.*`: `all`, `submitted`, `approved`, `rejected`.
- `autos.maintenances.claim` («Reclamo»), `autos.maintenances.no_claim` («Sin reclamo»), `autos.maintenances.claim_hint`.
- `app.claim` si se usa un label genérico.

### 5.3 Modelo de datos

```
auto_claims (nueva)
├─ id INTEGER PK AUTOINCREMENT
├─ auto_id INTEGER NOT NULL FK autos(id) ON DELETE CASCADE
├─ service_id INTEGER NOT NULL FK services(id) ON DELETE RESTRICT
├─ coverage_type TEXT NOT NULL CHECK (coverage_type IN ('daños_a_terceros','full_cover'))
├─ claim_number TEXT NOT NULL DEFAULT ''
├─ occurred_on TEXT NOT NULL            -- YYYY-MM-DD, fecha del hecho
├─ submitted_on TEXT NOT NULL           -- YYYY-MM-DD, fecha de presentación
├─ description TEXT NOT NULL DEFAULT ''
├─ status TEXT NOT NULL DEFAULT 'submitted' CHECK (status IN ('submitted','approved','rejected'))
├─ claimed_amount REAL NOT NULL DEFAULT 0 CHECK (claimed_amount >= 0)
├─ approved_amount REAL NOT NULL DEFAULT 0 CHECK (approved_amount >= 0)
├─ currency_id INTEGER NOT NULL FK currencies(id)
├─ resolved_on TEXT                     -- NULL mientras submitted
├─ notes TEXT NOT NULL DEFAULT ''
├─ created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
├─ updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
└─ INDEX (auto_id, occurred_on DESC, id DESC), INDEX (service_id)

auto_maintenances (existente)
└─ claim_id INTEGER NULL FK auto_claims(id) ON DELETE SET NULL
   INDEX (claim_id)

auto_maintenance_items (existente)
└─ sin cambios: labor/supplies siguen siendo la fuente de costos
```

Migración `0075_auto_claims.up.sql` (resumen):

```sql
CREATE TABLE IF NOT EXISTS auto_claims (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    auto_id INTEGER NOT NULL,
    service_id INTEGER NOT NULL,
    coverage_type TEXT NOT NULL CHECK (coverage_type IN ('daños_a_terceros', 'full_cover')),
    claim_number TEXT NOT NULL DEFAULT '',
    occurred_on TEXT NOT NULL,
    submitted_on TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL DEFAULT 'submitted' CHECK (status IN ('submitted', 'approved', 'rejected')),
    claimed_amount REAL NOT NULL DEFAULT 0 CHECK (claimed_amount >= 0),
    approved_amount REAL NOT NULL DEFAULT 0 CHECK (approved_amount >= 0),
    currency_id INTEGER NOT NULL,
    resolved_on TEXT,
    notes TEXT NOT NULL DEFAULT '',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (auto_id) REFERENCES autos(id) ON DELETE CASCADE,
    FOREIGN KEY (service_id) REFERENCES services(id) ON DELETE RESTRICT,
    FOREIGN KEY (currency_id) REFERENCES currencies(id)
);

CREATE INDEX IF NOT EXISTS idx_auto_claims_auto_date
    ON auto_claims(auto_id, occurred_on DESC, id DESC);
CREATE INDEX IF NOT EXISTS idx_auto_claims_service
    ON auto_claims(service_id);

ALTER TABLE auto_maintenances
    ADD COLUMN claim_id INTEGER REFERENCES auto_claims(id) ON DELETE SET NULL;

CREATE INDEX IF NOT EXISTS idx_auto_maintenances_claim
    ON auto_maintenances(claim_id);
```

Down:

```sql
DROP INDEX IF EXISTS idx_auto_maintenances_claim;
ALTER TABLE auto_maintenances DROP COLUMN claim_id;
DROP INDEX IF EXISTS idx_auto_claims_service;
DROP INDEX IF EXISTS idx_auto_claims_auto_date;
DROP TABLE IF EXISTS auto_claims;
```

### 5.4 APIs / Contratos

#### Endpoint: `GET /api/autos/{id}/claims`

**Response 200**:
```json
[
  {
    "id": 1,
    "auto_id": 2,
    "service_id": 10,
    "coverage_type": "full_cover",
    "claim_number": "SIN-DEMO-001",
    "occurred_on": "2026-11-20",
    "submitted_on": "2026-11-21",
    "description": "Daño en paragolpes delantero",
    "status": "approved",
    "claimed_amount": 120000,
    "approved_amount": 100000,
    "currency_id": 1,
    "currency_code": "NIO",
    "resolved_on": "2026-11-30",
    "notes": "",
    "service_name": "Seguro Todo Riesgo Demo",
    "institution_name": "Aseguradora Demo",
    "policy_number": "POL-DEMO-001",
    "repair_count": 1,
    "created_at": "2026-11-21T10:00:00Z",
    "updated_at": "2026-11-30T09:00:00Z"
  }
]
```

#### Endpoint: `GET /api/autos/{id}/claims/{claim_id}`

**Response 200**: el reclamo de arriba más:
```json
{
  "repairs": [
    {
      "id": 5,
      "performed_at": "2026-12-01",
      "institution_name": "Taller Demo",
      "description": "Reparación de paragolpes",
      "labor_cost": 60000,
      "supplies_cost": 30000,
      "total_cost": 90000,
      "currency_id": 1,
      "currency_code": "NIO"
    }
  ],
  "totals_by_currency": [
    {
      "currency_id": 1,
      "currency_code": "NIO",
      "labor_cost": 60000,
      "supplies_cost": 30000,
      "total": 90000
    }
  ]
}
```

#### Endpoint: `POST /api/autos/{id}/claims`

**Request**:
```json
{
  "service_id": 10,
  "claim_number": "SIN-DEMO-001",
  "occurred_on": "2026-11-20",
  "submitted_on": "2026-11-21",
  "description": "Daño en paragolpes delantero",
  "claimed_amount": 120000,
  "currency_id": 1,
  "notes": ""
}
```

**Response 201**: el reclamo creado (`status: "submitted"`, `coverage_type` copiado de la póliza).  
**Errores**: `400 invalid_request` (póliza no asociada, fechas, descripción, montos, moneda), `404 not_found` (auto inexistente).

#### Endpoint: `PUT /api/autos/{id}/claims/{claim_id}`

**Request**: todos los campos editables (la póliza no cambia):
```json
{
  "claim_number": "SIN-DEMO-001",
  "occurred_on": "2026-11-20",
  "submitted_on": "2026-11-21",
  "description": "Daño en paragolpes delantero",
  "status": "approved",
  "claimed_amount": 120000,
  "approved_amount": 100000,
  "currency_id": 1,
  "resolved_on": "2026-11-30",
  "notes": ""
}
```

**Response 200**: el reclamo actualizado.  
**Errores**: `400 invalid_request`, `404 not_found`, `409 claim_has_repairs` (cambio de estado con reparaciones).

#### Endpoint: `DELETE /api/autos/{id}/claims/{claim_id}`

**Response 200**: `{"message":"Reclamo eliminado"}`.  
**Errores**: `404 not_found`, `409 claim_has_repairs`.

#### Endpoint: `PUT /api/autos/{id}/maintenances/{maintenance_id}` (cambio)

El body suma `claim_id` (`null` o `0` para desasociar):
```json
{
  "performed_at": "2026-12-01",
  "mileage": 45000,
  "institution_id": 7,
  "description": "Reparación de paragolpes",
  "currency_id": 1,
  "claim_id": 1
}
```

**Errores nuevos**: `400 claim_not_approved` (reclamo no aprobado o de otro auto), `404 not_found` (reclamo inexistente).

#### Endpoint: `DELETE /api/autos/{id}/services/{service_id}` (cambio de comportamiento)

**Errores nuevos**: `409 service_has_claims` si la póliza tiene reclamos.

#### Endpoint: `DELETE /api/services/{id}` (cambio de comportamiento)

**Errores nuevos**: `409 service_has_claims` si el servicio tiene reclamos (borrado lógico bloqueado).

#### Contrato MCP (resumen)

- `auto_claims_list`: `{ auto_id }` → lista con `repair_count`.
- `auto_claims_get`: `{ auto_id, claim_id }` → detalle con `repairs` y `totals_by_currency`.
- `auto_claims_create`: `{ auto_id, service_id, occurred_on, submitted_on, description, claim_number?, claimed_amount?, currency_id?, notes?, dry_run? }`.
- `auto_claims_update`: `{ auto_id, claim_id, claim_number?, occurred_on?, submitted_on?, description?, status?, claimed_amount?, approved_amount?, currency_id?, resolved_on?, notes?, dry_run? }` (merge parcial).
- `auto_claims_delete`: `{ auto_id, claim_id, dry_run? }`.
- `auto_maintenances_list`: `{ auto_id }` → lista con costos, `items`, `claim_id`/`claim_number`/`claim_status` (sin adjuntos).
- `auto_maintenances_get`: `{ auto_id, maintenance_id }`.
- `auto_maintenances_update`: `{ auto_id, maintenance_id, performed_at?, mileage?, institution_id?, description?, currency_id?, claim_id?, dry_run? }`.
- `auto_maintenances_delete`: `{ auto_id, maintenance_id, dry_run? }`.
- `autos_maintenance_register`: suma `claim_id?` y devuelve el vínculo en la salida.

### 5.5 Validaciones (tabla normativa)

| Caso | Regla | HTTP | Código |
|---|---|---|---|
| Auto inexistente | `auto_id` no existe | 404 | `not_found` |
| Póliza no asociada | No hay fila `auto_services(auto_id, service_id)` o el servicio no es `scope='auto'`/está borrado | 400 | `invalid_request` |
| `coverage_type` enviada distinta | Se ignora y se copia la de la póliza; si el cliente la envía y difiere | 400 | `invalid_request` |
| `occurred_on` inválida | Formato `YYYY-MM-DD` o fecha futura | 400 | `invalid_date` |
| `submitted_on` inválida | Formato, futura o anterior a `occurred_on` | 400 | `invalid_date` |
| `description` vacía | Trim vacío | 400 | `invalid_request` |
| Estado inválido | Fuera de `submitted|approved|rejected` | 400 | `invalid_value` |
| `resolved_on` faltante | Estado `approved`/`rejected` sin fecha | 400 | `invalid_request` |
| `resolved_on` inválida | Futura o anterior a `submitted_on` | 400 | `invalid_date` |
| `resolved_on` con estado `submitted` | Debe quedar vacía | 400 | `invalid_request` |
| Monto negativo | `claimed_amount < 0` o `approved_amount < 0` | 400 | `invalid_value` |
| `approved_amount` sin aprobación | Estado final distinto de `approved` y monto `> 0` | 400 | `invalid_request` |
| Moneda inexistente | `currency_id` no existe | 400 | `invalid_value` |
| Borrar reclamo con reparaciones | `repair_count > 0` | 409 | `claim_has_repairs` |
| Desaprobar reclamo con reparaciones | Estado `approved` con reparaciones | 409 | `claim_has_repairs` |
| Asociar reparación a reclamo no aprobado | `status != approved` | 400 | `claim_not_approved` |
| Asociar reparación a reclamo de otro auto | `claim.auto_id != auto_id` | 404 | `not_found` |
| Desasociar póliza con reclamos | `COUNT(auto_claims WHERE auto_id, service_id) > 0` | 409 | `service_has_claims` |
| Borrar servicio con reclamos | Soft delete con reclamos | 409 | `service_has_claims` |

### 5.6 Dependencias

- **Internas**: `models`, `storage`, `services`, `api`, `mcp/api`, `mcp/tools/autos`, `AutoShowPage`, `AutoClaimShowPage`, `AutoClaimCard`, `ClaimModal`, `ClaimStatusBadge`, `AutoInsuranceCard`, `MaintenanceModal`, `AutoMaintenanceShowPage`, `Tabs`, `CardMenu`, `Select`, `NumberInput`, `DeleteModal`, `Toast`.
- **Externas**: ninguna nueva.
- **Base de datos**: SQLite (modernc), migración `0075`.

---

## 6. Impacto en tools MCP

> Obligatorio (`DELIV-MCP-IMPACT`). Análisis con `./scripts/check-mcp-impact.sh --files ...` y validación de subagente (`DELIV-MCP-IMPACT-SUBAGENT`).

### 6.1 Tools con cambio funcional o de contrato

| Tool | ¿Afectada? | Motivo / ruta de dependencia | Contrato |
|---|---|---|---|
| `auto_claims_list` | Sí (nueva) | `claims.go` → `internal/mcp/api/autos.go` → `GET /api/autos/{id}/claims` → `AutoClaimHandlers.ListClaims` → `AutoClaimService.List` → `AutoClaimStorage.ListByAuto` + `auto_maintenances` → `auto_claims` | Nueva, `readOnlyHint=true`; salida con `repair_count` |
| `auto_claims_get` | Sí (nueva) | `claims.go` → `GET /api/autos/{id}/claims/{claim_id}` → `AutoClaimHandlers.GetClaim` → `AutoClaimService.Get` → storage + reparaciones/totales | Nueva, `readOnlyHint=true`; salida con `repairs` y `totals_by_currency` |
| `auto_claims_create` | Sí (nueva) | `claims.go` → `POST /api/autos/{id}/claims` → `AutoClaimService.Create` → valida póliza/cobertura → `auto_claims` | Nueva, escritura con `dry_run`; `coverage_type` no se acepta |
| `auto_claims_update` | Sí (nueva) | `claims.go` → `PUT /api/autos/{id}/claims/{claim_id}` → `AutoClaimService.Update` → `auto_claims` | Nueva, escritura con `dry_run`; merge parcial; `service_id` inmutable |
| `auto_claims_delete` | Sí (nueva) | `claims.go` → `DELETE /api/autos/{id}/claims/{claim_id}` → `AutoClaimService.Delete` → `auto_claims` | Nueva, escritura con `dry_run`; `409 claim_has_repairs` |
| `autos_maintenance_register` | Sí | `maintenance.go` → `api.MaintenanceRequest` → `POST /api/autos/{id}/maintenances` → `AutoMaintenanceService.Create` → valida `claim_id` → `auto_maintenances` | Input suma `claim_id?`; salida incluye `claim_id`, `claim_number`, `claim_status` |
| `auto_maintenances_list` | Sí (nueva) | `maintenance.go` → `GET /api/autos/{id}/maintenances` → `AutoMaintenanceHandlers.ListMaintenances` → `AutoMaintenanceService.List` → `AutoMaintenanceStorage.ListByAuto` | Nueva, `readOnlyHint=true`; salida con costos, `items` y `claim_id`/`claim_number`/`claim_status`; los adjuntos no se exponen por MCP |
| `auto_maintenances_get` | Sí (nueva) | `maintenance.go` → `GET /api/autos/{id}/maintenances/{maintenance_id}` → `GetMaintenance` → service/storage | Nueva, `readOnlyHint=true` |
| `auto_maintenances_update` | Sí (nueva) | `maintenance.go` → `PUT /api/autos/{id}/maintenances/{maintenance_id}` → `UpdateMaintenance` → `AutoMaintenanceService.Update` | Nueva, escritura con `dry_run`; `claim_id` opcional; valida aprobación |
| `auto_maintenances_delete` | Sí (nueva) | `maintenance.go` → `DELETE /api/autos/{id}/maintenances/{maintenance_id}` → `DeleteMaintenance` → service/storage | Nueva, escritura con `dry_run` |
| `services_delete` | Sí (comportamiento) | `internal/services/service.go` → `ServiceService.Delete` | Sin cambio de schema; un servicio con reclamos no se puede eliminar (`409`) |

> **Punto ciego del manifiesto:** `internal/storage/auto_claim.go`, `internal/services/auto_claim.go`, `internal/api/auto_claim_handlers.go`, `internal/models/auto_claim.go` y `migrations/0075_auto_claims.*` **no** disparan impacto por `shared.affects_all` (no están bajo `internal/models/`, `migrations/` sí, pero los otros no). `impact.json` debe declararlos como `dependencies` de las tools nuevas y de `autos_maintenance_register`/`auto_maintenances_*` para evitar falsos negativos.

### 6.2 Tools afectadas solo por dependencia de manifiesto (sin cambio de contrato)

| Tool | Motivo |
|---|---|
| `autos_list`, `autos_create`, `autos_update` | Dependen de `internal/models/auto.go`, `internal/storage/auto.go` y `internal/api/handlers.go`, que se tocan para wirear reclamos |
| `autos_insurance_register` | Depende de `internal/services/auto_service.go` y `internal/storage/auto_service.go`; el alta no cambia, pero el borrado de la póliza se bloquea con reclamos |
| `autos_finance_summary`, `auto_rentals_*`, `auto_inspections_*`, `auto_fuel_logs_*` | Dependen de `internal/storage/auto*.go`, `internal/models/auto*.go`, `internal/api/handlers.go` y `internal/mcp/api/autos.go`; sin cambio de contrato |
| `entities_search`, `services_create`, `services_update`, `services_get` | Dependen de `internal/services/service.go`, `internal/storage/service.go` y modelos compartidos; sin cambio de contrato |
| Tools con `shared.affects_all` (`bills_*`, `homes_*`, `home_maintenance_*`, `home_work_request_*`, `institutions_*`, `banks_*`, `budget_*`, `pension_*`, etc.) | `shared.affects_all` incluye `cmd/server/`, `internal/api/routes.go`, `internal/api/handlers.go`, `internal/models/`, `internal/db/` y `migrations/`, que esta spec toca; sin cambio de contrato |

> El análisis marca **113 tools** por rutas compartidas y suma **9 tools nuevas** (`auto_claims_*` y `auto_maintenances_*`) para un catálogo de **122 tools**: 52 de lectura y 70 de escritura. La lista completa y el veredicto están en **§6.4**. El Developer debe correr `./scripts/check-mcp-impact.sh --files <archivos>` y declarar cualquier tool adicional que el script marque.

#### 6.2.1 Inventario de tools marcadas por `shared.affects_all` (113 existentes)

`alerts_list`, `auto_fuel_logs_create`, `auto_fuel_logs_delete`, `auto_fuel_logs_list`, `auto_fuel_logs_update`, `auto_inspections_delete`, `auto_inspections_ignore`, `auto_inspections_list`, `auto_inspections_update`, `auto_rentals_create`, `auto_rentals_delete`, `auto_rentals_list`, `auto_rentals_update`, `automation_accounts_list`, `automation_runs_list`, `autos_create`, `autos_finance_summary`, `autos_inspection_alerts`, `autos_inspection_register`, `autos_insurance_register`, `autos_list`, `autos_maintenance_register`, `autos_update`, `bank_accounts_create`, `bank_accounts_search`, `bank_accounts_update`, `banks_create`, `bills_by_month`, `bills_generate`, `bills_list`, `bills_pay`, `bills_projection`, `bills_summary`, `budget_accounts_list`, `budget_categories_list`, `budget_month_view`, `budget_transactions_create`, `budget_transactions_delete`, `budget_transactions_get`, `budget_transactions_list`, `budget_transactions_update`, `credit_card_statements_get`, `credit_card_statements_list`, `credit_cards_create`, `credit_cards_search`, `credit_cards_update`, `debt_bills_list`, `debt_bills_pay`, `debt_bills_payment_date_update`, `debt_bills_payment_reference_update`, `entities_search`, `home_device_create`, `home_device_delete`, `home_device_get`, `home_device_list`, `home_device_status`, `home_device_type_create`, `home_device_type_list`, `home_device_update`, `home_maintenance_create`, `home_maintenance_get`, `home_maintenance_item_delete`, `home_maintenance_item_move`, `home_maintenance_item_update`, `home_maintenance_labor_register`, `home_maintenance_list`, `home_maintenance_supplies_register`, `home_maintenance_update`, `home_work_request_attachment_add`, `home_work_request_attachment_delete`, `home_work_request_attachment_list`, `home_work_request_attachment_upload_link`, `home_work_request_convert`, `home_work_request_create`, `home_work_request_get`, `home_work_request_list`, `home_work_request_status`, `home_work_request_update`, `homes_create`, `homes_delete`, `homes_get`, `homes_update`, `institutions_create`, `institutions_delete`, `institutions_update`, `pension_catalogs_list`, `pension_finance_summary`, `pension_month_summary`, `pension_records_create`, `pension_records_delete`, `pension_records_get`, `pension_records_list`, `pension_records_pay`, `pension_records_update`, `rental_home_status`, `rental_lease_get`, `rental_leases_list`, `rental_portfolio_summary`, `residential_expenses_create`, `residential_expenses_delete`, `residential_expenses_get`, `residential_expenses_list`, `residential_expenses_update`, `residentials_create`, `residentials_delete`, `residentials_get`, `residentials_list`, `residentials_update`, `services_create`, `services_delete`, `services_get`, `services_update`, `settings_status`.

Todas quedan afectadas solo por dependencia de manifiesto (`internal/models/`, `migrations/`, `internal/api/routes.go`, `internal/api/handlers.go`, `internal/mcp/api/`, `cmd/server/`); su contrato no cambia.

### 6.3 Cobertura CRUD

| Entidad | Tipo | Create | Read | List | Update | Delete | Migración |
|---|---|---|---|---|---|---|---|
| `auto_claims` | `crud` | `auto_claims_create` | `auto_claims_get` | `auto_claims_list` | `auto_claims_update` | `auto_claims_delete` | `0075_auto_claims` |
| `auto_maintenances` | `crud` | `autos_maintenance_register` | `auto_maintenances_get` | `auto_maintenances_list` | `auto_maintenances_update` | `auto_maintenances_delete` | `0042`, `0043`, `0044`, `0075` |

`docs/mcp/tools/crud-coverage.json` debe declarar ambas entidades con `specs: ["SPEC-187"]` y las migraciones correspondientes: `0075_auto_claims.up.sql`/`.down.sql` para `auto_claims`; `0042_create_auto_maintenance_inspection.up.sql`/`.down.sql`, `0043_auto_maintenance_institution_reference.up.sql`/`.down.sql`, `0044_auto_maintenance_items.up.sql`/`.down.sql` y `0075_auto_claims.up.sql`/`.down.sql` para `auto_maintenances`. `auto_maintenance_items` no se modifica; sigue siendo parte de la reparación.

### 6.4 Validación subagente

**Validación subagente**: `explore` — sesión `ses_d9cb951aaffewqpYPCU0ql1N4n` — veredicto: **impacto alto/transversal**. El subagente validó el impacto de las tools de reclamos (`auto_claims_*`) y de `autos_maintenance_register`; la spec extiende el alcance a `auto_maintenances_*` por `DELIV-MCP-CRUD`. Las 113 tools actuales quedan marcadas por `shared.affects_all` (`migrations/`, `internal/models/`, `internal/api/routes.go`, `internal/api/handlers.go`, `internal/mcp/api/`, `cmd/server/`). Se agregan 9 tools (`auto_claims_list/get/create/update/delete` y `auto_maintenances_list/get/update/delete`); `autos_maintenance_register` cambia contrato al sumar `claim_id` al input. `auto_claims` y `auto_maintenances` deben declararse en `crud-coverage.json` con sus migraciones; los archivos nuevos `internal/{storage,services,api}/auto_claim*` deben declararse como `dependencies` en `impact.json` porque no disparan impacto por ruta compartida.

**Manifest**: `docs/mcp/tools/impact.json`  
**Contrato**: `docs/mcp/tools/contracts.json`  
**Documentación**: `docs/mcp/tools/autos.md`, `docs/mcp/tools/README.md`, `docs/mcp/tools/impact.md`, `docs/mcp/README.md` (conteo 122 tools: 52 lectura / 70 escritura)  
**Guardrails**: `./scripts/check-mcp-impact.sh --check-map`, `./scripts/check-mcp-impact.sh --staged --gate`, `./scripts/check-mcp-docs.sh --staged`, `./scripts/check-mcp-crud-coverage.sh --check-map`, `./scripts/check-mcp-crud-coverage.sh --staged`, `go test ./internal/mcp/...`, `go test ./internal/api -run TestMCPBackendContract`.

---

## 7. Criterios de Aceptación

### 7.1 Funcionales

- [ ] **CA-CLAIM-001**: Con un auto y una póliza `scope='auto'`, `POST /api/autos/{id}/claims` con `service_id` válido crea un reclamo `status='submitted'`, copia `coverage_type` de la póliza y responde `201`.
- [ ] **CA-CLAIM-002**: `GET /api/autos/{id}/claims` devuelve solo los reclamos de ese auto, ordenados por `occurred_on DESC, id DESC`, con `repair_count` y datos de póliza/institución.
- [ ] **CA-CLAIM-003**: `POST` con un `service_id` que no está asociado al auto responde `400 invalid_request`; con un auto inexistente responde `404 not_found`.
- [ ] **CA-CLAIM-004**: `POST` con `submitted_on < occurred_on`, fecha futura, descripción vacía o monto negativo responde `400` con el código de §5.5.
- [ ] **CA-CLAIM-005**: `PUT` a `status='approved'` sin `resolved_on` responde `400`; con `resolved_on` válida responde `200` y el reclamo queda aprobado.
- [ ] **CA-CLAIM-006**: `PUT` a `status='submitted'` limpia `resolved_on` y `approved_amount`; `PUT` con `approved_amount > 0` y estado distinto de `approved` responde `400`.
- [ ] **CA-LINK-001**: Con un reclamo aprobado, `POST /api/autos/{id}/maintenances` con `claim_id` crea la reparación vinculada y `GET /api/autos/{id}/claims/{claim_id}` la lista con `labor_cost`, `supplies_cost`, `total_cost` y `totals_by_currency`.
- [ ] **CA-LINK-002**: Con un reclamo `submitted` o `rejected`, `POST`/`PUT` de una reparación con `claim_id` responde `400 claim_not_approved`.
- [ ] **CA-LINK-003**: `PUT` de una reparación con `claim_id=0` o `null` la desasocia y el reclamo deja de listarla.
- [ ] **CA-LINK-004**: `DELETE /api/autos/{id}/claims/{claim_id}` con reparaciones responde `409 claim_has_repairs`; sin reparaciones responde `200`.
- [ ] **CA-LINK-005**: Pasar un reclamo aprobado con reparaciones a `rejected` o `submitted` responde `409 claim_has_repairs`.
- [ ] **CA-LINK-006**: `DELETE /api/autos/{id}/services/{service_id}` y `DELETE /api/services/{id}` con reclamos responden `409 service_has_claims`.
- [ ] **CA-UI-CLAIMS-TAB**: La pestaña Seguros muestra la sub-pestaña **Reclamos** cuando hay pólizas; el contador refleja la cantidad de reclamos; `?view=claims` abre esa vista.
- [ ] **CA-UI-CLAIMS-EMPTY**: Sin reclamos se muestra un estado vacío con explicación y el `CardMenu` «Presentar reclamo»; no hay botón azul ni formulario inline.
- [ ] **CA-UI-CLAIM-CREATE**: El modal permite crear un reclamo con póliza, cobertura de solo lectura, fechas, descripción, monto/moneda y notas; el estado inicial es Presentado; Guardar deshabilitado mientras envía; toast de éxito.
- [ ] **CA-UI-CLAIM-EDIT**: El modal de edición bloquea la póliza, permite cambiar estado/fechas/montos/notas y muestra monto aprobado + fecha de resolución solo cuando el estado es Aprobado.
- [ ] **CA-UI-CLAIM-DETAIL**: El detalle es de solo lectura, muestra estado, cobertura, póliza, fechas, montos, notas y reparaciones con enlaces; Editar/Eliminar/Registrar reparación están en el `CardMenu`.
- [ ] **CA-UI-CLAIM-REPAIR**: «Registrar reparación» abre el modal de mantenimiento con el reclamo precargado; al guardar, la reparación aparece en el detalle del reclamo.
- [ ] **CA-UI-MAINT-claim**: El modal de mantenimiento muestra el `Select` «Reclamo» con los reclamos aprobados y «Sin reclamo»; el listado y el detalle muestran el chip/enlace al reclamo.
- [ ] **CA-UI-CLAIMS-FILTER** (P1): El filtro Todos/Presentados/Aprobados/Rechazados filtra la lista sin recargar la página.
- [ ] **CA-UI-INSURANCE-CLAIM** (P1): El `CardMenu` de la póliza ofrece «Presentar reclamo» y abre el modal con esa póliza preseleccionada y bloqueada.
- [ ] **CA-UI-SELECT**: Póliza, estado, moneda y reclamo usan el componente `Select`; no hay `<select>` nativo.
- [ ] **CA-UI-NUMBER-INPUT**: Monto reclamado y aprobado usan `NumberInput`; `npm run check:numbers` pasa.
- [ ] **CA-UI-TABS**: Las sub-pestañas usan `Tabs`; `npm run check:ui` pasa.
- [ ] **CA-UI-I18N**: Todas las claves nuevas existen en `es` y `en`; `npm run check:i18n` pasa.
- [ ] **CA-UI-DARKMODE**: La sub-pestaña, las cards, el modal y el detalle se ven legibles en tema claro y oscuro.
- [ ] **CA-UX-BACK**: El detalle del reclamo muestra la flecha de retorno y vuelve a `/autos/{id}?tab=seguros&view=claims`; no hay «←» en el contenido.
- [ ] **CA-UX-MODAL**: Los modales no cierran por click fuera, tienen X/Cancelar visibles y respetan la escala de capas.
- [ ] **CA-UX-MODAL-CONFIRM**: El `DeleteModal` de un reclamo enfoca el input, acepta Enter con `confirmo` y ejecuta el mismo callback que el botón.
- [ ] **CA-UX-DETAIL-ACTIONS**: En el detalle, las acciones están solo en el `CardMenu`, no como íconos sueltos.
- [ ] **CA-UX-PREREQ**: Sin pólizas no se ofrece crear reclamo (backend 400, frontend aviso); sin aprobación no se ofrece asociar reparación (backend 400, frontend acción oculta).
- [ ] **CA-UX-FEEDBACK**: Alta/edición/borrado muestran toast; los errores de validación se ven junto al campo.
- [ ] **CA-SEC-SYNTHETIC**: Spec, tests, issue y ejemplos usan solo datos `demo-*`; no hay PII ni datos reales.
- [ ] **CA-DATA-MIGRATIONS**: `0075` up/down se aplican y revierten en una copia de producción en `/tmp`; `auto_maintenances.claim_id` queda `NULL` en filas históricas.
- [ ] **CA-DATA-PRODCOPY**: Los conteos de reclamos/reparaciones antes y después de la migración se validan contra la copia y la copia se borra.
- [ ] **CA-DELIV-MCP-IMPACT**: La sección 6 declara todas las tools marcadas por el script y tiene `Validación subagente:` válida.
- [ ] **CA-DELIV-MCP-CRUD**: `auto_claims` y `auto_maintenances` están en `crud-coverage.json` con las 5 operaciones y las migraciones; `./scripts/check-mcp-crud-coverage.sh --staged` pasa.
- [ ] **CA-TEST-MCP-CONTRACT**: `contracts.json` regenerado; `go test ./internal/mcp/...` y `TestMCPBackendContract` pasan.

### 7.2 No funcionales

- [ ] **CA-NF-001**: 500 reclamos por auto se listan en < 150 ms en el iHost (consulta indexada, sin N+1).
- [ ] **CA-NF-002**: `go build ./...`, `go test ./...`, `npm test`, `npm run build`, `check:ui`, `check:i18n` y `check:numbers` pasan; sin dependencias nuevas.
- [ ] **CA-NF-003**: Los endpoints nuevos están detrás de `authMiddleware` y las tools de escritura respetan `dry_run`/`P40LA_MCP_ALLOW_WRITES`.

### 7.3 Testing

- **Unit tests (Go)**:
  - `internal/services/auto_claim_test.go`: creación con cobertura copiada, fechas, estados, montos, borrado con reparaciones, desaprobación con reparaciones, vínculo a reclamo no aprobado.
  - `internal/storage/auto_claim_test.go`: CRUD, orden, `repair_count`, totales por moneda, `ON DELETE SET NULL`.
  - `internal/storage/auto_maintenance_test.go`: `claim_id` en create/update/scan y `NULL` histórico.
  - `internal/db/migrate_075_test.go`: up/down, FK, índices y `PRAGMA foreign_key_check`.
- **Unit tests (frontend)**: `frontend/tests/autoClaim.test.ts` con `claimTitle`, `claimStatusTone`, `claimRepairTotals` (dos monedas no se suman), datos `demo-*`.
- **API tests**: `internal/api/auto_claim_handlers_test.go` con los códigos de §5.5 y el flujo completo reclamo → reparación → totales.
- **MCP tests**: `internal/mcp/tools/autos/claims_test.go`, `maintenance_test.go`, `protocol_test.go` y `TestToolContracts` con golden actualizado.
- **E2E/manual**: crear auto → crear póliza → presentar reclamo → aprobar → registrar reparación desde el reclamo → agregar mano de obra e insumos → ver totales en el reclamo → intentar borrar el reclamo (bloqueado) → desasociar reparación → borrar reclamo → verificar que la póliza se puede desasociar. Verificar darkmode y móvil.
- **Datos**: todos los fixtures son `demo-*`; la validación de migración usa una copia de producción en `/tmp`, nunca `data/app.db`.

### 7.4 Cumplimiento operativo y de arquitectura

- [ ] **CA-ARCH-LAYERS**: el SQL vive solo en `internal/storage/auto_claim.go` y `auto_maintenance.go`; los handlers no acceden a la DB.
- [ ] **CA-ARCH-IHOST**: no se agregan dependencias ni procesos; la migración es aditiva y los índices son los declarados.
- [ ] **CA-UI-STYLE**: cards, chips y modales usan `rounded-ios`, `shadow-ios`, `bg-card` y `text-text-secondary`.
- [ ] **CA-UI-LIST-PATTERN**: el listado de reclamos usa cards con `CardMenu`, sin formularios inline.
- [ ] **CA-UI-CREATE-MENU**: el alta está en el `CardMenu` de la sub-pestaña y del estado vacío; no hay botón «+»/«Crear».
- [ ] **CA-UI-EDIT-LABEL**: las acciones de edición usan `app.edit`; las de borrado, `app.delete`.
- [ ] **CA-UI-GUARDRAIL**: `npm run check:ui`, `check:i18n`, `check:numbers` y `npm run build` pasan.
- [ ] **CA-UX-DETAIL-READONLY**: el detalle del reclamo no tiene inputs ni botones Guardar/Cancelar.
- [ ] **CA-UX-EMPTY**: sin reclamos y sin reparaciones se muestran estados vacíos explicativos; nunca una tabla o un espacio en blanco.
- [ ] **CA-UX-LOADING**: spinner al cargar y botones deshabilitados durante el guardado.
- [ ] **CA-UX-FORMS**: una acción primaria (Guardar) y una secundaria (Cancelar); validación antes de enviar.
- [ ] **CA-DATA-MIGRATIONS**: `0075` up/down reversible; `PRAGMA foreign_key_check` sin errores; `auto_maintenances.claim_id` nullable.
- [ ] **CA-DATA-PRODCOPY**: migración y consultas validadas sobre copia de producción en `/tmp`; copia borrada al terminar.
- [ ] **CA-SEC-COMMIT**: `git diff --cached` sin PII, secretos, DBs, PDFs ni exports; hooks instalados; sin `--no-verify`.
- [ ] **CA-TEST-LOCAL**: `go build ./...`, `go test ./...`, `npm test`, `npm run build` y guardrails de UI pasan.
- [ ] **CA-TEST-SERVER**: `./scripts/check-server.sh` responde OK y la prueba manual usa el usuario de `create-test-user.sh`.
- [ ] **CA-TEST-USER-FLOW**: el usuario confirma la prueba manual (🤖) antes de `pending_release`.
- [ ] **CA-DELIV-WORKTREE**: todo el trabajo ocurre en `/home/paulomcnally/github/p40la-ihost-spec-187`, rama `feature/SPEC-187`.
- [ ] **CA-DELIV-CONFIRM**: merge y push solo con confirmación explícita; sin `--force`.
- [ ] **CA-DELIV-COMMIT**: commits con prefijo `SPEC-187:`.
- [ ] **CA-DELIV-HOOKS**: hooks instalados y sin `--no-verify`.
- [ ] **CA-DELIV-LABELS**: issue con `spec/draft` y transición a `spec/pending-execution` con el label real.
- [ ] **CA-DELIV-MCP-DOCS**: `docs/mcp/tools/autos.md`, `README.md`, `impact.md` y `docs/mcp/README.md` actualizados en el mismo commit; redacción/revisión delegada a un subagente.

---

## 8. Plan de Implementación

### 8.1 Fases

| Fase | Descripción | Estimación | Dependencias |
|---|---|---|---|
| 1 | Migración `0075`, modelos, storage y tests de migración/storage | 1 día | Ninguna |
| 2 | `AutoClaimService`, validaciones, vínculo con mantenimientos y bloqueos de borrado; tests de servicio | 1,5 días | Fase 1 |
| 3 | Handlers/rutas y wiring; tests de API | 1 día | Fase 2 |
| 4 | MCP: `auto_claims_*`, `auto_maintenances_*`, `claim_id` en `autos_maintenance_register`; manifiesto, contrato, CRUD coverage, docs y tests | 1,5 días | Fase 3 |
| 5 | Frontend: tipos/API/helpers, sub-pestaña, cards, modal, detalle, mantenimiento y rutas; i18n | 2 días | Fase 3 |
| 6 | Guardrails, prueba manual, copia de producción, correcciones | 1 día | Fases 4-5 |

### 8.2 Milestones

1. **MVP**: migración + API + UI de reclamos + vínculo con reparaciones + estados + MCP CRUD.
2. **V1.0**: filtro por estado, atajo desde la póliza, totales por moneda y documentación MCP completa.

---

## 9. Riesgos y Mitigaciones

| Riesgo | Probabilidad | Impacto | Mitigación |
|---|---|---|---|
| “Coaliciones” no significaba “coberturas” | Baja | Alto | Supuesto documentado en §10; el modelo guarda `coverage_type` y no crea un catálogo. Si el usuario confirma otra cosa, se ajusta antes de implementar |
| Duplicar costos en el reclamo y en la reparación | Media | Alto | ADR-003: los costos viven solo en `auto_maintenance_items`; el reclamo agrega totales calculados |
| Mezclar monedas en los totales | Media | Medio | `totals_by_currency`; nunca se suma una moneda con otra |
| Reclamo aprobado sin reparación (pérdida total/robo) | Media | Medio | Se permite 0 reparaciones; el detalle muestra un estado vacío explicativo |
| Borrar una reparación y perder el historial del reclamo | Baja | Medio | El borrado de la reparación se permite; el reclamo conserva sus datos y deja de listarla. Borrar el reclamo con reparaciones se bloquea |
| Póliza desasociada o servicio borrado con reclamos | Media | Alto | `409 service_has_claims` en la desasociación y en el borrado lógico |
| Migración con FK en `ALTER TABLE` | Baja | Medio | Se prueba up/down en copia de producción y `PRAGMA foreign_key_check` |
| Tools MCP de mantenimientos incompletas | Media | Medio | ADR-007: se completan list/get/update/delete y se declaran en `crud-coverage.json` |
| Regresión en el orden Vigentes/Vencidos | Baja | Medio | La nueva sub-pestaña se agrega sin tocar `sortInsurancePolicies`; tests existentes de `policyCountdown` siguen verdes |
| Reclamos contaminan finanzas del auto | Baja | Alto | ADR-005: no se toca `autos_finance_summary` |

---

## 10. Notas y Referencias

### 10.1 Supuestos a validar con el usuario

1. **“Coaliciones” = “coberturas”.** No existe el término “coalición” en el dominio; cada póliza tiene `coverage_type`. Si el usuario quiso decir otra cosa (por ejemplo, un catálogo de coberturas por póliza), el modelo actual solo cubre una cobertura por reclamo. **Validar antes de implementar.**
2. **“Reparación” = `auto_maintenances`.** Es la única entidad de reparación de vehículo con mano de obra e insumos. No se crea una entidad nueva. **Validar.**
3. **Alcance: solo seguros de vehículo.** Los seguros de casa (`scope='home'`) no ofrecen reclamos en esta spec.
4. **El dueño del seguro es el usuario autenticado.** No hay roles ni entidad de reclamante; el alta representa la presentación.
5. **Montos opcionales.** El usuario no pidió montos; se incluyen reclamado/aprobado como datos opcionales y no se integran a finanzas.
6. **Estados mínimos.** Solo `submitted`, `approved`, `rejected`; no se implementan pagos, cierre, historial ni plazos legales.

### 10.2 Referencias

- Reglas: `docs/rules/00-index.md`, `docs/rules/10-architecture.md`, `20-ui.md`, `30-ux.md`, `40-data.md`, `50-security.md`, `60-testing.md`, `70-delivery.md`.
- Specs relacionadas: SPEC-091 (seguros de auto), SPEC-124 (mantenimientos por kilometraje), SPEC-151 (MCP de seguros/mantenimientos), SPEC-155/157/159 (mano de obra e insumos en reparaciones de casa), SPEC-167 (servicios de auto y pólizas), SPEC-175 (seguros vigentes, combustible).
- Documentación MCP: `docs/mcp/tools/autos.md`, `docs/mcp/tools/impact.json`, `docs/mcp/tools/contracts.json`, `docs/mcp/tools/crud-coverage.json`.
- Fuentes externas: SSN, Ley 17.418, Salesforce Insurance Claims, Allianz Argentina (ver §4.1).

---

## 11. Historial de Cambios

| Fecha | Autor | Descripción |
|-------|-------|-------------|
| 2026-12-10 | opencode | Creación inicial de la especificación |
| 2026-12-10 | opencode | Issue #190 creado; spec lista para implementar (`pending_execution`) |
| 2026-12-10 | opencode | QA APROBADO (AGE-115) y Security APROBADO (AGE-118); spec preparada para release (`pending_release`) |
| 2026-12-10 | opencode | Release `v0.5.42` / `mcp-v0.6.16`; merge `9cca6779`, bump `1a74c3cf`; issue #190 cerrado |
