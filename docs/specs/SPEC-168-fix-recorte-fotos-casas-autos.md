---
title: "Corregir recorte de fotos de casas y autos (fondo negro)"
id: "SPEC-168"
status: "released"
author: "Arquitecto de Specs (opencode)"
created: "2026-11-29"
updated: "2026-11-29"
github_issue: 171
release: "2026-11-29: app v0.5.27 (workflow 46238035264), merge 9bbfd45e, bump f0a2d3a5, issue #171 cerrado"
---

# Corregir recorte de fotos de casas y autos (fondo negro)

**ID**: SPEC-168  
**Estado**: released  
**Autor**: Arquitecto de Specs (opencode)  
**Release**: 2026-11-29 — app `v0.5.27` (workflow `46238035264`); merge `9bbfd45e`; bump `f0a2d3a5`; issue #171 cerrado  
**Creado**: 2026-11-29  
**Actualizado**: 2026-11-29

---

## 1. Resumen Ejecutivo

SPEC-167 incorporó la foto de casas y autos con recorte en el cliente (16:10), subida del recorte y banner en las cards. El usuario reporta que, después de recortar una foto de casa, aparece una banda de fondo negro a un costado aunque el visor del recorte muestre la imagen completa. La investigación encontró la causa exacta: en `PhotoCropModal.tsx` el rectángulo fuente que se pasa a `ctx.drawImage` tiene **invertido el signo del término de centrado** (`-((displayWidth - viewport.width) / 2 + offset.x) / scale` en lugar de `((displayWidth - viewport.width) / 2 - offset.x) / scale`). Cuando la imagen no coincide exactamente con 16:10 —o en cuanto se aplica zoom— el rectángulo fuente empieza en coordenadas negativas, el navegador lo recorta y la zona del canvas que queda sin cubrir se exporta como **negro** al codificar JPEG (el JPEG no tiene canal alfa y el navegador compone sobre negro). El visor previo se ve correcto porque posiciona la imagen con otra fórmula; solo el archivo exportado sale con la banda.

El defecto está en un componente compartido (`PhotoCropModal` se usa desde `PhotoField` en `HomeFormPage` y `AutoFormPage`, ambos con la misma relación 16:10 y la misma salida de 1200 px), por lo que **afecta a casas y a autos**. No es un problema del backend, del almacenamiento ni del render de las cards: el JPEG que se guarda ya viene con la banda.

El resultado esperado es que el recorte guardado sea exactamente el que muestra el visor, sin bandas, y que una prueba de regresión determinística impida que el error vuelva. El cambio es exclusivamente frontend, sin dependencias nuevas ni migraciones; el impacto en el iHost es nulo porque no se ejecuta nada nuevo en el servidor.

---

## 2. Cumplimiento de reglas

| Regla | Cómo la cumple la spec | Criterio |
|---|---|---|
| `ARCH-STACK` | El cambio queda en React + TypeScript dentro de `frontend/src`; no se agregan librerías ni se cambia el stack | `CA-ARCH-STACK` |
| `ARCH-FOLDERS` | Helper puro en `frontend/src/utils/photoCrop.ts`; test en `frontend/tests/photoCrop.test.ts` | `CA-ARCH-FOLDERS` |
| `ARCH-IHOST` | Sin cambios de runtime, memoria ni CPU del iHost: el recorte sigue siendo 100 % cliente | `CA-ARCH-IHOST` |
| `UI-SELECT` | N/A: no se agregan selectores | — |
| `UI-NUMBER-INPUT` | N/A: no se agregan campos numéricos; el `input[type=range]` del zoom no es un campo de formulario | — |
| `UI-INPUT-TOKENS` | N/A: no se agregan inputs ni se cambian colores; el modal conserva `bg-card`, `text-text` y `border-border` | — |
| `UI-DARKMODE` | El modal existente se revalida en darkmode con la misma captura sintética; no se introducen colores nuevos | `CA-UI-DARKMODE` |
| `UI-I18N` | No se agregan claves: el error de recorte reutiliza `photo.invalid`; `check:i18n` sigue pasando | `CA-UI-I18N` |
| `UI-TOGGLE` | N/A: no hay booleanos nuevos | — |
| `UI-LIST-PATTERN` | N/A: no se tocan listados; las cards ya renderizan la foto con `EntityPhoto` | — |
| `UI-CREATE-MENU` | N/A: no se agregan altas ni acciones de header | — |
| `UI-EDIT-LABEL` | N/A: no se agregan acciones de edición | — |
| `UI-TABS` | N/A: no se tocan tabs | — |
| `UI-STYLE` | El modal conserva el patrón iOS (`rounded-ios`, `shadow-ios`, tokens) sin cambios visuales | `CA-UI-STYLE` |
| `UI-GUARDRAIL` | `check:ui` sigue corriendo en build y pre-commit; no cubre geometría de canvas, por eso se agregan tests propios | `CA-UI-GUARDRAIL` |
| `UX-BACK` | N/A: no se agregan rutas ni páginas | — |
| `UX-MODAL` | El modal de recorte conserva overlay bloqueante (`z-[70]`), sin cierre por click fuera, con X y Cancelar visibles en todos los estados | `CA-UX-MODAL` |
| `UX-MODAL-CONFIRM` | N/A: el modal no pide confirmación por palabra | — |
| `UX-DETAIL-ACTIONS` | N/A: no se tocan detalles | — |
| `UX-DETAIL-READONLY` | N/A: no se tocan detalles | — |
| `UX-PREREQ` | N/A: la foto no tiene prerrequisitos de otra entidad | — |
| `UX-EMPTY` | N/A: el estado sin foto ya muestra el botón de subida; no cambia | — |
| `UX-LOADING` | Mientras se genera el recorte, «Usar recorte» se deshabilita y muestra `app.saving` | `CA-UX-LOADING` |
| `UX-FEEDBACK` | Si la geometría no se puede validar, se muestra `photo.invalid` y **no** se entrega un archivo con banda; el guardado conserva el toast existente | `CA-UX-FEEDBACK` |
| `UX-FORMS` | El modal mantiene dos acciones: Cancelar y Usar recorte | `CA-UX-FORMS` |
| `DATA-SQLITE` | N/A: no se toca SQLite | — |
| `DATA-MIGRATIONS` | N/A: no hay migración; el esquema y `photo_updated_at` quedan intactos | — |
| `DATA-NO-DROP` | N/A en código; QA usa una DB sintética en `/tmp` y nunca `data/app.db` | `CA-DATA-NO-DROP` |
| `DATA-PRODCOPY` | N/A: no hay lectura ni escritura de datos de producción; el bug es de geometría de imagen | — |
| `DATA-PROTECTED-SCHEMA` | N/A: no se toca el esquema protegido | — |
| `SEC-NO-PII` | Spec, issue, capturas y fixtures usan solo imágenes y datos sintéticos `demo-*` | `CA-SEC-NO-PII` |
| `SEC-SYNTHETIC` | Las imágenes de prueba se generan con PIL y colores planos; casas/autos `Demo` | `CA-SEC-SYNTHETIC` |
| `SEC-COMMIT` | `git diff --cached` revisado: sin PII, secretos, DBs, PDFs ni exports | `CA-SEC-COMMIT` |
| `SEC-LOGS` | Las capturas de QA son de datos sintéticos y no incluyen datos del usuario | `CA-SEC-LOGS` |
| `SEC-HOOKS` | Hooks instalados; commit sin `--no-verify` | `CA-SEC-HOOKS` |
| `TEST-LOCAL` | `go build ./...`, `go test ./...`, `node --test`, `npm run build` y guardrails de UI verdes antes del commit | `CA-TEST-LOCAL` |
| `TEST-SERVER` | `./scripts/check-server.sh` antes de avisar a QA/usuario | `CA-TEST-SERVER` |
| `TEST-KILLALL` | QA detiene su server con el PID propio; si hiciera falta, `killall`, nunca `pkill` | `CA-TEST-KILLALL` |
| `TEST-TESTUSER` | QA autentica con `./scripts/create-test-user.sh` y datos sintéticos | `CA-TEST-TESTUSER` |
| `TEST-USER-FLOW` | La spec no se cierra sin la batería de QA y la validación final del usuario | `CA-TEST-USER-FLOW` |
| `TEST-CHECKLIST` | El checklist pre-release se completa en QA/Security con los guardrails de UI y el diff revisado | `CA-TEST-CHECKLIST` |
| `TEST-MCP-CONTRACT` | N/A: no se toca MCP ni el contrato; igualmente `go test ./internal/mcp/...` queda verde en el gate | — |
| `DELIV-WORKTREE` | Todo el trabajo ocurre en `/home/paulomcnally/github/p40la-ihost-spec-168` (`feature/SPEC-168`) | `CA-DELIV-WORKTREE` |
| `DELIV-COMMIT` | Mensajes `SPEC-168: ...` | `CA-DELIV-COMMIT` |
| `DELIV-CONFIRM` | Merge y push solo con la confirmación del flujo; el push de la rama lo autoriza el modo `develop` | `CA-DELIV-CONFIRM` |
| `DELIV-HOOKS` | `./scripts/install-hooks.sh` al crear el worktree; sin `--no-verify` | `CA-DELIV-HOOKS` |
| `DELIV-LABELS` | Issue de GitHub con `spec/draft` → `spec/pending-execution` al terminar la spec | `CA-DELIV-LABELS` |
| `DELIV-MCP-IMPACT` | Sección `## Impacto en tools MCP` completa: ninguna tool afectada, con motivo y contrato sin cambios | `CA-MCP-IMPACT` |
| `DELIV-MCP-IMPACT-SUBAGENT` | `Validación subagente:` registrada con agente, sesión y veredicto | `CA-MCP-IMPACT-SUBAGENT` |
| `DELIV-MCP-CRUD` | N/A: no se crean ni modifican entidades CRUD ni migraciones; `crud-coverage.json` no cambia | — |
| `DELIV-MCP-DOCS` | N/A: no hay tools ni documentación MCP que actualizar | — |

