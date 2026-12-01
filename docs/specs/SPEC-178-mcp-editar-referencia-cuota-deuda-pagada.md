---
title: "MCP: editar la referencia de pago de una cuota de deuda pagada"
id: "SPEC-178"
status: "released"
author: "opencode"
created: "2026-12-01"
updated: "2026-12-01"
github_issue: 181
release: "2026-12-01: app v0.5.33 (workflow 46664252579); MCP mcp-v0.6.9 (workflow 46664256536); merge d7dd4f1c; bump 6f78fb19; issue #181 cerrado"
---

# MCP: editar la referencia de pago de una cuota de deuda pagada

**ID**: SPEC-178<br>
**Estado**: released<br>
**Autor**: opencode<br>
**Release**: 2026-12-01 — app `v0.5.33` (workflow [46664252579](https://github.com/paulomcnally/p40la-ihost/actions/runs/46664252579)); MCP `mcp-v0.6.9` (workflow [46664256536](https://github.com/paulomcnally/p40la-ihost/actions/runs/46664256536)); merge `d7dd4f1c`; bump `6f78fb19`; issue #181 cerrado<br>
**Creado**: 2026-12-01<br>
**Actualizado**: 2026-12-01

---

## 1. Resumen Ejecutivo

El servidor MCP permite **registrar** el pago de una cuota de deuda con `debt_bills_pay` (SPEC-177) y **listar** cuotas con `debt_bills_list` (SPEC-154), pero no permite **corregir la referencia de pago** de una cuota que ya está pagada. Un usuario pidió por el LLM actualizar la referencia de un pago existente y la única herramienta disponible rechazó la operación porque la cuota ya estaba pagada: el endpoint de pago devuelve `already_paid` y no existe ningún endpoint que edite solo `payment_reference`. La brecha es acotada: **cambiar un campo de texto de un pago ya registrado**, no volver a registrarlo ni revertirlo.

Esta spec agrega la tool MCP `debt_bills_payment_reference_update` y el endpoint mínimo que la sostiene, `PUT /api/debt-bills/{id}/payment-reference`. La tool edita **solo** `payment_reference` de **una** cuota **ya pagada**, no cambia `status` ni `paid_at`, no acepta montos ni archivos, exige compuerta de escritura, previsualiza con `dry_run=true` por defecto y desambigua explícitamente frente a `debt_bills_pay` (registrar un pago) y `bills_pay` (facturas de servicios). No hay migraciones ni cambios de esquema: `debt_bills.payment_reference` ya existe desde `migrations/0024_create_debts_and_debt_bills.up.sql`.

El resultado esperado es que un agente pueda corregir una referencia equivocada o faltante con un flujo verificable (leer → previsualizar → confirmar → escribir), recibiendo errores accionables cuando la cuota no está pagada, la referencia está vacía, es demasiado larga, tiene caracteres de control o de formato bidireccional, ya pertenece a otra cuota o cambió desde la vista previa. Impacto en iHost: nulo; el cliente MCP sigue sin estado, sin caché y sin dependencias nuevas.

---

## 2. Cumplimiento de reglas

Reglas aplicables según `docs/rules/00-index.md`. La spec **no toca frontend, ni rutas de UI, ni el esquema de base de datos**. Las reglas de UI/UX se declaran `N/A` con justificación.

| Regla | Cómo la cumple la spec | Criterio |
|---|---|---|
| `ARCH-STACK` | Solo Go stdlib y el SDK MCP ya usado; sin dependencias nuevas | `CA-ARCH-STACK` |
| `ARCH-FOLDERS` | Tool en `internal/mcp/tools/debts/payment_reference.go`; cliente HTTP en `internal/mcp/api/debts.go`; endpoint en `internal/api/debt_handlers.go` | `CA-ARCH-FOLDERS` |
| `ARCH-LAYERS` | MCP → API HTTP → handler → servicio → storage; **prohibido** SQL desde el MCP o desde el handler | `CA-ARCH-LAYERS` |
| `ARCH-MODULES` | `N/A`: no se crea un módulo nuevo ni se importa storage de otro módulo | — |
| `ARCH-MCP-TOOLS-MAP` | `debt_bills_payment_reference_update` se registra con nombre literal en `mcp.AddTool` y entrada en `docs/mcp/tools/impact.json` | `CA-ARCH-MCP-TOOLS-MAP` |
| `ARCH-GO` | `gofmt`, nombres en inglés en el código, errores centinela y `errors.Is` en el handler, `toolkit.ToolError` en el MCP | `CA-ARCH-GO` |
| `ARCH-IHOST` | Sin caché, sin procesos auxiliares, sin escritura en disco desde el MCP; respuesta ≤ 1 MiB | `CA-ARCH-IHOST` |
| `ARCH-CONFIG` | `N/A`: no cambia `opencode.json` ni la carga de reglas | — |
| `UI-*` (`UI-SELECT`, `UI-NUMBER-INPUT`, `UI-PHONE-INPUT`, `UI-INPUT-TOKENS`, `UI-DARKMODE`, `UI-TOGGLE`, `UI-LIST-PATTERN`, `UI-CREATE-MENU`, `UI-EDIT-LABEL`, `UI-TABS`, `UI-I18N`, `UI-STYLE`, `UI-GUARDRAIL`) | `N/A`: la spec no toca frontend, formularios, componentes ni i18n. La edición desde la UI queda fuera de alcance (§4.3 ADR-007) | — |
| `UX-*` (`UX-BACK`, `UX-MODAL`, `UX-MODAL-CONFIRM`, `UX-DETAIL-ACTIONS`, `UX-DETAIL-READONLY`, `UX-PREREQ`, `UX-EMPTY`, `UX-LOADING`, `UX-FEEDBACK`, `UX-FORMS`) | `N/A`: no se agregan pantallas, rutas, modales ni flujos de UI. La confirmación humana ocurre en el cliente MCP y se documenta en `docs/mcp/security.md` | — |
| `DATA-SQLITE` | `N/A`: no se cambia la configuración de SQLite | — |
| `DATA-MIGRATIONS` | `N/A`: no hay migraciones; `payment_reference` ya existe en `debt_bills` | — |
| `DATA-NO-DROP` | `N/A`: no se ejecuta nada contra `data/app.db` | — |
| `DATA-PRODCOPY` | `N/A`: las pruebas usan fixtures sintéticos y una DB temporal; **prohibido** probar la escritura contra producción (`DATA-PROD-WRITE`) | — |
| `DATA-PROTECTED-SCHEMA` | Se respeta: no se altera el esquema de `debts` / `debt_bills`; solo se actualiza una columna existente de una fila | `CA-DATA-PROTECTED-SCHEMA` |
| `DATA-PROD-WRITE` | `N/A`: la tool nunca se valida escribiendo en producción; QA usa DB temporal | — |
| `DATA-SSH` | `N/A`: no se accede al iHost | — |
| `SEC-NO-PII` | Ejemplos y tests con datos `demo-*`; la tool no devuelve PDFs ni rutas; no se pegan referencias reales en spec, issues ni capturas | `CA-SEC-NO-PII` |
| `SEC-SYNTHETIC` | Ejemplos con `Deuda Demo`, `Banco Demo`, `demo-reference-001`, IDs ficticios | `CA-SEC-SYNTHETIC` |
| `SEC-COMMIT` | `git diff --cached` revisado antes del commit; sin DBs, PDFs, exports ni referencias reales | `CA-SEC-COMMIT` |
| `SEC-HOOKS` | Hooks instalados (`./scripts/install-hooks.sh`); sin `--no-verify` | `CA-SEC-HOOKS` |
| `SEC-INCIDENT` | Si una `payment_reference` real se filtra en logs, issues o capturas, se trata como incidente y se rota/limpia según la regla | `CA-SEC-INCIDENT` |
| `SEC-LOGS` | La auditoría MCP JSONL registra `tool`, `result` y `duration_ms`, **sin argumentos ni resultados**; los `hint` de error nunca incluyen el valor de la referencia | `CA-SEC-LOGS` |
| `SEC-PRODCOPY` | `N/A`: no se generan ni commitean copias de producción | — |
| `TEST-LOCAL` | `go build ./...` y `go test ./...` verdes antes de `pending_release` | `CA-TEST-LOCAL` |
| `TEST-MCP-CONTRACT` | `contracts.json` se actualiza de forma intencional y corren `TestToolContracts` y `TestMCPBackendContract` | `CA-TEST-MCP-CONTRACT` |
| `TEST-SERVER` | Antes de la prueba manual se ejecuta `./scripts/check-server.sh` con el puerto aislado de la spec | `CA-TEST-SERVER` |
| `TEST-KILLALL` | Para detener el server se usa `kill <pid>` del server de la spec (receta R-004); nunca `pkill` ni `killall` sobre procesos ajenos | `CA-TEST-KILLALL` |
| `TEST-TESTUSER` | La prueba manual usa `./scripts/create-test-user.sh` con datos sintéticos | `CA-TEST-TESTUSER` |
| `TEST-USER-FLOW` | Antes de cerrar la spec se pide confirmación explícita al usuario (🤖) | `CA-TEST-USER-FLOW` |
| `TEST-CHECKLIST` | Checklist de `docs/rules/60-testing.md` completa antes de `pending_release` | `CA-TEST-CHECKLIST` |
| `DELIV-WORKTREE` | Trabajo en `../p40la-ihost-spec-178`, rama `feature/SPEC-178`; `check-worktree.sh` pasa | `CA-DELIV-WORKTREE` |
| `DELIV-PARALLEL` | El release publica solo `main`; las ramas ajenas no bloquean | `CA-DELIV-PARALLEL` |
| `DELIV-CONFIRM` | No hay merge a `main` ni push a ramas protegidas sin confirmación | `CA-DELIV-CONFIRM` |
| `DELIV-COMMIT` | Commits `SPEC-178: descripción corta` | `CA-DELIV-COMMIT` |
| `DELIV-RELEASE` | Merge, push, tracker, label y limpieza se ejecutan en el release, no en esta spec | `CA-DELIV-RELEASE` |
| `DELIV-HOOKS` | Hooks activos y sin `--no-verify` | `CA-DELIV-HOOKS` |
| `DELIV-MCP-DOCS` | `docs/mcp/` se actualiza en el mismo commit que el código MCP | `CA-DELIV-MCP-DOCS` |
| `DELIV-MCP-DOCS-SUBAGENT` | La redacción de `docs/mcp/` se delega a un subagente en paralelo y el agente principal la integra | `CA-DELIV-MCP-DOCS-SUBAGENT` |
| `DELIV-MCP-IMPACT` | Sección `## Impacto en tools MCP` completa y `check-mcp-impact.sh --staged --gate` verde | `CA-DELIV-MCP-IMPACT` |
| `DELIV-MCP-IMPACT-SUBAGENT` | Análisis delegado a un subagente `explore`; veredicto en §6.5 | `CA-DELIV-MCP-IMPACT-SUBAGENT` |
| `DELIV-MCP-CRUD` | Subsección `### Cobertura CRUD`: sin entidades CRUD nuevas ni migraciones; `debt_bills` queda fuera de `crud-coverage.json` con justificación (ADR-009) y la edición no reemplaza el CRUD de la entidad | `CA-DELIV-MCP-CRUD` |
| `DELIV-LABELS` | Issue con `spec/draft` → `spec/pending-execution`; sin labels genéricos | `CA-DELIV-LABELS` |
| `DELIV-DOCKER` | Aplica al release del binario MCP y de la app: imágenes multi-arch `amd64`, `arm/v7`, `arm64`; lo ejecuta el agente de release | `CA-DELIV-DOCKER` |
| `DELIV-DEPLOY` | `N/A`: no se despliega al iHost en esta spec; el deploy lo aprueba el usuario | — |

> Las reglas no listadas no aplican porque la spec no toca su dominio.

---

## 3. Requerimientos

### 3.1 Requerimientos Funcionales (P0 - Obligatorios)

1. **REQ-001**: Exponer la tool MCP `debt_bills_payment_reference_update` que actualiza **solo** `payment_reference` de **una** cuota de deuda (`debt_bills`) **ya pagada**, identificada por `debt_id` + `bill_id`.
2. **REQ-002**: La entrada es `debt_id` (integer > 0, obligatorio), `bill_id` (integer > 0, obligatorio), `payment_reference` (string, obligatorio), `expected_reference` (string, opcional; concurrencia optimista) y `dry_run` (boolean, opcional, default `true`).
3. **REQ-003**: La tool **no** cambia `status`, `paid_at`, `amount`, `due_date` ni ningún otro campo de la cuota; **no** acepta monto, PDFs, fecha de pago ni reemplazo del comprobante. Tampoco revierte el pago ni registra uno nuevo.
4. **REQ-004**: Antes de cualquier escritura, la tool consulta `GET /api/debts/{debt_id}/bills` y verifica que `bill_id` exista dentro de esa deuda. Si no existe, devuelve `invalid_bill` y **no** llama al endpoint de edición.
5. **REQ-005**: Si la cuota **no** está pagada (`status != paid`), la tool devuelve `bill_not_paid` con un `hint` que remite a `debt_bills_pay` para registrar el pago y **no** escribe.
6. **REQ-006**: `payment_reference` se recorta (`trim`), no puede quedar vacía tras el recorte, no puede superar 255 caracteres, debe ser UTF-8 válido y no puede contener caracteres de control (`unicode.IsControl`) ni caracteres de control bidireccional (`U+202A..U+202E`, `U+2066..U+2069`). Una referencia inválida devuelve `invalid_reference` sin escribir.
7. **REQ-007**: Con `dry_run=true` (default) la tool **no** escribe: devuelve la vista previa con la referencia actual, la referencia propuesta y el contexto de la cuota (deuda, institución, moneda, cuota, vencimiento, monto, fecha de pago).
8. **REQ-008**: Con `dry_run=false` la tool exige la compuerta de escritura (`P40LA_MCP_ALLOW_WRITES=true`; en HTTP además `P40LA_MCP_REMOTE_WRITES=true`) y, si está habilitada, llama `PUT /api/debt-bills/{bill_id}/payment-reference` con JSON `{"payment_reference":"...","expected_reference":"..."}` y header `X-P40LA-Source: mcp`.
9. **REQ-009**: Si la referencia nueva es idéntica a la actual, la tool devuelve un resultado **no-error** con `updated: false` y `unchanged: true`, y **no** llama al endpoint (mismo patrón que `home_work_request_update`).
10. **REQ-010**: El backend rechaza una referencia que ya pertenece a **otra** cuota no eliminada y devuelve `reference_in_use` (HTTP 409). Se reutiliza la semántica de duplicados de SPEC-127 (`FindByPaymentReference`).
11. **REQ-011**: Si se envía `expected_reference`, el `UPDATE` es condicional (CAS) y, si no coincide con la referencia actual, el backend responde `reference_conflict` (HTTP 409) sin escribir; la tool lo propaga y el `hint` pide releer la cuota, **sin** incluir el valor de la referencia.
12. **REQ-012**: Crear `PUT /api/debt-bills/{id}/payment-reference` con handler en `internal/api/debt_handlers.go`, método de servicio en `internal/services/debt.go`, método de storage en `internal/storage/debt_bill.go` y errores centinela exportados; sin SQL fuera de storage.
13. **REQ-013**: El endpoint mapea errores con `errors.Is` a códigos estables: `invalid_id` (400), `invalid_request` (400), `invalid_reference` (400), `not_found` (404), `bill_not_paid` (409), `reference_in_use` (409), `reference_conflict` (409) e `internal_error` (500).
14. **REQ-014**: Registrar la tool en `docs/mcp/tools/impact.json`, actualizar `docs/mcp/tools/contracts.json` y la documentación de `docs/mcp/` en el mismo commit.
15. **REQ-015**: Cubrir con tests unitarios el `dry_run` por defecto, la ejecución, la compuerta apagada, la cuota inexistente, la cuota no pagada, la referencia vacía, la referencia larga, los caracteres de control y bidi, la referencia duplicada, `expected_reference` distinto y el caso sin cambios.
16. **REQ-016**: Cubrir la cadena real API key → router → handler → servicio → storage → JSON para `debt_bills_payment_reference_update` en `TestMCPBackendContract`, con datos sintéticos, y verificar el header `X-P40LA-Source: mcp` en la ruta nueva.

### 3.2 Requerimientos Funcionales (P1 - Importantes)

1. **REQ-017**: La descripción de la tool desambigua explícitamente: **no registra un pago**, la cuota debe estar pagada, para registrar un pago se usa `debt_bills_pay` y para facturas de servicios se usa `bills_pay`.
2. **REQ-018**: La descripción de `debt_bills_pay` agrega una frase que remite a `debt_bills_payment_reference_update` cuando la cuota ya está pagada y solo se quiere corregir la referencia. La descripción de `bills_pay` no cambia.
3. **REQ-019**: Devolver en el resultado `previous_reference` y `payment_reference` para que el agente pueda mostrar el cambio sin una segunda lectura.
4. **REQ-020**: Devolver `debt_description`, `institution_name`, `currency_code`, `installment_number`, `due_date`, `amount`, `status` y `paid_at` para que el agente identifique la cuota sin otra llamada.
5. **REQ-021**: Documentar el flujo recomendado: `debt_bills_list` → `debt_bills_payment_reference_update` con `dry_run=true` → confirmación humana → `dry_run=false`.

### 3.3 Requerimientos Funcionales (P2 - Deseables)

1. **REQ-022**: Agregar al resultado un campo `message` en español listo para mostrar al usuario (por ejemplo, «Referencia de la cuota 1 de Deuda Demo actualizada»).
2. **REQ-023**: Incluir `had_reference: false` cuando la cuota no tenía referencia previa, para distinguir «corrección» de «alta de referencia faltante».

### 3.4 Requerimientos No Funcionales

- **Rendimiento**: cada llamada resuelve en ≤ 2 requests HTTP (GET de cuotas + PUT de referencia) y ≤ 1 MiB de respuesta.
- **Memoria**: el cliente MCP sigue sin estado; sin cachés ni índices en memoria.
- **Seguridad**: una cuota por llamada; compuerta de escritura; `dry_run` por defecto; sin parámetro de monto, sin archivos y sin cambio de estado.
- **Privacidad**: no se devuelven PDFs ni rutas; la referencia se devuelve tal cual (puede ser una referencia bancaria) y no se registra en la auditoría.
- **Disponibilidad**: si el backend no responde, la tool devuelve `upstream_error` sin efectos.
- **iHost**: sin dependencias nuevas en `go.mod`; sin escritura en disco desde el MCP.

---

## 4. Investigación y Decisiones Técnicas

### 4.1 Contexto investigado

| Fuente | Qué se extrajo |
|---|---|
| `internal/api/routes.go:241-248` | Existe `PUT /api/debt-bills/{id}/pay` y las rutas de documentos; **no** existe endpoint para editar `payment_reference` |
| `internal/api/debt_handlers.go:201-278` | `PayDebtBill` acepta JSON o multipart, exige `paid_at` y mapea errores por comparación de strings; no permite cuotas pagadas |
| `internal/services/debt.go:260-337` | `PayBillWithDocuments` verifica existencia y estado y **rechaza** cuotas pagadas con «la cuota ya está pagada»; **no** valida duplicados de referencia |
| `internal/services/debt.go:341-373` | `SaveDocument` es el patrón de «solo cuota pagada» con relectura y `attachDocumentFlags` |
| `internal/services/document_recognition.go:224-330` | `Confirm` de SPEC-127 actualiza la referencia de una cuota pagada **solo** como parte de asociar un PDF reconocido y valida duplicados con `FindByPaymentReference` |
| `internal/storage/debt_bill.go:121-132` | `FindByPaymentReference` busca la primera cuota no eliminada con la referencia exacta; no filtra por estado ni por referencia vacía |
| `internal/storage/debt_bill.go:202-213` | `Pay` hace `UPDATE ... status='paid', paid_at=?, payment_reference=?`; no hay update parcial |
| `internal/models/debt_bill.go:7-28` | `PaymentReference` es string; `Status`, `PaidAt`, `HasInvoice`, `HasReceipt` completan la cuota |
| `migrations/0024_create_debts_and_debt_bills.up.sql:29-46` | `payment_reference TEXT` nullable; **no** hay índice único (solo `UNIQUE(debt_id, installment_number)`) |
| `internal/mcp/tools/debts/pay.go`, `internal/mcp/tools/debts/debts.go` | Patrón de escritura: `dry_run` default `true`, compuerta, validación de pertenencia y `toolkit.ToolError` |
| `internal/mcp/tools/workrequest/update.go:101-110` | Patrón de edición: `status=unchanged` y **sin escritura** cuando no hay cambios |
| `internal/mcp/api/debts.go:13-49`, `internal/mcp/api/autos.go:27-36` | `DebtBillsAPI` compone `ReadAPI` + `PayDebtBill`; `FullAPI` embebe `DebtBillsAPI` |
| `internal/mcp/tools/toolkitest/fake.go:21-67` | Fake que implementa `api.DebtBillsAPI` con respuestas por ruta |
| `internal/api/mcp_backend_contract_test.go:935-998` | Seed sintético de deuda, lectura de cuotas, pago por MCP y verificación de `source=mcp` |
| `docs/mcp/tools/README.md:8-14` | Convención de nombres: dominio primero y **verbo al final** |
| `docs/mcp/README.md:20`, `docs/mcp/tools/README.md:18`, `docs/mcp/tools/impact.md:84` | Catálogo: **77 tools** (35 lectura / 42 escritura) |
| `docs/mcp/security.md:107,120` | Los argumentos viajan al proveedor del modelo; la auditoría local no los guarda; `payment_reference` es dato financiero |
| Especificación MCP 2026-07-28 | `ToolAnnotations` son *hints*; `destructiveHint` por defecto `true`; human-in-the-loop para operaciones sensibles |
| OWASP LLM06 / ASI02, RFC 9110 §13.1.1 | Mínimo privilegio, confirmación humana, CAS para evitar *lost updates* |
| SPEC-127 | Referencia duplicada y referencia en conflicto se rechazan; el comprobante nunca cambia `status` ni `paid_at` |

### 4.2 Opciones evaluadas

| Opción | Pros | Contras | Decisión |
|---|---|---|---|
| A. Tool nueva `debt_bills_payment_reference_update` + endpoint `PUT /api/debt-bills/{id}/payment-reference` | Intención explícita; no re-registra el pago; validaciones claras; radio de daño mínimo | +1 tool (78), +1 endpoint y dos métodos | ✅ Seleccionada |
| B. Reusar `PUT /api/debt-bills/{id}/pay` con un flag `only_reference` | Sin endpoint nuevo | Mezcla «registrar pago» con «editar referencia»; obliga a reenviar `paid_at`; más fácil pagar dos veces; cambia un contrato congelado | ❌ Rechazada |
| C. Relajar el backend para aceptar `pay` sobre cuotas pagadas | Cero endpoints nuevos | Abre reescrituras y carreras; contradice `already_paid` de SPEC-177 | ❌ Rechazada |
| D. Reutilizar el reconocimiento de documentos (SPEC-127) | Ya actualiza la referencia | Exige un PDF y un reconocimiento previo; puede cambiar monto y fecha; no es una edición puntual | ❌ Rechazada |
| E. Agregar índice único parcial sobre `payment_reference` | Garantía a nivel DB | Prohibido por `DATA-PROTECTED-SCHEMA`; fallaría con duplicados existentes | ❌ Rechazada |
| F. Solo backend HTTP, sin tool MCP | Menos superficie | No cumple el objetivo (capacidad MCP) | ❌ Rechazada |

### 4.3 Decisiones arquitectónicas (ADRs)

**ADR-001: Endpoint dedicado y de un solo campo**
- **Contexto**: el pago es una acción con efecto financiero y el usuario reportó que la tool de pago lo rechazó por estar pagada. Reutilizar el endpoint de pago confunde dos operaciones y multiplica el riesgo.
- **Decisión**: `PUT /api/debt-bills/{id}/payment-reference` actualiza **solo** `payment_reference`, y solo si la cuota está pagada. No acepta `paid_at`, monto ni archivos.
- **Consecuencias**: una ruta más, pero la intención es inequívoca y el endpoint no puede cambiar el estado del pago.

**ADR-002: Referencia obligatoria, normalizada y sin caracteres de control**
- **Contexto**: la referencia se usa para conciliar pagos y detectar duplicados (SPEC-127); un valor vacío o con saltos de línea no es conciliable y puede romper logs o exportaciones.
- **Decisión**: `TrimSpace`, 1..255 caracteres, UTF-8 válido, rechazo de `unicode.IsControl` y de los controles bidireccionales (`U+202A..U+202E`, `U+2066..U+2069`). No se aplica normalización NFC porque requeriría `golang.org/x/text` (dependencia nueva prohibida por `ARCH-IHOST`); se documenta. Borrar la referencia (`""`) queda fuera de alcance.
- **Consecuencias**: el agente debe enviar un valor real; si el usuario quiere vaciar la referencia, se resuelve en una spec posterior.

**ADR-003: Unicidad validada en el servicio, sin índice único**
- **Contexto**: `payment_reference` no tiene índice único; la unicidad se valida hoy en SPEC-127. El alta (`Pay`) **no** valida duplicados, así que la nueva operación será más estricta que el pago.
- **Decisión**: antes de escribir, el servicio consulta `FindByPaymentReference` y rechaza con `reference_in_use` si pertenece a **otra** cuota. La referencia vacía nunca llega a esa consulta porque se rechaza antes.
- **Consecuencias**: existe una asimetría documentada (el pago puede crear duplicados; la edición no). Se acepta para proteger la conciliación y porque el pago ya está liberado (SPEC-177). Alinear el pago queda como deuda técnica documentada en riesgos.

**ADR-004: `expected_reference` opcional con CAS en SQL**
- **Contexto**: el agente lee, previsualiza y luego escribe; entre ambos pasos la referencia podría cambiar (otra sesión MCP o el reconocimiento de documentos de la UI). Un *last-write-wins* silencioso sobre un dato financiero es un incidente, no un detalle cosmético (RFC 9110 §13.1.1).
- **Decisión**: el cuerpo del endpoint acepta `expected_reference` opcional. El storage hace el `UPDATE` condicional (`COALESCE(payment_reference,'') = ?`) y, si `RowsAffected() == 0`, relee y clasifica: no existe → `not_found`; no pagada → `bill_not_paid`; referencia distinta → `reference_conflict`. La tool pasa el campo cuando el cliente lo envía.
- **Consecuencias**: protección atómica sin infraestructura nueva; si el cliente omite el campo, la operación sigue siendo *last-write-wins*, documentado.

**ADR-005: `dry_run` por defecto y compuerta de escritura**
- **Contexto**: toda escritura MCP del proyecto usa `dry_run=true` por defecto y la compuerta `P40LA_MCP_ALLOW_WRITES`.
- **Decisión**: mismo patrón, con vista previa que muestra la referencia actual y la propuesta. Sin cambios → `unchanged` y sin llamada al endpoint (patrón de `home_work_request_update`).
- **Consecuencias**: dos llamadas por edición; a cambio, el usuario confirma el valor exacto antes de sobrescribir.

**ADR-006: Anotaciones conservadoras**
- **Contexto**: la edición sobrescribe un valor existente y no hay historial de la referencia anterior.
- **Decisión**: `readOnlyHint=false`, `destructiveHint=true` (se pierde el valor previo), `idempotentHint=true` (misma entrada → mismo resultado; sin cambios devuelve `unchanged`) y `openWorldHint=false`. Los punteros se setean explícitamente porque el default del SDK para `destructiveHint` y `openWorldHint` es `true`.
- **Consecuencias**: los clientes MCP muestran advertencia; preferible a subestimar el impacto.

**ADR-007: Alcance MCP-only, sin UI en esta ola**
- **Contexto**: el pedido nace del uso del LLM; la UI ya permite fijar la referencia al pagar (SPEC-122) y al reconocer un comprobante (SPEC-127), pero no editarla directamente.
- **Decisión**: esta spec **no** agrega una acción en `DebtBillsPage`. Se documenta como limitación y candidata a spec futura.
- **Consecuencias**: el alcance queda acotado a MCP + endpoint; QA valida por MCP.

**ADR-008: Sin tabla de auditoría nueva**
- **Contexto**: el proyecto no tiene historial por fila de cuotas; la auditoría MCP no guarda argumentos.
- **Decisión**: no se agrega tabla ni historial. `updated_at` registra el momento del cambio y la respuesta devuelve `previous_reference` para que el cliente lo muestre.
- **Consecuencias**: no hay trazabilidad histórica de referencias anteriores; si se necesita, es una spec de datos aparte.

**ADR-009: `crud-coverage.json` no cambia**
- **Contexto**: `debt_bills` no es un agregado CRUD autónomo por MCP: las cuotas nacen, se recalculan y se eliminan con el ciclo de vida de la deuda, y no existen tools (ni endpoints HTTP) de alta o baja individual. El gate `check-mcp-crud-coverage.sh --check-map` exige `create`, `update`, `delete` y `read`/`list` para `kind: "crud"`, y `--staged` solo valida migraciones staged y la presencia de la subsección «Cobertura CRUD».
- **Decisión**: no se modifica `docs/mcp/tools/crud-coverage.json`. La subsección `### Cobertura CRUD` documenta la situación y la limitación. Declarar `kind: "support"` sería válido para el script pero agregaría bookkeeping de migraciones (`0024`, `0030`) sin aportar cobertura real de operaciones.
- **Consecuencias**: queda explícito que la edición de la referencia no completa un CRUD de cuotas. Si el proyecto decide exponer el ciclo de vida completo de cuotas por MCP, se abre una spec propia que declare la entidad `crud` con `create`, `read`/`list`, `update` y `delete`.

---

## 5. Diseño Técnico

### 5.1 Diagrama de arquitectura

```
[Agente / LLM]
      |
      | tools/call debt_bills_payment_reference_update
      v
[internal/mcp/tools/debts/payment_reference.go]
      | 1. GET  /api/debts/{debt_id}/bills                  (ReadAPI)
      | 2. PUT  /api/debt-bills/{bill_id}/payment-reference (DebtBillsAPI)
      v
[internal/mcp/api (cliente HTTP, Bearer API key, X-P40LA-Source: mcp)]
      |
      v
[internal/api] → [internal/services] → [internal/storage] → SQLite
```

### 5.2 Componentes

#### 5.2.1 Tool `debt_bills_payment_reference_update`
- **Responsabilidad**: validar la entrada, leer la cuota, verificar pertenencia y estado, previsualizar o ejecutar la edición y devolver un resultado accionable.
- **Ubicación**: `internal/mcp/tools/debts/payment_reference.go` (nuevo).
- **Interfaz**: `mcp.AddTool` con el nombre literal `debt_bills_payment_reference_update`.
- **Dependencias**: `api.DebtBillsAPI` (compuesta por `ReadAPI` + `PayDebtBill` + `UpdateDebtBillPaymentReference`), `config.Config`, `toolkit`.

#### 5.2.2 Cliente `UpdateDebtBillPaymentReference`
- **Responsabilidad**: `PUT /api/debt-bills/{id}/payment-reference` con JSON y header `X-P40LA-Source: mcp`.
- **Ubicación**: `internal/mcp/api/debts.go` (tipos y método sobre `*Client`).
- **Interfaz**:
  ```go
  type DebtBillsAPI interface {
      ReadAPI
      PayDebtBill(ctx context.Context, billID int64, req DebtBillPayRequest) (*DebtBillPayResult, error)
      UpdateDebtBillPaymentReference(ctx context.Context, billID int64, req DebtBillPaymentReferenceRequest) (*DebtBillPayResult, error)
  }

  type DebtBillPaymentReferenceRequest struct {
      PaymentReference string  `json:"payment_reference"`
      ExpectedReference *string `json:"expected_reference,omitempty"`
  }
  ```
- **Resultado**: reutiliza `DebtBillPayResult`, que ya expone `payment_reference`, `status`, `paid_at` y el contexto de la cuota. **No** se amplía el DTO con `has_invoice`/`has_receipt`: comparte tipo con `debt_bills_pay` y ampliarlo cambiaría su contrato.
- **Integración**: `FullAPI` en `internal/mcp/api/autos.go` no cambia porque ya embebe `DebtBillsAPI`.

#### 5.2.3 Toolset de deudas
- **Responsabilidad**: conservar `debt_bills_list` y `debt_bills_pay` y registrar la tool nueva.
- **Ubicación**: `internal/mcp/tools/debts/debts.go`.
- **Cambios**: se agrega el `mcp.AddTool` con descripción, anotaciones y `title`; el `Toolset` no cambia de firma.

#### 5.2.4 Endpoint `PUT /api/debt-bills/{id}/payment-reference`
- **Responsabilidad**: validar el cuerpo, delegar en el servicio y mapear errores con `errors.Is` a códigos HTTP.
- **Ubicación**: `internal/api/debt_handlers.go` + registro en `internal/api/routes.go` junto a `PUT /api/debt-bills/{id}/pay`.
- **Interfaz**:
  ```go
  type updateDebtBillPaymentReferenceRequest struct {
      PaymentReference  string  `json:"payment_reference"`
      ExpectedReference *string `json:"expected_reference"`
  }
  func (h *DebtHandlers) UpdateDebtBillPaymentReference(w http.ResponseWriter, r *http.Request)
  ```
- **Respuesta 200**: `models.DebtBill` completo (incluye `has_invoice` y `has_receipt` vía `attachDocumentFlags`).

#### 5.2.5 Servicio y storage
- **Servicio**: en `internal/services/debt.go`
  ```go
  func (s *DebtService) UpdateBillPaymentReference(
      ctx context.Context, id int64, reference string, expected *string,
  ) (*models.DebtBill, error)
  ```
  1. `GetByID`; nil → `ErrDebtBillNotFound`.
  2. `status != "paid"` → `ErrDebtBillNotPaid`.
  3. Normaliza y valida (`TrimSpace`, 1..255 runes, UTF-8 válido, sin controles ni bidi) → `ErrPaymentReferenceInvalid`.
  4. Si la referencia actual recortada es igual a la nueva → devuelve la cuota sin escribir.
  5. `FindByPaymentReference`; si pertenece a otra cuota → `ErrPaymentReferenceInUse`.
  6. `debtBills.UpdatePaymentReference(ctx, id, reference, expected)`.
  7. Relee y `attachDocumentFlags` (patrón de `SaveDocument`). **No** llama `FinalizeIfCompleted`.
- **Storage**: en `internal/storage/debt_bill.go`
  ```go
  func (s *DebtBillStorage) UpdatePaymentReference(
      ctx context.Context, id int64, reference string, expected *string,
  ) (*models.DebtBill, error)
  ```
  ```sql
  UPDATE debt_bills
  SET payment_reference = ?, updated_at = CURRENT_TIMESTAMP
  WHERE id = ? AND status = 'paid' AND deleted_at IS NULL
    AND (? IS NULL OR COALESCE(payment_reference, '') = ?)
  ```
  Si `RowsAffected() == 0` → `ErrDebtBillNotPayable` (sentinel existente de `internal/storage/document_recognition.go`); el servicio relee para clasificar `not_found` / `bill_not_paid` / `reference_conflict`.
- **Sentinelas nuevas** (en `internal/services/debt.go`): `ErrDebtBillNotFound`, `ErrDebtBillNotPaid`, `ErrPaymentReferenceInvalid`, `ErrPaymentReferenceInUse`, `ErrPaymentReferenceConflict`.

### 5.3 Modelo de datos

**Sin cambios.** Se reutiliza la tabla `debt_bills` (`migrations/0024_create_debts_and_debt_bills.up.sql`):

| Campo | Uso en la tool |
|---|---|
| `id` | `bill_id` |
| `debt_id` | `debt_id`; validación de pertenencia en el MCP |
| `installment_number`, `due_date`, `amount` | Contexto del resultado |
| `status` | Debe ser `paid`; base de `bill_not_paid` |
| `paid_at` | Se devuelve; **no** se modifica |
| `payment_reference` | Único campo que se modifica |
| `updated_at` | Se actualiza con `CURRENT_TIMESTAMP` |

No hay migración, no hay `ALTER TABLE`, no se toca `debts` ni el esquema protegido (`DATA-PROTECTED-SCHEMA`).

### 5.4 APIs / Contratos

#### Endpoint: `PUT /api/debt-bills/{id}/payment-reference`

**Request**:
```json
{
  "payment_reference": "demo-reference-002",
  "expected_reference": "demo-reference-001"
}
```

| Campo | Tipo | Obligatorio | Regla |
|---|---|---|---|
| `payment_reference` | string | sí | `trim`; 1..255 caracteres; UTF-8 válido; sin controles ni bidi |
| `expected_reference` | string | no | Si se envía, debe coincidir con la referencia actual (CAS) |

**Response 200** (cuota actualizada):
```json
{
  "id": 10,
  "debt_id": 4,
  "debt_description": "Deuda Demo",
  "institution_name": "Banco Demo",
  "currency_code": "NIO",
  "installment_number": 1,
  "due_date": "2026-11-15",
  "amount": 1000.00,
  "status": "paid",
  "paid_at": "2026-11-20T14:30:00Z",
  "payment_reference": "demo-reference-002",
  "has_invoice": false,
  "has_receipt": true
}
```

**Response Error**:
```json
{
  "error": "bill_not_paid",
  "message": "la cuota no está pagada"
}
```

| HTTP | Código | Cuándo |
|---|---|---|
| 400 | `invalid_id` | El `{id}` de la ruta no es un entero |
| 400 | `invalid_request` | JSON inválido o cuerpo ausente |
| 400 | `invalid_reference` | Referencia vacía, > 255 caracteres, UTF-8 inválido, con controles o bidi |
| 404 | `not_found` | La cuota no existe o está eliminada |
| 409 | `bill_not_paid` | La cuota no está pagada |
| 409 | `reference_in_use` | La referencia pertenece a otra cuota |
| 409 | `reference_conflict` | `expected_reference` no coincide con la actual |
| 500 | `internal_error` | Error inesperado de storage |

#### Tool: `debt_bills_payment_reference_update`

**Input**:
```json
{
  "debt_id": 4,
  "bill_id": 10,
  "payment_reference": "demo-reference-002",
  "expected_reference": "demo-reference-001",
  "dry_run": true
}
```

| Campo | Tipo | Obligatorio | Default | Regla |
|---|---|---|---|---|
| `debt_id` | integer | sí | — | > 0 |
| `bill_id` | integer | sí | — | > 0; debe pertenecer a `debt_id` |
| `payment_reference` | string | sí | — | `trim`; 1..255 caracteres; sin controles ni bidi |
| `expected_reference` | string | no | ausente | Si se envía, debe coincidir con la actual |
| `dry_run` | boolean | no | `true` | `false` exige la compuerta de escritura |

**Resultado (vista previa)**:
```json
{
  "dry_run": true,
  "updated": false,
  "unchanged": false,
  "status": "paid",
  "debt_id": 4,
  "bill_id": 10,
  "debt_description": "Deuda Demo",
  "institution_name": "Banco Demo",
  "currency_code": "NIO",
  "installment_number": 1,
  "due_date": "2026-11-15",
  "amount": 1000.00,
  "paid_at": "2026-11-20T14:30:00Z",
  "previous_reference": "demo-reference-001",
  "payment_reference": "demo-reference-002",
  "message": "Vista previa: la referencia de la cuota 1 de Deuda Demo cambiará de demo-reference-001 a demo-reference-002."
}
```

**Resultado (ejecución)**:
```json
{
  "dry_run": false,
  "updated": true,
  "unchanged": false,
  "status": "paid",
  "debt_id": 4,
  "bill_id": 10,
  "installment_number": 1,
  "previous_reference": "demo-reference-001",
  "payment_reference": "demo-reference-002",
  "message": "Referencia de la cuota 1 de Deuda Demo actualizada."
}
```

**Resultado (sin cambios)**:
```json
{
  "dry_run": false,
  "updated": false,
  "unchanged": true,
  "status": "paid",
  "debt_id": 4,
  "bill_id": 10,
  "payment_reference": "demo-reference-002",
  "message": "La cuota 1 de Deuda Demo ya tenía esa referencia."
}
```

**Errores** (`isError=true`):

| Código | Cuándo | `hint` |
|---|---|---|
| `invalid_request` | `debt_id` o `bill_id` ausentes, `0` o negativos; `payment_reference` ausente | «Obtené debt_id y bill_id con debt_bills_list y enviá la referencia nueva.» |
| `invalid_reference` | Vacía tras `trim`, > 255 caracteres, UTF-8 inválido, con controles o bidi | «Usá una referencia de 1 a 255 caracteres, sin saltos de línea ni caracteres de control.» |
| `invalid_bill` | `bill_id` no pertenece a `debt_id` | «Verificá la cuota con debt_bills_list y usá su id.» |
| `bill_not_paid` | La cuota no está pagada | «Solo se edita la referencia de una cuota pagada; para registrar el pago usá debt_bills_pay.» |
| `reference_in_use` | Otra cuota no eliminada ya tiene esa referencia | «Revisá con debt_bills_list qué cuota ya usa esa referencia y corregí la que corresponda.» |
| `reference_conflict` | `expected_reference` no coincide con la actual | «La referencia cambió; releé la cuota con debt_bills_list y volvé a intentar.» |
| `writes_disabled` | `dry_run=false` y la compuerta está apagada | «Definí P40LA_MCP_ALLOW_WRITES=true o repetí con dry_run=true.» |
| `not_found` | El `PUT` devuelve 404 (cuota eliminada entre lectura y edición) | «La cuota ya no existe; actualizá con debt_bills_list.» |
| `auth_failed` | API key inválida, revocada o rotada | «Revisá la API key del MCP.» |
| `upstream_error` | Error de red, timeout o respuesta no interpretable | «Verificá P40LA_BASE_URL y GET /health.» |
| `internal_error` | No se pudo serializar el resultado | — |

### 5.5 Dependencias

- **Internas**: `internal/mcp/api` (cliente y tipos), `internal/mcp/tools/debts` (tools), `internal/mcp/tools/all` (registro), `internal/mcp/tools/toolkit` (helpers), `internal/mcp/config` (compuerta), `internal/api/debt_handlers.go`, `internal/api/routes.go`, `internal/services/debt.go`, `internal/storage/debt_bill.go`, `internal/models/debt_bill.go` (sin cambios).
- **Externas**: ninguna nueva. Se usa el SDK MCP y `net/http` ya presentes.

---

## 6. Impacto en tools MCP

> Obligatorio (`DELIV-MCP-IMPACT`). Análisis con `./scripts/check-mcp-impact.sh --files <archivos>` y validación de un subagente (`DELIV-MCP-IMPACT-SUBAGENT`).

### 6.1 Tool nueva

| Tool | Entrypoint | Endpoints | Contrato |
|---|---|---|---|
| `debt_bills_payment_reference_update` | `internal/mcp/tools/debts/payment_reference.go` | `GET /api/debts/{id}/bills`, `PUT /api/debt-bills/{id}/payment-reference` | Nueva; `dry_run` default `true`; escribe solo con `dry_run=false` y compuerta; `readOnlyHint=false`, `destructiveHint=true`, `idempotentHint=true`, `openWorldHint=false` |

### 6.2 Tools existentes afectadas funcionalmente

| Tool | ¿Afectada? | Motivo | Contrato |
|---|---|---|---|
| `debt_bills_pay` | Sí (descripción) | Se agrega una frase que remite a `debt_bills_payment_reference_update` cuando la cuota ya está pagada y solo se corrige la referencia | Cambia solo la descripción; esquema y anotaciones no cambian |
| `debt_bills_list` | No | Comparte paquete y cliente; su comportamiento no cambia | Sin cambios |
| `bills_pay` | No | La desambiguación se resuelve en la descripción de las tools de deudas; su texto no cambia | Sin cambios |

### 6.3 Ruta compartida y tools reportadas por `shared.affects_all`

El manifiesto declara `internal/api/routes.go`, `internal/mcp/api/`, `internal/mcp/tools/all/` y `internal/models/` en `shared.affects_all`. Como la spec toca `internal/api/routes.go` e `internal/mcp/api/debts.go`, el analizador reporta **las 77 tools existentes** por recompilación del paquete compartido, además de la tool nueva: **78 tools en total**. Una vez declarada la tool en el manifiesto, el gate exige que esta sección mencione cada una:

`alerts_list`, `auto_inspections_delete`, `auto_inspections_ignore`, `auto_inspections_list`, `auto_inspections_update`, `auto_rentals_create`, `auto_rentals_delete`, `auto_rentals_list`, `auto_rentals_update`, `automation_accounts_list`, `automation_runs_list`, `autos_create`, `autos_finance_summary`, `autos_inspection_alerts`, `autos_inspection_register`, `autos_insurance_register`, `autos_list`, `autos_maintenance_register`, `autos_update`, `bank_accounts_create`, `bank_accounts_search`, `bank_accounts_update`, `banks_create`, `bills_by_month`, `bills_generate`, `bills_list`, `bills_pay`, `bills_projection`, `bills_summary`, `budget_accounts_list`, `budget_categories_list`, `budget_month_view`, `budget_transactions_create`, `budget_transactions_list`, `credit_card_statements_get`, `credit_card_statements_list`, `credit_cards_create`, `credit_cards_search`, `credit_cards_update`, `debt_bills_list`, `debt_bills_pay`, `debt_bills_payment_reference_update`, `entities_search`, `home_maintenance_create`, `home_maintenance_get`, `home_maintenance_item_delete`, `home_maintenance_item_move`, `home_maintenance_item_update`, `home_maintenance_labor_register`, `home_maintenance_list`, `home_maintenance_supplies_register`, `home_maintenance_update`, `home_work_request_attachment_add`, `home_work_request_attachment_delete`, `home_work_request_attachment_list`, `home_work_request_attachment_upload_link`, `home_work_request_convert`, `home_work_request_create`, `home_work_request_get`, `home_work_request_list`, `home_work_request_status`, `home_work_request_update`, `homes_create`, `homes_update`, `institutions_create`, `institutions_delete`, `institutions_update`, `pension_catalogs_list`, `pension_month_summary`, `rental_home_status`, `rental_lease_get`, `rental_leases_list`, `rental_portfolio_summary`, `services_create`, `services_delete`, `services_get`, `services_update`, `settings_status`.

**Impacto real**: nulo en el comportamiento de esas 77 tools; solo se recompila el paquete `internal/mcp/api`, se agrega una ruta en `internal/api/routes.go` y se actualiza el golden de contratos. La única excepción funcional es la descripción de `debt_bills_pay` (§6.2).

### 6.4 Contrato y tests

- `docs/mcp/tools/impact.json`: agregar `debt_bills_payment_reference_update` con:
  - `docs`: `docs/mcp/tools/debts.md`
  - `entrypoints`: `internal/mcp/tools/debts/payment_reference.go`
  - `dependencies`: `internal/mcp/tools/debts/debts.go`, `internal/mcp/tools/debts/pay.go` (helpers `listBills`, `findBill` y `maxPaymentReference`), `internal/mcp/api/debts.go`, `internal/mcp/api/reads.go`, `internal/mcp/api/autos.go`, `internal/mcp/api/client.go`, `internal/mcp/config/config.go`, `internal/mcp/tools/toolkit/toolkit.go`, `internal/mcp/tools/toolkit/read.go`, `internal/api/debt_handlers.go`, `internal/api/routes.go`, `internal/services/debt.go`, `internal/storage/debt_bill.go`, `internal/models/debt_bill.go`
  - `endpoints`: `PUT /api/debt-bills/{id}/payment-reference`, `GET /api/debts/{id}/bills`
  - `tests`: `internal/mcp/tools/debts/payment_reference_test.go`, `internal/mcp/tools/debts/debts_test.go`, `internal/mcp/api/debts_test.go`, `internal/mcp/tools/all/contract_test.go`, `internal/api/mcp_backend_contract_test.go`
  - Crear `internal/mcp/tools/debts/payment_reference.go` antes de correr `--check-map`; el manifiesto exige que las rutas existan.
- `docs/mcp/tools/contracts.json`: regenerar con
  ```bash
  go test ./internal/mcp/tools/all -run TestToolContracts -update-contracts
  ```
  Revisar el diff: tool nueva + descripción actualizada de `debt_bills_pay`. El golden pasa de 77 a 78 tools (35 lectura / 43 escritura).
- `internal/mcp/tools/all/contract_test.go`: `contractAPI` debe implementar el método nuevo (stub que devuelve `&api.DebtBillPayResult{}`).
- `internal/mcp/tools/toolkitest/fake.go`: agregar el método nuevo al fake, con respuestas por cuota y registro de la última petición, sin romper `PayDebtBill` ni las tools de lectura.
- `internal/mcp/tools/debts/pay_test.go`: el `raceFake` local implementa `api.DebtBillsAPI`; agregarle el método nuevo o `go test ./internal/mcp/...` no compila.
- `internal/api/mcp_backend_contract_test.go`: extender el bloque de deudas (~935-998). Tras pagar la primera cuota con `demo-reference-001`, llamar `UpdateDebtBillPaymentReference` con `demo-reference-002`, verificar `payment_reference` nueva, `status=paid` y `paid_at` sin cambios, y la persistencia en SQLite. **Ajustar el capturador de las líneas 162-164**: hoy `debtPaySource` se sobreescribe con cualquier `PUT /api/debt-bills/*`; separar la captura por ruta (`/pay` vs `/payment-reference`) para que la evidencia siga siendo específica. Verificar también que editar una cuota pendiente devuelve `bill_not_paid`.

- Tests nuevos:
  - `internal/storage/debt_bill_test.go`: update efectivo, `status`/`paid_at` intactos, cuota eliminada, CAS con `expected` distinto, `RowsAffected()==0`.
  - `internal/services/debt_reference_test.go`: inexistente, no pagada, vacía, larga, control/bidi, duplicada, sin cambios, CAS.
  - `internal/api/debt_reference_test.go`: handler directo con `SetPathValue` y DB temporal; códigos HTTP y cuerpo completo.
  - `internal/mcp/tools/debts/payment_reference_test.go`: `dry_run` default, preview, ejecución, compuerta, cuota ajena, no pagada, `unchanged`, duplicada, conflicto, trim y límite.
  - `internal/mcp/api/debts_test.go`: método, ruta, cuerpo, header `X-P40LA-Source: mcp` y decodificación.
- Comandos:
  ```bash
  go test ./internal/mcp/...
  go test ./internal/api -run TestMCPBackendContract
  ./scripts/check-mcp-impact.sh --staged --gate
  ./scripts/check-mcp-docs.sh --staged
  ./scripts/check-mcp-crud-coverage.sh --staged
  ```

**Documentación a actualizar en el mismo commit** (`DELIV-MCP-DOCS`; redacción delegada a un subagente por `DELIV-MCP-DOCS-SUBAGENT`):

| Archivo | Cambio |
|---|---|
| `docs/mcp/tools/debts.md` | «dos tools» → tres; nueva sección con entrada, salida, errores y reglas; aclarar que editar la referencia ≠ pagar y ≠ facturas de servicios |
| `docs/mcp/tools/README.md` | Conteo 77 → 78 y 42 → 43; fila en la tabla; anotaciones; corregir «`debt_bills_pay` es la única escritura del toolset de deudas» |
| `docs/mcp/README.md` | Conteo 77 → 78 y 42 → 43; subsección de la tool nueva |
| `docs/mcp/tools/impact.md` | Conteo 77 → 78 y la salida de ejemplo de `--check-map` |
| `docs/mcp/security.md` | Compuerta de escritura, confirmación humana, datos que viajan al proveedor (`expected_reference` incluido) y privacidad de `payment_reference` |
| `docs/mcp/configuration.md` | Compuerta `P40LA_MCP_ALLOW_WRITES`, lista de tools con `dry_run` y ejemplo de `writes_disabled` |

`docs/specs/README.md` (tracker) se actualiza **solo en el release**, no en el commit de implementación (`DELIV-RELEASE`).

### 6.5 Cobertura CRUD

**Sin entidades CRUD nuevas ni migraciones.** `debt_bills` ya existe y esta spec solo agrega una edición acotada de `payment_reference` sobre una cuota pagada; no crea ni elimina cuotas ni reemplaza el CRUD de la entidad. Por eso `docs/mcp/tools/crud-coverage.json` **no cambia** (ADR-009), igual que en el precedente de SPEC-177.

| Entidad | Estado en MCP | Tools existentes | Cubierto por esta spec |
|---|---|---|---|
| `debt_bills` | Cuotas administradas por el ciclo de vida de `debts`; sin alta/baja individual por MCP ni por HTTP | `debt_bills_list` (lectura), `debt_bills_pay` (acción de pago) | `debt_bills_payment_reference_update` (edición de un campo) |

**Por qué no se declara `kind: "crud"`**: el validador exige `create`, `update`, `delete` y `read`/`list` apuntando a tools existentes; `debt_bills` no tiene tools de alta ni baja y crearlas excede el pedido. **Por qué no se declara `kind: "support"`**: sería válido para el script, pero agregaría bookkeeping de las migraciones `0024`/`0030` sin aportar cobertura de operaciones. Si el proyecto decide exponer el ciclo de vida completo de cuotas por MCP, se abre una spec propia que declare la entidad `crud` con las cinco operaciones.

**Validación subagente**: `explore` — sesión `ses_dce36f94cffeMAdHgzALfuOQR4` — veredicto: **viable con ajustes**. Sin migraciones ni cambios de esquema; tocar `internal/api/routes.go` e `internal/mcp/api/` hace que `shared.affects_all` reporte las 77 tools existentes, por lo que la spec debe nombrar las 78 (incluida la nueva) y así lo hace §6.3; el manifiesto `impact.json`, el golden `contracts.json`, `docs/mcp/` (incluido `configuration.md`) y los stubs `contractAPI`, `toolkitest.Fake` y `raceFake` de `pay_test.go` deben actualizarse en el mismo ciclo; `crud-coverage.json` queda sin cambios con la justificación anterior; el nombre definitivo es `debt_bills_payment_reference_update` (verbo al final).

**Manifest**: `docs/mcp/tools/impact.json`
**Contrato**: `docs/mcp/tools/contracts.json`

---

## 7. Criterios de Aceptación

### 7.1 Funcionales

- [ ] **CA-001**: `debt_bills_payment_reference_update` aparece en `tools/list` con `readOnlyHint=false`, `destructiveHint=true`, `idempotentHint=true` y `openWorldHint=false`.
- [ ] **CA-002**: Sin `dry_run`, la tool se comporta como `dry_run=true`, devuelve `updated=false` y no escribe.
- [ ] **CA-003**: Con `dry_run=false` y `P40LA_MCP_ALLOW_WRITES=true` (stdio), la tool llama `PUT /api/debt-bills/{bill_id}/payment-reference` con `{"payment_reference":"..."}`, devuelve `updated=true` y la referencia nueva.
- [ ] **CA-004**: Con `dry_run=false` y la compuerta apagada devuelve `writes_disabled` y **no** llama al endpoint.
- [ ] **CA-005**: Si `bill_id` no pertenece a `debt_id`, devuelve `invalid_bill` y no escribe.
- [ ] **CA-006**: Si la cuota no está pagada, devuelve `bill_not_paid` con `hint` que remite a `debt_bills_pay` y no escribe.
- [ ] **CA-007**: Una referencia vacía, con solo espacios, con más de 255 caracteres, con caracteres de control o con bidi devuelve `invalid_reference` y no escribe.
- [ ] **CA-008**: La referencia se recorta (`trim`) antes de validar, comparar y escribir.
- [ ] **CA-009**: Si la referencia ya pertenece a otra cuota no eliminada, devuelve `reference_in_use` y no escribe.
- [ ] **CA-010**: Si `expected_reference` no coincide con la referencia actual, devuelve `reference_conflict` y no escribe; el `hint` no incluye el valor.
- [ ] **CA-011**: Si la referencia nueva es igual a la actual, devuelve `updated=false`, `unchanged=true` y no escribe.
- [ ] **CA-012**: La edición **no** cambia `status`, `paid_at`, `amount` ni `due_date`; se verifica en la respuesta y en la DB temporal.
- [ ] **CA-013**: El resultado incluye `previous_reference`, `payment_reference`, `debt_description`, `institution_name`, `currency_code`, `installment_number`, `due_date`, `amount`, `status` y `paid_at`.
- [ ] **CA-014**: La descripción de la tool dice que no registra pagos, que la cuota debe estar pagada y remite a `debt_bills_pay` y a `bills_pay`; la de `debt_bills_pay` remite a `debt_bills_payment_reference_update`.
- [ ] **CA-015**: El cliente envía `X-P40LA-Source: mcp` en el `PUT` y el test del cliente lo verifica.
- [ ] **CA-016**: `PUT /api/debt-bills/{id}/payment-reference` responde 400 `invalid_reference`, 404 `not_found`, 409 `bill_not_paid`, 409 `reference_in_use` y 409 `reference_conflict` en los casos correspondientes.
- [ ] **CA-017**: `go test ./internal/mcp/...`, `go test ./internal/api -run TestMCPBackendContract` y `go test ./internal/mcp/tools/all -run TestToolContracts` pasan con el golden actualizado.

### 7.2 No funcionales

- [ ] **CA-NF-001**: La ejecución hace como máximo 2 requests HTTP y la respuesta no supera 1 MiB.
- [ ] **CA-NF-002**: No se agregan dependencias a `go.mod` ni se escribe en disco desde el MCP.
- [ ] **CA-NF-003**: La tool no devuelve PDFs, rutas ni `invoice_file`/`receipt_file`; la auditoría no guarda argumentos ni la referencia.
- [ ] **CA-NF-004**: `go build ./...`, `go test ./...`, `./scripts/check-mcp-impact.sh --staged --gate`, `./scripts/check-mcp-docs.sh --staged` y `./scripts/check-mcp-crud-coverage.sh --staged` pasan.
- [ ] **CA-NF-005**: La edición funciona en una DB temporal con recursos del iHost y no requiere migraciones.

### 7.3 Testing

- **Unit tests (MCP)**: `dry_run` por defecto, vista previa, ejecución, compuerta, IDs inválidos, cuota no pagada, cuota ajena, referencia vacía/larga/control/bidi, duplicada, `expected_reference` distinto, sin cambios y mapeo de errores.
- **Unit tests (cliente HTTP)**: método, ruta, cuerpo, header `X-P40LA-Source` y decodificación con `httptest`.
- **Unit tests (servicio/storage)**: validaciones, duplicado, no pagada, inexistente, sin cambios, CAS con `RowsAffected()==0` y actualización efectiva.
- **Unit tests (handler)**: códigos HTTP por cada error del servicio.
- **Integration tests**: `TestMCPBackendContract` con deuda y cuotas sintéticas; `TestToolContracts` con el golden actualizado.
- **E2E manual**: server local aislado (receta R-004: puerto `8166`, `DATA_DIR=/tmp/p40la-dev-SPEC-178-data`, detener con `kill` del PID propio), usuario de prueba, MCP por stdio: crear una deuda de 2 cuotas sintéticas, pagar una con `debt_bills_pay`, ejecutar `debt_bills_payment_reference_update` con `dry_run=true`, confirmar, ejecutar con `dry_run=false`, verificar con `debt_bills_list` que la cuota sigue `paid` con la misma fecha y la referencia nueva.
- **Carga/Performance**: no aplica; una cuota por llamada y respuesta acotada.

---

## 8. Plan de Implementación

### 8.1 Fases

| Fase | Descripción | Estimación | Dependencias |
|---|---|---|---|
| 1 | Storage + servicio + handler + ruta; sentinelas y tests de backend | 1 día | Ninguna |
| 2 | Cliente `internal/mcp/api/debts.go`, tipos e integración; test del cliente | 0.5 día | Fase 1 |
| 3 | Tool `debt_bills_payment_reference_update`, descripción de `debt_bills_pay`, fake, stubs y tests MCP | 1 día | Fase 2 |
| 4 | `TestMCPBackendContract`, golden de contratos, manifiesto de impacto y CRUD | 0.5 día | Fase 3 |
| 5 | Documentación `docs/mcp/` (subagente), verificación local y handoff | 0.5 día | Fases 3–4 |

### 8.2 Milestones

1. **MVP**: endpoint y tool funcionales con `dry_run`, compuerta, validación de estado y tests unitarios.
2. **V1.0**: contrato congelado, documentación actualizada, backend contract test y gates MCP verdes.

---

## 9. Riesgos y Mitigaciones

| Riesgo | Probabilidad | Impacto | Mitigación |
|---|---|---|---|
| El LLM usa la tool para «pagar» en lugar de `debt_bills_pay` | Media | Medio | Descripción explícita: la cuota debe estar pagada; `bill_not_paid` remite a `debt_bills_pay`; nombres distintos |
| El LLM confunde cuota de deuda con factura de servicio | Media | Medio | Descripción con exclusión explícita y remisión a `bills_pay`; `debt_id` + `bill_id` obligatorios |
| Se sobrescribe una referencia buena con un valor erróneo | Media | Alto | `dry_run=true` por defecto, vista previa con `previous_reference`, confirmación humana y compuerta |
| Carrera entre lectura y escritura (otra sesión o reconocimiento de documentos) | Baja | Medio | CAS con `expected_reference` y `reference_conflict`; el `hint` pide releer sin exponer el valor |
| Referencia duplicada entre cuotas | Media | Medio | Validación en el servicio con `FindByPaymentReference` y código `reference_in_use` |
| Asimetría: el pago (`debt_bills_pay`) aún permite duplicados | Media | Bajo | Documentada en ADR-003; alinear el alta queda como deuda técnica en una spec posterior |
| Carrera entre la validación de duplicados y el `UPDATE` | Baja | Bajo | Documentada en ADR-003; app mono-usuario y escritura por MCP; un índice único queda para una spec de datos |
| Referencia real en logs, issues o capturas | Baja | Medio | La auditoría MCP no registra argumentos; `SEC-LOGS`; los `hint` no incluyen el valor |
| Cambios en `internal/mcp/api/` marcan las 78 tools en el gate | Alta | Bajo | Se declaran todas en §6.3; el impacto real es nulo salvo `debt_bills_pay` |
| Conflictos con SPEC-175/176 en `contracts.json` y conteos de docs | Alta | Bajo | No crear migración; recalcular conteos y regenerar el golden en el orden real de release (`DELIV-PARALLEL`) |
| El release publica imagen de app y de MCP por tocar backend y MCP | Alta | Bajo | Esperado: cambia runtime de app (endpoint) y de MCP (tool); el release lo planifica |
| Sin edición desde la UI | Media | Bajo | Documentado como limitación (ADR-007); la UI permite fijar la referencia al pagar o al reconocer un comprobante |

---

## 10. Notas y Referencias

- Reglas: `docs/rules/00-index.md`, `10-architecture.md`, `40-data.md`, `50-security.md`, `60-testing.md`, `70-delivery.md`.
- Precedentes: SPEC-177 (tool de pago de cuotas), SPEC-154 (`debt_bills_list`), SPEC-127 (referencia duplicada y asociación de comprobantes), SPEC-128 (referencia visible), SPEC-155/159 (tools de escritura con `dry_run`), SPEC-174 (patrón `unchanged` en updates).
- Código relevante: `internal/api/routes.go`, `internal/api/debt_handlers.go`, `internal/services/debt.go`, `internal/services/document_recognition.go`, `internal/storage/debt_bill.go`, `internal/models/debt_bill.go`, `internal/mcp/api/debts.go`, `internal/mcp/tools/debts/pay.go`, `internal/mcp/tools/debts/debts.go`, `internal/mcp/tools/debts/pay_test.go` (`raceFake`), `internal/mcp/tools/workrequest/update.go`, `internal/mcp/tools/all/contract_test.go`, `internal/mcp/tools/toolkitest/fake.go`, `internal/api/mcp_backend_contract_test.go`.
- Documentación MCP: `docs/mcp/tools/debts.md`, `docs/mcp/tools/README.md`, `docs/mcp/README.md`, `docs/mcp/tools/impact.md`, `docs/mcp/security.md`, `docs/mcp/configuration.md`.
- Especificación MCP (tools y anotaciones): <https://modelcontextprotocol.io/specification/2026-07-28/server/tools>.
- RFC 9110 §13.1.1 (If-Match / lost update): <https://www.rfc-editor.org/rfc/rfc9110.html#section-13.1.1>.
- OWASP LLM06 Excessive Agency: <https://genai.owasp.org/llmrisk/llm062025-excessive-agency/>.
- OWASP ASI02 Tool Misuse: <https://genai.owasp.org/agentic-applications-2026/asi02-tool-misuse-and-exploitation/>.

---

## 11. Historial de Cambios

| Fecha | Autor | Descripción |
|---|---|---|
| 2026-12-01 | opencode | Creación inicial de la especificación |
| 2026-12-01 | opencode | Spec lista para implementar: estado `pending_execution`, issue GitHub #181. Validación de impacto MCP con subagente `explore` (78 tools declaradas), 77→78 tools en docs y golden, `crud-coverage.json` sin cambios con justificación |
| 2026-12-01 | opencode (Developer) | Implementación completa: storage + servicio + handler + ruta, cliente MCP, tool `debt_bills_payment_reference_update`, manifiesto `impact.json`, golden `contracts.json` (78 tools) y `docs/mcp/` (redactado por subagente). Estado `in_progress`; tests unitarios y de contrato verdes. Se corrigió además una prueba ajena dependiente de la fecha (`TestGenerateBillsHandlerErrors`), que fallaba con cualquier cambio a partir de 2026-12; se documenta en el handoff |
| 2026-12-01 | DevOps | QA aprobado (22/22 criterios, AGE-82) y Security aprobado sin hallazgos bloqueantes (AGE-84). Estado `pending_release`, listo para merge y release |
| 2026-12-01 | DevOps (fábrica) | Release: merge `d7dd4f1c`; app `v0.5.33` (workflow `46664252579`) y MCP `mcp-v0.6.9` (workflow `46664256536`) multi-arch; bump `6f78fb19`; Tailscale sin cambios; issue #181 cerrado; worktree y rama liberados. |
