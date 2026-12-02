---
title: "MCP: registro de gastos desde facturas con referencia de documento y CRUD de transacciones"
id: "SPEC-176"
status: "released"
author: "opencode"
created: "2026-11-29"
updated: "2026-12-02"
github_issue: 179
release: "2026-12-02 · app v0.5.35 · MCP 0.6.11 · bump ca3e377e"
---

# MCP: registro de gastos desde facturas con referencia de documento y CRUD de transacciones

**ID**: SPEC-176  
**Estado**: released
**Release**: app v0.5.35 + MCP 0.6.11 — 2026-12-02, tags `v0.5.35` y `mcp-v0.6.11` sobre `ca3e377e`  
**Autor**: opencode  
**Creado**: 2026-11-29  
**Actualizado**: 2026-12-02

---

## 1. Resumen Ejecutivo

El usuario reenvía facturas en PDF a un LLM externo (por ejemplo Claude Code) y quiere que el agente extraiga los datos y registre el gasto en la categoría correcta del presupuesto del mes. La base de ese flujo ya existe: SPEC-163 entregó `budget_categories_list`, `budget_accounts_list`, `budget_transactions_create` (con `dry_run`, deduplicación y compuerta de escritura), `budget_transactions_list` y `budget_month_view`. Esta spec **no duplica** ese trabajo: cierra las brechas que aparecen cuando el origen es un documento real.

La brecha principal es la **identidad de la factura**. Hoy la deduplicación compara fecha, categoría, monto y `payee` normalizado; si el mismo documento se reenvía con un `payee` algo distinto («Proveedor Demo» vs «Proveedor Demo S.A.») o con la fecha mal extraída, se registra dos veces. Tampoco hay forma de leer, corregir o borrar un gasto concreto por MCP. El delta agrega: una columna `transactions.document_ref` (texto, default vacío) con índice, deduplicación por referencia de documento, `budget_transactions_get`, `budget_transactions_update` y `budget_transactions_delete`.

**Decisión central**: la referencia del documento (`F000000000000001` en los ejemplos) se guarda como dato de primera clase y se normaliza (mayúsculas, espacios colapsados, máximo 64). La referencia es la clave de deduplicación del flujo de facturas: si ya existe un gasto con esa referencia, la tool devuelve `status=duplicate` con el registro existente y no escribe, salvo `allow_duplicate=true`. El índice es **no único** a propósito: permite separar una factura en varias líneas (P2) y evita falsos positivos entre emisores distintos que comparten numeración. La protección frente a dos escrituras simultáneas sigue siendo de aplicación, igual que en SPEC-163, y queda documentada como riesgo.

**Protección de datos existentes**: la UI de transacciones actualiza con un `PUT` que no envía `document_ref`. El backend lo trata como «no provisto» (`nil = conservar`) y el storage usa `COALESCE(?, document_ref)`, de modo que editar un gasto desde la web **no borra** la referencia de la factura. Sin esta salvaguarda, la feature rompería el dato que intenta proteger (hallazgo del subagente de impacto).

El PDF y su extracción siguen siendo responsabilidad del LLM externo: la aplicación no recibe, almacena ni procesa PDFs, no hace OCR y no interpreta imágenes. La app solo recibe datos estructurados (`date`, `amount`, `document_ref`, `payee`, categoría o cuenta) y aplica las reglas del presupuesto.

**Impacto en el iHost**: nulo en runtime y almacenamiento más allá de la columna y su índice. No hay dependencias Go ni npm nuevas, no se ejecutan procesos en background y el MCP sigue sin estado ni caché. La migración es aditiva (columna con default) y el `down` elimina índice y columna con el patrón ya usado en el repo (`0036`, `0049`). La consulta por referencia usa el índice parcial y devuelve a lo sumo unas pocas filas.

---

## 2. Cumplimiento de reglas

Reglas del proyecto aplicables (índice: `docs/rules/00-index.md`). Las reglas no se copian: se citan por ID. La spec toca backend, SQLite, migración y tools MCP; **no toca frontend, rutas de UI, i18n ni componentes visuales**.

