---
title: "MCP: registros de pensión alimenticia, catálogo de tipos de pago y pago"
id: "SPEC-179"
status: "released"
author: "opencode"
created: "2026-12-02"
updated: "2026-12-02"
release: "2026-12-02 — app v0.5.36, MCP mcp-v0.6.12"
github_issue: 182
---

# MCP: registros de pensión alimenticia, catálogo de tipos de pago y pago

**ID**: SPEC-179<br>
**Estado**: released<br>
**Autor**: opencode<br>
**Creado**: 2026-12-02<br>
**Actualizado**: 2026-12-02<br>
**Release**: 2026-12-02 — app `v0.5.36` (workflow `47006629814`), MCP `mcp-v0.6.12` (workflow `47006632716`), merge `e8a778c0`, bump `0821f1c5`, issue GitHub #182 cerrado

---

## 1. Resumen Ejecutivo

El módulo de Pensión Alimenticia ya está completo en la web (hijos, categorías, registros mensuales, pagos de salario, cierre de mes, comprobantes), pero el servidor MCP solo lo expone en **modo lectura** con `pension_month_summary` y `pension_catalogs_list`. Un agente puede consultar el mes, pero no puede **crear un registro de pensión** ni **marcarlo como pagado**, que es exactamente lo que pidió el usuario. Esta spec agrega seis tools sobre la entidad `support_records` —`pension_records_create`, `pension_records_list`, `pension_records_get`, `pension_records_update`, `pension_records_delete` y `pension_records_pay`— y completa el **catálogo de tipos de pago** en `pension_catalogs_list` con las categorías de pensión (concepto) y las formas de pago.

La implementación reutiliza casi todo el backend existente: `POST /api/pension/records`, `GET /api/pension/records`, `GET /api/pension/records/{id}`, `PUT /api/pension/records/{id}`, `POST /api/pension/records/{id}/mark-paid` y `GET /api/pension/closing/{year}/{month}`. El único endpoint nuevo es `DELETE /api/pension/records/{id}`, necesario para cumplir la cobertura CRUD de la entidad (`DELIV-MCP-CRUD`), limitado a registros `pending` de meses abiertos. No hay migraciones: el esquema de `support_records` y `pension_categories` no cambia.

El resultado esperado es que un LLM pueda registrar la pensión de un hijo en un período y marcarla como pagada con fecha, forma de pago y referencia, previsualizando antes de escribir y recibiendo errores accionables cuando el mes está cerrado, el registro está duplicado, el hijo o la categoría no existen, o el registro ya estaba pagado. El impacto en el iHost es nulo: el cliente MCP sigue sin estado, sin cachés y sin dependencias nuevas; el backend solo suma un `DELETE` protegido por las mismas validaciones del servicio y centinelas de error para códigos estables.

---

## 2. Cumplimiento de reglas

Reglas aplicables según `docs/rules/00-index.md`. La spec **no toca frontend, ni i18n, ni rutas de UI**. Las reglas de UI/UX se declaran `N/A` con justificación.

| Regla | Cómo la cumple la spec | Criterio |
|---|---|---|
| `ARCH-STACK` | Solo Go stdlib y el SDK MCP ya usados; sin dependencias nuevas | `CA-ARCH-STACK` |
| `ARCH-FOLDERS` | Tools en `internal/mcp/tools/pension/`; cliente en `internal/mcp/api/`; backend en las carpetas existentes | `CA-ARCH-FOLDERS` |
| `ARCH-LAYERS` | MCP → API HTTP → handler → servicio → storage; **prohibido** SQL desde el MCP; el `DELETE` nuevo respeta storage → servicio → handler | `CA-ARCH-LAYERS` |
| `ARCH-MODULES` | `N/A`: no se crea un módulo nuevo; pensión sigue en `internal/{storage,services,api}` | — |
| `ARCH-MCP-TOOLS-MAP` | Las 6 tools se registran con `mcp.AddTool` y nombre literal, y se declaran en `docs/mcp/tools/impact.json` | `CA-ARCH-MCP-TOOLS-MAP` |
| `ARCH-GO` | `gofmt`, nombres en inglés en el código, errores explícitos con centinelas y `toolkit.ToolError` | `CA-ARCH-GO` |
| `ARCH-IHOST` | Sin procesos auxiliares ni escritura en disco desde el MCP; respuestas ≤ 1 MiB; ≤ 3 requests por llamada | `CA-ARCH-IHOST` |
| `ARCH-CONFIG` | `N/A`: no cambia `opencode.json` ni la carga de reglas | — |
| `UI-SELECT`, `UI-SELECT-ADD`, `UI-NUMBER-INPUT`, `UI-PHONE-INPUT`, `UI-INPUT-TOKENS`, `UI-DARKMODE`, `UI-TOGGLE`, `UI-LIST-PATTERN`, `UI-CREATE-MENU`, `UI-EDIT-LABEL`, `UI-TABS`, `UI-I18N`, `UI-STYLE`, `UI-GUARDRAIL` | `N/A`: la spec no toca frontend, formularios, componentes ni i18n | — |
| `UX-BACK`, `UX-MODAL`, `UX-MODAL-CONFIRM`, `UX-DETAIL-ACTIONS`, `UX-DETAIL-READONLY`, `UX-PREREQ`, `UX-EMPTY`, `UX-LOADING`, `UX-FEEDBACK`, `UX-FORMS` | `N/A`: no agrega pantallas, rutas, modales ni flujos de UI. El prerrequisito hijo/categoría se valida en backend y se resuelve con `pension_catalogs_list` (equivalente MCP de `UX-PREREQ`) | — |
| `DATA-SQLITE` | `N/A`: no se cambia la configuración de SQLite | — |
| `DATA-MIGRATIONS` | `N/A`: no hay migraciones; se reutiliza el esquema existente | `CA-DATA-MIGRATIONS` |
| `DATA-NO-DROP` | `N/A`: no se ejecuta nada contra `data/app.db` | — |
| `DATA-PRODCOPY` | `N/A`: el comportamiento no depende del contenido de producción; las pruebas usan SQLite temporal con fixtures `demo-*` | `CA-DATA-PRODCOPY` |
| `DATA-PROTECTED-SCHEMA` | `N/A`: no se toca `debts` / `debt_bills` | — |
| `DATA-PROD-WRITE` | `N/A`: ninguna prueba escribe en producción; QA usa DB temporal | `CA-DATA-PROD-WRITE` |
| `DATA-SSH` | `N/A`: no se accede al iHost | — |
| `SEC-NO-PII` | Ejemplos y tests con hijos, categorías y referencias `demo-*`; las tools no devuelven comprobantes ni rutas | `CA-SEC-NO-PII` |
| `SEC-SYNTHETIC` | Todos los ejemplos usan `Hijo Demo`, `Colegio Demo`, `demo-reference-001`, IDs ficticios | `CA-SEC-SYNTHETIC` |
| `SEC-COMMIT` | `git diff --cached` revisado antes del commit; sin DBs, PDFs ni exports | `CA-SEC-COMMIT` |
| `SEC-HOOKS` | Hooks instalados (`./scripts/install-hooks.sh`); sin `--no-verify` | `CA-SEC-HOOKS` |
| `SEC-INCIDENT` | Si una referencia de pago real se filtra en logs o capturas, se trata como incidente y se limpia | `CA-SEC-INCIDENT` |
| `SEC-LOGS` | La auditoría MCP registra tool/resultado/duración, no argumentos; la doc advierte que `payment_reference` puede ser bancaria y no debe loguearse | `CA-SEC-LOGS` |
| `SEC-PRODCOPY` | `N/A`: no se generan ni commitean copias de producción | — |
| `TEST-LOCAL` | `go build ./...` y `go test ./...` verdes antes de `pending_release` | `CA-TEST-LOCAL` |
| `TEST-MCP-CONTRACT` | `contracts.json` regenerado de forma intencional; `TestToolContracts` y `TestMCPBackendContract` verdes | `CA-TEST-MCP-CONTRACT` |
| `TEST-SERVER` | Antes de la prueba manual se ejecuta `./scripts/check-server.sh` en un puerto aislado (R-004) | `CA-TEST-SERVER` |
| `TEST-KILLALL` | Para detener procesos se usa `killall`, nunca `pkill`; en paralelo se detiene solo el PID propio | `CA-TEST-KILLALL` |
| `TEST-TESTUSER` | La prueba manual usa `./scripts/create-test-user.sh` con datos sintéticos | `CA-TEST-TESTUSER` |
| `TEST-USER-FLOW` | Antes de cerrar la spec se pide confirmación explícita al usuario (🤖) | `CA-TEST-USER-FLOW` |
| `TEST-CHECKLIST` | Checklist de `docs/rules/60-testing.md` completa antes de `pending_release` | `CA-TEST-CHECKLIST` |
| `DELIV-WORKTREE` | Trabajo en `../p40la-ihost-spec-179`, rama `feature/SPEC-179`; `check-worktree.sh` pasa | `CA-DELIV-WORKTREE` |
| `DELIV-PARALLEL` | El release publica solo `main`; las ramas ajenas no bloquean | `CA-DELIV-PARALLEL` |
| `DELIV-CONFIRM` | No hay merge a `main` ni push a ramas protegidas sin confirmación | `CA-DELIV-CONFIRM` |
| `DELIV-COMMIT` | Commits `SPEC-179: descripción corta` | `CA-DELIV-COMMIT` |
| `DELIV-RELEASE` | Merge, push, tracker, label y limpieza ocurren en el release, no en esta spec | `CA-DELIV-RELEASE` |
| `DELIV-HOOKS` | Hooks activos y sin `--no-verify` | `CA-DELIV-HOOKS` |
| `DELIV-MCP-DOCS` | `docs/mcp/` se actualiza en el mismo commit que el código MCP | `CA-DELIV-MCP-DOCS` |
| `DELIV-MCP-DOCS-SUBAGENT` | La redacción de `docs/mcp/` se delega a un subagente en paralelo | `CA-DELIV-MCP-DOCS-SUBAGENT` |
| `DELIV-MCP-IMPACT` | Sección `## Impacto en tools MCP` completa y `check-mcp-impact.sh --staged --gate` verde | `CA-DELIV-MCP-IMPACT` |
| `DELIV-MCP-IMPACT-SUBAGENT` | Análisis delegado a un subagente `explore`; veredicto en la sección 6.5 | `CA-DELIV-MCP-IMPACT-SUBAGENT` |
| `DELIV-MCP-CRUD` | `support_records` declarada como `kind: crud` con create/read/list/update/delete; `### Cobertura CRUD` presente | `CA-DELIV-MCP-CRUD` |
| `DELIV-LABELS` | Issue con `spec/draft` → `spec/pending-execution`; sin labels genéricos | `CA-DELIV-LABELS` |
| `DELIV-DOCKER` | Aplica al release del binario MCP: imagen multi-arch `amd64`, `arm/v7`, `arm64`; lo ejecuta el agente de release | `CA-DELIV-DOCKER` |
| `DELIV-DEPLOY` | `N/A`: no se despliega al iHost en esta spec; el deploy lo aprueba el usuario | `CA-DELIV-DEPLOY` |

