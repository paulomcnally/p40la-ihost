---
title: "Carrusel de adjuntos y filtros por conversión en reportes de vivienda"
id: "SPEC-174"
status: "released"
author: "Arquitecto de Specs (Paperclip)"
created: "2026-11-29"
updated: "2026-11-29"
github_issue: 177
release: "2026-11-29: app v0.5.31 (workflow 46317703591); merge f1737e22; bump 195f0e10; MCP y Tailscale sin cambios; issue #177 cerrado"
---

# Carrusel de adjuntos y filtros por conversión en reportes de vivienda

**ID**: SPEC-174  
**Estado**: released  
**Autor**: Arquitecto de Specs (Paperclip)  
**Release**: 2026-11-29 — app `v0.5.31` (workflow [46317703591](https://github.com/paulomcnally/p40la-ihost/actions/runs/46317703591)); merge `f1737e22`; bump `195f0e10`; MCP y Tailscale sin cambios; issue #177 cerrado  
**Creado**: 2026-11-29  
**Actualizado**: 2026-11-29

---

## 1. Resumen Ejecutivo

Los reportes de problemas y trabajos deseados de una vivienda (SPEC-164) ya permiten adjuntar fotos y videos como evidencia y convertirse en una reparación (SPEC-173 ajustó el menú de ese flujo). Hoy, sin embargo, la lista de reportes solo muestra texto y **la cantidad** de adjuntos: para saber qué se reportó hay que abrir cada reporte. El usuario pide ver la evidencia directamente en la tarjeta, mediante un carrusel de fotos y videos, y poder separar de un vistazo los reportes **que todavía no se convirtieron a mantenimiento** de los **que ya se convirtieron**.

La solución agrega a cada tarjeta del tab «Reportes» un carrusel de una diapositiva por adjunto (sin autoplay), con imágenes servidas como un **recorte 3:2 derivado** de la original (la original se conserva y sigue disponible en el detalle y por su endpoint actual) y videos reproducibles con los controles nativos. Cuando el reporte no tiene adjuntos no se renderiza ningún área de preview. Además, el listado se reorganiza con dos pestañas —**Sin convertir** (inicial) y **Convertidas**—, conserva el filtro por categoría y expone contadores coherentes con cada pestaña. La primera pestaña incluye los reportes `reported` y `dismissed` para no ocultar ningún registro existente; los descartados se distinguen por su badge.

**Decisión central**: el recorte se genera en el navegador al subir la imagen y se envía como una parte opcional del mismo `POST` de evidencia; el servidor lo valida, lo re-encodea y lo guarda como archivo derivado al lado del original, **sin migración ni columna nueva**. El endpoint de preview sirve el derivado si existe y, si no, el original. Así se cubren también la evidencia histórica y la cargada por MCP, y se evita decodificar imágenes de hasta 25 MB en el iHost. La alternativa de generar el recorte en el servidor se evaluó y se descartó por el pico de memoria en ARM64, la orientación EXIF (Go no la aplica) y la falta de decoder HEIC puro en Go (ADR-001).

**Impacto en el iHost**: nulo en runtime y almacenamiento de la base. No hay migración, no se agregan dependencias Go ni npm y no se ejecuta ningún proceso nuevo. El derivado pesa ~60–150 KB por imagen y solo se genera cuando el navegador que sube la foto puede hacerlo; si no, la vista previa usa el original. La lista incorpora una consulta batch de adjuntos (sin N+1) y cuenta con `converted` + `include=attachments` como parámetros opcionales.

---

## 2. Cumplimiento de reglas

Reglas del proyecto aplicables a esta spec (índice: `docs/rules/00-index.md`). Las reglas no se copian: se citan por ID.

| Regla | Cómo la cumple la spec | Criterio |
|---|---|---|
| `ARCH-STACK` | Solo React + Tailwind + Go/stdlib existentes; sin librerías nuevas ni Node en runtime | `CA-ARCH-STACK` |
| `ARCH-FOLDERS` | Componente en `frontend/src/components/`, utilidad en `frontend/src/utils/`, tests en `frontend/tests/`; backend dentro del módulo `home.workrequest` | `CA-ARCH-FOLDERS` |
| `ARCH-LAYERS` | El parseo HTTP queda en `handlers.go`, la validación/persistencia del derivado en `service.go`, el SQL batch en `storage.go`; sin SQL en handlers | `CA-ARCH-LAYERS` |
| `ARCH-MODULES` | No se crea un módulo nuevo: se extiende `internal/modules/home/workrequest/` y se registran las rutas en su `RegisterRoutes` | `CA-ARCH-MODULES` |
| `ARCH-GO` | Código en inglés, errores explícitos, logs con `slog` y sin datos de negocio | `CA-ARCH-GO` |
| `ARCH-IHOST` | Sin migración, sin decodificación de originales en el servidor, sin FFmpeg, sin procesos nuevos; el derivado es pequeño y opcional | `CA-ARCH-IHOST` |
| `UI-SELECT` | El filtro por categoría sigue usando `components/Select.tsx`; no se agrega `<select>` nativo | `CA-UI-SELECT` |
| `UI-SELECT-ADD` | N/A: no se agregan opciones de alta dentro de un dropdown | — |
| `UI-NUMBER-INPUT` | N/A: no se agregan campos numéricos | — |
| `UI-INPUT-TOKENS` | N/A: no se agregan inputs, selects ni textareas | — |
| `UI-DARKMODE` | Carrusel, tabs, contadores, botones y placeholders se verifican en tema oscuro y claro | `CA-UI-DARKMODE` |
| `UI-TOGGLE` | N/A: no se agregan booleanos de entidad o configuración | — |
| `UI-LIST-PATTERN` | El listado sigue en cards con menú de 3 puntos; no se agregan formularios inline; el estado vacío conserva el patrón de card explicativa | `CA-UI-LIST-PATTERN` |
| `UI-CREATE-MENU` | N/A: la spec no agrega ni cambia la acción de alta; se conserva el `CardMenu` inline existente (deuda preexistente, fuera de alcance) | — |
| `UI-EDIT-LABEL` | La acción de edición existente sigue usando `app.edit` | `CA-UI-EDIT-LABEL` |
| `UI-TABS` | Las dos pestañas usan `components/Tabs.tsx` con ícono y contador; no se implementa `role="tablist"` a mano | `CA-UI-TABS` |
| `UI-I18N` | Claves nuevas solo en `frontend/public/i18n/{es,en}.json`, con paridad, strings planos y sin apuntar a objetos padre | `CA-UI-I18N` |
| `UI-STYLE` | Cards `rounded-ios shadow-ios`, controles del carrusel con tokens y overlay oscuro legible, patrón iOS | `CA-UI-STYLE` |
| `UI-GUARDRAIL` | `npm run check:ui`, `check:i18n` y `check:numbers` pasan; el carrusel no usa `<select>` ni checkbox nativo | `CA-UI-GUARDRAIL` |
| `UX-BACK` | N/A: no se agregan rutas ni páginas; el retorno existente a `/home/:id?tab=reports` no cambia | — |
| `UX-MODAL` / `UX-MODAL-CONFIRM` | N/A: no se crean ni modifican modales | — |
| `UX-DETAIL-ACTIONS` / `UX-DETAIL-READONLY` | N/A: no se toca el detalle del reporte | — |
| `UX-PREREQ` | N/A: no se agregan dependencias entre entidades | — |
| `UX-EMPTY` | Cada pestaña y el filtro por categoría tienen un estado vacío propio, explicativo y sin auto-cambio de pestaña | `CA-UX-EMPTY` |
| `UX-LOADING` | Tabs y filtros permanecen visibles; el área de lista muestra spinner y los botones de subida se deshabilitan mientras procesan | `CA-UX-LOADING` |
| `UX-FEEDBACK` | La subida y eliminación de evidencia conservan sus toasts; un fallo de generación del recorte no bloquea la subida ni muestra error al usuario | `CA-UX-FEEDBACK` |
| `UX-FORMS` | N/A: no se agregan formularios | — |
| `DATA-SQLITE` | Sin cambios de esquema ni de configuración de SQLite; el derivado son bytes en disco | `CA-DATA-SQLITE` |
| `DATA-MIGRATIONS` | N/A justificado: no hay migración; la feature agrega archivos derivados, no tablas ni columnas | — |
| `DATA-PRODCOPY` / `DATA-NO-DROP` / `DATA-PROTECTED-SCHEMA` | N/A: no se lee ni escribe la DB de producción; QA usa una DB sintética en `/tmp` | — |
| `SEC-NO-PII` | Spec, tests, fixtures e imágenes de QA son sintéticos; no se commitean fotos, videos ni DBs | `CA-SEC-NO-PII` |
| `SEC-SYNTHETIC` | Casas/reportes `demo-*`, imágenes generadas localmente con patrones de color | `CA-SEC-SYNTHETIC` |
| `SEC-COMMIT` | `git diff --cached` revisado: sin PII, secretos, DBs, PDFs, fotos ni videos reales | `CA-SEC-COMMIT` |
| `SEC-LOGS` | El warning de un crop descartado no incluye nombre de archivo, contenido ni IDs de negocio sensibles | `CA-SEC-LOGS` |
| `TEST-LOCAL` | `go build ./...`, `go test ./...`, `npm test`, `check:ui`, `check:i18n`, `check:numbers` y `npm run build` antes del commit | `CA-TEST-LOCAL` |
| `TEST-MCP-CONTRACT` | No cambia el contrato; se corren `go test ./internal/mcp/...` y `go test ./internal/api -run TestMCPBackendContract` | `CA-TEST-MCP-CONTRACT` |
| `TEST-SERVER` | QA levanta el server aislado y valida `/health` antes de probar | `CA-TEST-SERVER` |
| `TEST-KILLALL` | QA detiene su server con su PID o `killall`; nunca `pkill` | `CA-TEST-KILLALL` |
| `TEST-TESTUSER` | QA autentica con `./scripts/create-test-user.sh` y datos sintéticos | `CA-TEST-TESTUSER` |
| `TEST-USER-FLOW` | La spec no se cierra sin la validación funcional de QA y la confirmación final del usuario | `CA-TEST-USER-FLOW` |
| `TEST-CHECKLIST` | Se completa el checklist de `docs/rules/60-testing.md` antes de `pending_release` | `CA-TEST-CHECKLIST` |
| `DELIV-WORKTREE` | Todo el trabajo ocurre en `/home/paulomcnally/github/p40la-ihost-spec-174`, rama `feature/SPEC-174` | `CA-DELIV-WORKTREE` |
| `DELIV-COMMIT` | Commits con prefijo `SPEC-174:`; sin `--no-verify` | `CA-DELIV-COMMIT` |
| `DELIV-CONFIRM` | El push de la rama lo autoriza el modo `develop`; no hay merge ni release en esta fase | `CA-DELIV-CONFIRM` |
| `DELIV-HOOKS` | `./scripts/install-hooks.sh` instalado al crear el worktree | `CA-DELIV-HOOKS` |
| `DELIV-MCP-IMPACT` | Sección 6 completa: 10 tools marcadas por dependencia, contrato sin cambios | `CA-DELIV-MCP-IMPACT` |
| `DELIV-MCP-IMPACT-SUBAGENT` | Validación delegada a un subagente `explore`, registrada con sesión y veredicto | `CA-DELIV-MCP-IMPACT-SUBAGENT` |
| `DELIV-MCP-CRUD` | Sin entidades CRUD nuevas ni columnas; no se modifica `crud-coverage.json` (sección 6.1) | `CA-DELIV-MCP-CRUD` |
| `DELIV-MCP-DOCS` | N/A: no se modifica superficie MCP (`internal/mcp/**` ni `routes.go`) ni el contrato; no hay docs MCP que actualizar | — |
| `DELIV-PARALLEL` | La spec trabaja en su worktree; las ramas ajenas no se tocan | `CA-DELIV-PARALLEL` |
| `DELIV-DOCKER` / `DELIV-DEPLOY` | N/A: no se cambia Dockerfile ni se despliega en esta fase | — |

---

## 3. Requerimientos

### 3.1 Requerimientos Funcionales (P0 — Obligatorios)

1. **REQ-001 — Carrusel de evidencia en la tarjeta.** Toda tarjeta de reporte con al menos un adjunto muestra un carrusel con una diapositiva por adjunto, en el orden de carga (`attachment.id` ascendente). El carrusel muestra una sola diapositiva a la vez y ofrece anterior/siguiente y un contador `N / total`.
2. **REQ-002 — Imágenes con recorte derivado.** Las diapositivas de imagen usan el endpoint de preview, que sirve un recorte 3:2 derivado de la imagen original cuando existe. El recorte se genera en el navegador al subir la imagen, con salida JPEG de **960×640** y calidad **0.82**, y se envía en la misma petición de subida como parte opcional `crop`. La imagen original se guarda **sin modificar**, sigue disponible en el endpoint actual `GET …/attachments/{attachment_id}` y se conserva en el detalle del reporte.
3. **REQ-003 — Fallback sin recorte.** Si el adjunto no tiene derivado (evidencia histórica, cargada por MCP o con un navegador que no pudo generar el recorte), el endpoint de preview sirve el original y la tarjeta lo muestra con `object-fit: cover` en la misma caja 3:2. El resultado visual sigue siendo un recorte; el original nunca se altera.
4. **REQ-004 — Video reproducible.** Las diapositivas de video usan un `<video>` con `controls`, `playsinline` y `preload="none"`, reproducible dentro de la tarjeta. No hay autoplay. Solo se monta el `<video>` de la diapositiva activa; al cambiar de diapositiva se desmonta y se detiene. Al iniciar un video se pausan los demás videos de la página.
5. **REQ-005 — Sin adjuntos, sin preview.** Un reporte sin adjuntos no renderiza carrusel, placeholder ni caja vacía. La tarjeta conserva su texto y el contador «Adjuntos: 0» existente.
6. **REQ-006 — Dos pestañas por conversión.** El tab «Reportes» muestra dos pestañas con el componente `Tabs`: **Sin convertir** (inicial) y **Convertidas**. «Sin convertir» lista `status IN ('reported','dismissed')`; «Convertidas» lista `status = 'converted'`.
7. **REQ-007 — Contadores coherentes.** Cada pestaña muestra el total de tarjetas que contiene: `open_count` (reported + dismissed) y `converted_count` (converted). El resumen de «Reportes pendientes» (`pending_count`, solo `reported`) se conserva y se muestra únicamente en la pestaña «Sin convertir».
8. **REQ-008 — Estado de la pestaña en la URL.** La pestaña activa se refleja en el query string como `reportTab=converted`; la pestaña «Sin convertir» es el valor por defecto y no agrega el parámetro. Al recargar o compartir la URL se conserva la pestaña. Cambiar de pestaña usa `replace` para no llenar el historial.
9. **REQ-009 — Filtro por categoría.** El `Select` de categoría existente se conserva y se combina con la pestaña activa. No se agrega un segundo filtro de estado: las pestañas reemplazan al `Select` de estado.

### 3.2 Requerimientos Funcionales (P1 — Importantes)

1. **REQ-010 — Accesibilidad del carrusel.** Contenedor `role="group"` con `aria-roledescription` traducido y `aria-label` que incluye el título del reporte; cada diapositiva `role="group"`, `aria-roledescription="diapositiva"` y `aria-label` «Imagen N de M» o «Video N de M»; región de diapositivas con `aria-live="polite"` y `aria-atomic="false"`; botones anterior/siguiente nativos con `aria-label`, deshabilitados en los extremos y sin mover el foco al cambiar de diapositiva; contador visual oculto a lectores (`aria-hidden`).
2. **REQ-011 — Teclado y swipe.** Con el foco dentro del carrusel, `ArrowLeft`/`ArrowRight` cambian de diapositiva (ignorando eventos originados en el `<video>` para no romper el scrub). El swipe horizontal usa Pointer Events, un umbral de 40 px, `touch-action: pan-y` y no se activa si el gesto empieza en el `<video>` o en un botón. Los botones anterior/siguiente son la alternativa de un solo puntero (WCAG 2.5.1).
3. **REQ-012 — Carga diferida de medios.** Solo se renderiza la diapositiva activa: las imágenes de las demás no se descargan. La imagen activa usa `loading="lazy"`, `decoding="async"` y dimensiones intrínsecas (`width={960} height={640}`) para evitar CLS. No se montan `<video>` inactivos.
4. **REQ-013 — Estados vacíos por pestaña.** «Sin convertir» sin registros y sin filtro muestra el estado vacío actual de reportes; «Convertidas» sin registros muestra un estado vacío propio con una acción «Ver sin convertir»; una búsqueda sin resultados por categoría muestra «Sin resultados» con «Quitar filtros». Nunca se cambia de pestaña automáticamente.
5. **REQ-014 — Fallback de imagen no soportada.** Si el navegador no puede decodificar una imagen (por ejemplo, HEIC en Chrome) o la petición de preview falla, la diapositiva muestra un placeholder con ícono de cámara y el nombre del archivo, sin romper el carrusel ni la tarjeta.
6. **REQ-015 — Fuente única del recorte.** La geometría del recorte vive en una función pura testeable (`centerCropRect`) y la generación del archivo en `createImageCrop`; el componente de subida no duplica fórmulas. `createImageCrop` aplica la orientación EXIF del navegador (por defecto en `createImageBitmap`/`<img>`) y devuelve `null` ante cualquier fallo, sin lanzar. No se reutiliza `PhotoCropModal` porque ese componente descarta el original y exige interacción del usuario; este flujo es silencioso y conserva ambos archivos.
7. **REQ-019 — Montaje por visibilidad.** Para que una vivienda con muchos reportes no monte cientos de imágenes ni cientos de `<video>` (Chromium limita los reproductores WebMedia a 75 desktop / 40 mobile), cada tarjeta monta el carrusel y sus medios solo cuando está a ≤ 200 px del viewport; fuera de vista muestra un contenedor 3:2 vacío con `bg-bg` (sin descargar medios ni crear reproductores). El contenedor no se muestra en reportes sin adjuntos.

### 3.3 Requerimientos Funcionales (P2 — Deseables)

1. **REQ-016 — Backfill de derivados.** Generar recortes para evidencia histórica o cargada por MCP queda fuera de alcance; se evaluará en una spec futura con una herramienta administrativa que corra en el navegador. Mientras tanto, el fallback del endpoint de preview cubre esos casos.
2. **REQ-017 — Poster de video.** Generar un poster JPEG en el cliente al subir el video (primer frame con canvas) queda fuera de alcance; la diapositiva de video usa el placeholder nativo del navegador y los controles.
3. **REQ-018 — Pausa al salir del viewport.** Pausar el video cuando la tarjeta sale del viewport con `IntersectionObserver` queda como mejora; en esta spec se pausa al cambiar de diapositiva, al desmontar y al iniciar otro video.

### 3.4 Requerimientos No Funcionales

- **Rendimiento de la lista**: la consulta de reportes no hace N+1. Con `include=attachments` se ejecuta como máximo una consulta batch adicional para todos los adjuntos de los reportes devueltos, más una consulta agregada de contadores. Objetivo: 500 reportes con 3 adjuntos cada uno en < 250 ms en el iHost.
- **Memoria del servidor**: el servidor nunca decodifica la imagen original; solo decodifica el derivado de 960×640 (≤ 2 MB) para re-encodearlo. Sin picos de decenas de MB por fotos de 12–48 MP.
- **Almacenamiento**: un derivado de ~60–150 KB por imagen; como máximo 10 adjuntos por reporte. Los derivados viven en `DATA_DIR/workrequests/{work_request_id}/crops/{attachment_id}.jpg` y se borran con el adjunto o el reporte.
- **Compatibilidad**: Chrome, Edge, Firefox y Safari actuales, móvil y escritorio. `createImageBitmap` con fallback a `<img>`; HEIC depende del navegador y cae al placeholder si no se puede decodificar.
- **Seguridad**: el endpoint de preview valida la pertenencia vivienda → reporte → adjunto y exige autenticación; el derivado se valida por magic bytes, dimensiones y aspecto antes de guardarse; `X-Content-Type-Options: nosniff`. No se aceptan archivos que no sean JPEG en la parte `crop`.
- **Accesibilidad**: objetivos táctiles de 44×44 px, contraste del overlay ≥ 3:1, foco visible, sin autoplay, sin movimiento automático, etiquetas traducidas.
- **iHost**: cero dependencias nuevas, cero migraciones, cero procesos, cero llamadas de red externas.
- **i18n**: paridad es/en y claves planas; los textos de roles ARIA también se traducen.

---

## 4. Investigación y Decisiones Técnicas

### 4.1 Contexto investigado

**Estado actual del código (base `864de27c`, release SPEC-173).**

- `frontend/src/components/home/HomeWorkRequestTab.tsx` lista reportes con `<button>` que envuelve toda la tarjeta, dos `Select` (estado y categoría), un `CardMenu` inline para el alta y el resumen `pending_count`. No muestra adjuntos.
- `internal/modules/home/workrequest/service.go:79-111` (`List`) valida `status` y `category`, limita a 500, descarta `Attachments` y consulta `PendingCount`. `storage.go:81-123` hace el listado con `attachment_count` por subconsulta. `handlers.go:42-59` solo parsea `status` y `category`.
- `model.go:105-136` define `WorkRequest` y `Attachment`; `Attachment` no tiene campos de derivados. `model.go:231-243` define `Filter` y `List`.
- Evidencia: `HomeWorkRequestAttachmentField.tsx` sube con `POST …/attachments` (`file` + `media_type`) y muestra la galería con el original; `handlers.go:162-187` usa `r.FormFile("file")`; `downloadAttachment` (`handlers.go:366-389`) sirve el original con `Content-Type`, `Content-Disposition` y `http.ServeFile` (Range).
- El detalle (`HomeWorkRequestShowPage.tsx`) ya muestra una galería de evidencia y permite subir/eliminar; no se toca en esta spec.
- `HomeWorkRequestAttachmentField.tsx:12` limita a 10 adjuntos; el backend valida 25 MB y una allowlist de imagen/video (`service.go:54-75`, `detectFileKind` en `service.go:780-813`).
- MCP: 10 tools `home_work_request_*` (`docs/mcp/tools/impact.json`); el cliente MCP decodifica el JSON del backend en DTOs propios (`internal/mcp/api/home_work_request.go`) y `home_work_request_list` no pide adjuntos. El endpoint público `POST /api/work-request-uploads` es una API multipart para agentes (curl), no una página web: por esa vía no hay navegador que genere el recorte.
- No existe un componente de carrusel/lightbox compartido. `Tabs.tsx` es el único tab bar permitido (UI-TABS) y ya expone `role="tablist"`, `aria-selected`, ícono, contador y `dot`.
- `CardMenu.tsx` es un portal `position: fixed` con botones de 44 px; el disparador por defecto no tiene fondo (solo `inline` lo tiene), por eso el carrusel se coloca **debajo** del bloque de texto para no quedar debajo del menú.
- No hay migración pendiente: la última es `0069_home_devices`. La evidencia actual vive en `DATA_DIR/workrequests/{id}/{attachment_id}-{file_name}`.

**Investigación externa (subagente `general`, sesión `ses_dd6d6dc1cffeaUCkHfKiRGvcim`).** Hallazgos que se adoptan:

- **Carrusel**: APG «Basic carousel» sin autoplay; `role="group"` + `aria-roledescription`; diapositivas inactivas fuera del DOM (`display:none`/`hidden`) para que no se descarguen; `aria-live="polite"` cuando no hay rotación; los botones anterior/siguiente no mueven el foco. Evita interactivos anidados dentro de un `<a>`/`<button>` (HTML inválido). <https://www.w3.org/WAI/ARIA/apg/patterns/carousel/>
- **Video**: Chromium limita los reproductores WebMedia (75 desktop / 40 mobile por frame) y iOS limita a un stream reproducible; `playsinline` es obligatorio en iPhone; `preload="metadata"` no garantiza un frame y cuesta una petición por video; la política de iOS no pausa automáticamente los videos no-autoplay. Por eso: un solo `<video>` montado, solo en la diapositiva activa, `preload="none"`, `controls`, `playsinline`, y pausa global al reproducir otro. <https://groups.google.com/a/chromium.org/g/feature-media-reviews/c/ej_x3Ovqltw> · <https://webkit.org/blog/6784/new-video-policies-for-ios/> · <https://developer.mozilla.org/en-US/docs/Web/HTML/Reference/Elements/video>
- **Crop**: el servidor Go puede decodificar JPEG/PNG con stdlib y WebP con `x/image/webp`, pero **no aplica la orientación EXIF** (Go issue #4341) y no tiene decoder HEIC puro barato; decodificar 48 MP puede implicar 250–300 MB de pico. El canvas del navegador aplica EXIF y, en Safari, decodifica HEIC; el canvas de salida es pequeño (960×640), así que no choca con el límite de área de canvas de iOS. <https://github.com/golang/go/issues/4341> · <https://pkg.go.dev/image> · <https://caniuse.com/heif>
- **Miniaturas**: 960×640 cubre DPR 2 en una tarjeta de hasta ~480 px; JPEG es el único formato que el stdlib encoda sin dependencias; `loading="lazy"` en imágenes fuera del LCP y `decoding="async"`; dimensiones intrínsecas para evitar CLS. <https://web.dev/articles/optimize-lcp> · <https://web.dev/articles/browser-level-image-lazy-loading>
- **Tabs**: siempre una pestaña seleccionada por defecto; la de mayor uso primero; no ocultar pestañas con 0; estado vacío por panel; persistir en query string; no usar tabs si el usuario necesita comparar ambos grupos a la vez. <https://www.nngroup.com/articles/tabs-used-right/>

### 4.2 Opciones evaluadas

| Opción | Pros | Contras | Decisión |
|---|---|---|---|
| A. Crop en el cliente al subir + sidecar validado en el servidor + preview con fallback | Cero decodificación de originales en el iHost; el navegador aplica EXIF y decodifica HEIC en Safari; cubre la subida web principal; sin migración ni contrato MCP | Evidencia histórica/MCP sin derivado usa el original (más bytes) | ✅ **Seleccionada** |
| B. Crop en el servidor al subir con Go stdlib | Determinista y cubre todas las vías de carga | Pico de RAM con 12–48 MP en ARM64; necesita parser EXIF propio o dependencia; HEIC no decodificable; más CPU en el iHost | ❌ Rechazada (ADR-001) |
| C. Crop bajo demanda en el servidor con caché | Cubre históricos sin cambiar la subida | Aún decodifica originales grandes en el iHost; primer listado dispara N generaciones; invalidación y estados «pendiente» | ❌ Rechazada |
| D. Solo `object-fit: cover` (sin derivado) | Trivial, sin almacenamiento | La tarjeta descarga el original completo (3–5 MB) por imagen; no cumple «se renderiza el crop» | ❌ Rechazada como solución única; se usa como fallback |
| E. Carrusel con todos los slides montados y `loading="lazy"` | Transición simple | Chrome 121 precarga carruseles horizontales; se descargan imágenes y se montan videos de más | ❌ Rechazada |
| F. Tabs «Pendientes» (solo `reported`) y «Convertidas» | Mapea literalmente «pendientes» | Oculta los reportes `dismissed` del listado; regresión de la capacidad de descartar/reactivar | ❌ Rechazada |
| G. Tabs «Sin convertir» (reported + dismissed) y «Convertidas» | No oculta ningún registro; binario «aún no / ya sí»; los descartados se distinguen por badge | Un reporte descartado aparece en la pestaña inicial aunque no se vaya a convertir | ✅ **Seleccionada** (supuesto a validar) |
| H. Tres tabs (Pendientes / Descartados / Convertidas) | Separa los tres estados | El usuario pidió explícitamente dos pestañas | ❌ Rechazada |
| I. Mantener el `Select` de estado junto a las tabs | No se pierde el filtro explícito de descartados | Dos controles que se contradicen (tab y estado) y confunden | ❌ Rechazada |

### 4.3 Decisiones arquitectónicas (ADRs)

**ADR-001 — El recorte se genera en el cliente; el servidor solo valida y guarda el derivado.**
- **Contexto**: el iHost es ARM64 con recursos limitados; decodificar una foto de 12–48 MP en Go puede implicar 50–300 MB de pico. Go no aplica orientación EXIF y `jpeg.Encode` la borra, por lo que un crop de servidor saldría rotado si no se implementa un parser EXIF. HEIC no tiene decoder puro barato. El navegador ya aplica EXIF, decodifica HEIC en Safari y puede dibujar en un canvas de 960×640 sin tocar el límite de área de canvas de iOS. SPEC-167/168 ya establecieron el recorte en cliente para fotos de casas y autos.
- **Decisión**: `createImageCrop(file)` genera un JPEG 960×640 (3:2, calidad 0.82) en el navegador y lo envía como parte opcional `crop` del `POST …/attachments`. El servidor valida magic bytes JPEG, tamaño ≤ 2 MB, dimensiones 480–1920 × 320–1280 y aspecto 3:2 ± 2 %, lo re-encodea a JPEG 0.78 y lo guarda en `crops/{attachment_id}.jpg`. Si el navegador no puede generar el recorte, se sube solo el original.
- **Consecuencias**: cero picos de memoria y cero dependencias Go nuevas en el servidor; el original nunca se modifica. La evidencia histórica/MCP no tiene derivado y usa el fallback (ADR-002); el coste es más bytes en esos casos. Un crop inválido se descarta con un warning y **nunca** bloquea la subida de la evidencia (ADR-006).
- **Relación con SPEC-164**: esa spec decidió «sin transcodificación ni generación de thumbnails en el servidor» y «thumbnail por CSS». Esta spec **mantiene** que el servidor no genera derivados ni decodifica originales, pero **reemplaza** la decisión de mostrar siempre el original con un thumbnail CSS: agrega un derivado opcional generado en el cliente y persistido como archivo. El listado sigue sin mantener binarios de todos los reportes en memoria; solo metadatos y los medios de las tarjetas visibles (REQ-019). No se reutiliza `PhotoCropModal` (SPEC-167/168) porque descarta el original y exige interacción; `createImageCrop` es silencioso y devuelve el derivado sin tocar el archivo original.

**ADR-002 — El endpoint de preview sirve el derivado si existe y el original si no.**
- **Contexto**: se necesita saber si un adjunto tiene crop sin agregar una columna, una migración y un campo al contrato MCP. La evidencia existente no tiene derivado.
- **Decisión**: `GET …/attachments/{attachment_id}/preview` valida la pertenencia y busca `crops/{attachment_id}.jpg`. Si existe, responde `image/jpeg`; si no, sirve el archivo original con su MIME. La tarjeta siempre pide el preview para imágenes; el original se conserva en `GET …/attachments/{attachment_id}`.
- **Consecuencias**: no hay migración, no hay columna, no hay cambio de contrato MCP y no hay 404 ruidosos. El fallback visual es idéntico (`object-fit: cover`), aunque para evidencia antigua se descarga el original. El detalle sigue mostrando el original.

**ADR-003 — Recorte 3:2 de 960×640, no 16:10 ni 16:9.**
- **Contexto**: la evidencia son fotos de goteras, grietas y humedad; un 16:9 recorta demasiado el contexto. La tarjeta usa un ancho máximo de `max-w-md` (28rem = 448 px); 960 px cubre DPR ~2.1.
- **Decisión**: 3:2 con salida 960×640; la caja del carrusel es `aspect-[3/2] w-full max-w-md` (448 px). El servidor valida el aspecto y re-encodea el derivado sin cambiar sus dimensiones.
- **Consecuencias**: se ve más contexto que con 16:10 y se mantiene un tamaño de archivo razonable (~60–150 KB). El original sigue accesible para ver el encuadre completo.

**ADR-004 — Tabs binarias «Sin convertir» / «Convertidas», con descartados en la primera.**
- **Contexto**: el usuario pidió dos pestañas y le interesa ver «las que aún no» se convirtieron. El listado actual permite filtrar por `reported`, `converted` y `dismissed`; ocultar los descartados rompería la posibilidad de reactivarlos.
- **Decisión**: «Sin convertir» = `reported` + `dismissed`; «Convertidas» = `converted`. El badge de cada tarjeta distingue «Reportado» de «Descartado». El resumen de pendientes muestra solo `reported`. La pestaña «Sin convertir» es la inicial.
- **Consecuencias**: ningún registro desaparece; el contador de la pestaña es el total de tarjetas y el resumen de pendientes es un subconjunto explícito. Es un supuesto de producto: si el usuario prefiere separar los descartados, se evalúa una tercera pestaña en una spec futura.

**ADR-005 — Estado de la pestaña en el query string y eliminación del `Select` de estado.**
- **Contexto**: el tab exterior de la vivienda ya usa `?tab=reports`; el `Select` de estado competiría con las pestañas.
- **Decisión**: `reportTab=converted` (ausente = `open`) con `replace`; el `Select` de estado se retira y el de categoría se conserva. El retorno desde el detalle sigue siendo `/home/:id?tab=reports` y vuelve a la pestaña inicial; se documenta como limitación menor.
- **Consecuencias**: la pestaña sobrevive a recargas y enlaces; no hay dos filtros de estado contradictorios. El filtro explícito de «solo descartados» desaparece, pero los descartados siguen visibles con badge en la primera pestaña.

**ADR-006 — Un derivado inválido nunca bloquea la evidencia.**
- **Contexto**: la subida de evidencia es la acción principal; el recorte es una optimización de presentación. Un fallo del canvas o un JPEG raro no debe impedir registrar la prueba de una falla.
- **Decisión**: si `crop` falta, es demasiado grande, no es JPEG, no decodifica o no cumple dimensiones/aspecto, el servidor lo descarta, registra un `slog.Warn` sin datos de negocio y guarda el original con `201`. El frontend tampoco falla si `createImageCrop` devuelve `null`.
- **Consecuencias**: la tarjeta cae al preview del original (ADR-002). El QA verifica que el archivo original y la fila se crean igual. Un bug de generación se detecta por el warning y por la ausencia del derivado, no por un error al usuario.

**ADR-007 — Sin migración, sin cambio de contrato MCP.**
- **Contexto**: el derivado es un archivo de presentación, no un dato de la entidad; agregar una columna obligaría a una migración (que marca las 76 tools por `shared.affects_all`) y a decidir si el campo se expone por MCP.
- **Decisión**: el derivado se guarda como sidecar determinístico `crops/{attachment_id}.jpg`; no se agrega columna, tabla, campo JSON ni tool. El listado agrega solo parámetros y contadores HTTP que el DTO MCP ignora.
- **Consecuencias**: `crud-coverage.json` no cambia; el contrato `docs/mcp/tools/contracts.json` no cambia; las 10 tools de reportes se marcan solo por recompilación de dependencias. El coste es que el derivado no es consultable como metadato; el preview resuelve la existencia por `os.Stat`.

---

## 5. Diseño Técnico

### 5.1 Diagrama de arquitectura

```
[HomeWorkRequestTab]
  ├─ Tabs (Sin convertir | Convertidas) ──► ?reportTab=converted
  ├─ Select categoría
  ├─ GET /api/homes/{id}/workrequests?converted=false&include=attachments&category=...
  │        └─ items[].attachments[] (metadatos, sin binarios)
  └─ MediaCarousel (por tarjeta con adjuntos)
        ├─ imagen  ──► GET .../attachments/{aid}/preview ──► crops/{aid}.jpg | original
        └─ video   ──► GET .../attachments/{aid} (Range, controls)

[HomeWorkRequestAttachmentField]
  └─ createImageCrop(file) ──► File JPEG 960×640
        └─ POST .../attachments (multipart: file, media_type, crop?)
              └─ service: valida original + crop; guarda original y crops/{aid}.jpg
```

### 5.2 Componentes

#### 5.2.1 Backend — `internal/modules/home/workrequest/model.go`
- **Responsabilidad**: constantes y structs del módulo.
- **Cambios**:
  - `Filter` agrega `Converted *bool` e `IncludeAttachments bool`.
  - `List` agrega `OpenCount int json:"open_count"` y `ConvertedCount int json:"converted_count"`.
  - Constantes: `MaxCropBytes = 2 << 20`, `CropWidth = 960`, `CropHeight = 640`, `MinCropWidth = 480`, `MaxCropWidth = 1920`, `MinCropHeight = 320`, `MaxCropHeight = 1280`, `CropAspect = 1.5`, `CropAspectTolerance = 0.02`, `CropJPEGQuality = 78`.
- **Sin cambios**: `Attachment` (no se agregan campos), `WorkRequest` y el contrato JSON de la evidencia.

#### 5.2.2 Backend — `storage.go`
- **Responsabilidad**: SQL del módulo.
- **Cambios**:
  - `ListAttachmentsByWorkRequests(ctx, ids []int64) (map[int64][]Attachment, error)`: una consulta `WHERE work_request_id IN (…) ORDER BY work_request_id, id`, en lotes de 400 IDs para no superar el límite de variables de SQLite. Reutiliza `scanAttachment`.
  - `StatusCounts(ctx, homeID) (reported, converted, dismissed int, err error)`: `SELECT status, COUNT(*) FROM home_work_requests WHERE home_id = ? GROUP BY status`.
  - `filterClause` maneja `Converted`: `true` → `w.status = 'converted'`; `false` → `w.status IN ('reported','dismissed')`.
- **Sin cambios**: el esquema, las consultas de creación/borrado y `attachmentColumns` (el crop no es una columna).

#### 5.2.3 Backend — `service.go`
- **Responsabilidad**: validación y persistencia.
- **Cambios**:
  - `List` valida `Converted` y `Status` mutuamente excluyentes (`invalid_filter`), carga los adjuntos en batch si `IncludeAttachments`, y llena `PendingCount`, `OpenCount` y `ConvertedCount` con `StatusCounts`.
  - `AddAttachment(ctx, homeID, workRequestID, mediaType, fileName string, file io.Reader, crop io.Reader)`:
    - valida el original como hoy (`readEvidence`, `detectFileKind`, `media_type` coincide);
    - si `mediaType == image` y `crop != nil`, lee con `io.LimitReader(crop, MaxCropBytes+1)` y llama `validateCrop`; si falla, `cropData = nil` y `slog.Warn("work_request_crop_discarded", "reason", "invalid_crop")` (sin IDs, nombres ni contenido);
    - llama `storeEvidence(..., cropData)`.
  - `storeEvidence` agrega `crop []byte`; después de escribir el original, si `len(crop) > 0`, escribe `cropPath(workRequestID, attachmentID)` con `writeAtomic`. Un error de escritura del crop se registra con `slog.Warn` y **no** borra la fila ni el original.
  - `PreviewPath(ctx, homeID, workRequestID, attachmentID) (*Attachment, string, bool, error)`: valida pertenencia; si `os.Stat(cropPath)` no da error, devuelve `(attachment, cropPath, true, nil)`; si no, `(attachment, originalPath, false, nil)`.
  - `deleteAttachment` elimina también `cropPath` (ignora `os.IsNotExist`).
  - `cropPath(workRequestID, attachmentID) = filepath.Join(attachmentDir(workRequestID), "crops", fmt.Sprintf("%d.jpg", attachmentID))`.
  - `validateCrop(data []byte) ([]byte, error)`: magic JPEG `FF D8 FF`, `len <= MaxCropBytes`, `jpeg.DecodeConfig` con dimensiones y aspecto válidos, `jpeg.Decode`, `jpeg.Encode` con `CropJPEGQuality`. Devuelve los bytes re-encodeados.
- **Sin cambios**: `Get`, `Create`, `Update`, `Delete`, `SetStatus`, `Convert`, `AddEvidence`, `AddEvidenceWithToken` (pasan `nil` como crop), `MintUploadLink`, `ValidateUploadToken`.

#### 5.2.4 Backend — `handlers.go`
- **Responsabilidad**: parseo HTTP.
- **Cambios**:
  - `list`: parsea `converted` con `strconv.ParseBool` (solo si viene), `include` (solo `attachments`), y mantiene `status`/`category`. `status` + `converted` → `400 invalid_filter`; valor inválido → `400 invalid_filter`; `include` desconocido → `400 invalid_include`.
  - `uploadAttachment`: el límite del body pasa a `MaxAttachmentBytes + MaxCropBytes + 2*1024*1024`; obtiene `file` y, si existe, `crop` (`r.FormFile("crop")`; `http.ErrMissingFile` → nil); pasa ambos al servicio. Si `crop` está presente y el `media_type` es `video`, se ignora (no se valida como error).
  - `previewAttachment`: nueva ruta `GET /api/homes/{id}/workrequests/{work_request_id}/attachments/{attachment_id}/preview`, autenticada; usa `PreviewPath`; setea `Content-Type` (`image/jpeg` si es crop, si no el MIME del adjunto), `X-Content-Type-Options: nosniff`, `Cache-Control: private, max-age=31536000, immutable`; sirve con `http.ServeFile` (soporta Range).
- **Sin cambios**: el resto de rutas y el endpoint original de descarga.

#### 5.2.5 Frontend — `frontend/src/utils/mediaCrop.ts` (nuevo)
- **Responsabilidad**: geometría pura y generación del derivado en el navegador.
- **Interfaz**:
  ```ts
  export const CROP_ASPECT = 3 / 2
  export const CROP_WIDTH = 960
  export const CROP_HEIGHT = 640
  export const CROP_QUALITY = 0.82
  export const MAX_CROP_BYTES = 2 * 1024 * 1024

  export interface CropRect { sx: number; sy: number; sw: number; sh: number }

  export function centerCropRect(width: number, height: number, aspect?: number): CropRect
  export async function createImageCrop(file: File): Promise<File | null>
  ```
- **Reglas de `centerCropRect`**:
  - width/height ≤ 0 → `{0,0,0,0}`.
  - Si `width / height > aspect`: `sh = height`, `sw = height * aspect`, `sx = (width - sw) / 2`, `sy = 0`.
  - Si `width / height < aspect`: `sw = width`, `sh = width / aspect`, `sy = (height - sh) / 2`, `sx = 0`.
  - Exacto → `{0,0,width,height}`.
  - Sin redondeo (se permiten flotantes; `drawImage` los acepta).
- **Reglas de `createImageCrop`**:
  - Se invoca solo cuando el campo ya determinó `mediaType === 'image'`; no depende de `file.type` (puede venir vacío). Si la decodificación falla, devuelve `null`.
  - Intenta `createImageBitmap(file, { imageOrientation: 'from-image' })`; si falla, cae a `URL.createObjectURL(file)` + `<img>` y `await img.decode()`.
  - Calcula `centerCropRect(source.width, source.height)`.
  - Dibuja en un canvas `960×640` con `imageSmoothingQuality = 'high'` y `ctx.drawImage(source, sx, sy, sw, sh, 0, 0, 960, 640)`.
  - `canvas.toBlob(resolve, 'image/jpeg', 0.82)`; si el blob es nulo, vacío o > 2 MB → `null`.
  - Devuelve `new File([blob], 'crop.jpg', { type: 'image/jpeg' })`.
  - Limpia `ImageBitmap.close()` y `URL.revokeObjectURL` en `finally`; nunca lanza (catch → `null`).
- **Dependencias**: ninguna (DOM/browser API).
- **Ubicación**: `frontend/src/utils/mediaCrop.ts`.

#### 5.2.6 Frontend — `frontend/src/components/MediaCarousel.tsx` (nuevo)
- **Responsabilidad**: carrusel accesible de imágenes y videos, sin autoplay.
- **Interfaz**:
  ```ts
  export interface MediaCarouselItem {
    id: number
    mediaType: 'image' | 'video'
    src: string
    fileName: string
  }

  export default function MediaCarousel({
    items, label, className,
  }: { items: MediaCarouselItem[]; label: string; className?: string })
  ```
- **Comportamiento**:
  - `index` empieza en 0; `items` vacío → `null` (no renderiza nada). Un solo item → sin flechas ni contador.
  - Renderiza **solo** la diapositiva activa. Contenedor `role="group"`, `aria-roledescription={t('homeWorkRequest.carousel_role')}`, `aria-label={label}` y `className="relative aspect-[3/2] w-full overflow-hidden rounded-ios-sm bg-bg" + className`.
  - Diapositiva: `role="group"`, `aria-roledescription={t('homeWorkRequest.slide_role')}`, `aria-label` = `carousel_image`/`carousel_video` con `{current}`/`{total}`, dentro de un wrapper con `aria-live="polite"` y `aria-atomic="false"`.
  - Imagen: `<img src={src} alt="" loading="lazy" decoding="async" width={960} height={640} className="h-full w-full object-cover" />`; `onError` → placeholder con `Icon name="camera"` y `t('homeWorkRequest.media_unsupported')` + `fileName`.
  - Video: `<video ref src={src} controls playsInline preload="none" className="h-full w-full bg-black object-cover" aria-label={fileName} onPlay={pauseOtherVideos} onError={...} />`; solo se monta cuando es la diapositiva activa. `pauseOtherVideos` recorre `document.querySelectorAll('video')` y pausa todos menos `e.currentTarget`. Al cambiar de índice, el video se desmonta (se detiene); no hay `autoplay` ni `loop`. Si `onError` se dispara, muestra un placeholder con `Icon name="film"`, `media_unsupported` y el nombre del archivo.
  - Flechas: botones nativos de 44×44 px (`h-11 w-11`) a izquierda/derecha, centrados verticalmente, `bg-black/55 text-white`, `aria-label` traducido, `disabled` en los extremos; no mueven el foco. Si hay un solo item, no se renderizan. No existen `chevron-left`/`chevron-right` en `Icons.tsx`: usar `Icon name="chevron"` y `rotate-180` para la flecha izquierda. `camera` y `film` sí existen para los placeholders.
  - Contador: `aria-hidden="true"`, `absolute right-2 top-2 rounded-full bg-black/55 px-2 py-1 text-xs text-white`, texto `carousel_position` con `{current}`/`{total}`.
  - Swipe: `onPointerDown` guarda `{x,y,pointerId}` y `setPointerCapture`; `onPointerUp` calcula `dx/dy`; si `abs(dx) >= 40 && abs(dx) > abs(dy)` y el target no es `VIDEO` ni un `BUTTON`, navega; `style={{ touchAction: 'pan-y' }}` en el contenedor de la diapositiva.
  - Teclado: `onKeyDown` en el contenedor; `ArrowLeft`/`ArrowRight` navegan; si el target es `VIDEO`, no se intercepta.
  - Índice acotado: `next = Math.min(total - 1, Math.max(0, index + delta))`; si `items` cambia (por ejemplo, tras subir o borrar evidencia), `index = Math.min(index, items.length - 1)`.
- **Dependencias**: `react`, `../components/Icons`, `../stores/i18nStore`.
- **Ubicación**: `frontend/src/components/MediaCarousel.tsx`.

#### 5.2.7 Frontend — `frontend/src/components/home/HomeWorkRequestTab.tsx` (modificado)
- **Cambios**:
  - `ReportTab = 'open' | 'converted'`; la pestaña se deriva de `useSearchParams().get('reportTab')` (`converted` → converted; cualquier otro/ausente → open). `setTab` copia los parámetros existentes (preservando `tab=reports` y los demás), actualiza `reportTab` con `setSearchParams(params, { replace: true })`; para `open` elimina el parámetro.
  - `Tabs<ReportTab>` con `items`:
    - `{ key: 'open', label: t('homeWorkRequest.tab_open'), icon: 'warning', count: openCount }`
    - `{ key: 'converted', label: t('homeWorkRequest.tab_converted'), icon: 'check', count: convertedCount }`
    - Sin `id` para no forzar scroll al cambiar.
  - `load` llama `api.homeWorkRequest.list(homeId, { converted: tab === 'converted', category, include: 'attachments' })` y guarda `pendingCount`, `openCount`, `convertedCount`.
  - Se elimina el `Select` de estado y su estado; el `Select` de categoría se conserva.
  - Tabs y filtros se renderizan siempre; el spinner/error/empty se muestran solo en el área de lista.
  - Resumen `pending_count`: solo si `tab === 'open'`.
  - Tarjeta: el `<button>` de texto conserva título/badges/descripción/meta; **el carrusel es un hermano** del botón, debajo, `className="mt-3 w-full max-w-md"` (no se anida dentro del botón). Si `item.attachments?.length`, renderiza `<MediaCarousel items={...} label={`${t('homeWorkRequest.carousel_label')}: ${item.title}`} />`.
  - Montaje por visibilidad (REQ-019): extraer la tarjeta a `frontend/src/components/home/HomeWorkRequestCard.tsx` con `useRef` + `IntersectionObserver` (`rootMargin: '200px'`). Si `isVisible`, renderiza el carrusel; si no, un `<div className="mt-3 aspect-[3/2] w-full max-w-md rounded-ios-sm bg-bg" aria-hidden="true" />`. El observer se desconecta al desmontar. No se aplica a reportes sin adjuntos (no renderizan nada). El componente recibe `homeId`, `item` y los callbacks de navegación/borrado; `HomeWorkRequestTab` lo mapea.
  - `MediaCarouselItem` para cada adjunto: `src` = `media_type === 'image' ? api.homeWorkRequest.previewUrl(...) : api.homeWorkRequest.attachmentUrl(...)`; `fileName`.
  - Estados vacíos:
    - `tab === 'open' && !category && openCount === 0`: card actual (`empty_title`/`empty_subtitle`).
    - `tab === 'open' && category && items.length === 0`: `empty_filtered_title`/`empty_filtered_subtitle` + botón `clear_filters` que limpia la categoría.
    - `tab === 'converted' && !category && convertedCount === 0`: `empty_converted_title`/`empty_converted_subtitle` + botón `view_open` que cambia a la pestaña open.
    - `tab === 'converted' && category && items.length === 0`: mismo estado filtrado.
  - `hasFilters` = `category !== ''`; la pestaña no cuenta como «filtro» para el empty global.
  - Si `truncated` es `true`, el contador refleja el total real y la lista se corta en 500 (límite existente de `maxListItems`); no se agrega paginación en esta spec. El contador puede superar las tarjetas visibles en ese caso extremo.
- **Sin cambios**: `CardMenu` de alta/editar/eliminar, `DeleteModal`, navegación al detalle, toasts.

#### 5.2.8 Frontend — `frontend/src/components/home/HomeWorkRequestAttachmentField.tsx` (modificado)
- **Cambios**:
  - `handleFile`: determina `mediaType`; si es imagen, `const crop = await createImageCrop(file)`; llama `api.homeWorkRequest.uploadAttachment(homeId, workRequestId, file, mediaType, crop)`.
  - Si `crop` es `null`, sube solo el original (sin toast de error).
  - `uploading` cubre la generación + subida; el botón se deshabilita igual que hoy.
- **Sin cambios**: la galería del detalle, el borrado y los textos existentes.

#### 5.2.9 Frontend — `frontend/src/api/homeWorkRequest.ts` y `types/homeWorkRequest.ts`
- **API**:
  - `list(homeId, { converted?: boolean; category?: HomeWorkRequestCategory | ''; include?: 'attachments' })` construye `?converted=true|false`, `category` e `include=attachments`. Se retira `status` del cliente web (el backend lo conserva para MCP).
  - `uploadAttachment(homeId, id, file, mediaType, crop?: File | null)` agrega `form.append('crop', crop)` solo si `crop`.
  - `previewUrl(homeId, id, attachmentId)` → `/api/homes/${homeId}/workrequests/${id}/attachments/${attachmentId}/preview`.
  - `attachmentUrl` existente sin cambios.
- **Tipos**:
  - `HomeWorkRequestList` agrega `open_count: number` y `converted_count: number`.
  - `HomeWorkRequestAttachment` no cambia (el crop no es un campo).
- **Sin cambios**: `get`, `create`, `update`, `delete`, `setStatus`, `convert`, `deleteAttachment`.

#### 5.2.10 i18n — `frontend/public/i18n/{es,en}.json`
Claves nuevas (strings planos, ambos idiomas):
- `homeWorkRequest.tab_open`: «Sin convertir» / «Not converted»
- `homeWorkRequest.tab_converted`: «Convertidas» / «Converted»
- `homeWorkRequest.carousel_label`: «Evidencia» / «Evidence»
- `homeWorkRequest.carousel_role`: «carrusel» / «carousel»
- `homeWorkRequest.slide_role`: «diapositiva» / «slide»
- `homeWorkRequest.carousel_prev`: «Adjunto anterior» / «Previous attachment»
- `homeWorkRequest.carousel_next`: «Siguiente adjunto» / «Next attachment»
- `homeWorkRequest.carousel_position`: «{current} de {total}» / «{current} of {total}»
- `homeWorkRequest.carousel_image`: «Imagen {current} de {total}» / «Image {current} of {total}»
- `homeWorkRequest.carousel_video`: «Video {current} de {total}» / «Video {current} of {total}»
- `homeWorkRequest.empty_converted_title`: «Sin reportes convertidos» / «No converted reports»
- `homeWorkRequest.empty_converted_subtitle`: «Cuando conviertas un reporte a reparación, aparecerá en esta pestaña.» / «When you convert a report to a repair, it will appear in this tab.»
- `homeWorkRequest.empty_filtered_title`: «Sin resultados» / «No results»
- `homeWorkRequest.empty_filtered_subtitle`: «Ningún reporte coincide con los filtros aplicados.» / «No report matches the applied filters.»
- `homeWorkRequest.clear_filters`: «Quitar filtros» / «Clear filters»
- `homeWorkRequest.view_open`: «Ver sin convertir» / «View not converted»
- `homeWorkRequest.media_unsupported`: «No se puede mostrar este archivo» / «This file cannot be displayed»
Se conservan las claves existentes (`pending_label`, `pending_hint`, `filter_status`, etc.) aunque el `Select` de estado deje de usarse, para no romper otros consumidores ni el checker.

### 5.3 Modelo de datos

**Sin cambios de esquema.** No hay migración. El derivado es un archivo, no una entidad:

```
DATA_DIR/workrequests/{work_request_id}/{attachment_id}-{sanitized_file_name}   # original (sin cambios)
DATA_DIR/workrequests/{work_request_id}/crops/{attachment_id}.jpg               # derivado opcional 960×640
```

- El subdirectorio `crops/` evita colisiones con un original llamado `crop.jpg` (el original se prefija con el ID, pero un archivo `{id}-crop.jpg` podría colisionar con el derivado si se usara el mismo directorio).
- `deleteAttachment` borra el original y `crops/{id}.jpg` (ignora si no existe). `Delete` del reporte ya hace `os.RemoveAll(attachmentDir)`, que incluye `crops/`.
- El derivado no se registra en SQLite; su existencia se resuelve con `os.Stat` en el endpoint de preview. Un backup de `DATA_DIR` lo incluye; un backup solo de la DB no.
- `down`/rollback: no aplica (no hay migración). Si se revierte el código, los `crops/` quedan huérfanos y pueden borrarse manualmente; no afectan la lectura del original.

### 5.4 APIs / Contratos

#### `GET /api/homes/{homeID}/workrequests`

Query params nuevos (todos opcionales):
| Param | Valores | Efecto |
|---|---|---|
| `converted` | `true` / `false` | `true` → `status = 'converted'`; `false` → `status IN ('reported','dismissed')`. Mutuamente excluyente con `status`. |
| `include` | `attachments` | Incluye `items[].attachments[]` (metadatos, ordenados por `id`). Sin este param, el campo se omite. |
| `status` | `reported` / `converted` / `dismissed` | Se conserva para MCP; no se usa desde la web. |
| `category` | `repair` / `improvement` / `maintenance` / `other` | Sin cambios. |

**Response 200** (ejemplo con `include=attachments&converted=false`):
```json
{
  "items": [{
    "id": 10,
    "home_id": 1,
    "title": "Filtración demo en el techo",
    "description": "Gotea sobre el cuarto principal.",
    "category": "repair",
    "priority": "high",
    "status": "reported",
    "reported_at": "2026-11-26",
    "maintenance_id": null,
    "converted_at": null,
    "attachment_count": 2,
    "attachments": [
      {
        "id": 7,
        "work_request_id": 10,
        "media_type": "image",
        "file_name": "demo-techo.jpg",
        "mime_type": "image/jpeg",
        "size_bytes": 3456789,
        "sha256": "",
        "created_at": "2026-11-26T10:00:00Z"
      },
      {
        "id": 8,
        "work_request_id": 10,
        "media_type": "video",
        "file_name": "demo-goteo.mp4",
        "mime_type": "video/mp4",
        "size_bytes": 2345678,
        "sha256": "",
        "created_at": "2026-11-26T10:01:00Z"
      }
    ],
    "created_at": "2026-11-26T10:00:00Z",
    "updated_at": "2026-11-26T10:00:00Z"
  }],
  "pending_count": 3,
  "open_count": 4,
  "converted_count": 2,
  "truncated": false
}
```
**Errores**: `400 invalid_filter` (status + converted, o `converted` no booleano), `400 invalid_include` (include distinto de `attachments`), `400 invalid_status`, `400 invalid_category`, `404 home_not_found`.

#### `POST /api/homes/{homeID}/workrequests/{workRequestID}/attachments`

Multipart:
| Parte | Obligatoria | Contenido |
|---|---|---|
| `file` | Sí | Original; allowlist actual (jpeg/png/webp/heic, mp4/webm/mov), ≤ 25 MB. |
| `media_type` | Sí | `image` o `video`; debe coincidir con la firma real. |
| `crop` | No | Solo para imágenes; JPEG 3:2 de 960×640 (rango 480–1920 × 320–1280, aspecto 1.5 ± 0.02), ≤ 2 MB. |

- Límite del body: `25 MB + 2 MB + 2 MB` de margen.
- Si `crop` es inválido o demasiado grande: se descarta, se guarda el original y se responde `201`; warning en log.
- Si `crop` viene con `media_type=video`: se ignora.
- **Response 201**: el objeto `Attachment` actual (sin campos nuevos).
- **Errores**: los existentes (`request_too_large`, `attachment_limit`, `invalid_file`, `404`).

#### `GET /api/homes/{homeID}/workrequests/{workRequestID}/attachments/{attachmentID}/preview`

- Autenticada; valida vivienda → reporte → adjunto.
- Si `crops/{attachmentID}.jpg` existe: `200`, `Content-Type: image/jpeg`, `Cache-Control: private, max-age=31536000, immutable`, `X-Content-Type-Options: nosniff`, cuerpo del derivado.
- Si no existe: `200`, sirve el original con su `MimeType` y el mismo `Cache-Control` (fallback). El adjunto es inmutable por ID; el derivado solo se escribe en la subida, no se regenera después.
- `404 attachment_not_found` si el adjunto no existe o no pertenece; `401` sin sesión.
- `http.ServeFile` mantiene soporte de Range.

#### `GET /api/homes/{homeID}/workrequests/{workRequestID}/attachments/{attachmentID}`

**Sin cambios.** Sigue sirviendo el original con `Content-Type`, `Content-Disposition` inline/attachment y Range. Es la fuente de verdad para el detalle y las descargas.

### 5.5 Dependencias

- **Internas**: `home.workrequest` (model/storage/service/handlers), `Tabs`, `Select`, `CardMenu`, `Icon`, `Toast`, i18n, `HomeWorkRequestTab`, `HomeWorkRequestAttachmentField`.
- **Externas**: ninguna nueva. Se usan `createImageBitmap`, `<img>`, `<canvas>`, `toBlob` y Pointer Events del navegador; Go stdlib (`image/jpeg`) para re-encodear el derivado.

---

## 6. Impacto en tools MCP

`./scripts/check-mcp-impact.sh --files internal/modules/home/workrequest/model.go internal/modules/home/workrequest/storage.go internal/modules/home/workrequest/service.go internal/modules/home/workrequest/handlers.go frontend/src/components/home/HomeWorkRequestTab.tsx frontend/src/components/home/HomeWorkRequestAttachmentField.tsx frontend/src/components/MediaCarousel.tsx frontend/src/utils/mediaCrop.ts frontend/src/api/homeWorkRequest.ts frontend/src/types/homeWorkRequest.ts` marca **10 tools** por dependencia de los archivos compartidos del módulo. No hay migración, así que **no** se dispara `shared.affects_all` y no se marcan las 76 tools.

| Tool | ¿Afectada? | Motivo / ruta de dependencia | Contrato |
|---|---|---|---|
| `home_work_request_list` | Solo recompilación | Depende de `service.go`/`storage.go`/`handlers.go`/`model.go`. El cliente MCP no envía `include` ni `converted` y su DTO ignora `open_count`/`converted_count`; los ítems siguen sin `attachments`. | Sin cambios |
| `home_work_request_get` | Solo recompilación | Depende del módulo; `Get` no cambia y el DTO no cambia. | Sin cambios |
| `home_work_request_create` | Solo recompilación | Depende del módulo; `Create` no cambia. | Sin cambios |
| `home_work_request_update` | Solo recompilación | Depende del módulo; `Update` no cambia. | Sin cambios |
| `home_work_request_convert` | Solo recompilación | Depende del módulo; `Convert` no cambia. | Sin cambios |
| `home_work_request_status` | Solo recompilación | Depende del módulo; `SetStatus` no cambia. | Sin cambios |
| `home_work_request_attachment_list` | Solo recompilación | Depende del módulo; `ListAttachments` no cambia y el crop no es un campo del DTO. | Sin cambios |
| `home_work_request_attachment_upload_link` | Solo recompilación | Depende del módulo; `MintUploadLink` no cambia. | Sin cambios |
| `home_work_request_attachment_add` | Solo recompilación | Depende del módulo; `AddEvidence` pasa `nil` como crop y no cambia su salida. | Sin cambios |
| `home_work_request_attachment_delete` | Solo recompilación | Depende del módulo; borra además el sidecar, sin cambiar la salida. | Sin cambios |

- **Ruta de dependencia**: tool → `internal/mcp/api/home_work_request.go` → HTTP → `handlers.go` → `service.go` → `storage.go` → tablas `home_work_requests` / `home_work_request_attachments`; el crop es un archivo, no una tabla ni un campo JSON.
- **Contrato**: `docs/mcp/tools/contracts.json` no se regenera; `docs/mcp/` no cambia; `internal/mcp/**` no se toca. El endpoint de preview y los parámetros `converted`/`include` son HTTP-only y no se exponen como tools.
- **Tests**: `go test ./internal/mcp/...` (incluye `TestToolContracts`) y `go test ./internal/api -run TestMCPBackendContract` deben quedar verdes; no se ejecuta `-update-contracts`.

**Validación subagente**: `explore` — sesión `ses_dd6d6dc20ffe1lZDfn7PwYtNNC` — veredicto: las 10 tools `home_work_request_*` se marcan solo por recompilación de dependencias compartidas del módulo (`handlers.go`, `service.go`, `storage.go`, `model.go`); el contrato no cambia porque no se tocan `internal/mcp/**`, descripciones, esquemas ni el DTO, no se agrega una columna ni un campo JSON, y no hay migración que dispare `shared.affects_all`. `contracts.json` y `crud-coverage.json` no cambian. `./scripts/check-mcp-impact.sh --files ...` devuelve exactamente esas 10 tools. La validación también confirmó que el endpoint de preview y los parámetros `converted`/`include` son HTTP-only y no se exponen como tools.

**Manifest**: `docs/mcp/tools/impact.json`
**Contrato**: `docs/mcp/tools/contracts.json`

### 6.1 Cobertura CRUD

**Sin entidades CRUD nuevas ni modificadas estructuralmente.** No hay migración, no se agregan columnas ni tablas y no se crean tools. La entidad `home_work_requests` y su evidencia (`home_work_request_attachments`) siguen cubiertas por las tools existentes (`home_work_request_*` y `home_work_request_attachment_*`); el recorte es un archivo derivado de presentación, no un campo de la entidad. No se modifica `docs/mcp/tools/crud-coverage.json`.

---

## 7. Criterios de Aceptación

### 7.1 Funcionales

- [x] `CA-WR-001`: Un reporte con 2 imágenes y 1 video muestra en su tarjeta un carrusel con 3 diapositivas, una a la vez, con flechas anterior/siguiente y contador `1 / 3`.
- [x] `CA-WR-002`: Un reporte sin adjuntos no renderiza carrusel, placeholder ni caja vacía; conserva su texto y «Adjuntos: 0».
- [x] `CA-WR-003`: Al subir una imagen desde el detalle, el navegador genera un JPEG 960×640 y lo envía como parte `crop`; el original se guarda sin cambios y `crops/{attachment_id}.jpg` existe en `DATA_DIR`.
- [x] `CA-WR-004`: El carrusel pide `GET …/attachments/{id}/preview` para imágenes; con derivado responde `image/jpeg`; el endpoint original `GET …/attachments/{id}` sigue devolviendo el original con su MIME y tamaño.
- [x] `CA-WR-005`: Una imagen sin derivado (histórica o cargada por MCP) se muestra con el original a través de `/preview` y `object-fit: cover` en la caja 3:2; no hay 404 visible ni tarjeta rota.
- [x] `CA-WR-006`: Un video se reproduce dentro de la tarjeta con controles nativos, `playsinline` y sin autoplay; al iniciar un video se pausa cualquier otro; al cambiar de diapositiva el video se detiene; solo hay un `<video>` montado por tarjeta.
- [x] `CA-WR-007`: Si `createImageCrop` falla (HEIC no soportado, error de decodificación, canvas nulo), la subida continúa con el original y no se muestra error al usuario; el preview cae al original.
- [x] `CA-WR-008`: Si el servidor descarta un `crop` inválido (no JPEG, > 2 MB, dimensiones/aspecto fuera de rango), la subida responde `201`, el original queda guardado y se registra un warning sin PII.
- [x] `CA-WR-009`: La pestaña «Sin convertir» es la inicial y lista `reported` + `dismissed`; «Convertidas» lista solo `converted`; los descartados muestran su badge «Descartado».
- [x] `CA-WR-010`: En viewports ≥ 640 px los contadores de las pestañas coinciden con las tarjetas (`open_count`, `converted_count`), salvo `truncated=true` (la lista se corta en 500 y el contador es el total real); por debajo de `sm` el componente compartido `Tabs` oculta el número pero mantiene la etiqueta. El resumen «Reportes pendientes» muestra `pending_count` y solo aparece en «Sin convertir».
- [x] `CA-WR-011`: La pestaña activa se refleja en `?reportTab=converted` y sobrevive a la recarga; «Sin convertir» no agrega el parámetro; cambiar de pestaña no llena el historial.
- [x] `CA-WR-012`: El filtro de categoría se combina con la pestaña; limpiarlo restaura la lista; el `Select` de estado ya no existe.
- [x] `CA-WR-013`: «Convertidas» vacía muestra «Sin reportes convertidos» y la acción «Ver sin convertir»; una categoría sin resultados muestra «Sin resultados» y «Quitar filtros»; no hay auto-cambio de pestaña.
- [x] `CA-WR-014`: El carrusel expone `role="group"`, `aria-roledescription`, `aria-label` con el título, diapositivas «Imagen N de M»/«Video N de M», `aria-live="polite"`, flechas con `aria-label` y contador `aria-hidden`.
- [x] `CA-WR-015`: Con el foco dentro del carrusel, las flechas del teclado cambian de diapositiva; el swipe horizontal funciona con 40 px de umbral, no secuestra el scroll vertical y no se activa sobre el video.
- [x] `CA-WR-016`: Las flechas y los botones miden al menos 44×44 px, tienen foco visible y contraste ≥ 3:1 sobre la imagen; el carrusel se ve legible en darkmode y lightmode.
- [x] `CA-WR-017`: Una tarjeta fuera de los 200 px del viewport no monta carrusel ni `<video>` (solo el contenedor 3:2); al entrar en viewport monta los medios y al salir desmonta el video, sin saltos de layout. El contenedor no se crea para reportes sin adjuntos.

### 7.2 No funcionales / reglas

- [x] `CA-ARCH-STACK`: No se agregan dependencias en `go.mod` ni `frontend/package.json`.
- [x] `CA-ARCH-IHOST`: No hay migración, decodificación de originales en el servidor, FFmpeg ni procesos nuevos.
- [x] `CA-UI-SELECT`: El filtro de categoría usa `Select`; `npm run check:ui` pasa.
- [x] `CA-UI-TABS`: Las pestañas usan `Tabs.tsx` con ícono y contador; no hay `role="tablist"` manual.
- [x] `CA-UI-I18N`: `npm run check:i18n` pasa; todas las claves nuevas existen en `es.json` y `en.json` con paridad.
- [x] `CA-UI-DARKMODE`: Carrusel, tabs, contadores, flechas y placeholders se verifican en oscuro y claro.
- [x] `CA-UI-GUARDRAIL`: `check:ui`, `check:i18n`, `check:numbers` y `npm run build` pasan.
- [x] `CA-UX-EMPTY`: Los cuatro estados vacíos (open global, open filtrado, converted, converted filtrado) son explicativos y ofrecen la acción correspondiente.
- [x] `CA-UX-LOADING`: Tabs y filtros permanecen visibles durante la carga; el botón de subida se deshabilita mientras procesa.
- [x] `CA-SEC-NO-PII`: Spec, tests, fixtures, capturas y logs usan solo datos sintéticos; no se commitean fotos/videos reales.
- [x] `CA-TEST-LOCAL`: `go build ./...`, `go test ./...`, `cd frontend && npm test`, `npm run check:ui`, `npm run check:i18n`, `npm run check:numbers` y `npm run build` pasan.
- [x] `CA-TEST-MCP-CONTRACT`: `go test ./internal/mcp/...` y `go test ./internal/api -run TestMCPBackendContract` pasan sin regenerar `contracts.json`.
- [x] `CA-TEST-GEO`: `frontend/tests/mediaCrop.test.ts` cubre los casos de `centerCropRect` (paisaje, retrato, exacto, inválido) y falla si se invierte el eje o se usa 16:10.
- [x] `CA-NF-001`: La lista con `include=attachments` no hace N+1: las consultas son de tamaño constante (existencia de vivienda, ítems, lotes de adjuntos de hasta 400 IDs y contadores agregados), nunca una por reporte.
- [x] `CA-NF-002`: 500 reportes con 3 adjuntos se listan en < 250 ms en el iHost con índices.
- [x] `CA-NF-003`: El servidor no decodifica la imagen original en ningún flujo; solo el derivado de ≤ 2 MB.
- [x] `CA-DELIV-WORKTREE`: Todo el trabajo se hizo en `/home/paulomcnally/github/p40la-ihost-spec-174`, rama `feature/SPEC-174`.
- [x] `CA-DELIV-COMMIT`: Commits `SPEC-174: ...`, sin `--no-verify`.
- [x] `CA-DELIV-MCP-IMPACT`: Sección 6 completa con las 10 tools y la validación de subagente.
- [x] `CA-DELIV-MCP-CRUD`: Sin entidades CRUD nuevas; `crud-coverage.json` no cambia y la sección 6.1 lo declara.

### 7.3 Testing

- **Unit tests Go** (`internal/modules/home/workrequest/service_test.go`):
  - `List` con `Converted=false` devuelve `reported` + `dismissed`; con `true` solo `converted`; `status` + `converted` → `invalid_filter`.
  - `OpenCount`/`ConvertedCount`/`PendingCount` con una mezcla de estados.
  - `List` con `IncludeAttachments` devuelve los adjuntos de cada reporte ordenados; sin el flag, `Attachments` queda nil.
  - `AddAttachment` con crop válido guarda el original y `crops/{id}.jpg`; el original no cambia (comparar hash/tamaño).
  - `AddAttachment` sin crop guarda solo el original; `PreviewPath` devuelve el original.
  - Crop inválido (texto, PNG, > 2 MB, dimensiones/aspecto incorrectos) se descarta, la fila se crea y el original se guarda.
  - `DeleteAttachment` borra original y crop; `Delete` del reporte borra el directorio completo.
  - `PreviewPath` valida pertenencia (otra vivienda/reporte → `ErrAttachmentNotFound`).
- **Handler tests** (`handlers_test.go`): query params de lista (`converted`, `include`, combinaciones inválidas), `preview` 200/404/401, `Content-Type` del crop y del original, upload multipart con y sin `crop`.
- **Frontend** (`frontend/tests/mediaCrop.test.ts`, `node --test`):
  - `centerCropRect(1600, 1000, 1.5)` → `{sx: 50, sy: 0, sw: 1500, sh: 1000}`.
  - `centerCropRect(3000, 4000, 1.5)` → `{sx: 0, sy: 1000, sw: 3000, sh: 2000}`.
  - `centerCropRect(4000, 3000, 1.5)` → `{sx: 0, sy: 166.666…, sw: 4000, sh: 2666.666…}`.
  - `centerCropRect(1500, 1000, 1.5)` → rectángulo completo.
  - `centerCropRect(0, 0, 1.5)` → ceros; sin `NaN`.
  - El helper usa 3:2 (no 16:10): un caso 1920×1080 da `sx = 150`, `sw = 1620`.
- **Build/guardrails**: `npm run check:ui`, `check:i18n`, `check:numbers`, `npm run build`, `go build ./...`, `go test ./...`.
- **QA manual** (sección 7.4).
- **MCP**: `go test ./internal/mcp/...` y `go test ./internal/api -run TestMCPBackendContract`.

### 7.4 Batería de QA (obligatoria)

**Entorno**: server aislado con `PORT=8088 + 74 % 100 = 8162`, `DATA_DIR=/tmp/p40la-qa-SPEC-174-data`, usuario de prueba de `./scripts/create-test-user.sh` (credenciales por defecto del script, no se escriben en la spec), DB sintética. Nunca `data/app.db`. Detener con el PID propio.

**Datos sintéticos**: una casa `Casa Demo`, cuatro reportes `Reporte Demo A/B/C/D`; imágenes generadas localmente (PIL o similar) con cuadrantes de color y borde magenta, sin fotos reales:
- `demo-portrait-3x4.jpg` (3024×4032)
- `demo-landscape-4x3.jpg` (4032×3024)
- `demo-wide-16x9.jpg` (1920×1080)
- `demo-video.mp4` (≤ 5 s, sin audio o con audio sintético)
- Un adjunto legacy sin `crops/` (insertar la fila y el archivo original, o subir por MCP con `attachment_upload_link`).

**Matriz mínima**:
| # | Caso | Qué valida |
|---|---|---|
| 1 | Reporte A: 2 imágenes + 1 video | Carrusel, contador, flechas, orden |
| 2 | Reporte B: sin adjuntos | No hay área de preview |
| 3 | Reporte C convertido con 1 imagen | Aparece en «Convertidas»; carrusel |
| 4 | Reporte D descartado con 1 imagen | Aparece en «Sin convertir» con badge «Descartado» |
| 5 | Subir retrato 3:4 | `crops/{id}.jpg` 960×640; original intacto; preview `image/jpeg` |
| 6 | Subir paisaje 4:3 y 16:9 | Recorte centrado correcto; sin bandas |
| 7 | Adjunto legacy/MCP sin crop | `/preview` devuelve el original; la tarjeta lo muestra |
| 8 | Video | Reproducción inline, un solo video a la vez, pausa al cambiar |
| 9 | Tabs | Default open; converted filtra; contadores; URL; recarga |
| 10 | Categoría | Combina con tab; empty filtrado; «Quitar filtros» |
| 11 | Empty converted | Texto y «Ver sin convertir» |
| 12 | 320/360/390/430 px | Sin overflow horizontal; flechas y contador dentro |
| 13 | Dark/light | Legibilidad y contraste |
| 14 | Teclado + lector | Flechas, etiquetas, `aria-live`, foco visible |
| 15 | HEIC por MCP en Chrome | Placeholder sin romper la tarjeta; en Safari (si disponible) se ve |

**Evidencia**: tabla caso → resultado → captura/valores; un solo FAIL bloquea el pase a Security.

---

## 8. Plan de Implementación

### 8.1 Fases

| Fase | Descripción | Estimación | Dependencias |
|---|---|---|---|
| 1 | `mediaCrop.ts` + `mediaCrop.test.ts`; `npm test` | 0.5 día | Ninguna |
| 2 | Backend: `Filter`/`List`, `StatusCounts`, batch de adjuntos, query params y tests | 1 día | Ninguna |
| 3 | Backend: `crop` opcional, validación/re-encode, sidecar, preview endpoint, borrado y tests | 1 día | Fase 2 |
| 4 | API client + tipos + `HomeWorkRequestAttachmentField` (subida con crop) | 0.5 día | Fases 1, 3 |
| 5 | `MediaCarousel.tsx` + integración en la tarjeta | 1 día | Fase 4 |
| 6 | Tabs, URL, contadores, eliminación del Select de estado, empty states | 0.5 día | Fase 2 |
| 7 | i18n es/en + build + guardrails + QA manual | 1 día | Fases 5, 6 |
| 8 | Documento de handoff a QA; sin merge/push/release | — | Fase 7 |

### 8.2 Milestones

1. **MVP**: carrusel con imágenes (crop + fallback) y video, sin tabs.
2. **V1.0**: tabs/contadores/URL/empty states, accesibilidad, tests y QA completo.

### 8.3 Archivos que el Developer debe tocar

- `internal/modules/home/workrequest/model.go`
- `internal/modules/home/workrequest/storage.go`
- `internal/modules/home/workrequest/service.go`
- `internal/modules/home/workrequest/handlers.go`
- `internal/modules/home/workrequest/service_test.go`
- `internal/modules/home/workrequest/handlers_test.go`
- `frontend/src/utils/mediaCrop.ts` (nuevo)
- `frontend/tests/mediaCrop.test.ts` (nuevo)
- `frontend/src/components/MediaCarousel.tsx` (nuevo)
- `frontend/src/components/home/HomeWorkRequestCard.tsx` (nuevo)
- `frontend/src/components/home/HomeWorkRequestTab.tsx`
- `frontend/src/components/home/HomeWorkRequestAttachmentField.tsx`
- `frontend/src/api/homeWorkRequest.ts`
- `frontend/src/types/homeWorkRequest.ts`
- `frontend/public/i18n/es.json`
- `frontend/public/i18n/en.json`
- `docs/specs/SPEC-174-carrusel-adjuntos-filtros-reportes-vivienda.md` (marcar criterios al cerrar)

**No tocar**: `internal/mcp/**`, `internal/api/routes.go`, `internal/api/handlers.go`, `internal/models/**`, `internal/services/**`, `internal/storage/**`, `migrations/**`, `docs/mcp/**`, `HomeWorkRequestShowPage.tsx`, `HomeWorkRequestFormPage.tsx`.

### 8.4 Comandos de verificación esperados

```bash
cd /home/paulomcnally/github/p40la-ihost-spec-174
go build ./...
go test ./...
cd frontend
npm test
npm run check:ui
npm run check:i18n
npm run check:numbers
npm run build
cd ..
go test ./internal/mcp/...
go test ./internal/api -run TestMCPBackendContract
./scripts/check-mcp-impact.sh --staged --gate
```

---

## 9. Riesgos y Mitigaciones

| Riesgo | Probabilidad | Impacto | Mitigación |
|---|---|---|---|
| El canvas del cliente falla en un navegador/dispositivo y la evidencia sube sin crop | Media | Bajo | `createImageCrop` devuelve `null` sin lanzar; la subida continúa; `/preview` sirve el original; QA cubre HEIC y fotos grandes |
| Evidencia histórica/MCP sin derivado descarga originales pesados en la lista | Alta | Medio | Solo se monta la diapositiva activa y `loading="lazy"`; el fallback es visualmente correcto; backfill queda como P2 |
| Un crop inválido bloquea la subida | Baja | Alto | ADR-006: el servidor descarta el crop y guarda el original con `201`; warning en log |
| El recorte 3:2 corta parte de la evidencia | Media | Bajo | Es una vista previa; el detalle y el endpoint original conservan la imagen completa; se documenta en la UI |
| El carrusel anida botones/video dentro del `<button>` de la tarjeta (HTML inválido) | Media | Medio | El carrusel es un hermano del botón de texto, no un hijo; QA verifica que ambos son interactivos |
| Muchos `<video>` montados o autoplay degradan el iHost/móvil | Media | Alto | Solo la diapositiva activa monta `<video>`, `preload="none"`, sin autoplay y pausa global al reproducir otro |
| Una vivienda con cientos de reportes monta cientos de carruseles/videos y agota el límite de WebMediaPlayers de Chromium | Media | Alto | REQ-019: montaje por visibilidad con `IntersectionObserver` (200 px); fuera de vista solo un contenedor 3:2 sin medios |
| La pestaña «Sin convertir» incluye descartados y confunde | Media | Bajo | Badge «Descartado» visible; resumen de pendientes separado; supuesto documentado (ADR-004) |
| El `Select` de estado eliminado oculta un caso de uso | Baja | Medio | Los descartados siguen visibles en la pestaña inicial; si el usuario pide separarlos, se evalúa una tercera pestaña |
| Los contadores de las tabs se ocultan en móvil (componente `Tabs`) | Media | Bajo | El label de la pestaña sigue visible; el resumen de pendientes muestra el conteo en «Sin convertir»; no se modifica el componente compartido |
| El endpoint de preview cae al original y el navegador no soporta HEIC | Baja | Medio | Placeholder con ícono y nombre; Safari muestra HEIC; se documenta la limitación |
| El listado con adjuntos hace N+1 | Baja | Alto | Consulta batch por `IN` en lotes de 400 y test de servicio; `CA-NF-001` |
| La rama se desfasa de `main` durante el desarrollo paralelo | Media | Bajo | Worktree propio; antes del merge, `git fetch origin main` y `merge-base --is-ancestor` (DevOps) |

### 9.1 Supuestos y preguntas abiertas

1. **Supuesto (producto)**: «Sin convertir» incluye `reported` + `dismissed` para no ocultar registros; los descartados se distinguen por badge. Si el usuario prefiere que la pestaña inicial sea solo `reported`, se cambia el filtro y se agrega una tercera pestaña en una spec futura. **Validar con el usuario en QA.**
2. **Supuesto (UX)**: el retorno desde el detalle vuelve a la pestaña inicial «Sin convertir», porque `BACK_ROUTES` es estático. Persistir la pestaña interior requeriría estado de navegación adicional; se documenta como limitación menor.
3. **Supuesto (técnico)**: el navegador que sube la evidencia puede decodificar el formato de la imagen; si no (HEIC en Chrome, foto corrupta), se usa el original. La vista previa del detalle no cambia.
4. **Abierta (no bloqueante)**: si QA confirma que el recorte 3:2 oculta demasiado en algún caso, se evalúa 4:3 en una spec posterior; no se cambia el contrato en esta.
5. **Abierta (no bloqueante)**: el poster de video y el backfill de crops quedan como P2 (REQ-016/017).

---

## 10. Notas y Referencias

- Reglas aplicadas: `docs/rules/00-index.md`, `10-architecture.md`, `20-ui.md`, `30-ux.md`, `50-security.md`, `60-testing.md`, `70-delivery.md`.
- Specs previas: SPEC-164 (reportes de vivienda y evidencia), SPEC-165 (tools MCP de reportes), SPEC-167/168 (fotos de casas/autos y recorte en cliente), SPEC-173 (menú contextual del detalle).
- Código: `internal/modules/home/workrequest/{model,storage,service,handlers}.go`; `frontend/src/components/home/HomeWorkRequestTab.tsx`; `HomeWorkRequestAttachmentField.tsx`; `frontend/src/components/Tabs.tsx`; `frontend/src/components/CardMenu.tsx`; `frontend/src/utils/photoCrop.ts` (precedente de geometría pura).
- Estándares: W3C APG Carousel (<https://www.w3.org/WAI/ARIA/apg/patterns/carousel/>); APG Tabs (<https://www.w3.org/WAI/ARIA/apg/patterns/tabs/>); MDN `<video>` (<https://developer.mozilla.org/en-US/docs/Web/HTML/Reference/Elements/video>); WebKit iOS video policies (<https://webkit.org/blog/6784/new-video-policies-for-ios/>); Chromium WebMediaPlayers (<https://groups.google.com/a/chromium.org/g/feature-media-reviews/c/ej_x3Ovqltw>); web.dev LCP/lazy (<https://web.dev/articles/optimize-lcp>, <https://web.dev/articles/browser-level-image-lazy-loading>); NN/g tabs (<https://www.nngroup.com/articles/tabs-used-right/>); Go image memory (<https://pkg.go.dev/image>); EXIF en Go (<https://github.com/golang/go/issues/4341>); HEIC en navegadores (<https://caniuse.com/heif>).
- Issue raíz del pipeline: AGE-40 (`9a9138d6-545b-4da3-bda5-d2964c2ea507`).
- Issue de esta tarea: AGE-62 (`72c970e0-67cc-46d3-a6bb-a48c2fd7638e`).

---

## 11. Historial de Cambios

| Fecha | Autor | Descripción |
|-------|-------|-------------|
| 2026-11-29 | Arquitecto de Specs (Paperclip) | Creación inicial de la especificación: carrusel con crop en cliente y fallback de preview, video sin autoplay, tabs por conversión y contadores. |
| 2026-11-29 | Arquitecto de Specs (Paperclip) | Investigación de código (`explore`, sesión `ses_dd6d6dc20ffe1lZDfn7PwYtNNC`) y de estándares web (`general`, sesión `ses_dd6d6dc1cffeaUCkHfKiRGvcim`) integrada; se agregó montaje por visibilidad (REQ-019) y la enmienda explícita a la decisión de SPEC-164 sobre thumbnails. Issue #177 creado; estado `pending_execution`; handoff al Developer. |
| 2026-11-29 | Developer (Paperclip) | Implementación completa en `feature/SPEC-174`: backend (filtros `converted`/`include`, contadores, crop validado y preview con fallback) y frontend (carrusel accesible sin autoplay, montaje por visibilidad, tabs por conversión, estados vacíos e i18n). Tests Go y frontend agregados; guardrails y build verdes. Sin merge, push ni release. |
| 2026-11-29 | DevOps (Paperclip) | QA (AGE-64) PASS y Security (AGE-65) APROBADO; criterios de aceptación marcados con la evidencia de QA; estado `pending_release`; listo para merge y release. |
| 2026-11-29 | DevOps (Paperclip) | Merge `f1737e22` a `main`; app `v0.5.31` publicada (workflow [46317703591](https://github.com/paulomcnally/p40la-ihost/actions/runs/46317703591)), bump `195f0e10`; estado `released`; issue #177 cerrado; worktree y rama limpiados. |