| Regla | Cómo la cumple la spec | Criterio |
|---|---|---|
| `ARCH-STACK` | Go stdlib + SQLite + `go-sdk` MCP existentes; sin dependencias nuevas | `CA-ARCH-STACK` |
| `ARCH-FOLDERS` | Migración en `migrations/`; modelo/storage/service en `internal/{models,storage,services}`; cliente en `internal/mcp/api/`; tools en `internal/mcp/tools/budget/` | `CA-ARCH-FOLDERS` |
| `ARCH-LAYERS` | Tool MCP → cliente HTTP → handler → service → storage → SQLite. **Prohibido** SQL desde el MCP. La preservación de `document_ref` en el `PUT` se resuelve en `service`, no en el handler | `CA-ARCH-LAYERS` |
| `ARCH-MODULES` | **N/A**: el presupuesto es código legacy de `internal/{api,services,storage,models}`; no se crean módulos nuevos ni se migra el existente | — |
| `ARCH-MCP-TOOLS-MAP` | Tools con nombre literal en `mcp.AddTool` y entrada en `docs/mcp/tools/impact.json`; golden revisado | `CA-ARCH-MCP-TOOLS-MAP` |
| `ARCH-GO` | `gofmt`, nombres en inglés, errores explícitos, `log/slog` sin cambios | `CA-ARCH-GO` |
| `ARCH-IHOST` | Sin caché ni estado en el MCP; índice parcial; respuestas acotadas por el cliente (1 MiB); sin dependencias nuevas | `CA-ARCH-IHOST` |
| `ARCH-CONFIG` | **N/A**: no cambia `AGENTS.md`, `opencode.json` ni la configuración del proyecto | — |
| `DATA-SQLITE` | Migración SQLite con `journal_mode=WAL` existente; SQL crudo con `database/sql`; columna `TEXT NOT NULL DEFAULT ''` e índice parcial | `CA-DATA-SQLITE` |
| `DATA-MIGRATIONS` | `migrations/0071_transactions_document_ref.up.sql` y `.down.sql`; el `down` elimina primero el índice y después la columna; se prueba sobre copia de producción en `/tmp` | `CA-DATA-MIGRATIONS` |
| `DATA-NO-DROP` | **N/A**: no se ejecuta nada sobre `data/app.db`; pruebas en `/tmp` | — |
| `DATA-PRODCOPY` | La migración se valida sobre una copia de producción en `/tmp`; nunca se escribe en producción | `CA-DATA-PRODCOPY` |
| `DATA-PROD-WRITE` | **N/A**: la spec no modifica datos de producción; el deploy y la migración los ejecuta el release autorizado | — |
| `DATA-PROTECTED-SCHEMA` | **N/A**: no se tocan `debts` ni `debt_bills` | — |
| `DATA-SSH` | **N/A**: no se accede al iHost en esta spec; el deploy lo hace el flujo de release con autorización del usuario | — |
| `SEC-NO-PII` | Ejemplos y fixtures sintéticos; no se commitean facturas, PDFs, números reales, montos reales ni volcados | `CA-SEC-NO-PII` |
| `SEC-SYNTHETIC` | `F000000000000001`, `Proveedor Demo`, `Cuenta Demo`, `+1 555 0100`, montos ficticios | `CA-SEC-SYNTHETIC` |
| `SEC-PRODCOPY` | La copia de validación vive solo en `/tmp` y se borra al terminar | `CA-SEC-PRODCOPY` |
| `SEC-COMMIT` | `git diff --cached` revisado: sin DBs, PDFs, exports, secretos ni PII | `CA-SEC-COMMIT` |
| `SEC-HOOKS` | Hooks instalados; sin `--no-verify` | `CA-SEC-HOOKS` |
| `SEC-INCIDENT` | **N/A**: no se prevé incidente; si ocurre, se aplica el protocolo | — |
| `SEC-LOGS` | La tool no loguea montos, `payee` ni `document_ref`; la auditoría existente no cambia | `CA-SEC-LOGS` |
| `UI-SELECT` | **N/A**: no hay frontend ni selectores | — |
| `UI-SELECT-ADD` | **N/A**: no hay dropdowns | — |
| `UI-NUMBER-INPUT` | **N/A**: no hay formularios | — |
| `UI-PHONE-INPUT` | **N/A**: no hay teléfonos | — |
| `UI-INPUT-TOKENS` | **N/A**: no hay inputs | — |
| `UI-DARKMODE` | **N/A**: no hay componentes visuales | — |
| `UI-TOGGLE` | **N/A**: no hay booleanos de UI | — |
| `UI-LIST-PATTERN` | **N/A**: no hay listados | — |
| `UI-CREATE-MENU` | **N/A**: no hay headers ni acciones de alta | — |
| `UI-EDIT-LABEL` | **N/A**: no hay acciones de edición en UI | — |
| `UI-TABS` | **N/A**: no hay tabs | — |
| `UI-I18N` | **N/A**: no se agregan claves de traducción | — |
| `UI-STYLE` | **N/A**: sin cambios visuales | — |
| `UI-GUARDRAIL` | **N/A**: no se toca frontend; el guardrail de UI no se dispara | — |
| `UX-BACK` | **N/A**: no hay rutas ni páginas | — |
| `UX-MODAL` | **N/A**: no hay modales | — |
| `UX-MODAL-CONFIRM` | **N/A**: no hay modales de confirmación | — |
| `UX-DETAIL-ACTIONS` | **N/A**: no hay páginas de detalle | — |
| `UX-DETAIL-READONLY` | **N/A**: no hay páginas de detalle | — |
| `UX-EMPTY` | **N/A**: no hay listados | — |
| `UX-LOADING` | **N/A**: no hay UI | — |
| `UX-FEEDBACK` | El feedback del agente se expresa con `status`, `warnings`, `hint` y errores estables de las tools | `CA-UX-FEEDBACK` |
| `UX-FORMS` | **N/A**: no hay formularios | — |
| `UX-PREREQ` | Backend valida cuenta, categoría, moneda y fecha; las tools resuelven y reportan el prerrequisito antes de escribir | `CA-UX-PREREQ` |
| `TEST-LOCAL` | `go build ./...`, `go test ./...`, migración sobre copia en `/tmp` y smoke MCP antes del commit | `CA-TEST-LOCAL` |
| `TEST-MCP-CONTRACT` | Golden `contracts.json` regenerado con `-update-contracts`, revisado y declarado; `TestToolContracts` + `TestMCPBackendContract` verdes | `CA-TEST-MCP-CONTRACT` |
| `TEST-SERVER` | `./scripts/check-server.sh` antes de avisar al usuario | `CA-TEST-SERVER` |
| `TEST-KILLALL` | Solo `killall`, nunca `pkill` | `CA-TEST-KILLALL` |
| `TEST-TESTUSER` | Smoke con `./scripts/create-test-user.sh` y cookies en `/tmp/cookies.txt` | `CA-TEST-TESTUSER` |
| `TEST-USER-FLOW` | Se pregunta 🤖 antes de correr el server y antes de cerrar la spec | `CA-TEST-USER-FLOW` |
| `TEST-ROBOT` | Preguntas de flujo con 🤖 | `CA-TEST-ROBOT` |
| `TEST-CHECKLIST` | Checklist de `60-testing.md` completa antes de `pending_release` | `CA-TEST-CHECKLIST` |
| `DELIV-WORKTREE` | La spec vive en `../p40la-ihost-spec-176` sobre `feature/SPEC-176`; `./scripts/check-worktree.sh` verde | `CA-DELIV-WORKTREE` |
| `DELIV-PARALLEL` | No se tocan ramas ni worktrees ajenos; el release usa el lock de `release.sh` | `CA-DELIV-PARALLEL` |
| `DELIV-CONFIRM` | Merge y push requieren confirmación explícita; sin `--force` | `CA-DELIV-CONFIRM` |
| `DELIV-COMMIT` | Commits `SPEC-176: ...` | `CA-DELIV-COMMIT` |
| `DELIV-RELEASE` | Merge, push, tracker, label, cierre y limpieza en el mismo ciclo | `CA-DELIV-RELEASE` |
| `DELIV-CHECKRELEASE` | `/spec-check-release` tras el release | `CA-DELIV-CHECKRELEASE` |
| `DELIV-HOOKS` | Hooks instalados e idempotentes; sin `--no-verify` | `CA-DELIV-HOOKS` |
| `DELIV-MCP-DOCS` | `docs/mcp/tools/budget.md`, `README.md`, `docs/mcp/README.md` y `security.md` en el mismo commit | `CA-DELIV-MCP-DOCS` |
| `DELIV-MCP-DOCS-SUBAGENT` | La redacción de `docs/mcp/` se delega a un subagente en paralelo a la implementación | `CA-DELIV-MCP-DOCS-SUBAGENT` |
| `DELIV-MCP-IMPACT` | Sección completa; `--files` antes de codificar y `--staged --gate` antes del commit | `CA-DELIV-MCP-IMPACT` |
| `DELIV-MCP-IMPACT-SUBAGENT` | Análisis delegado a un subagente `explore`; veredicto citado en la sección 6.7 | `CA-DELIV-MCP-IMPACT-SUBAGENT` |
| `DELIV-MCP-CRUD` | La entidad `transactions` se declara en `crud-coverage.json` con create/get/list/update/delete y la migración `0071` | `CA-DELIV-MCP-CRUD` |
| `DELIV-DOCKER` | **N/A**: no cambia el Dockerfile; el release usa el workflow multi-arch existente | — |
| `DELIV-LABELS` | Issue `spec/draft` → `spec/in-progress` → `spec/pending-release` → `spec/released` | `CA-DELIV-LABELS` |
| `DELIV-DEPLOY` | El deploy al iHost lo autoriza el usuario; verificación con `/health` | `CA-DELIV-DEPLOY` |
| `DELIV-ESCALATION` | **N/A**: la spec no prevé bloqueo mayor a 3 días | — |

---

## 3. Requerimientos

### 3.1 Requerimientos Funcionales (P0 - Obligatorios)

