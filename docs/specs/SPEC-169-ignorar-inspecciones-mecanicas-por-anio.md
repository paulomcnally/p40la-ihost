---
title: "Ignorar inspecciones mecánicas por año en autos"
id: "SPEC-169"
status: "released"
author: "opencode"
created: "2026-11-29"
updated: "2026-11-29"
github_issue: 172
release: "2026-11-29: app v0.5.27 (workflow 46238035264), MCP mcp-v0.6.7 multi-arch (workflow 46238037232), merge 3e70a830, bump f0a2d3a5, issue #172 cerrado"
---

# Ignorar inspecciones mecánicas por año en autos

**ID**: SPEC-169  
**Estado**: released  
**Autor**: opencode  
**Release**: 2026-11-29 — app `v0.5.27` (workflow `46238035264`); MCP `mcp-v0.6.7` multi-arch (workflow `46238037232`); merge `3e70a830`; bump `f0a2d3a5`; issue #172 cerrado  
**Creado**: 2026-11-29  
**Actualizado**: 2026-11-29

---

## 1. Resumen Ejecutivo

Hoy la pestaña **Inspecciones** del detalle de un auto solo permite registrar inspecciones con fecha, centro, resultado y costo. Cuando un año anterior se inspeccionó pero el comprobante se perdió, o directamente se omitió, el cronograma sigue mostrando ese año como pendiente y no hay forma de distinguir «no se hizo» de «se hizo pero no hay registro». El usuario termina con años viejos marcados como vencidos para siempre y sin claridad sobre cuáles realmente faltan.

Esta spec agrega la opción **Ignorar** dentro de la misma pestaña. Abre un modal donde se elige el año y se puede escribir un motivo opcional; el año queda registrado como **atendido/ignorado**, sin costo y sin centro de inspección, y el cronograma lo salta al calcular el próximo vencimiento. La lista sigue mostrando los registros normales y suma los ignorados en la misma línea de tiempo, con un badge propio y el motivo. Los registros existentes se conservan sin cambios.

La solución extiende la entidad `auto_inspections` con un tercer resultado (`ignored`) en lugar de crear una tabla paralela: es el mismo hecho anual, cambia su estado. La migración `0068` hace un rebuild de la tabla para relajar `institution_id`/`performed_at` solo en las filas ignoradas, agrega un `CHECK` que ata la nulabilidad al estado y un índice único parcial que impide dos ignorados para el mismo auto/año. En el iHost el costo es una migración de tabla chica al arrancar, sin dependencias ni procesos nuevos.

> **Las reglas no se copian en la spec.** Se citan por ID desde `docs/rules/` y se declaran en la sección 2.

---

## 2. Cumplimiento de reglas

Reglas del proyecto aplicables a esta spec (índice: `docs/rules/00-index.md`).

| Regla | Cómo la cumple la spec | Criterio |
|---|---|---|
| `ARCH-STACK` | Se usan Go, SQLite, `net/http`, React y Tailwind existentes; sin dependencias nuevas. | `CA-ARCH-STACK` |
| `ARCH-FOLDERS` | Los cambios viven en `internal/{models,services,storage,api}` y `frontend/src`; la migración en `migrations/`. | `CA-ARCH-FOLDERS` |
| `ARCH-LAYERS` | Validación y reglas en `services/`; SQL solo en `storage/`; el handler solo parsea y responde; el modelo no importa DB ni HTTP. | `CA-ARCH-LAYERS` |
| `ARCH-MODULES` | N/A justificado: se modifica código legacy de autos; no se crea un módulo nuevo con namespace. | — |
| `ARCH-MCP-TOOLS-MAP` | La tool nueva y las afectadas se declaran en `docs/mcp/tools/impact.json`; el contrato se regenera en el mismo ciclo. | `CA-ARCH-MCP-TOOLS-MAP` |
| `ARCH-GO` | Código en inglés, `gofmt`, errores explícitos y sin ignorar `error`. | `CA-ARCH-GO` |
| `ARCH-IHOST` | Una migración de tabla chica al arrancar; sin procesos, dependencias ni RAM adicional en el add-on. | `CA-ARCH-IHOST` |
| `ARCH-CONFIG` | N/A justificado: no se modifican `opencode.json` ni las instrucciones del proyecto. | — |
| `UI-SELECT` | El año del modal se elige con `Select` (buscable cuando hay muchos años); no se usa `<select>` nativo. | `CA-UI-SELECT` |
| `UI-SELECT-ADD` | N/A justificado: el modal no crea ni agrega entidades desde un dropdown. | — |
| `UI-NUMBER-INPUT` | N/A justificado: el año es una opción de `Select`, no un campo numérico libre; no se agrega `<input type="number">`. | — |
| `UI-INPUT-TOKENS` | El `textarea` del motivo usa `bg-card`, `text-text` y `placeholder:text-text-secondary`; sin colores hardcodeados. | `CA-UI-INPUT-TOKENS` |
| `UI-DARKMODE` | El modal, la fila ignorada y el detalle se verifican en darkmode. | `CA-UI-DARKMODE` |
| `UI-TOGGLE` | N/A justificado: no se agrega ningún booleano de entidad o configuración. | — |
| `UI-LIST-PATTERN` | La pestaña mantiene cards, `CardMenu` de 3 puntos y estado vacío; no se agregan formularios inline. | `CA-UI-LIST-PATTERN` |
| `UI-CREATE-MENU` | «Agregar inspección» e «Ignorar» viven en el mismo `CardMenu` de la pestaña; no se agregan botones azules de alta. | `CA-UI-CREATE-MENU` |
| `UI-EDIT-LABEL` | La acción de edición de inspecciones normales sigue usando `app.edit`; las filas ignoradas no ofrecen edición. | `CA-UI-EDIT-LABEL` |
| `UI-TABS` | N/A justificado: no se agrega ni modifica ningún tab; se reutiliza el tab `Inspecciones` existente. | — |
| `UI-I18N` | Claves nuevas en `frontend/public/i18n/{es,en}.json` con paridad; `check:i18n` pasa. | `CA-UI-I18N` |
| `UI-STYLE` | El modal usa `rounded-ios`, `shadow-ios`, `bg-card` y la escala tipográfica existente. | `CA-UI-STYLE` |
| `UI-GUARDRAIL` | `check:ui`, `check:i18n` y `check:numbers` pasan; no se agrega `<select>` ni checkbox nativo. | `CA-UI-GUARDRAIL` |
| `UX-BACK` | N/A justificado: no se agregan rutas; el detalle `/autos/{id}/inspections/{inspection_id}` ya existe y ya tiene retorno en el header. | — |
| `UX-MODAL` | El modal no cierra por click fuera, usa `z-[60]`, tiene X y Cancelar visibles incluso guardando, y el overlay bloquea el fondo. | `CA-UX-MODAL` |
| `UX-MODAL-CONFIRM` | N/A justificado: no se agrega confirmación por palabra; el borrado de un ignorado usa el `DeleteModal` existente. | — |
| `UX-DETAIL-ACTIONS` | En el detalle de un registro ignorado, Eliminar vive en el `CardMenu`; no hay íconos sueltos. | `CA-UX-DETAIL-ACTIONS` |
| `UX-DETAIL-READONLY` | El detalle de un registro ignorado es de solo lectura: muestra año, badge y motivo; no ofrece Editar. | `CA-UX-DETAIL-READONLY` |
| `UX-PREREQ` | El backend valida que el auto exista (`404`) y el frontend solo abre el modal desde el detalle de un auto existente. | `CA-UX-PREREQ` |
| `UX-EMPTY` | Si no hay años pendientes, el modal muestra un estado vacío explicativo y deshabilita la acción. | `CA-UX-EMPTY` |
| `UX-LOADING` | El botón «Ignorar año» se deshabilita mientras guarda; la lista muestra su estado de carga actual. | `CA-UX-LOADING` |
| `UX-FEEDBACK` | Error de validación junto al campo; toast de éxito al ignorar; el 409 se muestra en el modal. | `CA-UX-FEEDBACK` |
| `UX-FORMS` | El modal tiene una acción primaria («Ignorar año») y una secundaria («Cancelar»); el año es obligatorio y el motivo opcional. | `CA-UX-FORMS` |
| `DATA-SQLITE` | Migración SQLite sin ORM; `journal_mode=WAL` intacto; la migración corre en una transacción. | `CA-DATA-SQLITE` |
| `DATA-MIGRATIONS` | `migrations/0068_auto_inspection_ignored.up.sql` y `.down.sql`, con rebuild reversible y pérdida documentada en el down. | `CA-DATA-MIGRATIONS` |
| `DATA-NO-DROP` | No se toca `data/app.db`; los tests usan DB sintética en `/tmp` y la validación usa una copia de producción. | `CA-DATA-NO-DROP` |
| `DATA-PRODCOPY` | La migración se valida contra una copia `.backup` en `/tmp`, comparando conteos y filas, y se borra al terminar. | `CA-DATA-PRODCOPY` |
| `DATA-PROD-WRITE` | N/A justificado: la feature escribe por la API; no se ejecuta SQL directo sobre el volumen de producción. | — |
| `DATA-PROTECTED-SCHEMA` | N/A justificado: no se tocan `debts` ni `debt_bills`. | — |
| `SEC-NO-PII` | Spec, issue, tests y ejemplos usan solo datos sintéticos `demo-*`; no se pegan filas reales. | `CA-SEC-NO-PII` |
| `SEC-SYNTHETIC` | Auto `DEMO-001`, centro `Centro Demo`, motivo `demo: ...`, montos ficticios. | `CA-SEC-SYNTHETIC` |
| `SEC-PRODCOPY` | La copia de producción vive solo en `/tmp` y se borra al terminar. | `CA-SEC-PRODCOPY` |
| `SEC-COMMIT` | `git diff --cached` revisado antes del commit; solo la spec en este modo. | `CA-SEC-COMMIT` |
| `SEC-HOOKS` | Hooks instalados; prohibido `--no-verify` sin autorización. | `CA-SEC-HOOKS` |
| `SEC-INCIDENT` | Si se filtra un secreto o PII, se rota, se purga del árbol y de la historia y se documenta. | `CA-SEC-INCIDENT` |
| `SEC-LOGS` | Los ejemplos de logs se describen con IDs y conteos, sin datos reales. | `CA-SEC-LOGS` |
| `TEST-LOCAL` | `go build ./...`, `go test ./...`, guardrails de UI y build de Vite antes del commit. | `CA-TEST-LOCAL` |
| `TEST-MCP-CONTRACT` | `go test ./internal/mcp/...` y `TestMCPBackendContract`; golden `contracts.json` regenerado y revisado. | `CA-TEST-MCP-CONTRACT` |
| `TEST-SERVER` | `./scripts/check-server.sh` antes de avisar al usuario. | `CA-TEST-SERVER` |
| `TEST-KILLALL` | Solo `killall`, nunca `pkill`. | `CA-TEST-KILLALL` |
| `TEST-TESTUSER` | Prueba autenticada con `./scripts/create-test-user.sh` y `/tmp/cookies.txt`. | `CA-TEST-TESTUSER` |
| `TEST-USER-FLOW` | Antes de cerrar la implementación se pide validación manual con 🤖. | `CA-TEST-USER-FLOW` |
| `TEST-ROBOT` | Las preguntas de flujo usan 🤖. | `CA-TEST-ROBOT` |
| `TEST-CHECKLIST` | Se completa la checklist pre-release. | `CA-TEST-CHECKLIST` |
| `DELIV-WORKTREE` | Todo el trabajo ocurre en `/home/paulomcnally/github/p40la-ihost-spec-169` (`feature/SPEC-169`). | `CA-DELIV-WORKTREE` |
| `DELIV-CONFIRM` | Merge a `main` y push autorizados explícitamente por el usuario; sin `--force`. | `CA-DELIV-CONFIRM` |
| `DELIV-COMMIT` | Mensaje `SPEC-169: spec draft`. | `CA-DELIV-COMMIT` |
| `DELIV-RELEASE` | Release `v0.5.27`/`mcp-v0.6.7` documentado en frontmatter, cuerpo y README; label y issue actualizados. | — |
| `DELIV-CHECKRELEASE` | Verificado en `main`: spec `released`, issue #172 cerrado y sin specs colgadas de esta feature. | — |
| `DELIV-HOOKS` | Hooks instalados en el worktree; sin `--no-verify`. | `CA-DELIV-HOOKS` |
| `DELIV-MCP-DOCS` | `docs/mcp/tools/autos.md`, `README.md` y `contracts.json` se actualizan en el mismo ciclo que la tool. | `CA-DELIV-MCP-DOCS` |
| `DELIV-MCP-DOCS-SUBAGENT` | La redacción de `docs/mcp/` se delega a un subagente y el principal la revisa. | `CA-DELIV-MCP-DOCS-SUBAGENT` |
| `DELIV-MCP-IMPACT` | Sección completa con tools afectadas, ruta de dependencia y contrato. | `CA-DELIV-MCP-IMPACT` |
| `DELIV-MCP-IMPACT-SUBAGENT` | `Validación subagente:` registrada con agente, sesión y veredicto. | `CA-DELIV-MCP-IMPACT-SUBAGENT` |
| `DELIV-MCP-CRUD` | `auto_inspections` conserva create/read/list/update/delete; la migración 0068 se declara en `crud-coverage.json`. | `CA-DELIV-MCP-CRUD` |
| `DELIV-LABELS` | El issue de GitHub usa `spec/draft` y no se cambia en este modo. | `CA-DELIV-LABELS` |
| `DELIV-DOCKER` | `release.sh` publicó las imágenes app y MCP multi-arch (`linux/amd64`, `linux/arm/v7`, `linux/arm64`). | — |
| `DELIV-DEPLOY` | Imágenes publicadas; el deploy al iHost lo ejecuta el usuario desde su UI. | — |
| `DELIV-ESCALATION` | Si la spec queda bloqueada más de 3 días, se documenta y se escala. | `CA-DELIV-ESCALATION` |

