---
title: "Trazabilidad cronológica de reclamos de seguros con evidencia"
id: "SPEC-189"
status: "released"
author: "opencode"
created: "2026-12-11"
updated: "2026-12-11"
release: "v0.5.44 / mcp-v0.6.18 — 2026-12-11 — commit cbd7e77a"
github_issue: 192
---

# Trazabilidad cronológica de reclamos de seguros con evidencia

**ID**: SPEC-189  
**Estado**: released  
**Release**: app `v0.5.44` (workflow `48848522068`) y MCP `mcp-v0.6.18` (workflow `48848528679`) — 2026-12-11 — commit `cbd7e77a`  
**Autor**: opencode  
**Creado**: 2026-12-11  
**Actualizado**: 2026-12-11

---

## 1. Resumen Ejecutivo

Hoy un reclamo de seguro de vehículo (`auto_claims`, SPEC-187) registra fechas fijas —hecho y presentación—, estado, montos y reparaciones; no hay forma de registrar **qué pasó después y cuándo**. El usuario describe un caso real: día del choque con fotos, día en que llevó la documentación al seguro, visita al taller A para cotizar, taller B y día de ingreso a reparación. Cada uno de esos hechos tiene una fecha, un título, una descripción y evidencia (fotos, PDF, video). Sin ese historial, el reclamo pierde su trazabilidad y el usuario no puede reconstruir la secuencia ni demostrar qué entregó y cuándo.

Esta spec agrega **eventos cronológicos por reclamo** (`auto_claim_events`) con formato abierto —título, descripción opcional y fecha como dato principal— y **evidencia adjunta por evento** (`auto_claim_event_attachments`): imágenes, PDF y video, con validación por firma real, límites de tamaño, almacenamiento en disco y descarga autenticada con soporte de `Range`. La UI suma una **línea de tiempo** en el detalle del reclamo, ordenada de más reciente a más antiguo, con separadores de mes cuando el historial cruza meses, chips de intervalo («8 días») cuando hay huecos de 3 días o más, y un visor accesible para fotos y video. Además se explicita que el **número de reclamo de la aseguradora es opcional al crear** y editable después, con un hint en el formulario y pruebas que lo garantizan.

El impacto en el iHost es acotado: dos tablas nuevas pequeñas, dos índices y archivos en el volumen de datos (nunca BLOB en SQLite), sin dependencias nuevas de Go ni npm y sin procesos adicionales. La evidencia se guarda bajo `DATA_DIR/autos/{autoID}/...`, de modo que el borrado de un auto ya limpia todo el árbol con `DeleteAutoFiles`. El cambio respeta las capas `handler → service → storage`, las reglas de UI/UX y la cobertura MCP: se agregan cinco tools CRUD de eventos y tres tools de evidencia, con manifiesto, contrato, docs y tests en el mismo ciclo.

> **Las reglas no se copian en la spec.** Se citan por ID desde `docs/rules/` y se declaran en la sección 2.

---

## 2. Cumplimiento de reglas

Reglas del proyecto aplicables a esta spec (índice: `docs/rules/00-index.md`).

| Regla | Cómo la cumple la spec | Criterio |
|---|---|---|
| `ARCH-STACK` | Go + SQLite + React/Tailwind existentes; sin dependencias nuevas de Go ni npm | `CA-NF-002` |
| `ARCH-FOLDERS` / `ARCH-LAYERS` | Archivos nuevos en `models`, `storage`, `services` y `api`; el SQL vive en `migrations/` y `storage`; el servicio concentra validaciones y manejo de archivos; el handler solo parsea y responde | `CA-ARCH-LAYERS` |
| `ARCH-MODULES` | N/A: la feature se integra al dominio autos existente (`internal/{models,storage,services,api}`); no crea un módulo con namespace | — |
| `ARCH-IHOST` | Dos tablas pequeñas, dos índices y archivos en disco; sin procesos, cachés ni dependencias nuevas | `CA-ARCH-IHOST` |
| `ARCH-GO` | `gofmt`, errores explícitos, nombres en inglés, sin logs ruidosos (solo `slog.Warn` cuando falla la limpieza de archivos) | `CA-TEST-LOCAL` |
| `ARCH-MCP-TOOLS-MAP` | Las 8 tools nuevas se registran con `mcp.AddTool` y nombre literal; `docs/mcp/tools/impact.json` se actualiza; `--check-map` pasa | `CA-DELIV-MCP-IMPACT` |
| `UI-SELECT` | N/A: la feature no agrega selectores; fecha y título son inputs y el modal existente conserva sus `Select` | — |
| `UI-SELECT-ADD` | N/A: no hay dropdowns que creen entidades | — |
| `UI-NUMBER-INPUT` | N/A: no se agregan campos numéricos | — |
| `UI-PHONE-INPUT` | N/A: no hay teléfonos | — |
| `UI-INPUT-TOKENS` | Inputs, textarea y controles del modal usan `bg-card`, `text-text`, `border-border` y `min-h-[44px]`; sin colores hardcodeados | `CA-UI-DARKMODE` |
| `UI-DARKMODE` | Timeline, cards, modal, visor y chips se verifican en tema claro y oscuro | `CA-UI-DARKMODE` |
| `UI-TOGGLE` | N/A: no hay booleanos persistidos | — |
| `UI-LIST-PATTERN` | Los eventos se listan como items de una línea de tiempo dentro de la sección, cada uno con `CardMenu`; no hay formularios inline | `CA-UI-LIST-PATTERN` |
| `UI-CREATE-MENU` | El alta de evento vive en un `CreateMenu` (3 puntos) en el header de la sección; el estado vacío no agrega botones sueltos | `CA-UI-CREATE-MENU` |
| `UI-EDIT-LABEL` | Editar y Eliminar usan `app.edit` y `app.delete` | `CA-UI-EDIT-LABEL` |
| `UI-TABS` | N/A: el detalle del reclamo no usa tabs y la feature no agrega ninguna | — |
| `UI-I18N` | Todas las claves nuevas (`autos.claims.events.*`) existen en `frontend/public/i18n/{es,en}.json` con paridad; se edita solo la fuente | `CA-UI-I18N` |
| `UI-STYLE` | Tokens `rounded-ios`, `shadow-ios`, `bg-card`, `text-text-secondary`, `bg-primary/10`; patrón iOS | `CA-UI-STYLE` |
| `UI-GUARDRAIL` | `check:ui`, `check:i18n`, `check:numbers` y `npm run build` pasan | `CA-UI-GUARDRAIL` |
| `UX-BACK` | N/A: no se agregan rutas ni páginas de detalle; el historial vive en el detalle existente | — |
| `UX-MODAL` | `ClaimEventModal`, el visor y `DeleteModal` no cierran por click fuera, tienen X/Cancelar visibles y respetan la escala (`z-[60]`, `z-[80]`) | `CA-UX-MODAL` |
| `UX-MODAL-CONFIRM` | El borrado de evento y de adjunto usa `DeleteModal` con la palabra `confirmo`, foco automático y Enter | `CA-UX-MODAL-CONFIRM` |
| `UX-DETAIL-ACTIONS` | Editar/Eliminar de cada evento viven en su `CardMenu`; no hay íconos sueltos | `CA-UX-DETAIL-ACTIONS` |
| `UX-DETAIL-READONLY` | El detalle del reclamo sigue en modo lectura; los eventos se crean/editan en el modal | `CA-UX-DETAIL-READONLY` |
| `UX-PREREQ` | Un evento exige un reclamo existente y del mismo auto; un adjunto exige un evento existente y del mismo reclamo. Se valida en backend (404) y el frontend solo ofrece adjuntar dentro de un evento guardado | `CA-UX-PREREQ` |
| `UX-EMPTY` | Sin eventos se muestra un estado vacío explicativo con ícono y texto; el `CreateMenu` sigue en el header | `CA-UX-EMPTY` |
| `UX-LOADING` | La sección muestra skeleton/spinner al cargar y el botón Guardar se deshabilita mientras guarda o sube evidencia | `CA-UX-LOADING` |
| `UX-FEEDBACK` | Alta/edición/borrado de eventos y adjuntos muestran toast; los errores de validación se ven junto al campo | `CA-UX-FEEDBACK` |
| `UX-FORMS` | El modal tiene una acción primaria (Guardar) y una secundaria (Cancelar); valida antes de enviar | `CA-UX-FORMS` |
| `DATA-SQLITE` | SQL crudo con `database/sql`; WAL se mantiene; sin BLOB de archivos | `CA-DATA-MIGRATIONS` |
| `DATA-MIGRATIONS` | `0077_auto_claim_events.up.sql` / `.down.sql`, aditiva y reversible; se prueban sobre copia de producción en `/tmp` | `CA-DATA-MIGRATIONS` |
| `DATA-NO-DROP` | No se toca `data/app.db`; las pruebas usan `/tmp/test-app.db` o copia de producción en `/tmp` | `CA-DATA-PRODCOPY` |
| `DATA-PRODCOPY` | La migración se valida sobre copia de producción con conteos de reclamos y el vínculo `auto_maintenances.claim_id`; la copia se borra | `CA-DATA-PRODCOPY` |
| `DATA-PROTECTED-SCHEMA` | N/A: no se modifica `debts` ni `debt_bills` | — |
| `SEC-NO-PII` | Sin patentes, pólizas, siniestros, talleres ni imágenes reales en spec, tests, commits ni issue; fixtures sintéticos generados en el test | `CA-SEC-SYNTHETIC` |
| `SEC-SYNTHETIC` | Ejemplos con `SIN-DEMO-001`, `Taller Demo A/B`, `foto-demo-01.jpg`, `presupuesto-demo.pdf`, `video-demo.mp4` | `CA-SEC-SYNTHETIC` |
| `SEC-COMMIT` / `SEC-HOOKS` | `git diff --cached` revisado; hooks instalados; sin `--no-verify`; `data/` y archivos de evidencia no se commitean | `CA-SEC-COMMIT` |
| `SEC-INCIDENT` | N/A si no hay incidente; protocolo vigente | — |
| `TEST-LOCAL` / `TEST-CHECKLIST` | `go build`, `go test`, `npm test`, `npm run check:*`, `npm run build` y prueba manual en local | `CA-TEST-LOCAL` |
| `TEST-MCP-CONTRACT` | `contracts.json` regenerado con intención; `go test ./internal/mcp/...` y `TestMCPBackendContract` verdes | `CA-TEST-MCP-CONTRACT` |
| `TEST-SERVER` / `TEST-TESTUSER` | Server local verificado con `check-server.sh` y usuario de prueba de `create-test-user.sh` (puerto y `DATA_DIR` aislados por spec, receta R-004) | `CA-TEST-SERVER` |
| `TEST-KILLALL` | Nunca `pkill`; en sesiones paralelas se detiene solo el PID propio | `CA-TEST-SERVER` |
| `TEST-USER-FLOW` | No se marca la spec como terminada sin confirmación manual del usuario (🤖) | `CA-TEST-USER-FLOW` |
| `DELIV-WORKTREE` | Todo el trabajo ocurre en `/home/paulomcnally/github/p40la-ihost-spec-189`, rama `feature/SPEC-189` | `CA-DELIV-WORKTREE` |
| `DELIV-CONFIRM` | Merge y push solo con confirmación explícita; sin `--force` | `CA-DELIV-CONFIRM` |
| `DELIV-COMMIT` | Commits `SPEC-189: ...` | `CA-DELIV-COMMIT` |
| `DELIV-HOOKS` | Hooks instalados; sin `--no-verify` | `CA-DELIV-HOOKS` |
| `DELIV-LABELS` | Issue con `spec/draft`; transición a `spec/pending-execution` | `CA-DELIV-LABELS` |
| `DELIV-MCP-DOCS` / `DELIV-MCP-DOCS-SUBAGENT` | `docs/mcp/tools/autos.md`, `README.md`, `impact.json`, `crud-coverage.json`, `contracts.json` actualizados en el mismo commit; redacción/revisión delegada a un subagente | `CA-DELIV-MCP-DOCS` |
| `DELIV-MCP-IMPACT` / `DELIV-MCP-IMPACT-SUBAGENT` | Sección 6 completa, cada tool afectada con ruta de dependencia y contrato, y `Validación subagente:` registrada | `CA-DELIV-MCP-IMPACT` |
| `DELIV-MCP-CRUD` | `auto_claim_events` declarada como `crud` (5 operaciones) y `auto_claim_event_attachments` como `support` (add/list/delete), con la migración `0077` | `CA-DELIV-MCP-CRUD` |