1. **REQ-001**: Agregar la migración `migrations/0071_transactions_document_ref.up.sql` con `ALTER TABLE transactions ADD COLUMN document_ref TEXT NOT NULL DEFAULT '';` y el índice parcial no único `idx_transactions_document_ref ON transactions(document_ref) WHERE document_ref <> '' AND deleted_at IS NULL`. El `down` elimina el índice y después la columna (SQLite no permite dropear una columna indexada).
2. **REQ-002**: Exponer `document_ref` en el modelo de transacción, en `GET /api/budget/transactions`, en `GET /api/budget/transactions/{id}` y en las respuestas de creación/edición. Normalizarlo en el service: `strings.TrimSpace`, colapso de espacios internos y mayúsculas; máximo 64 caracteres. Vacío se persiste como `''`.
3. **REQ-003**: Agregar `GET /api/budget/transactions/{id}` (handler `GetTransaction` sobre el `GetByID` existente) para que las tools lean una transacción concreta y devuelvan `not_found` estable.
4. **REQ-004**: Agregar el filtro opcional `document_ref` a `GET /api/budget/transactions`. Cuando viene no vacío, la consulta es global (ignora `year`/`month`) y devuelve las transacciones activas con esa referencia. Es la base de la deduplicación entre meses.
5. **REQ-005**: `budget_transactions_create` acepta `document_ref` (string opcional). Antes de escribir consulta por `document_ref`; si encuentra una transacción activa con la misma referencia normalizada, devuelve `status=duplicate` con `matched_by="document_ref"` y el registro existente, y **no** escribe. Si no hay coincidencia por referencia, aplica la deduplicación de SPEC-163 por fecha, categoría, monto y `payee`, con `matched_by="heuristic"`. `allow_duplicate=true` permite el alta con `warnings: ["possible_duplicate"]`.
6. **REQ-006**: Exponer `budget_transactions_get` (lectura) que recibe `id` y devuelve la transacción activa o `transaction_not_found`. Es la operación `read` del CRUD y evita que el LLM tenga que adivinar el mes para leer un gasto puntual.
7. **REQ-007**: Exponer `budget_transactions_update` (escritura) que recibe `id` y campos opcionales (`date`, `amount`, `category_id`, `category`, `account_id`, `payee`, `memo`, `document_ref`, `cleared`). Lee la transacción actual, aplica merge parcial, valida fecha/monto/categoría/cuenta/moneda y hace `PUT /api/budget/transactions/{id}`. `dry_run` viene en `true` y devuelve `status=planned` con `before` y `after`; con `dry_run=false` devuelve `status=updated` y la transacción. Si la nueva `document_ref` ya pertenece a otra transacción, devuelve `status=duplicate` y no escribe, salvo `allow_duplicate=true`.
8. **REQ-008**: Exponer `budget_transactions_delete` (escritura) que recibe `id`, exige `confirm=true` y `dry_run` (default `true`). En preview devuelve `status=planned` con la transacción que se borraría; con `dry_run=false` hace el borrado lógico (`DELETE /api/budget/transactions/{id}`) y devuelve `status=deleted`. Sin `confirm=true` devuelve `confirm_required` y no escribe. La tool es `destructiveHint=true`.
9. **REQ-009**: **Preservar `document_ref` en ediciones ajenas a la feature**: el `PUT` de la UI (`frontend/src/pages/BudgetTransactionsPage.tsx`) no envía el campo. El service trata `document_ref` como `*string` (`nil = conservar`, `"" = limpiar`) y el storage actualiza con `document_ref = COALESCE(?, document_ref)`. Un test de backend debe verificar que un `PUT` sin `document_ref` no borra la referencia existente.
10. **REQ-010**: Las tools de escritura respetan la compuerta existente (`P40LA_MCP_ALLOW_WRITES=true`, más `P40LA_MCP_REMOTE_WRITES=true` en HTTP) y envían `X-P40LA-Source: mcp`. Sin compuerta, `dry_run=false` devuelve `writes_disabled`.
11. **REQ-011**: Declarar la entidad `transactions` en `docs/mcp/tools/crud-coverage.json` (`kind=crud`, `specs=["SPEC-176"]`, `migrations=["0071_transactions_document_ref.up.sql","0071_transactions_document_ref.down.sql"]`, operaciones `create=budget_transactions_create`, `read=budget_transactions_get`, `list=budget_transactions_list`, `update=budget_transactions_update`, `delete=budget_transactions_delete`).
12. **REQ-012**: Actualizar en el mismo commit el manifiesto `docs/mcp/tools/impact.json`, el golden `docs/mcp/tools/contracts.json` (regenerado de forma intencional), los stubs de `TestToolContracts`, `TestMCPBackendContract`, `docs/mcp/tools/budget.md`, `docs/mcp/tools/README.md`, `docs/mcp/README.md` y `docs/mcp/security.md`.
13. **REQ-013**: Errores estables de las tools: `invalid_request`, `invalid_date`, `invalid_amount`, `invalid_document_ref`, `category_not_found`, `ambiguous_category`, `account_not_found`, `transaction_not_found`, `confirm_required`, `duplicate` (status), `writes_disabled`.

### 3.2 Requerimientos Funcionales (P1 - Importantes)

1. **REQ-014**: `budget_transactions_list` acepta `document_ref` opcional; cuando viene, ignora `year`/`month` y devuelve las transacciones activas de esa referencia. Sirve para encontrar una factura registrada en otro mes sin conocer la fecha exacta.
2. **REQ-015**: Cuando `category_not_found`, devolver hasta 5 `suggestions` con las categorías activas cuyo nombre normalizado comparta prefijo o contenga el término buscado, para que el LLM se autocorrija sin preguntar.
3. **REQ-016**: Devolver `warnings: ["document_ref_duplicate_overridden"]` cuando se usa `allow_duplicate=true` sobre una referencia existente.
4. **REQ-017**: Documentar en `docs/mcp/tools/budget.md` que `budget_month_view` materializa el mes (crea `budget_months` y assignments recurrentes) y que, por eso, no se agrega una tool de «estado de categoría» que se anuncie como solo lectura.

### 3.3 Requerimientos Funcionales (P2 - Deseables)

1. **REQ-018**: Soportar facturas con varias líneas/categorías en una sola llamada (`lines: [{category_id|category, amount, memo?}]`) con una única `document_ref`. Requiere una decisión de producto sobre la deduplicación por línea y una migración que relaje la referencia; se evalúa en una spec futura.
2. **REQ-019**: Evaluar un índice único parcial sobre `(document_ref, category_id)` para idempotencia estricta ante escrituras concurrentes, una vez definido el modelo de líneas.
3. **REQ-020**: Evaluar una lectura pura de disponibilidad por categoría (sin `MonthView`) si el uso lo justifica; hoy el LLM puede consultar `budget_month_view` y asumir su materialización.
4. **REQ-021**: Ingesta de PDF, OCR o interpretación de imágenes dentro de la app. **Fuera de alcance**: el PDF lo procesa el LLM externo; el iHost no debe decodificar archivos grandes.

### 3.4 Requerimientos No Funcionales

- **Rendimiento**: la deduplicación por referencia es una consulta indexada (`idx_transactions_document_ref`); la creación sigue siendo un `INSERT` único. La edición es un `SELECT` + `UPDATE`; el borrado un `UPDATE` de `deleted_at`.
- **Memoria**: sin caché ni estado en el MCP; una consulta por referencia.
- **Almacenamiento**: una columna TEXT con default vacío y un índice parcial; sin archivos nuevos.
- **Seguridad**: endpoints autenticados por API key/sesión; escrituras con `X-P40LA-Source: mcp`; sin secretos ni PII en logs.
- **Disponibilidad**: la migración es aditiva y reversible; un fallo de validación no deja cambios.
- **iHost**: sin dependencias nuevas, sin procesos en background y sin operaciones costosas sobre la DB.
- **Compatibilidad**: la UI y el bot de Telegram siguen funcionando; el campo nuevo es opcional y el `PUT` de la web no lo borra.

---

## 4. Investigación y Decisiones Técnicas

### 4.1 Contexto investigado

- **Base existente (SPEC-163)**: `internal/mcp/tools/budget/{tools,create,list}.go` registra cinco tools; `internal/mcp/api/budget.go` define `BudgetAPI` con `ListCategoryGroups`, `ListAccounts`, `ListTransactions`, `MonthView` y `CreateTransaction`. `budget_transactions_create` normaliza nombres (mayúsculas, acentos y espacios) y deduplica por fecha + categoría + monto + `payee` dentro del mes (`normalizeName`, `findDuplicate`).
- **Modelo y storage**: `internal/models/transaction.go` no tiene referencia de documento. `internal/storage/transaction.go` usa `transactionColumns` y **dos** scanners (`scanTransaction`, `scanTransactions`); si se agrega una columna al `SELECT` hay que agregarla a ambos `Scan` o todas las lecturas del presupuesto fallan. `GetByID` ya existe.
- **Endpoints**: `internal/api/routes.go:352-356` monta `GET /api/budget/transactions`, `POST /api/budget/transactions`, `PUT /api/budget/transactions/{id}` y `DELETE /api/budget/transactions/{id}`. **No existe** `GET /api/budget/transactions/{id}`. `transactionRequest` (`internal/api/budget_handlers.go:407`) no incluye `document_ref`.
- **Bloqueante detectado por el subagente**: `frontend/src/pages/BudgetTransactionsPage.tsx:407-424` arma el body del `PUT` sin `document_ref`. Como el handler mapea 1:1 al modelo y el storage escribe todas las columnas, agregar el campo sin semántica «nil = conservar» haría que **editar un gasto desde la UI borre su referencia**. La mitigación (REQ-009) es obligatoria.
- **Precedente de referencia documental**: `migrations/0036_add_category_service_link.up.sql` agrega `transactions.source_bill_id` + `CREATE UNIQUE INDEX ... WHERE source_bill_id IS NOT NULL` para idempotencia de facturas de servicios (SPEC-094). Es el patrón más cercano, pero usa índice único porque una factura de servicio genera exactamente una transacción.
- **Precedente de columna con default vacío**: `migrations/0063_work_request_evidence_idempotency.up.sql:5-7` usa `client_request_id TEXT NOT NULL DEFAULT ''` + índice parcial `WHERE client_request_id <> ''`; `0048:90,103` hace lo mismo con `external_ref` y un índice único por tarjeta. Se adopta el mismo patrón para evitar `NULL` en los scanners.
- **Migraciones**: el número máximo actual es `0070`, ocupado por `0070_auto_fuel_logs` (SPEC-175); la nueva es `0071`. `0066` ya está ocupado por `auto_inspection_cost`. El `down` con `ALTER TABLE ... DROP COLUMN` ya se usa (`0036`, `0049`); `modernc.org/sqlite v1.32.0` embebe SQLite 3.46, muy por encima del mínimo 3.35. El `DROP INDEX` debe ir antes del `DROP COLUMN`.
- **CRUD guardrail**: `scripts/mcp-crud/main.go` inspecciona las migraciones staged y exige que cada tabla tocada tenga entrada en `crud-coverage.json` con `create`, `update`, `delete` y `read` o `list`. La entidad `transactions` **no** está declarada hoy; la migración `0071` obliga a declararla y a que las tools de lectura/edición/borrado existan.
- **Contrato congelado**: `docs/mcp/tools/contracts.json` tiene 82 tools (37 lectura + 48 escritura). `TestToolContracts` compara `tools/list` contra el golden; `contractAPI` implementa `api.FullAPI` método por método, por lo que ampliar `BudgetAPI` exige stubs nuevos. Los `output_schema` de las tools de presupuesto son `null`: agregar campos de salida no cambia el golden; agregar parámetros de entrada sí.
- **Backend contract test**: `internal/api/mcp_backend_contract_test.go` ya monta `NewBudgetHandlers` y recorre `/api/budget/*`; hay que sumar el `GET` por id, el filtro `document_ref`, el `PUT` sin `document_ref` y los tags nuevos.
- **Efecto secundario de `MonthView`**: `internal/services/budget.go:93-101` hace `GetOrCreate` del mes y `MaterializeRecurring` (inserta assignments). Por eso **no** se agrega `budget_category_status` como tool «de lectura»: sería una lectura con escrituras. La consulta de disponibilidad sigue siendo `budget_month_view`, ya documentada.
- **UI**: `frontend/src/pages/BudgetTransactionsPage.tsx` consume `outflow`, `inflow`, `date`, `payee`, `memo`, etc. Un campo adicional en el JSON no rompe el tipado ni el formulario; no se requiere cambio de UI.