---

## 3. Requerimientos

### 3.1 Requerimientos Funcionales (P0 - Obligatorios)

1. **REQ-001 — Corregir la geometría del recorte.** En `frontend/src/components/PhotoCropModal.tsx`, el rectángulo fuente del canvas debe calcularse como:
   ```
   sx = ((displayWidth  - viewport.width)  / 2 - offset.x) / scale
   sy = ((displayHeight - viewport.height) / 2 - offset.y) / scale
   sw = viewport.width  / scale
   sh = viewport.height / scale
   ```
   La fórmula actual (`-((displayWidth - viewport.width) / 2 + offset.x) / scale`) invierte el término de centrado y produce `sx < 0` / `sy < 0`, que el navegador recorta dejando el resto del destino transparente; al exportar JPEG ese transparente se compone sobre negro. El arrastre (`offset`) y el cálculo de `scale`/`maxX`/`maxY` ya son correctos y **no** se cambian.

2. **REQ-002 — Una sola fuente de verdad para preview y export.** Extraer la geometría a `frontend/src/utils/photoCrop.ts` con funciones puras y usarlas desde `PhotoCropModal` tanto para posicionar la imagen en el visor como para calcular el rectángulo fuente del canvas. Prohibido duplicar la fórmula en el componente. API mínima:
   ```ts
   export type CropGeometryInput = {
     imageWidth: number; imageHeight: number
     viewportWidth: number; viewportHeight: number
     zoom: number; offsetX: number; offsetY: number
   }
   export type CropGeometry = {
     scale: number; displayWidth: number; displayHeight: number
     maxOffsetX: number; maxOffsetY: number; offsetX: number; offsetY: number
     sx: number; sy: number; sw: number; sh: number
   }
   export function computeCropGeometry(input: CropGeometryInput): CropGeometry
   export function isCropRectWithinImage(geometry: CropGeometry, imageWidth: number, imageHeight: number, tolerancePx?: number): boolean
   export function clampCropRectToImage(geometry: CropGeometry, imageWidth: number, imageHeight: number): { sx: number; sy: number; sw: number; sh: number }
   ```
   El helper devuelve `scale = max(viewportWidth/imageWidth, viewportHeight/imageHeight) * max(1, zoom)` (cover), es decir, píxeles de pantalla por píxel de imagen; clampea el offset a `±maxOffset` y calcula `sx/sy` según REQ-001. Esta es la escala que usan el visor y los valores numéricos de REQ-006: por ejemplo, 3000×4000 en un viewport 400×250 da `scale = 0.1333…`, `sy = 1062.5` y `sh = 1875`. La forma invertida (`max(imageWidth/viewportWidth, …)`) daría un `sh` de ~20 px y contradiría CA-REQ-001. Debe ser determinístico y no depender del DOM.

3. **REQ-003 — Invariante y defensa en profundidad.** Con la geometría correcta, el rectángulo fuente siempre cumple `0 ≤ sx`, `sx + sw ≤ imageWidth`, `0 ≤ sy`, `sy + sh ≤ imageHeight`. Antes de dibujar, el modal debe:
   - validar el rectángulo con `isCropRectWithinImage(..., 0.5)`;
   - si la desviación es mayor a 0.5 px, **no exportar**: mostrar `photo.invalid` y dejar el modal abierto (no entregar un archivo con banda);
   - si la desviación es subpíxel (≤ 0.5 px), clampear con `clampCropRectToImage` y dibujar el rectángulo clampeado estirándolo al destino completo, de modo que el canvas quede siempre cubierto.
   No se debe “rellenar” el canvas con un color para tapar el problema: el objetivo es que no exista zona sin cubrir.