---

## 3. Requerimientos

### 3.1 Requerimientos Funcionales (P0 — Obligatorios)

1. **REQ-001 — Tabla de eventos.** Crear `auto_claim_events` con `id`, `claim_id` (FK a `auto_claims(id)` `ON DELETE CASCADE`), `event_on` (`YYYY-MM-DD`, fecha principal del hecho), `title` (obligatorio), `description` (opcional, default `''`), `created_at`, `updated_at`. Índice `(claim_id, event_on DESC, id DESC)`. El formato es **abierto**: no hay enum de tipo de evento ni catálogo de categorías.
2. **REQ-002 — Tabla de evidencia.** Crear `auto_claim_event_attachments` con `id`, `event_id` (FK a `auto_claim_events(id)` `ON DELETE CASCADE`), `media_type` (`image|document|video`), `file_name` (nombre original sanitizado), `mime_type` (detectado por firma), `size_bytes` (`> 0`), `sha256` (default `''`) y `created_at`. Índice por evento e índice único parcial `(event_id, sha256) WHERE sha256 <> ''` para deduplicar reintentos.
3. **REQ-003 — CRUD HTTP de eventos.** Exponer, detrás de `authMiddleware`:
   - `GET /api/autos/{id}/claims/{claim_id}/events`
   - `POST /api/autos/{id}/claims/{claim_id}/events`
   - `GET /api/autos/{id}/claims/{claim_id}/events/{event_id}`
   - `PUT /api/autos/{id}/claims/{claim_id}/events/{event_id}`
   - `DELETE /api/autos/{id}/claims/{claim_id}/events/{event_id}`
   La lista devuelve los eventos del reclamo ordenados por `event_on DESC, id DESC` e incluye `attachments` (metadatos) en cada evento, resuelto en **una** consulta batch (sin N+1). El detalle devuelve el evento con sus adjuntos.
4. **REQ-004 — Validaciones del evento.** `title` obligatorio, `trim` no vacío y máximo 120 caracteres; `description` opcional y máximo 2000 caracteres; `event_on` con formato `YYYY-MM-DD`, no futura y **no anterior a `auto_claims.occurred_on`**; el reclamo debe existir y pertenecer al auto de la ruta (404 `not_found`); el evento debe existir y pertenecer al reclamo (404 `not_found`). Códigos: `invalid_request`, `invalid_date`, `not_found`.
5. **REQ-005 — Evidencia HTTP.** Exponer, detrás de `authMiddleware`:
   - `GET /api/autos/{id}/claims/{claim_id}/events/{event_id}/attachments`
   - `POST /api/autos/{id}/claims/{claim_id}/events/{event_id}/attachments` (multipart, campo `file`)
   - `GET /api/autos/{id}/claims/{claim_id}/events/{event_id}/attachments/{attachment_id}` (inline; `?download=1` fuerza descarga; soporta `Range` para video)
   - `DELETE /api/autos/{id}/claims/{claim_id}/events/{event_id}/attachments/{attachment_id}`
6. **REQ-006 — Validaciones de la evidencia.** Archivo no vacío y ≤ 25 MB (`MaxClaimEvidenceBytes = 25 << 20`); máximo 20 adjuntos por evento (`MaxClaimEvidencePerEvent = 20`); tipo determinado por **firma real** (nunca por extensión): JPEG, PNG, WebP, HEIC/HEIF → `image`; PDF (`%PDF-`) → `document`; MP4 (`ftyp`), QuickTime y WebM → `video`. Si la firma no coincide con un tipo permitido → `400 attachment_invalid`; exceso de tamaño → `413 attachment_too_large`; cupo → `409 attachment_limit`; evento o adjunto inexistente → `404 attachment_not_found`. El `sha256` se calcula al guardar; si ya existe para el evento, se devuelve el adjunto existente sin duplicar (idempotencia).
7. **REQ-007 — Almacenamiento de archivos.** Guardar en `DATA_DIR/autos/{autoID}/claims/{claimID}/events/{eventID}/{attachmentID}-{nombre-sanitizado}` con escritura atómica (temporal + `rename`). Nunca guardar el binario en SQLite. El nombre original se sanitiza (`filepath.Base`, sin controles ni comillas, máximo 200 caracteres). La descarga fija `Content-Type` desde `mime_type`, `X-Content-Type-Options: nosniff`, `Cache-Control: private, max-age=31536000, immutable` y `Content-Disposition: inline` (o `attachment` con `?download=1`).
8. **REQ-008 — Línea de tiempo en el detalle.** `AutoClaimShowPage` suma la sección **Historial** entre el bloque de datos y las reparaciones. Muestra los eventos en orden **descendente** (más reciente primero), con fecha `<time datetime>` y formato local (`12 mar 2026`), título, descripción y evidencia. Cuando el historial abarca **más de un mes calendario**, agrega separadores de mes; cuando el hueco entre dos eventos consecutivos es **≥ 3 días**, muestra un chip de intervalo («N días») entre ambos. Sin eventos, muestra un estado vacío explicativo. La sección tiene un `CreateMenu` con «Agregar evento» y un contador de eventos.
9. **REQ-009 — Modal de evento.** `ClaimEventModal` crea y edita eventos con fecha (`<input type="date">`, patrón de `ClaimModal`), título (obligatorio, 120) y descripción (opcional, textarea, 2000). En alta, la evidencia seleccionada se mantiene en cola y se sube **después** de crear el evento; el modal permanece abierto mostrando progreso y, si alguna subida falla, permite reintentar sin perder el evento creado. En edición, el evento ya existe: los archivos nuevos se suben al seleccionarlos y los existentes se pueden eliminar. El modal respeta `z-[60]`, no cierra por click fuera y siempre muestra X y Cancelar.
10. **REQ-010 — Evidencia en la línea de tiempo.** Cada evento muestra su evidencia: hasta 3 miniaturas de imagen (`loading="lazy"`, `decoding="async"`, `width`/`height` explícitos), chips con ícono y nombre para PDF (`pdf`) y video (`film`), y un chip «+N» si hay más. Tocar una imagen o un video abre `ClaimEvidenceViewer`; un PDF abre en una pestaña nueva con enlace directo y opción de descarga. El visor es un diálogo modal accesible (`role="dialog"`, `aria-modal`, título, foco atrapado, Esc, retorno de foco, sin cierre por click fuera), sin autoplay y con `playsinline` en video.
11. **REQ-011 — Número de reclamo opcional.** El alta de reclamo funciona sin `claim_number` (queda `''`) y el número puede agregarse o modificarse después desde `ClaimModal`. Se agrega un hint visible «Opcional. Podés agregarlo cuando la aseguradora lo asigne.» y se cubre con tests de API, MCP y frontend. No cambia el esquema ni el contrato MCP.
12. **REQ-012 — Borrado y limpieza.** Borrar un evento elimina sus adjuntos (cascade) y su directorio de archivos. Borrar un reclamo elimina sus eventos y adjuntos (cascade) y el directorio `.../claims/{claimID}`; si la limpieza de archivos falla, se registra un `slog.Warn` y la operación de datos sigue siendo consistente. El borrado del auto ya limpia todo el árbol con `DeleteAutoFiles` (`dataDir/autos/{autoID}`).
13. **REQ-013 — i18n.** Agregar el bloque `autos.claims.events.*` en `frontend/public/i18n/{es,en}.json` con paridad: títulos, campos, errores, toasts, evidencia, visor y textos de estado vacío. Editar solo la fuente; `npm run build` sincroniza las copias generadas.
14. **REQ-014 — MCP de eventos.** Agregar `auto_claim_events_list`, `auto_claim_events_get`, `auto_claim_events_create`, `auto_claim_events_update` y `auto_claim_events_delete`, con `dry_run` en las de escritura y validación de formulario antes de llamar al backend.
15. **REQ-015 — MCP de evidencia.** Agregar `auto_claim_event_attachment_list`, `auto_claim_event_attachment_add` y `auto_claim_event_attachment_delete`. `add` acepta `file_name`, `mime_type?` y `data_base64` con un máximo de **512 KiB decodificados** (por el límite de body de 1 MB del servidor MCP), valida la firma real y respeta `dry_run`. La evidencia mayor a ese límite (en particular video) se sube desde la UI; se documenta explícitamente.
16. **REQ-016 — Manifiesto, contrato y cobertura.** Actualizar `docs/mcp/tools/impact.json` (8 entradas nuevas y migración `0077` en las dependencias de `auto_claims_*`, `auto_maintenances_*`, `autos_maintenance_register` y `autos_insurance_register`), `docs/mcp/tools/crud-coverage.json` (`auto_claim_events` como `crud`; `auto_claim_event_attachments` como `support`; `SPEC-189` en `auto_claims`), `docs/mcp/tools/contracts.json` (regenerado con intención) y la documentación `docs/mcp/tools/autos.md`, `docs/mcp/tools/README.md`, `docs/mcp/README.md` e `docs/mcp/tools/impact.md`.
17. **REQ-017 — Migración y rollback.** `0077_auto_claim_events.up.sql` crea ambas tablas e índices; `.down.sql` los elimina en orden inverso. La migración es aditiva, no reescribe datos existentes y conserva `auto_maintenances.claim_id`.
18. **REQ-018 — Sin regresiones.** Se conservan el CRUD de reclamos, la asociación a póliza/cobertura, los estados de SPEC-188, las reparaciones vinculadas y sus totales, los bloqueos por reparaciones, los filtros y la presentación existente. El historial **no** altera el estado del reclamo ni los montos.

### 3.2 Requerimientos Funcionales (P1 — Importantes)