### 4.2 Opciones evaluadas

| Opción | Pros | Contras | Decisión |
|---|---|---|---|
| A. Guardar la referencia en `memo` con un marcador | Sin migración | Frágil (la UI puede editar `memo`), no consultable, difícil de deduplicar | ❌ Rechazada |
| B. Columna `document_ref TEXT NOT NULL DEFAULT ''` + índice **no único** + dedup de aplicación | Consultable, compatible, permite separar facturas en varias líneas y evita falsos positivos entre emisores | La carrera entre dos escrituras concurrentes sigue siendo de aplicación | ✅ Seleccionada |
| C. Columna + índice **único** parcial (patrón `source_bill_id`) | Idempotencia a nivel DB | Impide separar una factura en varias líneas y bloquea números repetidos de emisores distintos | ❌ Rechazada (P2) |
| D. Recibir y procesar el PDF en la app | Una sola llamada | OCR, dependencias pesadas, pico de memoria en ARM64, fuera del alcance acordado | ❌ Rechazada |
| E. Editar con payload completo sin leer el estado actual | Menos endpoints | El LLM debe reproducir todos los campos; un olvido borra datos | ❌ Rechazada |
| F. Borrado físico | Simple | Pierde trazabilidad y contradice el soft delete existente | ❌ Rechazada |
| G. `budget_category_status` sobre `budget_month_view` | Una llamada | La tool se anunciaría como lectura pero el servicio crea mes y assignments | ❌ Rechazada (REQ-017) |

### 4.3 Decisiones arquitectónicas (ADRs)

**ADR-001: `document_ref` es una columna de primera clase, con default vacío e índice no único.**
- **Contexto**: la referencia de la factura es el identificador natural del documento y hoy no existe; el `memo` es texto libre. El precedente `client_request_id`/`external_ref` usa `TEXT NOT NULL DEFAULT ''` para evitar `NULL` en los scanners.
- **Decisión**: `transactions.document_ref TEXT NOT NULL DEFAULT ''`; normalización en el service (trim, espacios colapsados, mayúsculas, máximo 64); índice parcial no único `WHERE document_ref <> '' AND deleted_at IS NULL`.
- **Consecuencias**: consultas por referencia eficientes; la UI no cambia; una factura puede generar varias filas en el futuro (P2) sin migrar el índice. La unicidad la garantiza la tool, no la DB.

**ADR-002: la deduplicación por referencia tiene prioridad sobre la heurística existente.**
- **Contexto**: la heurística de SPEC-163 falla si cambia el `payee` o la fecha extraída.
- **Decisión**: si viene `document_ref`, la tool consulta globalmente por referencia; una coincidencia devuelve `status=duplicate` con `matched_by="document_ref"`. Si no hay referencia o no coincide, se aplica la heurística del mes con `matched_by="heuristic"`. `allow_duplicate=true` es la única vía de override.
- **Consecuencias**: el caso «me reenviaron la misma factura» queda cubierto con independencia del mes o del `payee`; dos emisores con la misma numeración requieren override explícito (documentado).

**ADR-003: la edición es un merge parcial con lectura previa y `dry_run` por defecto.**
- **Contexto**: el `PUT` existente reemplaza todos los campos; un agente que solo quiere corregir el monto no debería reenviar el resto. Además, la UI no envía `document_ref`.
- **Decisión**: `budget_transactions_update` recibe `id` + campos opcionales, hace `GET /api/budget/transactions/{id}`, aplica el merge, valida y hace `PUT` con el objeto completo. El service recibe `document_ref *string` (`nil = conservar`) y el storage usa `COALESCE(?, document_ref)`. `dry_run=true` por defecto y respuesta `before`/`after`.
- **Consecuencias**: menos errores de extracción y la UI no pierde la referencia; una llamada extra de lectura; no hay control optimista de concurrencia (última escritura gana), documentado como riesgo.

**ADR-004: el borrado es lógico, explícito y confirmado.**
- **Contexto**: una extracción errónea puede crear un gasto que no existe; el usuario debe poder deshacerlo sin tocar la DB.
- **Decisión**: `budget_transactions_delete` exige `confirm=true`, tiene `dry_run=true` por defecto, usa el `DELETE` existente (soft delete) y declara `destructiveHint=true`.
- **Consecuencias**: trazabilidad conservada; el gasto desaparece de los listados y del cálculo mensual (`deleted_at IS NULL`); la tool no borra físicamente.

**ADR-005: `transactions` se declara como entidad CRUD completa con una tool de lectura por id.**
- **Contexto**: `DELIV-MCP-CRUD` exige create/read-list/update/delete para toda entidad tocada, y la migración `0071` toca `transactions`.
- **Decisión**: declarar la entidad con `create=budget_transactions_create`, `read=budget_transactions_get`, `list=budget_transactions_list`, `update=budget_transactions_update`, `delete=budget_transactions_delete`.
- **Consecuencias**: el CRUD del presupuesto queda completo por MCP; no se agregan tools de categorías ni cuentas porque esta spec no las modifica.

**ADR-006: no se agrega una tool de «estado de categoría» que oculte escrituras.**
- **Contexto**: `budget_month_view` materializa el mes (`GetOrCreate` + `MaterializeRecurring`); anunciar una tool derivada como `readOnlyHint=true` sería falso.
- **Decisión**: el LLM consulta `budget_month_view` cuando necesita disponibilidad, y la documentación explica el efecto. Se evalúa una lectura pura en P2 (REQ-020).
- **Consecuencias**: menos superficie y semántica honesta; una llamada más para el agente.

---

## 5. Diseño Técnico

### 5.1 Diagrama de arquitectura

```
LLM (Claude Code / cliente MCP)
   │  budget_transactions_create · get · update · delete · list
   ▼
internal/mcp/tools/budget  --(BudgetAPI)-->  /api/budget/...
   │                                              │
   │  GET /transactions?document_ref=…            v
   │  GET /transactions/{id}                internal/api/budget_handlers.go
   │  POST /transactions                           │
   │  PUT /transactions/{id}                services (BudgetTransactionService)
   │  DELETE /transactions/{id}                    │
   +-----------------------------------------------+--> storage (SQL crudo)
                                                          │
                                                    SQLite: transactions
                                                    (document_ref + idx parcial)
```

### 5.2 Componentes

#### 5.2.1 Migración `migrations/0071_transactions_document_ref`