---

## 3. Requerimientos

### 3.1 Requerimientos Funcionales (P0 - Obligatorios)

1. **REQ-001 — Opción «Ignorar» en la pestaña Inspecciones.** En `/autos/{id}?tab=inspecciones`, el `CardMenu` de la pestaña ofrece, además de «Agregar inspección», la opción «Ignorar». Al elegirla se abre un modal y no se navega a otra ruta.
2. **REQ-002 — Modal de año y motivo.** El modal tiene:
   - un `Select` obligatorio con el año a ignorar, preseleccionado con el primer año pendiente;
   - un `textarea` opcional «Motivo (opcional)», que acepta vacío o texto libre;
   - una línea que explica la consecuencia: el año quedará atendido/ignorado, no se registra costo ni centro y el próximo vencimiento se recalcula;
   - acciones «Cancelar» e «Ignorar año»;
   - X visible y cierre solo por Cancelar/X, nunca por click fuera (`UX-MODAL`).
3. **REQ-003 — Alta del año ignorado.** `POST /api/autos/{id}/inspections/ignored` con `{"inspection_year": <año>, "reason": "<texto opcional>"}` crea un registro con `result='ignored'`, `amount=0`, `currency_id=NULL`, `institution_id=NULL` y `performed_at=NULL`. Responde `201` con el registro creado.
4. **REQ-004 — Motivo opcional.** `reason` puede ir vacío, ausente o con texto. Se guarda en `notes` con `TrimSpace`; no hay mínimo ni máximo propio (se hereda el comportamiento actual de `notes`). El registro se muestra con la etiqueta «Motivo» cuando es ignorado.
5. **REQ-005 — Año válido.** El año debe ser `>= auto.year + 2` (misma primera inspección que el flujo normal) y `<= año actual`. Un año futuro o anterior responde `400 invalid_request` con un mensaje accionable.
6. **REQ-006 — Sin duplicados ni conflicto con aprobadas.** No se puede ignorar un año que ya tiene una inspección `approved` ni un registro `ignored` para el mismo auto. Ambos casos responden `409 inspection_year_conflict` con un mensaje que indica el motivo. Un año con una inspección `rejected` sí se puede ignorar porque la rechazada no completa el ciclo.
7. **REQ-007 — El año ignorado cuenta como atendido.** `BuildInspectionSchedule` calcula `next_due_year` como el primer año del calendario que no está en `approved_years` **ni** en `ignored_years`. `status` y `days_until_due` se derivan de ese próximo año. El cronograma expone `ignored_years` además de `approved_years` y `rejected_years`.
8. **REQ-008 — Alertas y listado de autos.** `Alerts` incluye los años ignorados al calcular el estado de cada auto, de modo que un auto con todos los años cubiertos por aprobadas/ignoradas deja de aparecer vencido. `GET /api/autos/{id}/inspections` sigue devolviendo `items` con las inspecciones normales e ignoradas y el `schedule` actualizado.
9. **REQ-009 — La lista muestra ambos tipos.** La pestaña Inspecciones renderiza las filas normales como hoy y las ignoradas con:
   - año de inspección;
   - badge «Ignorada» (neutro, distinto de Aprobada/Rechazada);
   - el motivo si existe;
   - sin centro, sin costo y sin moneda;
   - acciones «Ver» y «Eliminar» en el `CardMenu`.
   El contador del tab incluye ambos tipos.
10. **REQ-010 — Detalle de un ignorado de solo lectura.** `/autos/{id}/inspections/{inspection_id}` de un registro ignorado muestra año, badge «Ignorada» y motivo; no muestra centro, costo ni adjuntos; el `CardMenu` solo ofrece «Eliminar», no «Editar».
11. **REQ-011 — Borrado reversible.** `DELETE /api/autos/{id}/inspections/{inspection_id}` sigue funcionando para un registro ignorado. Al borrarlo, el año vuelve a quedar pendiente y el cronograma se recalcula. La UI usa el `DeleteModal` existente con un texto que explica que el año volverá a figurar como pendiente.
12. **REQ-012 — Migración compatible.** La migración `0068` hace rebuild de `auto_inspections` para:
    - permitir `result='ignored'`;
    - volver nullable `performed_at` e `institution_id`;
    - agregar un `CHECK` que exige `performed_at`/`institution_id` no nulos para `approved`/`rejected` y nulos, costo 0 y moneda nula para `ignored`;
    - agregar un índice único parcial `(auto_id, inspection_year) WHERE result='ignored'`;
    - preservar ids, filas, índices y `sqlite_sequence`.
    Los registros existentes quedan idénticos.
13. **REQ-013 — Tool MCP de alta.** Se agrega `auto_inspections_ignore` con `auto_id`, `inspection_year`, `reason` opcional y `dry_run` por defecto `true`; con `false` exige la compuerta de escritura existente. Reutiliza la API y devuelve el registro y el cronograma.
14. **REQ-014 — Tools existentes coherentes.** `auto_inspections_list` devuelve los ignorados en `items` y `ignored_years` en `schedule`; `auto_inspections_delete` puede borrar un ignorado; `auto_inspections_update` rechaza editar un ignorado con un error accionable que indica usar `auto_inspections_delete`; `autos_inspection_register` no cambia; `autos_inspection_alerts` refleja el nuevo cálculo.
15. **REQ-015 — i18n y guardrails.** Todas las claves nuevas existen en `frontend/public/i18n/es.json` y `en.json`; `check:ui`, `check:i18n` y `check:numbers` pasan; el modal se verifica en darkmode.

### 3.2 Requerimientos Funcionales (P1 - Importantes)

1. **REQ-016 — Años pendientes en el modal.** El `Select` ofrece solo los años entre `first_due_year` y el año actual que no estén aprobados ni ignorados. Si no queda ninguno, muestra «No hay años pendientes por ignorar» y deshabilita «Ignorar año».
2. **REQ-017 — Resumen de años ignorados.** El bloque de cronograma de la pestaña muestra una línea «Años ignorados: 2023, 2024» cuando `schedule.ignored_years` no está vacío, para que el usuario vea de un vistazo qué años ya están cubiertos.
3. **REQ-018 — Motivo con etiqueta propia.** En la lista y el detalle, el texto de un ignorado se rotula «Motivo» (no «Notas»), aunque se persista en la columna `notes`.
4. **REQ-019 — Toast de éxito.** Al guardar un ignorado se muestra un toast «Año ignorado» y se recarga el listado sin recargar la página.

### 3.3 Requerimientos Funcionales (P2 - Deseables)

