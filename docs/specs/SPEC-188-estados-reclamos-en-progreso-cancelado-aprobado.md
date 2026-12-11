---
title: "Estados de reclamos (En progreso, Cancelado, Aprobado) en UI y MCP"
id: "SPEC-188"
status: "released"
release: "2026-12-11 — app v0.5.43 (workflow 48832859182), MCP mcp-v0.6.17 (workflow 48832867222), merge f8f0f56c, bump e4fc19bb"
author: "opencode"
created: "2026-12-11"
updated: "2026-12-11"
github_issue: 191
---

# Estados de reclamos (En progreso, Cancelado, Aprobado) en UI y MCP

**ID**: SPEC-188  
**Estado**: released  
**Release**: 2026-12-11 — app `v0.5.43`, MCP `mcp-v0.6.17`  
**Autor**: opencode  
**Creado**: 2026-12-11  
**Actualizado**: 2026-12-11

---

## 1. Resumen Ejecutivo

SPEC-187 agregó los reclamos de seguros de vehículos (`auto_claims`) con tres estados internos: `submitted` (Presentado), `approved` (Aprobado) y `rejected` (Rechazado). El usuario pidió un vocabulario distinto y más simple: **En progreso**, **Cancelado** y **Aprobado**, editable tanto desde la UI como desde la tool MCP. Además, mientras el reclamo está **En progreso**, la UI debe mostrar **cuántos días pasaron desde que se presentó el pedido**.

Esta spec reemplaza el enum por `in_progress`, `cancelled` y `approved`, migra los datos existentes (`submitted` → `in_progress`, `rejected` → `cancelled`, `approved` se conserva) y alinea en un solo cambio el backend, la API, la tool MCP `auto_claims_update`, la UI y el i18n. El contador de días se calcula en el frontend con fechas *date-only* (día calendario, 0 el mismo día) a partir de `submitted_on` y se muestra solo en estado **En progreso**; no se persiste, por lo que nunca queda desactualizado.

El impacto en el iHost es mínimo: no hay tablas nuevas ni dependencias nuevas. La migración reconstruye `auto_claims` porque SQLite no permite modificar un `CHECK` con `ALTER TABLE`; se hace con la misma técnica de rebuild usada en SPEC-167 (`PRAGMA defer_foreign_keys=ON`, copia, `DROP`, `RENAME`, `PRAGMA foreign_key_check`), conservando IDs, datos, índices y el vínculo `auto_maintenances.claim_id`.

> **Las reglas no se copian en la spec.** Se citan por ID desde `docs/rules/` y se declaran en la sección 2.

---

## 2. Cumplimiento de reglas

Reglas del proyecto aplicables a esta spec (índice: `docs/rules/00-index.md`).

| Regla | Cómo la cumple la spec | Criterio |
|---|---|---|
| `ARCH-STACK` | Go + SQLite + React/Tailwind existentes; sin dependencias nuevas | `CA-NF-002` |
| `ARCH-FOLDERS` / `ARCH-LAYERS` | Cambios en `models`, `services`, `api`, `mcp` y `frontend`; el SQL de la migración vive en `migrations/`; ningún handler accede a la DB | `CA-ARCH-LAYERS` |
| `ARCH-MODULES` | N/A: se modifica el dominio autos existente, no se crea un módulo con namespace | — |
| `ARCH-IHOST` | Rebuild de una tabla pequeña; sin procesos, cachés ni dependencias nuevas | `CA-ARCH-IHOST` |
| `ARCH-GO` | `gofmt`, errores explícitos, nombres en inglés, sin logs nuevos | `CA-TEST-LOCAL` |
| `ARCH-MCP-TOOLS-MAP` | `auto_claims_*` ya están registradas con nombre literal; `impact.json` se actualiza y `--check-map` pasa | `CA-DELIV-MCP-IMPACT` |
| `UI-SELECT` | El estado del reclamo y el filtro usan `components/Select.tsx`; no se agrega `<select>` nativo | `CA-UI-SELECT` |
| `UI-SELECT-ADD` | N/A: los selectores de estado y filtro no crean entidades | — |
| `UI-NUMBER-INPUT` | N/A: no se agregan ni modifican campos numéricos; monto reclamado/aprobado siguen con `NumberInput` | — |
| `UI-PHONE-INPUT` | N/A: no hay teléfonos | — |
| `UI-INPUT-TOKENS` | El modal existente conserva `bg-card`, `text-text`, `border-border`; no se agregan colores hardcodeados | `CA-UI-DARKMODE` |
| `UI-DARKMODE` | Badge, chip de días y modal se verifican en tema claro y oscuro | `CA-UI-DARKMODE` |
| `UI-TOGGLE` | N/A: el estado es un enum de 3 valores, no un booleano | — |
| `UI-LIST-PATTERN` | El listado sigue en cards con `CardMenu`; el chip de días se suma a la card, sin formularios inline | `CA-UI-LIST-PATTERN` |
| `UI-CREATE-MENU` | El alta sigue en el `CardMenu`; esta spec no agrega botones de alta | `CA-UI-CREATE-MENU` |
| `UI-EDIT-LABEL` | La acción sigue rotulada con `app.edit`; no se agregan acciones nuevas | `CA-UI-EDIT-LABEL` |
| `UI-TABS` | N/A: no se agregan ni modifican tabs | — |
| `UI-I18N` | Se edita la fuente `frontend/public/i18n/{es,en}.json`, con paridad; se eliminan `submitted`/`rejected` y se agregan `in_progress`, `cancelled`, filtro y días | `CA-UI-I18N` |
| `UI-STYLE` | Badge y chip usan tokens (`bg-info/10`, `text-info`, `bg-card`, `text-text-secondary`) | `CA-UI-STYLE` |
| `UI-GUARDRAIL` | `check:ui`, `check:i18n`, `check:numbers` y `npm run build` pasan | `CA-UI-GUARDRAIL` |
| `UX-BACK` | N/A: no se agregan rutas ni páginas de detalle | — |
| `UX-MODAL` | El `ClaimModal` existente conserva overlay bloqueante, X/Cancelar y `z-[60]`; no se cambia el patrón | `CA-UX-MODAL` |
| `UX-MODAL-CONFIRM` | N/A: no se agregan confirmaciones por palabra | — |
| `UX-DETAIL-ACTIONS` | N/A: las acciones del detalle siguen en el `CardMenu` | `CA-UX-DETAIL-ACTIONS` |
| `UX-DETAIL-READONLY` | N/A: el detalle no se convierte en formulario; el estado se edita en el modal | `CA-UX-DETAIL-READONLY` |
| `UX-PREREQ` | Se conserva la regla: solo un reclamo `approved` puede vincular reparaciones; backend y frontend la respetan | `CA-UX-PREREQ` |
| `UX-EMPTY` | Se conservan los estados vacíos existentes; el filtro sin resultados sigue mostrando `empty_filter` | `CA-UX-EMPTY` |
| `UX-LOADING` | N/A: no se agregan cargas nuevas | — |
| `UX-FEEDBACK` | Los errores de estado se muestran junto al campo; se conservan los toasts de guardado | `CA-UX-FEEDBACK` |
| `UX-FORMS` | El modal mantiene Guardar/Cancelar y validación previa; solo cambia el enum y las reglas de resolución | `CA-UX-FORMS` |
| `DATA-SQLITE` | SQL crudo con `database/sql`; WAL se mantiene | `CA-DATA-MIGRATIONS` |
| `DATA-MIGRATIONS` | `0076_auto_claim_statuses.up.sql` / `.down.sql`, reversibles; se prueban sobre copia de producción en `/tmp` | `CA-DATA-MIGRATIONS` |
| `DATA-NO-DROP` | No se toca `data/app.db`; las pruebas usan `/tmp/test-app.db` o copia en `/tmp` | `CA-DATA-PRODCOPY` |
| `DATA-PRODCOPY` | Se validan conteos por estado antes/después contra copia de producción y se borra la copia | `CA-DATA-PRODCOPY` |
| `DATA-PROTECTED-SCHEMA` | N/A: no se modifica `debts` ni `debt_bills` | — |
| `SEC-NO-PII` | Sin patentes, pólizas, siniestros, montos ni talleres reales; ejemplos `demo-*` | `CA-SEC-SYNTHETIC` |
| `SEC-SYNTHETIC` | Ejemplos con `SIN-DEMO-001`, `Póliza Demo`, montos ficticios | `CA-SEC-SYNTHETIC` |
| `SEC-COMMIT` / `SEC-HOOKS` | `git diff --cached` revisado; hooks instalados; sin `--no-verify` | `CA-SEC-COMMIT` |
| `SEC-INCIDENT` | N/A si no hay incidente; protocolo vigente | — |
| `TEST-LOCAL` / `TEST-CHECKLIST` | `go build`, `go test`, `npm test`, `npm run check:*`, `npm run build` y prueba manual | `CA-TEST-LOCAL` |
| `TEST-MCP-CONTRACT` | `contracts.json` regenerado con intención; `go test ./internal/mcp/...` y `TestMCPBackendContract` verdes | `CA-TEST-MCP-CONTRACT` |
| `TEST-SERVER` / `TEST-TESTUSER` | Server local con `check-server.sh` y usuario de `create-test-user.sh` | `CA-TEST-SERVER` |
| `TEST-KILLALL` | Nunca `pkill`; en sesiones paralelas se detiene solo el PID propio | `CA-TEST-SERVER` |
| `TEST-USER-FLOW` | No se declara terminada sin confirmación manual del usuario (🤖) | `CA-TEST-USER-FLOW` |
| `DELIV-WORKTREE` | Todo el trabajo ocurre en `/home/paulomcnally/github/p40la-ihost-spec-188`, rama `feature/SPEC-188` | `CA-DELIV-WORKTREE` |
| `DELIV-CONFIRM` | Merge y push solo con confirmación explícita; sin `--force` | `CA-DELIV-CONFIRM` |
| `DELIV-COMMIT` | Commits `SPEC-188: ...` | `CA-DELIV-COMMIT` |
| `DELIV-HOOKS` | Hooks instalados; sin `--no-verify` | `CA-DELIV-HOOKS` |
| `DELIV-LABELS` | Issue con `spec/draft`; transición a `spec/pending-execution` | `CA-DELIV-LABELS` |
| `DELIV-MCP-DOCS` / `DELIV-MCP-DOCS-SUBAGENT` | `docs/mcp/tools/autos.md` y conteos se actualizan en el mismo commit; redacción/revisión delegada a un subagente | `CA-DELIV-MCP-DOCS` |
| `DELIV-MCP-IMPACT` / `DELIV-MCP-IMPACT-SUBAGENT` | Sección 6 completa con tools afectadas, ruta de dependencia y `Validación subagente:` | `CA-DELIV-MCP-IMPACT` |
| `DELIV-MCP-CRUD` | `auto_claims` sigue declarada como `crud`; se agrega la migración `0076` a su lista | `CA-DELIV-MCP-CRUD` |