4. **REQ-004 — Ambos flujos, sin duplicar lógica.** El fix aplica a casas y autos porque ambos usan `PhotoField` → `PhotoCropModal` con `aspect = 16/10` por defecto. No se crean variantes por entidad ni se toca `PhotoField` salvo que sea imprescindible. La spec debe documentar el resultado de la verificación en ambos flujos (el defecto **sí** afecta a autos).

5. **REQ-005 — Conservar el contrato de SPEC-167.** Se mantiene: relación 16:10, ancho de salida 1200 px (`canvas.height = round(1200 / aspect)` = 750), JPEG calidad 0.9, solo se sube el recorte (el original nunca se persiste), endpoints `POST/GET/DELETE /api/homes/{id}/photo` y `/api/autos/{id}/photo` sin cambios, validaciones del servidor (JPEG/PNG, 8 MB, 2400 px, re-encode) sin cambios, `photo_updated_at` y el versionado de URL sin cambios.

6. **REQ-006 — Pruebas de regresión determinísticas.** Agregar `frontend/tests/photoCrop.test.ts` ejecutable con `node --test` (patrón existente del repo, Node 24 ejecuta TypeScript nativo). Debe cubrir, como mínimo:
   - caso exacto 16:10 (sin recorte adicional) → `sx = sy = 0`;
   - paisaje 4:3 (4000×3000) en viewport 400×250, zoom 1, offset 0 → `sy = 250`, `sh = 2500` (con la fórmula vieja daba `-250`, 10 % de banda);
   - retrato 3:4 (3000×4000) en viewport 400×250, zoom 1, offset 0 → `sy = 1062.5`, `sh = 1875` (con la fórmula vieja daba `-1062.5`, 56.7 % de banda);
   - paisaje 16:9 (1920×1080) en viewport 400×250, zoom 1, offset 0 → `sx = 96`, `sw = 1728` (con la fórmula vieja daba `-96`, 5.6 % de banda);
   - zoom 1.5 y 3 sobre una imagen 16:10 → rectángulo centrado e invariante;
   - offsets en los cuatro extremos (`±maxOffsetX`, `±maxOffsetY`) → `sx`/`sy` exactamente en `0` o en `imageSize - sourceSize`;
   - barrido de propiedades (matriz de al menos 5 relaciones de aspecto × 3 zooms × 9 posiciones × 2 viewports) que verifique la invariante de REQ-003 en todos los casos;
   - prueba de que el punto central del visor mapea al centro de la imagen cuando `offset = 0` (detecta cualquier inversión de signo).

7. **REQ-007 — Batería amplia de QA y evidencia.** Ejecutar la matriz de QA de la sección 7.4 en **ambos** flujos, con imágenes sintéticas de distinta relación de aspecto, zoom, posición y guardado/visualización, verificando por píxeles que el JPEG guardado no contiene bandas negras. Documentar cada caso con PASS/FAIL y adjuntar el resultado del chequeo de píxeles. El defecto no puede considerarse corregido solo con que “compile”.

### 3.2 Requerimientos Funcionales (P1 - Importantes)

1. **REQ-008 — Script de test del frontend.** Agregar `"test": "node --test \"tests/*.test.ts\""` a `frontend/package.json` para que la suite de utilidades (incluida la nueva) se corra con un comando estándar. No agrega dependencias. *(Corregido durante la implementación: en Node 24.15 pasar el directorio `tests/` a `--test` falla con `MODULE_NOT_FOUND`; el glob explícito descubre los 5 archivos y los 66 tests.)*
2. **REQ-009 — Sin cambios de UX visibles.** Mantener el rango de zoom 1–3, el arrastre, el hint, el título y las acciones del modal. No se agregan controles, pasos ni mensajes nuevos; el único cambio perceptible debe ser que la foto guardada coincide con el visor.

### 3.3 Requerimientos Funcionales (P2 - Deseables)

1. **REQ-010 — Endurecer orientación EXIF (solo si QA lo demuestra necesario).** Si la batería de QA detecta bandas con fotos de celular que llevan orientación EXIF en algún navegador objetivo, normalizar el origen con `createImageBitmap(file)` (orientación por defecto `from-image`, sin pasar el parámetro explícito) y usar el bitmap en `drawImage`, con fallback al `<img>` actual si la promesa rechaza. En navegadores actuales `naturalWidth/Height` y `drawImage` ya respetan EXIF de forma consistente, por lo que **no** se incluye por defecto: se documenta como riesgo residual y se decide con evidencia de QA.

### 3.4 Requerimientos No Funcionales

- **Rendimiento**: el recorte debe completarse sin bloqueos perceptibles; el canvas de salida sigue siendo 1200×750 y no se agregan pasadas extra sobre la imagen.
- **Memoria**: no se retienen blobs ni object URLs adicionales; se conserva la revocación actual (`URL.revokeObjectURL`).
- **Dependencias**: cero dependencias nuevas (ni npm ni Go).
- **Backend**: cero cambios en Go, SQLite, migraciones, endpoints o contrato MCP.
- **iHost**: sin impacto de CPU/RAM en el dispositivo; el trabajo ocurre en el navegador del usuario.
- **Seguridad**: fixtures e imágenes de prueba sintéticas; sin PII ni fotos reales.
- **Compatibilidad**: Chrome/Edge/Firefox/Safari actuales y móviles; el fix es aritmética estándar, no usa APIs nuevas.

---

## 4. Investigación y Decisiones Técnicas

### 4.1 Contexto investigado

**Código actual (main `7bb170b0`, release SPEC-167 `v0.5.26`).**

- `frontend/src/components/PhotoCropModal.tsx:100-115`: cálculo del rectángulo fuente y `ctx.drawImage`.
- `frontend/src/components/PhotoCropModal.tsx:48-55,163-169`: `scale`, `displayWidth/Height`, `maxX/maxY` y posicionamiento del `<img>` en el visor.
- `frontend/src/components/PhotoField.tsx:8,88-98`: `aspect = 16 / 10` por defecto; abre el modal y entrega el archivo recortado.
- `frontend/src/pages/HomeFormPage.tsx:134` y `frontend/src/pages/AutoFormPage.tsx:148`: ambos formularios usan `PhotoField` sin `aspect` propio → mismo 16:10.
- `frontend/src/components/EntityPhoto.tsx:27-35`: cards/detalle muestran el JPEG con `object-cover`; si el archivo ya trae banda, se ve.
- `internal/services/photo.go:64-124`: el servidor solo valida y re-codifica; no recorta ni puede “arreglar” una banda ya horneada.
- `internal/api/photo_handlers.go`: endpoints y respuestas sin relación con la geometría del recorte.

**Causa raíz demostrada.** El visor posiciona la imagen con `left = (viewport.width - displayWidth)/2 + offset.x`. Invirtiendo ese mapeo, el píxel fuente del borde izquierdo visible es `((displayWidth - viewport.width)/2 - offset.x)/scale`. El código actual niega todo el paréntesis, con lo que el término de centrado cambia de signo:

```ts
// actual (incorrecto)
const sourceX = -((displayWidth - viewport.width) / 2 + offset.x) / scale
// correcto
const sourceX = ((displayWidth - viewport.width) / 2 - offset.x) / scale
```