> Las reglas no listadas no aplican porque la spec no toca su dominio.

---

## 3. Requerimientos

### 3.1 Requerimientos Funcionales (P0 - Obligatorios)

1. **REQ-001**: Exponer `pension_records_create`, que crea **un** registro de manutención (`support_records`) para un hijo, una categoría de pensión y un período, con monto y moneda.
2. **REQ-002**: Entrada de `pension_records_create`: `child_id` (integer > 0, obligatorio), `pension_category_id` (integer > 0, obligatorio), `period` (string `YYYY-MM`, opcional, default mes actual en `P40LA_TIMEZONE`), `amount` (number > 0, obligatorio), `currency` (string de 3 letras, opcional, default `NIO`, se normaliza a mayúsculas), `notes` (string, opcional, máximo 500 caracteres) y `dry_run` (boolean, opcional, default `true`).
3. **REQ-003**: `pension_records_create` con `dry_run=true` **no escribe**: consulta `GET /api/pension/closing/{year}/{month}` (si el mes está cerrado devuelve `month_closed`) y `GET /api/pension/records?year&month&child_id` (si ya existe un registro de esa categoría devuelve `duplicate_record`); si ambas validaciones pasan, devuelve una vista previa con `child_id`, `pension_category_id`, `period`, `amount`, `currency`, `notes` y `status: "pending"`.
4. **REQ-004**: `pension_records_create` con `dry_run=false` exige la compuerta de escritura (`P40LA_MCP_ALLOW_WRITES=true`; en HTTP además `P40LA_MCP_REMOTE_WRITES=true`), repite las validaciones de REQ-003 y llama `POST /api/pension/records` con `child_id`, `pension_category_id`, `year`, `month`, `amount`, `currency`, `notes` y header `X-P40LA-Source: mcp`.
5. **REQ-005**: Cuando el duplicado se detecta en la lectura previa, el error `duplicate_record` incluye en el `hint` el `id` del registro existente y la tool a usar (`pension_records_pay` o `pension_records_update`). Si el `POST` devuelve `409 duplicate_record` por una carrera, la tool devuelve el mismo código sin inventar un `id`.
6. **REQ-006**: Exponer `pension_records_list`, que lista los registros de un período con filtros `period` (`YYYY-MM`, opcional, default mes actual), `child_id` (opcional) y `status` (`pending` | `paid` | `rejected`, opcional; vacío = todos). Devuelve `period`, `year`, `month`, `count` y `records`.
7. **REQ-007**: Exponer `pension_records_get`, que devuelve un registro por `record_id` con sus relaciones resueltas (`child_name`, `category_name`) y `has_proof` (booleano), **sin** nombre ni ruta del comprobante.
8. **REQ-008**: Exponer `pension_records_update`, que edita `amount`, `pension_category_id` y `notes` de un registro **pending** con **merge parcial**: los campos ausentes conservan su valor actual, y se envía `PUT /api/pension/records/{id}` con los tres campos resueltos. Requiere al menos un campo editable; `dry_run` default `true`.
9. **REQ-009**: `pension_records_update` consulta `GET /api/pension/records/{id}` antes de escribir. Si el registro no existe devuelve `not_found`; si está `paid` o `rejected` devuelve `invalid_status` con hint a la web; si el cambio de categoría choca con el `UNIQUE (child_id, pension_category_id, year, month)` devuelve `duplicate_record`.
10. **REQ-010**: Exponer `pension_records_delete`, que elimina **un** registro identificado por `record_id`. Solo se permite borrar registros `pending` de meses abiertos; `paid` y `rejected` devuelven `invalid_status`. `dry_run` default `true`. Requiere el endpoint nuevo `DELETE /api/pension/records/{id}`.
11. **REQ-011**: Exponer `pension_records_pay`, que marca como pagado **un** registro **pending** identificado por `record_id`. Entrada: `record_id` (integer > 0, obligatorio), `paid_at` (string `YYYY-MM-DD`, opcional, default hoy en `P40LA_TIMEZONE`; no puede ser futuro), `payment_method` (opcional, enum `bank_transfer` | `cash` | `check` | `mobile` | `other`), `payment_reference` (opcional, trim, máximo 255), `evidence_notes` (opcional, máximo 1000), `original_amount` (number > 0, opcional), `original_currency` (string de 3 letras, opcional, obligatoria si hay `original_amount`), `exchange_rate` (number > 0, opcional) y `dry_run` (boolean, opcional, default `true`).
12. **REQ-012**: `pension_records_pay` con `dry_run=false` llama `POST /api/pension/records/{id}/mark-paid` con `paid_at`, `payment_method`, `payment_reference`, `evidence_notes`, `original_amount`, `original_currency`, `exchange_rate` y header `X-P40LA-Source: mcp`.
13. **REQ-013**: Si el registro **ya está pagado**, `pension_records_pay` devuelve un resultado **no-error** con `status: "already_paid"`, `paid: false`, la fecha de pago y la referencia existentes, sin volver a escribir. Si está `rejected`, devuelve `invalid_status`.
14. **REQ-014**: El **catálogo de tipos de pago** se completa en `pension_catalogs_list`: sigue devolviendo `pension_categories` (concepto/tipo de gasto) con `description` incluida y suma `payment_methods`, una lista estática de las cinco formas de pago con `value` y `label` en español. La descripción de la tool nombra ambos conceptos.
15. **REQ-015**: Las seis tools se registran en `docs/mcp/tools/impact.json`, se actualiza `docs/mcp/tools/contracts.json`, `docs/mcp/tools/crud-coverage.json` y la documentación de `docs/mcp/` en el mismo commit.
16. **REQ-016**: El backend agrega el endpoint `DELETE /api/pension/records/{id}` con la cadena storage → servicio → handler, validando existencia, mes abierto y estado `pending`, y borrando el comprobante en disco best-effort si existiera.
17. **REQ-017**: El servicio de pensión expone errores centinela estables para que el handler y el MCP mapeen códigos accionables: `ErrMonthClosed` (existente), `ErrSupportRecordNotFound`, `ErrSupportRecordExists`, `ErrSupportRecordNotPending`, `ErrChildNotFound`, `ErrCategoryNotFound`.
18. **REQ-018**: Cubrir con tests unitarios las seis tools: `dry_run` por defecto, ejecución, compuerta apagada, período inválido, monto/IDs inválidos, moneda inválida, mes cerrado, duplicado, hijo/categoría inexistente, registro inexistente, estado no editable/pagable, fecha futura, forma de pago inválida, referencia larga, `already_paid` y borrado de un registro pagado.
19. **REQ-019**: Cubrir la cadena real API key → router → handler → servicio → storage → JSON para `pension_records_create`, `pension_records_list`, `pension_records_get`, `pension_records_update`, `pension_records_delete` y `pension_records_pay` en `TestMCPBackendContract`, con datos sintéticos.

### 3.2 Requerimientos Funcionales (P1 - Importantes)

1. **REQ-020**: Cada resultado de escritura incluye un campo `message` en español listo para mostrar al usuario (por ejemplo, «Registro de Colegio Demo para Hijo Demo de 2026-12 creado por 150.00 NIO»).
2. **REQ-021**: Las vistas previas de `pension_records_update`, `pension_records_delete` y `pension_records_pay` muestran el estado actual y los valores que cambiarían, para que el agente confirme con el usuario antes de escribir.
3. **REQ-022**: `SupportRecordService.Update` valida que el cambio de categoría no duplique `(child_id, pension_category_id, year, month)` excluyendo el propio registro (`ExistsExcept`) y devuelve `ErrSupportRecordExists`; nunca se persiste el error crudo de SQLite como `invalid_request`.
4. **REQ-023**: Documentar en la descripción de las tools el flujo recomendado: `pension_catalogs_list` → `pension_records_create`/`pension_records_pay`/`pension_records_update` con `dry_run=true` → confirmación humana → `dry_run=false`.
5. **REQ-024**: `pension_records_pay` documenta que el backend envía una notificación de email/Telegram (`SendRecordPaid`) como efecto lateral best-effort, que la tool no la espera ni confirma su entrega, y que no sube comprobantes.
6. **REQ-025**: `pension_records_list` documenta su diferencia con `pension_month_summary`: la primera es el listado CRUD filtrable por estado, la segunda el resumen agregado del mes con salarios, cierre y totales.

### 3.3 Requerimientos Funcionales (P2 - Deseables)

1. **REQ-026**: `pension_records_list` incluye totales por moneda del conjunto filtrado (`totals`) reutilizando `toolkit.TotalsByCurrency`.

### 3.4 Requerimientos No Funcionales

- **Rendimiento**: cada llamada resuelve en ≤ 3 requests HTTP y devuelve ≤ 1 MiB. `pension_records_list` es 1 request; `pension_records_create` es 2–3 (cierre + duplicado + POST); `update`/`delete`/`pay` son 1–2.
- **Memoria**: el cliente MCP sigue sin estado, sin cachés ni índices en memoria.
- **Seguridad**: una entidad por llamada; `dry_run` por defecto en todas las escrituras; compuerta de escritura; sin transporte de archivos; `delete` solo aplica a registros `pending` de meses abiertos; `pay` y `update` solo a `pending`.
- **Privacidad**: no se devuelven comprobantes, rutas ni nombres de archivo; `payment_reference` puede ser bancaria y no se loguea.
- **Disponibilidad**: si el backend no responde, las tools devuelven `upstream_error` sin efectos.
- **iHost**: sin dependencias nuevas en `go.mod`; sin escritura en disco desde el MCP (el borrado del comprobante lo hace el backend).

### 3.5 Fuera de alcance

Se declara explícitamente para que el Developer no lo implemente:

1. **UI**: no se toca ninguna página, componente, ruta ni clave i18n. La web ya cubre todo el flujo.
2. **Comprobantes por MCP**: no se sube, descarga ni borra el comprobante (`upload-proof` / `proof`); el agente no transporta archivos.
3. **Otras transiciones de estado**: `mark-pending` y `mark-rejected` no se exponen. Deshacer un pago o rechazar un registro sigue siendo una acción de la web; `pension_records_pay` solo lleva de `pending` a `paid`.
4. **Cierre y reapertura de mes**: no se exponen tools para cerrar o reabrir un mes; el cierre es una decisión explícita del usuario en la web. `pension_records_create` sí lo **consulta** para fallar temprano.
5. **CRUD de categorías de pensión**: no se crean tools de alta/edición/borrado de `pension_categories`; el catálogo se lista con `pension_catalogs_list` y se gestiona en la web.
6. **Generación automática del mes**: no se expone `pension_generate` ni el registro de pagos de salario (`salary_payments`).
7. **Pagos parciales o múltiples**: un pago cubre el monto completo del registro; no se acepta `amount` en `pension_records_pay`.
8. **Rediseño a modelo obligación + pagos**: la investigación de dominio recomienda separar la obligación del período del ledger de pagos para soportar pagos parciales, recargos y retroactivos. Es un cambio de esquema, de UI y de historial; se documenta como deuda futura, no se implementa aquí.

---

## 4. Investigación y Decisiones Técnicas

### 4.1 Contexto investigado

Se relevó el módulo de pensión completo (modelo, storage, servicio, handlers y UI) y el patrón canónico de tools MCP de escritura del repo.

| Fuente | Qué se extrajo |
|---|---|
| `migrations/0020_create_support_records.up.sql` | Tabla `support_records`: `child_id`, `pension_category_id`, `year`, `month`, `amount`, `currency`, `status` (sin CHECK), `paid_at`, `payment_method`, `payment_reference`, `evidence_notes`, `notes`, `proof_file_name`, `original_amount`, `original_currency`, `exchange_rate`; `UNIQUE (child_id, pension_category_id, year, month)`; ninguna migración posterior la altera |
| `migrations/0019_create_pension_categories.up.sql` + `0041_create_pension_import.up.sql` | Catálogo `pension_categories` con `name`, `description`, `auto_generate`, `share_percent` (50/100 con triggers) y `currency` |
| `internal/models/support_record.go`, `pension_category.go` | DTOs con JSON tags canónicos (`child_name`, `category_name`, `paid_at`, `original_*`) |
| `internal/services/support_record.go` | `Create` valida período (2000–2100, mes 1–12), mes abierto, hijo, categoría, monto > 0 y duplicado; `Update` valida mes abierto, categoría y monto, **sin** chequeo de duplicado al cambiar categoría; `MarkPaid` valida mes abierto, normaliza la conversión y **no** valida el estado actual (re-pagar sobrescribe); solo `ErrMonthClosed` es centinela |
| `internal/storage/support_record.go` | `ListByFilters`, `GetByID`, `Create`, `Exists`, `Update`, `MarkPaid`, `MarkPending`, `MarkRejected`, `GetYearMonth`; **no existe `Delete`**; `Update` reemplaza `notes` por el valor recibido |
| `internal/api/support_record_handlers.go` | Contratos exactos de create/update/mark-paid; `parseDateTime` acepta RFC3339, `2006-01-02T15:04`, `2006-01-02 15:04` y `2006-01-02`; sólo `month_closed` tiene código propio; `MarkPaid` lanza `go h.notification.SendRecordPaid(...)` |
| `internal/api/routes.go:277-317` | Endpoints de hijos, categorías, registros, comprobantes y cierre con `authMiddleware`; no hay `DELETE /api/pension/records/{id}` |
| `frontend/src/pages/RegistrosPage.tsx` | Alta manual: hijo, categoría, monto y moneda (default `NIO`); pago: fecha, forma de pago, referencia, notas y conversión opcional; **editar y pagar solo aparecen en `pending`**, y `paid`/`rejected` solo ofrecen «marcar pendiente»; `PAYMENT_METHODS = ['bank_transfer','cash','check','mobile','other']` |
| `internal/mcp/tools/pension/pension.go` | Toolset de solo lectura: `pension_month_summary` (3 GET) y `pension_catalogs_list` (5 GET con hijos, categorías, salarios, configs y monedas; **no** formas de pago) |
| `internal/mcp/tools/bills/pay.go`, `debts/pay.go` | Patrón de escritura: `writeMode` con `cfg.WritesEnabled()`, `dry_run` `*bool` default `true`, validación de `paid_at` `YYYY-MM-DD` no futuro, `already_paid` como resultado no-error |
| `internal/mcp/tools/budget/delete.go`, `entities/services.go` | Borrado con `dry_run` y `destructiveHint`; no siempre se exige `confirm` |
| `internal/mcp/api/client.go`, `debts.go`, `autos.go` | Interfaz por dominio que embebe `ReadAPI`, embebida en `FullAPI`; `doJSON` con `sourceHeaders()` (`X-P40LA-Source: mcp`) |
| `internal/mcp/tools/toolkitest/fake.go` | `Fake` implementa `api.DebtBillsAPI`; se extiende con los métodos nuevos sin romper las tools de lectura |
| `internal/api/mcp_backend_contract_test.go` | Cadena real con SQLite temporal, `Handler` armado a mano y `BuildRouter`; hoy no cablea handlers de pensión |
| `docs/mcp/tools/pension.md`, `tools/README.md`, `README.md`, `tools/impact.md` | Catálogo vigente: **85 tools** (37 lectura + 48 escritura); pensión documentada como solo lectura |
| `docs/mcp/tools/impact.json` | Esquema por tool: `name`, `docs`, `entrypoints`, `dependencies`, `endpoints`, `tests`; `shared.affects_all` incluye `internal/mcp/api/`, `internal/mcp/tools/all/`, `internal/api/routes.go` y `internal/api/handlers.go` |
| `docs/mcp/tools/crud-coverage.json` + `scripts/mcp-crud/main.go` | `kind: crud` exige create, update, delete y read o list con anotaciones correctas; `migrations` debe existir en disco |
| Investigación de dominio (OCSE/ACF, OFX, Stripe, Ley 870 de Nicaragua, Ley 42 de Panamá) | Campos estándar de un registro de manutención: período, monto, moneda, concepto, forma de pago, referencia, estado y fecha; los pagos parciales, recargos y retroactivos requieren un ledger separado |
| Especificación MCP 2025-06-18 y OWASP LLM06 | `ToolAnnotations` son hints; mínimo privilegio y confirmación humana para acciones sensibles |
| Precedentes del repo | SPEC-177 (`debt_bills_pay`: `dry_run`, compuerta, `already_paid` no-error), SPEC-176 (`budget_transactions_get/update/delete`), SPEC-167 (cobertura CRUD y `crud-coverage.json`) |

### 4.2 Opciones evaluadas

| Opción | Pros | Contras | Decisión |
|---|---|---|---|
| A. Seis tools sobre `support_records` (create/list/get/update/delete/pay) + `DELETE` nuevo en backend | Cobertura CRUD completa (`DELIV-MCP-CRUD`), reutiliza casi todo el backend, `dry_run` real por tool | Un endpoint nuevo y más superficie de tests | ✅ Seleccionada |
| B. Solo create + pay (lo mínimo pedido) y declarar `support_records` como `kind: support` | Menos trabajo y menos riesgo | Deja un CRUD solo en UI/HTTP; incumple `DELIV-MCP-CRUD` y obliga a torcer el manifiesto | ❌ Rechazada |
| C. Una única tool `pension_records_status` con `status` destino (`paid`/`pending`/`rejected`) | Una tool para todo el ciclo | Mezcla acciones con distinto riesgo, permite deshacer pagos sin querer y contradice el foco del pedido («cambiarle el estado a pagado») | ❌ Rechazada |
| D. Agregar solo `payment_methods` a `pension_catalogs_list` y documentar el enum sin la tool de pago | Menos contrato | El agente no puede crear ni pagar, que es el pedido central | ❌ Rechazada |
| E. Crear `pension_categories_list` dedicada | Catálogo en 1 request | Duplica lo que `pension_catalogs_list` ya devuelve y agrega una tool que el usuario no pidió | ❌ Rechazada |
| F. Exponer CRUD de `pension_categories` | Catálogo gestionable por MCP | El usuario pidió **listar** el catálogo, no administrarlo; agranda el radio de daño | ❌ Rechazada |
| G. Subir comprobante desde el MCP | Paridad con la UI | Transporte de archivos por MCP, límites, PII y superficie nueva; el usuario no lo pidió | ❌ Rechazada |
| H. Migrar a `pension_obligation` + `pension_payment` (ledger) | Soporta pagos parciales, recargos y retroactivos | Cambia esquema, historia, UI y reportes; no fue pedido | ❌ Rechazada (deuda futura documentada) |

### 4.3 Decisiones arquitectónicas (ADRs)

**ADR-001: Una tool por operación y una entidad por llamada**
- **Contexto**: el usuario pidió crear registros y pasarlos a pagado. Un LLM puede confundir un alta con un pago o pagar el registro equivocado.
- **Decisión**: seis tools con responsabilidad única. `pension_records_pay` recibe `record_id` obligatorio y no acepta monto.
- **Consecuencias**: el agente debe leer/listar antes de escribir, pero el radio de daño es mínimo y cada error es detectable.

**ADR-002: `dry_run=true` por defecto en las cuatro escrituras**
- **Contexto**: son datos financieros de menores; un error de monto o de período es costoso. Es el patrón de facturas, deudas, presupuesto y reparaciones.
- **Decisión**: `pension_records_create`, `update`, `delete` y `pay` declaran `dry_run` y no escriben sin `dry_run=false` y compuerta habilitada.
- **Consecuencias**: dos llamadas en el flujo normal; a cambio, el usuario confirma sobre datos concretos.

**ADR-003: `already_paid` es un resultado, no un error**
- **Contexto**: el backend **sobrescribe** un registro pagado sin devolver error (no hay `already_paid` en `mark-paid`), así que un segundo pago perdería la fecha original.
- **Decisión**: la tool lee el registro antes de escribir; si `status=paid`, devuelve `status: "already_paid"`, `paid: false` y los datos de pago existentes, sin llamar al `POST`. Si por una carrera el `POST` reescribe, el resultado sigue siendo el registro pagado.
- **Consecuencias**: repetir el pago es idempotente y no altera la fecha original.

**ADR-004: `DELETE` limitado a registros `pending`**
- **Contexto**: `DELIV-MCP-CRUD` exige eliminar la entidad, pero borrar un pago conciliado rompería el historial mensual. La web no ofrece borrado, así que no hay precedente de UI que copiar.
- **Decisión**: `pension_records_delete` solo borra `pending`; `paid` y `rejected` devuelven `invalid_status` con hint a la web. Requiere mes abierto. Es un hard delete (no hay soft delete en el esquema) y borra el comprobante en disco best-effort.
- **Consecuencias**: cubre el error de alta sin habilitar el borrado de pagos.