1. **REQ-019 — Captura desde el móvil.** El modal ofrece una acción «Tomar foto» (`accept="image/*"` + `capture="environment"`) separada de «Agregar archivo» (imágenes, PDF y video). No se usa `capture` en el input general para no perder la galería.
2. **REQ-020 — Compresión de imágenes en el cliente.** Antes de subir, las imágenes de más de 2560 px de lado mayor o más de 1,5 MB se recomprimen a JPEG (calidad 0.82, lado mayor 2560 px) con canvas, respetando la orientación EXIF y **descartando metadatos GPS/EXIF** (higiene de privacidad). Si el navegador no puede decodificar el formato (p. ej. HEIC en Chrome), se sube el original y el visor ofrece descarga.
3. **REQ-021 — Accesibilidad del intervalo y del visor.** El chip de intervalo tiene texto visible y `aria-label` completo («N días entre eventos»); el visor muestra contador «2 de 5», navegación con flechas y botones con `aria-label`.
4. **REQ-022 — Descripciones largas.** Las descripciones de más de 3 líneas se recortan visualmente con un control «Ver más/Ver menos» dentro del evento; el título nunca se trunca.

### 3.3 Requerimientos Funcionales (P2 — Deseables)

1. **REQ-023 — Link de carga para agentes.** Endpoint firmado (HMAC, TTL 10 min, 1–10 archivos) para que un agente MCP suba evidencia grande (video) sin pasar por el body de 1 MB. Fuera de alcance de esta spec; queda documentado como evolución.
2. **REQ-024 — Orden manual y categorías.** Reordenar eventos del mismo día o etiquetarlos con un tipo (choque, documentación, cotización, reparación). Fuera de alcance: el formato es abierto y el desempate es por `id`.
3. **REQ-025 — Cuota por reclamo.** Límite agregado de almacenamiento por reclamo. Fuera de alcance; se documentan los límites por archivo y por evento.
4. **REQ-026 — Eventos futuros/planificados.** Registrar un turno futuro en el taller. Fuera de alcance: la fecha se valida como no futura.
5. **REQ-027 — Miniatura generada en servidor.** Derivar thumbs para imágenes grandes. Fuera de alcance: se usan las imágenes comprimidas en cliente y `loading="lazy"`.

### 3.4 Requerimientos No Funcionales

- **Rendimiento**: la lista de eventos de un reclamo se resuelve con una consulta de eventos y una consulta batch de adjuntos; con 200 eventos y 1000 adjuntos debe responder por debajo de 150 ms en el iHost. La descarga usa `http.ServeFile` (soporta `Range` sin cargar el archivo en memoria).
- **Memoria**: los archivos se escriben con `io.LimitReader` y `io.Copy` a disco; nunca se cargan completos en memoria. Los límites son 25 MB por archivo y 512 KiB decodificados por MCP.
- **Seguridad**: todos los endpoints de datos y descarga pasan por `authMiddleware`; el nombre en disco es un ID + nombre sanitizado; se previene path traversal; se sirve con `nosniff`; la evidencia no se expone públicamente. Los archivos de evidencia viven en el volumen y nunca se commitean.
- **Almacenamiento**: dos tablas pequeñas (~200 bytes por evento, ~250 bytes por adjunto); los binarios en el volumen. El peor caso por evento es 20 × 25 MB = 500 MB, por lo que la UI advierte el límite y el volumen debe monitorearse.
- **Disponibilidad**: sin cambios en el health check ni en el arranque; si la migración falla, el server no levanta (comportamiento actual) y se restaura la copia previa.
- **iHost**: sin dependencias nuevas de Go ni npm; el binario no crece de forma apreciable; no hay transcodificación de video ni procesamiento de imágenes en el servidor.

---

## 4. Investigación y Decisiones Técnicas

### 4.1 Contexto investigado — código actual (verificado en `main`/`e4fc19bb`, 2026-12-11)

- **Reclamos**: `internal/models/auto_claim.go` define estados `in_progress`, `cancelled`, `approved` (SPEC-188) y `AutoClaim`/`AutoClaimDetail`/`AutoClaimInput`. `AutoClaimService` (`internal/services/auto_claim.go`) valida póliza, fechas, descripción, montos y transiciones. `AutoClaimStorage` (`internal/storage/auto_claim.go`) ordena por `occurred_on DESC, id DESC` y expone `ListRepairs`/`TotalsByCurrency`. Las rutas están en `internal/api/routes.go:263-268`; el handler se inyecta con `handler.SetAutoClaimHandlers(...)` (`cmd/server/main.go:281`).
- **Patrón de entidad hija**: `auto_maintenance_items` (migración `0044`), con storage que filtra por `maintenance_id`, service que valida y handlers anidados en `/maintenances/{maintenance_id}/items`. Es el molde para `auto_claim_events`.
- **Adjuntos existentes (autos)**: `auto_attachments` solo admite **PDF**, `owner_type IN ('maintenance','inspection')`, 10 MB, 20 por registro, ruta `{attachmentID}.pdf`, `Content-Type: application/pdf` fijo (`internal/services/auto_attachment.go:74-77,210-226`; `internal/api/auto_attachment_handlers.go:120-129`). No sirve para fotos ni video y ampliarlo exige rebuild por el `CHECK` (SPEC-187 REQ-025 lo dejó fuera).
- **Adjuntos de vivienda**: `home_work_request_attachments` **sí** soporta imagen y video (25 MB, 10 por reporte), con validación por firma (`detectFileKind`), `sha256` y deduplicación (`internal/modules/home/workrequest/service.go:908-937`), y metadata `media_type/file_name/mime_type/size_bytes`. Es el precedente backend más cercano; el producto ya reproduce video en `MediaCarousel.tsx:127-138` y `HomeWorkRequestAttachmentField.tsx:103-127`.
- **UI**: `AutoClaimShowPage.tsx` es una sucesión de secciones (header, datos, reparaciones) sin tabs; el lugar natural del historial es entre datos y reparaciones. `BillHistoryModal.tsx:104-119` ya implementa el patrón visual de `<ol>` con línea vertical y puntos. Existen `CreateMenu`, `CardMenu`, `DeleteModal`, `Icon` (nombres `camera`, `film`, `pdf`, `clock`, `calendar`, `plus`, `wrench`), `SectionCard` y `RentalUI.Modal`.
- **Fechas**: no hay componente de fecha propio; los formularios usan `<input type="date">` (patrón de `ClaimModal.tsx:301-337`). `utils/autoClaim.ts` ya tiene `parseDateOnly` con `Date.UTC` para evitar el corrimiento por zona horaria.
- **MCP**: 122 tools; las de reclamos están en `internal/mcp/tools/autos/claims.go` y el cliente en `internal/mcp/api/autos.go`. El body máximo del servidor MCP es 1 MB (`internal/mcp/server/server.go:28`), por eso el `add` inline se limita a 512 KiB decodificados. `shared.affects_all` incluye `internal/models/`, `migrations/`, `internal/api/routes.go`, `internal/api/handlers.go`, `cmd/server/` e `internal/mcp/api/`, así que tocar cualquiera marca las 122 tools.
- **Migraciones**: la última es `0076_auto_claim_statuses`; la próxima libre es **`0077`**.

### 4.2 Contexto investigado — fuentes externas

- **Timeline**: Material UI aclara que su Timeline **no** está en las guidelines de Material; Material 3 solo documenta listas no interactivas y expandibles. Apple HIG ofrece listas agrupadas y collections. La conclusión es componer: lista agrupada + divulgación progresiva.
  - <https://mui.com/material-ui/react-timeline/>
  - <https://m3.material.io/components/lists/guidelines>
  - <https://developer.apple.com/design/human-interface-guidelines/lists-and-tables>
  - <https://uxpatterns.dev/skills/timeline>
- **Orden**: para historiales de actividad, lo esperado es *newest first*; Salesforce separa el estado del trámite (ascendente) del *Activity Timeline* (pasado/presente, agrupado por mes, con “Expand All”).
  - <https://www.nngroup.com/articles/online-press-releases-and-news>
  - <https://help.salesforce.com/s/articleView?id=xcloud.lex_pro_tips_activity_timeline.htm&type=5>
- **Siniestros**: la secuencia real incluye hecho, denuncia policial (según caso), denuncia a la aseguradora (3 días, Ley 17.418 art. 46), documentación, inspección, dos cotizaciones, autorización, repuestos, turno, reparación y entrega; plazos de 30 días para pronunciarse (art. 56) y 15 días para pagar (art. 49). Se usan como contexto del dominio, no como requisitos legales.
  - <https://www.argentina.gob.ar/superintendencia-de-seguros/portal-ciudadano/preguntas-frecuentes/automotor>
  - <https://servicios.infoleg.gob.ar/infolegInternet/anexos/35000-39999/39520/norma.htm>
  - <https://aval.com.ar/siniestros>
- **Fechas**: regla de tres tipos — instante (UTC ISO-8601), fecha pura (`YYYY-MM-DD`) y fecha-hora local. `new Date('2026-03-12')` se interpreta como medianoche UTC y en UTC-3 muestra el día anterior; hay que parsear año/mes/día explícitamente.
  - <https://unixclock.com/guides/storing-dates-and-times-in-software>
- **Accesibilidad**: el visor sigue el patrón Dialog (modal) de WAI-ARIA: foco atrapado, Esc, retorno de foco, `aria-modal`; el video no debe autoplay y necesita `playsinline`.
  - <https://www.w3.org/WAI/ARIA/apg/patterns/dialog-modal/>
  - <https://developer.mozilla.org/en-US/docs/Web/Media/Guides/Formats/Video_codecs>
- **Carga móvil**: `accept` es solo una pista y `capture` se ignora en desktop o elimina la galería en Android; hay que validar MIME real en servidor, comprimir imágenes en cliente y usar `XMLHttpRequest` si se quiere progreso de subida.
  - <https://web.dev/articles/media-capturing-images>
  - <https://developer.mozilla.org/en-US/docs/Web/HTML/Reference/Elements/input/file>
  - <https://jakearchibald.com/2025/fetch-streams-not-for-progress>

### 4.3 Opciones evaluadas — dónde vive la evidencia

| Opción | Pros | Contras | Decisión |
|---|---|---|---|
| A. Reutilizar `auto_attachments` con `owner_type='claim_event'` | Una sola tabla y servicio | Solo PDF; `CHECK` obliga a rebuild; ruta y `Content-Type` fijos; afecta mantenimientos e inspecciones; no soporta fotos ni video | ❌ Rechazada |
| B. Tabla y servicio propios de evidencia (`auto_claim_event_attachments`) | Soporta imagen/PDF/video, firma real, `sha256`, límites propios y almacenamiento aislado; no toca el flujo de mantenimientos | Duplica parte del patrón de workrequest | ✅ Seleccionada |
| C. Guardar solo enlaces externos | Cero almacenamiento | No hay evidencia propia, se rompe si el enlace caduca, no cumple «adjuntos» | ❌ Rechazada |

### 4.4 Opciones evaluadas — dirección de la línea de tiempo

| Opción | Pros | Contras | Decisión |
|---|---|---|---|
| A. Descendente (más reciente primero) | Lo último queda junto al resumen; patrón de historiales de actividad; no obliga a scrollear | La historia se lee al revés | ✅ Seleccionada |
| B. Ascendente (hecho → entrega) | Narrativa natural | En móvil obliga a bajar para ver lo último; el resumen superior queda desconectado | ❌ Rechazada |
| C. Alternar orden con un toggle | Cubre ambos usos | Agrega estado, persistencia y tests sin pedido explícito | ❌ Rechazada (P2) |