Cuando `displayWidth > viewport.width` (cualquier zoom > 1, o una foto más ancha que 16:10) el término de centrado es positivo y el código lo vuelve negativo: `sx < 0`, el rectángulo fuente empieza fuera de la imagen. El navegador recorta el rectángulo fuente y **no pinta** la parte proporcional del destino; al codificar JPEG, la transparencia se compone sobre negro (ver 4.2). Lo mismo ocurre en `sy` para fotos más altas que 16:10 (retratos de celular), que es el caso más frecuente en fotos de casas.

**Evidencia numérica** (viewport 400×250, zoom 1, offset 0; script de verificación en `/tmp/crop-check.mjs`):

| Imagen | `sy` actual | `sy` correcto | Banda negra en el recorte |
|---|---|---|---|
| 1600×1000 (16:10 exacto) | 0 | 0 | 0 % |
| 4000×3000 (4:3) | −250 | 250 | 10,0 % |
| 3000×4000 (3:4 retrato) | −1062,5 | 1062,5 | 56,7 % |
| 1920×1080 (16:9, eje X) | `sx` −96 | `sx` 96 | 5,6 % |
| 1600×1000, zoom 1.5 | −266,7 | 266,7 | 25 % en X y Y |

Esto explica el reporte: con una foto 16:10 y sin zoom no se ve; apenas la foto tiene otra relación de aspecto o se aplica zoom, aparece la banda, mientras el visor sigue mostrando la imagen completa.

**Fuentes externas consultadas** (investigación delegada, ver 4.4):

- WHATWG HTML, *Drawing images*: cuando el rectángulo fuente queda fuera de la imagen, se recorta junto con el destino en la misma proporción, y lo no cubierto queda en el valor inicial del canvas (transparente). <https://html.spec.whatwg.org/multipage/canvas.html#drawing-images>
- W3C HTML 5.2, *Serializing bitmaps to a file*: para formatos sin canal alfa la imagen se compone sobre **negro sólido** con `source-over`. <https://www.w3.org/TR/2017/REC-html52-20171214/semantics-scripting.html#serializing-bitmaps-to-a-file>
- WebKit, implementación de export JPEG: *“JPEGs don't have an alpha channel, so we have to manually composite on top of black”*. <https://trac.webkit.org/changeset/282634/webkit>
- WebKit bug 66574: la región fuera de rango se trata como *transparent black*. <https://bugs.webkit.org/show_bug.cgi?id=66574>
- MDN `image-orientation` / EXIF: desde 2020 `from-image` es el valor inicial; `naturalWidth/Height` y `drawImage` respetan la orientación en navegadores actuales. <https://developer.mozilla.org/en-US/docs/Web/CSS/image-orientation> · <https://developer.mozilla.org/en-US/docs/Web/API/CanvasRenderingContext2D/drawImage>

### 4.2 Opciones evaluadas

| Opción | Pros | Contras | Decisión |
|---|---|---|---|
| A. Corregir el signo en el componente y extraer un helper puro testeable | Arregla la causa raíz; tests determinísticos; sin dependencias | Requiere tocar el modal y sumar un archivo | ✅ Seleccionada |
| B. Rellenar el canvas con un color antes de `drawImage` | “Tapa” la banda negra | Genera una banda blanca/gris visible; no corrige el encuadre y oculta regresiones | ❌ Rechazada |
| C. Trecear el rectángulo fuente con `Math.max(0, sx)` sin corregir la fórmula | Evita el negro | Recorta/estira la imagen y el resultado no coincide con el visor; bug silencioso | ❌ Rechazada |
| D. Mover el recorte al servidor (Go) | Una sola implementación | Cambia el contrato de SPEC-167, sube la imagen original, más CPU/RAM en el iHost y más ancho de banda | ❌ Rechazada (fuera de alcance) |
| E. Instalar Playwright para tests de canvas | Cobertura de navegador real | +150–300 MB, dependencia nueva y lenta; el fallo es 100 % geometría | ❌ Rechazada; QA usa Chrome ya instalado |

### 4.3 Decisiones arquitectónicas (ADRs)

**ADR-001 — Extraer la geometría a un helper puro.**
- **Contexto**: el bug no se detectó porque la fórmula vivía dentro de un handler de React, sin tests; el repositorio ya testea utilidades puras con `node --test`.
- **Decisión**: `computeCropGeometry` en `frontend/src/utils/photoCrop.ts`; el modal consume el resultado.
- **Consecuencias**: la regresión queda cubierta por tests rápidos y sin DOM. El componente queda más simple. Costo: un archivo nuevo y un test.

**ADR-002 — Falla ruidosa en vez de exportar una imagen dudosa.**
- **Contexto**: el sintoma fue silencioso: se guardaba una foto con banda y el usuario lo descubría después.
- **Decisión**: validar la invariante antes de dibujar; si falla por más de 0.5 px, mostrar `photo.invalid` y no entregar archivo. Si falla por menos, clampear (subpíxel) y dibujar el rectángulo clampeado.
- **Consecuencias**: un futuro error de geometría se ve como error de carga, no como foto corrupta. No se agregan claves i18n.

**ADR-003 — No cambiar el pipeline de SPEC-167.**
- **Contexto**: el backend, el almacenamiento y el render funcionan; el defecto se origina antes de subir.
- **Decisión**: conservar 16:10, 1200×750, JPEG 0.9, endpoints, validaciones, `photo_updated_at` y `EntityPhoto`. Sin migraciones ni cambios Go.
- **Consecuencias**: el riesgo de regresión se limita al frontend. El servidor sigue sin poder detectar una banda (no es su responsabilidad).

**ADR-004 — EXIF fuera del alcance salvo evidencia de QA.**
- **Contexto**: en navegadores actuales `naturalWidth/Height` y `drawImage` aplican la misma orientación, por lo que EXIF no produce bandas; solo podría producir un encuadre rotado en navegadores muy viejos.
- **Decisión**: no introducir `createImageBitmap` en este fix; incluir una foto con orientación EXIF en la matriz de QA y, si aparece una banda, aplicar REQ-010.
- **Consecuencias**: se evita ampliar el alcance y el riesgo de una API con diferencias entre versiones de Safari.

### 4.4 Investigación delegada

- **Código y MCP**: subagente `explore` — sesión `ses_dd9fd0eceffenjckIM3s3OnMXP` — mapeo del flujo completo, tests existentes, cobertura MCP y reglas aplicables (ver sección 6).
- **Web/estándares**: subagente `general` — sesión `ses_dd9fd0ecaffeEwXBCd8INQ8hoH` — comportamiento de `drawImage` fuera de rango, composición JPEG sobre negro, EXIF, fórmula cover y alternativas de test. Conclusión: el fallo es de geometría y se cubre con un helper puro; Playwright no es necesario.

---

## 5. Diseño Técnico

### 5.1 Diagrama de arquitectura