**ADR-005: El catálogo suma una lista estática de formas de pago**
- **Contexto**: `payment_method` es texto libre en la base y el catálogo de valores sólo existe en el frontend (`RegistrosPage.tsx`); un agente no puede adivinarlo y la validación del backend no existe.
- **Decisión**: `pension_catalogs_list` agrega `payment_methods` con las cinco formas (`value` + `label` en español) y `description` en las categorías. No hay tabla, endpoint ni migración; la lista vive en la tool, igual que el enum del frontend.
- **Consecuencias**: el agente descubre los valores válidos en la misma llamada que los hijos y las categorías. Si la UI agrega una forma de pago, hay que actualizar la lista de la tool (se documenta como acoplamiento conocido).

**ADR-006: Errores centinela en el servicio para códigos estables**
- **Contexto**: hoy el servicio devuelve `fmt.Errorf` con texto y el handler responde `400 invalid_request` para todo; el MCP no puede distinguir «hijo inexistente» de «duplicado» sin parsear mensajes.
- **Decisión**: agregar centinelas y mapearlos en un helper del handler (`duplicate_record`, `invalid_child`, `invalid_category`, `not_found`, `invalid_status`, `month_closed`).
- **Consecuencias**: códigos estables para el LLM y mejores mensajes; pequeño cambio en handlers existentes, cubierto por tests.

**ADR-007: Anotaciones conservadoras**
- **Contexto**: las anotaciones MCP son hints para el cliente.
- **Decisión**: `readOnlyHint=true` solo en `list`/`get`; `delete` con `destructiveHint=true`, `idempotentHint=true`; `pay` con `destructiveHint=true`, `idempotentHint=true` (coherente con `debt_bills_pay`); `update` con `destructiveHint=true`, `idempotentHint=true` (reenviar el mismo merge no cambia nada); `create` con `destructiveHint=false`, `idempotentHint=false`; `openWorldHint=false` en todas.
- **Consecuencias**: los clientes muestran advertencias más estrictas; preferible a subestimar el impacto.

**ADR-008: La vista previa del alta consulta cierre y duplicado**
- **Contexto**: el alta no tiene un registro que leer; los errores más probables son un mes cerrado o un registro ya existente para ese hijo, categoría y período.
- **Decisión**: tanto en `dry_run` como en la ejecución, la tool consulta `GET /api/pension/closing/{year}/{month}` y `GET /api/pension/records?year&month&child_id`, y falla antes de escribir con `month_closed` o `duplicate_record` (con el `id` existente en el `hint`).
- **Consecuencias**: 2–3 requests por alta, que evitan un intento fallido y le dan al agente el registro existente para pagar o editar.

**ADR-009: Semántica alineada con la UI**
- **Contexto**: la web solo permite editar y pagar registros `pending`; para corregir un `paid`/`rejected` primero se vuelve a pendiente.
- **Decisión**: `update` y `pay` solo operan sobre `pending`; `paid` en `pay` devuelve `already_paid` (no-op) y en `update` devuelve `invalid_status`. `rejected` devuelve `invalid_status` en ambas.
- **Consecuencias**: el MCP no ofrece caminos que la UI no tenga; deshacer un pago sigue siendo una acción humana en la web.

### 4.4 Supuestos

1. **Supuesto (validado en el análisis)**: «tipos de pagos» abarca el **concepto** (categorías de pensión) y la **forma de pago**. Ambos quedan en `pension_catalogs_list`.
2. **Supuesto**: la moneda por defecto de un registro nuevo es `NIO`, igual que la UI.
3. **Supuesto**: un registro `rejected` no se paga ni se edita por MCP; se reactiva en la web.
4. **Supuesto**: el borrado de registros `paid` no se habilita por MCP.
5. **Limitación conocida (no se corrige aquí)**: el alta no compara la `currency` del registro con `pension_categories.currency` (la UI tampoco lo hace; el importador sí). Se documenta y el agente puede leer la moneda de la categoría en `pension_catalogs_list`.

Si alguno de estos supuestos cambia, se actualiza esta spec antes de implementar.

---

## 5. Diseño Técnico

### 5.1 Diagrama de arquitectura

```
[Agente / LLM]
      |
      | tools/call pension_records_* / pension_catalogs_list
      v
[internal/mcp/tools/pension/records.go]
      |  GET  /api/pension/closing/{year}/{month}      (create, pre-validación)
      |  GET  /api/pension/records?year&month&child_id  (create: duplicado; list)
      |  GET  /api/pension/records/{id}                (get/update/delete/pay)
      |  POST /api/pension/records                     (create)
      |  PUT  /api/pension/records/{id}                (update)
      |  DELETE /api/pension/records/{id}              (delete, NUEVO)
      |  POST /api/pension/records/{id}/mark-paid      (pay)
      v
[internal/mcp/api (cliente HTTP, Bearer API key, X-P40LA-Source: mcp)]
      |
      v
[internal/api] → [internal/services] → [internal/storage] → SQLite
```

### 5.2 Componentes

#### 5.2.1 Toolset de pensión (ampliación)
- **Responsabilidad**: sumar las seis tools de registros al toolset existente, ampliar `pension_catalogs_list` y conservar `pension_month_summary`.
- **Ubicación**: `internal/mcp/tools/pension/records.go` (tools nuevas) y `internal/mcp/tools/pension/pension.go` (Toolset, registro, `payment_methods`, `categoryKeys`).
- **Interfaz**: `Toolset` pasa a guardar `api.PensionAPI`, `cfg config.Config` y `now func() time.Time`; `New`/`Register` cambian la firma de `api.ReadAPI` a `api.PensionAPI`. Si `cfg.Location` es `nil`, se usa `time.Local` (tests con `config.Config{}`). `Register` monta las ocho tools.
- **Dependencias**: `api.PensionAPI`, `config.WritesEnabled`, `toolkit`, `toolkit.ProjectAll`.

#### 5.2.2 Cliente `PensionAPI`
- **Responsabilidad**: transportar los contratos de registros de pensión con header `X-P40LA-Source: mcp` en las escrituras.
- **Ubicación**: `internal/mcp/api/pension.go` (nuevo) y `internal/mcp/api/autos.go` (`FullAPI` embebe `PensionAPI`).
- **Interfaz**:

```go
type PensionAPI interface {
    ReadAPI
    CreateSupportRecord(ctx context.Context, req SupportRecordCreateRequest) (*SupportRecord, error)
    UpdateSupportRecord(ctx context.Context, id int64, req SupportRecordUpdateRequest) (*SupportRecord, error)
    DeleteSupportRecord(ctx context.Context, id int64) error
    PaySupportRecord(ctx context.Context, id int64, req SupportRecordPayRequest) (*SupportRecord, error)
}

type SupportRecordCreateRequest struct {
    ChildID           int64   `json:"child_id"`
    PensionCategoryID int64   `json:"pension_category_id"`
    Year              int     `json:"year"`
    Month             int     `json:"month"`
    Amount            float64 `json:"amount"`
    Currency          string  `json:"currency"`
    Notes             string  `json:"notes,omitempty"`
}

type SupportRecordUpdateRequest struct {
    Amount            float64 `json:"amount"`
    PensionCategoryID int64   `json:"pension_category_id"`
    Notes             *string `json:"notes"`
}

type SupportRecordPayRequest struct {
    PaidAt           string   `json:"paid_at,omitempty"`
    PaymentMethod    string   `json:"payment_method,omitempty"`
    PaymentReference string   `json:"payment_reference,omitempty"`
    EvidenceNotes    string   `json:"evidence_notes,omitempty"`
    OriginalAmount   *float64 `json:"original_amount,omitempty"`
    OriginalCurrency string   `json:"original_currency,omitempty"`
    ExchangeRate     *float64 `json:"exchange_rate,omitempty"`
}

type SupportRecord struct {
    ID                int64      `json:"id"`
    ChildID           int64      `json:"child_id"`
    ChildName         string     `json:"child_name,omitempty"`
    PensionCategoryID int64      `json:"pension_category_id"`
    CategoryName      string     `json:"category_name,omitempty"`
    Year              int        `json:"year"`
    Month             int        `json:"month"`
    Amount            float64    `json:"amount"`
    Currency          string     `json:"currency"`
    Status            string     `json:"status"`
    PaidAt            *time.Time `json:"paid_at,omitempty"`
    PaymentMethod     *string    `json:"payment_method,omitempty"`
    PaymentReference  *string    `json:"payment_reference,omitempty"`
    EvidenceNotes     *string    `json:"evidence_notes,omitempty"`
    Notes             *string    `json:"notes,omitempty"`
    ProofFileName     *string    `json:"proof_file_name,omitempty"`
    OriginalAmount    *float64   `json:"original_amount,omitempty"`
    OriginalCurrency  *string    `json:"original_currency,omitempty"`
    ExchangeRate      *float64   `json:"exchange_rate,omitempty"`
}
```

- **Métodos**: `CreateSupportRecord` → `POST /api/pension/records`; `UpdateSupportRecord` → `PUT /api/pension/records/{id}`; `DeleteSupportRecord` → `DELETE /api/pension/records/{id}`; `PaySupportRecord` → `POST /api/pension/records/{id}/mark-paid`. Todos con `sourceHeaders()`.
- **Integración**: `FullAPI` en `internal/mcp/api/autos.go` embebe `PensionAPI`; `pension.Register(server, client, cfg)` en `internal/mcp/tools/all/register.go` no cambia su llamada porque `*api.Client` implementa `FullAPI`. **No** se agregan métodos a `api.API`.

#### 5.2.3 Toolset de escritura: helpers internos
- **Responsabilidad**: centralizar validaciones y la compuerta.
- **Ubicación**: `internal/mcp/tools/pension/records.go`.
- **Interfaz**:
  - `writeMode(requested *bool) (dryRun bool, fail ...)`: idéntico al de `internal/mcp/tools/bills/tools.go:65` y `autos/tools.go:184`, con hint distinto para HTTP.
  - `periodOf(raw *string) (year, month int, fail ...)`: usa `toolkit.Period`, aplica el rango del servicio (2000–2100) y devuelve `invalid_period` (no `invalid_request`) fuera de rango; default `toolkit.CurrentPeriod(cfg.Location)`.
  - `paidDate(raw *string) (string, fail ...)`: `YYYY-MM-DD`, no futuro, default hoy en `cfg.Location` (patrón `bills/pay.go:91-101`). No hay helper compartido; se replica.
  - `view(record api.SupportRecord) recordView`: proyecta el DTO y calcula `has_proof` (`ProofFileName != nil && *ProofFileName != ""`).

#### 5.2.4 Catálogo ampliado
- **Ubicación**: `internal/mcp/tools/pension/pension.go`.
- **Cambios**:
  - `categoryKeys` suma `"description"`.
  - `catalogsOutput` suma `PaymentMethods []paymentMethod` con `value`/`label`; la lista se define como variable de paquete:
    ```go
    var paymentMethods = []paymentMethod{
        {Value: "bank_transfer", Label: "Transferencia bancaria"},
        {Value: "cash", Label: "Efectivo"},
        {Value: "check", Label: "Cheque"},
        {Value: "mobile", Label: "Pago móvil"},
        {Value: "other", Label: "Otro"},
    }
    ```
  - La descripción de la tool nombra «categorías (tipos de pago)» y «formas de pago».
