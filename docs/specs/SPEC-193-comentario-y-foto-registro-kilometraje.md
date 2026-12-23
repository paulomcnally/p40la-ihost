---
title: "Comentario y foto opcionales en el registro de kilometraje"
id: "SPEC-193"
status: "released"
author: "Arquitecto de Specs (opencode)"
created: "2026-12-23"
updated: "2026-12-23"
release: "v0.5.47 / mcp-v0.6.21 — 2026-12-23 — commit d2e1dbab"
github_issue: 197
---

# Comentario y foto opcionales en el registro de kilometraje

**ID**: SPEC-193  
**Estado**: released  
**Release**: app `v0.5.47` (workflow `51374521836`) y MCP `mcp-v0.6.21` (workflow `51374530433`) — 2026-12-23 — commit `d2e1dbab`
**Autor**: Arquitecto de Specs (opencode)  
**Creado**: 2026-12-23  
**Actualizado**: 2026-12-23

---

## 1. Resumen Ejecutivo

El registro de kilometraje (`auto_mileage_logs`, SPEC-192) hoy solo guarda kilometraje, fecha/hora y nivel de combustible. No permite anotar contexto (por ejemplo un viaje, un cambio de aceite o una observación) ni adjuntar una foto opcional del tablero/comprobante.

Esta spec agrega:

1. Un campo **opcional de comentario** (`note`) de texto libre, editable al crear y al editar. Los registros existentes sin comentario (`NULL`) deben poder editarse sin migración manual y recibir un comentario. El comentario se puede corregir, agregar o limpiar.
2. Una **foto opcional por registro** que se sube, muestra, reemplaza y elimina desde la **UI** (reutilizando el servicio de fotos de entidades y el componente `PhotoField`). El **MCP no gestiona la imagen**: solo expone el comentario opcional en `auto_mileage_logs_create`, `auto_mileage_logs_update` y `auto_mileage_logs_list`.

Impacto en el iHost: una migración aditiva (`0080`) que agrega dos columnas nullable a `auto_mileage_logs`; las fotos se guardan como JPEG en el volumen de datos (`photos/auto_mileage_logs/{log_id}.jpg`), nunca en SQLite. Sin dependencias nuevas, sin Node en runtime y con límite de 8 MB por foto ya existente.

> **Las reglas no se copian en la spec.** Se citan por ID desde `docs/rules/` y se declaran en la sección 2.

---

## 2. Cumplimiento de reglas