- **Responsabilidad**: agregar la columna y el índice.
- **Up**: `ALTER TABLE transactions ADD COLUMN document_ref TEXT NOT NULL DEFAULT '';` + `CREATE INDEX IF NOT EXISTS idx_transactions_document_ref ON transactions(document_ref) WHERE document_ref <> '' AND deleted_at IS NULL;`
- **Down**: `DROP INDEX IF EXISTS idx_transactions_document_ref;` + `ALTER TABLE transactions DROP COLUMN document_ref;`
- **Ubicación**: `migrations/0071_transactions_document_ref.{up,down}.sql`.

#### 5.2.2 Modelo y storage

- **Modelo**: `models.Transaction.DocumentRef string` con tag `json:"document_ref,omitempty"`.
- **Storage**: agregar `t.document_ref` a `transactionColumns`; escanear con `sql.NullString` (o `string` si la columna es NOT NULL) en **ambos** scanners; incluir la columna en `INSERT`; en `UPDATE` usar `document_ref = COALESCE(?, document_ref)`; agregar `ListByDocumentRef(ctx, ref)` con `WHERE t.document_ref = ? AND t.document_ref <> '' AND t.deleted_at IS NULL ORDER BY t.date DESC, t.id DESC`.
- **Service**: normalizar `document_ref` en `validate` (trim, espacios, mayúsculas, máximo 64); `Update(ctx, tx, documentRef *string)` conserva el valor actual cuando es `nil` y lo limpia cuando apunta a `""`.

#### 5.2.3 API HTTP

- `transactionRequest` suma `DocumentRef *string` y los handlers de creación/edición lo pasan al service.
- Nuevo `GetTransaction` (`GET /api/budget/transactions/{id}`) con `404 not_found` si no existe.
- `ListTransactions`: si `document_ref` viene no vacío, usa `ListByDocumentRef` e ignora `year`/`month`; si no, mantiene el comportamiento actual.
- Errores: `invalid_id`, `invalid_request`, `not_found`, `invalid_document_ref`.

#### 5.2.4 Cliente MCP `internal/mcp/api/budget.go`

- Ampliar `BudgetAPI` con `GetTransaction(ctx, id)`, `UpdateTransaction(ctx, id, req)`, `DeleteTransaction(ctx, id)` y `ListTransactionsByDocumentRef(ctx, ref)`.
- `TransactionRequest` suma `DocumentRef *string`; `Transaction` suma `DocumentRef string`.
- Las escrituras usan `sourceHeaders()`.

#### 5.2.5 Tools `internal/mcp/tools/budget/`

- `create.go`: nuevo campo `document_ref`; dedup por referencia antes de la heurística; `matched_by`; `warnings` con override.
- `get.go` (nuevo): `budget_transactions_get`.
- `update.go` (nuevo): `budget_transactions_update`.
- `delete.go` (nuevo): `budget_transactions_delete`.
- `list.go`: `budget_transactions_list` acepta `document_ref` (P1).
- `tools.go`: registrar las tools nuevas.
- `*_test.go`: cubrir los flujos nuevos con una API falsa.

### 5.3 Modelo de datos

```
transactions
- id INTEGER PK
- account_id INTEGER NOT NULL → accounts(id)
- category_id INTEGER NULL → categories(id)
- currency_id INTEGER NOT NULL → currencies(id)
- date TEXT NOT NULL (YYYY-MM-DD)
- payee TEXT
- memo TEXT
- document_ref TEXT NOT NULL DEFAULT ''  ← nuevo (normalizado, máx. 64)
- outflow REAL NOT NULL DEFAULT 0
- inflow REAL NOT NULL DEFAULT 0
- cleared INTEGER NOT NULL DEFAULT 0
- source_bill_id INTEGER NULL (SPEC-094)
- deleted_at DATETIME NULL
- created_at / updated_at

Índices: idx_transactions_date, idx_transactions_category_date,
         idx_transactions_source_bill (único parcial, SPEC-094),
         idx_transactions_document_ref (nuevo, parcial NO único,
           WHERE document_ref <> '' AND deleted_at IS NULL)
```

Sin cambios en `categories`, `category_groups`, `accounts`, `assignments` ni `budget_months`. No se toca el esquema protegido `debts`/`debt_bills`.

### 5.4 APIs / Contratos

#### Endpoint nuevo: `GET /api/budget/transactions/{id}`

**Response 200**:
```json
{
  "id": 10,
  "account_id": 3,
  "account_name": "Cuenta Demo",
  "category_id": 5,
  "category_name": "Comida",
  "currency_id": 1,
  "currency_code": "NIO",
  "date": "2026-03-10",
  "payee": "Proveedor Demo",
  "memo": "Compra semanal",
  "document_ref": "F000000000000001",
  "outflow": 1200,
  "inflow": 0,
  "cleared": false
}
```

**Error**: `404 {"error":"not_found","message":"Transacción no encontrada"}`

#### Endpoint ampliado: `GET /api/budget/transactions?document_ref=F000000000000001`

Devuelve un array (0 o N) con las transacciones activas de esa referencia; ignora `year`/`month`.

#### Tool `budget_transactions_create` (modificada)

Entrada nueva:

| Campo | Tipo | Obligatorio | Descripción |
|---|---|---|---|
| `document_ref` | string | No | Referencia del documento/factura; se normaliza y se usa para deduplicar |

Salida de duplicado por referencia:
```json
{
  "status": "duplicate",
  "matched_by": "document_ref",
  "dry_run": false,
  "existing": {
    "id": 9,
    "date": "2026-03-10",
    "category_id": 5,
    "category_name": "Comida",
    "outflow": 1200,
    "payee": "Proveedor Demo",
    "document_ref": "F000000000000001"
  },
  "hint": "Ya existe un gasto con esa referencia de documento. Usá allow_duplicate=true solo si es un registro distinto."
}
```

Salida de alta: igual que SPEC-163, con `document_ref` en `transaction` y en `plan`.

#### Tool `budget_transactions_get`

| Campo | Tipo | Obligatorio | Descripción |
|---|---|---|---|
| `id` | integer | Sí | ID de la transacción |

Salida: la transacción (`id`, `account_id`, `account_name`, `category_id`, `category_name`, `currency_id`, `currency_code`, `date`, `payee`, `memo`, `document_ref`, `outflow`, `inflow`, `cleared`).

Error: `transaction_not_found`.

#### Tool `budget_transactions_update`

| Campo | Tipo | Obligatorio | Descripción |
|---|---|---|---|
| `id` | integer | Sí | ID de la transacción |
| `date` | string | No | Nueva fecha `YYYY-MM-DD`, no futura |
| `amount` | number | No | Nuevo monto (outflow) > 0 |
| `category_id` | integer | No | Nueva categoría por ID |
| `category` | string | No | Nueva categoría por nombre exacto normalizado |
| `account_id` | integer | No | Nueva cuenta |
| `payee` | string | No | Nuevo beneficiario |
| `memo` | string | No | Nueva nota |
| `document_ref` | string | No | Nueva referencia; `""` la limpia, ausente la conserva |
| `cleared` | boolean | No | Estado de conciliación |
| `allow_duplicate` | boolean | No | Permite otra transacción con la misma referencia |
| `dry_run` | boolean | No | Default `true` |

Salida:
```json
{
  "status": "planned",
  "dry_run": true,
  "before": {"date": "2026-03-10", "amount": 1200, "category_name": "Comida"},
  "after": {"date": "2026-03-11", "amount": 1250, "category_name": "Comida", "document_ref": "F000000000000001"}
}
```

Errores: `transaction_not_found`, `invalid_date`, `invalid_amount`, `invalid_document_ref`, `category_not_found`, `ambiguous_category`, `account_not_found`, `duplicate` (status), `writes_disabled`.

#### Tool `budget_transactions_delete`

| Campo | Tipo | Obligatorio | Descripción |
|---|---|---|---|
| `id` | integer | Sí | ID de la transacción |
| `confirm` | boolean | Sí | Debe ser `true` para borrar |
| `dry_run` | boolean | No | Default `true` |

Salida:
```json
{"status": "deleted", "dry_run": false, "transaction_id": 10}
```

Errores: `transaction_not_found`, `confirm_required`, `writes_disabled`.

### 5.5 Dependencias