- **Consecuencias**: cambia el `output_schema` del golden; es un cambio intencional declarado en la sección 6.2.

#### 5.2.5 Backend: `DELETE /api/pension/records/{id}`
- **Responsabilidad**: borrar un registro `pending` de un mes abierto.
- **Ubicación**: `internal/storage/support_record.go` (`Delete`), `internal/services/support_record.go` (`Delete`), `internal/api/support_record_handlers.go` (`DeleteRecord`), `internal/api/routes.go`.
- **Interfaz**: `DELETE /api/pension/records/{id}` autenticado. `200 {"message":"Registro eliminado"}`; `404 not_found`; `409 invalid_status`; `409 month_closed`; `400 invalid_id`.
- **Detalle**: el servicio lee el registro por ID, valida `checkNotClosed`, exige `status == "pending"`, borra el comprobante en disco best-effort (`{proofDir}/{year}/{MM}/{id}.{ext}`) y llama `storage.Delete`. `storage.Delete` ejecuta `DELETE FROM support_records WHERE id = ?`. No borra hijos, categorías ni pagos de salario.

#### 5.2.6 Errores centinela del servicio
- **Ubicación**: `internal/services/support_record.go`.
- **Interfaz**:

```go
var (
    ErrSupportRecordNotFound   = errors.New("registro de pensión no encontrado")
    ErrSupportRecordExists     = errors.New("ya existe un registro para este hijo, categoría y mes")
    ErrSupportRecordNotPending = errors.New("solo se pueden borrar registros pendientes")
    ErrChildNotFound           = errors.New("el hijo no existe")
    ErrCategoryNotFound        = errors.New("la categoría no existe")
)
```
- Se envuelven con `fmt.Errorf("%w: detalle", ...)` para no perder el texto actual.
- `Create` devuelve `ErrSupportRecordExists` y `ErrChildNotFound`/`ErrCategoryNotFound`; `Update` devuelve `ErrSupportRecordNotFound`, `ErrSupportRecordExists` (mediante `ExistsExcept`) y `ErrCategoryNotFound`; `Delete` devuelve `ErrSupportRecordNotFound` y `ErrSupportRecordNotPending`.
- `internal/api/support_record_handlers.go` agrega un helper `respondSupportRecordError(w, err)` que mapea con `errors.Is`:

| Condición | HTTP | Código |
|---|---|---|
| `ErrMonthClosed` | 409 | `month_closed` |
| `ErrSupportRecordExists` | 409 | `duplicate_record` |
| `ErrSupportRecordNotPending` | 409 | `invalid_status` |
| `ErrSupportRecordNotFound` | 404 | `not_found` |
| `ErrChildNotFound` | 400 | `invalid_child` |
| `ErrCategoryNotFound` | 400 | `invalid_category` |
| otro | 400 | `invalid_request` |

- `CreateRecord`, `UpdateRecord`, `MarkPaid`, `MarkPending`, `MarkRejected` y el `DeleteRecord` nuevo usan el helper (los códigos de error de create/update/mark-* mejoran sin cambiar el status de éxito).

#### 5.2.7 Validación de duplicado en `Update`
- **Ubicación**: `internal/services/support_record.go` + `internal/storage/support_record.go`.
- **Cambio**: `Update` carga el registro completo (`GetByID`) para conocer `child_id`, `year` y `month`; si la categoría cambió, llama `ExistsExcept(ctx, childID, categoryID, year, month, id)` y, si existe otro registro, devuelve `ErrSupportRecordExists`.
- **Storage**: `ExistsExcept(ctx context.Context, childID, categoryID int64, year, month int, excludeID int64) (bool, error)` con `AND id != ?`. `Exists` se conserva para `Create` y la generación.

#### 5.2.8 Guard de notificación
- **Responsabilidad**: permitir cablear el handler en tests sin servicio de notificaciones.
- **Decisión**: en `MarkPaid` y `MarkRejected`, ejecutar la notificación solo si `h.notification != nil`.
- **Consecuencias**: sin cambio de comportamiento en producción (`cmd/server/main.go` siempre inyecta una instancia real) y tests de contrato más simples.

### 5.3 Modelo de datos

**Sin migraciones.** Se reutiliza `support_records` (`migrations/0020_create_support_records.up.sql`) y `pension_categories` (`0019` + `0041`).

| Campo | Uso en las tools |
|---|---|
| `id` | `record_id` en get/update/delete/pay |
| `child_id`, `child_name` | `pension_records_create.child_id`; se devuelve el nombre al leer |
| `pension_category_id`, `category_name` | `pension_records_create.pension_category_id`; merge en `update`; catálogo en `pension_catalogs_list` |
| `year`, `month` | Derivados de `period` (`YYYY-MM`) |
| `amount`, `currency` | Alta y edición |
| `status` | `pending` → `paid` (pay); solo `pending` es editable y borrable |
| `paid_at`, `payment_method`, `payment_reference`, `evidence_notes` | Se escriben en el pago |
| `notes` | Alta, edición y motivo de rechazo (web) |
| `original_amount`, `original_currency`, `exchange_rate` | Conversión opcional del pago |
| `proof_file_name` | **No** se expone; solo `has_proof` |

Restricciones que las tools respetan y no duplican: `UNIQUE (child_id, pension_category_id, year, month)`, `amount > 0` (servicio), `month` 1–12 y `year` 2000–2100 (servicio), moneda normalizada por el servicio (3 letras o `NIO`).

`pension_categories` no se modifica: solo se lee vía `GET /api/pension-categories` desde `pension_catalogs_list`.

#### Deuda técnica conocida (no se corrige en esta spec)

1. `support_records.status` no tiene `CHECK`; los estados válidos se sostienen en el servicio y en la UI.
2. `MarkRejected` (web) sobrescribe `notes` y no limpia los campos de pago si el registro venía pagado.
3. `MarkPending` (web) limpia `proof_file_name` pero deja el archivo en disco.
4. `pension_generate` no valida mes cerrado.
5. La moneda del registro no se compara con la de la categoría (el importador sí lo hace).
6. Las notificaciones de `mark-paid` no se pueden desactivar desde la tool; dependen de las alertas del sistema.

### 5.4 APIs / Contratos

#### Tool: `pension_records_create`

**Input**:
```json
{
  "child_id": 1,
  "pension_category_id": 2,
  "period": "2026-12",
  "amount": 150.00,
  "currency": "NIO",
  "notes": "Cuota de diciembre",
  "dry_run": true
}
```

| Campo | Tipo | Obligatorio | Default | Regla |
|---|---|---|---|---|
| `child_id` | integer | sí | — | > 0 |
| `pension_category_id` | integer | sí | — | > 0 |
| `period` | string | no | mes actual | `YYYY-MM`, año 2000–2100 |
| `amount` | number | sí | — | > 0 |
| `currency` | string | no | `NIO` | 3 letras ASCII; se normaliza a mayúsculas |
| `notes` | string | no | `""` | trim; máximo 500 caracteres |
| `dry_run` | boolean | no | `true` | `false` exige compuerta |

**Resultado (vista previa)**:
```json
{
  "dry_run": true,
  "created": false,
  "child_id": 1,
  "pension_category_id": 2,
  "period": "2026-12",
  "year": 2026,
  "month": 12,
  "amount": 150.00,
  "currency": "NIO",
  "status": "pending",
  "notes": "Cuota de diciembre",
  "month_closed": false,
  "message": "Se creará un registro de 150.00 NIO para el hijo 1 y la categoría 2 en 2026-12."
}
```

**Resultado (ejecución)**: `dry_run: false`, `created: true` y el registro completo (`id`, `child_name`, `category_name`, `paid_at: null`, `has_proof: false`).

**Errores** (`isError=true`): `invalid_request`, `invalid_period`, `invalid_currency`, `month_closed`, `duplicate_record` (hint con el `id` existente), `invalid_child`, `invalid_category`, `writes_disabled`, `auth_failed`, `upstream_error`.

#### Tool: `pension_records_list`

**Input**: `{"period": "2026-12", "child_id": 1, "status": "pending"}`

| Campo | Tipo | Obligatorio | Default | Regla |
|---|---|---|---|---|
| `period` | string | no | mes actual | `YYYY-MM`, año 2000–2100 |
| `child_id` | integer | no | — | > 0 |
| `status` | string | no | todos | `pending` \| `paid` \| `rejected` |

**Resultado**: `period`, `year`, `month`, `count`, `records[]` (cada uno con el DTO de la sección 5.4.7) y, si se implementa REQ-026, `totals[]`.

El filtro `status` se aplica en la tool sobre la respuesta de `GET /api/pension/records?year&month&child_id`; si no hay coincidencias, `records: []` y `count: 0` (no es error).

**Diferencia con `pension_month_summary`**: `pension_month_summary` resume el mes (registros + pagos de salario + cierre + totales por moneda) en 3 requests; `pension_records_list` devuelve solo registros, con filtro por estado y el DTO completo, en 1 request. Ambas se mantienen.

#### Tool: `pension_records_get`

**Input**: `{"record_id": 10}`

**Resultado**: el DTO de la sección 5.4.7.

**Errores**: `invalid_request`, `not_found`, `auth_failed`, `upstream_error`.

#### Tool: `pension_records_update`

**Input**:
```json
{
  "record_id": 10,
  "amount": 175.00,
  "pension_category_id": 3,
  "notes": "Ajuste por aumento",
  "dry_run": true
}
```

| Campo | Tipo | Obligatorio | Regla |
|---|---|---|---|
| `record_id` | integer | sí | > 0; el registro debe existir y estar `pending` |
| `amount` | number | no | > 0 si se envía |
| `pension_category_id` | integer | no | > 0 si se envía; no puede duplicar el período del hijo |
| `notes` | string | no | máximo 500; `""` vacía las notas |
| `dry_run` | boolean | no | default `true` |

Al menos uno de `amount`, `pension_category_id` o `notes` debe estar presente; si no, `invalid_request`. La tool lee el registro (`GET`), hace merge con los valores actuales y envía el `PUT` completo (el backend reemplaza `notes` por el valor recibido: por eso el merge es obligatorio para no borrar notas).

**Resultado**: `dry_run`, `updated`, `before` (subconjunto con `amount`, `category_name`, `notes`), `after` (DTO completo o vista previa) y `message`.

**Errores**: `invalid_request`, `not_found`, `invalid_status` (`paid`/`rejected`), `duplicate_record`, `invalid_category`, `month_closed`, `writes_disabled`, `auth_failed`, `upstream_error`.