| Regla | Cómo la cumple la spec | Criterio |
|---|---|---|
| `ARCH-STACK` | Go + SQLite (`database/sql`) + React/Tailwind; sin dependencias nuevas ni Node en runtime | `CA-NF-001` |
| `ARCH-FOLDERS` | Modelo en `internal/models/`, storage en `internal/storage/`, lógica en `internal/services/`, HTTP en `internal/api/`, tools en `internal/mcp/tools/autos/` | `CA-ARCH-LAYERS` |
| `ARCH-LAYERS` | `handlers → service → storage → model`; SQL solo en storage; handlers solo parsean y traducen errores | `CA-ARCH-LAYERS` |
| `ARCH-MODULES` | `N/A`: no se crea un módulo nuevo; el cambio vive en las carpetas legacy de autos | `N/A` |
| `ARCH-MCP-TOOLS-MAP` | Las tools existentes `auto_mileage_logs_*` se mantienen en `docs/mcp/tools/impact.json` y `contracts.json`; no se agregan tools nuevas | `CA-MCP-IMPACT` |
| `ARCH-GO` | `gofmt`, nombres en inglés en código, errores explícitos, `log/slog` | `CA-ARCH-LAYERS` |
| `ARCH-IHOST` | Migración aditiva liviana (dos columnas nullable); foto en disco con límite 8 MB y JPEG quality 88; sin dependencias nuevas | `CA-NF-001` |
| `ARCH-CONFIG` | `AGENTS.md` y `docs/rules/` sin cambios | `N/A` |
| `UI-SELECT` | `N/A`: no se agregan desplegables | `N/A` |
| `UI-SELECT-ADD` | `N/A`: no hay selector con opción de agregar entidad | `N/A` |
| `UI-NUMBER-INPUT` | `mileage` sigue usando `NumberInput`; el comentario es `<textarea>`/`<input type="text">`, no numérico | `CA-UI-NUMBER-INPUT` |
| `UI-PHONE-INPUT` | `N/A`: no hay teléfonos | `N/A` |
| `UI-INPUT-TOKENS` | `note` y la zona de foto usan `bg-card`, `bg-bg`, `text-text`, `text-text-secondary`, `border-border`; sin colores hardcodeados | `CA-UI-TOKENS` |
| `UI-DARKMODE` | Modal, card (con comentario y miniatura de foto) verificados en darkmode antes de `pending_release` | `CA-UI-DARKMODE` |
| `UI-TOGGLE` | `N/A`: no hay booleanos de entidad nuevos | `N/A` |
| `UI-LIST-PATTERN` | La pestaña sigue listando cards (`AutoMileageLogCard`) con menú de 3 puntos; sin formularios inline | `CA-UI-LIST` |
| `UI-CREATE-MENU` | El alta sigue en el `CardMenu` de 3 puntos de la pestaña; no hay botón «Crear»/«+» directo | `CA-UI-CREATE-MENU` |
| `UI-EDIT-LABEL` | El menú del registro usa `app.edit` («Editar») y `app.delete` | `CA-UI-EDIT-LABEL` |
| `UI-TABS` | No se agregan tabs nuevas; la pestaña Kilometraje existente ya usa `Tabs` | `N/A` |
| `UI-I18N` | Claves nuevas (`autos.mileage.note`, `note_placeholder`, `photo`, `note_saved`, etc.) en `frontend/public/i18n/{es,en}.json` con paridad y como strings planos; nunca se edita `public/i18n/` | `CA-UI-I18N` |
| `UI-STYLE` | Se reutilizan `rounded-ios`, `shadow-ios`, `bg-card` y `PhotoField`/`PhotoCropModal` existentes | `CA-UI-TOKENS` |
| `UI-GUARDRAIL` | `npm run check:ui`, `check:i18n` y `check:numbers` verdes; sin `<select>` ni `type="number"` nuevos | `CA-TEST-LOCAL` |
| `UX-BACK` | `N/A`: no se agregan rutas ni páginas de detalle | `N/A` |
| `UX-MODAL` | `MileageLogModal` mantiene `z-[60]`, overlay bloqueante sin `onClick`, cierre visible (X y Cancelar) en todos los estados; el picker de recorte conserva su capa | `CA-UX-MODAL` |
| `UX-MODAL-CONFIRM` | El borrado sigue usando `DeleteModal` con confirmación por palabra/Enter | `CA-UX-MODAL-CONFIRM` |
| `UX-DETAIL-ACTIONS` | Editar/Eliminar siguen en el `CardMenu` de cada card | `CA-UX-DETAIL-ACTIONS` |
| `UX-DETAIL-READONLY` | La pestaña muestra el comentario y la miniatura en solo lectura; editar abre el modal | `CA-UX-DETAIL-READONLY` |
| `UX-PREREQ` | El auto y el registro deben existir: endpoints de foto validan auto/log y devuelven 404 `not_found` si faltan; el log debe pertenecer al auto | `CA-UX-PREREQ` |
| `UX-EMPTY` | Sin registros se mantiene el estado vacío actual; si no hay foto no se muestra placeholder roto en la card | `CA-UI-LIST` |
| `UX-LOADING` | Guardar/Subir/Eliminar foto deshabilitan sus controles mientras la acción está en curso | `CA-UI-LOADING` |
| `UX-FEEDBACK` | Éxito y error por toast; errores de validación del comentario junto al campo; errores de foto claros (tipo/tamaño) | `CA-UX-FEEDBACK` |
| `UX-FORMS` | Formulario con acción primaria (Guardar) y secundaria (Cancelar); el comentario es opcional y no bloquea el guardado | `CA-UX-FORMS` |
| `DATA-SQLITE` | `database/sql` sobre SQLite; sin ORM; `note` y `photo_updated_at` en `auto_mileage_logs` | `CA-DATA-MIGRATION` |
| `DATA-MIGRATIONS` | `0080_auto_mileage_log_note.up.sql` / `.down.sql`; la baja revierte ambas columnas | `CA-DATA-MIGRATION` |
| `DATA-NO-DROP` | No se toca `data/app.db` ni producción; los registros existentes conservan sus datos y quedan con `note = NULL` | `CA-DATA-COMPAT` |
| `DATA-PRODCOPY` | La validación con datos reales se hace sobre copia de producción en `/tmp`, solo lectura, eliminada al terminar | `CA-DATA-PRODCOPY` |
| `DATA-PROD-WRITE` | `N/A`: esta spec no ejecuta escrituras sobre la DB de producción | `N/A` |
| `DATA-PROTECTED-SCHEMA` | `N/A`: no se modifica `debts`/`debt_bills` | `N/A` |
| `DATA-SSH` | `N/A`: esta spec no requiere acceso SSH al iHost | `N/A` |
| `SEC-NO-PII` | Sin datos reales; comentarios de ejemplo sintéticos (`demo`, textos genéricos); sin fotos reales en tests/fixtures | `CA-SEC-NO-PII` |
| `SEC-SYNTHETIC` | Tests y ejemplos usan `auto_id: 1`, `mileage: 15200`, `note: "Demo: cambio de aceite"`, `recorded_at: "2026-12-20T09:30"` | `CA-SEC-SYNTHETIC` |
| `SEC-PRODCOPY` | Copias de DB solo en `/tmp` y borradas al terminar | `CA-DATA-PRODCOPY` |
| `SEC-COMMIT` | `git diff --cached` revisado; sin DBs, fotos, PDFs, tokens ni PII | `CA-SEC-COMMIT` |
| `SEC-HOOKS` | Hooks instalados (`./scripts/install-hooks.sh`), sin `--no-verify` | `CA-DELIV-HOOKS` |
| `SEC-INCIDENT` | `N/A` si no ocurre incidente; protocolo de rotación/purga aplicable si ocurre | `N/A` |
| `SEC-LOGS` | Logs y capturas de la spec sin datos reales | `CA-SEC-SYNTHETIC` |
| `TEST-LOCAL` | `go build ./...`, `go test ./...`, `npm run check:ui`, `check:i18n`, `check:numbers` y build de frontend pasan | `CA-TEST-LOCAL` |
| `TEST-MCP-CONTRACT` | Golden `docs/mcp/tools/contracts.json` actualizado intencionalmente para `auto_mileage_logs_create/update/list`; `go test ./internal/mcp/...` y `TestMCPBackendContract` verdes | `CA-TEST-MCP-CONTRACT` |
| `TEST-SERVER` | `./scripts/check-server.sh` verde antes de avisar al usuario | `CA-TEST-SERVER` |
| `TEST-KILLALL` | Si hace falta detener el server se usa `killall`, nunca `pkill` | `CA-TEST-SERVER` |
| `TEST-TESTUSER` | Pruebas manuales autenticadas con `./scripts/create-test-user.sh` | `CA-TEST-SERVER` |
| `TEST-USER-FLOW` | Se pregunta 🤖 antes de correr el server y antes de cerrar la spec; no se marca completo sin confirmación | `CA-TEST-USER-FLOW` |
| `TEST-ROBOT` | Preguntas de flujo precedidas por 🤖 | `CA-TEST-USER-FLOW` |
| `TEST-CHECKLIST` | Checklist de `60-testing.md` completa antes de `pending_release` | `CA-TEST-CHECKLIST` |
| `DELIV-WORKTREE` | La spec se crea e implementa en el worktree `../p40la-ihost-spec-193` (rama `feature/SPEC-193`) | `CA-DELIV-WORKTREE` |
| `DELIV-PARALLEL` | No se tocan ramas/worktrees de otras specs | `CA-DELIV-WORKTREE` |
| `DELIV-CONFIRM` | Merge/push/deploy requieren confirmación explícita del usuario; sin `--force` | `CA-DELIV-CONFIRM` |
| `DELIV-COMMIT` | Commits con formato `SPEC-193: descripción corta` | `CA-DELIV-COMMIT` |
| `DELIV-RELEASE` | Release completo solo con confirmación (merge, docs, tracker, label, cierre de issue, limpieza) | `CA-DELIV-CONFIRM` |
| `DELIV-CHECKRELEASE` | `/spec-check-release` ejecutado tras el release | `CA-DELIV-CONFIRM` |
| `DELIV-HOOKS` | Hooks instalados en el worktree y activos | `CA-DELIV-HOOKS` |
| `DELIV-MCP-DOCS` | Mismo commit incluye `docs/mcp/tools/autos.md`, `impact.json`, `contracts.json`, `crud-coverage.json` por tocar superficie MCP | `CA-MCP-DOCS` |
| `DELIV-MCP-DOCS-SUBAGENT` | Actualización de `docs/mcp/` delegada a subagente en paralelo con la implementación; agente principal integra | `CA-MCP-DOCS` |
| `DELIV-MCP-IMPACT` | Sección 6 completa, tools afectadas declaradas y `./scripts/check-mcp-impact.sh --staged --gate` verde | `CA-MCP-IMPACT` |
| `DELIV-MCP-CRUD` | `auto_mileage_logs` mantiene create/read/list/update/delete y declara la migración `0080` en `crud-coverage.json`; sección 6 con `### Cobertura CRUD` | `CA-MCP-CRUD` |
| `DELIV-MCP-IMPACT-SUBAGENT` | Sección 6 registra `Validación subagente:` con agente, sesión y veredicto | `CA-MCP-IMPACT` |
| `DELIV-DOCKER` | `N/A`: esta spec no construye ni publica imágenes Docker; el release usa el workflow multi-arch existente | `N/A` |
| `DELIV-LABELS` | Transiciones con labels `spec/draft` → `spec/pending-execution` → `spec/in-progress` → `spec/pending-release` → `spec/released` | `CA-DELIV-CONFIRM` |
| `DELIV-DEPLOY` | `N/A`: el deploy a producción lo aprueba el usuario fuera de esta spec | `N/A` |
| `DELIV-ESCALATION` | `N/A`: se aplica solo si la spec queda bloqueada más de 3 días | `N/A` |