1. **REQ-020 — Editar el motivo de un ignorado.** Fuera de alcance: para corregirlo se borra y se vuelve a crear. Se documenta como mejora futura.
2. **REQ-021 — Adjuntos en ignorados.** Fuera de alcance: el modal no ofrece adjuntos y el detalle oculta la sección. El endpoint de adjuntos existente no cambia.
3. **REQ-022 — Ignorar años futuros.** Fuera de alcance: el año máximo es el actual. Se documenta como supuesto para validación.

### 3.4 Requerimientos No Funcionales

- **Rendimiento**: el listado hace las mismas consultas que hoy más una consulta de años ignorados por auto; la tabla chica y los índices existentes mantienen la respuesta por debajo de 1 segundo en LAN. El rebuild de `0068` es O(filas) y en un parque típico termina en milisegundos.
- **Memoria**: sin procesos ni dependencias nuevas; el binario Go no cambia de orden de magnitud.
- **Almacenamiento**: se agrega un índice único parcial; no se agregan columnas ni tablas. El rebuild reescribe `auto_inspections` una vez.
- **Seguridad**: todos los endpoints siguen detrás de `authMiddleware`; el motivo es texto libre sin datos sensibles obligatorios. No se agregan permisos.
- **Disponibilidad**: la migración corre al arrancar; si falla, el server no levanta (comportamiento actual) y se restaura la copia previa.
- **iHost**: sin Node.js en runtime, sin dependencias nuevas y sin cambios de configuración del contenedor.

---

## 4. Investigación y Decisiones Técnicas

### 4.1 Contexto investigado

**Código actual verificado en el worktree (base `7bb170b0`, 2026-11-29):**

- `auto_inspections` nace en `migrations/0042_create_auto_maintenance_inspection.up.sql` con `performed_at TEXT NOT NULL`, `inspection_year INTEGER NOT NULL`, `institution_id INTEGER NOT NULL`, `result TEXT NOT NULL CHECK (result IN ('approved','rejected'))`, `notes TEXT NOT NULL DEFAULT ''` y FKs a `autos` (`ON DELETE CASCADE`) e `institutions`. La migración `0066_auto_inspection_cost.up.sql` agrega `amount REAL NOT NULL DEFAULT 0 CHECK (amount >= 0)` y `currency_id INTEGER REFERENCES currencies(id)`.
- `models.AutoInspection` (`internal/models/auto_inspection.go:7-19`) expone `PerformedAt string`, `InstitutionID int64`, `Result string`, `Notes string`, `Amount float64` y `CurrencyID *int64`. `AutoInspectionDetail` agrega `InstitutionName`, `CurrencyCode` y `Attachments`. `InspectionSchedule` (`:42-50`) expone `ApprovedYears` y `RejectedYears`; `AutoInspectionList` (`:53-56`) expone `Items` y `Schedule`.
- `AutoInspectionService.List` (`internal/services/auto_inspection.go:43-68`) consulta las filas, los años aprobados y los rechazados, y llama `BuildInspectionSchedule`. `Create` (`:79-96`) y `Update` (`:99-119`) pasan por `validate` (`:161-221`), que exige fecha no futura, resultado `approved|rejected`, año entre `auto.year+2` y `performed_at.year()+1`, institución de categoría `mechanical_inspection`, costo no negativo y moneda si el costo es mayor que cero. `Alerts` (`:137-159`) usa `ApprovedYearsByAuto` y calcula el estado de todos los autos.
- `BuildInspectionSchedule` (`internal/services/inspection_schedule.go:13-53`) calcula `first_due_year = autoYear + 2`, avanza `next_due_year` mientras el año esté en `approvedYears`, y deriva `status`/`days_until_due` del 1 de enero de ese año. Las rechazadas no completan el ciclo.
- `AutoInspectionStorage` (`internal/storage/auto_inspection.go`) tiene `ListByAuto` (`:23-50`), `GetByID` (`:53-74`), `Create` (`:77-107`), `Update` (`:110-133`), `Delete` (`:136-148`), `YearsByResult` (`:151-172`), `ApprovedYearsByAuto` (`:175-196`) y el scanner (`:202-216`) que escanea `institution_id` en `int64` sin `COALESCE`.
- El handler (`internal/api/auto_inspection_handlers.go`) expone listar, obtener, crear, editar, borrar y alertas; las rutas están en `internal/api/routes.go:185-192` con patrones Go 1.22 (`GET /api/autos/{id}/inspections/{inspection_id}`). Un segmento literal `ignored` tiene prioridad sobre `{inspection_id}` en `ServeMux`, por lo que `POST/GET /api/autos/{id}/inspections/ignored` no colisiona.
- `respondAutoRecordError` (`internal/api/auto_maintenance_handlers.go:204-224`) mapea errores centinela a 404/400; hay que agregar el 409 del conflicto de año.
- El migrador (`internal/db/db.go:16,39-108`) abre la DB con `_pragma=foreign_keys(1)` y `journal_mode(WAL)`, y **desactiva `foreign_keys` durante el loop de migraciones** (precedente SPEC-167) para permitir rebuilds con hijos. Cada `.up.sql` corre en una transacción. El trabajo previo `migrations/0064_services_scope_institutions_scope.up.sql` es el precedente exacto de rebuild con `PRAGMA defer_foreign_keys=ON`, `CREATE TABLE ..._new`, copia, `DROP`, `RENAME`, recreación de índices y `PRAGMA foreign_key_check`.
- El frontend tiene `InspectionModal` (`frontend/src/components/InspectionModal.tsx:140-298`) con `z-[60]`, sin cierre por click fuera, X + Cancelar + Guardar; `AutoShowPage` (`frontend/src/pages/AutoShowPage.tsx:560-660`) lista las inspecciones con badge binario aprobada/rechazada y `CardMenu` con Ver/Eliminar; `AutoInspectionShowPage` (`frontend/src/pages/AutoInspectionShowPage.tsx:66-114`) muestra el detalle y el bloque de adjuntos. Los tipos están en `frontend/src/types/index.ts:392-425` y el cliente en `frontend/src/api/index.ts:320-331`.
- La fuente de verdad i18n es `frontend/public/i18n/{es,en}.json`; `frontend/scripts/sync-i18n.cjs` la copia a `frontend/src/i18n` durante el build. Las claves actuales de `autos.inspections` incluyen `add`, `edit`, `cycle_year`, `result_approved`, `result_rejected`, `notes`, `delete_title` y `delete_subtitle`.
- El MCP expone `autos_inspection_register`, `auto_inspections_list`, `auto_inspections_update`, `auto_inspections_delete` y `autos_inspection_alerts`. El manifiesto `docs/mcp/tools/impact.json` declara `internal/models/`, `internal/mcp/api/`, `internal/db/` y `migrations/` dentro de `shared.affects_all`, por lo que el analizador marcará todas las tools; `docs/mcp/tools/crud-coverage.json` ya declara `auto_inspections` con create/read/list/update/delete (`autos_inspection_register`, `auto_inspections_list`, `auto_inspections_update`, `auto_inspections_delete`) y la migración `0066`.

**Investigación externa (consultada 2026-11-29):**