#### Tool: `pension_records_delete`

**Input**: `{"record_id": 10, "dry_run": true}`

**Resultado (vista previa)**:
```json
{
  "dry_run": true,
  "deleted": false,
  "record_id": 10,
  "period": "2026-12",
  "status": "pending",
  "amount": 150.00,
  "currency": "NIO",
  "notes": "Cuota de diciembre",
  "message": "Se eliminará el registro pendiente 10 de 2026-12 por 150.00 NIO."
}
```

**Resultado (ejecución)**: `dry_run: false`, `deleted: true`, `record_id` y `message`.

**Errores**: `invalid_request`, `not_found`, `invalid_status` (no `pending`), `month_closed`, `writes_disabled`, `auth_failed`, `upstream_error`.

#### Tool: `pension_records_pay`

**Input**:
```json
{
  "record_id": 10,
  "paid_at": "2026-12-05",
  "payment_method": "bank_transfer",
  "payment_reference": "demo-reference-001",
  "evidence_notes": "Transferencia demo",
  "dry_run": true
}
```

| Campo | Tipo | Obligatorio | Default | Regla |
|---|---|---|---|---|
| `record_id` | integer | sí | — | > 0; el registro debe existir |
| `paid_at` | string | no | hoy | `YYYY-MM-DD`; no futuro |
| `payment_method` | string | no | `""` | enum `bank_transfer` \| `cash` \| `check` \| `mobile` \| `other` |
| `payment_reference` | string | no | `""` | trim; máximo 255 |
| `evidence_notes` | string | no | `""` | trim; máximo 1000 |
| `original_amount` | number | no | — | > 0; exige `original_currency` |
| `original_currency` | string | no | — | 3 letras; si es `NIO` el backend limpia la conversión |
| `exchange_rate` | number | no | — | > 0 |
| `dry_run` | boolean | no | `true` | `false` exige compuerta |

**Resultado (vista previa)**:
```json
{
  "dry_run": true,
  "paid": false,
  "status": "pending",
  "record": { "id": 10, "child_id": 1, "child_name": "Hijo Demo", "pension_category_id": 2, "category_name": "Colegio Demo", "period": "2026-12", "amount": 150.00, "currency": "NIO", "status": "pending", "has_proof": false },
  "paid_at": "2026-12-05",
  "payment_method": "bank_transfer",
  "payment_reference": "demo-reference-001",
  "message": "Se marcará como pagado el registro 10 (Colegio Demo, 2026-12) el 2026-12-05."
}
```

**Resultado (ejecución)**: `dry_run: false`, `paid: true`, `status: "paid"`, `record` con `paid_at`, `payment_method`, `payment_reference`, `evidence_notes` y la conversión si aplica.

**Resultado (ya pagado)**:
```json
{
  "dry_run": true,
  "paid": false,
  "status": "already_paid",
  "record": { "id": 10, "status": "paid", "paid_at": "2026-12-04T10:00:00Z", "payment_reference": "demo-reference-001" },
  "message": "El registro 10 ya estaba pagado el 2026-12-04."
}
```

**Errores**: `invalid_request`, `invalid_paid_at`, `invalid_payment_method`, `invalid_currency`, `not_found`, `invalid_status` (registro `rejected`), `month_closed`, `writes_disabled`, `auth_failed`, `upstream_error`.

`already_paid` **no** es error y no escribe.

#### 5.4.7 DTO de registro (`recordView`)

```json
{
  "id": 10,
  "child_id": 1,
  "child_name": "Hijo Demo",
  "pension_category_id": 2,
  "category_name": "Colegio Demo",
  "year": 2026,
  "month": 12,
  "period": "2026-12",
  "amount": 150.00,
  "currency": "NIO",
  "status": "pending",
  "paid_at": null,
  "payment_method": null,
  "payment_reference": null,
  "evidence_notes": null,
  "notes": null,
  "has_proof": false,
  "original_amount": null,
  "original_currency": null,
  "exchange_rate": null
}
```

Se omiten `proof_file_name`, rutas y campos internos (`created_at`, `updated_at`).

#### Tool existente ampliada: `pension_catalogs_list`

**Resultado** (se agregan `payment_methods` y `description` en categorías):
```json
{
  "children": [{ "id": 1, "first_name": "Hijo", "last_name": "Demo", "birth_date": "2015-05-01" }],
  "pension_categories": [{ "id": 2, "name": "Colegio Demo", "description": "Educación", "share_percent": 100, "currency": "NIO", "auto_generate": false }],
  "salaries": [],
  "configs": [],
  "currencies": [{ "id": 1, "code": "NIO", "name": "Córdoba", "symbol": "C$" }],
  "payment_methods": [
    { "value": "bank_transfer", "label": "Transferencia bancaria" },
    { "value": "cash", "label": "Efectivo" },
    { "value": "check", "label": "Cheque" },
    { "value": "mobile", "label": "Pago móvil" },
    { "value": "other", "label": "Otro" }
  ]
}
```

#### Endpoint nuevo: `DELETE /api/pension/records/{id}`

**Request**: sin body.

**Response 200**:
```json
{ "message": "Registro eliminado" }
```

**Errores**: `400 invalid_id`; `404 not_found`; `409 invalid_status` («solo se pueden borrar registros pendientes»); `409 month_closed`; `500 internal_error`.

### 5.5 Dependencias

- **Internas**: `internal/mcp/api` (cliente y tipos), `internal/mcp/tools/pension` (tools), `internal/mcp/tools/toolkit`, `internal/mcp/config`, `internal/mcp/tools/all` (registro/stub), `internal/mcp/tools/toolkitest` (fake), `internal/api/support_record_handlers.go`, `internal/api/routes.go`, `internal/services/support_record.go`, `internal/storage/support_record.go`, `internal/models/support_record.go`.
- **Externas**: ninguna nueva. SDK MCP y `net/http` ya presentes.

---

## 6. Impacto en tools MCP

> Obligatorio (`DELIV-MCP-IMPACT`). Análisis con `./scripts/check-mcp-impact.sh --files <archivos>` y validación de un subagente (`DELIV-MCP-IMPACT-SUBAGENT`).

Resultado del analizador con los archivos previstos: **85 tools afectadas** por rutas compartidas (`internal/mcp/api/`, `internal/mcp/tools/all/`, `internal/api/routes.go`, `internal/api/handlers.go`). Con las 6 tools nuevas el catálogo pasa de **85 a 91** (39 lectura + 52 escritura).

### 6.1 Tools nuevas

| Tool | Tipo | Entrypoint | Endpoints | Contrato |
|---|---|---|---|---|
| `pension_records_create` | Escritura | `internal/mcp/tools/pension/records.go` | `GET /api/pension/closing/{year}/{month}`, `GET /api/pension/records`, `POST /api/pension/records` | Nueva; `dry_run=true` default; pre-valida cierre y duplicado |
| `pension_records_list` | Lectura | `internal/mcp/tools/pension/records.go` | `GET /api/pension/records` | Nueva |
| `pension_records_get` | Lectura | `internal/mcp/tools/pension/records.go` | `GET /api/pension/records/{id}` | Nueva |
| `pension_records_update` | Escritura | `internal/mcp/tools/pension/records.go` | `GET /api/pension/records/{id}`, `PUT /api/pension/records/{id}` | Nueva; `dry_run=true` default; merge parcial |
| `pension_records_delete` | Escritura | `internal/mcp/tools/pension/records.go` | `GET /api/pension/records/{id}`, `DELETE /api/pension/records/{id}` | Nueva; `dry_run=true` default; solo `pending` |
| `pension_records_pay` | Escritura | `internal/mcp/tools/pension/records.go` | `GET /api/pension/records/{id}`, `POST /api/pension/records/{id}/mark-paid` | Nueva; `dry_run=true` default; `already_paid` no-error |

**Anotaciones**: `list`/`get` → `readOnlyHint=true`; `create` → `readOnlyHint=false`, `destructiveHint=false`, `idempotentHint=false`; `update` → `destructiveHint=true`, `idempotentHint=true`; `delete` → `destructiveHint=true`, `idempotentHint=true`; `pay` → `destructiveHint=true`, `idempotentHint=true`; todas con `openWorldHint=false`.

### 6.2 Tools existentes afectadas funcionalmente

| Tool | ¿Afectada? | Motivo | Contrato |
|---|---|---|---|
| `pension_catalogs_list` | Sí | Suma `payment_methods` (5 formas estáticas) y `description` en categorías; la descripción nombra «tipos de pago» y «formas de pago» | Cambia `output_schema` y `description`; golden regenerado |
| `pension_month_summary` | No | Comparte paquete y cliente, pero su comportamiento no cambia | Sin cambios |
| `bills_pay`, `debt_bills_pay` | No | Sin cambios; sus descripciones ya desambiguan su dominio | Sin cambios |

### 6.3 Ruta compartida `internal/mcp/api/`, `internal/mcp/tools/all/`, `internal/api/routes.go` y `internal/api/handlers.go`

El manifiesto declara esas rutas en `shared.affects_all`. Agregar `internal/mcp/api/pension.go`, ampliar `FullAPI`, tocar `contract_test.go` y `routes.go` hace que el analizador reporte **las 85 tools existentes** por compilación del paquete compartido, aunque su comportamiento no cambie. Una vez declaradas las 6 tools nuevas, el analizador reporta **91 tools**. El gate exige declararlas; se listan a continuación:

`alerts_list`, `auto_fuel_logs_create`, `auto_fuel_logs_delete`, `auto_fuel_logs_list`, `auto_fuel_logs_update`, `auto_inspections_delete`, `auto_inspections_ignore`, `auto_inspections_list`, `auto_inspections_update`, `auto_rentals_create`, `auto_rentals_delete`, `auto_rentals_list`, `auto_rentals_update`, `automation_accounts_list`, `automation_runs_list`, `autos_create`, `autos_finance_summary`, `autos_inspection_alerts`, `autos_inspection_register`, `autos_insurance_register`, `autos_list`, `autos_maintenance_register`, `autos_update`, `bank_accounts_create`, `bank_accounts_search`, `bank_accounts_update`, `banks_create`, `bills_by_month`, `bills_generate`, `bills_list`, `bills_pay`, `bills_projection`, `bills_summary`, `budget_accounts_list`, `budget_categories_list`, `budget_month_view`, `budget_transactions_create`, `budget_transactions_delete`, `budget_transactions_get`, `budget_transactions_list`, `budget_transactions_update`, `credit_card_statements_get`, `credit_card_statements_list`, `credit_cards_create`, `credit_cards_search`, `credit_cards_update`, `debt_bills_list`, `debt_bills_pay`, `debt_bills_payment_reference_update`, `entities_search`, `home_maintenance_create`, `home_maintenance_get`, `home_maintenance_item_delete`, `home_maintenance_item_move`, `home_maintenance_item_update`, `home_maintenance_labor_register`, `home_maintenance_list`, `home_maintenance_supplies_register`, `home_maintenance_update`, `home_work_request_attachment_add`, `home_work_request_attachment_delete`, `home_work_request_attachment_list`, `home_work_request_attachment_upload_link`, `home_work_request_convert`, `home_work_request_create`, `home_work_request_get`, `home_work_request_list`, `home_work_request_status`, `home_work_request_update`, `homes_create`, `homes_update`, `institutions_create`, `institutions_delete`, `institutions_update`, `pension_catalogs_list`, `pension_month_summary`, `rental_home_status`, `rental_lease_get`, `rental_leases_list`, `rental_portfolio_summary`, `services_create`, `services_delete`, `services_get`, `services_update`, `settings_status`.