---

## 3. Requerimientos

### 3.1 Requerimientos Funcionales (P0 - Obligatorios)

1. **REQ-001**: `auto_mileage_logs` debe tener un campo opcional `note` (texto libre, nullable, recortado de espacios; máximo 1000 caracteres). Vacío o solo espacios se persiste como `NULL`.
2. **REQ-002**: La UI debe mostrar un **input de texto** para el comentario en `MileageLogModal`, tanto al crear como al editar (reutilizando el mismo modal).
3. **REQ-003**: El comentario debe poder editarse después de creado: agregar, corregir y **limpiar** (enviar `note: ""` o `null` deja `NULL`).
4. **REQ-004**: Un registro existente con `note = NULL` (creado antes de la migración o sin comentario) debe poder editarse normalmente y recibir un comentario sin pasos manuales.
5. **REQ-005**: La API HTTP (`POST`/`PUT /api/autos/{id}/mileage-logs`, `GET /api/autos/{id}/mileage-logs`) incluye `note` (nullable) en request/response; `PUT` conserva el merge parcial (`note` omitido conserva el actual).
6. **REQ-006**: El MCP expone `note` opcional en `auto_mileage_logs_create` (se pregunta/permite comentario al crear), en `auto_mileage_logs_update` (editar/limpiar con `""`) y en los items de `auto_mileage_logs_list`. El MCP **no** expone fotos ni endpoints de imagen.
7. **REQ-007**: La UI debe permitir **subir opcionalmente una foto** para un registro de kilometraje desde `MileageLogModal` usando `PhotoField`/`PhotoCropModal` (recorte del cliente, JPEG) y mostrarla en `AutoMileageLogCard` (miniatura y ampliación en solo lectura). La foto es opcional: el registro se guarda sin foto si el usuario no elige una.
8. **REQ-008**: La UI debe permitir reemplazar y eliminar la foto de un registro existente. Al eliminar el registro se elimina también su foto del disco; al eliminar el auto se limpian las fotos de sus registros de kilometraje.
9. **REQ-009**: Endpoints de foto:
   - `POST /api/autos/{id}/mileage-logs/{log_id}/photo` (multipart `file`, máx. 8 MB, PNG/JPG/WebP re-codificado a JPEG).
   - `GET /api/autos/{id}/mileage-logs/{log_id}/photo` (sirve `image/jpeg`, 404 si no hay foto).
   - `DELETE /api/autos/{id}/mileage-logs/{log_id}/photo` (borra archivo y limpia `photo_updated_at`).
   Todos validan que el auto y el registro existan y que el registro pertenezca al auto (`404 not_found` si no).
10. **REQ-010**: El comentario y la foto son independientes: guardar el registro no debe fallar si la subida de la foto falla después; se muestra error y la foto puede reintentarse editando el registro (el registro ya guardado permanece).

### 3.2 Requerimientos Funcionales (P1 - Importantes)

1. **REQ-011**: `photo_updated_at` en `auto_mileage_logs` (nullable) permite versionar la URL de la foto en la UI (`?v=...`) y saber si existe foto sin leer el disco.
2. **REQ-012**: Documentación MCP (`docs/mcp/tools/autos.md`) describe `note` en las cuatro tools y aclara explícitamente que la foto es solo UI.
3. **REQ-013**: Tests de migración (`0080` up/down sobre DB temporal), storage, service (incluido registro legado con `note = NULL`), handlers HTTP, foto, tools MCP y contrato backend↔MCP.

### 3.3 Requerimientos Funcionales (P2 - Deseables)

1. **REQ-014**: Mostrar la fecha del comentario o truncado visual con `line-clamp` en la card si el texto es largo.

### 3.4 Requerimientos No Funcionales

- **Rendimiento**: listar registros de kilometraje no consulta el disco; la foto se sirve solo al pedir la URL. Consumo de RAM acotado por el límite de 8 MB y la re-codificación JPEG ya existente.
- **Seguridad**: todos los endpoints de foto y CRUD detrás de `authMiddleware`; validación de tipo/dimensiones/tamaño reutilizando `EntityPhotoService`; sin PII en ejemplos ni tests.
- **Almacenamiento**: dos columnas nullable y un archivo JPEG opcional por registro en el volumen de datos (`DATA_DIR/photos/auto_mileage_logs/`).
- **Disponibilidad**: `/health` sin cambios.
- **iHost**: sin dependencias nuevas, sin Node en runtime; migración aditiva reversible.

---

## 4. Investigación y Decisiones Técnicas

### 4.1 Contexto investigado

- SPEC-192 introdujo `auto_mileage_logs`, su CRUD HTTP, tools MCP y la UI de la pestaña Kilometraje (`MileageLogModal`, `AutoMileageLogCard`, `AutoShowPage`).
- El proyecto ya tiene un servicio de fotos de entidad (`internal/services/photo.go`) con `EntityPhotoKind` (`autos`, `homes`), límite de 8 MB, validación de imagen y re-codificación JPEG; el frontend ya tiene `PhotoField` + `PhotoCropModal`.
- El MCP no accede a SQLite: llama a la API HTTP y su contrato está congelado en `docs/mcp/tools/contracts.json`.