### 4.5 Decisiones arquitectónicas (ADRs)

**ADR-001 — Eventos con formato abierto, sin categorías.**
- **Contexto**: el usuario pidió «formato abierto para cada evento» con título, descripción y fecha como dato principal.
- **Decisión**: `auto_claim_events` no tiene enum de tipo ni catálogo. El título libre describe el hecho.
- **Consecuencias**: cualquier hecho futuro entra sin migración. Se pierden íconos por tipo; se usa un nodo genérico con ícono de calendario.

**ADR-002 — Fecha pura y desempate por ID.**
- **Contexto**: los hechos son de día completo; guardar hora inventa precisión y mezcla zonas.
- **Decisión**: `event_on TEXT 'YYYY-MM-DD'`; `created_at` queda como instante de auditoría. Orden `event_on DESC, id DESC`.
- **Consecuencias**: no hay eventos con hora ni reordenamiento manual (P2). El frontend nunca pasa la fecha por `Date` sin `parseDateOnly`.

**ADR-003 — La evidencia va en una entidad propia.**
- **Contexto**: `auto_attachments` solo acepta PDF y su `CHECK` obliga a rebuild; ampliarlo arrastra mantenimientos e inspecciones.
- **Decisión**: `auto_claim_event_attachments` con `media_type`, `mime_type`, `sha256` y binarios en `DATA_DIR`.
- **Consecuencias**: el flujo de mantenimientos queda intacto; se duplica el patrón de detección de firma de workrequest, sin acoplar dominios.

**ADR-004 — Sin transcodificación ni miniaturas en el servidor.**
- **Contexto**: el iHost es ARM64 con poca RAM; decodificar video o generar thumbs con ffmpeg es inviable.
- **Decisión**: el servidor valida firma y guarda el original; la compresión de imágenes ocurre en el cliente (P1). El video se acepta en MP4/QuickTime/WebM y se reproduce con `<video>`; si el navegador no soporta el códec, se ofrece descarga.
- **Consecuencias**: menor consumo y cero dependencias; el peso depende del cliente y se acota a 25 MB.

**ADR-005 — Borrado en cascada con limpieza de archivos.**
- **Contexto**: el reclamo ya se borra con `DeleteModal`; bloquearlo por tener historial impediría corregir errores.
- **Decisión**: `ON DELETE CASCADE` en eventos y adjuntos; el servicio elimina los directorios después del borrado de datos y registra un warning si falla.
- **Consecuencias**: borrar un reclamo elimina su evidencia; la confirmación por palabra ya advierte la acción. Los archivos huérfanos por fallas de disco no rompen la consistencia.

**ADR-006 — El número de reclamo sigue siendo opcional, sin cambio de esquema.**
- **Contexto**: el usuario necesita iniciar el reclamo antes de que la aseguradora asigne el número.
- **Decisión**: no se cambia el modelo (`claim_number TEXT NOT NULL DEFAULT ''`); se agrega un hint en el formulario y pruebas explícitas de alta sin número y edición posterior.
- **Consecuencias**: cero migración y cero cambio de contrato MCP.

**ADR-007 — Límite MCP inline de 512 KiB.**
- **Contexto**: el servidor MCP limita el body a 1 MB; base64 agrega ~33 %.
- **Decisión**: `auto_claim_event_attachment_add` acepta hasta 512 KiB decodificados; archivos mayores (video) se suben desde la UI.
- **Consecuencias**: un agente puede adjuntar fotos comprimidas y PDF pequeños; el video queda fuera del alcance MCP y se documenta.

---

## 5. Diseño Técnico

### 5.1 Diagrama de arquitectura

```
[AutoClaimShowPage · sección Historial]
  ├─ CreateMenu "Agregar evento" ──> [ClaimEventModal]
  │                                      ├─ POST/PUT /api/autos/{id}/claims/{claim_id}/events
  │                                      └─ POST /.../events/{event_id}/attachments (multipart)
  ├─ [ClaimTimeline] ──> [ClaimEventCard]
  │        ├─ CardMenu Editar/Eliminar ──> [ClaimEventModal] / [DeleteModal]
  │        └─ [ClaimEvidenceStrip] ──> [ClaimEvidenceViewer] (imagen/video) | nueva pestaña (PDF)
  │
  ▼
[ClaimEventHandlers] ──> [AutoClaimEventService] ──> [AutoClaimEventStorage] ──> SQLite
                              │
                              ├─ valida reclamo/auto, fechas, título, límites
                              ├─ detecta firma y escribe DATA_DIR/autos/{autoID}/claims/{claimID}/events/{eventID}/
                              └─ limpia archivos al borrar evento/reclamo
[MCP] auto_claim_events_* / auto_claim_event_attachment_*
      └──HTTP──> mismos endpoints ──> mismas capas
```

### 5.2 Componentes

#### 5.2.1 Backend — migración, modelos y storage

- **Ubicación**:
  - `migrations/0077_auto_claim_events.up.sql` / `.down.sql`
  - `internal/models/auto_claim_event.go` (nuevo): `AutoClaimEvent`, `AutoClaimEventInput`, `AutoClaimEventAttachment`, constantes `AutoClaimMediaImage`, `AutoClaimMediaDocument`, `AutoClaimMediaVideo`.
  - `internal/storage/auto_claim_event.go` (nuevo): `ListByClaim`, `GetByID`, `Create`, `Update`, `Delete`, `ListAttachmentsByEventIDs`, `ListAttachmentsByEvent`, `GetAttachment`, `CreateAttachment`, `DeleteAttachment`, `CountAttachments`, `DeleteAttachmentsByEvent`, `DeleteByClaim`.
- **Consultas**:
  ```sql
  SELECT id, claim_id, event_on, title, description, created_at, updated_at
  FROM auto_claim_events
  WHERE claim_id = ?
  ORDER BY event_on DESC, id DESC;

  SELECT id, event_id, media_type, file_name, mime_type, size_bytes, sha256, created_at
  FROM auto_claim_event_attachments
  WHERE event_id IN (?, ?, ...)
  ORDER BY event_id, id;
  ```
- **Modelos**:
  ```go
  type AutoClaimEvent struct {
      ID          int64                       `json:"id"`
      ClaimID     int64                       `json:"claim_id"`
      EventOn     string                      `json:"event_on"`
      Title       string                      `json:"title"`
      Description string                      `json:"description"`
      CreatedAt   time.Time                   `json:"created_at"`
      UpdatedAt   time.Time                   `json:"updated_at"`
      Attachments []AutoClaimEventAttachment  `json:"attachments"`
  }

  type AutoClaimEventInput struct {
      EventOn     string `json:"event_on"`
      Title       string `json:"title"`
      Description string `json:"description"`
  }

  type AutoClaimEventAttachment struct {
      ID        int64     `json:"id"`
      EventID   int64     `json:"event_id"`
      MediaType string    `json:"media_type"` // image | document | video
      FileName  string    `json:"file_name"`
      MimeType  string    `json:"mime_type"`
      SizeBytes int64     `json:"size_bytes"`
      SHA256    string    `json:"sha256"`
      CreatedAt time.Time `json:"created_at"`
  }
  ```

#### 5.2.2 Backend — service y archivos

- **Ubicación**: `internal/services/auto_claim_event.go` (nuevo).
- **Dependencias**: `AutoClaimEventStorage`, `AutoClaimStorage` (para validar pertenencia y `occurred_on`), `dataDir string`, `now func() time.Time`.
- **Constantes**: `MaxClaimEvidenceBytes = 25 << 20`, `MaxClaimEvidencePerEvent = 20`, `MaxClaimEventTitleLen = 120`, `MaxClaimEventDescriptionLen = 2000`, `maxClaimEvidenceNameLen = 200`.
- **Métodos**: `List`, `Get`, `Create`, `Update`, `Delete`, `ListAttachments`, `AddAttachment`, `GetAttachment`, `DeleteAttachment`, `DeleteClaimFiles`, `DeleteEventFiles`.
- **Reglas**:
  - `requireClaim(ctx, autoID, claimID)` → `ErrAutoNotFound`/`ErrClaimNotFound`.
  - `requireEvent(ctx, claimID, eventID)` → `ErrClaimEventNotFound`.
  - `validateEvent`: fechas con `time.Parse("2006-01-02")`; no futuras; `EventOn >= claim.OccurredOn`; título y descripción con límites en runas.
  - `AddAttachment`: firma real, tamaño, cupo, `sha256`; si el `sha256` ya existe para el evento, devuelve el existente.
  - Escritura atómica: crear dirs `0755`, archivo temporal en el mismo directorio, `io.Copy` con `io.LimitReader(r, MaxClaimEvidenceBytes+1)`, validar tamaño, `os.Rename`, y si falla el insert en DB, borrar el archivo.
  - Rutas: `dataDir/autos/{autoID}/claims/{claimID}/events/{eventID}/{attachmentID}-{safeName}`.
  - `Delete`: borra fila (cascade de adjuntos) y `os.RemoveAll(eventDir)`; warning si falla.
  - `DeleteClaimFiles(autoID, claimID)`: `os.RemoveAll(claimDir)`; warning si falla.
- **Detección de firma** (primeros 512 bytes + `http.DetectContentType` como pista):
  - JPEG `FF D8 FF`; PNG `89 50 4E 47 0D 0A 1A 0A`; WebP `RIFF....WEBP`.
  - PDF `%PDF-`.
  - MP4/QuickTime: `ftyp` en offset 4 con brands `isom/mp42/qt  /M4V`; WebM/Matroska `1A 45 DF A3`.
  - HEIC/HEIF: `ftyp` con brands `heic/heix/hevc/mif1` → `image/heic`.
  - Cualquier otra firma → `ErrAttachmentInvalid`.
- **Borrado del reclamo**: `AutoClaimService` recibe un `ClaimEventFilesCleaner` (`SetEventFilesCleaner`) con `DeleteClaimFiles(autoID, claimID)`; en `Delete`, después de borrar la fila, lo invoca. El auto ya se limpia con `DeleteAutoFiles`.

#### 5.2.3 Backend — API y rutas

- **Ubicación**: `internal/api/auto_claim_event_handlers.go` (nuevo); `internal/api/handlers.go` (campo + `SetAutoClaimEventHandlers`); `internal/api/routes.go` (rutas); `cmd/server/main.go` (wiring).
- **Handlers**: `ListEvents`, `GetEvent`, `CreateEvent`, `UpdateEvent`, `DeleteEvent`, `ListAttachments`, `UploadAttachment`, `DownloadAttachment`, `DeleteAttachment`.
- **Parseo**: `parseClaimPathIDs(r)` para `id`/`claim_id`; `parsePathID(r, "event_id")`; `parsePathID(r, "attachment_id")`.
- **Errores**: reutilizar `ErrAttachmentNotFound`, `ErrAttachmentInvalid`, `ErrAttachmentTooLarge`, `ErrAttachmentLimit`; agregar `ErrClaimEventNotFound` en `auto_records.go` y mapear a `404 not_found`. Respuestas `{error, message}` como el resto.
- **Upload**: `http.MaxBytesReader(w, r.Body, MaxClaimEvidenceBytes+(1<<20))`, `r.ParseMultipartForm(1<<20)`, campo `file`.
- **Download**: `http.ServeFile` con `Content-Type` del registro, `Content-Disposition` y `Cache-Control`; `?download=1` fuerza `attachment`.