```
[HomeFormPage | AutoFormPage]
        │  <PhotoField aspect=16/10>
        ▼
[PhotoField] ── selecciona archivo ──▶ [PhotoCropModal]
                                          │
                        computeCropGeometry (utils/photoCrop.ts)
                                          │
                        preview CSS  ◀────┴────▶  ctx.drawImage(rect)
                                                          │
                                                  blob JPEG 1200×750
                                                          │
                                          api.*.uploadPhoto (sin cambios)
                                                          │
                                    Go: valida + re-encode + DATA_DIR/photos
                                                          │
                                        EntityPhoto (cards/detalle, sin cambios)
```

### 5.2 Componentes

#### 5.2.1 `frontend/src/utils/photoCrop.ts` (nuevo)
- **Responsabilidad**: geometría pura del visor cover y del rectángulo fuente; validación y clamp.
- **Interfaz**: `computeCropGeometry`, `isCropRectWithinImage`, `clampCropRectToImage` (firmas en REQ-002).
- **Dependencias**: ninguna (sin DOM, sin React).
- **Ubicación**: `frontend/src/utils/photoCrop.ts`.

#### 5.2.2 `frontend/src/components/PhotoCropModal.tsx` (modificado)
- **Responsabilidad**: mantener el estado de zoom/offset, mostrar el visor y exportar el recorte.
- **Cambios**:
  - reemplazar los cálculos locales de `baseScale/scale/display/maxX/maxY` y `sourceX/sourceY/sourceWidth/sourceHeight` por `computeCropGeometry`;
  - usar `geometry.displayWidth/displayHeight/offsetX/offsetY` para el estilo del `<img>`;
  - validar con `isCropRectWithinImage(geometry, natural.width, natural.height, 0.5)` antes de dibujar; si falla, `setError(t('photo.invalid'))` y `return` sin llamar `onCropped`;
  - dibujar con el rectángulo clampeado (`clampCropRectToImage`) hacia `0,0,canvas.width,canvas.height`;
  - conservar `outputWidth = 1200`, `canvas.height = Math.round(outputWidth / aspect)`, `imageSmoothingQuality = 'high'`, `toBlob('image/jpeg', 0.9)` y el manejo de `saving/error`.
- **Dependencias**: `photoCrop.ts`, `PhotoField`, i18n existente.
- **Ubicación**: `frontend/src/components/PhotoCropModal.tsx`.

#### 5.2.3 `frontend/tests/photoCrop.test.ts` (nuevo)
- **Responsabilidad**: regresión de la geometría (REQ-006).
- **Interfaz**: `node --test frontend/tests/photoCrop.test.ts` (o `npm test` con REQ-008).
- **Dependencias**: `node:test`, `node:assert/strict`.
- **Ubicación**: `frontend/tests/photoCrop.test.ts`.

#### 5.2.4 `frontend/package.json` (P1)
- Agregar `"test": "node --test \"tests/*.test.ts\""` en `scripts` (REQ-008).

#### 5.2.5 Sin cambios
`PhotoField.tsx`, `EntityPhoto.tsx`, `HomeFormPage.tsx`, `AutoFormPage.tsx`, `HomesPage.tsx`, `AutosPage.tsx`, `HomeShowPage.tsx`, `AutoShowPage.tsx`, `api/index.ts`, todo `internal/`, `migrations/` y `docs/mcp/`.

### 5.3 Modelo de datos

Sin cambios. La foto sigue en `DATA_DIR/photos/{homes|autos}/{id}.jpg` y `photo_updated_at` sigue versionando la URL (SPEC-167).

### 5.4 APIs / Contratos

Sin cambios. Se conservan:

- `POST /api/homes/{id}/photo` y `POST /api/autos/{id}/photo` (multipart `file`).
- `GET`/`DELETE` de ambos.
- Validaciones: JPEG/PNG, ≤ 8 MB, ≤ 2400 px por lado, re-encode JPEG.
- Respuesta con la entidad y su `photo_updated_at`.

### 5.5 Dependencias

- **Internas**: `PhotoField` → `PhotoCropModal` → `utils/photoCrop.ts`.
- **Externas**: ninguna nueva.

---

## 6. Impacto en tools MCP

| Tool | ¿Afectada? | Motivo / ruta de dependencia | Contrato |
|---|---|---|---|
| `homes_create` | No | No acepta ni devuelve foto; el cambio es solo el recorte del navegador antes de subir | Sin cambios |
| `homes_update` | No | Ídem; no toca `photo_updated_at` | Sin cambios |
| `autos_create` | No | Ídem | Sin cambios |
| `autos_update` | No | Ídem | Sin cambios |
| `autos_list` | No | El listado no expone la foto | Sin cambios |
| `entities_search` | No | No indexa ni devuelve fotos | Sin cambios |
| Resto del catálogo (75 tools) | No | `docs/mcp/tools/impact.json` no mapea `frontend/**`; `routes.go`, handlers y servicios de foto no cambian | Sin cambios |

- **Ruta de dependencia**: el cambio se limita a `frontend/src/components/PhotoCropModal.tsx` y `frontend/src/utils/photoCrop.ts`; no hay archivos compartidos con el backend ni con `shared.affects_all`.
- **Gate**: `./scripts/check-mcp-impact.sh --files frontend/src/components/PhotoCropModal.tsx frontend/src/utils/photoCrop.ts frontend/tests/photoCrop.test.ts` no debe reportar tools afectadas.
- **Contrato**: `docs/mcp/tools/contracts.json` no se regenera; `docs/mcp/` no cambia.

### Cobertura CRUD

**Sin entidades CRUD.** El cambio no crea ni modifica entidades, campos, endpoints ni migraciones. `docs/mcp/tools/crud-coverage.json` ya declara `autos_homes_photos` como entidad `support` (migración 0067) sin operaciones create/read-list/update/delete; esa declaración no cambia. Los DTOs MCP de `internal/mcp/api/entities.go` y `internal/mcp/api/autos.go` no exponen `photo_updated_at`.

**Validación subagente**: `explore` — sesión `ses_dd9fd0eceffenjckIM3s3OnMXP` — veredicto: ninguna tool MCP afectada; el cambio es frontend puro, los endpoints y modelos de foto no cambian y el manifiesto no mapea archivos de `frontend/`.

---

## 7. Criterios de Aceptación

### 7.1 Funcionales