### 4.2 Opciones evaluadas

| Opción | Pros | Contras | Decisión |
|---|---|---|---|
| Guardar foto como BLOB en SQLite | Un solo archivo | Infla la DB, rompe la regla de binarios fuera de SQLite, riesgo en iHost | ❌ Rechazada |
| Guardar foto en `photos/auto_mileage_logs/{log_id}.jpg` con `EntityPhotoService` | Reutiliza validación/recorte/JPEG existentes, liviano, sin dependencias | Requiere limpiar archivo al borrar registro/auto | ✅ Seleccionada |
| MCP sube fotos | Paridad total | El usuario pidió explícitamente que la foto sea solo UI; agrega tools y contrato innecesario | ❌ Rechazada |
| `note` como `TEXT NOT NULL DEFAULT ''` | Sin nulls | Cambia semántica de registros existentes; más difícil distinguir ausencia | ❌ Rechazada |
| `note` nullable + limpiar con `""` en PUT/PATCH parcial | Registros legados quedan `NULL` sin backfill; `""` limpia sin ambigüedad en JSON/MCP | Requiere documentar que `""` limpia | ✅ Seleccionada |

### 4.3 Decisiones arquitectónicas (ADRs)

**ADR-001**: `note` nullable con limpieza mediante cadena vacía.
- **Contexto**: el `Update` es merge parcial con punteros; `null` y campo omitido colapsan en Go con `*string`.
- **Decisión**: `note` es `*string` en modelos y respuestas; en `Update`, `nil` (omitido) conserva el valor actual y `""` (recortado) guarda `NULL`. En el alta, ausente o `""` guarda `NULL`.
- **Consecuencias**: compatibilidad con registros legados (`NULL`) y con el contrato MCP (`note` string opcional); se documenta en `docs/mcp/tools/autos.md`.

**ADR-002**: Foto gestionada por HTTP y UI, fuera del MCP.
- **Contexto**: el requisito limita la imagen a la UI y el MCP ya tiene una superficie amplia y congelada.
- **Decisión**: agregar `EntityPhotoMileageLog` en `EntityPhotoService` y endpoints `/api/autos/{id}/mileage-logs/{log_id}/photo`; las tools MCP no reciben ni devuelven foto.
- **Consecuencias**: menos cambios de contrato MCP; la UI necesita subir la foto en un segundo paso tras crear el registro.

**ADR-003**: `photo_updated_at` en `auto_mileage_logs`.
- **Contexto**: el patrón de `autos`/`homes` usa `photo_updated_at` para invalidar caché de la URL.
- **Decisión**: agregar columna nullable `photo_updated_at`, actualizada en `Save`/`Delete` de la foto del registro.
- **Consecuencias**: permite mostrar la miniatura solo si hay foto y cachear con `?v=`; no afecta el contrato MCP.

---

## 5. Diseño Técnico

### 5.1 Diagrama de arquitectura

```
[UI MileageLogModal/AutoMileageLogCard] --(HTTP JSON)--> [auto_mileage_log_handlers] --> [AutoMileageLogService] --> [AutoMileageLogStorage] --> SQLite (auto_mileage_logs)
                 |                                                |                             |
                 +--(multipart /photo)--> [photo_handlers] -----+--> [EntityPhotoService] --> DATA_DIR/photos/auto_mileage_logs/{log_id}.jpg
[MCP auto_mileage_logs_*] --(HTTP JSON, sin foto)--> [internal/mcp/api/autos.go] --> API HTTP
```

### 5.2 Componentes

#### 5.2.1 Modelo (`internal/models/auto_mileage_log.go`)
- **Responsabilidad**: structs `AutoMileageLog`, `AutoMileageLogInput`, `AutoMileageLogUpdateInput`.
- **Interfaz**: `Note *string` `json:"note"`, `PhotoUpdatedAt *string` `json:"photo_updated_at,omitempty"` en `AutoMileageLog`; `Note *string` en inputs (`Update`: `nil` conserva, `""` limpia).
- **Ubicación**: `internal/models/auto_mileage_log.go`.

#### 5.2.2 Storage (`internal/storage/auto_mileage_log.go`)
- **Responsabilidad**: SQL de selección/inserción/actualización incluye `note` y `photo_updated_at`; nuevo método `SetPhotoUpdatedAt(ctx, autoID, logID, updatedAt)` o equivalente para registrar/limpiar la marca.
- **Interfaz**: `Create`/`Update` persisten `note`; `GetByID`/`ListByAuto`/`scanAutoMileageLog` leen ambas columnas.
- **Ubicación**: `internal/storage/auto_mileage_log.go`.

#### 5.2.3 Service (`internal/services/auto_mileage_log.go`, `internal/services/photo.go`)
- **Responsabilidad**: normalizar `note` (trim, vacío → `nil`, validar máximo 1000 runas), merge parcial, validar pertenencia auto/log, guardar/borrar foto y actualizar `photo_updated_at`.
- **Interfaz**: `Create`/`Update` con `Note`; `SavePhoto(ctx, autoID, logID, reader)`; `PhotoPath(ctx, autoID, logID)`; `DeletePhoto(ctx, autoID, logID)`; `Delete` borra foto asociada; helper para limpiar fotos al borrar auto.
- **EntityPhotoService**: agregar `EntityPhotoMileageLog EntityPhotoKind = "auto_mileage_logs"` a `validEntityPhotoKind`.
- **Ubicación**: `internal/services/auto_mileage_log.go`, `internal/services/photo.go`, `internal/services/auto.go` (limpieza al borrar auto).

#### 5.2.4 Handlers HTTP (`internal/api/auto_mileage_log_handlers.go`, `internal/api/photo_handlers.go`, `internal/api/routes.go`, `internal/api/handlers.go`)
- **Responsabilidad**: parsear `note` en create/update; exponer `POST/GET/DELETE /api/autos/{id}/mileage-logs/{log_id}/photo` con `authMiddleware`; reutilizar `readEntityPhotoUpload` y `serveEntityPhoto`.
- **Ubicación**: `internal/api/auto_mileage_log_handlers.go` (o `photo_handlers.go` con dependencias de `AutoMileageLogService`), `internal/api/routes.go`, `internal/api/handlers.go`.

#### 5.2.5 MCP (`internal/mcp/api/autos.go`, `internal/mcp/tools/autos/mileage.go`)
- **Responsabilidad**: `api.AutoMileageLog` y `AutoMileageLogRequest` incluyen `Note *string`; `MileageLogCreateInput` agrega `Note *string` opcional con `jsonschema` descriptivo; `MileageLogUpdateInput` agrega `Note *string` (vacío limpia); `mileageLogsUpdate` acepta `note` como único campo enviado; `mileageLogsList` devuelve `note` en items (sin campos de foto).
- **Ubicación**: `internal/mcp/api/autos.go`, `internal/mcp/tools/autos/mileage.go`.

