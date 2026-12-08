---
title: "Corregir la fecha de pago de cuotas de deuda cargadas en masa"
id: "SPEC-185"
status: "released"
author: "opencode"
created: "2026-12-08"
updated: "2026-12-08"
github_issue: 188
release: "2026-12-08: app v0.5.40 (workflow 48099198736); MCP mcp-v0.6.15 (workflow 48099204453); merge 3a4f905f; bump dc70f2fc; issue #188 cerrado; corrección de datos ejecutada por MCP: 36 cuotas corregidas con comprobante, 2 sin comprobante (23 y 24)"
---

# Corregir la fecha de pago de cuotas de deuda cargadas en masa

**ID**: SPEC-185<br>
**Estado**: released<br>
**Release**: 2026-12-08 — app `v0.5.40` (workflow [48099198736](https://github.com/paulomcnally/p40la-ihost/actions/runs/48099198736)); MCP `mcp-v0.6.15` (workflow [48099204453](https://github.com/paulomcnally/p40la-ihost/actions/runs/48099204453)); merge `3a4f905f`; bump `dc70f2fc`; issue #188 cerrado; corrección de datos ejecutada por MCP: 36 cuotas corregidas, 2 sin comprobante<br>
**Autor**: opencode<br>
**Creado**: 2026-12-08<br>
**Actualizado**: 2026-12-08

---

## 1. Resumen Ejecutivo

En el detalle de una deuda, las cuotas ya pagadas muestran un badge de puntualidad con una cantidad de días de atraso que crece a medida que la cuota es más antigua. El badge no «acumula» días con el paso del tiempo: **se calcula como `paid_at − due_date`**, y en la carga masiva original todas las cuotas de un mismo bloque quedaron grabadas con **la misma fecha de pago** (el día en que se ejecutó la carga), en lugar de la fecha real de cada transacción. Resultado: la cuota más antigua del bloque aparece con cientos o miles de días de atraso, la siguiente con ~30 días menos, y así hasta la más reciente. La información no es veraz y distorsiona el historial, los reportes y el semáforo de puntualidad.

El diagnóstico se verificó contra una copia de la base de producción: en una deuda con 60 cuotas, **36 cuotas pagadas comparten una única fecha de pago** con vencimientos que abarcan más de 1.000 días; en total hay **8 grupos anómalos que afectan a ~122 cuotas pagadas en 7 deudas**. Los comprobantes PDF de la carga original **sí contienen la fecha de cada transacción** (sección 4.1), por lo que la corrección es posible y verificable. Además se detectaron dos defectos secundarios que también afectan la veracidad: `paid_at` convive en **tres formatos** (fecha sola, `DATETIME` de SQLite y el `String()` de Go con sufijo ` +0000 UTC`, que rompe `date()` en SQLite) y la fecha de pago **se muestra un día antes** en zonas horarias negativas porque se serializa como medianoche UTC y el frontend la reinterpreta en la zona del sistema.

La spec corrige los datos con evidencia, agrega una tool MCP + endpoint para corregir la fecha de pago de una cuota pagada (sin SSH y con `dry_run`), normaliza el formato a `YYYY-MM-DD`, trata la fecha como día de calendario (sin corrimiento por zona horaria) y deja una auditoría reproducible para detectar futuras cargas masivas con fecha única. Todo corre sobre SQLite en el iHost, sin dependencias nuevas y sin cambios de esquema (`DATA-PROTECTED-SCHEMA`).

> **Las reglas no se copian en la spec.** Se citan por ID desde `docs/rules/` y se declaran en la sección 2.

---

## 2. Cumplimiento de reglas

| Regla | Cómo la cumple la spec | Criterio |
|---|---|---|
| `ARCH-STACK` | Solo Go stdlib + SQLite + React existentes; sin dependencias nuevas | `CA-ARCH-STACK` |
| `ARCH-FOLDERS` | Cambios en `internal/{api,services,storage,models}` y `internal/mcp/tools/debts/` | `CA-ARCH-FOLDERS` |
| `ARCH-LAYERS` | Handler parsea, service valida y decide, storage ejecuta SQL, model tipa | `CA-ARCH-LAYERS` |
| `ARCH-GO` | `gofmt`, nombres en inglés, errores explícitos con `errors.Is` | `CA-ARCH-GO` |
| `ARCH-IHOST` | Una query puntual por corrección; sin procesos nuevos ni RAM extra | `CA-ARCH-IHOST` |
| `ARCH-MCP-TOOLS-MAP` | La tool nueva se declara en `docs/mcp/tools/impact.json` y el nombre va literal en `mcp.AddTool` | `CA-ARCH-MCP-TOOLS-MAP` |
| `DATA-SQLITE` | `UPDATE` puntual sobre SQLite en WAL; sin ORM ni transacciones largas | `CA-DATA-SQLITE` |
| `DATA-MIGRATIONS` | N/A: no hay migración; el esquema de `debts`/`debt_bills` está protegido | — |
| `DATA-NO-DROP` | Nunca se borra ni reemplaza `data/app.db`; la validación usa copia en `/tmp` | `CA-DATA-NO-DROP` |
| `DATA-PRODCOPY` | Diagnóstico y ensayo del SQL se hacen sobre `.backup` en `/tmp` | `CA-DATA-PRODCOPY` |
| `DATA-PROD-WRITE` | Corrección real: contenedor detenido, backup verificado, SQL ensayado, `BEGIN/COMMIT`, `integrity_check` | `CA-DATA-PROD-WRITE` |
| `DATA-PROTECTED-SCHEMA` | Sin `ALTER TABLE`: solo `UPDATE debt_bills.paid_at` | `CA-DATA-PROTECTED-SCHEMA` |
| `SEC-NO-PII` | La spec y el issue describen conteos y columnas; no incluyen fechas reales, montos, cuentas ni nombres | `CA-SEC-NO-PII` |
| `SEC-SYNTHETIC` | Ejemplos y tests usan `demo-debt-001`, `2026-01-15`, `demo-account-001` | `CA-SEC-SYNTHETIC` |
| `SEC-PRODCOPY` | Copias de producción solo en `/tmp` y se borran al terminar | `CA-SEC-PRODCOPY` |
| `SEC-COMMIT` / `SEC-HOOKS` | `git diff --cached` sin DBs, PDFs ni exports; hooks instalados, sin `--no-verify` | `CA-SEC-COMMIT` |
| `TEST-LOCAL` | `go build ./...`, `go test ./...` y prueba manual antes de `pending_release` | `CA-TEST-LOCAL` |
| `TEST-MCP-CONTRACT` | `TestToolContracts` y `TestMCPBackendContract` verdes con el golden revisado | `CA-TEST-MCP-CONTRACT` |
| `TEST-SERVER` / `TEST-KILLALL` / `TEST-TESTUSER` | `./scripts/check-server.sh`, `killall`, usuario de prueba para validar endpoints | `CA-TEST-SERVER` |
| `TEST-USER-FLOW` / `TEST-ROBOT` | 🤖 Server local para pruebas y confirmación explícita antes de cerrar | `CA-TEST-USER-FLOW` |
| `DELIV-WORKTREE` | Trabajo en `../p40la-ihost-spec-185`, rama `feature/SPEC-185` | `CA-DELIV-WORKTREE` |
| `DELIV-CONFIRM` | Merge, push y escritura en producción requieren confirmación explícita del usuario | `CA-DELIV-CONFIRM` |
| `DELIV-COMMIT` | Commits `SPEC-185: ...` | `CA-DELIV-COMMIT` |
| `DELIV-MCP-DOCS` / `DELIV-MCP-DOCS-SUBAGENT` | `docs/mcp/` actualizado en el mismo commit; redacción delegada a un subagente | `CA-DELIV-MCP-DOCS` |
| `DELIV-MCP-IMPACT` / `DELIV-MCP-IMPACT-SUBAGENT` | Sección 6 completa, `check-mcp-impact.sh` y validación de subagente | `CA-DELIV-MCP-IMPACT` |
| `DELIV-MCP-CRUD` | `debt_bills` sigue sin CRUD completo por MCP; se justifica en 6.5 | `CA-DELIV-MCP-CRUD` |
| `DELIV-LABELS` | Issue con `spec/draft` | `CA-DELIV-LABELS` |
| `DELIV-DOCKER` / `DELIV-DEPLOY` | N/A: el release publica las imágenes multi-arch con `release.sh`; el deploy lo aprueba el usuario | — |
| `UI-SELECT` / `UI-NUMBER-INPUT` / `UI-TOGGLE` / `UI-TABS` / `UI-CREATE-MENU` / `UI-EDIT-LABEL` | N/A: no se agregan selectores, campos numéricos, booleanos, tabs ni acciones de alta/edición | — |
| `UI-INPUT-TOKENS` / `UI-DARKMODE` | N/A: no se agregan formularios; el modal de pago ya existe y no cambia su markup | — |
| `UI-I18N` | N/A: la spec no agrega claves nuevas; el badge y las etiquetas existentes no cambian | — |
| `UX-BACK` / `UX-MODAL` / `UX-DETAIL-ACTIONS` / `UX-DETAIL-READONLY` / `UX-EMPTY` / `UX-LOADING` / `UX-PREREQ` / `UX-FORMS` | N/A: no se agregan rutas, modales ni pantallas | — |
| `UX-FEEDBACK` | La tool informa `updated`/`unchanged` y el mensaje de la vista previa | `CA-UX-FEEDBACK` |

---

## 3. Requerimientos

### 3.1 Requerimientos Funcionales (P0 - Obligatorios)

1. **REQ-001 — Corregir la fecha de pago con evidencia.** Toda cuota pagada cuyo `paid_at` provenga de una carga masiva y exista un comprobante con fecha de transacción debe quedar con la fecha del comprobante. Sin comprobante no se inventa fecha: la cuota queda igual y se reporta.
2. **REQ-002 — Endpoint de corrección.** `PUT /api/debt-bills/{id}/paid-at` edita solo `paid_at` de una cuota **pagada**, valida formato `YYYY-MM-DD`, rechaza fechas futuras y admite `expected_paid_at` como control de concurrencia (CAS).
3. **REQ-003 — Tool MCP de corrección.** `debt_bills_payment_date_update` expone el endpoint con `dry_run=true` por defecto, compuerta `P40LA_MCP_ALLOW_WRITES`, validación de pertenencia deuda↔cuota y salida con la diferencia de días contra el vencimiento.
4. **REQ-004 — Normalizar el formato de `paid_at`.** Al escribir (pago y corrección) `paid_at` se persiste como texto `YYYY-MM-DD`; se normalizan las filas legacy con sufijo ` +0000 UTC` para que `date(paid_at)` funcione en SQLite.
5. **REQ-005 — Fecha de calendario sin corrimiento.** La fecha de pago se interpreta como día de calendario cuando el backend la serializa a medianoche UTC (`YYYY-MM-DDT00:00:00Z`) o sin hora; solo los timestamps con hora real se convierten a la zona del sistema. Hoy una fecha `2026-05-06` se muestra como `2026-05-05` en zonas con offset negativo y el badge queda desfasado un día.
6. **REQ-006 — Verificación post-corrección.** Ejecutar la auditoría de la sección 5.6 y demostrar que los grupos anómalos con evidencia quedan en 0; reportar los que no tienen comprobante.

### 3.2 Requerimientos Funcionales (P1 - Importantes)

1. **REQ-007 — Auditoría reproducible.** Script SQL de solo lectura que lista grupos de cuotas pagadas con el mismo `paid_at` y vencimientos dispersos, ordenados por cantidad de cuotas, para detectar futuras cargas masivas.
2. **REQ-008 — Documentar la regla de negocio.** `docs/mcp/tools/debts.md` y `docs/mcp/security.md` deben decir que `paid_at` es la fecha de la transacción bancaria, no la fecha de la carga, y cómo auditar.
3. **REQ-009 — Validar los consumidores de `paid_at`.** El historial por mes (`substr(paid_at,1,7)`), `MAX(paid_at)`, `debtMonthlyAggregation`, `debtPayoff` y el scoring de comprobantes (`document_recognition.go`) deben quedar verificados con datos corregidos sobre copia de producción.

### 3.3 Requerimientos Funcionales (P2 - Deseables)

1. **REQ-010 — Aviso en el modal de pago.** Si la fecha elegida implica más de 7 días de atraso, el modal muestra una advertencia visible antes de guardar (hoy solo muestra la etiqueta de puntualidad).

### 3.4 Requerimientos No Funcionales

- **Rendimiento**: la corrección son `UPDATE` por `id` (índice primario); la auditoría agrega por `debt_id` y `paid_at` sobre ~315 filas. Sin impacto medible en el iHost.
- **Seguridad**: el endpoint exige sesión (`authMiddleware`); la tool exige compuerta de escritura; no se registran montos ni referencias en logs.
- **Almacenamiento**: sin tablas nuevas ni columnas nuevas; no crece la DB.
- **Disponibilidad**: la corrección se ejecuta con el contenedor detenido y se verifica con `PRAGMA integrity_check`.
- **iHost**: sin dependencias nuevas, sin Node en runtime, sin procesos adicionales.

---

## 4. Investigación y Decisiones Técnicas

### 4.1 Contexto investigado

**Síntoma reportado.** En `http://ihost.local:8088/deudas/5?status=paid` el badge de días de atraso muestra valores enormes en cuotas antiguas.

**Causa raíz (verificada en copia de producción, solo lectura):**

| Hallazgo | Evidencia (conteos, sin datos reales) |
|---|---|
| El badge se calcula con `paid_at − due_date` | `frontend/src/utils/paymentTiming.ts` → `getPaymentTiming`; `PaymentPunctualityBadge` (SPEC-128) |
| Una deuda con 60 cuotas tiene 43 pagadas y **7 fechas de pago distintas** | 36 cuotas comparten una única fecha; el resto corresponde a pagos individuales posteriores |
| La diferencia contra el vencimiento crece ~30 días por cuota hacia atrás | 0, 5, 17, 35, 47, 66 … 1.070 días para un mismo bloque |
| Hay **8 grupos anómalos** (≥3 cuotas con el mismo `paid_at` y vencimientos con rango > 60 días) | ~122 cuotas pagadas en 7 deudas; el mayor agrupa 57 cuotas con 1.704 días de rango |
| Las cuotas no afectadas tienen fechas de pago individuales | 46 cuotas pagadas de otra deuda, con 46 fechas distintas |

**Los comprobantes sí tienen la fecha.** Se revisaron los 40 PDF de la carga original: cada uno incluye la fecha de la transacción (`Fecha DD/MM/YYYY`) y el detalle de la cuota (`Cuota N`); la mayoría también hora y monto. Las fechas van de 2023-06 a 2026-09, **mensuales, y calzan con el vencimiento de cada cuota** (la primera cuota cae el mismo día de su vencimiento y la última, unos días después). No hay una fecha única: la carga masiva descartó la fecha de cada transacción y escribió la fecha de ejecución.

**Formatos de `paid_at` en producción** (315 cuotas pagadas):

| Formato | Filas | Origen | Efecto |
|---|---|---|---|
| `YYYY-MM-DD HH:MM:SS` | 252 | `CURRENT_TIMESTAMP` / escrituras históricas | `date()` OK |
| `YYYY-MM-DD HH:MM:SS +0000 UTC` | 37 | `String()` de `time.Time` serializado en `UPDATE ... paid_at = ?` | `date()` devuelve `NULL` |
| `YYYY-MM-DD` | 26 | Cargas que ya usaron fecha sola | `date()` OK |

Los tres formatos **se escanean bien a `time.Time`** (probado con modernc: la API emite siempre RFC3339 `2026-09-10T00:00:00Z`), así que el problema del formato es solo del lado SQL (`date()`, orden textual), no de la UI.

**Corrimiento de zona horaria (defecto independiente).** El backend guarda y emite `paid_at` como medianoche UTC (`2026-05-06T00:00:00Z`). El frontend lo convierte con `Intl.DateTimeFormat` a la zona del sistema; en `America/Managua` (UTC−6) el resultado es `2026-05-05`: **la fecha de pago y el badge quedan un día antes**. Verificado con el mismo algoritmo de `paymentDateInTimeZone`.

**Por qué no hay un importador que corregir:** no existe importador de deudas en el backend (ni JSON ni CSV); la carga se hizo con operaciones externas de pago masivo. Por eso la solución es corrección de datos + herramienta de corrección + auditoría, no un fix de parser.

### 4.2 Opciones evaluadas

| Opción | Pros | Contras | Decisión |
|---|---|---|---|
| A. Corregir solo los datos por SQL vía SSH | Rápido, sin código | No deja herramienta, no previene, requiere SSH y un agente cada vez | ❌ Rechazada |
| B. Solo tool MCP, sin corrección de datos | Reutilizable | El badge sigue mal; no resuelve el pedido | ❌ Rechazada |
| C. Corrección de datos + endpoint/tool + normalización + fecha de calendario + auditoría | Resuelve el síntoma, previene y deja evidencia | Más superficie que toca el MCP (contrato, docs, tests) | ✅ Seleccionada |
| D. Cambiar el badge para «congelar» la fecha | Ninguno real | El problema son los datos; ocultaría el error | ❌ Rechazada |

### 4.3 Decisiones arquitectónicas (ADRs)

**ADR-001: `paid_at` se persiste como fecha de calendario `YYYY-MM-DD`.**
- **Contexto**: hoy conviven tres formatos y el cálculo de puntualidad compara días de calendario, no instantes.
- **Decisión**: escribir `paid_at` con `Format("2006-01-02")` en `Pay` y en la corrección; normalizar las filas legacy en la misma operación. El tipo del modelo (`*time.Time`) **no cambia** para no romper consumidores.
- **Consecuencias**: `date(paid_at)` y `ORDER BY paid_at` funcionan; se pierde la hora, que no se usa en ningún cálculo. `document_recognition` sigue comparando fechas a medianoche.

**ADR-002: La fecha de pago se lee como día de calendario, no como instante.**
- **Contexto**: serializar medianoche UTC y reinterpretarla en la zona del sistema corre la fecha un día en offset negativo.
- **Decisión**: en el frontend, `paymentDay` usa la porción `YYYY-MM-DD` cuando el valor viene sin hora o a medianoche UTC; un timestamp con hora real sigue convirtiéndose a la zona del sistema (SPEC-128), porque en la base hay 76 filas legacy con hora distinta de cero.
- **Consecuencias**: la fecha mostrada coincide con la que el usuario cargó en cualquier zona, sin romper el comportamiento de los timestamps reales; `due_date` ya era fecha sola y no cambia.

**ADR-003: La corrección es un `UPDATE` acotado, no un re-pago.**
- **Contexto**: reutilizar `PUT /pay` cambiaría estado y podría disparar documentos o emails.
- **Decisión**: endpoint propio `PUT /api/debt-bills/{id}/paid-at` que solo toca `paid_at` (y `updated_at`) de una cuota ya pagada, con CAS opcional.
- **Consecuencias**: no hay efectos colaterales; `debt_bills_pay` conserva su semántica.

**ADR-004: Sin migración ni cambio de esquema.**
- **Contexto**: `DATA-PROTECTED-SCHEMA` prohíbe alterar `debts`/`debt_bills`.
- **Decisión**: la normalización de formato es un `UPDATE` de datos dentro de la corrección; no hay `ALTER TABLE`.
- **Consecuencias**: la columna sigue siendo `DATETIME`; la fecha sola convive con los valores viejos hasta que se normalicen.

**ADR-005: No se inventan fechas.**
- **Contexto**: 7 deudas tienen grupos anómalos y solo una tiene comprobantes revisados.
- **Decisión**: se corrige solo lo respaldado por un comprobante o por evidencia documental que el usuario aporte; el resto se reporta con conteos y queda pendiente de decisión.
- **Consecuencias**: la verificación final distingue «corregido con evidencia» de «sospechoso sin evidencia».

---

## 5. Diseño Técnico

### 5.1 Diagrama de arquitectura

```
[UI deuda]                          [MCP debt_bills_payment_date_update]
     |                                        |
     |  PUT /api/debt-bills/{id}/paid-at       |
     v                                        v
[internal/api] --> [internal/services/debt.go] --> [internal/storage/debt_bill.go]
                                                          |
                                                          v
                                                   [SQLite debt_bills]
```

### 5.2 Componentes

#### 5.2.1 Handler `UpdateDebtBillPaidAt`
- **Responsabilidad**: parsear `id`, `paid_at` y `expected_paid_at`; traducir errores de servicio a códigos HTTP.
- **Interfaz**: `PUT /api/debt-bills/{id}/paid-at`.
- **Ubicación**: `internal/api/debt_handlers.go` y registro en `internal/api/routes.go`.

#### 5.2.2 Servicio `UpdateBillPaidAt`
- **Responsabilidad**: validar formato, no-futuro, existencia, estado pagado y CAS; delegar el SQL.
- **Errores**: `ErrDebtBillNotFound`, `ErrDebtBillNotPaid`, `ErrPaidAtInvalid`, `ErrPaidAtConflict`.
- **Ubicación**: `internal/services/debt.go`.

#### 5.2.3 Storage `UpdatePaidAt`
- **Responsabilidad**: `UPDATE debt_bills SET paid_at = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ? AND status = 'paid' AND deleted_at IS NULL AND (? IS NULL OR substr(paid_at,1,10) = ?)`. `RowsAffected()==0` → reclasificar en el servicio.
- **Ubicación**: `internal/storage/debt_bill.go`.
- **Nota**: el CAS compara `substr(paid_at,1,10)` porque conviven tres formatos; después de la normalización la comparación es exacta.

#### 5.2.4 Cliente MCP `UpdateDebtBillPaidAt`
- **Responsabilidad**: `PUT` al endpoint con header `X-P40LA-Source: mcp` y decodificación de la cuota.
- **Ubicación**: `internal/mcp/api/debts.go` (método nuevo en `DebtBillsAPI`).

#### 5.2.5 Tool `debt_bills_payment_date_update`
- **Responsabilidad**: validar entrada, listar cuotas para verificar pertenencia y estado, previsualizar y ejecutar.
- **Ubicación**: `internal/mcp/tools/debts/payment_date.go`, registro en `internal/mcp/tools/debts/debts.go`.

#### 5.2.6 Frontend
- **Responsabilidad**: tratar `paid_at` como día de calendario cuando viene a medianoche UTC y mostrar la fecha y el badge sin corrimiento.
- **Ubicación**: `frontend/src/utils/paymentTiming.ts` (nueva función `paymentDay`), `frontend/src/pages/DebtBillsPage.tsx`, `frontend/src/components/PaymentPunctualityBadge.tsx`.

#### 5.2.7 Auditoría
- **Responsabilidad**: detectar grupos sospechosos y verificar la corrección.
- **Ubicación**: `scripts/sql/audit-debt-paid-at.sql` (nuevo, solo lectura) documentado en `docs/mcp/tools/debts.md`.

### 5.3 Modelo de datos

```
Entidad: debt_bills (sin cambios de esquema)
- id: INTEGER PK
- debt_id: INTEGER (FK debts)
- installment_number: INTEGER
- due_date: TEXT (YYYY-MM-DD)
- status: 'pending' | 'paid'
- paid_at: DATETIME → a partir de esta spec se escribe como YYYY-MM-DD
- payment_reference: TEXT
- deleted_at: DATETIME
```

### 5.4 APIs / Contratos

#### Endpoint: `PUT /api/debt-bills/{id}/paid-at`

**Request**:
```json
{
  "paid_at": "2026-01-15",
  "expected_paid_at": "2026-03-01"
}
```

**Response 200**: objeto `debt_bills` completo (mismo shape que `GET /api/debts/{id}/bills`), con `paid_at` en la fecha corregida.

**Response Error**:
```json
{ "error": "invalid_paid_at", "message": "La fecha de pago debe tener formato YYYY-MM-DD" }
```

| Código | HTTP | Cuándo |
|---|---|---|
| `invalid_id` | 400 | `id` no numérico o ≤ 0 |
| `invalid_request` | 400 | JSON inválido |
| `invalid_paid_at` | 400 | `paid_at` ausente, formato distinto de `YYYY-MM-DD` o fecha futura |
| `paid_at_conflict` | 409 | `expected_paid_at` no coincide con la fecha actual |
| `bill_not_paid` | 409 | La cuota no está pagada |
| `not_found` | 404 | Cuota inexistente o eliminada |
| `internal_error` | 500 | Falla de DB |

#### Tool MCP: `debt_bills_payment_date_update`

| Campo | Tipo | Obligatorio | Descripción |
|---|---|---|---|
| `debt_id` | integer | No | Si se envía, valida pertenencia deuda↔cuota |
| `bill_id` | integer | Sí | ID de la cuota |
| `paid_at` | string `YYYY-MM-DD` | Sí | Fecha real de la transacción (no la de la carga) |
| `expected_paid_at` | string `YYYY-MM-DD` | No | CAS: falla si la fecha actual no coincide |
| `dry_run` | boolean | No | Default `true`; escribe solo con `false` y compuerta |

Salida: `dry_run`, `updated`, `unchanged`, `status`, `debt_id`, `bill_id`, `debt_description`, `institution_name`, `currency_code`, `installment_number`, `due_date`, `amount`, `previous_paid_at`, `paid_at`, `days_vs_due`, `had_paid_at`, `message`.

Errores: `invalid_request`, `invalid_paid_at` (formato/futura), `invalid_bill`, `bill_not_paid`, `paid_at_conflict`, `not_found`, `writes_disabled`, `auth_failed`, `upstream_error`.

Anotaciones: `readOnlyHint=false`, `destructiveHint=true`, `idempotentHint=true`, `openWorldHint=false`.

### 5.5 Dependencias

- **Internas**: `internal/mcp/api/debts.go` (interfaz `DebtBillsAPI`), `internal/api/routes.go`, `internal/services/debt.go`, `internal/storage/debt_bill.go`, `frontend/src/utils/paymentTiming.ts`.
- **Externas**: ninguna nueva.

### 5.6 Procedimiento de corrección de datos

1. Copia de producción a `/tmp` con `.backup` (solo lectura) y auditoría sobre la copia.
2. Construir el mapa `deuda + cuota → fecha del comprobante` **fuera del repo** (los PDF no se commitean).
3. Ensayar el SQL sobre la copia y comparar conteos antes/después.
4. 🤖 Pedir al usuario detener el contenedor `p40la-ihost`.
5. `.backup` a `/app/data/backups/<fecha>-paid-at/`, `PRAGMA integrity_check`, descargar copia local.
6. Ejecutar dentro de `BEGIN/COMMIT` el `UPDATE` por `id` con `paid_at` y `updated_at`, más la normalización de formato.
7. Verificar: `integrity_check = ok`, cero grupos anómalos con evidencia, `date(paid_at)` legible en el 100%.
8. 🤖 Pedir al usuario arrancar el contenedor y confirmar en la UI.

---

## 6. Impacto en tools MCP

> Obligatorio (`DELIV-MCP-IMPACT`). Análisis con `./scripts/check-mcp-impact.sh --files <archivos>` y validación de un subagente (`DELIV-MCP-IMPACT-SUBAGENT`).

### 6.1 Tool nueva

| Tool | Entrypoint | Endpoints | Contrato |
|---|---|---|---|
| `debt_bills_payment_date_update` | `internal/mcp/tools/debts/payment_date.go` | `GET /api/debts/{id}/bills`, `PUT /api/debt-bills/{id}/paid-at` | Nueva; `dry_run` default `true`; escribe solo con compuerta; `readOnlyHint=false`, `destructiveHint=true`, `idempotentHint=true`, `openWorldHint=false` |

### 6.2 Tools de deudas afectadas funcionalmente

| Tool | ¿Afectada? | Motivo / ruta de dependencia | Contrato |
|---|---|---|---|
| `debt_bills_list` | Sí (datos) | tool `debts.go` → cliente `internal/mcp/api/reads.go` → `GET /api/debts/{id}/bills` y `GET /api/debt-bills` → `debt_handlers.go` → `services/debt.go` → `storage/debt_bill.go` → tabla `debt_bills`. Devuelve `paid_at` con la fecha corregida (la API serializa `time.Time` en RFC3339 a medianoche) | Mismo esquema; cambia el valor de `paid_at` |
| `debt_bills_pay` | Sí (descripción) | tool `pay.go` → cliente `internal/mcp/api/debts.go` → `PUT /api/debt-bills/{id}/pay` → `debt_handlers.go` → `services/debt.go` → `storage/debt_bill.go` → `debt_bills`. Se aclara que `paid_at` es la fecha de la transacción y se remite a la tool nueva | Cambia solo la descripción |
| `debt_bills_payment_reference_update` | Sí (descripción y salida) | tool `payment_reference.go` → cliente `internal/mcp/api/debts.go` → `PUT /api/debt-bills/{id}/payment-reference` → `debt_handlers.go` → `services/debt.go` → `storage/debt_bill.go` → `debt_bills`. Su salida incluye `paid_at` (RFC3339 a medianoche tras la normalización) | Cambia solo la descripción; el esquema no cambia |
| `debt_bills_payment_date_update` | Nueva | Ver 6.1 | Nueva |

### 6.3 Ruta compartida y tools reportadas por `shared.affects_all`

El manifiesto declara `internal/api/routes.go`, `internal/mcp/api/` y `internal/models/` en `shared.affects_all`. Como la spec agrega una ruta y un método al cliente, el analizador reporta **las 112 tools existentes** por recompilación del paquete compartido, además de la tool nueva: **113 tools en total**. Una vez declarada la tool en el manifiesto, el gate exige que esta sección mencione cada una:

`alerts_list`, `auto_fuel_logs_create`, `auto_fuel_logs_delete`, `auto_fuel_logs_list`, `auto_fuel_logs_update`, `auto_inspections_delete`, `auto_inspections_ignore`, `auto_inspections_list`, `auto_inspections_update`, `automation_accounts_list`, `automation_runs_list`, `auto_rentals_create`, `auto_rentals_delete`, `auto_rentals_list`, `auto_rentals_update`, `autos_create`, `autos_finance_summary`, `autos_inspection_alerts`, `autos_inspection_register`, `autos_insurance_register`, `autos_list`, `autos_maintenance_register`, `autos_update`, `bank_accounts_create`, `bank_accounts_search`, `bank_accounts_update`, `banks_create`, `bills_by_month`, `bills_generate`, `bills_list`, `bills_pay`, `bills_projection`, `bills_summary`, `budget_accounts_list`, `budget_categories_list`, `budget_month_view`, `budget_transactions_create`, `budget_transactions_delete`, `budget_transactions_get`, `budget_transactions_list`, `budget_transactions_update`, `credit_card_statements_get`, `credit_card_statements_list`, `credit_cards_create`, `credit_cards_search`, `credit_cards_update`, `debt_bills_list`, `debt_bills_pay`, `debt_bills_payment_date_update`, `debt_bills_payment_reference_update`, `entities_search`, `home_device_create`, `home_device_delete`, `home_device_get`, `home_device_list`, `home_device_status`, `home_device_type_create`, `home_device_type_list`, `home_device_update`, `home_maintenance_create`, `home_maintenance_get`, `home_maintenance_item_delete`, `home_maintenance_item_move`, `home_maintenance_item_update`, `home_maintenance_labor_register`, `home_maintenance_list`, `home_maintenance_supplies_register`, `home_maintenance_update`, `home_work_request_attachment_add`, `home_work_request_attachment_delete`, `home_work_request_attachment_list`, `home_work_request_attachment_upload_link`, `home_work_request_convert`, `home_work_request_create`, `home_work_request_get`, `home_work_request_list`, `home_work_request_status`, `home_work_request_update`, `homes_create`, `homes_delete`, `homes_get`, `homes_update`, `institutions_create`, `institutions_delete`, `institutions_update`, `pension_catalogs_list`, `pension_finance_summary`, `pension_month_summary`, `pension_records_create`, `pension_records_delete`, `pension_records_get`, `pension_records_list`, `pension_records_pay`, `pension_records_update`, `rental_home_status`, `rental_lease_get`, `rental_leases_list`, `rental_portfolio_summary`, `residential_expenses_create`, `residential_expenses_delete`, `residential_expenses_get`, `residential_expenses_list`, `residential_expenses_update`, `residentials_create`, `residentials_delete`, `residentials_get`, `residentials_list`, `residentials_update`, `services_create`, `services_delete`, `services_get`, `services_update`, `settings_status`.

**Impacto real**: nulo en el comportamiento de esas 112 tools; solo se recompila el paquete `internal/mcp/api`, se agrega una ruta en `internal/api/routes.go` y se actualiza el golden de contratos. Las únicas excepciones funcionales son las tres tools de deudas de §6.2.

### 6.4 Contrato y tests

- `docs/mcp/tools/impact.json`: agregar `debt_bills_payment_date_update` con:
  - `docs`: `docs/mcp/tools/debts.md`
  - `entrypoints`: `internal/mcp/tools/debts/payment_date.go`
  - `dependencies`: `internal/mcp/tools/debts/debts.go`, `internal/mcp/tools/debts/pay.go`, `internal/mcp/api/debts.go`, `internal/mcp/api/reads.go`, `internal/mcp/api/client.go`, `internal/mcp/config/config.go`, `internal/mcp/tools/toolkit/`, `internal/api/debt_handlers.go`, `internal/api/routes.go`, `internal/services/debt.go`, `internal/storage/debt_bill.go`, `internal/models/debt_bill.go`
  - `endpoints`: `PUT /api/debt-bills/{id}/paid-at`, `GET /api/debts/{id}/bills`
  - `tests`: `internal/mcp/tools/debts/payment_date_test.go`, `internal/mcp/tools/debts/debts_test.go`, `internal/mcp/api/debts_test.go`, `internal/mcp/tools/all/contract_test.go`, `internal/api/mcp_backend_contract_test.go`
  - Agregar `internal/mcp/api/debts.go` a las dependencias de `debt_bills_list`.
- `docs/mcp/tools/contracts.json`: regenerar con `go test ./internal/mcp/tools/all -run TestToolContracts -update-contracts` y revisar el diff (tool nueva + descripciones). El golden pasa de 112 a 113 tools (48 lectura / 65 escritura).
- Stubs que deben compilar: `contractAPI` (`internal/mcp/tools/all/contract_test.go`), `toolkitest.Fake`, `raceFake` de `internal/mcp/tools/debts/pay_test.go`.
- Tests nuevos: `internal/storage/debt_bill_test.go` (update, CAS, no pagada, eliminada), `internal/services/debt_paid_at_test.go`, `internal/api/debt_paid_at_test.go`, `internal/mcp/tools/debts/payment_date_test.go`, `internal/mcp/api/debts_test.go`.
- `internal/api/mcp_backend_contract_test.go`: extender el bloque de deudas; verificar `paid_at` corregido y `status`/`payment_reference` intactos.
- Tests de regresión por consumidores de `paid_at`: `internal/services/debt_history_test.go`, `internal/services/document_recognition_test.go`, `internal/services/debt_receipt_test.go`, `internal/storage/debt_test.go`.
- Comandos:
  ```bash
  go build ./...
  go test ./internal/mcp/...
  go test ./internal/api -run TestMCPBackendContract
  go test ./internal/services/... ./internal/storage/... ./internal/api/...
  ./scripts/check-mcp-impact.sh --staged --gate
  ./scripts/check-mcp-crud-coverage.sh --staged
  ./scripts/check-mcp-docs.sh --staged
  ```

**Documentación a actualizar en el mismo commit** (`DELIV-MCP-DOCS`, redacción delegada a un subagente):

| Archivo | Cambio |
|---|---|
| `docs/mcp/tools/debts.md` | Cuarta tool: entrada, salida, errores, regla de `paid_at` y auditoría |
| `docs/mcp/tools/README.md` | Conteo 112 → 113 y 64 → 65; fila nueva; aclarar `paid_at` como fecha de transacción |
| `docs/mcp/README.md` | Conteo y subsección |
| `docs/mcp/tools/impact.md` | Conteo y salida de ejemplo de `--check-map` |
| `docs/mcp/security.md` | Compuerta, confirmación humana y datos que viajan |
| `docs/mcp/configuration.md` | Compuerta y `dry_run` |

### 6.5 Cobertura CRUD

**Sin entidades CRUD nuevas ni migraciones.** `debt_bills` ya existe y esta spec solo agrega la edición de un campo (`paid_at`) sobre una cuota pagada; no crea ni elimina cuotas.

| Entidad | Estado en MCP | Tools existentes | Cubierto por esta spec |
|---|---|---|---|
| `debt_bills` | Cuotas administradas por el ciclo de vida de `debts`; sin alta/baja individual por MCP ni HTTP | `debt_bills_list`, `debt_bills_pay`, `debt_bills_payment_reference_update` | `debt_bills_payment_date_update` (edición de un campo) |

**Por qué no se declara `crud`**: el validador exige `create`, `update`, `delete` y `read`/`list` apuntando a tools existentes; `debt_bills` no tiene alta ni baja por MCP y crearlas excede el pedido (mismo criterio que SPEC-178). **Por qué no se declara `support`**: agregaría bookkeeping de las migraciones `0024`/`0030` sin aportar cobertura; `crud-coverage.json` no cambia. Si el proyecto decide exponer el ciclo de vida completo de cuotas por MCP, se abre una spec propia.

Validación subagente: explore — sesión ses_da9c7812cffeKELxGALFe3e2dJ — veredicto: aprobado con impacto controlado; agrega 1 tool y toca funcionalmente 3 tools de deudas; no cambia esquemas de entrada ni tablas, pero obliga a regenerar `contracts.json`, actualizar `impact.json`/docs, ajustar los fakes de `DebtBillsAPI` y declarar las 113 tools que reporta el gate por rutas compartidas; el riesgo funcional real está en la normalización de `paid_at` (contrato backend, badge, historial y matching de comprobantes), cubierto por los tests de regresión de 6.4.

**Manifest**: `docs/mcp/tools/impact.json`
**Contrato**: `docs/mcp/tools/contracts.json`

---

## 7. Criterios de Aceptación

### 7.1 Funcionales

- [ ] **CA-API-PAID-AT**: `PUT /api/debt-bills/{id}/paid-at` corrige `paid_at` de una cuota pagada, devuelve 200 y no toca `status`, `amount` ni `payment_reference`.
- [ ] **CA-API-PAID-AT-VALID**: formato distinto de `YYYY-MM-DD`, fecha futura, cuota pendiente, cuota inexistente y `expected_paid_at` distinto devuelven `invalid_paid_at`, `invalid_paid_at`, `bill_not_paid`, `not_found` y `paid_at_conflict` respectivamente.
- [ ] **CA-MCP-PAID-AT**: `debt_bills_payment_date_update` con `dry_run=true` (default) no escribe y describe el cambio; con `dry_run=false` y compuerta activa escribe; sin compuerta devuelve `writes_disabled`.
- [ ] **CA-MCP-PAID-AT-BILL**: la tool rechaza una cuota que no pertenece a la deuda (`invalid_bill`) y una cuota pendiente (`bill_not_paid`).
- [ ] **CA-MCP-PAID-AT-CONTRACT**: `TestToolContracts` pasa con el golden actualizado y revisado; `TestMCPBackendContract` verifica la cadena completa.
- [ ] **CA-DATA-PAID-AT**: las cuotas con comprobante quedan con la fecha del comprobante; los grupos anómalos con evidencia quedan en 0 en la auditoría.
- [ ] **CA-DATA-PAID-AT-NO-EVIDENCE**: las cuotas sospechosas sin comprobante no cambian y se reportan con conteos en el issue.
- [ ] **CA-DATA-FORMAT**: `paid_at` se escribe como `YYYY-MM-DD`; `date(paid_at)` devuelve la misma fecha en el 100% de las cuotas pagadas.
- [ ] **CA-UI-CALENDAR-DATE**: la fecha de pago mostrada coincide con la cargada en una zona UTC−6 y el badge no se corre un día.
- [ ] **CA-AUDIT**: `scripts/sql/audit-debt-paid-at.sql` lista los grupos sospechosos ordenados por cantidad y no escribe nada.
- [ ] **CA-BADGE**: en el detalle de la deuda corregida el badge muestra la diferencia real (0, pocos días o adelantado), no cientos de días.
- [ ] **CA-DATA-PRODCOPY**: la validación se corre sobre copia en `/tmp`; `data/app.db` no se toca.
- [ ] **CA-SEC-SYNTHETIC**: tests y ejemplos usan `demo-debt-001`, `2026-01-15`, `demo-account-001`.
- [ ] **CA-SEC-NO-PII**: ni la spec, ni el issue, ni los commits contienen fechas reales, montos, cuentas, nombres ni PDFs.

### 7.2 No funcionales

- [ ] **CA-NF-PERF**: la corrección de ~122 filas termina en < 5 s y la auditoría en < 1 s sobre la copia.
- [ ] **CA-NF-IHOST**: `go build ./...` y `go test ./...` en verde; binario sin dependencias nuevas.
- [ ] **CA-NF-INTEGRITY**: `PRAGMA integrity_check` devuelve `ok` después de la escritura.
- [ ] **CA-NF-CONSUMERS**: historial por mes, `MAX(paid_at)`, `debtMonthlyAggregation`, `debtPayoff` y el scoring de comprobantes coinciden antes/después del cambio en los casos no afectados.

### 7.3 Testing

- **Unit tests**: parseo/validación de fecha, CAS en storage, errores de servicio, extracción de fecha de calendario en el frontend.
- **Integration tests**: handler con DB temporal; tool MCP con fake; contrato backend↔MCP.
- **E2E manual**: 🤖 server local con copia de producción; navegar a la deuda corregida y verificar el badge y la fecha.
- **Datos**: auditoría antes/después sobre copia de producción.

---

## 8. Plan de Implementación

| Fase | Descripción | Estimación | Dependencias |
|---|---|---|---|
| 1 | Storage + servicio + handler + ruta `/paid-at` con tests | 0,5 día | Ninguna |
| 2 | Cliente MCP + tool `debt_bills_payment_date_update` + manifiesto + contrato + docs | 1 día | Fase 1 |
| 3 | Fecha de calendario en el frontend + script de auditoría y normalización | 0,5 día | Fase 1 |
| 4 | Corrección real de datos con comprobantes (backup, contenedor detenido, verificación) | 0,5 día | Fases 1-3 y 🤖 confirmación |
| 5 | Documentación `docs/mcp/` por subagente y validación manual | 0,5 día | Fase 2 |

### 8.2 Milestones

1. **MVP**: endpoint + tool + normalización + fecha de calendario; datos de la deuda con comprobantes corregidos.
2. **V1.0**: auditoría documentada y reporte de grupos sin evidencia.

---

## 9. Riesgos y Mitigaciones

| Riesgo | Probabilidad | Impacto | Mitigación |
|---|---|---|---|
| Corregir con una fecha equivocada del comprobante | Media | Alto | Mapeo cuota↔fecha revisado; `dry_run`, CAS y backup previo |
| Escritura en producción con el contenedor activo | Baja | Alto | `DATA-PROD-WRITE`: contenedor detenido, backup e `integrity_check` |
| Cambiar el contrato MCP y romper clientes | Media | Medio | Golden regenerado y revisado; fakes de `DebtBillsAPI` actualizados; `TestToolContracts` y `TestMCPBackendContract` |
| La normalización cambia el matching de comprobantes | Media | Medio | `document_recognition_test.go` y `debt_receipt_test.go` verdes; comparar candidatos antes/después |
| Historial y reportes cambian de mes | Alta | Medio | Efecto buscado; validar con copia de producción y documentar la diferencia |
| Deudas sin comprobante quedan con fechas erróneas | Alta | Medio | Se reportan con conteos y quedan pendientes de decisión del usuario |
| Filas legacy con formato ` +0000 UTC` rompen SQL | Media | Bajo | Normalización en la misma operación y criterio `CA-DATA-FORMAT` |

---

## 10. Notas y Referencias

- Reglas: `docs/rules/20-ui.md` (N/A), `30-ux.md` (N/A), `40-data.md`, `50-security.md`, `60-testing.md`, `70-delivery.md`.
- Specs relacionadas: SPEC-054 (modelo de deudas), SPEC-122 (comprobantes PDF), SPEC-127 (reconocimiento de comprobantes), SPEC-128 (semáforo de puntualidad), SPEC-177 y SPEC-178 (tools MCP de cuotas).
- Acceso al iHost: `docs/ssh-ihost-access.md`.
- Auditoría: `scripts/sql/audit-debt-paid-at.sql` (nuevo).

---

## 11. Historial de Cambios

| Fecha | Autor | Descripción |
|---|---|---|
| 2026-12-08 | opencode | Creación inicial con diagnóstico verificado contra copia de producción |
| 2026-12-08 | opencode | Implementación: endpoint `/paid-at`, tool `debt_bills_payment_date_update`, normalización de `paid_at`, `paymentDay` en el frontend y auditoría SQL. Ensayo de la corrección sobre copia: 38 comprobantes mapeados, 36 cuotas cambian de fecha (delta −1 a +9 días contra el vencimiento) y 21 filas legacy de formato quedan normalizadas; las cuotas 23 y 24 no tienen comprobante y no se tocan |
| 2026-12-08 | opencode | Merge a `main` (`3a4f905f`), paso a `released` y `release.sh` ejecutado: app `v0.5.40` y MCP `mcp-v0.6.15` publicados; bump `dc70f2fc`. La corrección de las 36 cuotas se ejecuta después por MCP |
| 2026-12-08 | opencode | Corrección ejecutada por MCP con `debt_bills_payment_date_update` (`dry_run` previo + `expected_paid_at`): 36 cuotas corregidas, 2 sin comprobante (23 y 24) sin tocar. Auditoría post-corrección: la diferencia contra el vencimiento queda entre −1 y +9 días en las cuotas con evidencia; quedan 37 filas legacy con formato ` +0000 UTC` en otras deudas, pendiente de normalización con la DB detenida |
| 2026-12-08 | opencode | Cuotas 23 y 24 corregidas con datos del extracto bancario aportados por el usuario (fecha y referencia de la transacción), sin comprobante PDF: quedan con fecha real y referencia, y siguen sin archivo adjunto |