#### 5.2.4 Frontend — tipos, API y utilidades

- **Ubicación**:
  - `frontend/src/types/index.ts`: `AutoClaimEvent`, `AutoClaimEventInput`, `AutoClaimEventAttachment`, `ClaimEvidenceKind = 'image' | 'document' | 'video'`.
  - `frontend/src/api/index.ts`: `autos.claims.events.list/get/create/update/delete`, `autos.claims.events.attachments.list/add/delete`, y `attachmentUrl(autoId, claimId, eventId, attachmentId, download?)` (misma que usa `<img>`/`<video>`; la cookie viaja por same-origin).
  - `frontend/src/utils/claimEvent.ts` (nuevo): `sortClaimEventsDesc`, `eventIntervalDays`, `shouldShowEventGap`, `groupClaimEventsByMonth`, `claimEventDateLabel`, `claimEventMediaKind`, `claimEventErrorKey`.
  - `frontend/tests/claimEvent.test.ts` (nuevo).
- **Reglas de utilidades**:
  - `eventIntervalDays(newer, older)` usa `parseDateOnly`/`Date.UTC`, devuelve la diferencia absoluta en días o `null` si una fecha es inválida.
  - `shouldShowEventGap(days)` → `days !== null && days >= 3`.
  - `groupClaimEventsByMonth(events)` se usa solo cuando hay más de un `YYYY-MM` distinto.
  - `claimEventDateLabel(date, locale)` usa `Intl.DateTimeFormat` con `day: 'numeric', month: 'short', year: 'numeric'`; nunca `new Date('YYYY-MM-DD')` directo.
  - `claimEventMediaKind(mime)` → `image`/`document`/`video`, con fallback por extensión solo para UI.

#### 5.2.5 Frontend — timeline y evidencia

- **`ClaimTimeline.tsx`** (nuevo): `<ol>` con línea vertical y nodos (patrón de `BillHistoryModal`), orden descendente; separadores de mes cuando corresponde; chip de intervalo entre eventos con hueco ≥ 3 días; renderiza `ClaimEventCard`.
- **`ClaimEventCard.tsx`** (nuevo): fecha `<time dateTime>`, título, descripción (clamp 3 líneas + «Ver más» P1), `ClaimEvidenceStrip`, `CardMenu` con Editar/Eliminar.
- **`ClaimEvidenceStrip.tsx`** (nuevo): hasta 3 miniaturas de imagen, chips de PDF/video y «+N»; cada ítem abre el visor (imagen/video) o una pestaña nueva (PDF, `rel="noopener"`).
- **`ClaimEvidenceViewer.tsx`** (nuevo): diálogo modal accesible; imágenes con `alt` funcional, video `controls playsInline preload="metadata"` sin autoplay; navegación prev/next, contador, Esc, foco atrapado y retorno de foco.
- **`ClaimEventModal.tsx`** (nuevo): formulario de REQ-009; cola de archivos con `URL.createObjectURL` y `revokeObjectURL`; barra/estado de subida por archivo; `DeleteModal` para adjuntos existentes.
- **`AutoClaimShowPage.tsx`**: nueva sección «Historial» entre datos y reparaciones; estado `events`, `eventsLoading`, `eventModal`, `eventDelete`, `viewer`; carga en paralelo con el detalle; `CreateMenu` en el header de la sección; contador; estado vacío; toasts.
- **`ClaimModal.tsx`**: hint de número opcional; sin `required`; el resto no cambia.
- **Sin rutas nuevas**: `App.tsx` y `BACK_ROUTES` no cambian.

#### 5.2.6 Frontend — i18n

Claves nuevas en `frontend/public/i18n/{es,en}.json` (misma estructura):

- `autos.claims.events.section_title` («Historial» / «History»), `section_count`, `add` («Agregar evento» / «Add event»), `empty_title`, `empty_hint`, `load_error`.
- `autos.claims.events.fields.title`, `fields.date`, `fields.description`.
- `autos.claims.events.errors.title_required`, `title_too_long`, `date_required`, `date_invalid`, `date_future`, `date_before_claim`, `description_too_long`, `save_error`.
- `autos.claims.events.toasts.created`, `updated`, `deleted`, `delete_error`.
- `autos.claims.events.delete_title`, `delete_subtitle`.
- `autos.claims.events.gap` («{count} días» / «{count} days»), `gap_aria`, `today`.
- `autos.claims.events.evidence.title` («Evidencia»), `add_file`, `take_photo`, `pending`, `uploading`, `upload_error`, `delete_title`, `delete_subtitle`, `hint` («Hasta 25 MB por archivo: imágenes, PDF, MP4/MOV/WebM. Máximo 20 por evento.»), `too_large`, `invalid_type`, `empty`, `limit`.
- `autos.claims.events.media.image`, `media.document`, `media.video`, `media.more`, `viewer_label`, `viewer_prev`, `viewer_next`, `viewer_position`, `photo_alt`, `video_unsupported`, `download`.
- `autos.claims.number_optional_hint`.

### 5.3 Modelo de datos

```
auto_claim_events (nueva)
├─ id INTEGER PK AUTOINCREMENT
├─ claim_id INTEGER NOT NULL FK auto_claims(id) ON DELETE CASCADE
├─ event_on TEXT NOT NULL                 -- YYYY-MM-DD (fecha principal)
├─ title TEXT NOT NULL
├─ description TEXT NOT NULL DEFAULT ''
├─ created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
├─ updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
└─ INDEX (claim_id, event_on DESC, id DESC)

auto_claim_event_attachments (nueva)
├─ id INTEGER PK AUTOINCREMENT
├─ event_id INTEGER NOT NULL FK auto_claim_events(id) ON DELETE CASCADE
├─ media_type TEXT NOT NULL CHECK (media_type IN ('image','document','video'))
├─ file_name TEXT NOT NULL
├─ mime_type TEXT NOT NULL
├─ size_bytes INTEGER NOT NULL CHECK (size_bytes > 0)
├─ sha256 TEXT NOT NULL DEFAULT ''
├─ created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
├─ INDEX (event_id, id)
└─ UNIQUE INDEX (event_id, sha256) WHERE sha256 <> ''
```

Archivos:
```
{DATA_DIR}/autos/{autoID}/claims/{claimID}/events/{eventID}/{attachmentID}-{nombre-sanitizado}
```

Migración `0077_auto_claim_events.up.sql` (resumen):

```sql
CREATE TABLE IF NOT EXISTS auto_claim_events (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    claim_id INTEGER NOT NULL,
    event_on TEXT NOT NULL,
    title TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (claim_id) REFERENCES auto_claims(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_auto_claim_events_claim_date
    ON auto_claim_events(claim_id, event_on DESC, id DESC);

CREATE TABLE IF NOT EXISTS auto_claim_event_attachments (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    event_id INTEGER NOT NULL,
    media_type TEXT NOT NULL CHECK (media_type IN ('image', 'document', 'video')),
    file_name TEXT NOT NULL,
    mime_type TEXT NOT NULL,
    size_bytes INTEGER NOT NULL CHECK (size_bytes > 0),
    sha256 TEXT NOT NULL DEFAULT '',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (event_id) REFERENCES auto_claim_events(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_auto_claim_event_attachments_event
    ON auto_claim_event_attachments(event_id, id);

CREATE UNIQUE INDEX IF NOT EXISTS idx_auto_claim_event_attachments_dedupe
    ON auto_claim_event_attachments(event_id, sha256) WHERE sha256 <> '';
```

Down:
```sql
DROP INDEX IF EXISTS idx_auto_claim_event_attachments_dedupe;
DROP INDEX IF EXISTS idx_auto_claim_event_attachments_event;
DROP TABLE IF EXISTS auto_claim_event_attachments;
DROP INDEX IF EXISTS idx_auto_claim_events_claim_date;
DROP TABLE IF EXISTS auto_claim_events;
```

### 5.4 APIs / Contratos

#### `GET /api/autos/{id}/claims/{claim_id}/events`

**Response 200**:
```json
[
  {
    "id": 3,
    "claim_id": 7,
    "event_on": "2026-12-03",
    "title": "Visita al taller A",
    "description": "Cotización de chapa y pintura",
    "created_at": "2026-12-03T15:20:00Z",
    "updated_at": "2026-12-03T15:20:00Z",
    "attachments": [
      {
        "id": 11,
        "event_id": 3,
        "media_type": "image",
        "file_name": "foto-demo-01.jpg",
        "mime_type": "image/jpeg",
        "size_bytes": 348211,
        "sha256": "0000000000000000000000000000000000000000000000000000000000000000",
        "created_at": "2026-12-03T15:21:00Z"
      }
    ]
  }
]
```

#### `POST /api/autos/{id}/claims/{claim_id}/events`

**Request**:
```json
{ "event_on": "2026-12-03", "title": "Visita al taller A", "description": "Cotización de chapa y pintura" }
```
**Response 201**: el evento creado con `attachments: []`.  
**Errores**: `400 invalid_request` (título vacío/largo, descripción larga), `400 invalid_date` (formato, futura o anterior al hecho), `404 not_found` (auto o reclamo).

#### `PUT /api/autos/{id}/claims/{claim_id}/events/{event_id}`

**Request**: `{ "event_on": "...", "title": "...", "description": "..." }` (reemplaza los tres campos).  
**Response 200**: evento actualizado. **Errores**: iguales a `POST` + `404 not_found` (evento).

#### `DELETE /api/autos/{id}/claims/{claim_id}/events/{event_id}`

**Response 200**: `{"message":"Evento eliminado"}`. **Errores**: `404 not_found`.

#### `POST /api/autos/{id}/claims/{claim_id}/events/{event_id}/attachments`

**Request**: `multipart/form-data` con `file`.  
**Response 201**:
```json
{ "id": 11, "event_id": 3, "media_type": "image", "file_name": "foto-demo-01.jpg",
  "mime_type": "image/jpeg", "size_bytes": 348211, "sha256": "...", "created_at": "..." }
```
**Errores**: `400 attachment_invalid`, `409 attachment_limit`, `413 attachment_too_large`, `404 attachment_not_found`/`not_found`.

#### `GET /api/autos/{id}/claims/{claim_id}/events/{event_id}/attachments/{attachment_id}`

Devuelve el binario con `Content-Type` real, `Content-Disposition: inline` (`attachment` con `?download=1`), `Cache-Control: private, max-age=31536000, immutable`, `X-Content-Type-Options: nosniff` y soporte de `Range`.

#### `DELETE /api/autos/{id}/claims/{claim_id}/events/{event_id}/attachments/{attachment_id}`

**Response 200**: `{"message":"Adjunto eliminado"}`. **Errores**: `404 attachment_not_found`.

#### Contrato MCP (resumen)