#### 5.2.6 Frontend (`MileageLogModal.tsx`, `AutoMileageLogCard.tsx`, `api/index.ts`, `types/index.ts`, i18n)
- **Responsabilidad**: `<textarea>`/`<input type="text">` con tokens para `note`; `PhotoField` opcional dentro del modal; al guardar: primero crear/actualizar registro, luego `uploadPhoto` si hay archivo nuevo (o `deletePhoto` si se quitó); errores de foto por toast sin perder el registro guardado. Card muestra `note` (si existe) y miniatura con `photoUrl(autoId, logId, photo_updated_at)`.
- **API client**: `uploadMileageLogPhoto`, `deleteMileageLogPhoto`, `mileageLogPhotoUrl`.
- **i18n**: claves en `frontend/public/i18n/es.json` y `en.json`.

### 5.3 Modelo de datos

```
Entidad: auto_mileage_logs (ALTER en 0080)
- note: TEXT NULL (comentario opcional, máximo 1000 caracteres en servicio)
- photo_updated_at: DATETIME NULL (marca de versión de la foto; NULL si no hay foto)
- Archivo: DATA_DIR/photos/auto_mileage_logs/{log_id}.jpg (opcional, fuera de SQLite)
```

### 5.4 APIs / Contratos

#### Endpoint: `POST /api/autos/{id}/mileage-logs`
**Request**:
```json
{
  "mileage": 15200,
  "recorded_at": "2026-12-20T09:30",
  "fuel_level": 4.5,
  "note": "Demo: cambio de aceite"
}
```
**Response 201**: `AutoMileageLog` con `note` y `photo_updated_at: null`.

#### Endpoint: `PUT /api/autos/{id}/mileage-logs/{log_id}`
**Request** (merge parcial; `note` omitido conserva, `note: ""` limpia):
```json
{ "note": "Demo: comentario corregido" }
```
**Response 200**: `AutoMileageLog` actualizado.

#### Endpoint: `GET /api/autos/{id}/mileage-logs`
**Response 200**: lista de `AutoMileageLog` con `note` y `photo_updated_at`.

#### Endpoint: `POST /api/autos/{id}/mileage-logs/{log_id}/photo`
**Request**: `multipart/form-data` campo `file` (JPEG/PNG/WebP, máx. 8 MB, dimensiones máx. 2400 px).
**Response 200**: `AutoMileageLog` con `photo_updated_at` actualizado.
**Errores**: `400 invalid_file` / `invalid_photo`, `404 not_found`, `413 photo_too_large` / `request_too_large`.

#### Endpoint: `GET /api/autos/{id}/mileage-logs/{log_id}/photo`
**Response 200**: `image/jpeg`; `404 not_found` si no hay foto o el log no pertenece al auto.

#### Endpoint: `DELETE /api/autos/{id}/mileage-logs/{log_id}/photo`
**Response 200**: `AutoMileageLog` con `photo_updated_at: null`. Borra archivo si existía (idempotente si no había foto, devolviendo 200 o 404 según se defina en implementación; preferir 200 con `photo_updated_at: null`).

#### MCP: `auto_mileage_logs_create`
Agrega `note` (string, opcional) al input y al `planned`/`mileage_log` de salida.

#### MCP: `auto_mileage_logs_update`
Agrega `note` (string, opcional) al input; `""` limpia; al menos uno de `mileage`, `recorded_at`, `fuel_level` o `note` debe enviarse.

#### MCP: `auto_mileage_logs_list`
Cada item incluye `note` (string o `null`).

### 5.5 Dependencias

- **Internas**: `AutoMileageLogService`, `AutoMileageLogStorage`, `EntityPhotoService`, `PhotoHandlers`, `AutoService` (limpieza de fotos), tools MCP de autos, componentes frontend existentes `PhotoField`/`PhotoCropModal`.
- **Externas**: ninguna nueva.

---

## 6. Impacto en tools MCP

> Obligatorio (`DELIV-MCP-IMPACT`). Análisis con `./scripts/check-mcp-impact.sh --check-map` y `--files` sobre los archivos previstos, y validación delegada a un subagente (`DELIV-MCP-IMPACT-SUBAGENT`).

### 6.1 Veredicto

**Sí hay impacto MCP acotado a las tools de kilometraje.** Se agrega `note` (comentario opcional) a `auto_mileage_logs_create` (entrada/salida), `auto_mileage_logs_update` (entrada/salida, `""` limpia) y `auto_mileage_logs_list` (salida). `auto_mileage_logs_delete` no cambia su contrato pero comparte archivos modificados y borra la foto asociada; `autos_delete` limpia las fotos de sus registros de kilometraje (sin cambio de contrato). La subida/descarga/eliminación de fotos es solo HTTP + UI: **no** agrega tools, entradas ni endpoints MCP, y el catálogo sigue en **135 tools** (56 lectura / 79 escritura).

La migración `0080` solo altera `auto_mileage_logs` y el cambio toca `internal/models/`, `internal/api/routes.go`, `internal/api/handlers.go`, `internal/mcp/api/autos.go` y `migrations/`, rutas declaradas en `shared.affects_all`; por eso el analizador marca las 135 tools del manifiesto. Funcionalmente solo cambian las tools de kilometraje (y `autos_delete` por limpieza de archivos); el resto no cambia.

### 6.2 Tools con impacto funcional