- [x] `CA-REQ-001`: Una foto 3000×4000 recortada en un visor 400×250 con zoom 1 y offset 0 produce el rectángulo fuente `{sx: 0, sy: 1062.5, sw: 3000, sh: 1875}`; con el código anterior producía `sy = -1062.5`. El JPEG resultante no tiene banda negra.
- [x] `CA-REQ-002`: `PhotoCropModal` obtiene `sx/sy/sw/sh` de `computeCropGeometry`; no queda ninguna fórmula de centrado duplicada en el componente.
- [x] `CA-REQ-003`: El barrido de propiedades de REQ-006 (≥ 200 combinaciones) cumple `0 ≤ sx`, `sx + sw ≤ imageWidth`, `0 ≤ sy`, `sy + sh ≤ imageHeight` con tolerancia 1e-9.
- [x] `CA-REQ-003A`: `isCropRectWithinImage` devuelve `false` para un rectángulo con `sx < 0` o `sx + sw > imageWidth` (test unitario); `clampCropRectToImage` devuelve un rectángulo dentro de la imagen para desviaciones subpíxel. La rama del modal que aborta con `photo.invalid` se verifica por revisión de código en QA (el guard no puede dispararse con la geometría corregida).
- [x] `CA-REQ-004`: El defecto se reproduce y se corrige tanto en `/home/new`/`/home/edit/{id}` como en `/autos/new`/`/autos/edit/{id}`; el informe de QA documenta ambos.
- [x] `CA-REQ-005`: El archivo subido mide 1200×750, es JPEG, y el servidor sigue aceptándolo y sirviéndolo con `photo_updated_at`; quitar y volver a subir la foto sigue funcionando y cambia la URL.
- [x] `CA-REQ-006`: `node --test frontend/tests/photoCrop.test.ts` pasa; la suite incluye los valores exactos de CA-REQ-001 y falla si se reintroduce la fórmula vieja.
- [x] `CA-REQ-007`: La matriz de QA (sección 7.4) se ejecuta completa en ambos flujos y todas las capturas/chequeos de píxeles dan PASS.
- [x] `CA-REQ-008`: `cd frontend && npm test` corre la suite existente y la nueva sin fallos. *(P1)*
- [x] `CA-REQ-009`: El modal conserva zoom 1–3, arrastre, textos y acciones; no hay controles nuevos. *(P1)*

### 7.2 No funcionales

- [x] `CA-ARCH-STACK`: `git diff --stat` no agrega dependencias (`package.json` solo cambia el script `test` en P1; `package-lock.json` sin cambios de versiones).
- [x] `CA-ARCH-FOLDERS`: El helper está en `frontend/src/utils/` y el test en `frontend/tests/`.
- [x] `CA-ARCH-IHOST`: No hay cambios en `internal/`, `cmd/`, `migrations/` ni `Dockerfile*`.
- [x] `CA-NF-PERF`: Generar el recorte de una imagen de 8 MB no congela la UI más de ~1 s en un portátil de referencia y el canvas de salida es 1200×750.
- [x] `CA-NF-COMPAT`: El fix usa aritmética estándar y APIs ya usadas (`canvas`, `toBlob`); no incorpora APIs experimentales.

### 7.3 Testing

- **Unit tests** (`frontend/tests/photoCrop.test.ts`, `node --test`): los casos de REQ-006, incluida la matriz de invariantes y el caso de regresión con signo.
- **Build/guardrails**: `cd frontend && npm run check:ui && npm run check:i18n && npm run check:numbers && npm run build`.
- **Backend**: `go build ./...`, `go test ./...` (no debería cambiar nada, pero se corre igual).
- **MCP**: no aplica por alcance; correr `go test ./internal/mcp/...` como parte del gate general.
- **QA de navegador**: matriz de la sección 7.4 con verificación de píxeles sobre el JPEG exportado y sobre la foto servida.

### 7.4 Batería de QA (obligatoria)

**Entorno** (skill `qa-validation`): server local en `PORT=8156`, `DATA_DIR=/tmp/p40la-qa-SPEC-168-data`, usuario creado por `./scripts/create-test-user.sh` (credenciales por defecto del script, no se escriben en la spec), DB sintética. Nunca `data/app.db`. Detener con el PID propio.

**Imágenes sintéticas** (generar con PIL, sin fotos reales). Todas deben tener **luminancia mínima ≥ 100** para que cualquier banda negra sea inequívoca; usar un patrón de cuadrantes de colores y un borde magenta:

| Fixture | Tamaño | Relación | Uso |
|---|---|---|---|
| `demo-landscape-16x10.png` | 1600×1000 | 16:10 | control (no fallaba ni antes) |
| `demo-landscape-4x3.png` | 4032×3024 | 4:3 | foto de celular apaisada |
| `demo-portrait-3x4.png` | 3024×4032 | 3:4 | foto de celular vertical (caso más grave) |
| `demo-wide-16x9.png` | 1920×1080 | 16:9 | recorte horizontal |
| `demo-square.png` | 2000×2000 | 1:1 | caso mixto |
| `demo-exif-orientation-6.jpg` | 3024×4032 con EXIF 6 | 3:4 rotada | verificación EXIF (REQ-010) |

**Chequeo de píxeles** (sobre el blob del recorte antes de guardar, o sobre `GET /api/.../photo` después). Para cada banda de borde (5 % superior/inferior/izquierda/derecha) la luminancia media debe ser ≥ 100 y no debe existir una fila/columna con media < 80. Un borde negro da ~0. Ejemplo de verificación dentro de la página, tras pulsar «Usar recorte»:

```js
const img = document.querySelector('img[src^="blob:"]')
const blob = await (await fetch(img.src)).blob()
const bmp = await createImageBitmap(blob)
const c = new OffscreenCanvas(bmp.width, bmp.height)
const ctx = c.getContext('2d'); ctx.drawImage(bmp, 0, 0)
const { data } = ctx.getImageData(0, 0, bmp.width, bmp.height)
const lum = (i) => 0.2126*data[i] + 0.7152*data[i+1] + 0.0722*data[i+2]
const band = (x0,x1,y0,y1) => { let s=0,n=0
  for (let y=y0;y<y1;y++) for (let x=x0;x<x1;x++){ s+=lum((y*bmp.width+x)*4); n++ }
  return s/n }
({ width: bmp.width, height: bmp.height,
   top: band(0,bmp.width,0,Math.floor(bmp.height*0.05)),
   bottom: band(0,bmp.width,Math.floor(bmp.height*0.95),bmp.height),
   left: band(0,Math.floor(bmp.width*0.05),0,bmp.height),
   right: band(Math.floor(bmp.width*0.95),bmp.width,0,bmp.height) })
```

**Automatización sugerida (sin dependencias).** Chrome ya está instalado y Node 24 trae `WebSocket`. QA puede abrir Chrome con `--headless=new --remote-debugging-port=<puerto> --user-data-dir=/tmp/...`, obtener el `webSocketDebuggerUrl` de `PUT /json/new?<url>`, autenticarse con `Runtime.evaluate` (`fetch('/api/login', {method:'POST', headers:{'Content-Type':'application/json'}, body: JSON.stringify({email: QA_EMAIL, password: QA_PASSWORD}), credentials:'include'})`, tomando ambas credenciales del entorno de QA y nunca escribiéndolas en el repo) e inyectar el archivo en el input oculto con `DataTransfer` (verificado en este entorno: un `File` sintético queda en `input.files`). Para arrastrar, usar `Input.dispatchMouseEvent` (eventos reales, compatibles con `setPointerCapture`) en vez de `PointerEvent` sintéticos.