- **Internas**: `internal/models/transaction.go`, `internal/storage/transaction.go`, `internal/services/transaction.go`, `internal/api/budget_handlers.go`, `internal/api/routes.go`, `internal/mcp/api/budget.go`, `internal/mcp/tools/budget/*`, `internal/mcp/tools/all/contract_test.go`, `internal/api/mcp_backend_contract_test.go`.
- **Externas**: ninguna nueva.

### 5.6 Archivos previstos

| Archivo | Cambio |
|---|---|
| `migrations/0071_transactions_document_ref.up.sql` | nuevo; columna + índice parcial |
| `migrations/0071_transactions_document_ref.down.sql` | nuevo; drop índice + columna |
| `internal/models/transaction.go` | `DocumentRef string` |
| `internal/storage/transaction.go` | columna en `transactionColumns`/scanners/INSERT, `COALESCE` en UPDATE + `ListByDocumentRef` |
| `internal/services/transaction.go` | normalización, validación y `document_ref *string` en `Update` |
| `internal/api/budget_handlers.go` | `transactionRequest.DocumentRef`, `GetTransaction`, filtro `document_ref` |
| `internal/api/routes.go` | `GET /api/budget/transactions/{id}` |
| `internal/mcp/api/budget.go` | `DocumentRef`, `GetTransaction`, `UpdateTransaction`, `DeleteTransaction`, `ListTransactionsByDocumentRef` |
| `internal/mcp/tools/budget/create.go` | `document_ref` + dedup por referencia |
| `internal/mcp/tools/budget/get.go` | nuevo; `budget_transactions_get` |
| `internal/mcp/tools/budget/update.go` | nuevo; `budget_transactions_update` |
| `internal/mcp/tools/budget/delete.go` | nuevo; `budget_transactions_delete` |
| `internal/mcp/tools/budget/errors.go` | nuevo; traducción de errores de transacciones |
| `internal/db/migrate_071_test.go` | nuevo; migración up/down sobre DB temporal |
| `internal/mcp/tools/budget/list.go` | `document_ref` opcional (P1) |
| `internal/mcp/tools/budget/tools.go` | registrar las tools nuevas |
| `internal/mcp/tools/budget/*_test.go` | tests nuevos |
| `internal/mcp/tools/all/contract_test.go` | stubs de los 4 métodos nuevos de `BudgetAPI` |
| `internal/api/mcp_backend_contract_test.go` | GET por id, filtro por referencia, `PUT` sin `document_ref` y tags nuevos |
| `docs/mcp/tools/impact.json` | tools nuevas y dependencias |
| `docs/mcp/tools/contracts.json` | golden regenerado |
| `docs/mcp/tools/crud-coverage.json` | entidad `transactions` |
| `docs/mcp/tools/budget.md` | documentación de las tools y del efecto de `budget_month_view` |
| `docs/mcp/tools/README.md` | catálogo 82 → 85 |
| `docs/mcp/README.md` | conteo y descripción |
| `docs/mcp/security.md` | tools de escritura sujetas a la compuerta |
| `docs/specs/README.md` | tracker (solo en el release) |

**Orden de implementación**: crear los archivos de test antes de actualizar `impact.json` y correr `--check-map`, porque el manifiesto valida que cada ruta de `tests` exista.

---

## 6. Impacto en tools MCP

> Obligatorio (`DELIV-MCP-IMPACT`). Análisis con `./scripts/check-mcp-impact.sh --files ...` y validación de un subagente (`DELIV-MCP-IMPACT-SUBAGENT`).

### 6.1 Tools nuevas

| Tool | Tipo | Entrypoint | Endpoints | Contrato |
|---|---|---|---|---|
| `budget_transactions_get` | Lectura | `internal/mcp/tools/budget/get.go` | `GET /api/budget/transactions/{id}` | Nueva; solo lectura |
| `budget_transactions_update` | Escritura | `internal/mcp/tools/budget/update.go` | `GET /api/budget/transactions/{id}`, `GET /api/budget/category-groups`, `GET /api/budget/accounts`, `GET /api/budget/transactions?document_ref=`, `PUT /api/budget/transactions/{id}` | Nueva; `dry_run`, merge parcial |
| `budget_transactions_delete` | Escritura | `internal/mcp/tools/budget/delete.go` | `GET /api/budget/transactions/{id}`, `DELETE /api/budget/transactions/{id}` | Nueva; `confirm`, `dry_run`, `destructiveHint` |

### 6.2 Tools existentes modificadas

| Tool | Cambio de contrato |
|---|---|
| `budget_transactions_create` | Nueva propiedad opcional `document_ref` en `input_schema`; `matched_by` y `document_ref` en las respuestas |
| `budget_transactions_list` | `document_ref` opcional en la entrada (P1) y `document_ref` en cada transacción de salida |

### 6.3 Ruta de dependencia (tool → cliente → endpoint → handler → servicio → storage → tabla)

| Tool | Ruta |
|---|---|
| `budget_transactions_create` | tool → `api.BudgetAPI` (`ListTransactionsByDocumentRef`, `ListCategoryGroups`, `ListAccounts`, `CreateTransaction`) → `/api/budget/*` → `budget_handlers.go` → `BudgetTransactionService` → `TransactionStorage` → `transactions` |
| `budget_transactions_get` | tool → `api.BudgetAPI.GetTransaction` → `GET /api/budget/transactions/{id}` → `budget_handlers.go.GetTransaction` → `BudgetTransactionService.GetByID` → `TransactionStorage.GetByID` → `transactions` |
| `budget_transactions_update` | tool → `api.BudgetAPI` (`GetTransaction`, `ListCategoryGroups`, `ListAccounts`, `ListTransactionsByDocumentRef`, `UpdateTransaction`) → `/api/budget/transactions/{id}` → `budget_handlers.go` → `BudgetTransactionService.Update` → `TransactionStorage.Update` → `transactions` |
| `budget_transactions_delete` | tool → `api.BudgetAPI` (`GetTransaction`, `DeleteTransaction`) → `/api/budget/transactions/{id}` → `budget_handlers.go` → `BudgetTransactionService.Delete` → `TransactionStorage.SoftDelete` → `transactions` |
| `budget_transactions_list` | tool → `api.BudgetAPI` (`ListTransactions`, `ListTransactionsByDocumentRef`) → `GET /api/budget/transactions` → `budget_handlers.go.ListTransactions` → `BudgetTransactionService.ListByMonth` → `TransactionStorage` → `transactions` |

### 6.4 Tools existentes afectadas por rutas compartidas

El manifiesto declara `internal/mcp/api/`, `internal/models/`, `internal/services/`, `internal/storage/`, `internal/api/` y `migrations/` como rutas compartidas (`shared.affects_all`). Cambiar `internal/models/transaction.go`, `internal/storage/transaction.go`, `internal/services/transaction.go`, `internal/api/budget_handlers.go`, `internal/mcp/api/budget.go` y `migrations/0071` hace que el analizador reporte **82 tools** por recompilación/paquete compartido, aunque su comportamiento no cambia. Con las 3 tools nuevas el catálogo pasa a **85** y el gate exige nombrarlas todas; las 3 están declaradas en 6.1. La salida de `./scripts/check-mcp-impact.sh --files ...` sobre las rutas actuales es:

```text
alerts_list, auto_fuel_logs_create, auto_fuel_logs_delete, auto_fuel_logs_list, auto_fuel_logs_update
auto_inspections_delete, auto_inspections_ignore, auto_inspections_list, auto_inspections_update, auto_rentals_create
auto_rentals_delete, auto_rentals_list, auto_rentals_update, automation_accounts_list, automation_runs_list
autos_create, autos_finance_summary, autos_inspection_alerts, autos_inspection_register, autos_insurance_register
autos_list, autos_maintenance_register, autos_update, bank_accounts_create, bank_accounts_search
bank_accounts_update, banks_create, bills_by_month, bills_generate, bills_list
bills_pay, bills_projection, bills_summary, budget_accounts_list, budget_categories_list
budget_month_view, budget_transactions_create, budget_transactions_delete, budget_transactions_get, budget_transactions_list
budget_transactions_update, credit_card_statements_get, credit_card_statements_list, credit_cards_create, credit_cards_search
credit_cards_update, debt_bills_list, debt_bills_pay, debt_bills_payment_reference_update, entities_search
home_maintenance_create, home_maintenance_get, home_maintenance_item_delete, home_maintenance_item_move, home_maintenance_item_update
home_maintenance_labor_register, home_maintenance_list, home_maintenance_supplies_register, home_maintenance_update, home_work_request_attachment_add
home_work_request_attachment_delete, home_work_request_attachment_list, home_work_request_attachment_upload_link, home_work_request_convert, home_work_request_create
home_work_request_get, home_work_request_list, home_work_request_status, home_work_request_update, homes_create
homes_update, institutions_create, institutions_delete, institutions_update, pension_catalogs_list
pension_month_summary, rental_home_status, rental_lease_get, rental_leases_list, rental_portfolio_summary
services_create, services_delete, services_get, services_update, settings_status
```