| Tool | ¿Afectada? | Motivo / ruta de dependencia | Contrato |
|---|---|---|---|
| `auto_mileage_logs_create` | **Sí — cambia** | Input suma `note` opcional; salida lo devuelve. Ruta: `internal/mcp/tools/autos/mileage.go` → cliente `internal/mcp/api/autos.go` → `POST /api/autos/{id}/mileage-logs` → `internal/api/auto_mileage_log_handlers.go` → `internal/services/auto_mileage_log.go` → `internal/storage/auto_mileage_log.go` → tabla `auto_mileage_logs` | **Cambia**: `input_schema` agrega `note` (`["null","string"]`, opcional) y descripción; salida agrega `note` |
| `auto_mileage_logs_update` | **Sí — cambia** | Input suma `note` opcional (merge parcial; `""` limpia); `note` cuenta como campo enviado en “al menos uno”. Misma cadena vía `PUT /api/autos/{id}/mileage-logs/{log_id}` | **Cambia**: `input_schema` agrega `note` (`["null","string"]`, opcional) y descripción/validación |
| `auto_mileage_logs_list` | **Sí — cambia la salida** | Cada item devuelve `note`. Ruta: tool → cliente → `GET /api/autos/{id}/mileage-logs` → handler → `Service.List` → `Storage.ListByAuto` → `auto_mileage_logs` | **Cambia**: descripción y salida (el golden no incluye `output_schema`) |
| `auto_mileage_logs_delete` | Sí — sin cambio de contrato | Comparte `mileage.go`, handler, servicio y storage; al borrar elimina también la foto del registro | Sin cambios en schema; descripción puede mencionar la limpieza |
| `autos_delete` | Sí — comportamiento | Si se toca `internal/services/auto.go` para limpiar fotos de los registros de kilometraje al borrar el auto; no cambia el contrato de la tool | Sin cambios |
| `autos_create`, `autos_update`, `autos_list` y resto de tools de autos | No funcional | Marcadas por dependencias compartidas (`internal/models/`, `internal/mcp/api/autos.go`, `migrations/`, y `internal/mcp/tools/autos/` para `auto_*`); cambios aditivos sin efecto en sus contratos | Sin cambios |
| Resto del catálogo | No | Solo aparece por `shared.affects_all` (`internal/models/`, `internal/api/routes.go`, `internal/api/handlers.go`, `internal/mcp/api/`, `migrations/`) | Sin cambios |

### 6.3 Tools nombradas por el gate (todas las del manifiesto)

`alerts_list`, `auto_claim_event_attachment_add`, `auto_claim_event_attachment_delete`, `auto_claim_event_attachment_list`, `auto_claim_events_create`, `auto_claim_events_delete`, `auto_claim_events_get`, `auto_claim_events_list`, `auto_claim_events_update`, `auto_claims_create`, `auto_claims_delete`, `auto_claims_get`, `auto_claims_list`, `auto_claims_update`, `auto_fuel_logs_create`, `auto_fuel_logs_delete`, `auto_fuel_logs_list`, `auto_fuel_logs_update`, `auto_inspections_delete`, `auto_inspections_ignore`, `auto_inspections_list`, `auto_inspections_update`, `auto_maintenances_delete`, `auto_maintenances_get`, `auto_maintenances_list`, `auto_maintenances_update`, `auto_mileage_logs_create`, `auto_mileage_logs_delete`, `auto_mileage_logs_list`, `auto_mileage_logs_update`, `auto_rentals_create`, `auto_rentals_delete`, `auto_rentals_list`, `auto_rentals_update`, `automation_accounts_list`, `automation_runs_list`, `autos_create`, `autos_delete`, `autos_finance_summary`, `autos_inspection_alerts`, `autos_inspection_register`, `autos_insurance_register`, `autos_list`, `autos_maintenance_register`, `autos_update`, `bank_accounts_create`, `bank_accounts_search`, `bank_accounts_update`, `banks_create`, `bills_by_month`, `bills_generate`, `bills_list`, `bills_pay`, `bills_projection`, `bills_summary`, `budget_accounts_list`, `budget_categories_list`, `budget_month_view`, `budget_transactions_create`, `budget_transactions_delete`, `budget_transactions_get`, `budget_transactions_list`, `budget_transactions_update`, `credit_card_statements_get`, `credit_card_statements_list`, `credit_cards_create`, `credit_cards_search`, `credit_cards_update`, `debt_bills_list`, `debt_bills_pay`, `debt_bills_payment_date_update`, `debt_bills_payment_reference_update`, `entities_search`, `home_device_create`, `home_device_delete`, `home_device_get`, `home_device_list`, `home_device_status`, `home_device_type_create`, `home_device_type_list`, `home_device_update`, `home_maintenance_create`, `home_maintenance_get`, `home_maintenance_item_delete`, `home_maintenance_item_move`, `home_maintenance_item_update`, `home_maintenance_labor_register`, `home_maintenance_list`, `home_maintenance_supplies_register`, `home_maintenance_update`, `home_work_request_attachment_add`, `home_work_request_attachment_delete`, `home_work_request_attachment_list`, `home_work_request_attachment_upload_link`, `home_work_request_convert`, `home_work_request_create`, `home_work_request_get`, `home_work_request_list`, `home_work_request_status`, `home_work_request_update`, `homes_create`, `homes_delete`, `homes_get`, `homes_update`, `institutions_create`, `institutions_delete`, `institutions_update`, `pension_catalogs_list`, `pension_finance_summary`, `pension_month_summary`, `pension_records_create`, `pension_records_delete`, `pension_records_get`, `pension_records_list`, `pension_records_pay`, `pension_records_update`, `rental_home_status`, `rental_lease_get`, `rental_leases_list`, `rental_portfolio_summary`, `residential_expenses_create`, `residential_expenses_delete`, `residential_expenses_get`, `residential_expenses_list`, `residential_expenses_update`, `residentials_create`, `residentials_delete`, `residentials_get`, `residentials_list`, `residentials_update`, `services_create`, `services_delete`, `services_get`, `services_update`, `settings_status`

### 6.4 Cobertura CRUD

| Entidad | Create | Read / List | Update | Delete | Migración |
|---|---|---|---|---|---|
| `auto_mileage_logs` | `auto_mileage_logs_create` | `auto_mileage_logs_list` | `auto_mileage_logs_update` | `auto_mileage_logs_delete` | suma `0080_auto_mileage_log_note.up.sql` / `.down.sql` y `"SPEC-193"` a `specs` en `docs/mcp/tools/crud-coverage.json` |
| `autos_homes_photos` (`support`) | — | — | — | — | sin migración propia; suma `"SPEC-193"` a `specs` por el nuevo `EntityPhotoKind` `auto_mileage_logs` |

No se agregan ni modifican operaciones CRUD de otras entidades. `migrations/0080_*` no se declara bajo `autos` porque no altera la tabla `autos`.

### 6.5 Manifiesto, contrato y documentación