---

## 3. Requerimientos

### 3.1 Requerimientos Funcionales (P0 — Obligatorios)

1. **REQ-001 — Nuevo enum de estados.** Reemplazar en `internal/models/auto_claim.go` las constantes `ClaimStatusSubmitted` y `ClaimStatusRejected` por `ClaimStatusInProgress = "in_progress"` y `ClaimStatusCancelled = "cancelled"`; conservar `ClaimStatusApproved = "approved"`. `ClaimStatuses` debe contener exactamente `in_progress`, `cancelled`, `approved` en ese orden. No deben quedar referencias a `submitted` ni `rejected` en el dominio de reclamos.
2. **REQ-002 — Migración de datos y constraint.** Crear `migrations/0076_auto_claim_statuses.up.sql` que reconstruya `auto_claims` con `CHECK (status IN ('in_progress', 'cancelled', 'approved'))` y `DEFAULT 'in_progress'`, migrando `submitted → in_progress`, `rejected → cancelled` y conservando `approved`. Conservar todas las columnas, defaults, checks, FKs, IDs, `created_at`/`updated_at`, recrear `idx_auto_claims_auto_date` e `idx_auto_claims_service` y preservar el contador de `AUTOINCREMENT` en `sqlite_sequence` (precedente `migrations/0068_auto_inspection_ignored.up.sql:52-54`). El `.down.sql` revierte el enum y mapea `in_progress → submitted`, `cancelled → rejected`. Ambos usan `PRAGMA defer_foreign_keys=ON;` y terminan con `PRAGMA foreign_key_check;`, siguiendo el precedente de SPEC-167 (`migrations/0064_services_scope_institutions_scope.up.sql`). El vínculo `auto_maintenances.claim_id` debe sobrevivir intacto.
3. **REQ-003 — Alta de reclamo.** `AutoClaimService.Create` sigue forzando el estado inicial, ahora `in_progress`; fuerza `resolved_on = nil` y `approved_amount = 0`; el cliente no puede enviar otro estado en el alta (si lo envía, se ignora, igual que hoy).
4. **REQ-004 — Edición y transiciones.** `AutoClaimService.Update` acepta solo `in_progress`, `cancelled` y `approved`. Reglas:
   - `approved` y `cancelled` exigen `resolved_on` (no futura y `>= submitted_on`).
   - `in_progress` prohíbe `resolved_on` y limpia `approved_amount`.
   - `approved_amount` solo se acepta con `approved`; con otro estado el backend responde `400 invalid_request` (la UI y el MCP envían `0` para no caer en ese error).
   - Un reclamo `approved` con reparaciones vinculadas no puede pasar a `in_progress` ni a `cancelled` (`409 claim_has_repairs`).
   - Solo un reclamo `approved` puede vincular reparaciones (`400 claim_not_approved`), sin cambios.
   - Cualquier transición entre los tres estados está permitida si cumple las reglas anteriores (no se agrega una máquina de estados cerrada).