- `auto_claim_events_list`: `{ auto_id, claim_id }` → lista con `attachments`.
- `auto_claim_events_get`: `{ auto_id, claim_id, event_id }` → evento con `attachments`.
- `auto_claim_events_create`: `{ auto_id, claim_id, event_on, title, description?, dry_run? }`.
- `auto_claim_events_update`: `{ auto_id, claim_id, event_id, event_on?, title?, description?, dry_run? }` (merge parcial).
- `auto_claim_events_delete`: `{ auto_id, claim_id, event_id, dry_run? }`.
- `auto_claim_event_attachment_list`: `{ auto_id, claim_id, event_id }`.
- `auto_claim_event_attachment_add`: `{ auto_id, claim_id, event_id, file_name, mime_type?, data_base64, dry_run? }` (≤ 512 KiB decodificados).
- `auto_claim_event_attachment_delete`: `{ auto_id, claim_id, event_id, attachment_id, dry_run? }`.

### 5.5 Validaciones (tabla normativa)

| Caso | Regla | HTTP | Código |
|---|---|---|---|
| Auto inexistente | `auto_id` no existe | 404 | `not_found` |
| Reclamo inexistente o de otro auto | `auto_claims.auto_id != auto_id` | 404 | `not_found` |
| Evento inexistente o de otro reclamo | `claim_id` no coincide | 404 | `not_found` |
| `event_on` inválida | Formato distinto de `YYYY-MM-DD` | 400 | `invalid_date` |
| `event_on` futura | `> hoy` | 400 | `invalid_date` |
| `event_on` anterior al hecho | `< auto_claims.occurred_on` | 400 | `invalid_date` |
| `title` vacío | `trim` vacío | 400 | `invalid_request` |
| `title` largo | `> 120` runas | 400 | `invalid_request` |
| `description` larga | `> 2000` runas | 400 | `invalid_request` |
| Archivo vacío | 0 bytes | 400 | `attachment_invalid` |
| Archivo > 25 MB | `> MaxClaimEvidenceBytes` | 413 | `attachment_too_large` |
| Firma no permitida | No es JPEG/PNG/WebP/HEIC/PDF/MP4/MOV/WebM | 400 | `attachment_invalid` |
| Más de 20 adjuntos | `CountAttachments >= 20` | 409 | `attachment_limit` |
| Adjunto inexistente | ID no existe en el evento | 404 | `attachment_not_found` |
| Reclamo con reparaciones | Se conserva el bloqueo de SPEC-187 | 409 | `claim_has_repairs` |

### 5.6 Comportamiento UI

| Elemento | Regla |
|---|---|
| Orden | `event_on DESC, id DESC` (más reciente primero) |
| Formato de fecha | `12 mar 2026` con `<time datetime="2026-03-12">`; sin hora |
| Separador de mes | Solo si hay más de un `YYYY-MM` distinto; header sticky no requerido |
| Chip de intervalo | Entre eventos consecutivos con hueco ≥ 3 días; texto «N días», simétrico |
| Evidencia | 3 miniaturas + chips PDF/video + «+N»; PDF en pestaña nueva; imagen/video en visor |
| Estado vacío | Ícono `clock`, título, explicación; sin botón dentro del vacío |
| Alta | `CreateMenu` en el header de la sección |
| Acciones por evento | `CardMenu`: Editar (`app.edit`), Eliminar (`app.delete`) |
| Modal | `z-[60]`, sin cierre por fuera, X y Cancelar siempre visibles |
| Confirmaciones | `DeleteModal` (`z-[80]`) con palabra `confirmo` para evento y adjunto |
| Visor | `z-[60]`, diálogo modal, Esc, foco atrapado, sin autoplay |

### 5.7 Dependencias

- **Internas**: `AutoClaimStorage`, `AutoClaimService`, `AutoClaimHandlers`, `AutoClaimEventStorage`, `AutoClaimEventService`, `AutoClaimEventHandlers`, `AutoClaimShowPage`, `ClaimModal`, `CreateMenu`, `CardMenu`, `DeleteModal`, `Icon`, `utils/autoClaim.ts`, `utils/claimEvent.ts`, i18n, MCP `autos`.
- **Externas**: ninguna nueva. La compresión de imágenes usa canvas del navegador; el servidor usa solo stdlib (`net/http`, `mime`, `crypto/sha256`, `os`, `io`).

---

## 6. Impacto en tools MCP

> Obligatorio (`DELIV-MCP-IMPACT`). Análisis ejecutado con `./scripts/check-mcp-impact.sh --files internal/models/auto_claim_event.go,internal/storage/auto_claim_event.go,internal/services/auto_claim_event.go,internal/api/auto_claim_event_handlers.go,internal/api/routes.go,internal/api/handlers.go,cmd/server/main.go,migrations/0077_auto_claim_events.up.sql,internal/mcp/tools/autos/claim_events.go,docs/mcp/tools/impact.json,docs/mcp/tools/crud-coverage.json` y validado por un subagente (`DELIV-MCP-IMPACT-SUBAGENT`).

### 6.1 Tools nuevas

| Tool | Tipo | Ruta de dependencia | Contrato |
|---|---|---|---|
| `auto_claim_events_list` | Lectura | `claim_events.go` → `AutosAPI.ListClaimEvents` (`internal/mcp/api/autos.go`) → `GET /api/autos/{id}/claims/{claim_id}/events` → `AutoClaimEventHandlers.ListEvents` → `AutoClaimEventService.List` → `AutoClaimEventStorage.ListByClaim` → `auto_claim_events` + `auto_claim_event_attachments` | Nueva, `readOnlyHint=true`, `openWorldHint=false` |
| `auto_claim_events_get` | Lectura | Ídem → `GET .../events/{event_id}` → `GetEvent` | Nueva, lectura |
| `auto_claim_events_create` | Escritura | `POST .../events` → `CreateEvent` → `AutoClaimEventService.Create` | Nueva, `dry_run`, validación previa |
| `auto_claim_events_update` | Escritura | `PUT .../events/{event_id}` → `UpdateEvent` (merge parcial en el cliente MCP) | Nueva, `dry_run` |
| `auto_claim_events_delete` | Escritura | `DELETE .../events/{event_id}` → `DeleteEvent` → limpia archivos | Nueva, `dry_run`, `destructiveHint=true` |
| `auto_claim_event_attachment_list` | Lectura | `GET .../events/{event_id}/attachments` → `ListAttachments` | Nueva, lectura |
| `auto_claim_event_attachment_add` | Escritura | `POST .../events/{event_id}/attachments` → `UploadAttachment` (base64 ≤ 512 KiB) | Nueva, `dry_run`, `destructiveHint=false` |
| `auto_claim_event_attachment_delete` | Escritura | `DELETE .../attachments/{attachment_id}` → `DeleteAttachment` | Nueva, `dry_run`, `destructiveHint=true` |

### 6.2 Tools existentes con impacto real

| Tool | ¿Afectada? | Motivo / ruta de dependencia | Contrato |
|---|---|---|---|
| `auto_claims_list` | Sí (dependencia) | `internal/mcp/tools/autos/`, `internal/models/auto_claim.go`, `migrations/0077`; sin cambio de salida | Sin cambios |
| `auto_claims_get` | Sí (dependencia) | Ídem; el detalle HTTP **no** incluye eventos (se consultan aparte) | Sin cambios |
| `auto_claims_create` | Sí (dependencia) | Ídem; el alta no cambia | Sin cambios |
| `auto_claims_update` | Sí (dependencia) | Ídem; los estados no cambian | Sin cambios |
| `auto_claims_delete` | Sí (comportamiento) | Ahora elimina en cascada eventos/adjuntos y limpia archivos; mismos códigos | Sin cambio de esquema; documentar la cascada |
| `auto_maintenances_list/get/update/delete` | Sí (dependencia) | Declaran `internal/mcp/tools/autos/`, `internal/services/auto_claim.go`, `internal/storage/auto_claim.go`, `internal/models/auto_claim.go`, `migrations/` | Sin cambios |
| `autos_maintenance_register` | Sí (dependencia) | Ídem | Sin cambios |
| `autos_insurance_register` | Sí (dependencia) | Declara `internal/services/auto_claim.go`, `internal/models/auto_claim.go`, `migrations/` | Sin cambios |
| Resto del catálogo (122 tools) | Sí (manifiesto) | `shared.affects_all` incluye `internal/models/`, `migrations/`, `internal/api/routes.go`, `internal/api/handlers.go`, `cmd/server/` e `internal/mcp/api/`; la spec toca esas rutas | Sin cambios |

### 6.3 Cobertura CRUD

| Entidad | Tipo | Create | Read | List | Update | Delete | Migración |
|---|---|---|---|---|---|---|---|
| `auto_claim_events` | `crud` | `auto_claim_events_create` | `auto_claim_events_get` | `auto_claim_events_list` | `auto_claim_events_update` | `auto_claim_events_delete` | `0077_auto_claim_events` |
| `auto_claim_event_attachments` | `support` | `auto_claim_event_attachment_add` | — | `auto_claim_event_attachment_list` | — (no editable) | `auto_claim_event_attachment_delete` | `0077_auto_claim_events` |

`docs/mcp/tools/crud-coverage.json` debe declarar `auto_claim_events` con `kind: "crud"`, `specs: ["SPEC-189"]`, la migración `0077_auto_claim_events.up.sql`/`.down.sql` y las cinco operaciones; `auto_claim_event_attachments` con `kind: "support"`, la misma migración y sin `operations` (la evidencia no tiene edición; el validador solo exige operaciones para `crud`). También se agrega `SPEC-189` a `auto_claims.specs` por el cambio de comportamiento del borrado.

### 6.4 Inventario de tools marcadas por `shared.affects_all` (122 existentes + 8 nuevas = 130)

`alerts_list`, `auto_claim_event_attachment_add`, `auto_claim_event_attachment_delete`, `auto_claim_event_attachment_list`, `auto_claim_events_create`, `auto_claim_events_delete`, `auto_claim_events_get`, `auto_claim_events_list`, `auto_claim_events_update`, `auto_claims_create`, `auto_claims_delete`, `auto_claims_get`, `auto_claims_list`, `auto_claims_update`, `auto_fuel_logs_create`, `auto_fuel_logs_delete`, `auto_fuel_logs_list`, `auto_fuel_logs_update`, `auto_inspections_delete`, `auto_inspections_ignore`, `auto_inspections_list`, `auto_inspections_update`, `auto_maintenances_delete`, `auto_maintenances_get`, `auto_maintenances_list`, `auto_maintenances_update`, `auto_rentals_create`, `auto_rentals_delete`, `auto_rentals_list`, `auto_rentals_update`, `automation_accounts_list`, `automation_runs_list`, `autos_create`, `autos_finance_summary`, `autos_inspection_alerts`, `autos_inspection_register`, `autos_insurance_register`, `autos_list`, `autos_maintenance_register`, `autos_update`, `bank_accounts_create`, `bank_accounts_search`, `bank_accounts_update`, `banks_create`, `bills_by_month`, `bills_generate`, `bills_list`, `bills_pay`, `bills_projection`, `bills_summary`, `budget_accounts_list`, `budget_categories_list`, `budget_month_view`, `budget_transactions_create`, `budget_transactions_delete`, `budget_transactions_get`, `budget_transactions_list`, `budget_transactions_update`, `credit_card_statements_get`, `credit_card_statements_list`, `credit_cards_create`, `credit_cards_search`, `credit_cards_update`, `debt_bills_list`, `debt_bills_pay`, `debt_bills_payment_date_update`, `debt_bills_payment_reference_update`, `entities_search`, `home_device_create`, `home_device_delete`, `home_device_get`, `home_device_list`, `home_device_status`, `home_device_type_create`, `home_device_type_list`, `home_device_update`, `home_maintenance_create`, `home_maintenance_get`, `home_maintenance_item_delete`, `home_maintenance_item_move`, `home_maintenance_item_update`, `home_maintenance_labor_register`, `home_maintenance_list`, `home_maintenance_supplies_register`, `home_maintenance_update`, `home_work_request_attachment_add`, `home_work_request_attachment_delete`, `home_work_request_attachment_list`, `home_work_request_attachment_upload_link`, `home_work_request_convert`, `home_work_request_create`, `home_work_request_get`, `home_work_request_list`, `home_work_request_status`, `home_work_request_update`, `homes_create`, `homes_delete`, `homes_get`, `homes_update`, `institutions_create`, `institutions_delete`, `institutions_update`, `pension_catalogs_list`, `pension_finance_summary`, `pension_month_summary`, `pension_records_create`, `pension_records_delete`, `pension_records_get`, `pension_records_list`, `pension_records_pay`, `pension_records_update`, `rental_home_status`, `rental_lease_get`, `rental_leases_list`, `rental_portfolio_summary`, `residential_expenses_create`, `residential_expenses_delete`, `residential_expenses_get`, `residential_expenses_list`, `residential_expenses_update`, `residentials_create`, `residentials_delete`, `residentials_get`, `residentials_list`, `residentials_update`, `services_create`, `services_delete`, `services_get`, `services_update`, `settings_status`.