**Impacto funcional real**: `bills_pay` comparte `TransactionStorage.Create`/`GetByID`, pero la columna nueva tiene default vacío y no cambia su comportamiento. `budget_transactions_create` y `budget_transactions_list` sí cambian su contrato por la feature. Las otras 80 tools solo se recompilan.

### 6.5 Contrato y tests

- `docs/mcp/tools/contracts.json`: se regenera con `go test ./internal/mcp/tools/all -run TestToolContracts -update-contracts`; el diff se revisa y se declara en la spec.
- `docs/mcp/tools/impact.json`: se agregan `budget_transactions_get`, `budget_transactions_update` y `budget_transactions_delete` con `docs`, `entrypoints`, `dependencies`, `endpoints` y `tests`. Se amplía la dependencia de `budget_transactions_create` y `budget_transactions_list` con `internal/models/transaction.go`, `internal/storage/transaction.go`, `internal/services/transaction.go` y `migrations/0071_transactions_document_ref.up.sql`.
- `internal/mcp/tools/all/contract_test.go`: `contractAPI` debe implementar `GetTransaction`, `UpdateTransaction`, `DeleteTransaction` y `ListTransactionsByDocumentRef` para que `api.FullAPI` compile.
- `internal/mcp/tools/budget/budget_test.go`: `fakeAPI` debe implementar los mismos 4 métodos.
- `internal/api/mcp_backend_contract_test.go`: cubrir `GET /api/budget/transactions/{id}`, el filtro `document_ref`, los tags `document_ref` en create/update, el `404` de una transacción inexistente y **el `PUT` sin `document_ref` que conserva la referencia**.
- `docs/mcp/`: `budget.md` documenta el flujo factura → gasto, los estados y el efecto de materialización de `budget_month_view`; `README.md` y `docs/mcp/README.md` actualizan el catálogo 82 → 85 (37 lectura + 48 escritura); `security.md` lista `budget_transactions_update` y `budget_transactions_delete` como escrituras sujetas a la compuerta.
- Tests:
  - `internal/mcp/tools/budget/*_test.go`: dedup por referencia (mismo mes, otro mes, `payee` distinto), override, get, update preview/ejecución, delete con y sin `confirm`, `transaction_not_found`, `writes_disabled`.
  - `internal/mcp/api/budget_test.go`: query `document_ref`, GET por id, PUT/DELETE y `sourceHeaders`.
  - `go test ./internal/mcp/...`
  - `go test ./internal/api -run TestMCPBackendContract`
  - `./scripts/check-mcp-impact.sh --staged --gate`
  - `./scripts/check-mcp-docs.sh --staged`
  - `./scripts/check-mcp-crud-coverage.sh --staged`

### 6.6 Cobertura CRUD

| Entidad | Tipo | Migración | Create | Read | List | Update | Delete |
|---|---|---|---|---|---|---|---|
| `transactions` | crud | `0071_transactions_document_ref.{up,down}.sql` | `budget_transactions_create` | `budget_transactions_get` | `budget_transactions_list` | `budget_transactions_update` | `budget_transactions_delete` |

No se tocan `categories`, `category_groups`, `accounts`, `budget_months`, `assignments`, `recurring_rules` ni `transfers`; no se agregan entidades nuevas.

### 6.7 Validación del subagente

Validación subagente: `explore` — sesión `ses_dd68ff139ffeE2J6UbmFs5NaGs` — veredicto: **viable con cambios**.

Hallazgos incorporados:
- La migración debe ser `0071`; `0070` ya está ocupado por `0070_auto_fuel_logs` (SPEC-175) y `0066` por `auto_inspection_cost`.
- El `PUT` de la UI no envía `document_ref`: sin `nil = conservar` + `COALESCE`, editar desde la web borraría la referencia. Se agrega REQ-009 y un test de backend.
- Falta `GET /api/budget/transactions/{id}`; se agrega el endpoint y la tool `budget_transactions_get` para que `read` del CRUD sea real.
- El índice único global impediría facturas con varias líneas y chocaría con numeraciones repetidas; se usa índice parcial **no único** y dedup de aplicación.
- `budget_month_view` materializa el mes (escribe `budget_months` y assignments); no se agrega una tool derivada que se anuncie como lectura pura.
- Los archivos declarados en `tests` del manifiesto deben existir antes de correr `--check-map`.

**Manifest**: `docs/mcp/tools/impact.json`  
**Contrato**: `docs/mcp/tools/contracts.json`

---

## 7. Criterios de Aceptación

### 7.1 Funcionales

- [ ] `CA-REQ-001`: `migrations/0071` agrega `document_ref` e `idx_transactions_document_ref`; el `down` revierte ambos y `go test ./...` pasa.
- [ ] `CA-REQ-002`: una transacción creada con `document_ref` lo devuelve normalizado en `GET /api/budget/transactions` y en `GET /api/budget/transactions/{id}`; vacío se guarda como `''`.
- [ ] `CA-REQ-003`: `GET /api/budget/transactions/{id}` devuelve la transacción o `404 not_found`; no rompe el listado por mes.
- [ ] `CA-REQ-004`: `GET /api/budget/transactions?document_ref=F000000000000001` devuelve solo las transacciones activas de esa referencia e ignora `year`/`month`.
- [ ] `CA-REQ-005`: registrar dos veces la misma factura con la misma `document_ref` devuelve `status=duplicate`, `matched_by="document_ref"` y **una sola fila**; con `allow_duplicate=true` crea la segunda y devuelve `warnings`.
- [ ] `CA-REQ-006`: sin `document_ref`, la deduplicación heurística de SPEC-163 se mantiene con `matched_by="heuristic"`.
- [ ] `CA-REQ-007`: `budget_transactions_get` devuelve la transacción pedida o `transaction_not_found`.
- [ ] `CA-REQ-008`: `budget_transactions_update` con `dry_run=true` devuelve `before`/`after` y no escribe; con `dry_run=false` actualiza solo los campos enviados y conserva el resto.
- [ ] `CA-REQ-009`: `budget_transactions_update` con una `document_ref` de otra transacción devuelve `status=duplicate` y no escribe, salvo `allow_duplicate=true`.
- [ ] `CA-REQ-010`: `budget_transactions_delete` sin `confirm=true` devuelve `confirm_required`; con `dry_run=true` no borra; con `dry_run=false` deja la transacción fuera de los listados (`deleted_at`) pero recuperable en la DB.
- [ ] `CA-REQ-011`: `budget_transactions_update` y `budget_transactions_delete` devuelven `writes_disabled` sin la compuerta y envían `X-P40LA-Source: mcp` cuando escriben.
- [ ] `CA-REQ-012`: un `PUT /api/budget/transactions/{id}` sin `document_ref` (payload de la UI) **conserva** la referencia existente; un `PUT` con `document_ref=""` la limpia.
- [ ] `CA-REQ-013`: `crud-coverage.json` declara `transactions` y `./scripts/check-mcp-crud-coverage.sh --check-map` pasa.
- [ ] `CA-REQ-014`: `budget_transactions_list` con `document_ref` devuelve las transacciones de esa referencia sin exigir `year`/`month` (P1).
- [ ] `CA-REQ-015`: `category_not_found` incluye hasta 5 `suggestions` normalizadas (P1).
- [ ] `CA-REQ-016`: la documentación de `budget_month_view` explica que materializa el mes (P1).

### 7.2 No funcionales