5. **REQ-005 — API HTTP.** `PUT /api/autos/{id}/claims/{claim_id}` acepta `status` con los valores nuevos; un valor fuera del enum responde `400 invalid_value`; se conservan los códigos existentes (`invalid_request`, `invalid_date`, `claim_has_repairs`, `claim_not_approved`, `not_found`). `GET`/`PUT` devuelven `status` con los valores nuevos. No hay rutas nuevas ni cambios de envelope.
6. **REQ-006 — Tool MCP `auto_claims_update`.** El campo `status` acepta `in_progress`, `cancelled` y `approved`; se actualizan la descripción de la tool en `internal/mcp/tools/autos/tools.go` («al aprobar o cancelar exige `resolved_on`»), el `jsonschema` de `status` y `resolved_on` en `claims.go`, y el mensaje de error. La tool valida antes de llamar al backend: estado válido; `resolved_on` presente (en el input o en el reclamo actual) para `approved`/`cancelled`; `resolved_on` se limpia para `in_progress`; `approved_amount` se limpia fuera de `approved`. `auto_claims_create` documenta que el estado inicial es `in_progress` (no se envía `status`). `auto_claims_list`/`auto_claims_get` devuelven los valores nuevos sin cambios estructurales. `docs/mcp/tools/impact.json` suma `migrations/0076_auto_claim_statuses.*` a las dependencias de las tools de reclamos y mantenimientos, y `docs/mcp/tools/crud-coverage.json` suma la migración `0076` a `auto_claims`.
7. **REQ-007 — Modal de edición en UI.** `ClaimModal` ofrece exactamente tres opciones de estado con las etiquetas nuevas. Al elegir `approved`, muestra monto aprobado y fecha de resolución; al elegir `cancelled`, muestra fecha de resolución; al elegir `in_progress`, limpia fecha de resolución y monto aprobado. La validación `validateClaimForm` exige `resolved_on` para `approved`/`cancelled` y no lo exige para `in_progress`. El payload envía `resolved_on` solo para estados terminales.
8. **REQ-008 — Días transcurridos en estado En progreso.** Cuando el reclamo está `in_progress`, la UI muestra la cantidad de días calendario transcurridos desde `submitted_on` hasta hoy, calculada en el frontend con fechas *date-only* (medianoche UTC para evitar DST), como `hoy − submitted_on`. El mismo día muestra `0`/«Hoy». El contador aparece en la card del listado (chip en la fila de badges) y en el detalle del reclamo (fila «Días en trámite» dentro del bloque de datos). Si el reclamo no está `in_progress`, no se muestra. Si `submitted_on` falta, es inválida o es futura, no se muestra. El valor se recalcula al cargar y al editar `submitted_on`; no se persiste. Helpers en `frontend/src/utils/autoClaim.ts`: `claimDaysInProgress(submittedOn, today?) : number | null` (días calendario, `0` el mismo día, `null` si la fecha no es válida/futura) y `claimDaysInProgressText(days, t) : string` (elige `autos.claims.days.zero|one|other` y reemplaza `{count}`).
9. **REQ-009 — Badge y filtro de estados.** `claimStatusTone` mapea `in_progress → info`, `approved → success`, `cancelled → danger`. El filtro de la sub-pestaña Reclamos usa `all`, `in_progress`, `approved`, `cancelled`, con etiquetas «Todos», «En progreso», «Aprobados», «Cancelados». El chip de días usa los tokens del tema y tiene `aria-label` con el texto completo.
10. **REQ-010 — i18n.** En `frontend/public/i18n/es.json` y `en.json`: eliminar `autos.claims.status.submitted` y `.rejected`, agregar `.in_progress` y `.cancelled`, conservar `.approved`; eliminar `autos.claims.filter.submitted` y `.rejected`, agregar `.in_progress` y `.cancelled`; agregar las claves de días (`autos.claims.days.label`, `.zero`, `.one`, `.other`). Paridad es/en y ninguna clave usada puede faltar. Editar **solo** `frontend/public/i18n/`; después correr `npm run build`, que sincroniza `frontend/src/i18n/` y la salida `public/i18n/`, y commitear los tres artefactos (la fuente y lo generado), sin editar a mano los generados.
11. **REQ-011 — Tests.** Actualizar y agregar:
    - Go: `internal/models` (enum), `internal/services/auto_claim_test.go` (alta `in_progress`, transiciones, `resolved_on`, `approved_amount`, reparaciones), `internal/storage/auto_claim_test.go`, `internal/api/auto_claim_handlers_test.go`, `internal/db/migrate_076_test.go` (up/down, mapeo, CHECK rechaza valores viejos, FK e índices intactos).
    - MCP: `internal/mcp/tools/autos/claims_test.go`, `tools_test.go`, `protocol_test.go` y `TestToolContracts` con golden actualizado.
    - Frontend: `frontend/tests/autoClaim.test.ts` (tonos, validación de estados, cálculo de días con caso 0, 1 y N, fecha inválida/futura).
12. **REQ-012 — Sin regresiones.** Se conservan el CRUD de reclamos, la asociación a póliza/cobertura, las reparaciones vinculadas, los totales por moneda, los bloqueos por reparaciones, el borrado de reclamos y los flujos de seguros, mantenimientos e inspecciones.

### 3.2 Requerimientos Funcionales (P1 — Importantes)

1. **REQ-013 — Texto de días accesible.** El chip de días en la card y el valor en el detalle incluyen el texto completo («Hoy», «1 día», «N días») y un `aria-label` que aclara que son días desde la presentación.
2. **REQ-014 — Contexto de la fecha de presentación.** La card y el detalle exponen `submitted_on` junto al contador (texto secundario, `title` o `aria-label`), para que «12 días» tenga una fecha de referencia, sin cambiar el layout ni agregar columnas.

### 3.3 Requerimientos Funcionales (P2 — Deseables)

1. **REQ-015 — Historial de estados.** Auditoría append-only de transiciones (fecha, estado anterior, estado nuevo, nota). Fuera de alcance: no hay tabla de historial.
2. **REQ-016 — Motivo y origen de cancelación.** `cancelled_by` (`insured`/`insurer`) y `cancel_reason`. Fuera de alcance; el modelo queda con un solo estado `cancelled`.
3. **REQ-017 — Plazo legal informativo.** Mostrar una referencia de 30 días corridos (Ley 17.418, art. 56) como texto informativo. Fuera de alcance; no se calculan vencimientos ni responsabilidades.

### 3.4 Requerimientos No Funcionales

- **Rendimiento**: no se agregan consultas; el listado y el detalle siguen usando las mismas consultas indexadas. El cálculo de días es O(1) en el frontend. Con 500 reclamos por auto, la lista debe seguir respondiendo por debajo de 150 ms en el iHost.
- **Memoria**: el rebuild de `auto_claims` mantiene el mismo tamaño por fila (~250 bytes); no hay cachés ni workers nuevos.
- **Seguridad**: los endpoints siguen detrás de `authMiddleware`; las tools de escritura respetan `dry_run` y `P40LA_MCP_ALLOW_WRITES`. No se agregan datos sensibles.
- **Almacenamiento**: la migración es transaccional y reversible; el rebuild copia todas las filas y conserva IDs y vínculos.
- **Disponibilidad**: si la migración falla, el server no levanta (comportamiento actual) y se restaura la copia previa. La tabla es pequeña; el bloqueo por rebuild es breve.
- **iHost**: sin dependencias nuevas de Go ni npm; sin cambios en el health check.

---

## 4. Investigación y Decisiones Técnicas

### 4.1 Contexto investigado

**Código actual (verificado en `main` al 2026-12-11):**

- `internal/models/auto_claim.go:5-13` define `ClaimStatusSubmitted`, `ClaimStatusApproved`, `ClaimStatusRejected` y `ClaimStatuses`.
- `migrations/0075_auto_claims.up.sql:14` crea `status TEXT NOT NULL DEFAULT 'submitted' CHECK (status IN ('submitted', 'approved', 'rejected'))`. SQLite no permite alterar un `CHECK`: hay que reconstruir la tabla.
- `internal/services/auto_claim.go`: `Create` fuerza `ClaimStatusSubmitted` (~135); `Update` valida el enum con `isClaimStatus` y aplica las reglas de `resolved_on`/`approved_amount` (~176-209); `validateResolution` exige fecha para estados terminales (~329-360); `CanLinkMaintenance` exige `approved` (~274-286).
- `internal/mcp/tools/autos/claims.go:44` describe `status` como `submitted, approved o rejected`; `:221-223` valida esos literales; `:251-254` limpia `resolved_on`/`approved_amount` para `submitted`.
- `frontend/src/components/auto/ClaimModal.tsx`: `statusOptions` con `submitted/approved/rejected`; `handleStatusChange` precarga `today` para estados terminales; el payload envía `resolved_on` para `approved`/`rejected`.
- `frontend/src/pages/AutoShowPage.tsx:74` y `:307-312`: filtro con `submitted/approved/rejected`.
- `frontend/src/components/auto/AutoClaimCard.tsx` y `AutoClaimShowPage.tsx`: muestran badge, cobertura, fechas y montos; no hay contador de días.
- `frontend/src/utils/autoClaim.ts`: `claimStatusTone`, `validateClaimForm`, `claimRepairTotals`; no existe un helper de días transcurridos.
- `frontend/src/utils/policyCountdown.ts` y `paymentTiming.ts`: patrón existente para diferencias de días calendario con `Date.UTC` (sin DST) y textos relativos.
- `frontend/src/components/MaintenanceModal.tsx:62` filtra `claim.status === 'approved'` para el selector «Reclamo»; se conserva.
- `internal/models/auto_maintenance.go:25` expone `ClaimStatus` en las reparaciones; los valores cambian pero el campo no.
- `internal/db/db.go`: las migraciones se aplican con `PRAGMA foreign_keys=OFF` en la conexión y cada archivo dentro de una transacción; hay precedente de rebuild en `migrations/0064_services_scope_institutions_scope.up.sql` con `PRAGMA defer_foreign_keys=ON` y `PRAGMA foreign_key_check`, y un test de rebuild en `internal/db/migrate_064_test.go`.
- i18n: la fuente de verdad es `frontend/public/i18n/{es,en}.json` (bloque `autos.claims` en las líneas 1461-1542); `frontend/src/i18n/*.json` es una copia generada por `frontend/scripts/sync-i18n.cjs` durante `npm run build`.
- `docs/mcp/tools/autos.md:1599-1609` documenta el estado inicial `submitted` y el enum de `auto_claims_update`; `docs/mcp/tools/contracts.json:257-263` congela la descripción de `status` y `:182` la de la tool.

