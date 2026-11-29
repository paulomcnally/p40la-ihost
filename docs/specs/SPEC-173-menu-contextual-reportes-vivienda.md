---
title: "Ajustar menú contextual de reportes de vivienda"
id: "SPEC-173"
status: "released"
author: "Arquitecto de Specs (Paperclip)"
created: "2026-11-29"
updated: "2026-11-29"
github_issue: 176
release: "2026-11-29: app v0.5.30 (workflow 46296071837); merge 8982cc13; bump 90c8559a; MCP y Tailscale sin cambios; issue #176 cerrado"
---

# SPEC-173 — Ajustar menú contextual de reportes de vivienda

**ID**: SPEC-173  
**Estado**: released  
**Autor**: Arquitecto de Specs (Paperclip)  
**Release**: 2026-11-29 — app `v0.5.30` (workflow [46296071837](https://github.com/paulomcnally/p40la-ihost/actions/runs/46296071837)); merge `8982cc13`; bump `90c8559a`; MCP y Tailscale sin cambios; issue #176 cerrado  
**Creado**: 2026-11-29  
**Actualizado**: 2026-11-29

---

## 1. Resumen Ejecutivo

En el detalle de un Reporte de vivienda (`/home/:id/workrequests/:workRequestId`), el menú de tres puntos de la tarjeta de título ofrece **Editar**, **Convertir a reparación**, **Descartar** y **Eliminar**. En móvil, tema oscuro y español, la opción «Convertir a reparación» se parte en dos líneas: el `button` conserva el `text-align: center` nativo del navegador, por lo que la segunda línea queda centrada; la fila crece de 40 a 60 px y el ícono de llave inglesa queda centrado verticalmente respecto de una fila más alta. Además, el menú asume un ancho fijo de 160 px, pero su ancho real depende del contenido (shrink-to-fit + `min-w-40`), por lo que puede quedar pegado o cortado contra el borde derecho del viewport. Como el portal se ancla al borde inferior del botón (que está en la esquina superior derecha de la tarjeta), el dropdown se abre encima del título y de los chips Reportado/categoría/prioridad.

La solución es de **presentación y accesibilidad**, sin backend, datos ni nuevas dependencias. Se acorta la etiqueta visible a **«A reparación»** mediante una clave i18n nueva (la clave larga se conserva para el botón del modal de conversión y como nombre accesible), se elimina el supuesto de ancho fijo (ancho por contenido acotado y anclaje al lado con espacio) con filas de 44 px, texto a la izquierda y una sola línea, se corrige el cálculo de posición con una función pura testeable y se permite anclar el menú al borde inferior de la tarjeta de título para que no tape el título ni los chips. El resto de las páginas que usan `CardMenu` se benefician del posicionamiento correcto y se verifican como regresión.

Resultado esperado: en 320–430 px de ancho, el menú queda completo dentro del viewport (margen mínimo de 8 px), todas las filas tienen la misma altura, la etiqueta y el ícono están alineados a la izquierda, y el menú del detalle no cubre el título ni los chips. Impacto en iHost: nulo; solo cambian JSX, estilos, i18n y tests de frontend, y el bundle se construye fuera del dispositivo.

---

## 2. Cumplimiento de reglas

Reglas del proyecto aplicables a esta spec (índice: `docs/rules/00-index.md`).

| Regla | Cómo la cumple la spec | Criterio |
|---|---|---|
| `ARCH-STACK` | Solo React + Tailwind existentes; no se agregan dependencias ni Node en runtime | `CA-ARCH-STACK` |
| `ARCH-FOLDERS` | El cálculo de geometría va en `frontend/src/utils/`, el componente en `frontend/src/components/` y la página en `frontend/src/pages/` | `CA-ARCH-FOLDERS` |
| `ARCH-IHOST` | Cambio estático; no agrega procesos, memoria ni red en el iHost | `CA-ARCH-IHOST` |
| `UI-DARKMODE` | La verificación manual incluye tema oscuro en móvil; el menú mantiene `bg-card`, `border-border` y `text-text` | `CA-UI-DARKMODE` |
| `UI-INPUT-TOKENS` | N/A: no se agregan ni modifican inputs, selects ni textareas | — |
| `UI-SELECT` / `UI-SELECT-ADD` | N/A: no se agregan ni modifican selectores | — |
| `UI-NUMBER-INPUT` / `UI-PHONE-INPUT` / `UI-TOGGLE` | N/A: no hay campos numéricos, teléfonos ni booleanos nuevos | — |
| `UI-LIST-PATTERN` | El detalle y los listados siguen usando `CardMenu`; no se agregan formularios inline | `CA-UI-LIST-PATTERN` |
| `UI-CREATE-MENU` | N/A: no se agrega ni cambia la acción de alta; el menú de creación de la pestaña Reportes no se toca | — |
| `UI-EDIT-LABEL` | La opción de edición sigue usando `t('app.edit')` («Editar») | `CA-UI-EDIT-LABEL` |
| `UI-I18N` | Se agrega `homeWorkRequest.convert_action` en `frontend/public/i18n/{es,en}.json` con paridad; no se edita `frontend/src/i18n/` a mano; se corre `npm run build` para sincronizar | `CA-UI-I18N` |
| `UI-STYLE` | Se conservan `rounded-ios*`, `shadow-ios`, tokens del tema y el patrón iOS | `CA-UI-STYLE` |
| `UI-GUARDRAIL` | `npm run check:ui` y `npm run check:i18n` pasan; no se agregan `<select>` ni checkbox nativos | `CA-UI-GUARDRAIL` |
| `UI-TABS` | N/A: no se toca el tab bar | — |
| `UX-DETAIL-ACTIONS` | Editar/Convertir/Descartar/Eliminar siguen dentro del `CardMenu`; no se agregan íconos sueltos | `CA-UX-DETAIL-ACTIONS` |
| `UX-DETAIL-READONLY` | La página sigue en modo lectura; el cambio es solo del menú | `CA-UX-DETAIL-READONLY` |
| `UX-MODAL` / `UX-MODAL-CONFIRM` | N/A: no se crean ni modifican modales; el modal de conversión y el `DeleteModal` conservan su comportamiento | — |
| `UX-BACK` | N/A: no se agregan rutas; el retorno existente no cambia | — |
| `UX-PREREQ` | N/A: no se agregan dependencias entre entidades | — |
| `UX-EMPTY` / `UX-LOADING` / `UX-FEEDBACK` | N/A: no se modifican estados vacíos, carga ni toasts | — |
| `SEC-NO-PII` | La spec y las capturas de verificación usan solo datos sintéticos; no se pegan datos reales | `CA-SEC-SYNTHETIC` |
| `SEC-SYNTHETIC` | Ejemplos con `demo@example.com`, `Casa Demo`, `Reporte Demo` | `CA-SEC-SYNTHETIC` |
| `SEC-COMMIT` | `git diff --cached` revisado antes del commit; solo spec, frontend e i18n | `CA-SEC-COMMIT` |
| `DATA-PRODCOPY` / `DATA-NO-DROP` | N/A: no hay cambios de DB ni migraciones; la prueba manual usa una DB de prueba en `/tmp` | — |
| `TEST-LOCAL` | `go build ./...`, `go test ./...`, `npm test`, `check:ui`, `check:i18n`, `check:numbers` y `npm run build` antes del commit | `CA-TEST-LOCAL` |
| `TEST-SERVER` / `TEST-TESTUSER` | Server local aislado y usuario de prueba para validar 320/360/390/430 px en oscuro y claro | `CA-TEST-SERVER` |
| `DELIV-WORKTREE` | Todo el trabajo ocurre en `/home/paulomcnally/github/p40la-ihost-spec-173`, rama `feature/SPEC-173` | `CA-DELIV-WORKTREE` |
| `DELIV-COMMIT` | Commit `SPEC-173: ...` con spec y cambios; sin `--no-verify` | `CA-DELIV-COMMIT` |
| `DELIV-MCP-IMPACT` | Sección 6 completa con veredicto «ninguna tool afectada» y validación de subagente | `CA-DELIV-MCP-IMPACT` |
| `DELIV-MCP-IMPACT-SUBAGENT` | Validación delegada a un subagente `explore` e identificada con su sesión | `CA-DELIV-MCP-IMPACT-SUBAGENT` |
| `DELIV-MCP-CRUD` | Sin entidades CRUD tocadas; no se modifica `crud-coverage.json` (sección 6.1) | `CA-DELIV-MCP-CRUD` |

---

## 3. Requerimientos

### 3.1 Requerimientos Funcionales (P0 — Obligatorios)

1. **REQ-001 — Etiqueta corta y en una línea.** La opción de conversión del menú del detalle muestra la etiqueta **«A reparación»** (EN: «To repair») en una sola línea, sin truncarse ni envolverse, aun en 320 px de ancho.
2. **REQ-002 — Texto alineado a la izquierda.** Toda opción del menú alinea su texto a la izquierda (`text-left`), incluida la etiqueta corta y cualquier etiqueta de una sola línea. El `text-align: center` nativo del elemento `button` deja de aplicar.
3. **REQ-003 — Ícono y fila uniformes.** Cada opción del menú tiene una altura mínima de **44 px**, con el ícono de 16×16 px (`w-4 h-4`), `shrink-0`, centrado verticalmente y separado del texto por 8 px. Las cuatro opciones del detalle conservan el mismo ritmo vertical.
4. **REQ-004 — Ancho por contenido y anclaje al lado con espacio.** El menú usa `width: max-content` con `min-width: 160px` y `max-width: min(320px, viewportWidth - 16px, espacio disponible en el lado elegido)`. Si hay al menos 160 px a la izquierda del borde derecho del ancla, el menú se alinea a la derecha (borde derecho al ancla, margen mínimo de **8 px**); si no, se alinea a la izquierda (borde izquierdo al ancla). No se calcula `left` a partir de una constante de 160 px ni se fuerza un ancho fijo. Si una etiqueta excede el `max-width`, se trunca con `…` y conserva `aria-label`/`title` completos.
5. **REQ-005 — Sin corte en el borde derecho.** En viewports de 320, 360, 390 y 430 px, el borde derecho del menú queda a ≥ 8 px del borde derecho del viewport. No hay scroll horizontal de página ni texto cortado sin indicador.
6. **REQ-006 — Sin superposición al título ni a los chips.** En el detalle del Reporte, el menú se abre anclado al **borde inferior de la tarjeta de título** (donde viven el título y los chips Reportado/categoría/prioridad), de modo que su parte superior queda por debajo de la tarjeta. Si no hay espacio debajo, el menú se abre por encima del ancla; si tampoco entra, se limita su alto al viewport con scroll interno.
7. **REQ-007 — Nombre accesible completo.** La opción de conversión conserva **«Convertir a reparación»** como `aria-label` y como `title`/tooltip, mientras la etiqueta visible es la corta. El botón disparador del menú expone `aria-label` traducido (`app.actions`), `aria-expanded` y `aria-controls` (patrón disclosure); no se declara `role="menu"` ni `aria-haspopup` porque no se implementa navegación por flechas.
8. **REQ-008 — El modal no cambia.** El título del modal (`convert_title`), el texto de ayuda (`convert_hint`) y el botón primario del modal siguen mostrando **«Convertir a reparación»**. Solo cambia la etiqueta de la opción del menú.
9. **REQ-009 — Compatibilidad con otros consumidores.** `CardMenu` sigue funcionando en sus 36 consumidores actuales: `inline`, `size="lg"`, `buttonClassName`, opciones `danger`, `disabled` y `hint` no cambian de contrato.

### 3.2 Requerimientos Funcionales (P1 — Importantes)

1. **REQ-010 — Cierre con Escape.** Con el menú abierto, la tecla `Escape` lo cierra y devuelve el foco al botón disparador.
2. **REQ-011 — Cierre por click fuera.** Se conserva el cierre al hacer `mousedown` fuera del botón y del menú.
3. **REQ-012 — Regresión visual en listados.** Al menos `HomeWorkRequestTab` (lista de reportes), `HomeShowPage` y `BudgetPage` se revisan en móvil para confirmar que el nuevo ancho y las filas de 44 px no rompen sus menús.

### 3.3 Requerimientos Funcionales (P2 — Deseables)

1. **REQ-013 — Tooltip en desktop.** En desktop, al pasar el mouse por la opción corta se muestra el texto completo «Convertir a reparación» mediante `title`.
2. **REQ-014 — Foco visible.** El botón disparador y las opciones conservan un estado de foco visible por teclado.

### 3.4 Requerimientos No Funcionales

- **Rendimiento**: sin dependencias nuevas; el cálculo de posición es O(1) al abrir el menú y no ejecuta listeners por frame. No se usa `ResizeObserver` ni `requestAnimationFrame`.
- **Seguridad**: no se tocan datos, endpoints ni autenticación. No se registran ni muestran datos personales.
- **Almacenamiento**: sin cambios en SQLite ni en `data/`.
- **Disponibilidad**: sin cambios en el server Go.
- **iHost**: sin impacto en RAM/CPU; solo se modifican archivos estáticos del frontend.
- **Accesibilidad**: filas de 44 px (Apple HIG), texto legible de 14 px, contraste de tokens existentes, `aria-label` descriptivo y cierre con Escape.
- **Compatibilidad**: Chrome/Safari móvil actuales; `position: fixed` dentro de un portal a `document.body`.

---

## 4. Investigación y Decisiones Técnicas

### 4.1 Contexto investigado

- **Página afectada**: `frontend/src/pages/HomeWorkRequestShowPage.tsx`. El menú se define en las líneas 134–164 y la tarjeta de título/chips en las líneas 166–188. La opción de conversión usa `t('homeWorkRequest.convert')`, la misma clave que el botón primario del modal (línea 263).
- **Componente compartido**: `frontend/src/components/CardMenu.tsx`. Es un portal a `document.body` con `position: fixed`, `min-w-40` (160 px), `left = rect.right - 160` y clamp basado en 160 px. Las opciones son `w-full flex items-center gap-2 px-3 py-2.5 text-sm` sin `whitespace-nowrap` ni `text-left`.
- **Causa raíz del texto centrado**: el elemento `button` aplica `text-align: center` por defecto en la hoja de estilos del navegador. Cuando la etiqueta larga envuelve, cada línea se centra dentro del ítem flex; con una sola línea el efecto pasa desapercibido. `items-center` centra el ícono respecto de la fila alta, y `py-2.5` + dos líneas de 20 px llevan la fila de 40 a 60 px.
- **Causa raíz del corte derecho**: un elemento `position: fixed` sin `width` explícito usa ancho shrink-to-fit. Con `min-width: 160px` y texto que envuelve, el ancho real puede superar 160 px; el clamp calcula con 160 y deja el borde derecho pegado o fuera del viewport.
- **Causa raíz de la superposición**: `top = rect.bottom + 4` del botón, que está en `absolute top-3 right-3` dentro de la tarjeta. El menú nace dentro de la tarjeta y cubre título/chips.
- **i18n**: `homeWorkRequest.convert` = «Convertir a reparación» se usa en el menú y en el botón del modal. La fuente de verdad es `frontend/public/i18n/{es,en}.json`; `frontend/src/i18n/` se sincroniza con `frontend/scripts/sync-i18n.cjs` y el build copia a `public/` (raíz). `app.actions` ya existe en ambos idiomas.
- **Tests frontend**: `frontend/package.json` define `"test": "node --test \"tests/*.test.ts\""` y ya hay tests de utilidades en `frontend/tests/`. No hay Playwright ni Vitest.
- **Guardrails**: `npm run check:ui`, `check:i18n`, `check:numbers` y `npm run build` (que corre los tres checks + `tsc -b` + Vite).
- **Impacto MCP**: investigado con el subagente de la sección 6; manifiesto `docs/mcp/tools/impact.json` y contrato `docs/mcp/tools/contracts.json`. El cambio es solo de frontend estático y no altera rutas, handlers, servicios ni entidades.

### 4.2 Opciones evaluadas

| Opción | Pros | Contras | Decisión |
|---|---|---|---|
| A. Acortar la clave `homeWorkRequest.convert` para todos los usos | Un solo cambio i18n | Cambia también el botón del modal y pierde el texto descriptivo | ❌ Rechazada |
| B. Nueva clave `homeWorkRequest.convert_action` solo para el menú | Mantiene el modal descriptivo; separa la acción breve del título | Una clave nueva en es/en | ✅ Seleccionada |
| C. Dejar la etiqueta larga y solo agregar `whitespace-nowrap` | No toca i18n | El menú crece de ancho y sigue siendo largo; no cumple «etiqueta breve» | ❌ Rechazada |
| D. Ancho fijo de 240 px + filas 44 px + clamp con ese ancho | Cálculo determinista y testeable | Reintroduce un supuesto de ancho: una etiqueta futura más larga se trunca o desborda; con zoom de texto el tope fijo es frágil | ❌ Rechazada |
| D bis. `width: max-content` + `max-width` derivado del ancla y anclaje al lado con espacio, sin medir en runtime | Se adapta al contenido, elimina el supuesto de 160/240 px y ambos bordes quedan correctos por construcción | Requiere calcular `align`, `offset` y `maxWidth`; cubre también los menús `inline` cerca del borde izquierdo | ✅ Seleccionada |
| E. Medir el ancho real con `ResizeObserver` y recolocar | Se adapta a cualquier contenido | Más estado, más renders, más complejidad y tests de browser | ❌ Rechazada (no aporta si el borde derecho se ancla sin medir) |
| F. Usar `@floating-ui/react` para flip/shift | Robustez probada | Dependencia nueva y bundle extra en un iHost con recursos limitados | ❌ Rechazada |
| G. Convertir el menú en bottom sheet en móvil | Nunca tapa la tarjeta | Cambia el patrón de los 36 consumidores y el alcance pedido | ❌ Rechazada |
| H. Anclar el menú al borde inferior de la tarjeta en el detalle | Evita tapar título/chips sin cambiar el patrón global | Requiere una prop opcional `anchorRef` | ✅ Seleccionada |

### 4.3 Decisiones arquitectónicas (ADRs)

**ADR-001 — Clave i18n específica para la acción corta**
- **Contexto**: `homeWorkRequest.convert` se usa tanto en el menú como en el botón del modal; acortarla globalmente degradaría el CTA del modal.
- **Decisión**: agregar `homeWorkRequest.convert_action` («A reparación» / «To repair») y usarla solo en la opción del menú. La clave `convert` se conserva para el modal, el `aria-label` y el `title`.
- **Consecuencias**: dos claves con el mismo origen semántico, pero con propósitos distintos (acción breve vs. descripción completa). La etiqueta visible «A reparación» no lleva verbo, una desviación consciente de Apple HIG; se mitiga con `aria-label` y `title` completos («Convertir a reparación») y con el título del modal. Se evaluó «Reparar» (verbo corto), pero se respeta la propuesta del usuario.

**ADR-002 — Geometría pura y anclaje al lado con espacio, sin dependencias**
- **Contexto**: el cálculo actual mezcla render, DOM y una constante de 160 px que no coincide con el ancho real (shrink-to-fit). Cualquier constante reintroduce el bug. Además, un anclaje fijo por borde derecho rompería menús `inline` que viven cerca del borde izquierdo.
- **Decisión**: extraer `computeCardMenuPosition()` a `frontend/src/utils/cardMenuPosition.ts`, con constantes `CARD_MENU_MAX_WIDTH = 320`, `CARD_MENU_MIN_WIDTH = 160`, `CARD_MENU_ROW_HEIGHT = 44`, `CARD_MENU_GAP = 4`, `CARD_MENU_MARGIN = 8` y `CARD_MENU_BORDER = 2`. El menú usa `width: max-content` y `max-width` calculado; si hay al menos 160 px a la izquierda del ancla se alinea a la derecha, y si no, a la izquierda. El `max-width` se acota por el espacio disponible en el lado elegido, de modo que el menú nunca se sale por ninguno de los dos lados.
- **Consecuencias**: no hace falta medir el ancho renderizado ni agregar dependencias; ambos bordes quedan correctos por construcción. La lógica es testeable con `node:test`. El ancho real varía según el contenido (entre 160 y 320 px) y el lado de anclaje según la posición del disparador, lo que se verifica como regresión visual.

**ADR-003 — Ancla opcional al contenedor**
- **Contexto**: el menú debe dejar de cubrir el título y los chips, pero no se quiere cambiar el patrón global ni introducir un bottom sheet.
- **Decisión**: `CardMenu` acepta `anchorRef?: RefObject<HTMLElement | null>`. Sin la prop, se ancla al botón (comportamiento actual). En `HomeWorkRequestShowPage`, la tarjeta de título se pasa como ancla; el menú se posiciona debajo de su borde inferior.
- **Consecuencias**: el detalle cumple el criterio de no superposición; los demás consumidores no cambian su punto de anclaje. El menú queda alineado al borde derecho de la tarjeta con un margen mínimo de 8 px respecto del viewport.

**ADR-004 — Flip vertical y scroll interno como fallback**
- **Contexto**: un menú de cuatro opciones mide 178 px; en pantallas muy bajas o con títulos largos puede no entrar debajo del ancla.
- **Decisión**: si no entra debajo, intentar arriba del ancla; si tampoco entra, fijar `top = 8` y `maxHeight = viewportHeight - 16` con `overflow-y-auto`.
- **Consecuencias**: el menú nunca se corta verticalmente; en el caso extremo puede solaparse con el ancla, pero conserva todas las acciones accesibles mediante scroll.

**ADR-005 — Disclosure accesible sin patrón de menú incompleto**
- **Contexto**: se pide revisar `aria-label` y tooltips. Implementar `role="menu"` exige navegación con flechas y gestión de foco completa; un rol a medias es peor que no tenerlo.
- **Decisión**: usar el patrón disclosure: botones nativos, `aria-expanded`, `aria-controls` con un `id` estable (`useId`), `aria-label` traducido en el disparador y `aria-label` completo en la opción de conversión; cierre con Escape y retorno de foco. No se declara `role="menu"` ni `aria-haspopup`.
- **Consecuencias**: accesibilidad mejorada sin prometer un contrato de teclado incompleto; una futura spec puede adoptar el patrón Menu Button completo de APG.

---

## 5. Diseño Técnico

### 5.1 Diagrama de arquitectura

```
HomeWorkRequestShowPage
  ├─ titleCardRef ──────────────┐
  ├─ CardMenu(options, anchorRef)│
  │     ├─ trigger button ───────┘
  │     └─ portal (document.body, position: fixed)
  │           └─ computeCardMenuPosition(anchorRect, viewport, options.length)
  └─ Modal de conversión (sin cambios funcionales)
```

### 5.2 Componentes

#### 5.2.1 `frontend/src/utils/cardMenuPosition.ts` (nuevo)
- **Responsabilidad**: calcular `align`, `offset`, `maxWidth`, `minWidth`, `top` y `maxHeight` de un menú flotante dentro del viewport.
- **Interfaz**:
  ```ts
  export interface CardMenuAnchorRect {
    top: number
    bottom: number
    right: number
    left: number
  }

  export interface CardMenuViewport {
    width: number
    height: number
  }

  export interface CardMenuPosition {
    align: 'left' | 'right'
    offset: number
    maxWidth: number
    minWidth: number
    top: number
    maxHeight: number | null
  }

  export const CARD_MENU_MAX_WIDTH = 320
  export const CARD_MENU_MIN_WIDTH = 160
  export const CARD_MENU_ROW_HEIGHT = 44
  export const CARD_MENU_GAP = 4
  export const CARD_MENU_MARGIN = 8
  export const CARD_MENU_BORDER = 2

  export function cardMenuHeight(optionCount: number): number
  export function computeCardMenuPosition(input: {
    anchor: CardMenuAnchorRect
    viewport: CardMenuViewport
    optionCount: number
  }): CardMenuPosition
  ```
- **Reglas**:
  - `usableWidth = max(0, viewport.width - 2 * CARD_MENU_MARGIN)`.
  - `rightEdge = clamp(anchor.right, CARD_MENU_MARGIN, viewport.width - CARD_MENU_MARGIN)`.
  - `leftEdge = clamp(anchor.left, CARD_MENU_MARGIN, viewport.width - CARD_MENU_MARGIN)`.
  - `roomLeft = max(0, rightEdge - CARD_MENU_MARGIN)`.
  - `roomRight = max(0, viewport.width - leftEdge - CARD_MENU_MARGIN)`.
  - Si `roomLeft >= min(CARD_MENU_MIN_WIDTH, usableWidth)`: `align = 'right'`, `offset = viewport.width - rightEdge`, `maxWidth = min(CARD_MENU_MAX_WIDTH, usableWidth, roomLeft)`.
  - Si no: `align = 'left'`, `offset = leftEdge`, `maxWidth = min(CARD_MENU_MAX_WIDTH, usableWidth, roomRight)`.
  - `minWidth = min(CARD_MENU_MIN_WIDTH, maxWidth)`.
  - `height = optionCount * CARD_MENU_ROW_HEIGHT + CARD_MENU_BORDER`.
  - `below = anchor.bottom + CARD_MENU_GAP`; si `below + height <= viewport.height - CARD_MENU_MARGIN`, usar `top = below`, `maxHeight = null`.
  - Si no, `above = anchor.top - height - CARD_MENU_GAP`; si `above >= CARD_MENU_MARGIN`, usar `top = above`, `maxHeight = null`.
  - Si no, `top = CARD_MENU_MARGIN`, `maxHeight = viewport.height - 2 * CARD_MENU_MARGIN`.
  - Si `viewport.width <= 2 * CARD_MENU_MARGIN` o `height <= 0`, devolver valores seguros (`align = 'left'`, `offset = CARD_MENU_MARGIN`, `maxWidth = 0`, `minWidth = 0`, `maxHeight = 0`) sin `NaN`.
- **Dependencias**: ninguna.
- **Ubicación**: `frontend/src/utils/cardMenuPosition.ts`.

#### 5.2.2 `frontend/src/components/CardMenu.tsx` (modificado)
- **Responsabilidad**: renderizar el disparador y el menú flotante.
- **Cambios**:
  - Nuevas props: `anchorRef?: RefObject<HTMLElement | null>`.
  - `CardMenuOption` agrega `ariaLabel?: string`.
  - Obtener `t` de `useI18nStore` para `aria-label={t('app.actions')}`.
  - Estado `pos` pasa a `CardMenuPosition | null`.
  - `toggle()` toma `anchorRef.current?.getBoundingClientRect() ?? btnRef.current.getBoundingClientRect()` y llama a `computeCardMenuPosition` con `document.documentElement.clientWidth`, `window.innerHeight` y `options.length`.
  - El portal usa `style={{ position: 'fixed', top, ...(align === 'right' ? { right: offset } : { left: offset }), maxWidth, minWidth, width: 'max-content', maxHeight, zIndex: 50 }}`. Se reemplaza `overflow-hidden` por `overflow-x-hidden` y se agrega `overflow-y-auto` solo cuando `maxHeight` no es `null`. Se elimina `min-w-40` del className para que no compita con el `minWidth` calculado.
  - La opción usa `min-h-11` (44 px), `text-left`, `gap-2`, `px-3 py-2`; el ícono `shrink-0`; la etiqueta `<span className="min-w-0 flex-1 truncate text-left">`.
  - `aria-label={opt.ariaLabel}` en el botón de opción; se conserva `title={opt.hint}`.
  - `aria-expanded={open}` y `aria-controls={menuId}` en el disparador; `menuId` se obtiene con `useId()` y se aplica al contenedor del portal.
  - `useEffect` con `keydown` para cerrar con `Escape` y enfocar el disparador.
- **Dependencias**: `react`, `react-dom`, `./Icons`, `../stores/i18nStore`, `../utils/cardMenuPosition`.
- **Ubicación**: `frontend/src/components/CardMenu.tsx`.

#### 5.2.3 `frontend/src/pages/HomeWorkRequestShowPage.tsx` (modificado)
- **Responsabilidad**: detalle del Reporte.
- **Cambios**:
  - `const titleCardRef = useRef<HTMLDivElement>(null)`.
  - La tarjeta de título recibe `ref={titleCardRef}`.
  - `<CardMenu options={menu} anchorRef={titleCardRef} />`.
  - La opción de conversión pasa a:
    ```ts
    {
      label: t('homeWorkRequest.convert_action'),
      hint: t('homeWorkRequest.convert'),
      ariaLabel: t('homeWorkRequest.convert'),
      icon: 'wrench',
      onClick: () => setConvertOpen(true),
    }
    ```
  - El modal conserva `t('homeWorkRequest.convert_title')`, `t('homeWorkRequest.convert_hint')` y `t('homeWorkRequest.convert')` en el botón primario.
- **Ubicación**: `frontend/src/pages/HomeWorkRequestShowPage.tsx`.

#### 5.2.4 i18n
- **Archivos fuente**: `frontend/public/i18n/es.json` y `frontend/public/i18n/en.json`.
- **Clave nueva**: `homeWorkRequest.convert_action`.
- **Valores**: `"A reparación"` / `"To repair"`.
- **Claves existentes que no cambian**: `homeWorkRequest.convert` («Convertir a reparación» / «Convert to repair»), `convert_title`, `convert_hint`, `app.actions`.
- **Generados**: `frontend/src/i18n/{es,en}.json` y `public/i18n/{es,en}.json` se actualizan con `npm run build`; no se editan a mano.

### 5.3 Modelo de datos

Sin cambios. No se agregan tablas, columnas, migraciones ni entidades.

### 5.4 APIs / Contratos

Sin cambios. No se agregan ni modifican endpoints. El endpoint existente de conversión (`POST /api/homes/{id}/workrequests/{work_request_id}/convert`, ya mapeado en `docs/mcp/tools/impact.json`) no cambia su contrato.

### 5.5 Dependencias

- **Internas**: `CardMenu`, `HomeWorkRequestShowPage`, store de i18n, utilidad nueva de geometría.
- **Externas**: ninguna nueva. Se usan React, React DOM y Tailwind ya presentes.

---

## 6. Impacto en tools MCP

El cambio es exclusivamente de presentación en el frontend estático (`CardMenu`, página de detalle, i18n y una utilidad de cálculo). No modifica handlers, rutas, servicios, modelos, migraciones ni contratos de tools MCP.

| Tool | ¿Afectada? | Motivo / ruta de dependencia | Contrato |
|---|---|---|---|
| `home_work_request_list` | No | La tool lee datos del backend; no consume el componente ni las claves i18n | Sin cambios |
| `home_work_request_get` | No | Ídem; el payload y el esquema no cambian | Sin cambios |
| `home_work_request_create` | No | Ídem; no se toca el endpoint ni el servicio | Sin cambios |
| `home_work_request_update` | No | Ídem | Sin cambios |
| `home_work_request_status` | No | Ídem; el cambio de estado sigue saliendo del mismo endpoint | Sin cambios |
| `home_work_request_convert` | No | El modal y el endpoint de conversión no cambian; solo cambia la etiqueta visible del menú | Sin cambios |
| `home_work_request_attachment_add` | No | No se toca la evidencia ni su endpoint | Sin cambios |
| `home_work_request_attachment_delete` | No | Ídem | Sin cambios |
| `home_work_request_attachment_list` | No | Ídem | Sin cambios |
| `home_work_request_attachment_upload_link` | No | Ídem | Sin cambios |

**Validación subagente**: `explore` — sesión `ses_dd787aa42ffeLxFF5l6eCFfG3N` — veredicto: **ninguna tool MCP afectada y ningún contrato cambia**. Las diez tools `home_work_request_*` declaran dependencias solo backend (`internal/mcp/api/home_work_request.go`, `internal/mcp/tools/workrequest/`, `internal/modules/home/workrequest/*`, `internal/modules/home/maintenance/*` y migración `0063` para evidencia); ninguna entrada de `impact.json` incluye `frontend/**` ni `frontend/public/i18n/**`. `contracts.json` describe esquemas backend, no etiquetas de UI, y `crud-coverage.json` no contiene la entidad. `./scripts/check-mcp-impact.sh --files frontend/src/components/CardMenu.tsx frontend/src/pages/HomeWorkRequestShowPage.tsx frontend/src/utils/cardMenuPosition.ts frontend/tests/cardMenuPosition.test.ts frontend/public/i18n/es.json frontend/public/i18n/en.json` devolvió `[mcp-impact] sin tools afectadas` (código 0). Limitación conocida: el guardrail no analiza frontend por diseño; el veredicto se basa además en la revisión de manifiesto y contrato.
**Manifest**: `docs/mcp/tools/impact.json`
**Contrato**: `docs/mcp/tools/contracts.json`

### 6.1 Cobertura CRUD

Sin entidades CRUD. No se crean, leen, actualizan ni eliminan entidades desde esta spec; no se modifica `docs/mcp/tools/crud-coverage.json`. Se verificó que ese archivo no contiene una entrada de reportes de vivienda; es una omisión preexistente, no introducida por este cambio de UI, y queda fuera de alcance.

---

## 7. Criterios de Aceptación

### 7.1 Funcionales

- [ ] **CA-UI-LABEL**: En el detalle de un Reporte, la opción de conversión muestra exactamente «A reparación» en español y «To repair» en inglés, en una sola línea, sin `…` ni salto de línea, a 320 px de ancho.
- [ ] **CA-UI-ALIGN**: El texto de todas las opciones del menú está alineado a la izquierda; ninguna etiqueta de una línea aparece centrada.
- [ ] **CA-UI-ROW**: Las cuatro opciones (Editar, A reparación, Descartar, Eliminar) tienen la misma altura (≥ 44 px); el ícono `wrench` mide 16×16 px, está a la izquierda del texto y centrado verticalmente.
- [ ] **CA-UI-WIDTH**: El menú se renderiza con `width: max-content` acotado por `max-width` ≤ 320 px; se alinea al lado con espacio (derecha si hay ≥ 160 px a la izquierda del ancla; si no, izquierda) y sus dos bordes quedan a ≥ 8 px del viewport.
- [ ] **CA-UI-VIEWPORT**: En 320, 360, 390 y 430 px de ancho, el menú no produce scroll horizontal y su caja completa queda dentro del viewport; si una etiqueta excede el ancho disponible, muestra `…` en lugar de cortarse.
- [ ] **CA-UI-OVERLAY**: En el detalle del Reporte, al abrir el menú, la parte superior del menú queda por debajo del borde inferior de la tarjeta de título; el título y los chips Reportado/categoría/prioridad quedan visibles y no son cubiertos.
- [ ] **CA-UI-FALLBACK**: Si no hay espacio debajo del ancla, el menú se abre encima; si tampoco entra, se muestra con scroll interno y todas las opciones son alcanzables.
- [ ] **CA-UI-I18N**: `homeWorkRequest.convert_action` existe como string en `frontend/public/i18n/es.json` y `en.json`; `npm run check:i18n` pasa; el modal sigue mostrando «Convertir a reparación».
- [ ] **CA-UI-A11Y**: El disparador tiene `aria-label` «Acciones»/«Actions», `aria-expanded` y `aria-controls` apuntando al menú; la opción de conversión tiene `aria-label` «Convertir a reparación»; `Escape` cierra el menú y enfoca el disparador.
- [ ] **CA-UI-EDIT-LABEL**: La opción de edición sigue siendo `app.edit` («Editar»).
- [ ] **CA-UI-DARKMODE**: El menú es legible en tema oscuro y claro; fondo, borde y textos usan tokens (`bg-card`, `border-border`, `text-text`, `text-text-secondary`).
- [ ] **CA-UI-REGRESSION**: Los menús de `HomeWorkRequestTab`, `HomeShowPage` y `BudgetPage` abren dentro del viewport y no pierden opciones.
- [ ] **CA-SEC-SYNTHETIC**: Las pruebas manuales usan datos `demo-*` (`Casa Demo`, `Reporte Demo`) y no PII real.

### 7.2 No funcionales

- [ ] **CA-ARCH-STACK**: No se agregan dependencias en `frontend/package.json` ni en `go.mod`.
- [ ] **CA-ARCH-IHOST**: El bundle no incorpora librerías nuevas; el cambio no afecta RAM/CPU del iHost.
- [ ] **CA-TEST-LOCAL**: `go build ./...`, `go test ./...`, `cd frontend && npm test`, `npm run check:ui`, `npm run check:i18n`, `npm run check:numbers` y `npm run build` pasan.
- [ ] **CA-TEST-GEOMETRY**: `frontend/tests/cardMenuPosition.test.ts` cubre borde derecho, viewport angosto, apertura debajo, flip arriba y fallback con scroll.
- [ ] **CA-TEST-SERVER**: El server local responde `/health` y la página se valida con usuario de prueba en 320/360/390/430 px, oscuro y claro.
- [ ] **CA-DELIV-WORKTREE**: El trabajo se hizo en `/home/paulomcnally/github/p40la-ihost-spec-173`, rama `feature/SPEC-173`.
- [ ] **CA-DELIV-COMMIT**: El commit usa el prefijo `SPEC-173:` y no se usó `--no-verify`.

### 7.3 Testing

- **Unit tests**: `frontend/tests/cardMenuPosition.test.ts` con `node:test`:
  1. viewport 360×640, ancla con `right = 348` → `align = 'right'`, `offset = 12` y `maxWidth = 320`.
  2. viewport 320×568, ancla con `right = 312` → `align = 'right'`, `offset = 8` y `maxWidth = 304`.
  3. viewport 250×480, ancla con `right = 242` → `align = 'right'`, `offset = 8`, `maxWidth = 234` y `minWidth = 160`, sin valores negativos.
  4. viewport 360×640, ancla `inline` con `left = 8` y `right = 40` → `align = 'left'`, `offset = 8` y `maxWidth = 320` (no se fuerza a la derecha).
  5. ancla con espacio debajo → `top = anchor.bottom + 4`.
  6. ancla sin espacio debajo y con espacio arriba → `top = anchor.top - height - 4`.
  7. sin espacio arriba ni abajo → `top = 8` y `maxHeight = viewport.height - 16`.
  8. `cardMenuHeight(4) === 178`.
- **Integration tests**: no hay framework de integración; la verificación es manual con el server local.
- **E2E tests**: no aplica (no hay Playwright/Vitest en el repo).
- **Carga/Performance**: no aplica; el cálculo es O(1) y no hay llamadas de red nuevas.

---

## 8. Plan de Implementación

### 8.1 Fases

| Fase | Descripción | Estimación | Dependencias |
|---|---|---|---|
| 1 | Crear `cardMenuPosition.ts` y sus tests; correr `npm test` | 0.5 día | Ninguna |
| 2 | Modificar `CardMenu.tsx` (ancho, filas, alineación, ARIA, Escape, anclaje) | 0.5 día | Fase 1 |
| 3 | Modificar `HomeWorkRequestShowPage.tsx` (ref de tarjeta, etiqueta corta, aria/hint) | 0.25 día | Fase 2 |
| 4 | Agregar `convert_action` en i18n es/en y correr `npm run build` | 0.25 día | Fase 3 |
| 5 | Verificación manual en 320/360/390/430 px, oscuro/claro; regresión de menús; checks y commit | 0.5 día | Fases 1–4 |

### 8.2 Milestones

1. **MVP**: etiqueta corta, una línea, alineación izquierda, filas uniformes y menú dentro del viewport en el detalle.
2. **V1.0**: anclaje a la tarjeta, ARIA/Escape, tests de geometría, regresión de consumidores y build/i18n verificado.

---

## 9. Riesgos y Mitigaciones

| Riesgo | Probabilidad | Impacto | Mitigación |
|---|---|---|---|
| El ancho variable (`max-content`) y el lado de anclaje cambian el aspecto de menús en otras 35 páginas | Media | Bajo | Verificación visual de `HomeWorkRequestTab`, `HomeShowPage` y `BudgetPage`; el ancho queda entre 160 y 320 px y ambos bordes quedan a ≥ 8 px. Los menús `inline` cerca del borde izquierdo se alinean a la izquierda |
| Alguna etiqueta existente supera el `max-width` disponible y se trunca con `…` | Baja | Medio | Se revisan las etiquetas de todos los consumidores; las largas conservan `title`/`hint`; `max-width` llega a 320 px, suficiente para las etiquetas actuales |
| El anclaje a la tarjeta hace que el menú tape la sección «Detalle» | Media | Bajo | Es una superposición estándar de un menú flotante; el criterio solo exige no tapar título/chips; el menú se cierra al elegir o hacer click fuera |
| `document.documentElement.clientWidth` / `window.innerHeight` difieren del viewport visual en iOS | Baja | Medio | Se valida en Safari/Chrome móvil; el clamp deja 8 px de margen y el fallback vertical evita cortes. El menú no tiene inputs, así que el teclado no altera el alto |
| El build pisa `frontend/src/i18n` y `public/i18n` | Baja | Bajo | Se edita solo `frontend/public/i18n` y se commitean los generados que el repo ya versiona, tras `npm run build` |
| El menú queda fuera de vista al hacer scroll con el portal abierto | Baja | Bajo | Comportamiento preexistente; el menú se cierra con click fuera y Escape. No se agrega listener de scroll en esta spec |
| Regresión en `size="lg"` o `inline` por el nuevo `min-h-11` | Baja | Bajo | Se conservan las props y se revisan los consumidores que las usan |

---

## 10. Notas y Referencias

- Reglas aplicadas: `docs/rules/00-index.md`, `10-architecture.md`, `20-ui.md`, `30-ux.md`, `50-security.md`, `60-testing.md`, `70-delivery.md`.
- Componente: `frontend/src/components/CardMenu.tsx`.
- Página: `frontend/src/pages/HomeWorkRequestShowPage.tsx`.
- i18n: `frontend/public/i18n/es.json`, `frontend/public/i18n/en.json`.
- Specs previas: `SPEC-164` (reportes de problemas y mantenimiento de viviendas), `SPEC-165` (tools MCP de reportes), `SPEC-171` (legibilidad de cards y uso de `CardMenu`).
- Referencias externas: MDN `white-space`, `text-align`, `position: fixed`; WAI-ARIA Authoring Practices (menús y `aria-haspopup`); Apple HIG (44×44 pt); WCAG 2.5.8 (target size mínimo 24×24 CSS px).

---

## 11. Historial de Cambios

| Fecha | Autor | Descripción |
|-------|-------|-------------|
| 2026-11-29 | Arquitecto de Specs (Paperclip) | Creación inicial de la especificación |
| 2026-11-29 | Arquitecto de Specs (Paperclip) | Estado `pending_execution`; issue de GitHub creado; handoff al Developer |
| 2026-11-29 | Arquitecto de Specs (Paperclip) | Ajuste de geometría: anclaje al lado con espacio para no romper menús `inline` cerca del borde izquierdo |
| 2026-11-29 | DevOps (Paperclip) | QA (AGE-58) y Security (AGE-59) aprobados; estado `pending_release`; listo para merge y release |
| 2026-11-29 | DevOps (Paperclip) | Merge `8982cc13` a `main`; app `v0.5.30` publicada (workflow [46296071837](https://github.com/paulomcnally/p40la-ihost/actions/runs/46296071837)), bump `90c8559a`; estado `released`; issue #176 cerrado; worktree y rama limpiados |