- [ ] `CA-ARCH-STACK`: sin dependencias nuevas; `go build ./...` y `go test ./...` pasan.
- [ ] `CA-ARCH-MCP-TOOLS-MAP`: las 3 tools nuevas tienen nombre literal y entrada en `impact.json`; `--check-map` pasa.
- [ ] `CA-DATA-MIGRATIONS`: la migración se probó sobre una copia de producción en `/tmp` y el `down` revierte sin pérdida de datos.
- [ ] `CA-DATA-PRODCOPY`: la copia de validación se generó con `.backup` y se borró al terminar; no se escribió en producción.
- [ ] `CA-SEC-SYNTHETIC`: todos los ejemplos y fixtures usan `F000000000000001`, `Proveedor Demo`, `Cuenta Demo` y montos ficticios.
- [ ] `CA-SEC-NO-PII`: el diff no contiene facturas, PDFs, números reales, montos reales ni volcados.
- [ ] `CA-TEST-MCP-CONTRACT`: `TestToolContracts` y `TestMCPBackendContract` verdes; golden revisado.
- [ ] `CA-DELIV-MCP-IMPACT`: `./scripts/check-mcp-impact.sh --staged --gate` verde antes del merge.
- [ ] `CA-DELIV-MCP-CRUD`: `./scripts/check-mcp-crud-coverage.sh --staged` verde.
- [ ] `CA-DELIV-WORKTREE`: `./scripts/check-worktree.sh` verde en `../p40la-ihost-spec-176`.
- [ ] `CA-TEST-LOCAL`: smoke E2E con DB temporal en `/tmp`, server local y usuario de prueba.

### 7.3 Testing

- **Unit tests**: normalización de `document_ref`, dedup por referencia (mismo mes, otro mes, `payee` distinto), override, errores (`invalid_document_ref`, `transaction_not_found`, `confirm_required`), merge parcial de update, preservación en `PUT` sin el campo, delete lógico.
- **Integration tests**: `httptest` del cliente `BudgetAPI` (query `document_ref`, GET por id, PUT/DELETE); `TestMCPBackendContract` con la cadena real; migración up/down sobre DB temporal.
- **MCP tool tests**: create con/sin referencia, get, update planned/updated, delete planned/deleted, `writes_disabled`.
- **Contrato**: `TestToolContracts` con golden actualizado; `TestMCPBackendContract` sin regresiones.
- **Carga**: no aplica; una consulta indexada y un `INSERT`/`UPDATE` por operación.

---

## 8. Plan de Implementación

### 8.1 Fases

| Fase | Descripción | Estimación | Dependencias |
|---|---|---|---|
| 1 | Migración `0071`, modelo, storage, service y validación de `document_ref` | 0.25 día | Ninguna |
| 2 | Endpoints `GET /transactions/{id}` y filtro `document_ref`; `transactionRequest` y preservación en `PUT` | 0.25 día | Fase 1 |
| 3 | Cliente `BudgetAPI`, `budget_transactions_create` con dedup por referencia, `get` y `update`/`delete` | 0.5 día | Fase 2 |
| 4 | `document_ref` en `budget_transactions_list` y sugerencias de categoría (P1) | 0.25 día | Fase 3 |
| 5 | Manifiesto, contrato, CRUD coverage, docs MCP (subagente) y READMEs | 0.25 día | Fase 3 |
| 6 | Gate completo, smoke, merge, release y limpieza | 0.25 día | Fase 5 |

### 8.2 Milestones

1. **MVP**: migración + `document_ref` + dedup por referencia + `budget_transactions_get` + `budget_transactions_update` + `budget_transactions_delete`; tests verdes.
2. **V1.0**: filtro de lista y sugerencias (P1), documentación, manifiesto, contrato y release.

---

## 9. Riesgos y Mitigaciones

| Riesgo | Probabilidad | Impacto | Mitigación |
|---|---|---|---|
| El `PUT` de la UI borra `document_ref` | Alta (si se omite) | Alto | `nil = conservar` + `COALESCE` en storage + test de backend (REQ-009, CA-REQ-012) |
| Dos escrituras concurrentes pasan el chequeo de referencia | Baja | Medio | Documentado (ADR-001/002); `budget_transactions_list` y el filtro por referencia permiten detectar; P2 evalúa índice único |
| Dos emisores distintos comparten el mismo número de factura | Baja | Bajo | `allow_duplicate=true` con `warnings`; la decisión final es del usuario |
| El LLM omite `document_ref` y vuelve a la heurística | Media | Medio | Descripción de la tool y `hint` en la respuesta; el flujo documentado pide la referencia cuando el documento la tiene |
| Update pisa cambios concurrentes | Baja | Medio | `dry_run` con `before`/`after`; el flujo pide confirmación; P2 puede agregar `updated_at` como control optimista |
| Borrado accidental | Baja | Alto | `confirm=true` obligatorio, `dry_run` por defecto y soft delete recuperable |
| La migración falla sobre datos existentes | Baja | Alto | Columna nullable con default e índice parcial; prueba sobre copia de producción y `down` verificado |
| `DROP COLUMN` falla porque el índice sigue existiendo | Media (si se omite) | Alto | El `down` ejecuta `DROP INDEX` antes de `DROP COLUMN` |
| El filtro `document_ref` se usa sin índice | Baja | Bajo | Índice parcial `idx_transactions_document_ref`; el plan de consulta se revisa con `EXPLAIN QUERY PLAN` |
| `contract_test.go` no compila por falta de stubs | Alta (si se omite) | Alto | Los 4 stubs de `BudgetAPI` se agregan en la misma fase que el cliente |
| `--check-map` falla por `tests` inexistentes en el manifiesto | Media (si se omite) | Medio | Crear los archivos de test antes de actualizar `impact.json` |
| El cambio en rutas compartidas se interpreta como impacto en 85 tools | Alta (analizador) | Bajo | Declarado en 6.4; sin cambio de comportamiento; tests MCP completos |

---

## 10. Notas y Referencias

- Reglas: `docs/rules/00-index.md`, `10-architecture.md`, `40-data.md`, `50-security.md`, `60-testing.md`, `70-delivery.md`.
- Specs relacionadas: SPEC-093 (módulo presupuesto YNAB), SPEC-094 (vínculo categoría-servicio y `source_bill_id`), SPEC-097 (bot Telegram `/budget_transaction`), SPEC-145 (MCP y compuerta de escritura), SPEC-153 (guardrail de impacto), SPEC-155/159 (precedentes de escritura con `dry_run` y CRUD de líneas), SPEC-163 (toolset de presupuesto base), SPEC-167 (CRUD MCP completo de una entidad).
- Código de referencia: `internal/mcp/tools/budget/{tools,create,list}.go`, `internal/mcp/api/budget.go`, `internal/api/budget_handlers.go`, `internal/services/transaction.go`, `internal/storage/transaction.go`, `internal/models/transaction.go`, `migrations/0036_add_category_service_link.up.sql`, `migrations/0049_credit_cards_limit_currency_bonus_day.down.sql`, `migrations/0063_work_request_evidence_idempotency.up.sql`.
- Documentación: `docs/mcp/tools/budget.md`, `docs/mcp/tools/README.md`, `docs/mcp/security.md`.

---

## 11. Historial de Cambios

| Fecha | Autor | Descripción |
|-------|-------|-------------|
| 2026-11-29 | opencode | Creación inicial de la especificación; delta sobre SPEC-163 para facturas, referencia de documento y CRUD de transacciones |
| 2026-11-29 | opencode | Se incorpora la validación del subagente: migración 0070, preservación de `document_ref` en el `PUT` de la UI, endpoint/tool de lectura por id y descarte de la tool de estado por el efecto de `budget_month_view` |
| 2026-12-02 | opencode | Implementación: la migración pasa a `0071` porque `0070` quedó ocupado por `0070_auto_fuel_logs` (SPEC-175); se actualizan los conteos del catálogo a 82 → 85 tools y el estado a `in_progress` |
| 2026-12-02 | opencode | Preparación para release: estado `pending_release`; implementación y gates locales verificados (build, tests, contrato MCP, impacto, CRUD, migración sobre copia y smoke HTTP/MCP) |
| 2026-12-02 | opencode | Release v0.5.35 + MCP 0.6.11: merge `3019bb28`, bump `ca3e377e`, workflows 46935901699 (app) y 46935904701 (MCP) exitosos, imágenes multi-arch publicadas; issue #179 cerrado |