- **Manifest** (`docs/mcp/tools/impact.json`): agregar `migrations/0080_auto_mileage_log_note.up.sql` y `.down.sql` a `dependencies` de las cuatro tools `auto_mileage_logs_*`; agregar `internal/db/migrate_080_test.go` (y tests ampliados de MCP/handler/servicio/storage) a `tests` de esas tools. No agregar `photo.go`/`photo_handlers.go` a las tools MCP (no son dependencia de tools).
- **Contrato** (`docs/mcp/tools/contracts.json`): regenerar con `go test ./internal/mcp/tools/all -run TestToolContracts -update-contracts`; el diff debe contener `note` en `auto_mileage_logs_create` y `auto_mileage_logs_update` y las descripciones actualizadas de create/update/list/delete. El catálogo se mantiene en **135 tools** (56 lectura / 79 escritura).
- **Documentación** (`DELIV-MCP-DOCS-SUBAGENT`): actualizar `docs/mcp/tools/autos.md` (campo `note`, reglas de vacío/limpieza, ejemplos, tablas y reglas de las cuatro tools; aclarar que la foto es solo UI/HTTP y que el MCP no la sube ni administra; si se expone `photo_updated_at` en lectura, documentarlo como solo lectura). Contadores de `docs/mcp/README.md`, `docs/mcp/tools/README.md` e `docs/mcp/tools/impact.md` no cambian (135/56/79). Redacción delegada a subagente en la implementación.
- **Tests**: `internal/mcp/tools/autos/mileage_test.go`, `tools_test.go`, `protocol_test.go`, `internal/mcp/tools/all/contract_test.go`, `internal/api/mcp_backend_contract_test.go`, `internal/api/auto_mileage_log_handlers_test.go`, `internal/services/auto_mileage_log_test.go`, `internal/storage/auto_mileage_log_test.go`, `internal/db/migrate_080_test.go`.
- **Comandos ejecutados**: `./scripts/check-mcp-impact.sh --check-map` → manifiesto válido (135 tools); `./scripts/check-mcp-crud-coverage.sh --check-map` → 21 entidades CRUD cubiertas; `./scripts/check-mcp-impact.sh --files <previstos>` → exit 0, marca las 135 tools por `shared.affects_all` (cambios aditivos).

**Validación subagente**: `explore` — sesión `ses_d5c7305c1ffeOMDhKo3MQlDh3S` — veredicto: sí hay impacto MCP acotado a `auto_mileage_logs_create`, `auto_mileage_logs_update` y `auto_mileage_logs_list` (agregan `note` opcional/editable/limpiable; cambian `input_schema` de create/update y salida de list), `auto_mileage_logs_delete` sin cambio de contrato y `autos_delete` sin cambio de contrato salvo limpieza de fotos si se toca `AutoService.Delete`; `note` en update se modela como `*string` con `nil`/omitido conserva y `""` limpia y cuenta para “al menos un campo”; la foto es solo HTTP/UI con `EntityPhotoKind` `auto_mileage_logs` (archivo en `photos/auto_mileage_logs/{log_id}.jpg` + `photo_updated_at`), sin tools ni endpoints MCP y sin agregar `photo.go`/`photo_handlers.go` a dependencias de tools; actualizar `impact.json`, `contracts.json`, `crud-coverage.json` (`auto_mileage_logs` con `0080` y `SPEC-193`; no declarar `0080` bajo `autos`) y `docs/mcp/tools/autos.md`; el resto de las 135 tools solo queda marcado por `shared.affects_all` sin cambio de contrato.
**Manifest**: `docs/mcp/tools/impact.json`
**Contrato**: `docs/mcp/tools/contracts.json`

## 7. Criterios de Aceptación

### 7.1 Funcionales

- [ ] CA-REQ-001: Al crear un registro sin `note`, se guarda `note = NULL` y el registro se crea correctamente.
- [ ] CA-REQ-002: Al crear un registro con `note: "Demo: comentario"`, la API lo devuelve y persiste; el MCP `auto_mileage_logs_create` acepta `note` opcional.
- [ ] CA-REQ-003: Al editar un registro existente con `note = NULL` enviando `note: "Demo: agregado"`, el registro se actualiza y devuelve el comentario.
- [ ] CA-REQ-004: Al editar con `note: ""` (o solo espacios), el comentario se limpia a `NULL`; al omitir `note` en el `PUT`/MCP update, el comentario actual se conserva.
- [ ] CA-REQ-005: La UI muestra un input de texto para el comentario en alta y edición, precargado al editar, y refleja el comentario en la card.
- [ ] CA-REQ-006: La UI permite subir una foto opcional al crear un registro y el registro se guarda aunque no se elija foto; la card muestra la miniatura cuando existe `photo_updated_at`.
- [ ] CA-REQ-007: La UI permite reemplazar y eliminar la foto de un registro existente.
- [ ] CA-REQ-008: `GET /api/autos/{id}/mileage-logs/{log_id}/photo` devuelve `image/jpeg` si hay foto y `404 not_found` si no existe o el log no pertenece al auto.
- [ ] CA-REQ-009: Borrar un registro elimina su foto del disco; borrar el auto elimina las fotos de sus registros de kilometraje.
- [ ] CA-REQ-010: El MCP no expone tools, campos ni endpoints para subir/leer fotos de kilometraje.
- [ ] CA-UI-INPUT-TOKENS: El input de comentario y la zona de foto usan tokens del tema y se verificó legibilidad en darkmode.
- [ ] CA-UI-EDIT-LABEL: Editar sigue rotulado con `app.edit` («Editar»).
- [ ] CA-UI-I18N: Las claves nuevas existen como string en `frontend/public/i18n/es.json` y `en.json`, con paridad.
- [ ] CA-UI-NUMBER-INPUT: `mileage` sigue usando `NumberInput`; no se agregó `<input type="number">`.
- [ ] CA-UI-DARKMODE: Modal y card verificados en darkmode.
- [ ] CA-UX-MODAL: El modal no cierra por click fuera, el overlay bloquea el fondo, hay cierre visible en todos los estados y se respeta la escala de capas.
- [ ] CA-UX-FEEDBACK: Alta/edición/subida/eliminación de foto muestran toast de éxito o error claro; errores de validación junto al campo.
- [ ] CA-UX-LOADING: Los botones se deshabilitan mientras la operación de guardado o foto está en curso.
- [ ] CA-ARCH-LAYERS: Handlers sin lógica de negocio ni SQL; una sola capa de negocio y storage.
- [ ] CA-DATA-MIGRATION: `0080_auto_mileage_log_note.up.sql` y `.down.sql` son reversibles y se prueban sobre DB temporal; los registros existentes quedan con `note = NULL`.
- [ ] CA-DATA-COMPAT: Un registro creado con el esquema anterior (sin `note`) se lee y edita sin errores.
- [ ] CA-DATA-PRODCOPY: Si se valida con datos reales, se usa copia de producción en `/tmp` y se elimina al terminar.
- [ ] CA-MCP-IMPACT: Sección 6 completa con `Validación subagente:` válida y `./scripts/check-mcp-impact.sh --staged --gate` verde.
- [ ] CA-MCP-CRUD: `crud-coverage.json` declara `auto_mileage_logs` con la migración `0080` y `autos_homes_photos` con `SPEC-193`; `./scripts/check-mcp-crud-coverage.sh --staged` verde.
- [ ] CA-MCP-DOCS: `docs/mcp/tools/autos.md`, `contracts.json`, `impact.json` y `crud-coverage.json` actualizados en el mismo commit que la superficie MCP.
- [ ] CA-TEST-MCP-CONTRACT: `go test ./internal/mcp/...` y `go test ./internal/api -run TestMCPBackendContract` verdes; diff del golden revisado.
- [ ] CA-TEST-LOCAL: `go build ./...`, `go test ./...`, `npm run check:ui`, `npm run check:i18n`, `npm run check:numbers` verdes.
- [ ] CA-TEST-SERVER: `./scripts/check-server.sh` verde antes de avisar al usuario.
- [ ] CA-TEST-USER-FLOW: Se preguntó 🤖 antes de correr el server y antes de cerrar la spec; el usuario confirmó.
- [ ] CA-SEC-SYNTHETIC: Ejemplos y pruebas usan datos sintéticos (`Demo: ...`, IDs 1, fechas genéricas).
- [ ] CA-SEC-NO-PII: No hay PII, fotos reales, DBs ni secretos en el diff.
- [ ] CA-SEC-COMMIT: `git diff --cached` revisado antes del commit.
- [ ] CA-DELIV-WORKTREE: Los archivos de la spec se crean en `../p40la-ihost-spec-193`.
- [ ] CA-DELIV-CONFIRM: Merge, push y release solo con confirmación explícita del usuario.
- [ ] CA-DELIV-COMMIT: Mensaje de commit `SPEC-193: ...`.
- [ ] CA-DELIV-HOOKS: Hooks instalados y sin `--no-verify`.
- [ ] CA-TEST-CHECKLIST: Checklist de `60-testing.md` completa antes de `pending_release`.