**Impacto real**: nulo en el comportamiento de esas 85 tools; solo se recompila el paquete `internal/mcp/api`, se agrega la ruta `DELETE` y se actualiza el golden. La única excepción funcional es `pension_catalogs_list` (sección 6.2).

### 6.4 Contrato y tests

- `docs/mcp/tools/impact.json`: agregar las 6 tools. Para cada una:
  - `docs`: `docs/mcp/tools/pension.md`.
  - `entrypoints`: `internal/mcp/tools/pension/records.go`.
  - `dependencies`: `internal/mcp/tools/pension/pension.go`, `internal/mcp/api/pension.go`, `internal/mcp/api/autos.go`, `internal/mcp/api/client.go`, `internal/mcp/api/reads.go`, `internal/mcp/config/config.go`, `internal/mcp/tools/toolkit/toolkit.go`, `internal/mcp/tools/toolkit/read.go`, `internal/api/support_record_handlers.go`, `internal/api/routes.go`, `internal/services/support_record.go`, `internal/storage/support_record.go`, `internal/models/support_record.go`.
  - `endpoints`: los de la tabla 6.1.
  - `tests`: `internal/mcp/tools/pension/records_test.go`, `internal/mcp/api/pension_test.go`, `internal/mcp/tools/all/contract_test.go`, `internal/api/mcp_backend_contract_test.go`, `internal/services/support_record_test.go`.
  - Crear `records.go`, `api/pension.go` y sus tests **antes** de correr `--check-map`: el manifiesto exige que las rutas existan.
  - Actualizar la entrada de `pension_catalogs_list` (endpoints sin cambios) si el manifiesto declara `tests` que cambian.
- `docs/mcp/tools/contracts.json`: regenerar con
  ```bash
  go test ./internal/mcp/tools/all -run TestToolContracts -update-contracts
  ```
  Revisar el diff: 6 tools nuevas + `output_schema` y descripción de `pension_catalogs_list`.
- `internal/mcp/tools/all/contract_test.go`: `contractAPI` debe implementar `CreateSupportRecord`, `UpdateSupportRecord`, `DeleteSupportRecord` y `PaySupportRecord` (stubs) para que el paquete compile.
- `internal/mcp/tools/toolkitest/fake.go`: agregar los métodos de `PensionAPI` con respuestas registradas por operación (precedente: `PayDebtBill` y `UpdateDebtBillPaymentReference`), sin romper las tools de lectura.
- `internal/api/mcp_backend_contract_test.go`: sembrar un hijo y una categoría sintéticos, construir `SupportRecordService` y `NewSupportRecordHandlers(service, nil)`, asignarlo a `handler.supportRecord` y también `monthClosing` (la tool de create consulta el cierre), y ejercitar la cadena real con el cliente MCP: `CreateSupportRecord` → `list` → `get` → `update` → `pay` → verificar `status=paid` en la DB → crear y borrar un segundo registro `pending`. El wrapper `httptest` registra `X-P40LA-Source: mcp`; pensión **no** persiste auditoría de origen (no hay tabla de historial), así que la verificación es sobre el header observado. El guard de notificación (5.2.8) es requisito para usar `nil`.
- Tests MCP:
  ```bash
  go test ./internal/mcp/...
  go test ./internal/api -run TestMCPBackendContract
  ./scripts/check-mcp-impact.sh --staged --gate
  ./scripts/check-mcp-docs.sh --staged
  ./scripts/check-mcp-crud-coverage.sh --staged
  ```
- Documentación `docs/mcp/` a actualizar en el mismo commit: `tools/pension.md` (8 tools, entradas, salidas, errores, notificaciones, flujo), `README.md` y `tools/README.md` (85 → 91; 37 → 39 lectura; 48 → 52 escritura), `tools/impact.md` (SPEC-179 y endpoints), `configuration.md` (`dry_run` y compuerta de las tools nuevas), `security.md` (lista de escrituras y semántica de `dry_run`), `tools/impact.json`, `tools/contracts.json` y `tools/crud-coverage.json`.

### 6.5 Cobertura CRUD

`support_records` pasa a estar cubierta por MCP en este ciclo. Se declara en `docs/mcp/tools/crud-coverage.json` con la migración que crea la tabla.

| Entidad | Operación CRUD | Tool |
|---|---|---|
| `support_records` | create | `pension_records_create` |
| `support_records` | read | `pension_records_get` |
| `support_records` | list | `pension_records_list` |
| `support_records` | update | `pension_records_update` |
| `support_records` | delete | `pension_records_delete` |
| `support_records` | acción de flujo (fuera de CRUD) | `pension_records_pay` |

Entrada nueva del manifiesto:

```json
{
  "entity": "support_records",
  "kind": "crud",
  "specs": ["SPEC-179"],
  "migrations": [
    "0020_create_support_records.up.sql",
    "0020_create_support_records.down.sql"
  ],
  "operations": {
    "create": "pension_records_create",
    "read": "pension_records_get",
    "list": "pension_records_list",
    "update": "pension_records_update",
    "delete": "pension_records_delete"
  }
}
```

`pension_categories` **no** se declara: la spec no agrega tools de la entidad; solo la lista mediante `pension_catalogs_list` (lectura existente, ampliada con `description`) y no cambia su esquema ni sus datos.

Validación subagente: `explore` — sesión `ses_dc6ce6781ffeBel9XPXIdIBXcK` — veredicto: viable con cambios; crear `api.PensionAPI` que embeba `ReadAPI` y agregue Create/Update/Delete/Pay, embeberla en `FullAPI` y actualizar `contractAPI` y `toolkitest.Fake`; reutilizar `toolkit.Period`/`CurrentPeriod`, el patrón `validateDate`+`today()` y `writeMode`+`cfg.WritesEnabled()`; declarar las 6 tools en `impact.json` y `support_records` como `kind=crud` con la migración 0020 y 5 operaciones; el `DELETE` es endpoint nuevo y exige handler/servicio/storage y documentación; agregar guard `h.notification != nil` para el test de `mark-paid` y documentar sus notificaciones email/Telegram; `pension_catalogs_list` no cubre `payment_method`, por lo que el catálogo de formas de pago requiere una lista estática nueva; `MarkPaid` sobrescribe sin chequear estado, así que `pension_records_pay` debe pre-leer y devolver `already_paid`; `Create` devuelve 400 genérico por duplicado y `Update` exige `amount`+`category_id` completos (merge = GET+PUT).

**Manifest**: `docs/mcp/tools/impact.json`
**Contrato**: `docs/mcp/tools/contracts.json`
**Cobertura**: `docs/mcp/tools/crud-coverage.json`

---

## 7. Criterios de Aceptación

### 7.1 Funcionales

- [x] **CA-001**: `tools/list` incluye las seis tools nuevas con las anotaciones de la sección 6.1 y `pension_catalogs_list` devuelve `payment_methods` y `description` en categorías.
- [x] **CA-002**: `pension_records_create` sin `dry_run` no escribe y devuelve `created=false` con `status="pending"`.
- [x] **CA-003**: `pension_records_create` con `dry_run=false` y compuerta habilitada crea el registro y devuelve `created=true` con `id`, `child_name`, `category_name` y `status="pending"`.
- [x] **CA-004**: `pension_records_create` con la compuerta apagada devuelve `writes_disabled` y no llama al `POST`.
- [x] **CA-005**: `pension_records_create` sobre un mes cerrado devuelve `month_closed` en `dry_run=true` y en `dry_run=false`, sin escribir.
- [x] **CA-006**: `pension_records_create` duplicado (mismo hijo, categoría y período) devuelve `duplicate_record` con el `id` existente en el `hint`.
- [x] **CA-007**: `pension_records_create` con `child_id` o `pension_category_id` inexistentes devuelve `invalid_child` / `invalid_category`.
- [x] **CA-008**: `period` inválido (`2026-13`, `2026-1`, `1999-01`, `foo`) devuelve `invalid_period`; `amount <= 0` y IDs `<= 0` devuelven `invalid_request`; moneda distinta de 3 letras devuelve `invalid_currency`.
- [x] **CA-009**: `pension_records_list` filtra por período, hijo y estado; sin coincidencias devuelve `records=[]` y `count=0` sin error.
- [x] **CA-010**: `pension_records_get` devuelve el registro con `child_name`, `category_name` y `has_proof`; un ID inexistente devuelve `not_found`.
- [x] **CA-011**: `pension_records_update` con merge parcial conserva `notes` cuando no se envían y conserva `amount`/categoría cuando no se envían; sin campos editables devuelve `invalid_request`; sobre `paid` o `rejected` devuelve `invalid_status`.
- [x] **CA-012**: `pension_records_update` que cambia la categoría a una ya usada en el período devuelve `duplicate_record` (no un error crudo de SQLite).
- [x] **CA-013**: `pension_records_delete` borra solo registros `pending` de meses abiertos; `paid` y `rejected` devuelven `invalid_status`; mes cerrado devuelve `month_closed`; el registro desaparece de `list`.
- [x] **CA-014**: `pension_records_pay` con `dry_run=false` y compuerta habilitada marca el registro `paid`, guarda `paid_at`, `payment_method`, `payment_reference` y `evidence_notes`, y devuelve `paid=true`.
- [x] **CA-015**: `pension_records_pay` sobre un registro ya pagado devuelve `status="already_paid"`, `paid=false` y la fecha/referencia existentes, sin escribir.
- [x] **CA-016**: `pension_records_pay` con `paid_at` futuro o formato inválido devuelve `invalid_paid_at` con la fecha de hoy en el `hint`; con `payment_method` fuera del enum devuelve `invalid_payment_method`.
- [x] **CA-017**: `pension_records_pay` con `payment_reference` > 255 o `evidence_notes` > 1000 devuelve `invalid_request`.
- [x] **CA-018**: `pension_records_pay` con `original_amount` sin `original_currency` devuelve `invalid_request`; con `original_currency="NIO"` el resultado no persiste conversión.
- [x] **CA-019**: `pension_records_pay` sobre un registro `rejected` devuelve `invalid_status` con hint a la web.
- [x] **CA-020**: El cliente envía `X-P40LA-Source: mcp` en `POST`, `PUT` y `DELETE`, y el test del cliente lo verifica.
- [x] **CA-021**: `TestMCPBackendContract` recorre create → list → get → update → pay → delete con datos sintéticos y `source=mcp`.
- [x] **CA-DATA-MIGRATIONS**: no se agregan migraciones ni se altera el esquema.
- [x] **CA-SEC-SYNTHETIC**: todos los ejemplos y pruebas usan datos `demo-*`.
- [x] **CA-SEC-NO-PII**: ningún ejemplo, test, log o captura contiene datos personales o financieros reales.
- [x] **CA-DELIV-MCP-CRUD**: `crud-coverage.json` declara `support_records` con las cinco operaciones y `./scripts/check-mcp-crud-coverage.sh --staged` pasa.
- [x] **CA-DELIV-MCP-IMPACT**: `./scripts/check-mcp-impact.sh --staged --gate` pasa con las 91 tools declaradas.
- [x] **CA-ARCH-STACK**: `go.mod` sin dependencias nuevas.
- [x] **CA-ARCH-MCP-TOOLS-MAP**: cada tool registrada con nombre literal tiene entrada en `impact.json` y `--check-map` pasa.
- [x] **CA-ARCH-LAYERS**: ningún SQL ni acceso a SQLite desde `internal/mcp/`.
- [x] **CA-ARCH-IHOST**: cada llamada hace ≤ 3 requests y devuelve ≤ 1 MiB.