Las 122 existentes quedan afectadas solo por dependencia de manifiesto (sus contratos no cambian). Las 8 nuevas se agregan al catálogo. El Developer debe volver a correr `./scripts/check-mcp-impact.sh --files <archivos>` al terminar y declarar cualquier tool adicional que el script marque.

**Validación subagente**: `explore` — sesión `ses_d99e24e9bffe3FdidUUaTNsfUN` — veredicto: **impacto transversal**. Las 122 tools actuales quedan marcadas por `shared.affects_all` (`internal/models/`, `migrations/`, `internal/api/routes.go`, `internal/api/handlers.go`, `cmd/server/`, `internal/mcp/api/`). El contrato visible no cambia para las tools existentes; se suman 8 tools de eventos/evidencia y `crud-coverage.json` debe declarar `auto_claim_events` (`crud`) y `auto_claim_event_attachments` (`support`). Los archivos nuevos `internal/{storage,services,api}/auto_claim_event*` deben declararse como `dependencies` en `impact.json` porque no disparan impacto por ruta compartida.

**Manifest**: `docs/mcp/tools/impact.json`  
**Contrato**: `docs/mcp/tools/contracts.json`  
**Documentación**: `docs/mcp/tools/autos.md`, `docs/mcp/tools/README.md`, `docs/mcp/README.md`, `docs/mcp/tools/impact.md`  
**Guardrails**: `./scripts/check-mcp-impact.sh --check-map`, `./scripts/check-mcp-impact.sh --staged --gate`, `./scripts/check-mcp-docs.sh --staged`, `./scripts/check-mcp-crud-coverage.sh --check-map`, `./scripts/check-mcp-crud-coverage.sh --staged`, `go test ./internal/mcp/...`, `go test ./internal/api -run TestMCPBackendContract`.

---

## 7. Criterios de Aceptación

### 7.1 Funcionales

- [ ] **CA-CLAIM-EVENT-001**: `GET /api/autos/{id}/claims/{claim_id}/events` devuelve solo los eventos del reclamo, ordenados por `event_on DESC, id DESC`, con `attachments` y sin N+1.
- [ ] **CA-CLAIM-EVENT-002**: `POST` con `event_on`, `title` y `description` válidos responde `201` y el evento queda asociado al reclamo; sin `description` se guarda `''`.
- [ ] **CA-CLAIM-EVENT-003**: `POST` con título vacío o > 120 caracteres responde `400 invalid_request`.
- [ ] **CA-CLAIM-EVENT-004**: `POST` con fecha inválida, futura o anterior a `occurred_on` responde `400 invalid_date`.
- [ ] **CA-CLAIM-EVENT-005**: `POST`/`GET`/`PUT`/`DELETE` con un reclamo de otro auto o un evento de otro reclamo responde `404 not_found`.
- [ ] **CA-CLAIM-EVENT-006**: `PUT` actualiza fecha, título y descripción; `DELETE` borra el evento y sus adjuntos (filas y archivos).
- [ ] **CA-CLAIM-EVIDENCE-001**: `POST .../attachments` con `foto-demo-01.jpg` (JPEG real) responde `201`, `media_type=image` y guarda el archivo bajo `DATA_DIR/autos/{autoID}/claims/{claimID}/events/{eventID}/`.
- [ ] **CA-CLAIM-EVIDENCE-002**: Un PDF con cabecera `%PDF-` se guarda como `document`; un MP4 con `ftyp` se guarda como `video`.
- [ ] **CA-CLAIM-EVIDENCE-003**: Un archivo con extensión `.jpg` pero firma inválida responde `400 attachment_invalid`; uno de más de 25 MB responde `413 attachment_too_large`.
- [ ] **CA-CLAIM-EVIDENCE-004**: El adjunto 21 de un evento responde `409 attachment_limit`.
- [ ] **CA-CLAIM-EVIDENCE-005**: Subir dos veces el mismo archivo (mismo `sha256`) no duplica la fila ni el archivo; devuelve el adjunto existente.
- [ ] **CA-CLAIM-EVIDENCE-006**: `GET .../attachments/{attachment_id}` devuelve el `Content-Type` real, `nosniff`, `Cache-Control` y soporta `Range` (video); `?download=1` fuerza `Content-Disposition: attachment`.
- [ ] **CA-CLAIM-EVIDENCE-007**: `DELETE .../attachments/{attachment_id}` borra la fila y el archivo; un ID de otro evento responde `404 attachment_not_found`.
- [ ] **CA-CLAIM-EVIDENCE-008**: Borrar un reclamo elimina sus eventos, adjuntos y el directorio `.../claims/{claimID}`; borrar el auto elimina todo el árbol con `DeleteAutoFiles`.
- [ ] **CA-CLAIM-NUMBER-001**: `POST /api/autos/{id}/claims` sin `claim_number` responde `201` con `claim_number: ""`.
- [ ] **CA-CLAIM-NUMBER-002**: `PUT` posterior con `claim_number: "SIN-DEMO-001"` guarda el número; otro `PUT` con `""` lo limpia.
- [ ] **CA-CLAIM-NUMBER-003**: `auto_claims_create` sin `claim_number` y `auto_claims_update` con el número funcionan; `ClaimModal` muestra el hint y no exige el campo.
- [ ] **CA-MCP-CLAIM-EVENTS-001**: `auto_claim_events_list/get/create/update/delete` funcionan con `dry_run` y escritura real; `update` hace merge parcial.
- [ ] **CA-MCP-CLAIM-EVENTS-002**: `auto_claim_event_attachment_list/add/delete` funcionan; `add` rechaza `data_base64` > 512 KiB decodificados y firmas inválidas sin llamar al backend.
- [ ] **CA-DELIV-MCP-IMPACT**: La sección 6 declara las tools afectadas y tiene `Validación subagente:` válida.
- [ ] **CA-DELIV-MCP-CRUD**: `crud-coverage.json` declara `auto_claim_events` (`crud`, 5 operaciones) y `auto_claim_event_attachments` (`support`) con la migración `0077`; `./scripts/check-mcp-crud-coverage.sh --staged` pasa.
- [ ] **CA-DELIV-MCP-DOCS**: `autos.md`, `README.md` de tools, `docs/mcp/README.md`, `impact.json`, `contracts.json` y `crud-coverage.json` se actualizan en el mismo commit; la redacción se delega a un subagente.
- [ ] **CA-TEST-MCP-CONTRACT**: `contracts.json` regenerado con intención; `go test ./internal/mcp/...` y `TestMCPBackendContract` pasan.

### 7.2 UI/UX

- [ ] **CA-UI-CLAIM-TIMELINE-001**: El detalle del reclamo muestra la sección «Historial» entre datos y reparaciones, con contador y `CreateMenu` «Agregar evento».
- [ ] **CA-UI-CLAIM-TIMELINE-002**: Los eventos se muestran en orden descendente con fecha `12 mar 2026` en `<time datetime>`.
- [ ] **CA-UI-CLAIM-TIMELINE-003**: Con eventos en dos meses distintos aparecen separadores de mes; con eventos del mismo mes no aparecen.
- [ ] **CA-UI-CLAIM-TIMELINE-004**: Entre dos eventos con 7 días de diferencia se muestra el chip «7 días»; con 2 días no se muestra.
- [ ] **CA-UI-CLAIM-TIMELINE-005**: Sin eventos se muestra el estado vacío explicativo y el `CreateMenu` sigue disponible en el header.
- [ ] **CA-UI-CLAIM-TIMELINE-006**: Un evento muestra hasta 3 miniaturas y chips de PDF/video con «+N» si hay más.
- [ ] **CA-UI-CLAIM-EVENT-MODAL**: El modal crea un evento con fecha, título y descripción; valida junto al campo; deshabilita Guardar mientras guarda/sube; al crear con archivos en cola los sube después y permite reintentar si falla.
- [ ] **CA-UI-CLAIM-EVIDENCE-VIEWER**: Tocar una imagen abre el visor con foco atrapado, Esc, retorno de foco y sin cierre por click fuera; un video se reproduce con controles y sin autoplay; un PDF abre en pestaña nueva.
- [ ] **CA-UI-DARKMODE**: Timeline, cards, chip de intervalo, modal y visor se ven legibles en tema claro y oscuro.
- [ ] **CA-UI-LIST-PATTERN**: Los eventos son items de línea de tiempo con `CardMenu`; no hay formularios inline.
- [ ] **CA-UI-CREATE-MENU**: El alta vive en `CreateMenu`; no hay botón «+» ni «Crear» suelto, tampoco en el estado vacío.
- [ ] **CA-UI-EDIT-LABEL**: Editar/Eliminar usan `app.edit`/`app.delete`.
- [ ] **CA-UI-I18N**: Todas las claves nuevas existen en `es` y `en`; `npm run check:i18n` pasa.
- [ ] **CA-UI-GUARDRAIL**: `npm run check:ui`, `check:i18n`, `check:numbers` y `npm run build` pasan.
- [ ] **CA-UI-STYLE**: Se usan tokens del tema, sin colores hardcodeados.
- [ ] **CA-UX-MODAL**: El modal y el visor no cierran por click fuera, tienen X/Cancelar visibles y respetan `z-[60]`/`z-[80]`.
- [ ] **CA-UX-MODAL-CONFIRM**: El borrado de evento y de adjunto usa `DeleteModal`, enfoca el input y acepta Enter con `confirmo`.
- [ ] **CA-UX-DETAIL-ACTIONS**: Editar/Eliminar de cada evento están en su `CardMenu`, no como íconos sueltos.
- [ ] **CA-UX-DETAIL-READONLY**: El detalle sigue sin inputs ni botones Guardar/Cancelar.
- [ ] **CA-UX-PREREQ**: Sin reclamo no se ofrece crear eventos; sin evento guardado no se ofrece adjuntar; el backend responde 404.
- [ ] **CA-UX-EMPTY**: El estado vacío explica qué es el historial y no muestra una sección en blanco.
- [ ] **CA-UX-LOADING**: La sección muestra carga visible y los botones se deshabilitan durante operaciones.
- [ ] **CA-UX-FEEDBACK**: Alta/edición/borrado y subida de evidencia muestran toast o error visible junto al campo.
- [ ] **CA-UX-FORMS**: El modal tiene Guardar (primario) y Cancelar (secundario) y valida antes de enviar.