- SQLite permite un subconjunto limitado de `ALTER TABLE`: renombrar tabla/columna, agregar columna y borrar columna. Quitar `NOT NULL`, cambiar un `CHECK` o cambiar el tipo exige el procedimiento de rebuild de 12 pasos ([SQLite ALTER TABLE](https://sqlite.org/lang_altertable.html)). La versión embebida por `modernc.org/sqlite v1.32.0` es SQLite 3.46.0; `ALTER COLUMN ... DROP NOT NULL` recién aparece en 3.53.0, por lo que no está disponible.
- El procedimiento oficial exige: desactivar FKs fuera de la transacción, abrir transacción, recordar índices/triggers/vistas, crear `new_X`, copiar con columnas explícitas, `DROP X`, `RENAME new_X TO X`, recrear índices/triggers/vistas, `PRAGMA foreign_key_check` y commit. Advierte que renombrar la tabla vieja primero puede corromper referencias en triggers, vistas y FKs; el repo ya tiene el orden correcto en `0064` y un antecedente incorrecto en `0006`.
- `PRAGMA foreign_keys` es no-op dentro de una transacción; el runner ya lo desactiva antes de abrirla, lo que cumple el paso 1 y el 12 sin cambios adicionales ([SQLite PRAGMA](https://sqlite.org/pragma.html#pragma_foreign_keys)).
- Los índices parciales son nativos en SQLite y permiten un único `ignored` por `(auto_id, inspection_year)` sin restringir las inspecciones reales repetidas ([SQLite Partial Indexes](https://sqlite.org/partialindex.html)).
- Modelado: un estado `ignored` en la misma entidad es preferible a una tabla de excepciones cuando el sujeto es el mismo hecho anual; la alternativa obliga a duplicar integridad y a que cada lector recuerde unir dos fuentes ([Microsoft database design basics](https://support.microsoft.com/en-us/topic/database-design-basics-ed2159cf-1e30-401a-8084-bd4f9c9ca1f5), [Fowler Special Case](https://martinfowler.com/eaaCatalog/specialCase.html), [PostgreSQL enums](https://www.postgresql.org/docs/current/datatype-enum.html)).
- UX: el modal debe pedir lo mínimo, explicar la consecuencia concreta en vez de «¿estás seguro?», usar verbos en los botones, no encadenar confirmaciones y ofrecer una salida reversible ([NN/g web form design](https://www.nngroup.com/articles/web-form-design/), [NN/g confirmation dialogs](https://www.nngroup.com/articles/confirmation-dialog/), [Apple HIG Modality](https://developer.apple.com/design/human-interface-guidelines/modality), [NN/g required fields](https://www.nngroup.com/articles/required-fields/)).

### 4.2 Opciones evaluadas

| Opción | Pros | Contras | Decisión |
|---|---|---|---|
| **A. Extender `auto_inspections` con `result='ignored'`** + rebuild para relajar `institution_id`/`performed_at` + `CHECK` de estado + índice único parcial | Un solo sujeto y una sola query; la unicidad por auto/año es declarativa; el cronograma y las alertas leen una tabla; los consumidores existentes ven el nuevo estado en `items`; no se duplica integridad | Requiere rebuild de tabla; `performed_at`/`institution_id` pasan a nullable condicional; hay que actualizar badges y el detalle | ✅ **Seleccionada** |
| **B. Tabla nueva `auto_inspection_ignored`** + `UNION` en lectura | Migración aditiva, no toca filas existentes | No puede garantizar unicidad entre tablas sin triggers; duplica FKs y lecturas; cada consumidor (lista, alertas, finanzas, MCP) debe recordar unir dos fuentes; suma 4 tools MCP y una entidad CRUD nueva | ❌ Rechazada |
| **C. Columna booleana `is_ignored`** manteniendo `institution_id NOT NULL` | Cambio mínimo de esquema | Sigue exigiendo un centro ficticio o `0`, viola la FK; el costo y la fecha quedan ambiguos; no expresa el estado | ❌ Rechazada |
| **D. Guardar el año ignorado en `notes` de una inspección rechazada** | Cero migración | Contamina el resultado, rompe reportes y el cronograma; no es consultable ni único | ❌ Rechazada |
| **E. Lookup table `inspection_results`** | Agregar estados futuros sin rebuild | Introduce una tabla y un join para un conjunto estático de 3 valores; el `CHECK` es suficiente | ❌ Rechazada (documentada como evolución) |
| **F. Tabla de excepciones con triggers de unicidad** | Aditiva y con integridad | Triggers y lógica duplicada; mayor superficie de error que un índice único parcial | ❌ Rechazada |

### 4.3 Decisiones arquitectónicas (ADRs)

**ADR-001: `result='ignored'` en la misma entidad, con nulabilidad condicional**
- **Contexto**: «ignorar un año» es el mismo hecho anual que una inspección, pero sin fecha de realización, sin centro y sin costo. El esquema actual exige los tres.
- **Decisión**: extender `result` con `ignored`, volver nullable `performed_at` e `institution_id`, y expresar la invariante en un `CHECK` de tabla: `approved`/`rejected` exigen ambos no nulos; `ignored` exige ambos nulos, `amount=0` y `currency_id NULL`.
- **Consecuencias**: una sola tabla y una sola query para el cronograma; el costo es un rebuild único y la semántica de los campos nulos debe documentarse. La API expone `performed_at=""`, `institution_id=0` e `institution_name=""` para los ignorados (con `COALESCE`) para no romper los tipos existentes.

**ADR-002: Rebuild de `auto_inspections` siguiendo el procedimiento de SQLite y el precedente 0064**
- **Contexto**: SQLite 3.46 no permite quitar `NOT NULL` ni cambiar el `CHECK` con `ALTER TABLE`.
- **Decisión**: migración `0068` con `PRAGMA defer_foreign_keys=ON`, `CREATE TABLE auto_inspections_new`, copia con lista explícita de columnas, `DROP TABLE auto_inspections`, `RENAME`, recreación de los dos índices, índice único parcial nuevo, reset de `sqlite_sequence` y `PRAGMA foreign_key_check`. El runner ya desactiva FKs fuera de la transacción.
- **Consecuencias**: la migración es atómica (rollback si falla) y preserva ids; el `down` borra los ignorados (no hay forma de representarlos en el esquema viejo) y se documenta la pérdida.

**ADR-003: El año ignorado completa el ciclo**
- **Contexto**: el usuario quiere que un año recordado como hecho/ignorado deje de figurar como pendiente.
- **Decisión**: `next_due_year` avanza sobre `approved ∪ ignored`; `rejected` no completa. El cronograma expone `ignored_years` para que la UI muestre qué años están cubiertos por esta vía.
- **Consecuencias**: si el usuario ignora un año por error, el próximo vencimiento se corre; se mitiga con el borrado reversible (P1) y un texto claro en el modal.

**ADR-004: Un único endpoint nuevo y reutilización del CRUD existente**
- **Contexto**: el MCP ya tiene create/read/list/update/delete para `auto_inspections`; una tabla nueva obligaría a 4 tools y una entidad CRUD nueva.
- **Decisión**: solo se agrega `POST /api/autos/{id}/inspections/ignored` y la tool `auto_inspections_ignore`. El listado, el detalle y el borrado reutilizan los endpoints y tools existentes. La edición de un ignorado se bloquea con un error que indica borrar y volver a crear.
- **Consecuencias**: menos superficie MCP y menos duplicación; el contrato de `auto_inspections_list` cambia solo en datos (nuevo valor de `result` y `schedule.ignored_years`), no en el esquema de entrada.

**ADR-005: Valores cero en la API para los campos ausentes**
- **Contexto**: `Inspection` y `AutoInspection` usan `string`/`int64` para fecha e institución; cambiarlos a punteros rompería tipos de TypeScript y clientes MCP.
- **Decisión**: el storage usa `COALESCE(i.performed_at, '')` y `COALESCE(i.institution_id, 0)`; el JSON mantiene los campos con `""` y `0`. El discriminador es `result='ignored'`.
- **Consecuencias**: compatibilidad de shape; los consumidores deben mirar `result` antes de interpretar fecha/institución. Se documenta en `docs/mcp/tools/autos.md`.

---

## 5. Diseño Técnico

### 5.1 Diagrama de arquitectura

```
[AutoShowPage · tab Inspecciones]
        │  CardMenu: Agregar / Ignorar
        ▼
[IgnoreInspectionModal] --POST /api/autos/{id}/inspections/ignored--> [AutoInspectionHandlers]
        │                                                              │
        │                                                              ▼
        │                                                   [AutoInspectionService.Ignore]
        │                                                              │
        ▼                                                              ▼
[GET /api/autos/{id}/inspections] <── [AutoInspectionService.List] ── [AutoInspectionStorage]
        │                                                              │
        ▼                                                              ▼
[AutoShowPage · lista + schedule]                                [SQLite auto_inspections]
        │
        └── [AutoInspectionShowPage · detalle ignorado de solo lectura]

[MCP auto_inspections_ignore] --POST--> [AutoInspectionHandlers] --> ...
[MCP auto_inspections_list/alerts] --GET--> [misma cadena]
```

### 5.2 Componentes

#### 5.2.1 Backend — modelo y storage

- **Responsabilidad**: representar el estado `ignored`, leer/escribir las filas y calcular los años que completan el ciclo.
- **Cambios**:
  - `internal/models/auto_inspection.go`
    - agregar `InspectionResultIgnored = "ignored"`;
    - agregar `IgnoredYears []int64` a `InspectionSchedule` (`json:"ignored_years"`);
    - agregar `AutoInspectionIgnoreInput` con `InspectionYear int64` y `Reason string`;
    - mantener `AutoInspection`/`AutoInspectionDetail` sin cambios de campos (los valores cero representan los ausentes).
  - `internal/storage/auto_inspection.go`
    - `ListByAuto` y `GetByID`: `COALESCE(i.performed_at, '')` y `COALESCE(i.institution_id, 0)` para escanear sin punteros;
    - `CreateIgnored(ctx, autoID, year, reason)` que inserta `performed_at=NULL`, `institution_id=NULL`, `result='ignored'`, `notes=reason`, `amount=0`, `currency_id=NULL`;
    - `HasApprovedYear(ctx, autoID, year) (bool, error)`;
    - `IgnoredExists(ctx, autoID, year) (bool, error)`;
    - `IgnoredYearsByAuto(ctx) (map[int64][]int64, error)` análogo a `ApprovedYearsByAuto`;
    - mapear el error del índice único parcial a `ErrInspectionIgnoredExists` en el servicio (o prevalidar y dejar la constraint como red de seguridad).
- **Ubicación**: `internal/models/auto_inspection.go`, `internal/storage/auto_inspection.go`.

#### 5.2.2 Backend — servicio y cronograma

- **Responsabilidad**: validar el año, aplicar las reglas de conflicto, crear el registro y recalcular el cronograma/alertas.
- **Cambios**:
  - `AutoInspectionService.Ignore(ctx, autoID, input)`:
    1. `requireAuto`;
    2. validar `inspection_year >= auto.Year+2` y `<= s.now().Year()`;
    3. `HasApprovedYear` → `ErrInspectionYearApproved`;
    4. `IgnoredExists` → `ErrInspectionIgnoredExists`;
    5. `CreateIgnored` con `strings.TrimSpace(reason)`;
    6. devolver `get(ctx, autoID, created.ID)`.
  - `Update`: si la fila actual es `ignored`, devolver `ErrInspectionIgnoredReadOnly` (no se edita).
  - `List`: obtener `approved`, `rejected` e `ignored` y llamar `BuildInspectionSchedule(auto.Year, approved, rejected, ignored, s.now())`.
  - `Alerts`: obtener `ApprovedYearsByAuto` e `IgnoredYearsByAuto` y pasar ambos al cronograma.
  - `BuildInspectionSchedule(autoYear int64, approvedYears, rejectedYears, ignoredYears []int64, today time.Time)`: `completed = approved ∪ ignored`; `next_due_year` avanza mientras el año esté en `completed`; expone `IgnoredYears` ordenado y único.
- **Ubicación**: `internal/services/auto_inspection.go`, `internal/services/inspection_schedule.go`, `internal/services/auto_records.go` (nuevos errores centinela).

#### 5.2.3 Backend — API HTTP

- **Responsabilidad**: exponer el alta y mapear errores.
- **Cambios**:
  - `AutoInspectionHandlers.IgnoreInspection` (nuevo handler): parsea `auto_id`, decodifica `AutoInspectionIgnoreInput`, llama `service.Ignore` y responde `201`.
  - Ruta: `mux.Handle("POST /api/autos/{id}/inspections/ignored", authMiddleware(...))` en `internal/api/routes.go`, antes o después de las rutas con `{inspection_id}` (el patrón literal gana en `ServeMux`).
  - `respondAutoRecordError`: `ErrInspectionYearApproved` y `ErrInspectionIgnoredExists` → `409 inspection_year_conflict`; `ErrInspectionIgnoredReadOnly` → `409 inspection_ignored_read_only` con un hint que indica borrar y volver a crear.
  - `ignore` no requiere `institution_id` ni `currency_id`; no se agregan campos al `POST /inspections` normal.

#### 5.2.4 Frontend — modal y lista

- **Responsabilidad**: permitir elegir el año y el motivo, y mostrar ambos tipos de registro.
- **Cambios**:
  - `frontend/src/components/IgnoreInspectionModal.tsx` (nuevo): props `autoId`, `years: number[]`, `defaultYear`, `onSaved`, `onCancel`; estado `inspectionYear`, `reason`, `submitting`, `error`; usa `Select` y `textarea`; renderiza la consecuencia; muestra estado vacío si `years` está vacío; llama `api.autos.ignoreInspection`; `onSaved` recarga.
  - `frontend/src/pages/AutoShowPage.tsx`: opción «Ignorar» en el `CardMenu` de la pestaña; estado `showIgnoreModal`; cálculo de `pendingYears` desde `schedule.first_due_year`, `schedule.approved_years`, `schedule.ignored_years` y el año actual; render de filas con rama `item.result === 'ignored'`; línea de años ignorados; toast.
  - `frontend/src/pages/AutoInspectionShowPage.tsx`: rama `ignored` (título por año, badge neutro, motivo, sin centro/costo/adjuntos, sin Editar, Eliminar en `CardMenu`).
  - `frontend/src/types/index.ts`: `AutoInspectionResult` incluye `'ignored'`; `InspectionSchedule.ignored_years: number[]`; `AutoInspectionIgnoreInput`.
  - `frontend/src/api/index.ts`: `ignoreInspection(id, body)`.
  - `frontend/public/i18n/{es,en}.json`: claves nuevas (ver 5.6).
- **Ubicación**: `frontend/src/components/IgnoreInspectionModal.tsx`, `frontend/src/pages/AutoShowPage.tsx`, `frontend/src/pages/AutoInspectionShowPage.tsx`, `frontend/src/types/index.ts`, `frontend/src/api/index.ts`.

#### 5.2.5 MCP

- **Responsabilidad**: exponer el alta de un año ignorado y documentar el nuevo estado.
- **Cambios**:
  - `internal/mcp/tools/autos/inspection.go`: nuevo `InspectionIgnoreInput` y handler `inspectionIgnore` con `auto_id`, `inspection_year`, `reason`, `dry_run`; valida y llama `client.IgnoreInspection`; devuelve `WriteOutput` con `status`, `inspection` y `schedule`.
  - `internal/mcp/tools/autos/inspection_crud.go`: `autoInspectionsUpdate` detecta `current.Result == "ignored"` y devuelve `invalid_request` con hint para usar `auto_inspections_delete`; `autoInspectionsList` ya devuelve `schedule.ignored_years` al serializar el tipo.
  - `internal/mcp/tools/autos/results.go`: agregar hints para `inspection_year_conflict` («Ese año ya tiene una inspección aprobada o un registro ignorado; usá auto_inspections_list para verificarlo.») y `inspection_ignored_read_only` («Los registros ignorados no se editan; borralos con auto_inspections_delete y volvé a crearlos.»).
  - `internal/mcp/api/autos.go`: `InspectionSchedule.IgnoredYears []int64`, tipo `InspectionIgnoreRequest` y método `IgnoreInspection(ctx, autoID, req)`.
  - `internal/mcp/tools/autos/tools.go`: registrar `auto_inspections_ignore`.
- **Ubicación**: `internal/mcp/tools/autos/`, `internal/mcp/api/autos.go`.

### 5.3 Modelo de datos

**Entidad: `auto_inspections` (extendida)**

| Campo | Tipo | Regla |
|---|---|---|
| `id` | INTEGER PK AUTOINCREMENT | igual que hoy |
| `auto_id` | INTEGER NOT NULL | FK `autos(id) ON DELETE CASCADE` |
| `performed_at` | TEXT NULL | NOT NULL para `approved`/`rejected`; NULL para `ignored` |
| `inspection_year` | INTEGER NOT NULL | año del ciclo |
| `institution_id` | INTEGER NULL | NOT NULL para `approved`/`rejected`; NULL para `ignored`; FK `institutions(id)` |
| `result` | TEXT NOT NULL | `approved` \| `rejected` \| `ignored` |
| `notes` | TEXT NOT NULL DEFAULT '' | notas normales o motivo del ignorado |
| `amount` | REAL NOT NULL DEFAULT 0 | `>= 0`; `0` para `ignored` |
| `currency_id` | INTEGER NULL | FK `currencies(id)`; NULL para `ignored` |
| `created_at` / `updated_at` | DATETIME | igual que hoy |

**Invariante (`CHECK` de tabla):**

```sql
CHECK (
  (result IN ('approved','rejected')
     AND performed_at IS NOT NULL
     AND institution_id IS NOT NULL)
  OR
  (result = 'ignored'
     AND performed_at IS NULL
     AND institution_id IS NULL
     AND amount = 0
     AND currency_id IS NULL)
)
```

**Índices:**
- `idx_auto_inspections_auto_year (auto_id, inspection_year DESC, id DESC)` (existente, recrear);
- `idx_auto_inspections_institution (institution_id)` (existente, recrear);
- `idx_auto_inspections_ignored_year UNIQUE (auto_id, inspection_year) WHERE result='ignored'` (nuevo).

No se agregan tablas ni columnas nuevas.

### 5.4 APIs / Contratos

#### Endpoint: `POST /api/autos/{id}/inspections/ignored`

**Request**:
```json
{
  "inspection_year": 2023,
  "reason": "demo: se realizó pero no se conserva el comprobante"
}
```

**Response 201**:
```json
{
  "id": 42,
  "auto_id": 7,
  "performed_at": "",
  "inspection_year": 2023,
  "institution_id": 0,
  "institution_name": "",
  "result": "ignored",
  "notes": "demo: se realizó pero no se conserva el comprobante",
  "amount": 0,
  "attachments": [],
  "created_at": "2026-11-29T00:00:00Z",
  "updated_at": "2026-11-29T00:00:00Z"
}
```
> `currency_id`/`currency_code` se omiten por `omitempty` al ser `nil`/vacíos.

**Response 400**:
```json
{
  "error": "invalid_request",
  "message": "el año de inspección no puede ser anterior a 2022"
}
```

**Response 409**:
```json
{
  "error": "inspection_year_conflict",
  "message": "el año 2023 ya tiene una inspección aprobada o un registro ignorado"
}
```

**Response 404**:
```json
{
  "error": "not_found",
  "message": "el auto no existe"
}
```

#### Endpoint: `GET /api/autos/{id}/inspections` (extendido)

**Response 200**:
```json
{
  "items": [
    {
      "id": 10,
      "auto_id": 7,
      "performed_at": "2024-03-15",
      "inspection_year": 2024,
      "institution_id": 3,
      "institution_name": "Centro Demo",
      "result": "approved",
      "notes": "",
      "amount": 40,
      "currency_id": 1,
      "currency_code": "USD",
      "attachments": [],
      "created_at": "2024-03-15T00:00:00Z",
      "updated_at": "2024-03-15T00:00:00Z"
    },
    {
      "id": 42,
      "auto_id": 7,
      "performed_at": "",
      "inspection_year": 2023,
      "institution_id": 0,
      "institution_name": "",
      "result": "ignored",
      "notes": "demo: se realizó pero no se conserva el comprobante",
      "amount": 0,
      "attachments": [],
      "created_at": "2026-11-29T00:00:00Z",
      "updated_at": "2026-11-29T00:00:00Z"
    }
  ],
  "schedule": {
    "first_due_year": 2022,
    "next_due_year": 2025,
    "next_due_date": "2025-01-01",
    "status": "overdue",
    "days_until_due": -333,
    "approved_years": [2024],
    "rejected_years": [],
    "ignored_years": [2023]
  }
}
```

#### Endpoint: `DELETE /api/autos/{id}/inspections/{inspection_id}` (sin cambios)

Borra una inspección normal o ignorada. Para un ignorado, el año vuelve a quedar pendiente. Responde `200 {"message":"Inspección eliminada"}`.

#### Endpoint: `PUT /api/autos/{id}/inspections/{inspection_id}` (guardia)

Si la fila es `ignored`, responde `409 inspection_ignored_read_only` con un mensaje que indica borrar y volver a crear. El flujo normal no cambia.

### 5.5 Migración `0068`

**Up** (`migrations/0068_auto_inspection_ignored.up.sql`), siguiendo el orden de `0064`:

```sql
-- SPEC-169: un año puede marcarse como inspección ignorada.
PRAGMA defer_foreign_keys=ON;

CREATE TABLE auto_inspections_new (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    auto_id INTEGER NOT NULL,
    performed_at TEXT,
    inspection_year INTEGER NOT NULL,
    institution_id INTEGER,
    result TEXT NOT NULL CHECK (result IN ('approved', 'rejected', 'ignored')),
    notes TEXT NOT NULL DEFAULT '',
    amount REAL NOT NULL DEFAULT 0 CHECK (amount >= 0),
    currency_id INTEGER REFERENCES currencies(id),
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (auto_id) REFERENCES autos(id) ON DELETE CASCADE,
    FOREIGN KEY (institution_id) REFERENCES institutions(id),
    CHECK (
        (result IN ('approved', 'rejected')
            AND performed_at IS NOT NULL
            AND institution_id IS NOT NULL)
        OR
        (result = 'ignored'
            AND performed_at IS NULL
            AND institution_id IS NULL
            AND amount = 0
            AND currency_id IS NULL)
    )
);

INSERT INTO auto_inspections_new
    (id, auto_id, performed_at, inspection_year, institution_id, result, notes, amount, currency_id, created_at, updated_at)
SELECT
    id, auto_id, performed_at, inspection_year, institution_id, result, notes, amount, currency_id, created_at, updated_at
FROM auto_inspections;

DROP TABLE auto_inspections;
ALTER TABLE auto_inspections_new RENAME TO auto_inspections;

CREATE INDEX IF NOT EXISTS idx_auto_inspections_auto_year
    ON auto_inspections(auto_id, inspection_year DESC, id DESC);
CREATE INDEX IF NOT EXISTS idx_auto_inspections_institution
    ON auto_inspections(institution_id);
CREATE UNIQUE INDEX IF NOT EXISTS idx_auto_inspections_ignored_year
    ON auto_inspections(auto_id, inspection_year) WHERE result = 'ignored';

-- Conservar el contador de AUTOINCREMENT.
DELETE FROM sqlite_sequence WHERE name IN ('auto_inspections', 'auto_inspections_new');
INSERT INTO sqlite_sequence (name, seq)
SELECT 'auto_inspections', COALESCE(MAX(id), 0) FROM auto_inspections;

PRAGMA foreign_key_check;
```

**Down** (`migrations/0068_auto_inspection_ignored.down.sql`): elimina los adjuntos lógicos de los ignorados, elimina los ignorados (pérdida documentada), reconstruye la tabla con el esquema de `0042` + `0066` (`performed_at`/`institution_id` NOT NULL, `CHECK` de dos resultados), recrea los dos índices originales y resetea `sqlite_sequence`. Los registros normales se preservan.

```sql
-- SPEC-169 down: el esquema viejo no puede representar ignorados.
DELETE FROM auto_attachments
WHERE owner_type = 'inspection'
  AND owner_id IN (SELECT id FROM auto_inspections WHERE result = 'ignored');
DELETE FROM auto_inspections WHERE result = 'ignored';
-- ... rebuild a performed_at/institution_id NOT NULL y CHECK approved/rejected ...
```

**Validación**: sobre una copia `.backup` de producción en `/tmp`, comparar antes/después: `COUNT(*)` total, `COUNT(*)` por `result`, `MIN/MAX(id)`, checksum de una muestra de columnas y `PRAGMA foreign_key_check`. No se escribe en producción.

### 5.6 i18n (claves nuevas)

En `frontend/public/i18n/es.json` y `en.json`, dentro de `autos.inspections`:

| Clave | es | en |
|---|---|---|
| `ignore` | Ignorar | Ignore |
| `ignore_title` | Ignorar año de inspección | Ignore inspection year |
| `ignore_year` | Año a ignorar | Year to ignore |
| `ignore_reason` | Motivo (opcional) | Reason (optional) |
| `reason` | Motivo | Reason |
| `ignore_reason_placeholder` | Ej. se realizó pero no se conserva el comprobante | E.g. it was done but the receipt was not kept |
| `ignore_hint` | El año quedará como atendido/ignorado; no se registra costo ni centro y el próximo vencimiento se recalcula. | The year will be marked as handled/ignored; no cost or center is recorded and the next due date is recalculated. |
| `ignore_confirm` | Ignorar año | Ignore year |
| `ignore_success` | Año ignorado | Year ignored |
| `ignore_empty` | No hay años pendientes por ignorar. | There are no pending years to ignore. |
| `ignored` | Ignorada | Ignored |
| `ignored_years` | Años ignorados | Ignored years |
| `delete_ignored_title` | Eliminar año ignorado | Delete ignored year |
| `delete_ignored_subtitle` | ¿Quitar el registro ignorado del año {year}? El año volverá a figurar como pendiente. | Remove the ignored record for {year}? The year will become pending again. |
| `ignore_conflict` | Ese año ya tiene una inspección aprobada o un registro ignorado. | That year already has an approved inspection or an ignored record. |

### 5.7 Dependencias

- **Internas**: `internal/models`, `internal/storage`, `internal/services`, `internal/api`, `internal/mcp/api`, `internal/mcp/tools/autos`, `frontend/src`.
- **Externas**: ninguna nueva. Se mantienen Go stdlib, `modernc.org/sqlite`, React, Tailwind y Vite.

---

## 6. Impacto en tools MCP

> Obligatorio (`DELIV-MCP-IMPACT`). Verificado con `./scripts/check-mcp-impact.sh --files ...` y validado por subagente (`DELIV-MCP-IMPACT-SUBAGENT`).

### 6.1 Veredicto

**Sí hay impacto MCP.** El cambio toca `internal/models/`, `internal/mcp/api/`, `internal/db/` y `migrations/`, que están en `shared.affects_all` del manifiesto; el analizador marca las **75 tools existentes** y la tool nueva pasa a 76. Funcionalmente cambian `auto_inspections_list`, `auto_inspections_update`, `auto_inspections_delete`, `autos_inspection_alerts` y se agrega `auto_inspections_ignore`. El contrato de entrada de las tools existentes no cambia; el de salida de `auto_inspections_list` suma `schedule.ignored_years` y puede devolver `result: "ignored"` en `items`.

### 6.2 Tools con impacto funcional

| Tool | ¿Afectada? | Motivo / ruta de dependencia | Contrato |
|---|---|---|---|
| `auto_inspections_ignore` | **Sí — nueva** | Tool (`internal/mcp/tools/autos/inspection.go`) → `POST /api/autos/{id}/inspections/ignored` → `AutoInspectionHandlers.IgnoreInspection` → `AutoInspectionService.Ignore` → `AutoInspectionStorage.CreateIgnored` → `auto_inspections` | **Nueva**: `auto_id`, `inspection_year`, `reason` opcional, `dry_run` default true; devuelve `status`, `inspection`, `schedule`; errores `invalid_request`, `inspection_year_conflict`, `not_found`, `writes_disabled` |
| `auto_inspections_list` | **Sí — datos** | Tool (`inspection_crud.go:52`) → `GET /api/autos/{id}/inspections` → `AutoInspectionService.List` → `AutoInspectionStorage.ListByAuto` | **Cambia la salida**: `items` puede incluir `result: "ignored"` con `performed_at=""`, `institution_id=0`, `amount=0`; `schedule` agrega `ignored_years`; `count` (hoy `len(items)`) incluye los ignorados. El input no cambia |
| `autos_inspection_alerts` | **Sí — comportamiento** | Tool (`internal/mcp/tools/fleet/fleet.go`) → `GET /api/autos/inspection-alerts` → `AutoInspectionService.Alerts` → `ApprovedYearsByAuto` + `IgnoredYearsByAuto` | **Sin cambio de schema**: los años ignorados completan el ciclo y pueden cambiar `status`/`next_due_*` |
| `auto_inspections_update` | **Sí — guardia** | Tool (`inspection_crud.go:75-164`) → `GET /api/autos/{id}/inspections` + `PUT /api/autos/{id}/inspections/{inspection_id}` → `AutoInspectionService.Update` | **Sin cambio de schema**: rechaza editar un `ignored` con `invalid_request` y hint para borrar; el flujo normal no cambia |
| `auto_inspections_delete` | **Sí — alcance** | Tool (`inspection_crud.go:166-209`) → `GET /api/autos/{id}/inspections` + `DELETE /api/autos/{id}/inspections/{inspection_id}` | **Sin cambio de schema**: ahora puede borrar una fila `ignored`; el año vuelve a quedar pendiente |
| `autos_inspection_register` | **No — sin cambio** | Crea solo `approved`/`rejected`; no acepta `ignored`; la validación de año/institución sigue igual | Sin cambios |
| `autos_finance_summary` | **No — sin cambio** | La consulta de inspecciones en `internal/storage/auto_rental.go:215-222` filtra `amount > 0` y `currency_id` no nulo; los ignorados no suman gasto | Sin cambios |
| `autos_list`, `autos_create`, `autos_update`, `autos_maintenance_register`, `autos_insurance_register` | **Sí — dependencia de manifiesto** | Declaran `internal/models/`, `internal/storage/auto_inspection.go` o `internal/services/auto_inspection.go` en `dependencies`; el cálculo de alertas y el modelo cambian | Sin cambios de schema (verificar con tests) |

### 6.3 Tools nombradas por el gate (75 existentes + 1 nueva)

`alerts_list`, `auto_inspections_delete`, `auto_inspections_list`, `auto_inspections_update`, `auto_rentals_create`, `auto_rentals_delete`, `auto_rentals_list`, `auto_rentals_update`, `automation_accounts_list`, `automation_runs_list`, `autos_create`, `autos_finance_summary`, `autos_inspection_alerts`, `autos_inspection_register`, `autos_insurance_register`, `autos_list`, `autos_maintenance_register`, `autos_update`, `bank_accounts_create`, `bank_accounts_search`, `bank_accounts_update`, `banks_create`, `bills_by_month`, `bills_generate`, `bills_list`, `bills_pay`, `bills_projection`, `bills_summary`, `budget_accounts_list`, `budget_categories_list`, `budget_month_view`, `budget_transactions_create`, `budget_transactions_list`, `credit_card_statements_get`, `credit_card_statements_list`, `credit_cards_create`, `credit_cards_search`, `credit_cards_update`, `debt_bills_list`, `entities_search`, `home_maintenance_create`, `home_maintenance_get`, `home_maintenance_item_delete`, `home_maintenance_item_move`, `home_maintenance_item_update`, `home_maintenance_labor_register`, `home_maintenance_list`, `home_maintenance_supplies_register`, `home_maintenance_update`, `home_work_request_attachment_add`, `home_work_request_attachment_delete`, `home_work_request_attachment_list`, `home_work_request_attachment_upload_link`, `home_work_request_convert`, `home_work_request_create`, `home_work_request_get`, `home_work_request_list`, `home_work_request_status`, `home_work_request_update`, `homes_create`, `homes_update`, `institutions_create`, `institutions_delete`, `institutions_update`, `pension_catalogs_list`, `pension_month_summary`, `rental_home_status`, `rental_lease_get`, `rental_leases_list`, `rental_portfolio_summary`, `services_create`, `services_delete`, `services_get`, `services_update`, `settings_status`, `auto_inspections_ignore`.

Las que no tienen impacto funcional aparecen solo por `shared.affects_all` (`internal/models/`, `internal/mcp/api/`, `internal/db/`, `migrations/`).

### 6.4 Cobertura CRUD

`DELIV-MCP-CRUD`: la entidad `auto_inspections` ya está declarada y conserva sus cinco operaciones; la migración `0068` se agrega a su entrada en `docs/mcp/tools/crud-coverage.json`. No se crea una entidad nueva.

| Entidad | Create | Read / List | Update | Delete |
|---|---|---|---|---|
| `auto_inspections` | `autos_inspection_register` (+ `auto_inspections_ignore` para el estado ignorado) | `auto_inspections_list` | `auto_inspections_update` | `auto_inspections_delete` |

- `auto_inspections_ignore` es una tool de escritura (`readOnlyHint=false`) que crea una fila `result='ignored'`; no reemplaza el alta normal.
- `auto_inspections_list` cubre `read` y `list` (`readOnlyHint=true`).
- `auto_inspections_update` y `auto_inspections_delete` son de escritura (`readOnlyHint=false`).
- `crud-coverage.json`: en la entrada `auto_inspections`, agregar `SPEC-169` a `specs` y `0068_auto_inspection_ignored.up.sql`/`.down.sql` a `migrations`.

### 6.5 Manifiesto, contrato y documentación

- **Manifest**: `docs/mcp/tools/impact.json` — agregar `auto_inspections_ignore` (entrypoint `internal/mcp/tools/autos/inspection.go`, dependencies `internal/mcp/tools/autos/`, `internal/mcp/api/autos.go`, `internal/api/auto_inspection_handlers.go`, `internal/services/auto_inspection.go`, `internal/storage/auto_inspection.go`, `internal/models/auto_inspection.go`; endpoints `POST /api/autos/{id}/inspections/ignored`; tests `internal/mcp/tools/autos/tools_test.go`, `protocol_test.go`, `internal/mcp/tools/all/contract_test.go`). Actualizar `dependencies`/`tests` de `auto_inspections_list`, `auto_inspections_update`, `auto_inspections_delete` y `autos_inspection_alerts` si cambian.
- **Contrato**: `docs/mcp/tools/contracts.json` — regenerar con `go test ./internal/mcp/tools/all -run TestToolContracts -update-contracts`, revisar el diff y confirmar `auto_inspections_ignore` + la descripción actualizada de `auto_inspections_list` (menciona ignorados y `ignored_years`). El golden no congela `output_schema`, por lo que el cambio de salida se valida con tests y documentación, no con el diff del contrato.
- **Cobertura CRUD**: `docs/mcp/tools/crud-coverage.json` — agregar `SPEC-169` y las migraciones `0068` a `auto_inspections`.
- **Docs**: `docs/mcp/tools/autos.md` (nueva sección «Ignorar un año», semántica de `result=ignored`, valores `""`/`0`, `count` que incluye ignorados, borrado reversible, guardia de update), `docs/mcp/tools/README.md` (catálogo y conteos: 75 → 76 tools, 35 lectura + 40 escritura → 35 lectura + 41 escritura) y `docs/mcp/README.md` si lista tools. Delegar la redacción a un subagente (`DELIV-MCP-DOCS-SUBAGENT`).
- **DTOs MCP**: `internal/mcp/api/autos.go` (`InspectionSchedule.IgnoredYears []int64`, `IgnoreInspection`, input).
- **Tests**: `go test ./internal/mcp/...`, `go test ./internal/api -run TestMCPBackendContract`, `./scripts/check-mcp-impact.sh --staged --gate`, `./scripts/check-mcp-crud-coverage.sh --staged`. **Gap preexistente**: `TestMCPBackendContract` hoy no ejercita inspecciones (`internal/api/mcp_backend_contract_test.go` no asigna `autoInspection` ni llama a los endpoints de inspección); la spec exige agregar cobertura de listado/alta ignorada para que el contrato real no derive.

**Validación subagente**: `explore` — sesión `ses_dd9f34a78ffeBSL5G5ni40g0l7` — veredicto: **sí hay impacto MCP**. El analizador marca las 75 tools existentes por `shared.affects_all` (`internal/models/`, `internal/mcp/api/`, `internal/db/`, `migrations/`); la tool nueva suma 76. La alternativa A (extender `auto_inspections`) es viable y no crea entidad CRUD nueva, pero cambia la salida de `auto_inspections_list` (`result=ignored` con `performed_at=""`/`institution_id=0`, `schedule.ignored_years`, `count` que incluye ignorados), el comportamiento de `autos_inspection_alerts` (los ignorados completan el ciclo) y añade una guardia en `auto_inspections_update`; `auto_inspections_delete` pasa a poder borrar ignorados y `autos_inspection_register` queda igual (solo `approved`/`rejected`). Requiere regenerar `contracts.json`, actualizar `impact.json`, `crud-coverage.json` (migración `0068` en `auto_inspections`), `autos.md` y los conteos de `README.md`, y agregar cobertura de inspecciones a `TestMCPBackendContract`. La alternativa B (tabla nueva) tendría contrato más aditivo pero obligaría a una entidad CRUD y 4-5 tools nuevas, por eso se descarta.

---

## 7. Criterios de Aceptación

> IDs canónicos por dominio (`CA-<PREFIJO>-<NOMBRE>`) para auditar con grep.

### 7.1 Funcionales

- [x] `CA-REQ-001`: En `/autos/{id}?tab=inspecciones`, el `CardMenu` muestra «Agregar inspección» e «Ignorar»; «Ignorar» abre el modal y no navega.
- [x] `CA-REQ-002`: El modal muestra un `Select` de año preseleccionado con el primer año pendiente, un `textarea` «Motivo (opcional)», la consecuencia, «Cancelar» e «Ignorar año»; no cierra por click fuera y tiene X visible.
- [x] `CA-REQ-003`: `POST /api/autos/{id}/inspections/ignored` con un año válido responde `201` y crea una fila con `result='ignored'`, `amount=0`, `institution_id NULL`, `performed_at NULL`, `currency_id NULL`.
- [x] `CA-REQ-004`: El mismo endpoint con `reason` ausente, vacío o con texto responde `201`; el valor se guarda trimmeado en `notes`.
- [x] `CA-REQ-005`: Un año `< auto.year+2` o `> año actual` responde `400 invalid_request` y no crea fila.
- [x] `CA-REQ-006`: Un año con inspección `approved` responde `409 inspection_year_conflict`; un segundo `ignored` para el mismo auto/año responde `409`; un año solo con `rejected` se puede ignorar.
- [x] `CA-REQ-007`: `GET /api/autos/{id}/inspections` con un año ignorado devuelve `schedule.ignored_years` con ese año y `next_due_year` salta ese año; `approved_years`/`rejected_years` no cambian.
- [x] `CA-REQ-008`: `GET /api/autos/inspection-alerts` deja de marcar vencido un auto cuyos años pendientes están cubiertos por `ignored`; el shape de la alerta no cambia.
- [x] `CA-REQ-009`: La lista muestra la fila ignorada con año, badge «Ignorada», motivo y sin centro/costo; las filas normales se ven y se comportan igual que antes.
- [x] `CA-REQ-010`: El detalle de un ignorado muestra año, badge «Ignorada» y motivo; no muestra centro, costo ni adjuntos; el `CardMenu` solo ofrece «Eliminar».
- [x] `CA-REQ-011`: `DELETE /api/autos/{id}/inspections/{id}` sobre un ignorado responde `200`; al recargar, el año vuelve a figurar como pendiente y `next_due_year` retrocede.
- [x] `CA-REQ-012`: La migración `0068` preserva `COUNT(*)`, ids y valores de las filas existentes; `approved`/`rejected` siguen exigiendo fecha e institución; `ignored` exige nulos, costo 0 y moneda nula; el índice único parcial rechaza dos ignorados del mismo año.
- [x] `CA-REQ-013`: `auto_inspections_ignore` en `dry_run=true` no escribe y devuelve `status: planned`; con `dry_run=false` y la compuerta activa crea el registro y devuelve `schedule`.
- [x] `CA-REQ-014`: `auto_inspections_list` devuelve el ignorado en `items` y `ignored_years`; `auto_inspections_delete` lo borra; `auto_inspections_update` lo rechaza con hint; `autos_inspection_register` sigue creando solo `approved`/`rejected`.
- [x] `CA-REQ-015`: `check:ui`, `check:i18n` y `check:numbers` pasan; las claves nuevas existen en `es` y `en`; el modal se ve legible en darkmode.
- [x] `CA-REQ-016`: El `Select` del modal solo lista años pendientes; sin años pendientes muestra «No hay años pendientes por ignorar» y deshabilita la acción.
- [x] `CA-REQ-017`: El bloque de cronograma muestra «Años ignorados: ...» cuando hay años ignorados.
- [x] `CA-REQ-018`: La lista y el detalle rotulan el texto del ignorado como «Motivo», no «Notas».
- [x] `CA-REQ-019`: Al guardar se muestra el toast «Año ignorado» y la lista se recarga.

### 7.2 No funcionales

- [x] `CA-NF-001`: `go build ./...` y `go test ./...` pasan.
- [x] `CA-NF-002`: `GET /api/autos/{id}/inspections` responde por debajo de 1 segundo en LAN con 100 autos y 20 inspecciones por auto.
- [x] `CA-NF-003`: La migración `0068` sobre una copia de producción en `/tmp` termina sin errores, con `PRAGMA foreign_key_check` vacío y sin cambios en los conteos de filas normales.
- [x] `CA-NF-004`: El binario no suma dependencias ni procesos; el add-on no cambia de configuración.

### 7.3 Guardrails canónicos

- [x] `CA-UI-SELECT`: El año usa `frontend/src/components/Select.tsx`; no hay `<select>` nativo.
- [x] `CA-UI-INPUT-TOKENS`: El `textarea` usa `bg-card`, `text-text` y `placeholder:text-text-secondary`.
- [x] `CA-UI-DARKMODE`: Modal, fila y detalle legibles en darkmode.
- [x] `CA-UI-I18N`: Claves en `frontend/public/i18n/{es,en}.json` con paridad.
- [x] `CA-UX-MODAL`: Sin cierre por click fuera, `z-[60]`, X/Cancelar visibles, overlay bloqueante.
- [x] `CA-UX-DETAIL-ACTIONS`: Eliminar del ignorado vive en `CardMenu`.
- [x] `CA-UX-DETAIL-READONLY`: El detalle del ignorado no tiene formulario ni Editar.
- [x] `CA-UX-PREREQ`: Auto inexistente → `404`; el frontend no abre el modal sin auto.
- [x] `CA-UX-EMPTY`: Sin años pendientes hay estado vacío explicativo.
- [x] `CA-UX-LOADING`: El botón se deshabilita mientras guarda.
- [x] `CA-UX-FEEDBACK`: Error junto al campo y toast de éxito.
- [x] `CA-UX-FORMS`: Una acción primaria y una secundaria; año obligatorio, motivo opcional.
- [x] `CA-DATA-MIGRATIONS`: `0068` up/down con rebuild reversible y pérdida documentada.
- [x] `CA-DATA-PRODCOPY`: Validación contra copia de producción en `/tmp`.
- [x] `CA-SEC-SYNTHETIC`: Ejemplos y tests con `DEMO-001`, `Centro Demo`, `demo: ...`.
- [x] `CA-SEC-NO-PII`: Sin datos reales en spec, issue, tests ni logs.
- [x] `CA-TEST-LOCAL`: Build, tests y guardrails verdes.
- [x] `CA-TEST-MCP-CONTRACT`: `TestToolContracts` y `TestMCPBackendContract` verdes; golden revisado.
- [x] `CA-DELIV-MCP-IMPACT`: Sección completa y `check-mcp-impact.sh --staged --gate` verde.
- [x] `CA-DELIV-MCP-CRUD`: `crud-coverage.json` actualizado y `check-mcp-crud-coverage.sh --staged` verde.
- [x] `CA-DELIV-COMMIT`: Commit `SPEC-169: spec draft` con solo la spec.

### 7.4 Testing

- **Unit tests (Go)**:
  - `AutoInspectionService.Ignore`: año mínimo/máximo, motivo vacío/con texto, auto inexistente, conflicto con aprobada, duplicado ignorado, año rechazado permitido.
  - `BuildInspectionSchedule`: combinaciones `approved`/`rejected`/`ignored`; `ignored` completa el ciclo; `rejected` no; `ignored_years` ordenado y sin duplicados.
  - `AutoInspectionService.Alerts`: un auto con años ignorados deja de estar vencido; el shape no cambia.
  - `AutoInspectionStorage`: `CreateIgnored` inserta nulos/0; `HasApprovedYear`; `IgnoredExists`; `IgnoredYearsByAuto`; el índice único rechaza el duplicado; `COALESCE` devuelve `""`/`0` al escanear.
  - `Update` sobre ignorado devuelve el error centinela.
- **Integration tests (API)**:
  - `POST /inspections/ignored` 201/400/409/404.
  - `GET /inspections` incluye `items` ignorados y `schedule.ignored_years`.
  - `DELETE` de un ignorado y recálculo del schedule.
  - `PUT` de un ignorado devuelve `409`.
- **Migration tests**:
  - `internal/db/migrate_068_test.go`: aplicar `0068` sobre una DB con filas `approved`/`rejected`, verificar preservación de ids/valores, constraints del `CHECK`, índice único parcial, `sqlite_sequence` y que el `down` elimina ignorados y restaura el esquema viejo.
- **MCP tests**:
  - `auto_inspections_ignore` en `dry_run` y con escritura; anotaciones; error de conflicto.
  - `auto_inspections_list` serializa `ignored_years` y `count` incluye ignorados; `auto_inspections_update` rechaza ignorados; `auto_inspections_delete` borra ignorados.
  - `TestToolContracts` con el golden actualizado; `TestMCPBackendContract` **con cobertura nueva de inspecciones** (listado con un ignorado y alta ignorada): hoy el test no asigna `autoInspection` ni llama a esos endpoints, por lo que no detectaría el drift.
- **Frontend / manual**:
  - Crear un auto sintético, abrir Inspecciones, ignorar un año con y sin motivo, verificar badge, motivo, ausencia de centro/costo, cronograma y alerta.
  - Borrar el ignorado y verificar que el año vuelve a pendiente.
  - Verificar darkmode y móvil.

---

## 8. Plan de Implementación

### 8.1 Fases

| Fase | Descripción | Estimación | Dependencias |
|---|---|---|---|
| 1 | Migración `0068` + modelo + storage (`CreateIgnored`, `COALESCE`, `HasApprovedYear`, `IgnoredExists`, `IgnoredYearsByAuto`) + `BuildInspectionSchedule`/`Alerts` + tests de migración/schedule | 1 día | Ninguna |
| 2 | Servicio `Ignore` + errores centinela + handler + ruta + `respondAutoRecordError` + tests de servicio/API | 1 día | Fase 1 |
| 3 | Frontend: `IgnoreInspectionModal`, `AutoShowPage`, `AutoInspectionShowPage`, tipos, API client, i18n + guardrails + prueba manual | 1 día | Fase 2 |
| 4 | MCP: `auto_inspections_ignore`, DTOs, guardia de update, manifiesto, contrato, `crud-coverage`, docs y tests | 1 día | Fase 2 |
| 5 | Validación contra copia de producción, QA manual, checklist y handoff a QA | 0.5 día | Fases 1-4 |

### 8.2 Milestones

1. **MVP**: alta de ignorado por API + lista/detalle + cronograma/alertas + migración segura.
2. **V1.0**: modal completo, i18n, darkmode, tool MCP, documentación y tests.
3. **P1**: años pendientes filtrados, línea de años ignorados, toast, borrado reversible.

---

## 9. Riesgos y Mitigaciones

| Riesgo | Probabilidad | Impacto | Mitigación |
|---|---|---|---|
| El rebuild de `auto_inspections` pierde o desordena filas | Baja | Alto | Lista explícita de columnas, transacción atómica, test de migración con filas existentes, validación contra copia de producción y comparación de conteos/ids |
| `sqlite_sequence` retrocede y reutiliza ids | Baja | Medio | Reset explícito a `MAX(id)` en la migración + test |
| El down elimina ignorados (pérdida de datos) | Media | Medio | Se documenta en la migración y en la spec; el down solo se usa en rollback de desarrollo, no en producción sin backup |
| Cambio de semántica del cronograma afecta autos existentes | Media | Medio | Tests de combinaciones approved/rejected/ignored; QA manual con un auto sintético; el estado solo mejora (deja de marcar vencido) |
| Dos ignorados concurrentes para el mismo año | Baja | Bajo | Índice único parcial + prevalidación + `409` |
| El usuario ignora el año equivocado | Media | Medio | Texto de consecuencia en el modal, badge visible y borrado reversible (P1) |
| `performed_at=""`/`institution_id=0` confunde a clientes MCP | Media | Bajo | `result='ignored'` como discriminador documentado en `autos.md`; shape compatible |
| Contrato MCP desactualizado | Media | Medio | Regenerar golden, revisar diff, `TestToolContracts`, `TestMCPBackendContract`, `check-mcp-impact.sh --staged --gate` |
| `crud-coverage.json` sin la migración `0068` | Media | Medio | Agregarla a `auto_inspections` y correr `check-mcp-crud-coverage.sh --staged` |
| Paridad i18n rota | Baja | Bajo | `check:i18n` + revisión de ambos archivos |
| Conflicto con AGE-47 en el workspace compartido | Baja | Bajo | Todo el trabajo ocurre en `feature/SPEC-169`; commits solo en ese worktree; no se toca `main` ni otros worktrees |
| El modal permite ignorar un año ya aprobado por una carrera | Baja | Bajo | Prevalidación + índice único; la aprobada sigue ganando y el cronograma la cuenta una vez |

---

## 10. Notas y Referencias

- Reglas aplicadas: `docs/rules/00-index.md`, `10-architecture.md`, `20-ui.md`, `30-ux.md`, `40-data.md`, `50-security.md`, `60-testing.md`, `70-delivery.md`.
- Precedentes internos:
  - `SPEC-124` — inspecciones mecánicas y cronograma.
  - `SPEC-151` — tools MCP de autos e inspecciones.
  - `SPEC-167` — costo de inspecciones y rebuild de tabla con `0064`.
- Fuentes externas:
  - [SQLite ALTER TABLE](https://sqlite.org/lang_altertable.html)
  - [SQLite PRAGMA foreign_keys](https://sqlite.org/pragma.html#pragma_foreign_keys)
  - [SQLite Partial Indexes](https://sqlite.org/partialindex.html)
  - [SQLite CREATE TABLE / CHECK](https://sqlite.org/lang_createtable.html)
  - [Microsoft database design basics](https://support.microsoft.com/en-us/topic/database-design-basics-ed2159cf-1e30-401a-8084-bd4f9c9ca1f5)
  - [Fowler Special Case](https://martinfowler.com/eaaCatalog/specialCase.html)
  - [PostgreSQL enums](https://www.postgresql.org/docs/current/datatype-enum.html)
  - [NN/g web form design](https://www.nngroup.com/articles/web-form-design/)
  - [NN/g confirmation dialogs](https://www.nngroup.com/articles/confirmation-dialog/)
  - [Apple HIG Modality](https://developer.apple.com/design/human-interface-guidelines/modality)
- Issue raíz del pipeline: `AGE-48` (`f105e550-668c-4a9e-823f-089f59c3ea87`).
- Issue de esta spec: [#172](https://github.com/paulomcnally/p40la-ihost/issues/172) (`spec/draft`).
- **Bug preexistente fuera de alcance**: `AutoInspectionShowPage.tsx:119` abre el modal de edición con `autoYear={inspection.inspection_year}` en vez del año del auto; eso altera `firstDueYear` y las opciones de año al editar una inspección normal. No se corrige en esta spec (no es parte de la solicitud y el modal nuevo no reutiliza `InspectionModal`); se deja documentado para una spec aparte.

---

## 11. Historial de Cambios

| Fecha | Autor | Descripción |
|-------|-------|-------------|
| 2026-11-29 | opencode | Creación inicial de la spec en modo `solo spec draft`; issue [#172](https://github.com/paulomcnally/p40la-ihost/issues/172) con label `spec/draft`. |
| 2026-11-29 | opencode | Implementación completa: migración `0068`, modelo/storage/servicio/API, modal y detalle del frontend, i18n, tool `auto_inspections_ignore`, manifiesto/contrato/cobertura MCP y tests. `go build ./...`, `go test ./...`, `go test ./internal/mcp/...`, `TestMCPBackendContract`, `check:ui`, `check:i18n`, `check:numbers` y build de Vite verdes. Migración validada contra copia `.backup` de producción en `/tmp` con filas sintéticas: conteos, ids y valores preservados. QA funcional por API con usuario de prueba y datos sintéticos. Sin PII ni secretos en el diff. Estado a `pending_release`. |
| 2026-11-29 | opencode | Preparación de release: worktree limpio, `main` limpio y sincronizado con `origin/main`; label del issue cambiado de `spec/draft` a `spec/pending-release`. Listo para merge y publicación. |
| 2026-11-29 | DevOps | Release `v0.5.27` y `mcp-v0.6.7`: merge `3e70a830`, bump `f0a2d3a5`, workflows `46238035264` (app) y `46238037232` (MCP) completados con éxito; imagen multi-arch publicada; issue #172 cerrado con label `spec/released`. |