**Matriz mínima (ejecutar en casas y en autos):**

| # | Fixture | Zoom | Posición | Qué valida |
|---|---|---|---|---|
| 1 | 16:10 | 1 | centro | control sin regresión |
| 2 | 4:3 | 1 | centro | borde superior/inferior (10 % antes) |
| 3 | 3:4 | 1 | centro | caso reportado (56,7 % antes) |
| 4 | 16:9 | 1 | centro | borde lateral (5,6 % antes) |
| 5 | 1:1 | 1 | centro | ambos ejes |
| 6 | 3:4 | 1.5 | centro | zoom sobre retrato |
| 7 | 16:10 | 1.5 | centro | zoom sobre relación exacta (25 % antes) |
| 8 | 4:3 | 3 | centro | zoom máximo |
| 9 | 3:4 | 2 | izquierda | offset X extremo |
| 10 | 3:4 | 2 | derecha | offset X extremo opuesto |
| 11 | 4:3 | 2 | arriba | offset Y extremo |
| 12 | 4:3 | 2 | abajo | offset Y extremo opuesto |
| 13 | 16:9 | 2 | esquina sup. izq. | ambos ejes a la vez |
| 14 | EXIF 6 | 1 | centro | orientación (REQ-010) |

**Además, en cada flujo:** guardar la entidad, recargar el listado, abrir el detalle, verificar que la card y el detalle muestran la foto sin banda; cambiar la foto por otra relación de aspecto y confirmar que la URL cambia (`?v=`); quitar la foto y confirmar que vuelve el ícono; verificar `GET` sin cookie → `401`; verificar en darkmode; verificar `es`/`en` sin claves faltantes.

**Evidencia**: tabla caso → resultado → captura/valores de las cuatro bandas. Un solo FAIL bloquea el pase a Security.

### 7.5 Criterios de reglas

- [x] `CA-UI-DARKMODE`: El modal y la card con la foto corregida se ven legibles en darkmode.
- [x] `CA-UI-STYLE`: El modal mantiene `rounded-ios`, `shadow-ios` y los tokens del tema; no hay cambios visuales más allá del contenido de la foto.
- [x] `CA-UI-GUARDRAIL`: `npm run check:ui` pasa (159 archivos analizados) y el nuevo test cubre lo que el guardrail no ve (geometría de canvas).
- [x] `CA-UI-I18N`: `npm run check:i18n` pasa; no hay claves nuevas ni faltantes.
- [x] `CA-UX-MODAL`: El modal no cierra por click fuera, tiene X y Cancelar visibles, overlay bloqueante y `z-[70]`.
- [x] `CA-UX-LOADING`: «Usar recorte» se deshabilita mientras `saving` y muestra `app.saving`.
- [x] `CA-UX-FEEDBACK`: Un fallo de lectura o de geometría muestra `photo.invalid`; guardar la entidad conserva el toast `photo.save_error` si la subida falla.
- [x] `CA-UX-FORMS`: Solo Cancelar y Usar recorte como acciones del modal.
- [x] `CA-SEC-NO-PII`: Sin datos reales en spec, issue, fixtures, capturas ni commits.
- [x] `CA-SEC-SYNTHETIC`: Fixtures `demo-*`, entidades `Casa Demo`/`Auto Demo`.
- [x] `CA-SEC-COMMIT`: `git diff --cached` sin PII, secretos, DBs, PDFs ni exports.
- [x] `CA-SEC-LOGS`: Capturas y logs de QA solo con datos sintéticos.
- [x] `CA-SEC-HOOKS`: Hooks instalados, sin `--no-verify`.
- [x] `CA-TEST-LOCAL`: `go build ./...`, `go test ./...`, `node --test`, `npm run build` y los tres guardrails verdes.
- [x] `CA-TEST-SERVER`: `./scripts/check-server.sh` responde `{"status":"ok"}` antes de avisar.
- [x] `CA-TEST-KILLALL`: QA usa su PID o `killall`; nunca `pkill`.
- [x] `CA-TEST-TESTUSER`: Login con el usuario de prueba sintético.
- [x] `CA-TEST-USER-FLOW`: La spec no se cierra sin la validación final del usuario.
- [x] `CA-TEST-CHECKLIST`: El checklist de `docs/rules/60-testing.md` se completa antes de `pending_release` (P0 implementados, tests, guardrails, diff revisado).
- [x] `CA-DATA-NO-DROP`: `data/app.db` intacta; QA usó `/tmp`.
- [x] `CA-DELIV-WORKTREE`: Todo el trabajo en `/home/paulomcnally/github/p40la-ihost-spec-168`.
- [x] `CA-DELIV-COMMIT`: Commits `SPEC-168: ...`.
- [x] `CA-DELIV-CONFIRM`: Sin merge ni push fuera del flujo autorizado.
- [x] `CA-DELIV-HOOKS`: `./scripts/install-hooks.sh` ejecutado.
- [x] `CA-DELIV-LABELS`: Issue de GitHub con `spec/pending-execution` al terminar la spec.
- [x] `CA-MCP-IMPACT`: Sección completa; el gate con `--files` no reporta tools afectadas.
- [x] `CA-MCP-IMPACT-SUBAGENT`: `Validación subagente:` registrada con agente, sesión y veredicto.

---

## 8. Plan de Implementación

### 8.1 Fases

| Fase | Descripción | Estimación | Dependencias |
|---|---|---|---|
| 1 | Crear `photoCrop.ts` con la fórmula corregida, el clamp y la validación; tests de REQ-006 (incluido el caso `sy = +1062.5`) | 2–3 h | Ninguna |
| 2 | Integrar el helper en `PhotoCropModal` (preview + export) y agregar el guard de ADR-002 | 1–2 h | Fase 1 |
| 3 | Correr guardrails/build, verificar en local con una foto retrato y una 16:10; commit `SPEC-168: ...` | 1 h | Fase 2 |
| 4 | QA ejecuta la matriz de 7.4 en casas y autos, con chequeo de píxeles; documenta evidencia | 3–4 h | Fase 3 |
| 5 | Security audita el diff; release queda a cargo de DevOps | — | Fase 4 |

### 8.2 Milestones

1. **MVP**: el recorte guardado coincide con el visor en retrato y paisaje, sin bandas; tests verdes.
2. **V1.0**: matriz de QA completa en ambos flujos + guard de regresión + build/guardrails verdes.

### 8.3 Archivos que el Developer debe tocar

- `frontend/src/utils/photoCrop.ts` (nuevo)
- `frontend/src/components/PhotoCropModal.tsx` (modificar)
- `frontend/tests/photoCrop.test.ts` (nuevo)
- `frontend/package.json` (solo script `test`, P1)
- `docs/specs/SPEC-168-fix-recorte-fotos-casas-autos.md` (marcar criterios al cerrar)