### 7.3 Datos, seguridad y calidad

- [ ] **CA-DATA-MIGRATIONS**: `0077` up/down se aplican y revierten en una copia de producción en `/tmp`; `PRAGMA foreign_key_check` no devuelve filas; las tablas existentes no se reescriben.
- [ ] **CA-DATA-PRODCOPY**: Se validan conteos de reclamos y el vínculo `auto_maintenances.claim_id` antes/después sobre la copia; la copia se borra.
- [ ] **CA-SEC-SYNTHETIC**: Spec, tests, issue y ejemplos usan solo datos `demo-*`; las imágenes/PDF/video de prueba se generan con bytes sintéticos, no se commitean archivos reales.
- [ ] **CA-SEC-COMMIT**: `git diff --cached` sin PII, secretos, DBs, PDFs, imágenes, videos ni exports; hooks instalados; sin `--no-verify`.
- [ ] **CA-ARCH-LAYERS**: El SQL vive en `migrations/`/`storage`; el manejo de archivos en el servicio; los handlers solo parsean y responden.
- [ ] **CA-ARCH-IHOST**: Sin dependencias nuevas ni procesos; sin transcodificación ni miniaturas en servidor.
- [ ] **CA-TEST-LOCAL**: `go build ./...`, `go test ./...`, `npm test`, `npm run build` y guardrails pasan; `internal/db/migrate_077_test.go`, `internal/storage/auto_claim_event_test.go`, `internal/services/auto_claim_event_test.go`, `internal/api/auto_claim_event_handlers_test.go`, `internal/mcp/tools/autos/claim_events_test.go` y `frontend/tests/claimEvent.test.ts` están verdes.
- [ ] **CA-TEST-SERVER**: `./scripts/check-server.sh` responde OK con puerto y `DATA_DIR` aislados; la prueba manual usa el usuario de `create-test-user.sh`.
- [ ] **CA-TEST-USER-FLOW**: El usuario confirma la prueba manual (🤖) antes de `pending_release`.
- [ ] **CA-NF-001**: 200 eventos y 1000 adjuntos se listan por debajo de 150 ms en el iHost.
- [ ] **CA-NF-002**: Sin dependencias nuevas de Go ni npm; el build pasa.
- [ ] **CA-NF-003**: Todos los endpoints de datos y descarga están detrás de `authMiddleware`; las tools de escritura respetan `dry_run` y `P40LA_MCP_ALLOW_WRITES`.
- [ ] **CA-DELIV-WORKTREE / CA-DELIV-CONFIRM / CA-DELIV-COMMIT / CA-DELIV-HOOKS / CA-DELIV-LABELS**: trabajo en `/home/paulomcnally/github/p40la-ihost-spec-189` (rama `feature/SPEC-189`), commits `SPEC-189: ...`, hooks instalados, merge/push con confirmación explícita y labels válidos.

### 7.4 Testing

- **Unit tests (Go)**:
  - `internal/services/auto_claim_event_test.go`: validación de título/descripción/fechas; pertenencia auto→reclamo→evento; límites de archivo; firmas válidas e inválidas; deduplicación por `sha256`; limpieza de archivos al borrar evento y reclamo.
  - `internal/storage/auto_claim_event_test.go`: CRUD, orden, batch de adjuntos, cascade y conteo.
  - `internal/api/auto_claim_event_handlers_test.go`: flujo completo (crear evento → subir imagen/PDF/video → listar → descargar con Range → borrar), códigos `400/404/409/413`.
  - `internal/db/migrate_077_test.go`: columnas, CHECK de `media_type`, FK cascade, índices, up/down y `PRAGMA foreign_key_check`.
  - `internal/services/auto_claim_test.go`: alta sin `claim_number` y actualización posterior; el borrado de reclamo invoca la limpieza de archivos.
- **Unit tests (frontend)**: `frontend/tests/claimEvent.test.ts` con orden descendente, intervalos (0, 2, 3, 7), agrupación por mes, detección de tipo por MIME y formato de fecha sin corrimiento de día.
- **MCP tests**: `internal/mcp/tools/autos/claim_events_test.go` (dry-run/escritura, base64, límites), `protocol_test.go` (nombres literales), `tools_test.go` (`fakeAPI`) y `contract_test.go` (`contractAPI` + golden).
- **Migración**: copia de producción en `/tmp`; contar reclamos y verificar `auto_maintenances.claim_id` antes/después; correr up y down; borrar la copia.
- **E2E/manual**: crear auto → póliza → reclamo **sin número** → agregar el número después → registrar 5 eventos en fechas distintas (choque, documentación, taller A, taller B, reparación) → adjuntar 2 fotos, 1 PDF y 1 video → verificar orden, separadores, chips de intervalo, miniaturas, visor y descarga de PDF → borrar un adjunto y un evento → borrar el reclamo → verificar en disco que no quedan archivos → probar darkmode, móvil y los estados vacíos.

---

## 8. Plan de Implementación

### 8.1 Fases

| Fase | Descripción | Estimación | Dependencias |
|---|---|---|---|
| 1 | Migración `0077`, modelos, storage y tests de migración/storage | 0,5 día | Ninguna |
| 2 | Servicio de eventos y evidencia, handlers, rutas, wiring y tests | 1 día | Fase 1 |
| 3 | MCP: cliente, 8 tools, manifiesto, contrato, cobertura, docs y tests | 0,5 día | Fase 2 |
| 4 | Frontend: tipos, API, utilidades, timeline, modal, visor y página | 1 día | Fase 2 |
| 5 | i18n, guardrails, copia de producción, prueba manual y correcciones | 0,5 día | Fases 3-4 |

### 8.2 Milestones

1. **MVP**: tablas, CRUD de eventos, evidencia (imagen/PDF/video), timeline descendente con chips de intervalo, modal y visor, número opcional, tests.
2. **V1.0**: separadores de mes, captura móvil, compresión de imágenes, accesibilidad del visor, docs MCP completas.

---

## 9. Riesgos y Mitigaciones

| Riesgo | Probabilidad | Impacto | Mitigación |
|---|---|---|---|
| Crecimiento de disco por video (25 MB × 20 por evento) | Media | Alto | Límites por archivo y por evento; hint visible; documentar monitoreo del volumen; cuota por reclamo en P2 |
| Video MOV/HEVC no reproducible en todos los navegadores | Media | Medio | Aceptar y guardar; el visor detecta y ofrece descarga; no transcodificar en el iHost |
| Archivos huérfanos si falla la limpieza | Baja | Bajo | Escritura atómica; limpieza en borrado con `slog.Warn`; `DeleteAutoFiles` cubre el auto completo |
| Corrimiento de un día por zona horaria | Media | Medio | `event_on` como fecha pura; `parseDateOnly` con `Date.UTC`; test explícito |
| Body MCP de 1 MB limita la evidencia | Alta | Bajo | `add` inline ≤ 512 KiB; video y archivos grandes desde la UI; documentado |
| Migración `0077` colisiona con otra spec | Baja | Medio | `0076` ya está en `main`; recalcular el número al implementar y verificar `migrations/` |
| Rebuild/borrado accidental de evidencia | Baja | Alto | `DeleteModal` con palabra; cascada documentada; prueba manual de borrado |
| HEIC subido desde iPhone no se ve en Chrome | Media | Bajo | Compresión a JPEG en cliente (P1); si no, visor ofrece descarga |
| Timeline con muchos eventos afecta el render | Baja | Bajo | Orden y agrupación O(n); sin virtualización; “Ver más” para descripciones (P1) |
| Regresión en mantenimientos por tocar adjuntos | Baja | Alto | No se modifica `auto_attachments`; evidencia en tablas propias; tests de mantenimientos siguen verdes |

---

## 10. Notas, Supuestos y Referencias

### 10.1 Supuestos (marcados para validación con el usuario)

1. **Orden descendente**: el historial muestra primero lo más reciente. Si el usuario prefiere la narrativa hecho → entrega, se puede invertir con un cambio acotado (o agregar el toggle P2).
2. **Sin eventos futuros**: `event_on` se limita a `[occurred_on, hoy]`. Un turno futuro queda fuera (P2).
3. **Borrado en cascada**: borrar un reclamo borra su historial y evidencia. La confirmación por palabra ya advierte la acción.
4. **Límites**: 25 MB por archivo y 20 adjuntos por evento. El video se acepta en MP4/MOV/WebM sin transcodificar.
5. **Formato abierto**: no hay categorías ni íconos por tipo; el título libre describe el hecho.
6. **Sin reordenamiento manual**: el desempate del mismo día es por `id` (creación más reciente primero).
7. **Número de reclamo**: ya era opcional en el modelo; esta spec solo agrega el hint y las pruebas, sin migración.
8. **Evidencia MCP**: limitada a 512 KiB decodificados; el video se sube desde la UI.

### 10.2 Referencias

- Reglas: `docs/rules/00-index.md`, `10-architecture.md`, `20-ui.md`, `30-ux.md`, `40-data.md`, `50-security.md`, `60-testing.md`, `70-delivery.md`.
- Specs relacionadas: `SPEC-187` (reclamos y reparaciones), `SPEC-188` (estados `in_progress`/`cancelled`/`approved`), `SPEC-167` (rebuild de tablas y scope), `SPEC-165` (upload links de evidencia).
- Código de referencia: `internal/modules/home/workrequest/{service.go,storage.go,handlers.go,model.go}` (evidencia con firma real, `sha256` y archivos), `internal/services/auto_attachment.go` (límites y limpieza), `frontend/src/components/BillHistoryModal.tsx` (patrón visual de timeline).
- Documentación MCP: `docs/mcp/tools/impact.json`, `contracts.json`, `crud-coverage.json`, `docs/mcp/tools/autos.md`.

---

## 11. Historial de Cambios

| Fecha | Autor | Descripción |
|-------|-------|-------------|
| 2026-12-11 | opencode | Creación inicial de la especificación (SPEC-189), investigada con subagentes de código, impacto MCP y UI. |
| 2026-12-11 | opencode | Implementación de eventos, evidencia, timeline, modal, visor, i18n y MCP (commits `bd1e41cf`, `c5d7ef4d`). |
| 2026-12-11 | DevOps | QA PASS (AGE-128) y Security APROBADO (AGE-130); spec preparada para release. |
| 2026-12-11 | DevOps | Release `v0.5.44` + `mcp-v0.6.18`; merge `c9d9468b`, bump `cbd7e77a`; issue #192 cerrado. |