### 7.2 No funcionales

- [x] **CA-NF-001**: `go build ./...`, `go test ./...`, `go test ./internal/mcp/...` y `go test ./internal/api -run TestMCPBackendContract` pasan.
- [x] **CA-NF-002**: `TestToolContracts` pasa con el golden regenerado.
- [x] **CA-NF-003**: Las tools no devuelven `proof_file_name`, rutas de archivo ni binarios.
- [x] **CA-NF-004**: `./scripts/check-server.sh` responde `{"status":"ok"}` antes de la prueba manual.

### 7.3 Testing

- **Unit tests** (`internal/mcp/tools/pension/records_test.go`): `dry_run` por defecto en las cuatro escrituras, ejecución, compuerta, período/monto/IDs/moneda inválidos, mes cerrado, duplicado, hijo/categoría inexistentes, registro inexistente, `already_paid`, fecha futura, forma de pago inválida, longitudes máximas, borrado de `paid`/`rejected`, merge parcial y duplicado de `update`, filtros de `list`, `payment_methods` del catálogo.
- **Cliente HTTP** (`internal/mcp/api/pension_test.go`): método, ruta, body, header `X-P40LA-Source` y decodificación para las cuatro escrituras.
- **Servicio** (`internal/services/support_record_test.go`): centinelas nuevos, `Delete` con mes cerrado y estado no `pending`, `Update` con categoría duplicada, borrado best-effort del comprobante.
- **Contrato** (`TestToolContracts` + `TestMCPBackendContract`): golden y cadena real descrita en 6.4.
- **E2E manual** (puerto aislado, R-004): con DB temporal, crear hijo/categoría por SQL sintético, ejecutar `pension_catalogs_list`, `pension_records_create` con `dry_run=true` y `false`, `pension_records_pay` con `dry_run=true` y `false`, repetir el pago (`already_paid`), listar y borrar un segundo registro `pending`.
- **Carga/Performance**: no aplica; registros acotados por mes.

---

## 8. Plan de Implementación

### 8.1 Fases

| Fase | Descripción | Estimación | Dependencias |
|---|---|---|---|
| 1 | Backend: centinelas, `ExistsExcept`, `Delete` en storage/servicio, handler `DeleteRecord`, ruta, guard de notificación, tests de servicio | 1.5 días | Ninguna |
| 2 | Cliente `internal/mcp/api/pension.go`, tipos, `FullAPI` y test del cliente | 0.5 día | Fase 1 |
| 3 | Tools `pension_records_create/list/get/update/delete/pay`, `writeMode`, validaciones y tests unitarios; ampliación de `pension_catalogs_list` | 2 días | Fase 2 |
| 4 | `contract_test.go` (stubs), `toolkitest.Fake`, golden, manifiestos y `crud-coverage.json` | 1 día | Fase 3 |
| 5 | `TestMCPBackendContract` con cadena real y datos sintéticos | 0.5 día | Fases 3–4 |
| 6 | `docs/mcp/` (subagente `DELIV-MCP-DOCS-SUBAGENT`), verificación local, QA y handoff | 1 día | Fases 4–5 |

### 8.2 Milestones

1. **MVP**: `pension_records_create` y `pension_records_pay` funcionando con `dry_run`, compuerta y tests unitarios; catálogo de tipos de pago y formas de pago completo.
2. **V1.0**: CRUD completo de `support_records`, contrato congelado, manifiestos, documentación y contrato backend verdes.

---

## 9. Riesgos y Mitigaciones

| Riesgo | Probabilidad | Impacto | Mitigación |
|---|---|---|---|
| El LLM crea un registro en el período equivocado | Media | Medio | `period` explícito en la vista previa; mensaje con período y monto; `dry_run` por defecto |
| El LLM paga el registro equivocado | Media | Alto | `record_id` obligatorio; vista previa con hijo, categoría, período y monto; `dry_run` y confirmación humana |
| Sobrescribir un pago existente | Baja | Alto | La tool lee antes de escribir y devuelve `already_paid` sin escribir |
| Borrar un pago conciliado | Baja | Alto | `DELETE` solo para `pending`; `destructiveHint=true`; vista previa obligatoria |
| Mes cerrado a mitad del flujo | Baja | Medio | `create` consulta el cierre antes de previsualizar; el backend responde 409 y la tool mapea `month_closed` |
| El servicio actual sobrescribe `notes` al editar | Alta | Medio | Merge obligatorio en `pension_records_update` (campos ausentes se reenvían con su valor actual) |
| Cambiar la categoría choca con el `UNIQUE` y filtra el error de SQLite | Media | Medio | `ExistsExcept` + `ErrSupportRecordExists` (REQ-022) |
| El catálogo de formas de pago se desincroniza del frontend | Media | Bajo | La lista estática se documenta en `pension.md`; la UI es la fuente de verdad y se actualiza en el mismo cambio si cambia |
| Cambios en `internal/mcp/api/` marcan las 91 tools en el gate | Alta | Bajo | Se declaran todas en 6.3; el impacto real es nulo salvo `pension_catalogs_list` |
| Errores del backend siguen siendo texto libre | Media | Bajo | Centinelas + helper de mapeo (ADR-006) |
| `payment_reference` real en logs o capturas | Baja | Medio | La auditoría MCP no registra argumentos; doc advierte no loguearla (`SEC-LOGS`) |
| `mark-paid` dispara notificaciones no deseadas | Media | Bajo | Se documenta; dependen de las alertas del sistema y la tool no las controla ni espera |

---

## 10. Notas y Referencias

- Reglas: `docs/rules/00-index.md`, `10-architecture.md`, `40-data.md`, `50-security.md`, `60-testing.md`, `70-delivery.md`.
- Precedentes: SPEC-049 (backend de registros de pensión), SPEC-050 (frontend), SPEC-119 (importador y categorías con `share_percent`/`currency`), SPEC-154 (tools de lectura de pensión), SPEC-167 (CRUD y `crud-coverage.json`), SPEC-176 (`budget_transactions_get/update/delete`), SPEC-177 (`debt_bills_pay` con `dry_run` y `already_paid`), SPEC-178 (edición parcial con lectura previa).
- Código relevante: `internal/storage/support_record.go`, `internal/services/support_record.go`, `internal/api/support_record_handlers.go`, `internal/api/routes.go:298-306`, `internal/models/support_record.go`, `internal/mcp/tools/pension/pension.go`, `internal/mcp/tools/bills/pay.go`, `internal/mcp/tools/debts/pay.go`, `internal/mcp/api/client.go`, `internal/mcp/api/debts.go`, `internal/mcp/api/autos.go`, `internal/mcp/tools/toolkitest/fake.go`.
- Documentación MCP: `docs/mcp/tools/pension.md`, `docs/mcp/tools/README.md`, `docs/mcp/README.md`, `docs/mcp/tools/impact.md`, `docs/mcp/configuration.md`, `docs/mcp/security.md`, `docs/mcp/tools/crud-coverage.json`.
- Dominio (investigación externa): ACF/OCSE «How It Works» (child support), OFX `STMTTRN` (`DTPOSTED`, `TRNAMT`, `FITID`, `REFNUM`), Stripe Invoices (`/pay`, `amount_paid`, `status_transitions`), Ley 870 de Nicaragua (arts. 325–332) y Ley 42 de Panamá. Sostienen los campos del DTO y la separación concepto/forma de pago; no se citan como requisito legal.
- Especificación MCP: <https://modelcontextprotocol.io/specification/2025-06-18/server/tools>.
- OWASP LLM06 Excessive Agency: <https://genai.owasp.org/llmrisk/llm062025-excessive-agency/>.
- Recetas: R-004 (server aislado por spec), R-006 (impacto MCP), R-008 (commits y hooks).

---

## 11. Historial de Cambios

| Fecha | Autor | Descripción |
|---|---|---|
| 2026-12-02 | opencode | Creación inicial de la especificación (AGE-88, pipeline AGE-87) |
| 2026-12-02 | opencode | Spec lista para implementar: estado `pending_execution`, issue GitHub #182. Impacto MCP analizado con subagente `explore` (85 tools afectadas por rutas compartidas; 91 con las nuevas) y catálogo ampliado con `payment_methods` tras detectar que el enum de formas de pago solo vivía en el frontend |
| 2026-12-02 | opencode | Implementación (commit `ccc4fd0f`): 6 tools de `support_records`, catálogo de formas de pago y `DELETE /api/pension/records/{id}`. QA verifica 34/34 criterios (commit `c5134c7e`) y Security aprueba sin hallazgos bloqueantes. Estado `pending_release` para el release |
| 2026-12-02 | opencode | **Released** `v0.5.36` / `mcp-v0.6.12`: merge `e8a778c0`, bump `0821f1c5`; app workflow `47006629814` y MCP workflow `47006632716` concluidos con éxito; manifiestos multi-arch `linux/amd64`, `linux/arm/v7` y `linux/arm64` verificados; issue #182 cerrado; worktree y rama `feature/SPEC-179` limpiados |