**No tocar**: `internal/**`, `migrations/**`, `docs/mcp/**`, `PhotoField.tsx`, `EntityPhoto.tsx`, páginas de listado/detalle.

### 8.4 Comandos de verificación esperados

```bash
cd /home/paulomcnally/github/p40la-ihost-spec-168
go build ./...
go test ./...
cd frontend
npm run check:ui
npm run check:i18n
npm run check:numbers
npm run build
node --test tests/photoCrop.test.ts     # o `npm test` si se aplica REQ-008
```

---

## 9. Riesgos y Mitigaciones

| Riesgo | Probabilidad | Impacto | Mitigación |
|---|---|---|---|
| El fix corrige un eje y deja el otro con el signo viejo | Baja | Alto | Tests separados para `sx` y `sy` con valores exactos; matriz de propiedades |
| El clamp “tapa” un futuro error de geometría y guarda un encuadre incorrecto | Media | Medio | Guard con umbral de 0.5 px: por encima, error visible y no se exporta; el clamp solo cubre subpíxel |
| El helper se usa en el preview pero el componente sigue calculando el export por su cuenta | Media | Alto | CA-REQ-002: una sola fuente de verdad; revisar que no quede la fórmula duplicada |
| QA valida solo con fotos 16:10 (donde el bug no se ve) | Media | Alto | Fixtures obligatorios con 3:4, 4:3, 16:9, 1:1 y zoom > 1 (7.4) |
| El chequeo de píxeles da falsos negativos por JPEG | Baja | Medio | Fixtures de luminancia ≥ 100 y umbrales sobre bandas de 5 %, no píxeles aislados |
| Fotos EXIF rotadas se recortan mal en navegadores viejos | Baja | Medio | Caso 14 de QA; si aparece, aplicar REQ-010 (`createImageBitmap` con fallback) |
| Performance en móviles con fotos de 8 MB | Baja | Bajo | Se mantiene una sola pasada de canvas 1200×750; medir en QA con la foto 4032×3024 |
| El cambio altera el contrato MCP por tocar backend compartido | Muy baja | Alto | No se toca `internal/`; el gate `check-mcp-impact --files` debe salir sin tools |

### 9.1 Supuestos y preguntas abiertas

1. **Supuesto**: la relación 16:10 y la salida de 1200 px se mantienen (contrato de SPEC-167). Si el usuario quisiera otra relación, sería otra spec.
2. **Supuesto**: no se agrega recorte en servidor; el original sigue descartándose en el cliente.
3. **Supuesto**: el bug de autos se corrige por compartir componente; se verifica, no se implementa por separado.
4. **Abierta (no bloqueante)**: si QA confirma bandas con EXIF en Safari/iOS, se aplica REQ-010 como fix dentro de esta misma spec (P2), sin cambiar el resto del diseño.
5. **Abierta (no bloqueante)**: si el usuario espera que la foto se vea sin recorte adicional en las cards (por ejemplo `object-contain`), eso contradice el diseño de banner de SPEC-167; no se cambia acá.

---

## 10. Notas y Referencias

- Reglas: `docs/rules/00-index.md`, `10-architecture.md`, `20-ui.md`, `30-ux.md`, `50-security.md`, `60-testing.md`, `70-delivery.md`.
- Spec relacionada: `docs/specs/SPEC-167-servicios-asociados-casas-o-vehiculos.md` (REQ-031, REQ-040; migración 0067).
- Código: `frontend/src/components/PhotoCropModal.tsx`, `PhotoField.tsx`, `EntityPhoto.tsx`; `internal/services/photo.go`; `internal/api/photo_handlers.go`.
- Tests existentes: `internal/api/photo_handlers_test.go`, `internal/services/photo_test.go`, `internal/db/migrate_067_test.go`, `frontend/tests/*.test.ts` (patrón `node --test`; hoy 52 tests verdes).
- Estándares: WHATWG HTML *Drawing images*; W3C HTML 5.2 *Serializing bitmaps to a file*; MDN `image-orientation` y `drawImage`.
- Issue raíz del pipeline: AGE-40 (`9a9138d6-545b-4da3-bda5-d2964c2ea507`).
- Issue de esta tarea (Paperclip): AGE-46 (`26867b7a-6681-4c94-b1d2-b449f3926f63`).
- Issue de GitHub: #171 — <https://github.com/paulomcnally/p40la-ihost/issues/171>

---

## 11. Historial de Cambios

| Fecha | Autor | Descripción |
|---|---|---|
| 2026-11-29 | Arquitecto de Specs (opencode) | Creación inicial: diagnóstico del signo en el rect fuente, helper puro, guard, tests y matriz de QA para casas y autos. |
| 2026-11-29 | Arquitecto de Specs (opencode) | Issue de GitHub #171 creado con label `spec/draft`. Investigación de código/MCP delegada a `explore` (sesión `ses_dd9fd0eceffenjckIM3s3OnMXP`) y de estándares web a `general` (sesión `ses_dd9fd0ecaffeEwXBCd8INQ8hoH`). |
| 2026-11-29 | Arquitecto de Specs (opencode) | Impacto MCP validado: `./scripts/check-mcp-impact.sh --files ...` → «sin tools afectadas»; DTOs y contrato sin cambios. Spec lista para implementar: estado `pending_execution`. |
| 2026-11-29 | Developer (opencode) | Implementación en `feature/SPEC-168`. Correcciones a la spec con evidencia: (1) REQ-002/5.2.1 decían `scale = max(imageWidth/viewportWidth, …)`, invertido respecto de REQ-001, REQ-006 y CA-REQ-001; se corrigió a la escala de pantalla `max(viewportWidth/imageWidth, …)`, verificada con `sy = 250`, `sy = 1062.5` y `sx = 96`. (2) REQ-008/5.2.4: `node --test tests/` falla en Node 24.15 con `MODULE_NOT_FOUND`; se usa `node --test "tests/*.test.ts"`, que descubre 66 tests. Estado a `in_progress`; criterios de QA/Security quedan sin marcar. |
| 2026-11-29 | QA (fábrica) | QA PASS sobre `210a4b40`: 56/56 casos de la matriz 7.4 (14 × 4 rutas) sin bandas, `npm test` 66/66, mutación 8 fallos, E2E de guardar/recargar/detalle/cambio/borrado. Documento `qa-report` en AGE-50. |
| 2026-11-29 | Security (fábrica) | Security APROBADO sin hallazgos sobre `210a4b40`; diff de frontend, sin secretos, PII ni superficie MCP. Documento `security-review` en AGE-51. |
| 2026-11-29 | DevOps | Spec a `pending_release` para el release. Se corrige la prosa de CA-REQ-004 a las rutas reales del router (`/home/edit/{id}`, `/autos/edit/{id}`). |
| 2026-11-29 | DevOps | Release `v0.5.27`: merge `9bbfd45e`, bump `f0a2d3a5`, workflow `46238035264` completado con éxito; imagen multi-arch publicada; issue #171 cerrado con label `spec/released`. |
