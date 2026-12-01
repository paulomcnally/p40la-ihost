---
title: "MCP: registrar el pago de cuotas de deuda"
id: "SPEC-177"
status: "released"
author: "opencode"
created: "2026-11-30"
updated: "2026-11-30"
github_issue: 180
release: "2026-11-30: app v0.5.32 (workflow 46575985268); MCP mcp-v0.6.8 (workflow 46575988999); merge 0ea2321e; bump a0bd08a5; hotfix release.sh 2d883b94; issue #180 cerrado"
---

# MCP: registrar el pago de cuotas de deuda

**ID**: SPEC-177<br>
**Estado**: released<br>
**Autor**: opencode<br>
**Release**: 2026-11-30 — app `v0.5.32` (workflow [46575985268](https://github.com/paulomcnally/p40la-ihost/actions/runs/46575985268)); MCP `mcp-v0.6.8` (workflow [46575988999](https://github.com/paulomcnally/p40la-ihost/actions/runs/46575988999)); merge `0ea2321e`; bump `a0bd08a5`; hotfix `release.sh` `2d883b94`; issue #180 cerrado<br>
**Creado**: 2026-11-30<br>
**Actualizado**: 2026-11-30

---

## 1. Resumen Ejecutivo

El servidor MCP de p40la-ihost permite **consultar** cuotas de deuda con `debt_bills_list`, pero no marcarlas como pagadas. Un agente puede identificar la cuota correcta y, aun así, no tiene una tool para registrar el pago: la única tool de pago existente, `bills_pay`, corresponde a **facturas de servicios** (`bills`), no a cuotas de deuda (`debt_bills`). Esta spec agrega `debt_bills_pay`, una tool de escritura acotada a **una cuota por llamada**, con `dry_run` activado por defecto, compuerta de escritura, validación de pertenencia y fecha, y una descripción que desambigua explícitamente ambos conceptos.

La implementación **no toca backend, ni migraciones, ni esquema**: reutiliza el endpoint existente `PUT /api/debt-bills/{id}/pay` y el endpoint de lectura `GET /api/debts/{id}/bills`. El trabajo se concentra en el cliente MCP, la tool, los manifiestos (`impact.json`, `contracts.json`), la documentación y los tests.

El resultado esperado es que un LLM pueda registrar el pago de una cuota de deuda con datos verificables (deuda, cuota, vencimiento, monto y moneda), previsualizar antes de escribir y recibir errores accionables cuando la cuota ya está pagada, no pertenece a la deuda o la fecha es inválida. Impacto en iHost: nulo; el cliente MCP sigue sin estado y sin dependencias nuevas.

---

## 2. Cumplimiento de reglas

Reglas aplicables según `docs/rules/00-index.md`. La spec **no toca frontend, ni rutas de UI, ni esquema de base de datos, ni backend**. Las reglas de UI/UX se declaran `N/A` con justificación.

| Regla | Cómo la cumple la spec | Criterio |
|---|---|---|
| `ARCH-STACK` | Solo Go stdlib y el SDK MCP ya usado; sin dependencias nuevas | `CA-ARCH-STACK` |
| `ARCH-FOLDERS` | Tool en `internal/mcp/tools/debts/`; cliente HTTP en `internal/mcp/api/` | `CA-ARCH-FOLDERS` |
| `ARCH-LAYERS` | MCP → API HTTP → handler → servicio → storage; **prohibido** SQL desde el MCP | `CA-ARCH-LAYERS` |
| `ARCH-MODULES` | `N/A`: no se crea un módulo nuevo ni se importa storage de otro módulo | — |
| `ARCH-MCP-TOOLS-MAP` | `debt_bills_pay` se registra con nombre literal y entrada en `docs/mcp/tools/impact.json` | `CA-ARCH-MCP-TOOLS-MAP` |
| `ARCH-GO` | `gofmt`, nombres en inglés en el código, errores explícitos con `toolkit.ToolError` | `CA-ARCH-GO` |
| `ARCH-IHOST` | Sin caché, sin procesos auxiliares, sin escritura en disco desde el MCP; respuesta ≤ 1 MiB | `CA-ARCH-IHOST` |
| `ARCH-CONFIG` | `N/A`: no cambia `opencode.json` ni la carga de reglas | — |
| `UI-SELECT`, `UI-NUMBER-INPUT`, `UI-PHONE-INPUT`, `UI-INPUT-TOKENS`, `UI-DARKMODE`, `UI-TOGGLE`, `UI-LIST-PATTERN`, `UI-CREATE-MENU`, `UI-EDIT-LABEL`, `UI-TABS`, `UI-I18N`, `UI-STYLE`, `UI-GUARDRAIL` | `N/A`: la spec no toca frontend, formularios, componentes ni i18n | — |
| `UX-BACK`, `UX-MODAL`, `UX-MODAL-CONFIRM`, `UX-DETAIL-ACTIONS`, `UX-DETAIL-READONLY`, `UX-PREREQ`, `UX-EMPTY`, `UX-LOADING`, `UX-FEEDBACK`, `UX-FORMS` | `N/A`: la spec no agrega pantallas, rutas, modales ni flujos de UI. La confirmación humana ocurre en el cliente MCP y se documenta en `docs/mcp/security.md` | — |
| `DATA-SQLITE` | `N/A`: no se cambia la configuración de SQLite | — |
| `DATA-MIGRATIONS` | `N/A`: no hay migraciones; se reutiliza el esquema existente | — |
| `DATA-NO-DROP` | `N/A`: no se ejecuta nada contra `data/app.db` | — |
| `DATA-PRODCOPY` | `N/A`: las pruebas usan fixtures sintéticos y una DB temporal; no dependen de datos de producción. Prohibido validar el pago contra producción (`DATA-PROD-WRITE`) | — |
| `DATA-PROTECTED-SCHEMA` | `N/A`: no se modifica `debts` / `debt_bills`; solo se usa el `UPDATE` de pago existente | — |
| `DATA-PROD-WRITE` | `N/A`: la tool nunca se prueba con escrituras en producción; QA usa DB temporal | — |
| `DATA-SSH` | `N/A`: no se accede al iHost en esta spec | — |
| `SEC-NO-PII` | Ejemplos y tests con datos `demo-*`; la tool no expone PDFs ni rutas; no se pegan datos reales | `CA-SEC-NO-PII` |
| `SEC-SYNTHETIC` | Todos los ejemplos usan `Deuda Demo`, `Banco Demo`, `demo-reference-001`, IDs ficticios | `CA-SEC-SYNTHETIC` |
| `SEC-COMMIT` | `git diff --cached` revisado antes del commit; sin DBs, PDFs ni exports | `CA-SEC-COMMIT` |
| `SEC-HOOKS` | Hooks instalados (`./scripts/install-hooks.sh`); sin `--no-verify` | `CA-SEC-HOOKS` |
| `SEC-INCIDENT` | Si una `payment_reference` real se filtra en logs/capturas, se trata como incidente y se rota/limpia según la regla | `CA-SEC-INCIDENT` |
| `SEC-LOGS` | La auditoría MCP registra tool/resultado/duración, no argumentos ni montos; la doc advierte que `payment_reference` no se loguea | `CA-SEC-LOGS` |
| `SEC-PRODCOPY` | `N/A`: no se generan ni commitean copias de producción | — |
| `TEST-LOCAL` | `go build ./...` y `go test ./...` verdes antes de `pending_release` | `CA-TEST-LOCAL` |
| `TEST-MCP-CONTRACT` | Se actualiza `contracts.json` de forma intencional y corren `TestToolContracts` y `TestMCPBackendContract` | `CA-TEST-MCP-CONTRACT` |
| `TEST-SERVER` | Antes de la prueba manual se ejecuta `./scripts/check-server.sh` | `CA-TEST-SERVER` |
| `TEST-KILLALL` | Si hay que detener el server, se usa `killall`, nunca `pkill` | `CA-TEST-KILLALL` |
| `TEST-TESTUSER` | La prueba manual usa `./scripts/create-test-user.sh` con datos sintéticos | `CA-TEST-TESTUSER` |
| `TEST-USER-FLOW` | Antes de cerrar la spec se pide confirmación explícita al usuario (🤖) | `CA-TEST-USER-FLOW` |
| `TEST-CHECKLIST` | Checklist de `docs/rules/60-testing.md` completa antes de `pending_release` | `CA-TEST-CHECKLIST` |
| `DELIV-WORKTREE` | Trabajo en `../p40la-ihost-spec-177`, rama `feature/SPEC-177`; `check-worktree.sh` pasa | `CA-DELIV-WORKTREE` |
| `DELIV-PARALLEL` | El release publica solo `main`; las ramas ajenas no bloquean | `CA-DELIV-PARALLEL` |
| `DELIV-CONFIRM` | No hay merge a `main` ni push a ramas protegidas sin confirmación | `CA-DELIV-CONFIRM` |
| `DELIV-COMMIT` | Commits `SPEC-177: descripción corta` | `CA-DELIV-COMMIT` |
| `DELIV-RELEASE` | Merge, push, tracker, label y limpieza se ejecutan en el release, no en esta spec | `CA-DELIV-RELEASE` |
| `DELIV-HOOKS` | Hooks activos y sin `--no-verify` | `CA-DELIV-HOOKS` |
| `DELIV-MCP-DOCS` | `docs/mcp/` se actualiza en el mismo commit que el código MCP | `CA-DELIV-MCP-DOCS` |
| `DELIV-MCP-DOCS-SUBAGENT` | La redacción de `docs/mcp/` se delega a un subagente en paralelo | `CA-DELIV-MCP-DOCS-SUBAGENT` |
| `DELIV-MCP-IMPACT` | Sección `## Impacto en tools MCP` completa y `check-mcp-impact.sh --staged --gate` verde | `CA-DELIV-MCP-IMPACT` |
| `DELIV-MCP-IMPACT-SUBAGENT` | Análisis delegado a un subagente `explore`; veredicto en la sección 6 | `CA-DELIV-MCP-IMPACT-SUBAGENT` |
| `DELIV-MCP-CRUD` | Subsección `### Cobertura CRUD`: no hay entidades CRUD ni migraciones nuevas; solo una acción de pago sobre `debt_bills` | `CA-DELIV-MCP-CRUD` |
| `DELIV-LABELS` | Issue con `spec/draft` → `spec/pending-execution`; sin labels genéricos | `CA-DELIV-LABELS` |
| `DELIV-DOCKER` | Aplica al release del binario MCP: imagen multi-arch `amd64`, `arm/v7`, `arm64`; lo ejecuta el agente de release | `CA-DELIV-DOCKER` |
| `DELIV-DEPLOY` | `N/A`: no se despliega al iHost en esta spec; el deploy lo aprueba el usuario | — |

> Las reglas no listadas no aplican porque la spec no toca su dominio.

---

## 3. Requerimientos

### 3.1 Requerimientos Funcionales (P0 - Obligatorios)

1. **REQ-001**: Exponer la tool MCP `debt_bills_pay` que marca como pagada **una** cuota de deuda (`debt_bills`) identificada por `debt_id` + `bill_id`.
2. **REQ-002**: La entrada es `debt_id` (integer > 0, obligatorio), `bill_id` (integer > 0, obligatorio), `paid_at` (string `YYYY-MM-DD`, opcional, default hoy en `P40LA_TIMEZONE`), `payment_reference` (string, opcional, se recorta y se limita a 255 caracteres) y `dry_run` (boolean, opcional, default `true`).
3. **REQ-003**: Antes de cualquier escritura, la tool consulta `GET /api/debts/{debt_id}/bills` y verifica que `bill_id` exista dentro de esa deuda. Si no existe, devuelve `invalid_bill` y **no** llama al endpoint de pago.
4. **REQ-004**: Con `dry_run=true` (default) la tool **no escribe**: devuelve una vista previa con deuda, cuota, vencimiento, monto, moneda, estado actual, fecha de pago propuesta y referencia.
5. **REQ-005**: Con `dry_run=false` la tool exige la compuerta de escritura (`P40LA_MCP_ALLOW_WRITES=true`; en HTTP además `P40LA_MCP_REMOTE_WRITES=true`) y, si está habilitada, llama `PUT /api/debt-bills/{bill_id}/pay` con JSON `{"paid_at":"YYYY-MM-DD","payment_reference":"..."}` y header `X-P40LA-Source: mcp`.
6. **REQ-006**: Si la cuota ya está pagada, la tool devuelve un resultado **no-error** con `status: "already_paid"`, `paid: false` y la fecha de pago existente; no vuelve a escribir.
7. **REQ-007**: `paid_at` debe tener formato `YYYY-MM-DD` y no puede ser una fecha futura respecto del reloj del servidor MCP. Una fecha inválida o futura devuelve `invalid_paid_at` con la fecha de hoy en el `hint`, sin escribir.
8. **REQ-008**: La descripción de la tool debe desambiguar explícitamente: **cuota de deuda** (`debts`/`debt_bills`) vs **factura de servicio** (`bills`), e indicar que para facturas de servicios se usa `bills_pay`. Además, la descripción de `bills_pay` agrega una frase que remite a `debt_bills_pay` para cuotas de deuda.
9. **REQ-009**: Registrar la tool en `docs/mcp/tools/impact.json`, actualizar `docs/mcp/tools/contracts.json` y la documentación de `docs/mcp/` en el mismo commit.
10. **REQ-010**: Cubrir con tests unitarios el `dry_run` por defecto, la ejecución, la compuerta apagada, la cuota inexistente, la cuota ya pagada, la fecha futura, los IDs inválidos y el recorte de la referencia.
11. **REQ-011**: Cubrir la cadena real API key → router → handler → servicio → storage → JSON para `debt_bills_pay` en `TestMCPBackendContract`, con datos sintéticos.

### 3.2 Requerimientos Funcionales (P1 - Importantes)

1. **REQ-012**: Devolver en el resultado `debt_description`, `institution_name`, `currency_code`, `installment_number` y `due_date` para que el agente pueda mostrar al usuario qué cuota está por pagar sin una segunda llamada.
2. **REQ-013**: Mapear los errores del backend a códigos estables y accionables: `invalid_bill`, `already_paid`, `invalid_paid_at`, `writes_disabled`, `not_found`, `auth_failed`, `upstream_error`.
3. **REQ-014**: Documentar que la tool **no** acepta PDFs de factura/comprobante ni montos, y que el pago es por el monto completo de la cuota.
4. **REQ-015**: Documentar el flujo recomendado: `debt_bills_list` → `debt_bills_pay` con `dry_run=true` → confirmación humana → `dry_run=false`.

### 3.3 Requerimientos Funcionales (P2 - Deseables)

1. **REQ-016**: Agregar a la respuesta un campo `message` en español con una frase lista para mostrar al usuario (por ejemplo, «Cuota 3 de Deuda Demo por 1.000,00 NIO, vence el 2026-12-15»).
2. **REQ-017**: Si la deuda queda finalizada tras pagar la última cuota, incluir `debt_status` en el resultado para que el agente lo informe.

### 3.4 Requerimientos No Funcionales

- **Rendimiento**: cada llamada resuelve en ≤ 2 requests HTTP (GET de cuotas + PUT de pago) y ≤ 1 MiB de respuesta.
- **Memoria**: el cliente MCP sigue sin estado; sin cachés ni índices en memoria.
- **Seguridad**: una cuota por llamada; compuerta de escritura; `dry_run` por defecto; sin transporte de archivos; sin parámetro de monto.
- **Privacidad**: no se devuelven PDFs ni rutas; `payment_reference` se devuelve tal cual y se advierte que puede ser una referencia bancaria.
- **Disponibilidad**: si el backend no responde, la tool devuelve `upstream_error` sin efectos.
- **iHost**: sin dependencias nuevas en `go.mod`; sin escritura en disco desde el MCP.

---

## 4. Investigación y Decisiones Técnicas

### 4.1 Contexto investigado

Se relevó el flujo real de pago de cuotas y el patrón de tools MCP de escritura existente.

| Fuente | Qué se extrajo |
|---|---|
| `internal/api/routes.go:196-248` | `PUT /api/debt-bills/{id}/pay` existe y está autenticado; no hay `GET` de cuota individual |
| `internal/api/debt_handlers.go:201-277` | El handler acepta JSON o multipart; exige `paid_at`; mapea `not_found`, `already_paid`, `document_save_failed`; **no** valida fecha futura ni acepta `dry_run` |
| `internal/services/debt.go:258-337` | `PayBillWithDocuments` verifica existencia y estado, paga y finaliza la deuda si era la última cuota; no hay pago parcial ni monto alternativo |
| `internal/storage/debt_bill.go:202-213` | `Pay` hace `UPDATE debt_bills SET status='paid', paid_at=?, payment_reference=? WHERE id=?`; no valida fecha ni unicidad de referencia |
| `internal/models/debt_bill.go:7-28` | Campos: `id`, `debt_id`, `debt_description`, `institution_name`, `currency_code`, `debt_status`, `installment_number`, `due_date`, `amount`, `status`, `paid_at`, `payment_reference`, `has_invoice`, `has_receipt` |
| `internal/mcp/tools/bills/pay.go` y `tools.go` | Patrón de escritura: `dry_run` default `true`, `writeMode` con `P40LA_MCP_ALLOW_WRITES`, validación de `paid_at`, `toolkit.APIError` |
| `internal/mcp/api/client.go` y `autos.go` | Interfaz `API` monolítica; `FullAPI` compone interfaces por dominio (`AutosAPI`, `ReadAPI`, etc.) |
| `internal/mcp/tools/debts/debts.go` | Toolset de deudas de solo lectura con `api.ReadAPI` |
| `internal/mcp/tools/all/contract_test.go` | `contractAPI` implementa `api.FullAPI`; el golden `contracts.json` se congela con `-update-contracts` |
| `docs/mcp/tools/debts.md` | Documento actual de deudas, hoy solo lectura; declara que pagar se hace desde la UI |
| `docs/mcp/tools/README.md`, `docs/mcp/README.md` | Catálogo de **76 tools** (35 lectura / 41 escritura), convención de nombres y anotaciones |
| Especificación MCP 2025-06-18 | `ToolAnnotations` son *hints*; `destructiveHint` default `true`; exige human-in-the-loop y confirmación para operaciones sensibles |
| OWASP LLM06 (Excessive Agency) | Mínimo privilegio, aprobación humana de acciones de alto impacto y autorización en el backend |
| Stripe Idempotent Requests | Patrón de idempotencia por clave; se evaluó y se rechazó para esta ola por no existir infraestructura de claves en el proyecto |

### 4.2 Opciones evaluadas

| Opción | Pros | Contras | Decisión |
|---|---|---|---|
| A. Tool nueva `debt_bills_pay` que reutiliza `PUT /api/debt-bills/{id}/pay` y valida con `GET /api/debts/{id}/bills` | Sin cambios de backend; `dry_run` real; valida pertenencia; bajo riesgo | 2 requests por ejecución; requiere `debt_id` | ✅ Seleccionada |
| B. Agregar `dry_run` al backend y llamar el `PUT` directamente | Una sola request; `dry_run` en servidor | Cambia handler/servicio/tests de backend; más superficie | ❌ Rechazada para esta ola |
| C. Extender `bills_pay` con un modo de cuotas de deuda | Reutiliza una tool | Mezcla dos recursos y agrava la confusión que reportó el usuario | ❌ Rechazada |
| D. Exponer un pago masivo de cuotas | Menos llamadas | Aumenta el radio de daño; SPEC-154 marcó el pago como alto riesgo | ❌ Rechazada |

### 4.3 Decisiones arquitectónicas (ADRs)

**ADR-001: La tool es de una sola cuota y exige `debt_id` + `bill_id`**
- **Contexto**: el usuario reportó que un LLM identificó cuotas pero no pudo pagarlas; un pago masivo o por número de cuota suelto aumenta el riesgo de pagar la cuota equivocada.
- **Decisión**: una cuota por llamada; `debt_id` y `bill_id` obligatorios; la tool verifica que la cuota pertenezca a la deuda.
- **Consecuencias**: dos parámetros y una lectura previa; a cambio, el radio de daño es mínimo y el error es detectable.

**ADR-002: `dry_run` se resuelve en el cliente MCP, no en el backend**
- **Contexto**: el endpoint de pago no acepta `dry_run` y no existe `GET` de cuota individual.
- **Decisión**: con `dry_run=true`, la tool lee las cuotas de la deuda, ubica la cuota y devuelve la vista previa sin llamar al `PUT`.
- **Consecuencias**: no se toca backend; la vista previa es consistente con el estado leído. Si la cuota cambia entre la vista previa y la ejecución, el `PUT` responde `already_paid` y la tool lo informa.

**ADR-003: `already_paid` nunca es un error de tool**
- **Contexto**: repetir un pago no debe duplicar ni asustar al agente; el backend devuelve `400 already_paid` si se intenta.
- **Decisión**: si la lectura previa muestra `status=paid`, la tool devuelve `status: "already_paid"`, `paid: false` y la fecha existente, sin escribir. Si el `PUT` devuelve `400 already_paid` por una carrera, la tool intercepta el `*api.APIError` y devuelve el mismo resultado no-error con `paid: false` y un mensaje que remite a `debt_bills_list` para la fecha real.
- **Consecuencias**: la operación es idempotente en todos los casos normales y el agente no recibe un error por una cuota que ya estaba pagada.

**ADR-004: Sin parámetro de monto y sin pagos parciales**
- **Contexto**: el modelo `debt_bills` tiene un monto fijo por cuota; el endpoint no acepta `amount`.
- **Decisión**: la tool no acepta monto; paga el monto completo de la cuota. Los pagos parciales o excedentes quedan fuera de alcance y se documentan como no soportados.
- **Consecuencias**: no hay forma de registrar un pago parcial por MCP; si el usuario lo necesita, requiere una spec de backend y modelo de datos.

**ADR-005: `destructiveHint=true`**
- **Contexto**: el pago no borra datos, pero es un cambio de estado **sin reverso** por API/MCP (la UI no ofrece «desmarcar pagada»).
- **Decisión**: declarar `destructiveHint=true`, `idempotentHint=true`, `openWorldHint=false`, `readOnlyHint=false`.
- **Consecuencias**: los clientes MCP muestran una advertencia más conservadora; preferible a subestimar el impacto.

---

## 5. Diseño Técnico

### 5.1 Diagrama de arquitectura

```
[Agente / LLM]
      |
      | tools/call debt_bills_pay
      v
[internal/mcp/tools/debts/pay.go]
      | 1. GET /api/debts/{debt_id}/bills   (ReadAPI)
      | 2. PUT /api/debt-bills/{bill_id}/pay (DebtBillsAPI)
      v
[internal/mcp/api (cliente HTTP, Bearer API key)]
      |
      v
[internal/api] → [internal/services] → [internal/storage] → SQLite
```

### 5.2 Componentes

#### 5.2.1 Tool `debt_bills_pay`
- **Responsabilidad**: validar entrada, leer la cuota, previsualizar o ejecutar el pago y devolver un resultado accionable.
- **Ubicación**: `internal/mcp/tools/debts/pay.go`.
- **Interfaz**: `mcp.AddTool` con nombre literal `debt_bills_pay`.
- **Dependencias**: `api.DebtBillsAPI` (compuesta por `ReadAPI` + `PayDebtBill`), `config.Config`, `toolkit`.

#### 5.2.2 Cliente `PayDebtBill`
- **Responsabilidad**: `PUT /api/debt-bills/{id}/pay` con JSON y header `X-P40LA-Source: mcp`.
- **Ubicación**: `internal/mcp/api/debts.go` (tipos y método sobre `*Client`).
- **Interfaz**:
  ```go
  type DebtBillsAPI interface {
      ReadAPI
      PayDebtBill(ctx context.Context, billID int64, req DebtBillPayRequest) (*DebtBillPayResult, error)
  }

  type DebtBillPayRequest struct {
      PaidAt           string `json:"paid_at"`
      PaymentReference string `json:"payment_reference,omitempty"`
  }

  type DebtBillPayResult struct {
      ID                int64      `json:"id"`
      DebtID            int64      `json:"debt_id"`
      DebtDescription   string     `json:"debt_description,omitempty"`
      InstitutionName   string     `json:"institution_name,omitempty"`
      CurrencyCode      string     `json:"currency_code,omitempty"`
      DebtStatus        string     `json:"debt_status,omitempty"`
      InstallmentNumber int        `json:"installment_number"`
      DueDate           string     `json:"due_date"`
      Amount            float64    `json:"amount"`
      Status            string     `json:"status"`
      PaidAt            *time.Time `json:"paid_at,omitempty"`
      PaymentReference  string     `json:"payment_reference,omitempty"`
  }
  ```
- **Integración**: `FullAPI` en `internal/mcp/api/autos.go` embebe `DebtBillsAPI`; `debts.Register` pasa a aceptar `api.DebtBillsAPI`.

#### 5.2.3 Toolset de deudas
- **Responsabilidad**: conservar `debt_bills_list` y registrar `debt_bills_pay`.
- **Ubicación**: `internal/mcp/tools/debts/debts.go`.
- **Cambios**: `Toolset` guarda `api.DebtBillsAPI`, `now func() time.Time` y `cfg`; `New`/`Register` ajustan la firma; `today()` usa `cfg.Location`. Si `cfg.Location` es `nil` (tests con `config.Config{}`), se usa `time.Local` para evitar un pánico. `dry_run` se declara `*bool` para distinguir «ausente» de `false`.

#### 5.2.4 Manifiestos y documentación
- `docs/mcp/tools/impact.json`: entrada `debt_bills_pay`.
- `docs/mcp/tools/contracts.json`: golden regenerado.
- `docs/mcp/tools/debts.md`: nueva sección de pago.
- `docs/mcp/tools/README.md`, `docs/mcp/README.md`, `docs/mcp/security.md`, `docs/mcp/configuration.md`, `docs/mcp/tools/impact.md`: catálogo, conteo (76 → 77; 41 → 42 escritura), compuerta y flujo de confirmación.

### 5.3 Modelo de datos

**Sin cambios.** Se reutiliza la tabla `debt_bills` (`migrations/0024_create_debts_and_debt_bills.up.sql`):

| Campo | Uso en la tool |
|---|---|
| `id` | `bill_id` |
| `debt_id` | `debt_id`; validación de pertenencia |
| `installment_number`, `due_date`, `amount` | Vista previa y resultado |
| `status` | `pending` / `paid`; base de `already_paid` |
| `paid_at`, `payment_reference` | Se escriben en el pago; se devuelven |

No hay migración, no hay `ALTER TABLE`, no se toca `debts`.

### 5.4 APIs / Contratos

#### Tool: `debt_bills_pay`

**Input**:
```json
{
  "debt_id": 4,
  "bill_id": 10,
  "paid_at": "2026-11-20",
  "payment_reference": "demo-reference-001",
  "dry_run": true
}
```

| Campo | Tipo | Obligatorio | Default | Regla |
|---|---|---|---|---|
| `debt_id` | integer | sí | — | > 0 |
| `bill_id` | integer | sí | — | > 0; debe pertenecer a `debt_id` |
| `paid_at` | string | no | hoy en `P40LA_TIMEZONE` | `YYYY-MM-DD`; no futuro |
| `payment_reference` | string | no | `""` | trim; máximo 255 caracteres |
| `dry_run` | boolean | no | `true` | `false` exige compuerta de escritura |

**Resultado (vista previa)**:
```json
{
  "dry_run": true,
  "paid": false,
  "status": "pending",
  "debt_id": 4,
  "bill_id": 10,
  "debt_description": "Deuda Demo",
  "institution_name": "Banco Demo",
  "currency_code": "NIO",
  "installment_number": 1,
  "due_date": "2026-11-15",
  "amount": 1000.00,
  "paid_at": "2026-11-20",
  "payment_reference": "demo-reference-001",
  "message": "Cuota 1 de Deuda Demo por 1000.00 NIO, vence el 2026-11-15."
}
```

**Resultado (ejecución)**:
```json
{
  "dry_run": false,
  "paid": true,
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
  "payment_reference": "demo-reference-001",
  "debt_status": "activa",
  "message": "Cuota 1 de Deuda Demo marcada como pagada el 2026-11-20."
}
```

**Resultado (ya pagada)**:
```json
{
  "dry_run": true,
  "paid": false,
  "status": "already_paid",
  "debt_id": 4,
  "bill_id": 10,
  "installment_number": 1,
  "due_date": "2026-11-15",
  "amount": 1000.00,
  "paid_at": "2026-11-14T18:00:00Z",
  "payment_reference": "demo-reference-001",
  "message": "La cuota 1 de Deuda Demo ya estaba pagada el 2026-11-14."
}
```

**Errores** (`isError=true`):

| Código | Cuándo | `hint` |
|---|---|---|
| `invalid_request` | `debt_id` o `bill_id` ausentes, `0` o negativos; `payment_reference` > 255 | «Obtené debt_id y bill_id con debt_bills_list.» |
| `invalid_bill` | `bill_id` no pertenece a `debt_id` o estado inesperado | «Verificá la cuota con debt_bills_list y usá su id.» |
| `invalid_paid_at` | Formato distinto de `YYYY-MM-DD` o fecha futura | «Usá YYYY-MM-DD; hoy es <fecha>.» |
| `writes_disabled` | `dry_run=false` y compuerta apagada | «Definí P40LA_MCP_ALLOW_WRITES=true o repetí con dry_run=true.» |
| `not_found` | El `PUT` devuelve 404 (cuota eliminada entre lectura y pago) | «La cuota ya no existe; actualizá con debt_bills_list.» |
| `auth_failed` | API key inválida, revocada o rotada | «Revisá la API key del MCP.» |
| `upstream_error` | Error de red, timeout o respuesta no interpretable | «Verificá P40LA_BASE_URL y GET /health.» |
| `internal_error` | No se pudo serializar el resultado | — |

`already_paid` **no** aparece en la tabla de errores: si el `PUT` devuelve `400 already_paid` por una carrera, la tool intercepta el `*api.APIError` y devuelve un resultado no-error con `status: "already_paid"` y `paid: false`. Si no puede releer la cuota, devuelve `upstream_error`.

### 5.5 Dependencias

- **Internas**: `internal/mcp/api` (cliente y tipos), `internal/mcp/tools/debts` (tool), `internal/mcp/tools/toolkit` (helpers), `internal/mcp/config` (compuerta y zona horaria), `internal/mcp/tools/all` (registro), `internal/api/debt_handlers.go`, `internal/services/debt.go`, `internal/storage/debt_bill.go` (sin cambios).
- **Externas**: ninguna nueva. Se usa el SDK MCP y `net/http` ya presentes.

---

## 6. Impacto en tools MCP

> Obligatorio (`DELIV-MCP-IMPACT`). Análisis con `./scripts/check-mcp-impact.sh --files <archivos>` y validación de un subagente (`DELIV-MCP-IMPACT-SUBAGENT`).

### 6.1 Tool nueva

| Tool | Entrypoint | Endpoints | Contrato |
|---|---|---|---|
| `debt_bills_pay` | `internal/mcp/tools/debts/pay.go` | `GET /api/debts/{id}/bills`, `PUT /api/debt-bills/{id}/pay` | Nueva; `dry_run` default `true`; escribe solo con `dry_run=false` y compuerta |

### 6.2 Tools existentes afectadas funcionalmente

| Tool | ¿Afectada? | Motivo | Contrato |
|---|---|---|---|
| `debt_bills_list` | No | Comparte paquete y cliente, pero su comportamiento no cambia | Sin cambios |
| `bills_pay` | Sí (descripción) | Se agrega una frase para remitir a `debt_bills_pay` cuando se trata de cuotas de deuda | Cambia solo la descripción; el esquema y las anotaciones no cambian |

### 6.3 Ruta compartida `internal/mcp/api/` y `internal/mcp/tools/all/`

El manifiesto declara `internal/mcp/api/` y `internal/mcp/tools/all/` en `shared.affects_all`. Agregar `internal/mcp/api/debts.go`, ampliar `FullAPI` y actualizar `contract_test.go` hace que el analizador reporte **las 76 tools existentes** por compilación del paquete compartido, aunque su comportamiento no cambia. Una vez declarada `debt_bills_pay` en el manifiesto, el analizador reporta **77 tools** (las 76 existentes + la nueva). El gate exige declararlas; se listan a continuación:

`alerts_list`, `auto_inspections_delete`, `auto_inspections_ignore`, `auto_inspections_list`, `auto_inspections_update`, `auto_rentals_create`, `auto_rentals_delete`, `auto_rentals_list`, `auto_rentals_update`, `automation_accounts_list`, `automation_runs_list`, `autos_create`, `autos_finance_summary`, `autos_inspection_alerts`, `autos_inspection_register`, `autos_insurance_register`, `autos_list`, `autos_maintenance_register`, `autos_update`, `bank_accounts_create`, `bank_accounts_search`, `bank_accounts_update`, `banks_create`, `bills_by_month`, `bills_generate`, `bills_list`, `bills_pay`, `bills_projection`, `bills_summary`, `budget_accounts_list`, `budget_categories_list`, `budget_month_view`, `budget_transactions_create`, `budget_transactions_list`, `credit_card_statements_get`, `credit_card_statements_list`, `credit_cards_create`, `credit_cards_search`, `credit_cards_update`, `debt_bills_list`, `entities_search`, `home_maintenance_create`, `home_maintenance_get`, `home_maintenance_item_delete`, `home_maintenance_item_move`, `home_maintenance_item_update`, `home_maintenance_labor_register`, `home_maintenance_list`, `home_maintenance_supplies_register`, `home_maintenance_update`, `home_work_request_attachment_add`, `home_work_request_attachment_delete`, `home_work_request_attachment_list`, `home_work_request_attachment_upload_link`, `home_work_request_convert`, `home_work_request_create`, `home_work_request_get`, `home_work_request_list`, `home_work_request_status`, `home_work_request_update`, `homes_create`, `homes_update`, `institutions_create`, `institutions_delete`, `institutions_update`, `pension_catalogs_list`, `pension_month_summary`, `rental_home_status`, `rental_lease_get`, `rental_leases_list`, `rental_portfolio_summary`, `services_create`, `services_delete`, `services_get`, `services_update`, `settings_status`.

**Impacto real**: nulo en el comportamiento de esas 76 tools y de `debt_bills_pay` (77 en total); solo se recompila el paquete `internal/mcp/api` y se actualiza el golden de contratos. La única excepción funcional es la descripción de `bills_pay` (sección 6.2).

### 6.4 Contrato y tests

- `docs/mcp/tools/impact.json`: agregar `debt_bills_pay` con:
  - `docs`: `docs/mcp/tools/debts.md`
  - `entrypoints`: `internal/mcp/tools/debts/pay.go`
  - `dependencies`: `internal/mcp/tools/debts/debts.go`, `internal/mcp/api/debts.go`, `internal/mcp/api/autos.go`, `internal/mcp/api/client.go`, `internal/mcp/config/config.go`, `internal/mcp/tools/toolkit/toolkit.go`, `internal/api/debt_handlers.go`, `internal/services/debt.go`, `internal/storage/debt_bill.go`, `internal/models/debt_bill.go`
  - `endpoints`: `PUT /api/debt-bills/{id}/pay`, `GET /api/debts/{id}/bills`
  - `tests`: `internal/mcp/tools/debts/debts_test.go`, `internal/mcp/api/debts_test.go`, `internal/mcp/tools/all/contract_test.go`, `internal/api/mcp_backend_contract_test.go`
  - Crear `internal/mcp/tools/debts/pay.go`, `internal/mcp/api/debts.go` e `internal/mcp/api/debts_test.go` **antes** de correr `--check-map`; el manifiesto exige que las rutas existan.
- `docs/mcp/tools/contracts.json`: regenerar con
  ```bash
  go test ./internal/mcp/tools/all -run TestToolContracts -update-contracts
  ```
  Revisar el diff: nueva tool + descripción de `bills_pay`.
- `internal/mcp/tools/all/contract_test.go`: `contractAPI` debe implementar el nuevo método de `api.DebtBillsAPI` (stub) para que el paquete compile. No se agregan métodos a `api.API`, así que los fakes de `bills`, `banking` y `entities` no cambian.
- `internal/api/mcp_backend_contract_test.go`: construir `NewDebtHandlers`, asignarlo a `handler.debt` (hoy queda `nil` y la ruta haría pánico), sembrar una deuda con cuotas sintéticas y ejercitar `PayDebtBill` a través del cliente; verificar `status=paid`, `paid_at` y que la petición llevó `X-P40LA-Source: mcp`. El patrón de seed está en `internal/api/debt_receipt_test.go:36-70`. El gate no exige esta cobertura, pero es P0 de calidad (`REQ-011`).
- `internal/mcp/tools/toolkitest/fake.go`: agregar soporte de `PayDebtBill` (o un fake local en `debts_test.go`) sin romper las tools de lectura.
- Tests MCP:
  - `go test ./internal/mcp/...`
  - `go test ./internal/api -run TestMCPBackendContract`
  - `./scripts/check-mcp-impact.sh --staged --gate`
  - `./scripts/check-mcp-docs.sh --staged`
  - `./scripts/check-mcp-crud-coverage.sh --staged`

### 6.5 Cobertura CRUD

**Sin entidades CRUD nuevas ni migraciones.** La spec no crea ni modifica tablas, columnas ni operaciones de alta/edición/borrado. `debt_bills` ya existe y esta tool agrega una **acción de flujo** (`pay`) sobre una cuota existente; no reemplaza las operaciones CRUD de la entidad. Por eso `docs/mcp/tools/crud-coverage.json` no cambia. La lectura/listado de cuotas ya está cubierta por `debt_bills_list`.

Validación subagente: explore — sesión `ses_dd04620d2ffen1Fb5cvRe5bszz` — veredicto: viable sin cambios de backend, migraciones ni esquema; obligatorio crear `DebtBillsAPI` (no ampliar `api.API`), stub en `contractAPI`, soporte en `toolkitest.Fake`, nombre literal en `mcp.AddTool`, golden regenerado, 77 tools declaradas y `### Cobertura CRUD` presente; `crud-coverage.json` no cambia.

**Manifest**: `docs/mcp/tools/impact.json`
**Contrato**: `docs/mcp/tools/contracts.json`

---

## 7. Criterios de Aceptación

### 7.1 Funcionales

- [x] **CA-001**: `debt_bills_pay` aparece en `tools/list` con las anotaciones `readOnlyHint=false`, `destructiveHint=true`, `idempotentHint=true`, `openWorldHint=false`.
- [x] **CA-002**: Sin `dry_run`, la tool se comporta como `dry_run=true` y no escribe (`paid=false`, `status=pending`).
- [x] **CA-003**: Con `dry_run=false` y `P40LA_MCP_ALLOW_WRITES=true` (stdio) la tool llama `PUT /api/debt-bills/{bill_id}/pay` con `paid_at` y `payment_reference`, y devuelve `paid=true`, `status=paid`.
- [x] **CA-004**: Con `dry_run=false` y la compuerta apagada devuelve `writes_disabled` y **no** llama al endpoint de pago.
- [x] **CA-005**: Si `bill_id` no pertenece a `debt_id`, devuelve `invalid_bill` y no escribe.
- [x] **CA-006**: Si la cuota ya está pagada, devuelve `status=already_paid`, `paid=false` y la fecha existente, sin escribir.
- [x] **CA-007**: Si `paid_at` es futuro o tiene formato inválido, devuelve `invalid_paid_at` con la fecha de hoy en el `hint`, sin escribir.
- [x] **CA-008**: `debt_id` o `bill_id` ausentes, `0` o negativos devuelven `invalid_request`.
- [x] **CA-009**: `payment_reference` se recorta y se rechaza si supera 255 caracteres.
- [x] **CA-010**: La vista previa y el resultado incluyen `debt_description`, `institution_name`, `currency_code`, `installment_number`, `due_date`, `amount` y `status`.
- [x] **CA-011**: La descripción de `debt_bills_pay` menciona «cuota de deuda» y remite a `bills_pay` para facturas de servicios; la descripción de `bills_pay` remite a `debt_bills_pay` para cuotas de deuda.
- [x] **CA-012**: El cliente envía `X-P40LA-Source: mcp` en el `PUT` y el test del cliente lo verifica.
- [x] **CA-013**: Los errores del backend se mapean a `not_found`, `auth_failed` y `upstream_error` con `hint` accionable; `already_paid` se devuelve como resultado no-error (`status=already_paid`, `paid=false`).

### 7.2 No funcionales

- [x] **CA-NF-001**: La ejecución hace como máximo 2 requests HTTP y la respuesta no supera 1 MiB. (El camino normal usa GET + PUT; la recuperación de una carrera `already_paid` añade un GET de relectura, según ADR-003.)
- [x] **CA-NF-002**: No se agregan dependencias a `go.mod` ni se escribe en disco desde el MCP.
- [x] **CA-NF-003**: La tool no devuelve PDFs, rutas de archivo ni `invoice_file`/`receipt_file`.
- [x] **CA-NF-004**: `go build ./...`, `go test ./...`, `go test ./internal/mcp/...` y `go test ./internal/api -run TestMCPBackendContract` pasan.

### 7.3 Testing

- **Unit tests**: `dry_run` por defecto, ejecución, compuerta, IDs inválidos, cuota inexistente, cuota ya pagada, fecha futura, referencia larga, mapeo de errores.
- **Integration tests**: `TestMCPBackendContract` con `NewDebtHandlers` y datos sintéticos; `TestToolContracts` con el golden actualizado.
- **Cliente HTTP**: test con `httptest` que verifica método, ruta, body, header `X-P40LA-Source` y decodificación.
- **E2E manual**: con un server local y una DB temporal, crear una deuda de 2 cuotas sintéticas, ejecutar `debt_bills_list`, `debt_bills_pay` con `dry_run=true`, confirmar, ejecutar con `dry_run=false` y verificar que la cuota queda `paid`; repetir y verificar `already_paid`.
- **Carga/Performance**: no aplica; una cuota por llamada y respuesta acotada.

---

## 8. Plan de Implementación

### 8.1 Fases

| Fase | Descripción | Estimación | Dependencias |
|---|---|---|---|
| 1 | Cliente `internal/mcp/api/debts.go`, tipos e integración en `FullAPI`; test del cliente | 0.5 día | Ninguna |
| 2 | Tool `debt_bills_pay` en `internal/mcp/tools/debts/`, `Toolset`, `writeMode`, validaciones y tests | 1 día | Fase 1 |
| 3 | Actualizar `bills_pay` (descripción), stubs de `contract_test.go`, fake y golden | 0.5 día | Fase 2 |
| 4 | `TestMCPBackendContract` con deuda sintética; docs MCP (subagente); manifiestos | 1 día | Fase 2 |
| 5 | Verificación local, QA y handoff | 0.5 día | Fases 3–4 |

### 8.2 Milestones

1. **MVP**: tool funcional con `dry_run`, compuerta, validación de pertenencia y tests unitarios.
2. **V1.0**: contrato congelado, documentación actualizada, backend contract test y gate MCP verde.

---

## 9. Riesgos y Mitigaciones

| Riesgo | Probabilidad | Impacto | Mitigación |
|---|---|---|---|
| El LLM confunde `debt_bills_pay` con `bills_pay` y paga la entidad equivocada | Media | Alto | Descripción con exclusión explícita en ambas tools; `debt_id` + `bill_id` obligatorios; validación de pertenencia; ejemplos sintéticos |
| El LLM inventa una fecha futura | Media | Medio | Validación en el MCP contra el reloj del servidor; `hint` con la fecha de hoy |
| Pago accidental por `dry_run=false` sin confirmación | Media | Alto | `dry_run=true` por defecto; compuerta `P40LA_MCP_ALLOW_WRITES`; doc de flujo seguro; una cuota por llamada |
| Carrera entre la lectura y el `PUT` (cuota pagada o eliminada) | Baja | Bajo | El backend responde `already_paid`/`not_found`; la tool los mapea a errores accionables |
| `payment_reference` real en logs o capturas | Baja | Medio | La auditoría MCP no registra argumentos; doc advierte no loguear la referencia; `SEC-LOGS` |
| Cambios en `internal/mcp/api/` marcan las 77 tools en el gate | Alta | Bajo | Se declaran todas en la sección 6.3; el impacto real es nulo salvo `bills_pay` |
| El backend no valida fecha futura fuera del MCP | Media | Bajo | La tool valida; se documenta como limitación preexistente del endpoint; una spec futura puede mover la validación al backend |
| Pagos parciales o excedentes no soportados | Media | Bajo | Se documenta la limitación; no se acepta `amount`; el pago es por el monto completo de la cuota |

---

## 10. Notas y Referencias

- Reglas: `docs/rules/00-index.md`, `10-architecture.md`, `40-data.md`, `50-security.md`, `60-testing.md`, `70-delivery.md`.
- Precedentes: SPEC-154 (catálogo MCP y `debt_bills_list`), SPEC-155/159 (tools de escritura con `dry_run`), SPEC-163 (interfaz por dominio en `FullAPI` y declaración de tools afectadas por `shared.affects_all`).
- Código relevante: `internal/api/debt_handlers.go`, `internal/services/debt.go`, `internal/storage/debt_bill.go`, `internal/models/debt_bill.go`, `internal/mcp/tools/bills/pay.go`, `internal/mcp/tools/debts/debts.go`, `internal/mcp/api/client.go`, `internal/mcp/api/autos.go`.
- Documentación MCP: `docs/mcp/tools/debts.md`, `docs/mcp/tools/README.md`, `docs/mcp/README.md`, `docs/mcp/security.md`, `docs/mcp/configuration.md`, `docs/mcp/tools/impact.md`.
- Especificación MCP: <https://modelcontextprotocol.io/specification/2025-06-18/server/tools>.
- OWASP LLM06 Excessive Agency: <https://genai.owasp.org/llmrisk/llm062025-excessive-agency/>.
- Stripe Idempotent Requests: <https://docs.stripe.com/api/idempotent_requests>.

---

## 11. Historial de Cambios

| Fecha | Autor | Descripción |
|---|---|---|
| 2026-11-30 | opencode | Creación inicial de la especificación |
| 2026-11-30 | opencode | Spec lista para implementar: estado `pending_execution`, issue GitHub #180. Validación de impacto MCP con subagente y gate `check-mcp-impact.sh --gate` verde |
| 2026-11-30 | QA (fábrica) | QA PASS sobre `b10589ba`: CA-001 a CA-013 y CA-NF-001 a CA-NF-004 verificados con server local aislado (puerto 8165, DB temporal) y MCP por stdio; `go build ./...`, `go test ./...`, `go test ./internal/mcp/...`, `TestMCPBackendContract`, `TestToolContracts` y gates MCP verdes. Documento `qa-report` en AGE-76. |
| 2026-11-30 | Security (fábrica) | Security **APROBADO** sobre `e27a5091`: sin hallazgos críticos, altos ni medios; diff de 19 archivos sin secretos, PII ni cambios de dependencias o backend. Documento `security-review` en AGE-77. |
| 2026-11-30 | DevOps (fábrica) | Spec preparada para release: estado `pending_release`, build y tests revalidados en el worktree. |
| 2026-11-30 | DevOps (fábrica) | Release: merge `0ea2321e`; app `v0.5.32` (workflow `46575985268`) y MCP `mcp-v0.6.8` (workflow `46575988999`) multi-arch; bump `a0bd08a5`; hotfix de robustez en `release.sh` (`2d883b94`) para tolerar SIGPIPE al clasificar specs ajenas largas; issue #180 cerrado; worktree y rama liberados. |