### 7.2 No funcionales

- [ ] CA-NF-001: Sin dependencias nuevas; migración aditiva reversible; foto acotada a 8 MB y servida como JPEG; costo de almacenamiento proporcional a la cantidad de fotos subidas.

### 7.3 Testing

- **Unit tests**: normalización de `note` (trim, vacío → NULL, máximo 1000), merge parcial y limpieza, pertenencia auto/log, `EntityPhotoMileageLog`.
- **Integration tests**: handlers HTTP (create/update/list con `note`, upload/get/delete foto), MCP create/update/list con `note`, contrato backend↔MCP.
- **E2E/UI**: crear registro con comentario y sin foto; editar registro legado sin comentario agregándolo; subir, reemplazar y eliminar foto; verificar card y darkmode.
- **Carga/Performance**: comportamiento en iHost con foto de 8 MB dentro del límite existente; sin consultas extra al disco al listar.

---

## 8. Plan de Implementación

### 8.1 Fases

| Fase | Descripción | Estimación | Dependencias |
|------|-------------|------------|--------------|
| 1 | Migración `0080` + modelos + storage + service (`note`, photo service) | 0.5 días | Ninguna |
| 2 | Handlers HTTP y rutas (note + endpoints de foto + limpieza al borrar) | 0.5 días | Fase 1 |
| 3 | Tools MCP (`note`) + contrato + docs MCP (subagente) | 0.5 días | Fase 2 |
| 4 | Frontend (input de comentario, `PhotoField`, card, api client, i18n) | 0.5 días | Fase 2 |
| 5 | Tests, checks de guardrails y validación manual con el usuario | 0.5 días | Fases 1–4 |

### 8.2 Milestones

1. **MVP**: `note` opcional editable en backend, MCP y UI; migración reversible.
2. **V1.0**: Foto opcional en UI (subir, mostrar, reemplazar, eliminar) con limpieza y docs/contratos actualizados.

---

## 9. Riesgos y Mitigaciones

| Riesgo | Probabilidad | Impacto | Mitigación |
|--------|--------------|---------|------------|
| Ambigüedad `null` vs omitido en `PUT`/MCP update de `note` | Media | Medio | ADR-001: omitido conserva, `""` limpia; documentado en spec, MCP y tests |
| Fotos huérfanas al borrar registro o auto | Media | Bajo | El servicio borra la foto al eliminar registro; al eliminar auto se limpian las fotos de sus logs; test cubre ambos |
| Subida de foto falla tras guardar registro | Baja | Bajo | Se informa por toast y el registro queda guardado; la edición permite reintentar |
| Golden de contrato MCP desactualizado | Media | Alto | Regenerar con `-update-contracts`, revisar diff y declarar en la spec; `TestMCPBackendContract` |
| Migración con `DROP COLUMN` no soportada | Muy baja | Medio | Mismo mecanismo usado en `0079` (SQLite actual del proyecto); test de migración up/down |
| Falsos positivos de impacto MCP por rutas compartidas | Alta | Bajo | Declarar tools directamente afectadas y documentar que el resto solo cambia de forma aditiva; gate valida manifiesto |

---

## 10. Notas y Referencias

- Reglas aplicadas: `docs/rules/00-index.md`, `10-architecture.md`, `20-ui.md`, `30-ux.md`, `40-data.md`, `50-security.md`, `60-testing.md`, `70-delivery.md`.
- Precedente de kilometraje: `docs/specs/SPEC-192-kilometraje-*.md`.
- Servicio de fotos existente: `internal/services/photo.go`, `frontend/src/components/PhotoField.tsx`, `PhotoCropModal.tsx`.
- Manifiesto de impacto: `docs/mcp/tools/impact.json`.
- Crudo de contratos: `docs/mcp/tools/contracts.json`.
- Cobertura CRUD: `docs/mcp/tools/crud-coverage.json`.

---

## 11. Historial de Cambios

| Fecha | Autor | Descripción |
|-------|-------|-------------|
| 2026-12-23 | Arquitecto de Specs (opencode) | Creación inicial de la especificación |
| 2026-12-23 | Developer (opencode) | Implementación en worktree `feature/SPEC-193`; estado `in_progress` |
| 2026-12-23 | DevOps (opencode) | Validación del usuario satisfactoria; spec preparada para release |
| 2026-12-23 | DevOps (opencode) | Release `v0.5.47` / `mcp-v0.6.21`; merge `0bc1412e`; bump `d2e1dbab`; issue #197 cerrado |