**Fuentes externas consultadas (contexto, no implementación):**

- [Elysian — Insurance claims lifecycle](https://elysian.is/field-guide/claims-lifecycle) y [Solomon Partners — Lifecycle of a Claim](https://solomonpartners.com/insights/reports/lifecycle-of-a-claim-from-first-notice-of-loss-to-subrogation/): secuencia denuncia → triaje → investigación → decisión → pago/cierre.
- [Root — View the status of a claim](https://support.root.co.za/hc/en-us/articles/6890550599964-View-the-status-of-a-claim) y [BriteCore — Set and update claim status](https://help.britecore.com/hc/en-us/articles/8723317057683-Step-11-Set-and-update-claim-status): separación entre estado del trámite y resultado; los cierres no son todos «aprobado».
- [ASIC REP 245](https://download.asic.gov.au/media/1343666/rep245-issued-10-August-2011.pdf): la industria usa `withdrawn`/`cancelled`/`closed` de forma laxa para reclamos sin decisión de cobertura.
- [SSN — Preguntas frecuentes patrimoniales](https://www.argentina.gob.ar/superintendencia-de-seguros/portal-ciudadano/preguntas-frecuentes/patrimoniales) y [Ley 17.418](https://servicios.infoleg.gob.ar/infolegInternet/anexos/35000-39999/39520/texact.htm): art. 56 (30 días para pronunciarse) y art. 49 (15 días para pagar). Solo contexto.
- Convención de antigüedad: días calendario = `hoy − presentación`, 0 el mismo día; se muestra «Hoy» para evitar la sensación de error y no se usa «Día X» sin un total. Referencias: [b2kit day counter](https://b2kit.com/tools/day-counter), [BotMinds — claim cycle time](https://www.botminds.ai/solutions/claims-cycle-time-monitoring/what-is-claim-cycle-time).

### 4.2 Opciones evaluadas — vocabulario de estados

| Opción | Pros | Contras | Decisión |
|---|---|---|---|
| A. Conservar `submitted/rejected` en DB/API y solo cambiar etiquetas de UI | Cero migración | El MCP seguiría aceptando `submitted/rejected`, contradiciendo el pedido; el contrato y los agentes usan un vocabulario que el usuario no ve | ❌ Rechazada |
| B. Nuevo enum `in_progress/cancelled/approved` con migración de datos | Coincide con el pedido en UI y MCP; contrato explícito; datos existentes preservados | Requiere rebuild de tabla por el `CHECK` | ✅ Seleccionada |
| C. Agregar `in_progress` como cuarto estado y conservar `submitted`/`rejected` | Migración mínima | Deja dos estados activos casi idénticos y cinco opciones donde el usuario pidió tres | ❌ Rechazada |
| D. Mantener `rejected` separado de `cancelled` | Semánticamente más rico (rechazo de aseguradora vs desistimiento) | El usuario pidió explícitamente tres estados; fuera de alcance | ❌ Rechazada (documentada en §10) |

### 4.3 Opciones evaluadas — cálculo de días

| Opción | Pros | Contras | Decisión |
|---|---|---|---|
| A. Calcular en el frontend con la fecha local del dispositivo | Coincide con la fecha que ve el usuario; reutiliza el patrón de `policyCountdown`/`paymentTiming`; no toca el contrato | El MCP no recibe el número de días (solo fechas) | ✅ Seleccionada |
| B. Calcular en el backend y exponer `days_in_progress` | Un único valor para UI y MCP | Depende de la zona horaria del server; agrega un campo al contrato y cálculo por fila | ❌ Rechazada (el requisito es de UI) |

### 4.4 Decisiones arquitectónicas (ADRs)

**ADR-001 — El enum canónico es `in_progress`, `cancelled`, `approved`.**
- **Contexto**: el usuario enumeró exactamente tres estados y quiere editarlos en UI y MCP.
- **Decisión**: reemplazar el enum en DB, modelo, API, MCP, UI e i18n; migrar `submitted → in_progress` y `rejected → cancelled`.
- **Consecuencias**: vocabulario único en todo el sistema; los reclamos históricos rechazados pasan a mostrarse como cancelados (supuesto §10.1). Los clientes MCP que enviaban `submitted`/`rejected` deben usar los valores nuevos; el error `invalid_value` lo indica.

**ADR-002 — La migración reconstruye `auto_claims`.**
- **Contexto**: SQLite no permite modificar el `CHECK` de `status` con `ALTER TABLE`.
- **Decisión**: crear `auto_claims_new` con el nuevo `CHECK`, copiar con `CASE`, `DROP TABLE auto_claims`, `RENAME`, recrear índices; `PRAGMA defer_foreign_keys=ON` y `PRAGMA foreign_key_check`.
- **Consecuencias**: se conservan IDs, datos, `created_at`/`updated_at` y el vínculo `auto_maintenances.claim_id`; la migración es reversible y se valida sobre copia de producción.

**ADR-003 — Los días se calculan en el frontend, no se persisten.**
- **Contexto**: el dato es «hoy − fecha de presentación» y cambia todos los días.
- **Decisión**: helper puro en `frontend/src/utils/autoClaim.ts` con fechas *date-only* y `Date.UTC`; se muestra solo en `in_progress`.
- **Consecuencias**: no hay columnas nuevas ni desactualización; el cálculo se puede testear sin backend. El MCP no expone el número, pero sí `submitted_on` para que un agente lo derive.

**ADR-004 — Transiciones abiertas con reglas de integridad.**
- **Contexto**: el flujo actual permite volver de `approved` a `submitted` (hoy `in_progress`) si no hay reparaciones.
- **Decisión**: cualquier transición entre los tres estados es válida si cumple `resolved_on`, `approved_amount` y el bloqueo por reparaciones.
- **Consecuencias**: no se rompe el flujo existente ni se agrega una máquina de estados que el usuario no pidió; las reglas quedan explícitas y testeadas.

**ADR-005 — No se agregan tools MCP nuevas.**
- **Contexto**: las tools `auto_claims_*` ya existen desde SPEC-187 y cubren el CRUD.
- **Decisión**: cambiar el enum y la validación de `auto_claims_update`; actualizar contrato, manifiesto y documentación. El alta sigue fijando `in_progress`.
- **Consecuencias**: menos superficie y menos riesgo; los agentes siguen usando las mismas tools.

**ADR-006 — «Cancelado» es un cierre sin aprobación.**
- **Contexto**: la investigación muestra que «cancelado/rechazado/desistido» se usan con matices distintos.
- **Decisión**: un solo estado `cancelled` que representa cualquier cierre que no sea aprobado; no se agrega `rejected`.
- **Consecuencias**: se cumple el pedido; si en el futuro se necesita distinguir rechazo de aseguradora vs desistimiento, se agrega un motivo/origen (P2).

---

## 5. Diseño Técnico

### 5.1 Diagrama de arquitectura

```
[ClaimModal / AutoClaimCard / AutoClaimShowPage]
        |  status in_progress|cancelled|approved
        v
[api.autos.claims.update] --PUT--> [ClaimHandlers] --> [AutoClaimService] --> [AutoClaimStorage] --> SQLite auto_claims
        ^                                   |
        |                                   +--> valida enum, resolved_on, approved_amount, reparaciones
        |
[auto_claims_update (MCP)] --PUT--> misma cadena

Días en trámite: [utils/autoClaim.ts] calcula hoy - submitted_on (frontend, solo in_progress)
```

### 5.2 Componentes

#### 5.2.1 Modelo y servicio (Go)
- **Responsabilidad**: enum canónico, validaciones de transición y reglas de integridad.
- **Interfaz**: `models.ClaimStatuses`, `AutoClaimService.Create/Update/Get/List/Delete/CanLinkMaintenance`.
- **Dependencias**: las existentes (`AutoClaimStorage`, `AutoStorage`, `ServiceStorage`, `AutoServiceStorage`, `CurrencyStorage`).
- **Ubicación**: `internal/models/auto_claim.go`, `internal/services/auto_claim.go`, `internal/storage/auto_claim.go` (sin cambios de SQL).

#### 5.2.2 API HTTP
- **Responsabilidad**: parsear y responder; sin lógica nueva.
- **Interfaz**: `PUT /api/autos/{id}/claims/{claim_id}` con `status` nuevo; `GET`/`POST` sin cambios estructurales.
- **Ubicación**: `internal/api/auto_claim_handlers.go` (sin cambios de rutas).

#### 5.2.3 MCP
- **Responsabilidad**: validar el estado antes de llamar al backend y documentar el enum.
- **Interfaz**: `auto_claims_update` (entrada `status`), `auto_claims_create` (estado inicial), `auto_claims_list/get` (salida).
- **Ubicación**: `internal/mcp/tools/autos/claims.go`, `internal/mcp/api/autos.go` (tipos), `docs/mcp/tools/autos.md`.

#### 5.2.4 Frontend
- **Responsabilidad**: editar el estado, mostrarlo y calcular los días.
- **Interfaz**: `ClaimModal` (Select de estado), `ClaimStatusBadge` (tonos), `AutoClaimCard` (chip de días), `AutoClaimShowPage` (fila/chip de días), `utils/autoClaim.ts` (helpers y validación).
- **Ubicación**: `frontend/src/components/auto/`, `frontend/src/pages/AutoShowPage.tsx`, `frontend/src/pages/AutoClaimShowPage.tsx`, `frontend/src/utils/autoClaim.ts`, `frontend/src/types/index.ts`.

### 5.3 Modelo de datos

La tabla `auto_claims` no cambia de columnas; solo cambia el dominio de `status`:

```
auto_claims
- status: TEXT NOT NULL DEFAULT 'in_progress'
          CHECK (status IN ('in_progress', 'cancelled', 'approved'))
- submitted_on: TEXT NOT NULL  (fecha de presentación; base del contador de días)
- resolved_on: TEXT NULL       (obligatoria para cancelled/approved)
- approved_amount: REAL NOT NULL DEFAULT 0 (solo con approved)
```

Mapeo de migración:

| Valor anterior | Valor nuevo | Etiqueta |
|---|---|---|
| `submitted` | `in_progress` | En progreso |
| `approved` | `approved` | Aprobado |
| `rejected` | `cancelled` | Cancelado |

### 5.4 Migración `0076_auto_claim_statuses`

Esquema de referencia (el Developer debe respetar todas las columnas y constraints de `0075`):

```sql
PRAGMA defer_foreign_keys=ON;

CREATE TABLE auto_claims_new (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    auto_id INTEGER NOT NULL,
    service_id INTEGER NOT NULL,
    coverage_type TEXT NOT NULL CHECK (coverage_type IN ('daños_a_terceros', 'full_cover')),
    claim_number TEXT NOT NULL DEFAULT '',
    occurred_on TEXT NOT NULL,
    submitted_on TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL DEFAULT 'in_progress'
        CHECK (status IN ('in_progress', 'cancelled', 'approved')),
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

INSERT INTO auto_claims_new (
    id, auto_id, service_id, coverage_type, claim_number, occurred_on, submitted_on,
    description, status, claimed_amount, approved_amount, currency_id, resolved_on,
    notes, created_at, updated_at
)
SELECT
    id, auto_id, service_id, coverage_type, claim_number, occurred_on, submitted_on,
    description,
    CASE status
        WHEN 'submitted' THEN 'in_progress'
        WHEN 'rejected' THEN 'cancelled'
        ELSE status
    END,
    claimed_amount, approved_amount, currency_id, resolved_on, notes, created_at, updated_at
FROM auto_claims;

DROP TABLE auto_claims;
ALTER TABLE auto_claims_new RENAME TO auto_claims;

CREATE INDEX IF NOT EXISTS idx_auto_claims_auto_date
    ON auto_claims(auto_id, occurred_on DESC, id DESC);
CREATE INDEX IF NOT EXISTS idx_auto_claims_service
    ON auto_claims(service_id);

-- Conservar el contador de AUTOINCREMENT.
DELETE FROM sqlite_sequence WHERE name IN ('auto_claims', 'auto_claims_new');
INSERT INTO sqlite_sequence (name, seq)
SELECT 'auto_claims', COALESCE(MAX(id), 0) FROM auto_claims;

PRAGMA foreign_key_check;
```

El `.down.sql` repite el rebuild con el `CHECK` viejo y el `CASE` inverso (`in_progress → submitted`, `cancelled → rejected`).

### 5.5 APIs / Contratos

#### `PUT /api/autos/{id}/claims/{claim_id}`

**Request (fragmento)**:
```json
{
  "status": "in_progress",
  "occurred_on": "2026-12-01",
  "submitted_on": "2026-12-02",
  "description": "Reclamo demo por daño parcial",
  "resolved_on": null,
  "approved_amount": 0
}
```

**Response 200 (fragmento)**:
```json
{
  "id": 7,
  "status": "in_progress",
  "submitted_on": "2026-12-02",
  "resolved_on": null,
  "approved_amount": 0
}
```

**Errores**:
```json
{ "error": "invalid_value", "message": "el estado del reclamo es inválido" }
{ "error": "invalid_request", "message": "la fecha de resolución es requerida al aprobar o cancelar" }
{ "error": "claim_has_repairs", "message": "el reclamo tiene reparaciones asociadas" }
```

#### `auto_claims_update` (MCP)

- `status`: `in_progress` | `cancelled` | `approved` (opcional; merge parcial).
- `resolved_on`: obligatorio (input o valor actual) para `approved`/`cancelled`; se ignora/limpia para `in_progress`.
- `approved_amount`: solo con `approved`; en otro estado se fuerza a `0`.
- `dry_run`: se conserva (`true` por defecto).

### 5.6 Comportamiento UI por estado

| Estado | Badge | Campos del modal | Payload |
|---|---|---|---|
| `in_progress` | info | Fecha de resolución oculta; monto aprobado oculto | `resolved_on: null`, `approved_amount: 0` |
| `cancelled` | danger | Fecha de resolución visible y obligatoria (precarga hoy); monto aprobado oculto | `resolved_on: <fecha>`, `approved_amount: 0` |
| `approved` | success | Fecha de resolución y monto aprobado visibles; resolución obligatoria | `resolved_on: <fecha>`, `approved_amount: <monto>` |

Chip de días: visible solo con `in_progress`; valor `hoy − submitted_on` en días calendario (`0 → «Hoy»`).

### 5.7 Dependencias

- **Internas**: `AutoClaimService`, `AutoClaimStorage`, `AutoClaimHandlers`, `internal/mcp/api/autos.go`, `internal/mcp/tools/autos/claims.go`, `ClaimModal`, `ClaimStatusBadge`, `AutoClaimCard`, `AutoClaimShowPage`, `AutoShowPage`, `utils/autoClaim.ts`, i18n.
- **Externas**: ninguna nueva.

---

## 6. Impacto en tools MCP

> Obligatorio (`DELIV-MCP-IMPACT`). Análisis ejecutado con `./scripts/check-mcp-impact.sh --files internal/models/auto_claim.go,internal/services/auto_claim.go,internal/storage/auto_claim.go,internal/api/auto_claim_handlers.go,internal/mcp/api/autos.go,internal/mcp/tools/autos/claims.go,internal/mcp/tools/autos/tools.go,migrations/0076_auto_claim_statuses.up.sql` y validado por un subagente (`DELIV-MCP-IMPACT-SUBAGENT`).

| Tool | ¿Afectada? | Motivo / ruta de dependencia | Contrato |
|---|---|---|---|
| `auto_claims_update` | Sí | `claims.go` → `PUT /api/autos/{id}/claims/{claim_id}` → `AutoClaimService.Update` → `auto_claims`; cambia el enum de `status` y la validación | **Cambia**: `tools.go` describe «al aprobar o rechazar»; `claims.go` enumera `submitted/approved/rejected` en el `jsonschema` de `status` y `resolved_on`; golden actualizado |
| `auto_claims_create` | Sí (comportamiento) | `claims.go` → `POST` → `AutoClaimService.Create`; el estado inicial pasa a `in_progress` | Sin cambio estructural; la salida refleja el nuevo estado |
| `auto_claims_list` | Sí (salida) | `claims.go` → `GET /api/autos/{id}/claims` → `AutoClaimService.List` → `auto_claims`; los valores de `status` cambian | Sin cambio de esquema; valores nuevos |
| `auto_claims_get` | Sí (salida) | `claims.go` → `GET /api/autos/{id}/claims/{id}` → `AutoClaimService.Get` → `auto_claims` | Sin cambio de esquema; valores nuevos |
| `auto_claims_delete` | Sí (dependencia) | Depende de `internal/models/auto_claim.go`, `internal/services/auto_claim.go` y `internal/mcp/tools/autos/`; sin cambio de contrato | Sin cambios |
| `auto_maintenances_list` / `_get` / `_update` / `autos_maintenance_register` | Sí (salida/dependencia) | La salida incluye `claim_status` (`internal/models/auto_maintenance.go:25`); ahora puede ser `in_progress`/`cancelled`; `AutoMaintenanceService` exige `approved` para vincular | Sin cambio estructural; valores nuevos |
| `autos_insurance_register` | Sí (manifiesto) | Declara dependencias sobre `internal/services/auto_claim.go`, `internal/storage/auto_claim.go`, `internal/models/auto_claim.go` e `internal/api/auto_claim_handlers.go` | Sin cambios |
| Resto del catálogo (122 tools) | Sí (manifiesto) | `shared.affects_all` incluye `internal/models/`, `internal/mcp/api/`, `migrations/`, `internal/api/routes.go`, `internal/api/handlers.go`, `cmd/server/`; el cambio toca `internal/models/auto_claim.go`, `internal/mcp/api/autos.go` y `migrations/` | Sin cambios |

**Cobertura CRUD**

| Entidad | Tipo | Create | Read | List | Update | Delete | Migración |
|---|---|---|---|---|---|---|---|
| `auto_claims` | `crud` | `auto_claims_create` | `auto_claims_get` | `auto_claims_list` | `auto_claims_update` | `auto_claims_delete` | `0075_auto_claims`, `0076_auto_claim_statuses` |

`docs/mcp/tools/crud-coverage.json` debe agregar `0076_auto_claim_statuses.up.sql` y `.down.sql` a la entidad `auto_claims` (sin cambiar las tools ni el `kind`).

`docs/mcp/tools/impact.json` debe agregar `migrations/0076_auto_claim_statuses.up.sql` y `.down.sql` a las dependencias explícitas de `auto_claims_*`, `auto_maintenances_*`, `autos_maintenance_register` y `autos_insurance_register`, igual que hoy declaran `0075`.

**Validación subagente**: `explore` — sesión `ses_d9a2a24d0ffe5fa7X4ea7g1mEg` — veredicto: **impacto transversal**. Las **122 tools** del catálogo quedan marcadas por `shared.affects_all` (`internal/models/`, `internal/mcp/api/`, `migrations/`, `internal/api/`). El contrato cambia obligatoriamente en `auto_claims_update` (enum de `status` y texto de `resolved_on`/descripción de la tool); `auto_claims_create`, `auto_claims_get`, `auto_claims_list` y `auto_claims_delete` solo cambian comportamiento/salida. `auto_maintenances_*` y `autos_maintenance_register` ven valores nuevos en `claim_status`, sin cambio de esquema. `crud-coverage.json` debe sumar la migración `0076`; no se agregan tools.

**Manifest**: `docs/mcp/tools/impact.json`  
**Contrato**: `docs/mcp/tools/contracts.json`  
**Documentación**: `docs/mcp/tools/autos.md` (`auto_claims_create:1601`, `auto_claims_update:1605`)  
**Guardrails**: `./scripts/check-mcp-impact.sh --check-map`, `./scripts/check-mcp-impact.sh --staged --gate`, `./scripts/check-mcp-docs.sh --staged`, `./scripts/check-mcp-crud-coverage.sh --check-map`, `go test ./internal/mcp/...`, `go test ./internal/api -run TestMCPBackendContract`.

### 6.1 Inventario de tools afectadas por `shared.affects_all` (122)

`alerts_list`, `auto_claims_create`, `auto_claims_delete`, `auto_claims_get`, `auto_claims_list`, `auto_claims_update`, `auto_fuel_logs_create`, `auto_fuel_logs_delete`, `auto_fuel_logs_list`, `auto_fuel_logs_update`, `auto_inspections_delete`, `auto_inspections_ignore`, `auto_inspections_list`, `auto_inspections_update`, `auto_maintenances_delete`, `auto_maintenances_get`, `auto_maintenances_list`, `auto_maintenances_update`, `auto_rentals_create`, `auto_rentals_delete`, `auto_rentals_list`, `auto_rentals_update`, `automation_accounts_list`, `automation_runs_list`, `autos_create`, `autos_finance_summary`, `autos_inspection_alerts`, `autos_inspection_register`, `autos_insurance_register`, `autos_list`, `autos_maintenance_register`, `autos_update`, `bank_accounts_create`, `bank_accounts_search`, `bank_accounts_update`, `banks_create`, `bills_by_month`, `bills_generate`, `bills_list`, `bills_pay`, `bills_projection`, `bills_summary`, `budget_accounts_list`, `budget_categories_list`, `budget_month_view`, `budget_transactions_create`, `budget_transactions_delete`, `budget_transactions_get`, `budget_transactions_list`, `budget_transactions_update`, `credit_card_statements_get`, `credit_card_statements_list`, `credit_cards_create`, `credit_cards_search`, `credit_cards_update`, `debt_bills_list`, `debt_bills_pay`, `debt_bills_payment_date_update`, `debt_bills_payment_reference_update`, `entities_search`, `home_device_create`, `home_device_delete`, `home_device_get`, `home_device_list`, `home_device_status`, `home_device_type_create`, `home_device_type_list`, `home_device_update`, `home_maintenance_create`, `home_maintenance_get`, `home_maintenance_item_delete`, `home_maintenance_item_move`, `home_maintenance_item_update`, `home_maintenance_labor_register`, `home_maintenance_list`, `home_maintenance_supplies_register`, `home_maintenance_update`, `home_work_request_attachment_add`, `home_work_request_attachment_delete`, `home_work_request_attachment_list`, `home_work_request_attachment_upload_link`, `home_work_request_convert`, `home_work_request_create`, `home_work_request_get`, `home_work_request_list`, `home_work_request_status`, `home_work_request_update`, `homes_create`, `homes_delete`, `homes_get`, `homes_update`, `institutions_create`, `institutions_delete`, `institutions_update`, `pension_catalogs_list`, `pension_finance_summary`, `pension_month_summary`, `pension_records_create`, `pension_records_delete`, `pension_records_get`, `pension_records_list`, `pension_records_pay`, `pension_records_update`, `rental_home_status`, `rental_lease_get`, `rental_leases_list`, `rental_portfolio_summary`, `residential_expenses_create`, `residential_expenses_delete`, `residential_expenses_get`, `residential_expenses_list`, `residential_expenses_update`, `residentials_create`, `residentials_delete`, `residentials_get`, `residentials_list`, `residentials_update`, `services_create`, `services_delete`, `services_get`, `services_update`, `settings_status`.

Todas quedan afectadas solo por dependencia de manifiesto; su contrato no cambia. El Developer debe volver a correr `./scripts/check-mcp-impact.sh --files <archivos>` al terminar y declarar cualquier tool adicional que el script marque.

---

## 7. Criterios de Aceptación

### 7.1 Funcionales

- [ ] **CA-CLAIM-STATUS-001**: `models.ClaimStatuses` contiene exactamente `in_progress`, `cancelled`, `approved`; no quedan constantes ni literales `submitted`/`rejected` en el dominio de reclamos.
- [ ] **CA-CLAIM-STATUS-002**: `POST /api/autos/{id}/claims` crea el reclamo con `status='in_progress'`, `resolved_on=null` y `approved_amount=0`.
- [ ] **CA-CLAIM-STATUS-003**: `PUT` con `status='approved'` y `resolved_on` válida responde `200` y deja el reclamo aprobado; sin `resolved_on` responde `400 invalid_request`.
- [ ] **CA-CLAIM-STATUS-004**: `PUT` con `status='cancelled'` y `resolved_on` válida responde `200`; sin `resolved_on` responde `400 invalid_request`.
- [ ] **CA-CLAIM-STATUS-005**: `PUT` con `status='in_progress'` limpia `resolved_on` y `approved_amount`; con `resolved_on` no nula responde `400`.
- [ ] **CA-CLAIM-STATUS-006**: `PUT` con un estado distinto de los tres nuevos responde `400 invalid_value`.
- [ ] **CA-CLAIM-STATUS-007**: Un reclamo `approved` con reparaciones no puede pasar a `in_progress` ni `cancelled` (`409 claim_has_repairs`); solo `approved` puede vincular reparaciones (`400 claim_not_approved`).
- [ ] **CA-CLAIM-STATUS-008**: `auto_claims_update` acepta los tres estados nuevos, rechaza los viejos con `invalid_value` y valida `resolved_on` antes de llamar al backend.
- [ ] **CA-CLAIM-STATUS-009**: `auto_claims_create` documenta y devuelve `in_progress` como estado inicial.
- [ ] **CA-UI-CLAIM-STATUS**: El modal de edición muestra exactamente «En progreso», «Cancelado» y «Aprobado»; los campos de resolución y monto aprobado aparecen según la tabla §5.6.
- [ ] **CA-UI-CLAIM-DAYS**: Con un reclamo `in_progress` presentado hace 12 días, la card y el detalle muestran «12 días»; el mismo día muestran «Hoy»; con estado `approved` o `cancelled` no muestran el contador.
- [ ] **CA-UI-CLAIM-DAYS-EDIT**: Al editar `submitted_on` y guardar, el contador se recalcula con la nueva fecha.
- [ ] **CA-UI-CLAIM-FILTER**: El filtro muestra «Todos», «En progreso», «Aprobados» y «Cancelados», y filtra por los valores nuevos.
- [ ] **CA-UI-CLAIM-BADGE**: `in_progress` usa tono info, `approved` success y `cancelled` danger; el texto del badge es legible en darkmode.
- [ ] **CA-UI-SELECT**: El estado y el filtro usan el componente `Select`; no hay `<select>` nativo.
- [ ] **CA-UI-I18N**: No quedan claves `status.submitted`, `status.rejected`, `filter.submitted` ni `filter.rejected`; existen `status.in_progress`, `status.cancelled`, `filter.in_progress`, `filter.cancelled` y las claves de días en `es` y `en`; `npm run check:i18n` pasa.
- [ ] **CA-UI-GUARDRAIL**: `npm run check:ui`, `check:i18n`, `check:numbers` y `npm run build` pasan.
- [ ] **CA-UI-DARKMODE**: Modal, badge y chip de días se ven legibles en tema claro y oscuro.
- [ ] **CA-UX-MODAL**: El modal no cierra por click fuera, tiene X/Cancelar visibles y respeta `z-[60]`.
- [ ] **CA-UX-FEEDBACK**: Los errores de estado/resolución se muestran junto al campo y el toast de guardado se conserva.
- [ ] **CA-UX-PREREQ**: Sin aprobación no se ofrece vincular reparaciones; el backend responde `claim_not_approved`.
- [ ] **CA-SEC-SYNTHETIC**: Spec, tests, issue y ejemplos usan solo datos `demo-*`; no hay PII ni datos reales.
- [ ] **CA-DATA-MIGRATIONS**: `0076` up/down se aplican y revierten en una copia de producción en `/tmp`; los conteos por estado coinciden con el mapeo; `PRAGMA foreign_key_check` no devuelve filas; `auto_maintenances.claim_id` conserva sus valores.
- [ ] **CA-DATA-PRODCOPY**: La validación se hace sobre copia en `/tmp` y la copia se borra al terminar.
- [ ] **CA-DELIV-MCP-IMPACT**: La sección 6 declara las tools afectadas y tiene `Validación subagente:` válida.
- [ ] **CA-DELIV-MCP-CRUD**: `crud-coverage.json` declara `0076` en `auto_claims`; `./scripts/check-mcp-crud-coverage.sh --staged` pasa.
- [ ] **CA-TEST-MCP-CONTRACT**: `contracts.json` regenerado; `go test ./internal/mcp/...` y `TestMCPBackendContract` pasan.

### 7.2 No funcionales

- [ ] **CA-NF-001**: El listado de 500 reclamos por auto sigue respondiendo por debajo de 150 ms en el iHost (sin consultas nuevas).
- [ ] **CA-NF-002**: `go build ./...`, `go test ./...`, `npm test`, `npm run build` y los guardrails de UI pasan; sin dependencias nuevas.
- [ ] **CA-NF-003**: Los endpoints siguen detrás de `authMiddleware`; las tools de escritura respetan `dry_run` y `P40LA_MCP_ALLOW_WRITES`.

### 7.3 Testing

- **Unit tests (Go)**:
  - `internal/services/auto_claim_test.go`: alta `in_progress`; transición a `approved`/`cancelled` con `resolved_on`; retorno a `in_progress`; `approved_amount` fuera de `approved`; reclamo aprobado con reparaciones.
  - `internal/storage/auto_claim_test.go`: persistencia y lectura del nuevo enum.
  - `internal/api/auto_claim_handlers_test.go`: códigos `200`/`400`/`409` con los valores nuevos.
  - `internal/db/migrate_076_test.go`: up/down, mapeo de filas, CHECK rechaza `submitted`/`rejected`, índices y FK.
- **Unit tests (frontend)**: `frontend/tests/autoClaim.test.ts` con `claimStatusTone` para los tres estados, `validateClaimForm` para estados terminales, `claimDaysInProgress` (0, 1, 12, fecha inválida/futura) y `claimDaysLabel`.
- **MCP tests**: `internal/mcp/tools/autos/claims_test.go` (update con los tres estados, rechazo de `submitted`), `tools_test.go`, `protocol_test.go` y `TestToolContracts` con golden actualizado.
- **Migración**: copia de producción en `/tmp`; contar reclamos por estado antes y después; verificar `auto_maintenances.claim_id`; correr up y down; borrar la copia.
- **E2E/manual**: crear auto → póliza → reclamo (En progreso) → ver «Hoy» → editar `submitted_on` a 12 días atrás → ver «12 días» → aprobar con fecha y monto → verificar que el contador desaparece → cancelar con fecha → verificar el badge; probar el filtro y darkmode.

### 7.4 Cumplimiento operativo y de arquitectura

- [ ] **CA-ARCH-LAYERS**: el SQL de la migración vive en `migrations/`; los handlers no acceden a la DB; el servicio concentra las reglas.
- [ ] **CA-ARCH-IHOST**: sin dependencias ni procesos nuevos; el rebuild es de una tabla pequeña.
- [ ] **CA-UI-STYLE**: badge y chip usan tokens del tema, sin colores hardcodeados.
- [ ] **CA-UI-LIST-PATTERN**: el listado sigue en cards con `CardMenu`.
- [ ] **CA-UI-CREATE-MENU**: no se agregan botones de alta.
- [ ] **CA-UI-EDIT-LABEL**: las acciones siguen usando `app.edit`.
- [ ] **CA-UX-DETAIL-ACTIONS**: las acciones del detalle siguen en el `CardMenu`.
- [ ] **CA-UX-DETAIL-READONLY**: el detalle no tiene inputs ni botones Guardar/Cancelar.
- [ ] **CA-UX-EMPTY**: se conservan los estados vacíos; el filtro sin resultados muestra `empty_filter`.
- [ ] **CA-UX-FORMS**: una acción primaria (Guardar) y una secundaria (Cancelar).
- [ ] **CA-SEC-COMMIT**: `git diff --cached` sin PII, secretos, DBs, PDFs ni exports; hooks instalados; sin `--no-verify`.
- [ ] **CA-TEST-LOCAL**: `go build ./...`, `go test ./...`, `npm test`, `npm run build` y guardrails pasan.
- [ ] **CA-TEST-SERVER**: `./scripts/check-server.sh` responde OK y la prueba manual usa el usuario de `create-test-user.sh`.
- [ ] **CA-TEST-USER-FLOW**: el usuario confirma la prueba manual (🤖) antes de `pending_release`.
- [ ] **CA-DELIV-WORKTREE**: todo el trabajo ocurre en `/home/paulomcnally/github/p40la-ihost-spec-188`, rama `feature/SPEC-188`.
- [ ] **CA-DELIV-CONFIRM**: merge y push solo con confirmación explícita; sin `--force`.
- [ ] **CA-DELIV-COMMIT**: commits con prefijo `SPEC-188:`.
- [ ] **CA-DELIV-HOOKS**: hooks instalados y sin `--no-verify`.
- [ ] **CA-DELIV-LABELS**: issue con `spec/draft` y transición a `spec/pending-execution`.
- [ ] **CA-DELIV-MCP-DOCS**: `docs/mcp/tools/autos.md` actualizado en el mismo commit; redacción/revisión delegada a un subagente.

---

## 8. Plan de Implementación

### 8.1 Fases

| Fase | Descripción | Estimación | Dependencias |
|---|---|---|---|
| 1 | Modelo, migración `0076`, tests de migración y storage | 0,5 día | Ninguna |
| 2 | Servicio: validaciones y transiciones; tests de servicio y API | 0,5 día | Fase 1 |
| 3 | MCP: enum, validación, contrato, manifiesto, CRUD coverage, docs y tests | 0,5 día | Fase 2 |
| 4 | Frontend: tipos, modal, badge, card, detalle, filtro, días e i18n | 1 día | Fase 2 |
| 5 | Guardrails, copia de producción, prueba manual y correcciones | 0,5 día | Fases 3-4 |

### 8.2 Milestones

1. **MVP**: enum nuevo, migración, edición en UI y MCP, días en progreso, tests.
2. **V1.0**: filtro actualizado, accesibilidad del chip, documentación MCP completa.

---

## 9. Riesgos y Mitigaciones

| Riesgo | Probabilidad | Impacto | Mitigación |
|---|---|---|---|
| El rebuild de `auto_claims` rompe el vínculo `auto_maintenances.claim_id` | Baja | Alto | `PRAGMA defer_foreign_keys=ON`, migraciones con FK OFF, `PRAGMA foreign_key_check`, test de migración y validación sobre copia de producción |
| Pérdida de la distinción «Rechazado» vs «Cancelado» | Media | Medio | Supuesto documentado §10.1; el usuario pidió tres estados; a futuro se puede agregar `cancelled_by`/motivo (P2) |
| Clientes MCP siguen enviando `submitted`/`rejected` | Media | Medio | Error `invalid_value` claro; documentación MCP actualizada; sin alias silenciosos para evitar datos ambiguos |
| Off-by-one en los días por zona horaria/DST | Media | Bajo | Cálculo con fechas *date-only* y `Date.UTC`, igual que `policyCountdown`/`paymentTiming`; tests de 0/1/12 días |
| El contador sigue creciendo tras cerrar el reclamo | Baja | Bajo | Se muestra solo con `in_progress`; al pasar a `approved`/`cancelled` desaparece |
| Se olvida actualizar el filtro y la UI queda con valores viejos | Media | Medio | REQ-009 + `CA-UI-CLAIM-FILTER`; grep de `submitted|rejected` en frontend |
| Regresión en reparaciones por el cambio de estado | Baja | Medio | Se conserva `CanLinkMaintenance` y los tests de reparaciones; `claim_has_repairs` sigue vigente |
| `contracts.json` se regenera sin revisar el diff | Media | Medio | Revisar el golden y declararlo en la spec; `TEST-MCP-CONTRACT` |

---

## 10. Notas y Referencias

### 10.1 Supuestos a validar con el usuario

1. **«Cancelado» reemplaza a «Rechazado».** El usuario enumeró tres estados y no pidió conservar «Rechazado». Los reclamos históricos con `rejected` se migran a `cancelled`. Si se necesita distinguir «rechazado por la aseguradora» de «desistido por el usuario», se agrega como P2 (`cancelled_by`/motivo).
2. **«Fecha del pedido» = `submitted_on` (fecha de presentación).** Es la fecha en que se hizo el reclamo, no la fecha del hecho (`occurred_on`).
3. **Días calendario, 0 el mismo día.** Se muestra «Hoy» para 0 y «N días» para el resto; no se usa «Día X».
4. **El estado inicial sigue siendo uno solo.** Un reclamo nuevo nace «En progreso»; no se permite elegir estado en el alta.
5. **El contador es solo de UI.** El MCP no expone `days_in_progress`; los agentes pueden derivarlo de `submitted_on`. Si el usuario quiere el número por MCP, se agrega en una spec posterior.
6. **Transiciones abiertas.** Se permite volver de `approved`/`cancelled` a `in_progress` si no hay reparaciones vinculadas; no se implementa una máquina de estados cerrada.

### 10.2 Referencias

- Reglas: `docs/rules/00-index.md`, `docs/rules/10-architecture.md`, `20-ui.md`, `30-ux.md`, `40-data.md`, `50-security.md`, `60-testing.md`, `70-delivery.md`.
- Specs relacionadas: SPEC-187 (reclamos y reparaciones), SPEC-167 (rebuild de `services` y cobertura MCP), SPEC-175 (seguros vigentes y countdown).
- Código: `internal/models/auto_claim.go`, `internal/services/auto_claim.go`, `internal/storage/auto_claim.go`, `internal/api/auto_claim_handlers.go`, `internal/mcp/tools/autos/claims.go`, `internal/mcp/api/autos.go`, `migrations/0075_auto_claims.up.sql`, `migrations/0064_services_scope_institutions_scope.up.sql`, `frontend/src/components/auto/`, `frontend/src/pages/AutoShowPage.tsx`, `frontend/src/pages/AutoClaimShowPage.tsx`, `frontend/src/utils/autoClaim.ts`, `frontend/src/utils/policyCountdown.ts`, `frontend/src/utils/paymentTiming.ts`.
- Documentación MCP: `docs/mcp/tools/autos.md`, `docs/mcp/tools/impact.json`, `docs/mcp/tools/contracts.json`, `docs/mcp/tools/crud-coverage.json`.
- Fuentes externas: Elysian, Solomon Partners, Root, BriteCore, ASIC REP 245, SSN, Ley 17.418, b2kit, BotMinds (ver §4.1).

---

## 11. Historial de Cambios

| Fecha | Autor | Descripción |
|---|---|---|
| 2026-12-11 | opencode | Creación inicial de la especificación |
| 2026-12-11 | opencode | Issue #191 creado; spec lista para implementar (`pending_execution`) |
| 2026-12-11 | opencode | Implementada en `feature/SPEC-188` (commits `a698e15e`, `d96d8705`, `d9b54486`); QA PASS (AGE-122, tras fix de AGE-123) y Security APROBADO (AGE-124). Lista para release (`pending_release`) |
| 2026-12-11 | opencode | Release: merge `f8f0f56c`, bump `e4fc19bb`; app `v0.5.43` (workflow `48832859182`) y MCP `mcp-v0.6.17` (workflow `48832867222`) multi-arch; Tailscale sin cambios; issue #191 cerrado (`released`) |
