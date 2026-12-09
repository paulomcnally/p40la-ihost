---
title: "Menús de acciones (3 puntos) alineados y consistentes en mantenimiento, reportes y dispositivos"
id: "SPEC-186"
status: "released"
author: "opencode"
created: "2026-12-08"
updated: "2026-12-08"
github_issue: 189
release: "2026-12-08: app v0.5.41 (workflow 48237019005); MCP y Tailscale sin cambios; merge d98dcaa6; bump 8f161c32; issue #189 cerrado"
---

# Menús de acciones (3 puntos) alineados y consistentes en mantenimiento, reportes y dispositivos

**ID**: SPEC-186<br>
**Estado**: released<br>
**Release**: 2026-12-08 — app `v0.5.41` (workflow [48237019005](https://github.com/paulomcnally/p40la-ihost/actions/runs/48237019005)); MCP y Tailscale sin cambios; merge `d98dcaa6`; bump `8f161c32`; issue #189 cerrado<br>
**Autor**: opencode<br>
**Creado**: 2026-12-08<br>
**Actualizado**: 2026-12-08<br>

---

## 1. Resumen Ejecutivo

En el detalle de una vivienda (`/home/:id`) conviven cinco tabs con acción de alta: **Finanzas** (sin alta), **Gastos comunes**, **Alquiler**, **Mantenimiento**, **Reportes** y **Dispositivos**. El menú de tres puntos que dispara el alta se ve distinto según el tab: en **Alquiler** aparece a la derecha y con el estilo de tarjeta (círculo con borde y fondo `bg-card`); en **Mantenimiento** y **Reportes** usa el mismo estilo pero cae a la **izquierda** en pantallas angostas; y en **Dispositivos** queda a la izquierda y además **sin borde ni fondo**, con otro tamaño, porque usa un componente distinto (`CreateMenu` sin cromo) que el resto del sistema.

El usuario reportó exactamente eso: «en alquiler de casas los tres puntos aparecen a la derecha como corresponde; en mantenimiento, reportes y dispositivos aparecen a la izquierda; además el menú de dispositivos no se ve igual a los otros», y pidió tomar como referencia el patrón de los autos, donde el menú forma parte de la tarjeta. La causa es doble: (a) los tabs de Mantenimiento y Reportes colocan el menú como segundo hijo de un contenedor `flex-col` con `sm:justify-between`, por lo que en móvil el botón queda alineado a la izquierda; (b) Mantenimiento y Reportes usan `CardMenu inline` mientras Dispositivos usa `CreateMenu`, dos implementaciones con tamaño y cromo distintos.

La spec unifica el control: **los tres tabs usan `CreateMenu`** (el componente que exige `UI-CREATE-MENU`), lo alinean al borde derecho del contenido en todos los anchos y `CreateMenu` adopta el cromo del patrón que el usuario aprobó (`CardMenu inline`: borde, fondo de tarjeta, ícono secundario) con área táctil de 44×44 px. El resultado esperado: el mismo ícono, tamaño, borde, color y alineación en los cinco tabs de la página, sin cambios de comportamiento, datos ni backend.

El cambio es **solo frontend** (JSX, clases Tailwind y accesibilidad del menú). No toca backend, DB, migraciones, i18n nuevo ni tools MCP. Impacto en el iHost: nulo; no agrega dependencias, no agrega requests y el bundle no crece de forma significativa.

---

## 2. Cumplimiento de reglas

Reglas del proyecto aplicables (índice: `docs/rules/00-index.md`). Las reglas no se copian: se citan por ID. La spec toca **frontend, UI, UX, i18n y accesibilidad**; no toca backend, DB, migraciones ni MCP.

| Regla | Cómo la cumple la spec | Criterio |
|---|---|---|
| `ARCH-STACK` | React + TypeScript + Tailwind existentes; sin dependencias nuevas | `CA-ARCH-STACK` |
| `ARCH-FOLDERS` | Solo se editan componentes en `frontend/src/components/` y la página `HomeShowPage.tsx`; se regenera `public/` | `CA-ARCH-FOLDERS` |
| `ARCH-IHOST` | Sin procesos, requests ni RAM adicionales en el iHost | `CA-ARCH-IHOST` |
| `ARCH-LAYERS` | **N/A**: no se agrega lógica de negocio ni acceso a datos; solo presentación | — |
| `ARCH-CONFIG` / `ARCH-GO` / `ARCH-MODULES` / `ARCH-MCP-TOOLS-MAP` | **N/A**: no hay backend, módulos, configuración Go ni tools MCP involucrados | — |
| `UI-CREATE-MENU` | Los tres tabs usan `CreateMenu` de 3 puntos alineado a la derecha; no hay botones «Crear»/«+» en header ni en estados vacíos | `CA-UI-CREATE-MENU` |
| `UI-LIST-PATTERN` | Las cards de ítem mantienen `CardMenu`; no se agregan formularios inline | `CA-UI-LIST-PATTERN` |
| `UI-STYLE` | Botón circular `rounded-full`, panel `rounded-ios-sm` + `shadow-ios-lg`, hover y tokens del tema | `CA-UI-STYLE` |
| `UI-INPUT-TOKENS` | Borde `border-border`, fondo `bg-card`, ícono `text-text-secondary`; sin colores hardcodeados | `CA-UI-INPUT-TOKENS` |
| `UI-DARKMODE` | Botón, ícono y panel verificados en claro y oscuro | `CA-UI-DARKMODE` |
| `UI-I18N` | Nombre accesible desde `app.actions` y título por defecto desde `app.create`; sin claves nuevas ni literales hardcodeados | `CA-UI-I18N` |
| `UI-EDIT-LABEL` | Las opciones de edición siguen con `app.edit` («Editar») | `CA-UI-EDIT-LABEL` |
| `UI-TABS` | No se modifica `Tabs.tsx` ni se agregan tabs | `CA-UI-TABS` |
| `UI-GUARDRAIL` | `npm run check:ui` pasa; no se agregan `<select>` ni checkbox nativos | `CA-UI-GUARDRAIL` |
| `UI-SELECT` / `UI-SELECT-ADD` / `UI-NUMBER-INPUT` / `UI-PHONE-INPUT` / `UI-TOGGLE` | **N/A**: la spec no agrega ni modifica selectores, campos numéricos, teléfonos ni booleanos | — |
| `UX-DETAIL-ACTIONS` | Editar/Eliminar (y Archivar/Restaurar en dispositivos) siguen dentro del `CardMenu`; no hay íconos sueltos | `CA-UX-DETAIL-ACTIONS` |
| `UX-EMPTY` | **N/A**: los estados vacíos no se tocan; el alta ya vive en el menú de 3 puntos y no se agregan botones directos | — |
| `UX-DETAIL-READONLY` / `UX-BACK` / `UX-PREREQ` / `UX-FORMS` / `UX-MODAL` / `UX-MODAL-CONFIRM` / `UX-LOADING` / `UX-FEEDBACK` | **N/A**: no se agregan rutas, detalles, prerrequisitos, formularios, modales, estados de carga ni feedback nuevos; las acciones y sus toasts no cambian | — |
| `DATA-MIGRATIONS` / `DATA-SQLITE` / `DATA-PROTECTED-SCHEMA` / `DATA-PROD-WRITE` / `DATA-SSH` | **N/A**: no hay DB, migraciones ni acceso a datos | — |
| `DATA-NO-DROP` | No se toca `data/app.db`; la prueba corre con `DATA_DIR` en `/tmp` | `CA-DATA-NO-DROP` |
| `DATA-PRODCOPY` | **N/A**: el resultado no depende de datos de producción; se usan datos sintéticos | `CA-DATA-PRODCOPY` |
| `SEC-NO-PII` | Sin PII en código, capturas, tests ni commits | `CA-SEC-NO-PII` |
| `SEC-SYNTHETIC` | Datos de prueba y capturas con «Casa Demo», «Mantenimiento Demo», «Reporte Demo», «Dispositivo Demo» | `CA-SEC-SYNTHETIC` |
| `SEC-COMMIT` | `git diff --cached` solo contiene `.tsx`, artefactos de `public/` y la spec | `CA-SEC-COMMIT` |
| `SEC-HOOKS` | Hooks instalados; commit sin `--no-verify` | `CA-SEC-HOOKS` |
| `SEC-LOGS` | No se agregan logs con datos de entidades | `CA-SEC-LOGS` |
| `SEC-INCIDENT` / `SEC-PRODCOPY` | **N/A**: no se manipulan secretos ni copias de producción; si ocurriera, aplica el procedimiento de incidente | — |
| `TEST-LOCAL` | `npm test`, `check:ui`, `check:i18n`, `check:numbers`, `npm run build`, `go build ./...`, `go test ./...` | `CA-TEST-LOCAL` |
| `TEST-SERVER` | `./scripts/check-server.sh` en el puerto aislado de la spec | `CA-TEST-SERVER` |
| `TEST-TESTUSER` | Prueba autenticada con `./scripts/create-test-user.sh` y DB en `/tmp` | `CA-TEST-TESTUSER` |
| `TEST-USER-FLOW` | Se pregunta 🤖 antes de cerrar; los criterios se marcan con la confirmación del usuario | `CA-TEST-USER-FLOW` |
| `TEST-KILLALL` | El server se detiene por PID propio; nunca `killall`/`pkill` sobre otras sesiones | `CA-TEST-KILLALL` |
| `TEST-CHECKLIST` | Checklist de `docs/rules/60-testing.md` completa antes de `pending_release` | `CA-TEST-CHECKLIST` |
| `TEST-ROBOT` | Las preguntas de flujo usan 🤖 | `CA-TEST-ROBOT` |
| `TEST-MCP-CONTRACT` | **N/A**: no se toca MCP; `go test ./...` igual corre el contrato sin cambios | — |
| `DELIV-WORKTREE` | Trabajo en `../p40la-ihost-spec-186` sobre `feature/SPEC-186`; `./scripts/check-worktree.sh` verde | `CA-DELIV-WORKTREE` |
| `DELIV-PARALLEL` | No se tocan ramas ni worktrees ajenos | `CA-DELIV-PARALLEL` |
| `DELIV-CONFIRM` | Merge y push con confirmación explícita; sin `--force` | `CA-DELIV-CONFIRM` |
| `DELIV-COMMIT` | Commits con formato `SPEC-186: ...` | `CA-DELIV-COMMIT` |
| `DELIV-HOOKS` | Hooks instalados e idempotentes | `CA-DELIV-HOOKS` |
| `DELIV-LABELS` | Labels `spec/draft` → `spec/pending-execution` → `spec/in-progress` → `spec/pending-release` → `spec/released` | `CA-DELIV-LABELS` |
| `DELIV-RELEASE` | Merge, push, tracker, label, cierre y limpieza en el mismo ciclo | `CA-DELIV-RELEASE` |
| `DELIV-CHECKRELEASE` | `/spec-check-release` ejecutado tras el release | `CA-DELIV-CHECKRELEASE` |
| `DELIV-MCP-IMPACT` | `./scripts/check-mcp-impact.sh --files` antes de codificar y `--staged --gate` antes del commit | `CA-DELIV-MCP-IMPACT` |
| `DELIV-MCP-IMPACT-SUBAGENT` | Sección 6.6 con agente, sesión y veredicto | `CA-DELIV-MCP-IMPACT-SUBAGENT` |
| `DELIV-MCP-CRUD` | `### 6.4 Cobertura CRUD` declara «Sin entidades CRUD» | `CA-DELIV-MCP-CRUD` |
| `DELIV-MCP-DOCS` / `DELIV-MCP-DOCS-SUBAGENT` | **N/A**: no se crean ni modifican tools MCP ni su documentación | — |
| `DELIV-DOCKER` | **N/A**: no se modifica el Dockerfile; `release.sh` publica la imagen multi-arch como siempre | — |
| `DELIV-DEPLOY` | El deploy al iHost lo autoriza el usuario; se verifica `/health` | `CA-DELIV-DEPLOY` |
| `DELIV-ESCALATION` | **N/A**: la spec no prevé bloqueo mayor a 3 días | — |

> Las reglas no listadas no aplican porque la spec no toca su dominio.

---

## 3. Requerimientos

### 3.1 Requerimientos Funcionales (P0 - Obligatorios)

1. **REQ-001 — Un solo componente de alta en los tabs.** En los tabs **Mantenimiento**, **Reportes** y **Dispositivos** de `/home/:id`, el menú de acciones de alta (tres puntos) DEBE ser `frontend/src/components/CreateMenu.tsx` (`UI-CREATE-MENU`). Mantenimiento y Reportes DEJAN de usar `CardMenu inline` para el alta.
2. **REQ-002 — Alineación a la derecha en todos los anchos.** El botón de alta DEBE quedar pegado al borde derecho del contenido del tab en todos los anchos de 360 px a 1440 px, con una tolerancia de 1 px respecto del borde derecho de la fila de filtros/tarjetas:
   - **≥ 640 px** (`sm`): en la misma fila que los filtros, alineado al extremo derecho (`justify-between`), centrado verticalmente con los filtros (±2 px).
   - **< 640 px**: debajo de los filtros, alineado a la derecha; el botón NO puede quedar alineado a la izquierda ni ocupar todo el ancho de la fila (el contenedor NO debe estirarlo).
3. **REQ-003 — Paridad visual entre los tres tabs.** Los botones de alta de Mantenimiento, Reportes y Dispositivos DEBEN verse idénticos: mismo componente, mismo tamaño, mismo borde, mismo fondo, mismo ícono y mismo color. En particular, el de **Dispositivos** deja de verse distinto (hoy es un botón de 36 px sin borde ni fondo).
4. **REQ-004 — El cromo de referencia.** El botón de `CreateMenu` DEBE usar el cromo del menú que el usuario aprobó (`CardMenu inline`, patrón de autos y del tab Alquiler) y el piso de área táctil ya establecido en el proyecto (`SPEC-171`):
   - caja **44×44 px** (`w-11 h-11`), `rounded-full` (el patrón previo medía 40 px; se adopta 44 px por Apple HIG y por el precedente de SPEC-171, sin cambiar el resto del cromo);
   - `border border-border` y fondo `bg-card`;
   - ícono `more` de **20 px** (`w-5 h-5`) con `text-text-secondary`;
   - `hover:bg-bg` y transición de color;
   - sin sombra propia; el panel del menú conserva `shadow-ios-lg`.
5. **REQ-005 — Panel del menú.** El panel DEBE:
   - abrir alineado al borde derecho del botón (`right: 0`) con separación vertical de 4 px (`mt-1`);
   - usar `bg-card`, `border border-border`, `rounded-ios-sm`, `shadow-ios-lg`, `z-50`;
   - tener filas de **alto mínimo 44 px** (`min-h-11`), ícono de 16 px y texto alineado a la izquierda;
   - no quedar recortado ni salirse del viewport a 360 px de ancho.
6. **REQ-006 — Contenido del menú intacto.** Las opciones y sus destinos no cambian:
   - Mantenimiento: `homeMaintenance.new` → `/home/:id/maintenances/new`.
   - Reportes: `homeWorkRequest.new` → `/home/:id/workrequests/new`.
   - Dispositivos: `homeDevice.new` → `/home/:id/devices/new`.
   Las etiquetas i18n existentes se conservan; no se renombran acciones.
7. **REQ-007 — Menús de cada tarjeta sin regresión.** Los menús de acciones de cada ítem (`CardMenu` no inline, `absolute top-3 right-3 z-50`) mantienen su posición (esquina superior derecha **dentro** de la tarjeta), sus opciones y su ancho. El contenido de la tarjeta conserva el espacio reservado (`pr-10`) para no quedar debajo del botón.
8. **REQ-008 — Ninguna regresión en el resto de la app.** Los 22 consumidores actuales de `CreateMenu` (casas, autos, bancos, servicios, deudas, presupuestos, gastos, notificaciones, etc.) siguen funcionando: mismo disparador, mismas opciones, mismo destino y sin recortes ni saltos de layout por el cromo o el tamaño nuevos.
9. **REQ-009 — Alquiler con el mismo componente.** El tab **Alquiler** de `/home/:id` DEJA de usar `CardMenu inline` para el alta y usa `CreateMenu` con sus dos opciones actuales (crear contrato, crear reserva), conservando la alineación a la derecha que el usuario aprobó. El cambio es necesario para que toda la página use el mismo botón de 44 px (REQ-004): el ícono, el cromo y el destino no cambian; solo el tamaño (+4 px) y el panel (de portal a `absolute` en una barra sin recortes).
10. **REQ-010 — Accesibilidad del menú de alta.** `CreateMenu` DEBE exponer:
    - nombre accesible traducido: `aria-label` = `title` recibido o `t('app.actions')` («Acciones»/«Actions»);
    - `aria-haspopup="menu"` y `aria-expanded={open}` sincronizado;
    - cierre con **Escape** devolviendo el foco al botón;
    - cierre por click fuera (comportamiento actual);
    - foco visible por teclado en el botón.
11. **REQ-011 — i18n del título por defecto.** El título por defecto del menú deja de ser el literal «Crear» y pasa a `t('app.create')` («Crear»/«Create»). No se agregan claves i18n nuevas; toda clave usada existe como string en `es.json` y `en.json`.

### 3.2 Requerimientos Funcionales (P1 - Importantes)

12. **REQ-012 — Gastos comunes.** El tab **Gastos comunes** (visible solo si la vivienda tiene `residential_id`) ya usa `CreateMenu`; se corrige su alineación para que el botón quede a la derecha también en móvil, con el mismo patrón que los otros tabs.

### 3.3 Requerimientos Funcionales (P2 - Deseables)

13. **REQ-013 — Barrido de paridad.** Si al unificar los tres tabs quedan otros tabs de la misma página o páginas de listado con `CardMenu inline` para el alta (por ejemplo los tabs de `AutoShowPage`), se documenta la lista en el handoff como deuda conocida para una spec futura. **No** se convierten en esta spec: el alcance es la página de vivienda y el componente.

### 3.4 Requerimientos No Funcionales

- **Rendimiento**: sin cambios medibles; no hay requests nuevos, ni cálculo, ni estado global adicional. El menú sólo agrega unos pocos nodos al DOM cuando está cerrado (un botón).
- **Seguridad**: sin endpoints, permisos ni datos nuevos. No se registran datos de entidades en logs.
- **Accesibilidad**: nombre accesible, `aria-expanded`, Escape y foco visible; área táctil del botón 44×44 px y filas del panel ≥44 px. Contraste AA de ícono y texto en ambos temas.
- **Almacenamiento**: nulo; no hay DB, archivos ni migraciones.
- **Disponibilidad**: no aplica (frontend estático).
- **iHost**: cero dependencias nuevas, cero procesos extra; el build se hace fuera del dispositivo.

---

## 4. Investigación y Decisiones Técnicas

### 4.1 Contexto investigado

**Rutas y componentes afectados** (verificados en el repo):

| Vista | Tab | Componente | Alta actual |
|---|---|---|---|
| `/home/:id?tab=maintenance` | Mantenimiento | `frontend/src/components/home/HomeMaintenanceTab.tsx` | `CardMenu inline` (40 px, con borde) en fila `flex-col … sm:justify-between` |
| `/home/:id?tab=reports` | Reportes | `frontend/src/components/home/HomeWorkRequestTab.tsx` + `HomeWorkRequestCard.tsx` | `CardMenu inline` (40 px, con borde) en fila `flex-col … sm:justify-between` |
| `/home/:id?tab=devices` | Dispositivos | `frontend/src/components/home/HomeDeviceTab.tsx` | `CreateMenu` (36 px, sin borde ni fondo) en fila `flex-col … sm:justify-between` |
| `/home/:id?tab=rental` | Alquiler | `frontend/src/pages/HomeShowPage.tsx` | `CardMenu inline` dentro de `<div className="flex justify-end">` |
| `/home/:id?tab=common` | Gastos comunes | `frontend/src/components/home/HomeResidentialTab.tsx` | `CreateMenu` en fila `flex-col … sm:justify-between` |

**Hallazgos estáticos determinantes**:

1. `CardMenu` define el botón con `inline ? 'w-10 h-10 border border-border bg-card' : 'w-8 h-8'` y el contenedor con `inline ? 'relative z-50' : 'absolute top-3 right-3 z-50'` (`frontend/src/components/CardMenu.tsx`). El patrón de tarjeta (menú **dentro** y a la derecha) es el usado por casas, autos y por el menú de cada ítem de los tres tabs afectados.
2. `CreateMenu` define el botón como `w-9 h-9 rounded-full flex … hover:bg-bg` **sin borde ni fondo** y sin `aria-label`/`aria-expanded`; su título por defecto es el literal `'Crear'` (`frontend/src/components/CreateMenu.tsx`). Su panel es `absolute right-0 top-full mt-1 … min-w-44` y sus filas no fijan alto mínimo.
3. En Mantenimiento (`HomeMaintenanceTab.tsx:106`), Reportes (`HomeWorkRequestTab.tsx:201`) y Dispositivos (`HomeDeviceTab.tsx:114`) el menú de alta es el **segundo hijo** de un contenedor `flex flex-col … sm:flex-row sm:items-center sm:justify-between`. En `flex-col` (por defecto, < 640 px) los hijos se estiran a todo el ancho y el botón —de ancho fijo— queda pegado a la **izquierda**; además, el `div.relative` de `CreateMenu` se estira y su panel `right-0` se ancla al borde de la fila en vez del botón. En `sm` y superiores, `justify-between` lo empuja a la derecha. Medido: el corte es exacto en 639 px (izquierda) / 640 px (derecha).
4. El tab Alquiler evita el problema porque envuelve el menú en `<div className="flex justify-end">`, que lo alinea a la derecha en todos los anchos.
5. `UI-CREATE-MENU` (`docs/rules/20-ui.md`) exige `CreateMenu` en todo tab con acción de crear y pide alinearlo a la derecha; `SPEC-166` ya lo aplicó en el tab de Dispositivos. Los tabs de Mantenimiento y Reportes quedaron con `CardMenu inline` desde `SPEC-167`.
6. `docs/mcp/tools/impact.json` no mapea rutas `frontend/` ni `public/i18n/`; cualquier cambio solo-frontend devuelve «sin tools afectadas» (ver 6.5).

**Medición en navegador (evidencia)**: ver tabla 4.1.1.

**Supuestos de interpretación** (a validar con el usuario en QA; si alguno es incorrecto, el alcance cambia):

- **S-1 — «los tres puntos» = el menú de alta del tab.** Es el único control de tres puntos que cambia de lado según el ancho (izquierda en móvil). Los menús de cada tarjeta de ítem ya están en la esquina superior derecha y dentro de la tarjeta (verificado por DOM) y se declaran como **no regresión**, no como defecto.
- **S-2 — «dentro de la tarjeta».** El menú pertenece a la superficie del tab/tarjeta y no flota fuera del contenedor ni se escapa del viewport. No se mueve el alta dentro de cada card: el alta es una acción de la sección, como en autos y en el tab Alquiler.
- **S-3 — «como los autos».** Significa el cromo del menú (círculo con borde, fondo de tarjeta, ícono secundario) y su alineación a la derecha, no la estructura interna de las tarjetas de auto.

**Referencias externas consultadas** (subagente `general`, sesión `ses_da6e71a57ffes3nbALaaUCyIZT`):

- **Ubicación del overflow menu en una tarjeta**: Material Design 3 lo ubica «typically … in the upper-right or lower-right corner of a card»; Apple no define un kebab por tarjeta (sus context menus están ocultos y el More menu vive en la toolbar). La esquina superior derecha es válida como patrón de plataforma, y la spec exige **la misma esquina en todas las tarjetas** (superior derecha). [M3 Cards](https://m3.material.io/components/cards/guidelines) · [Apple Context menus](https://developer.apple.com/design/human-interface-guidelines/context-menus)
- **El disparador pertenece al contenedor de la tarjeta**: el hit area y el foco deben quedar dentro del bounding box de la tarjeta (inferencia de diseño verificable). [M3 Cards](https://m3.material.io/components/cards/guidelines)
- **Alineación del panel al borde derecho del botón**: M3 sólo exige posicionar respecto del trigger y reubicar si se recorta; alinear el trailing edge es convención de design system, verificable con ±1 px salvo flip por viewport. [M3 Menus](https://m3.material.io/components/menus/guidelines)
- **Área táctil**: Apple pide ≥44×44 pt; Material, ≥48×48 dp; el tamaño del glifo no reemplaza el hit area. Por eso el botón de alta se fija en 44×44 px. [Apple Buttons](https://developer.apple.com/design/human-interface-guidelines/buttons) · [M3 Icon buttons](https://m3.material.io/components/icon-buttons/accessibility)
- **Consistencia entre instancias del mismo control**: WCAG 3.2.4 exige identificación consistente (mismo ícono y nombre accesible); NN/g define la consistencia interna como usar los mismos patrones en todo el sistema. Dos botones de tres puntos con distinto tamaño/borde/comportamiento para la misma acción sugieren funciones distintas. Verificación objetiva: mismo componente compartido, mismas dimensiones computadas y mismo comportamiento de apertura. [WCAG 3.2.4](https://www.w3.org/WAI/WCAG22/Understanding/consistent-identification.html) · [NN/g Consistency](https://www.nngroup.com/articles/consistency-and-standards/)

#### 4.1.1 Evidencia renderizada (Chrome headless + CDP)

Medición real con Chrome 158 headless (DPR 1), `public/` commiteado, `DATA_DIR=/tmp/p40la-age107-data`, puerto 8174 y datos sintéticos (`Demo Casa AGE107` con 1 mantenimiento, 1 reporte y 1 dispositivo). Subagente `explore`, sesión `ses_da6e71a66ffeEaJqOgWITknPQR`.

Medición del **botón de crear** de cada tab (`getBoundingClientRect()`), fila de filtros y comportamiento del panel:

| Tab | Viewport | Botón (left→right) | Dist. al borde derecho de la fila | Tamaño | Borde / fondo | Panel al abrir | Veredicto |
|---|---|---|---|---|---|---|---|
| Mantenimiento | 390 | 12→52 | 326 px | 40×40 | 1 px / `bg-card` | 12→172, pegado a la izquierda del botón | ❌ Izquierda |
| Reportes | 390 | 12→52 | 326 px | 40×40 | 1 px / `bg-card` | 12→172 | ❌ Izquierda |
| Dispositivos | 390 | 12→48 | 330 px | 36×36 | 0 px / transparente | **202→378, desprendido del botón (~190 px a la derecha)** | ❌ Izquierda + estilo distinto + panel desprendido |
| Alquiler | 390 | 338→378 | 0 px | 40×40 | 1 px / `bg-card` | 218→378, alineado al botón | ✅ Correcto |
| Mantenimiento | 639 | 12→52 | 575 px | 40×40 | 1 px / `bg-card` | — | ❌ Izquierda |
| Mantenimiento | 640 | 580→620 | 0 px | 40×40 | 1 px / `bg-card` | — | ✅ Derecha |
| Reportes | 639 / 640 | 12→52 / 565→605 | 575 px / 0 px | 40×40 | 1 px / `bg-card` | — | ❌ / ✅ |
| Dispositivos | 639 | 12→48 | 579 px | 36×36 | 0 px / transparente | 451→627, desprendido (~439 px) | ❌ Izquierda |
| Dispositivos | 640 / 1280 | 569→605 / 1224→1260 | 0 px | 36×36 | 0 px / transparente | alineado a la derecha | ⚠️ Posición correcta, estilo distinto |
| Mantenimiento / Reportes | 1280 | 1220→1260 | 0 px | 40×40 | 1 px / `bg-card` | alineado a la derecha | ✅ Derecha |
| Alquiler | 639 / 640 / 1280 | 587→627 / 580→620 / 1220→1260 | 0 px | 40×40 | 1 px / `bg-card` | — | ✅ Correcto |

El corte es exactamente el breakpoint `sm` de Tailwind: **639 px izquierda / 640 px derecha**. La lista de casas (`/home`) también verifica el menú a la derecha en 390 y 1280 (`distRightRow = 0`).

**Menús de cada tarjeta de ítem** (no son el defecto): `CardMenu` no inline, 32×32 px, dentro de la tarjeta y separado 12 px del borde derecho y superior en 390, 639, 640 y 1280 px en los tres tabs.

**Diferencias adicionales medidas entre `CardMenu inline` y `CreateMenu`**:

| Aspecto | `CardMenu inline` | `CreateMenu` |
|---|---|---|
| Caja | 40×40 (`w-10 h-10`) | 36×36 (`w-9 h-9`) |
| Borde | `1px solid rgb(44,44,46)` | `0px` |
| Fondo | `rgb(28,28,30)` (`bg-card`) | transparente |
| Color del ícono | `rgb(142,142,147)` (`text-text-secondary`) | hereda `rgb(242,242,247)` |
| `aria-label` / `aria-expanded` | «Acciones» / sí | no tiene (solo `title="Crear"`) |
| Panel | portal `position: fixed`, filas 44 px, ancho mínimo 160 px | `absolute right-0`, filas ~42 px, `min-w-44` (176 px) |

**Causa raíz confirmada**: el contenedor `flex flex-col … sm:justify-between` estira el ítem (`align-items: stretch` por defecto) en < 640 px. El `div.relative` de `CreateMenu` se estira a todo el ancho de la fila, por lo que (a) el botón queda a la izquierda y (b) el panel `right-0` se ancla al borde derecho de la fila en lugar del botón (visible sobre todo en Dispositivos: 190–439 px de separación).

**Capturas** (en `/tmp/p40la-age107-ui/shots/`): `maintenance-390x844.png`, `reports-390x844.png`, `devices-390x844.png`, `rental-390x844.png`, `*-menu-open.png`, `*-items.png` y equivalentes `-1280x800`.

**No verificado**: la lista `/autos` se midió sin datos (estado vacío, sin `CreateMenu`); su posición se infiere del código y del patrón de `/home`. Solo Chrome headless (no Safari/Firefox) y un ítem por tab.

### 4.2 Opciones evaluadas

| Opción | Pros | Contras | Decisión |
|---|---|---|---|
| **A. Pasar Dispositivos a `CardMenu inline`** y dejar Mantenimiento/Reportes como están | Cambio mínimo; iguala el cromo al patrón de autos | Mantiene `CardMenu` para el alta, que `UI-CREATE-MENU` prohíbe; no corrige la alineación izquierda en móvil | ❌ Rechazada |
| **B. Unificar todo en `CreateMenu` sin cambiar su cromo** | Cumple la regla; los tres tabs idénticos entre sí | Deja el alta sin borde ni fondo (36 px) distinta del tab Alquiler y del patrón de autos; el usuario seguiría viendo dos estilos en la misma página | ❌ Rechazada |
| **C. Unificar en `CreateMenu`, alinear a la derecha y que `CreateMenu` adopte el cromo de `CardMenu inline` con área táctil de 44 px** | Cumple `UI-CREATE-MENU`, iguala el patrón aprobado en los cinco tabs y deja un único cromo de alta en toda la app; cumple el piso de 44 px de SPEC-171 y Apple HIG | Cambia el aspecto del botón de alta en los 22 consumidores actuales de `CreateMenu` (de 36 px sin cromo a 44 px con borde y fondo) | ✅ Seleccionada |
| **D. Cambiar la regla `UI-CREATE-MENU` para permitir `CardMenu inline`** | Evita tocar `CreateMenu` | Cambia el contrato del proyecto para acomodar una inconsistencia; deja dos componentes para lo mismo y no resuelve el origen | ❌ Rechazada |

### 4.3 Decisiones arquitectónicas (ADRs)

**ADR-001 — Un único control de alta: `CreateMenu`.**
- **Contexto**: Hoy los tabs de vivienda usan dos componentes para el mismo control (`CardMenu inline` en Mantenimiento/Reportes/Alquiler, `CreateMenu` en Dispositivos/Gastos comunes). `UI-CREATE-MENU` exige `CreateMenu` y SPEC-166 ya lo aplicó en Dispositivos.
- **Decisión**: Todo tab con acción de alta usa `CreateMenu`. Se convierten Mantenimiento, Reportes y Alquiler; Dispositivos y Gastos comunes lo conservan.
- **Consecuencias**: Un solo componente y un solo comportamiento para el alta; se elimina la deriva de SPEC-167. El panel del menú de los tabs deja de ser portal (pasa a `absolute`), pero se abre 4 px debajo del botón, en la parte superior del contenido, y queda dentro del área visible de `main` (que es un contenedor de scroll, no un `overflow-hidden`); se verifica a 360 px con la página scrolleada.

**ADR-002 — `CreateMenu` adopta el cromo de `CardMenu inline`.**
- **Contexto**: El usuario señaló el patrón de autos/«alquiler de casas» como correcto: círculo con borde, fondo de tarjeta e ícono secundario. Ese cromo vive hoy en `CardMenu` (`inline`). Mantener los dos cromos deja la misma página con dos estilos de alta.
- **Decisión**: El botón de `CreateMenu` pasa a `w-11 h-11 border border-border bg-card rounded-full` (44×44) con ícono `w-5 h-5 text-text-secondary` y hover `bg-bg`; las filas del panel pasan a `min-h-11` (44 px).
- **Consecuencias**: El alta se ve igual en toda la app y coincide con el patrón aprobado, con área táctil de 44 px (Apple HIG; precedente SPEC-171). Efecto secundario asumido y verificado: en los 22 consumidores que ya usaban `CreateMenu` el botón crece 8 px y gana borde/fondo; el tab Alquiler pasa de 40 a 44 px al migrar a `CreateMenu` (REQ-009). Si en alguna cabecera el botón queda apretado, se corrige el contenedor de esa página, no el componente.

**ADR-003 — Alineación por contenedor, no por componente.**
- **Contexto**: El desalineado a la izquierda no viene del menú sino de su contenedor `flex-col`, que estira el ítem.
- **Decisión**: En cada tab, el menú se envuelve en un contenedor que lo alinea a la derecha en todos los anchos (`<div className="flex justify-end">`), replicando el patrón del tab Alquiler. Así el `div.relative` de `CreateMenu` se encoge al ancho del botón y su panel `right-0` queda anclado al botón en todos los anchos. No se agrega lógica de alineación dentro de `CreateMenu`, para no afectar a las páginas que ya lo alinean con `justify-between`.
- **Consecuencias**: Cambio local y visible en tres contenedores; el componente sigue siendo agnóstico del layout.

**ADR-004 — Sin librerías ni cambios de datos.**
- **Contexto**: El problema es de presentación y consistencia.
- **Decisión**: No se agregan dependencias, no se toca backend, DB, migraciones ni `docs/mcp/`.
- **Consecuencias**: Riesgo mínimo; la verificación es visual y de DOM, con capturas en móvil y escritorio.

---

## 5. Diseño Técnico

### 5.1 Diagrama de arquitectura

```
HomeShowPage (/home/:id)
  ├─ Tabs (Tabs.tsx)  ── sin cambios
  ├─ tab maintenance → HomeMaintenanceTab
  │     └─ toolbar: [filtros año/tipo]         [CreateMenu] ← alineado a la derecha
  │     └─ cards:  CardMenu (absolute top-3 right-3)  ← sin cambios
  ├─ tab reports      → HomeWorkRequestTab
  │     └─ toolbar: [filtro categoría]        [CreateMenu] ← alineado a la derecha
  │     └─ HomeWorkRequestCard: CardMenu (absolute)    ← sin cambios
  ├─ tab devices      → HomeDeviceTab
  │     └─ toolbar: [buscar][estado][tipo]    [CreateMenu] ← alineado a la derecha
  │     └─ cards:  CardMenu (absolute top-3 right-3)  ← sin cambios
  ├─ tab rental       → HomeShowPage
  │     └─ [create lease / reservation]       [CreateMenu] ← alineado a la derecha
  └─ tab common       → HomeResidentialTab
        └─ toolbar: [filtros año/tipo]        [CreateMenu] ← alineado a la derecha

CreateMenu (components/CreateMenu.tsx)  ← cromo unificado 44×44 + a11y
CardMenu   (components/CardMenu.tsx)    ← sin cambios
```

### 5.2 Componentes

#### 5.2.1 `frontend/src/components/CreateMenu.tsx` (modificado)

- **Responsabilidad**: menú de tres puntos para acciones de alta en headers y tabs.
- **Interfaz pública**: sin cambios de contrato — `{ options: CreateMenuOption[]; title?: string }`, donde `CreateMenuOption = { label: string; icon?: string; onClick: () => void }`.
- **Cambios**:
  - Botón: `w-11 h-11 border border-border bg-card rounded-full flex items-center justify-center hover:bg-bg transition-colors` (reemplaza `w-9 h-9 … hover:bg-bg`).
  - Ícono: `more` con `w-5 h-5 text-text-secondary`.
  - `title` por defecto: `t('app.create')` (antes literal `'Crear'`); `aria-label={title}`, `aria-haspopup="menu"`, `aria-expanded={open}`.
  - Cierre con `Escape` devolviendo el foco al botón (mismo patrón que `CardMenu`).
  - Panel: se conserva `absolute right-0 top-full mt-1 … z-50 min-w-44`; filas con `min-h-11 items-center gap-2 px-3 py-2 text-sm text-left` e ícono `w-4 h-4 shrink-0`.
- **Dependencias**: `Icon`, `useI18nStore`.
- **Ubicación**: `frontend/src/components/CreateMenu.tsx`.

#### 5.2.2 `frontend/src/components/home/HomeMaintenanceTab.tsx` (modificado)

- Agrega `import CreateMenu` para el alta y **conserva** `import CardMenu` para el menú de cada card.
- La toolbar pasa a: filtros (sin cambios) + `<div className="flex justify-end"><CreateMenu options={[{ label: t('homeMaintenance.new'), icon: 'plus', onClick: … }]} /></div>`.
- `CardMenu` de cada ítem: sin cambios.

#### 5.2.3 `frontend/src/components/home/HomeWorkRequestTab.tsx` (modificado)

- Mismo reemplazo y misma envoltura que 5.2.2, con `homeWorkRequest.new` y destino `/home/:id/workrequests/new`.
- `HomeWorkRequestCard`: sin cambios (su `CardMenu` absolute queda dentro de la tarjeta y a la derecha).

#### 5.2.4 `frontend/src/components/home/HomeDeviceTab.tsx` (modificado)

- Conserva `CreateMenu`; se envuelve en `<div className="flex justify-end">` para que el botón y su panel queden anclados a la derecha en todos los anchos.
- `CardMenu` de cada ítem (Editar / Archivar-Restaurar / Eliminar): sin cambios.

#### 5.2.5 `frontend/src/pages/HomeShowPage.tsx` (modificado, P0 · REQ-009)

- Tab Alquiler: `<div className="flex justify-end"><CardMenu inline … /></div>` → `<div className="flex justify-end"><CreateMenu options={[…]} /></div>` con las mismas dos opciones. Se conserva la alineación.

#### 5.2.6 `frontend/src/components/home/HomeResidentialTab.tsx` (modificado, P1 · REQ-012)

- Envuelve su `CreateMenu` existente en el contenedor de alineación derecha. Opciones, título y destino no cambian.

### 5.3 Modelo de datos

Sin cambios. La spec no toca entidades, tablas, columnas ni migraciones.

### 5.4 APIs / Contratos

Sin cambios. Se siguen usando los mismos `api.homeMaintenance.*`, `api.homeWorkRequest.*`, `api.homeDevice.*` y `api.rental.*` desde los mismos callbacks.

### 5.5 Dependencias

- **Internas**: `CreateMenu`, `CardMenu` (sin cambios), `Icon`, `useI18nStore`, `Tabs` (sin cambios).
- **Externas**: ninguna nueva.

### 5.6 i18n

- No se agregan claves. Se usan `app.actions` (nombre accesible), `app.create` (título por defecto) y las etiquetas existentes `homeMaintenance.new`, `homeWorkRequest.new`, `homeDevice.new`, `rental.lease.create`, `rental.reservation.create`.
- Se edita **solo** `frontend/public/i18n/{es,en}.json` si hiciera falta; `frontend/src/i18n/` se regenera con el build (`UI-I18N`).

### 5.7 Archivos previstos

| Archivo | Cambio |
|---|---|
| `frontend/src/components/CreateMenu.tsx` | Cromo 44×44 con borde/fondo, filas ≥44 px, a11y (`aria-*`, Escape), título i18n |
| `frontend/src/components/home/HomeMaintenanceTab.tsx` | Alta con `CreateMenu`, alineada a la derecha |
| `frontend/src/components/home/HomeWorkRequestTab.tsx` | Alta con `CreateMenu`, alineada a la derecha |
| `frontend/src/components/home/HomeDeviceTab.tsx` | Alineación derecha del `CreateMenu` |
| `frontend/src/pages/HomeShowPage.tsx` | Tab Alquiler con `CreateMenu` |
| `frontend/src/components/home/HomeResidentialTab.tsx` | Alineación derecha del `CreateMenu` |
| `public/**` | Artefactos de build regenerados (`npm run build`) |

No se prevén cambios en `frontend/src/components/CardMenu.tsx`, `Tabs.tsx`, `HomeWorkRequestCard.tsx` ni en i18n.

---

## 6. Impacto en tools MCP

> Obligatorio (`DELIV-MCP-IMPACT`). El cambio es 100 % frontend; no toca `cmd/mcp-server/`, `internal/mcp/`, `internal/api/`, `internal/services/`, `internal/storage/`, `internal/models/`, `migrations/` ni `docs/mcp/`.

### 6.1 Tools nuevas

Ninguna.

### 6.2 Tools existentes modificadas

Ninguna. Las tools de viviendas, mantenimientos, reportes y dispositivos (`homes_*`, `entities_search`, `home_maintenance_*`, `home_work_request_*`, `home_device_*`) consumen handlers y servicios backend; no dependen de componentes de React ni de etiquetas de UI.

### 6.3 Ruta de dependencia (tool → cliente → endpoint → handler → servicio → storage → tabla)

N/A: ninguna tool MCP participa en este flujo. La ruta de la feature es UI → callback de React → `api.*` existente; no hay endpoint nuevo ni modificado.

### 6.4 Cobertura CRUD

**Sin entidades CRUD.** La spec no crea ni modifica entidades, tablas, columnas ni migraciones. `docs/mcp/tools/crud-coverage.json` no cambia.

### 6.5 Tools existentes afectadas por rutas compartidas

Ninguna: ningún archivo previsto figura en `shared.affects_all`, `entrypoints` ni `dependencies` de `docs/mcp/tools/impact.json` (el manifiesto no declara rutas de `frontend/` ni `public/i18n/`).

```text
$ ./scripts/check-mcp-impact.sh --files \
    frontend/src/components/home/HomeMaintenanceTab.tsx \
    frontend/src/components/home/HomeWorkRequestTab.tsx \
    frontend/src/components/home/HomeDeviceTab.tsx \
    frontend/src/components/home/HomeWorkRequestCard.tsx \
    frontend/src/components/CreateMenu.tsx \
    frontend/src/components/CardMenu.tsx \
    frontend/public/i18n/es.json frontend/public/i18n/en.json
[mcp-impact] sin tools afectadas
```

> Limitación conocida: el guardrail no analiza `frontend/` por diseño. El veredicto se sostiene además con el análisis de dependencias backend→servicio→tool de 6.6.

### 6.6 Validación del subagente

**Validación subagente**: `explore` — sesión `ses_da6e71a61ffey5FXggh4q2oE3f` — veredicto: **ninguna tool MCP afectada y ningún contrato cambia** (32 tools relevantes revisadas: `homes_*`, `entities_search`, `home_maintenance_*`, `home_work_request_*`, `home_device_*`).

Fundamento: el cambio solo reordena/reemplaza componentes de presentación; las cadenas `mcp/tools/* → mcp/api/* → internal/modules/home/*/{handlers,service,storage}.go` no se tocan, por lo que ningún schema de `docs/mcp/tools/contracts.json` cambia. `crud-coverage.json` no requiere cambios (sin entidad CRUD nueva). La salida del script fue «sin tools afectadas» (código 0), con la salvedad de que el manifiesto no mapea rutas frontend.

**Manifest**: `docs/mcp/tools/impact.json`<br>
**Contrato**: `docs/mcp/tools/contracts.json`

---

## 7. Criterios de Aceptación

### 7.1 Funcionales

- [ ] `CA-MENU-COMPONENT`: En `/home/:id?tab=maintenance`, `?tab=reports` y `?tab=devices` el alta se dispara desde `CreateMenu`; un `grep` confirma que los tres tabs lo importan y que Mantenimiento/Reportes ya no usan `CardMenu inline` para el alta.
- [ ] `CA-MENU-RIGHT-MOBILE`: A **360 px**, **390 px** y **639 px** de ancho, el borde derecho del botón de alta queda a ≤1 px del borde derecho del contenido del tab en los tres tabs; el botón está alineado a la derecha y no a la izquierda. (Antes del fix: 326–579 px de separación en 360–639 px.)
- [ ] `CA-MENU-RIGHT-DESKTOP`: A **640 px** y **1280 px** de ancho, el botón de alta queda en la misma fila que los filtros, centrado verticalmente (±2 px) y con su borde derecho a ≤1 px del borde derecho del contenido del tab.
- [ ] `CA-MENU-PARITY`: Los tres botones de alta tienen el mismo `getBoundingClientRect()` (44×44) y los mismos estilos computados: `border-radius`, `border-color`, `background-color` e `color` del ícono iguales entre sí.
- [ ] `CA-MENU-PATTERN`: El cromo coincide con el patrón aprobado por el usuario (círculo con borde, fondo de tarjeta e ícono secundario, como el menú de las tarjetas de autos) con área táctil de 44 px: 44×44 px, `border-color` = `border-border`, `background-color` = `bg-card`, ícono de 20 px `text-text-secondary`. Se verifica comparando los estilos computados de los cinco tabs de la página entre sí.
- [ ] `CA-MENU-DROPDOWN`: Al abrir cada menú, el borde derecho del panel coincide con el borde derecho del botón (±1 px) en 390, 639 y 1280 px; las filas miden ≥44 px; el panel no se recorta ni se sale del viewport a 360 px; el panel queda por encima de las tarjetas (`z-index` 50). (Antes del fix, en Dispositivos a 390/639 px el panel aparecía 190–439 px a la derecha del botón.)
- [ ] `CA-MENU-ACTIONS`: Las opciones y destinos no cambian: Mantenimiento → formulario de nuevo mantenimiento; Reportes → nuevo reporte; Dispositivos → nuevo dispositivo. Se verifica creando un registro `demo-*` desde cada menú.
- [ ] `CA-MENU-CARDS-NO-REGRESSION`: Los menús de cada tarjeta (Editar/Eliminar y, en dispositivos, Archivar/Restaurar) siguen en la esquina superior derecha **dentro** de la tarjeta; a 360 px el contenido no queda debajo del botón.
- [ ] `CA-MENU-RENTAL`: El tab Alquiler sigue mostrando su menú a la derecha, ahora con `CreateMenu`, y sus dos opciones (contrato y reserva) abren los mismos formularios.
- [ ] `CA-MENU-COMMON`: En una vivienda con gastos comunes, el menú del tab Gastos comunes queda a la derecha también en móvil y conserva su opción de alta.
- [ ] `CA-MENU-A11Y`: El botón expone nombre accesible «Acciones» en español y «Actions» en inglés; `aria-expanded` pasa de `false` a `true` al abrir; `Escape` cierra y devuelve el foco al botón; el botón es alcanzable con Tab y muestra foco visible.
- [ ] `CA-UI-CREATE-MENU`: No hay botones «Crear»/«+» en headers ni en estados vacíos; el alta vive en el menú de 3 puntos en los tres tabs.
- [ ] `CA-UI-LIST-PATTERN`: Los listados siguen en cards con menú de acciones; no se agregaron formularios inline.
- [ ] `CA-UI-INPUT-TOKENS`: El botón usa `border-border`, `bg-card` y `text-text-secondary`; no hay `bg-white`, `text-black` ni colores hardcodeados.
- [ ] `CA-UI-STYLE`: Botón circular (`rounded-full`), panel `rounded-ios-sm` + `shadow-ios-lg`, hover `bg-bg`, tokens del tema.
- [ ] `CA-UI-DARKMODE`: Botón, ícono y panel se ven correctamente en claro y oscuro (capturas de ambos temas).
- [ ] `CA-UI-I18N`: No queda el literal «Crear» hardcodeado en `CreateMenu`; las claves usadas existen como string en `es.json` y `en.json`; `npm run check:i18n` pasa; no se editó `public/i18n/` a mano.
- [ ] `CA-UI-EDIT-LABEL`: Las opciones de edición siguen rotuladas `app.edit` («Editar»).
- [ ] `CA-UI-TABS`: `Tabs.tsx` no se modifica y no se agregaron tabs.
- [ ] `CA-UI-GUARDRAIL`: `npm run check:ui` pasa.
- [ ] `CA-UX-DETAIL-ACTIONS`: Editar/Eliminar/Archivar siguen dentro del `CardMenu`; no aparecen íconos sueltos al lado del menú.
- [ ] `CA-OUT-OF-SCOPE-PARITY`: El handoff lista los tabs/páginas que todavía usan `CardMenu inline` para el alta (por ejemplo `AutoShowPage`) como deuda conocida, sin haberlos modificado.

### 7.2 No funcionales

- [ ] `CA-ARCH-STACK`: Solo React + TypeScript + Tailwind existentes; sin dependencias nuevas.
- [ ] `CA-ARCH-FOLDERS`: Los cambios quedan en `frontend/src/components/**` y `frontend/src/pages/HomeShowPage.tsx`; el build regenera `public/`.
- [ ] `CA-ARCH-IHOST`: Sin requests, procesos ni RAM adicionales en el iHost.
- [ ] `CA-DATA-PRODCOPY`: N/A justificado: el resultado no depende del contenido de producción.
- [ ] `CA-DATA-NO-DROP`: La prueba usó `DATA_DIR` en `/tmp`; no se tocó `data/app.db`.
- [ ] `CA-SEC-SYNTHETIC`: Datos de prueba y capturas con «Casa Demo», «Mantenimiento Demo», «Reporte Demo», «Dispositivo Demo».
- [ ] `CA-SEC-NO-PII`: Sin PII en código, capturas, tests ni commits.
- [ ] `CA-SEC-COMMIT`: `git diff --cached` solo contiene `.tsx`, artefactos de `public/` y la spec.
- [ ] `CA-TEST-LOCAL`: `cd frontend && npm test && npm run check:ui && npm run check:i18n && npm run check:numbers && npm run build`; `go build ./...` y `go test ./...` verdes.

### 7.3 Testing

- **Unit tests**: no hay lógica pura nueva; `npm test` debe seguir verde (`cardMenuPosition.test.ts` incluido). No se agregan tests de render porque el proyecto no tiene Testing Library; la verificación es por DOM en navegador.
- **Integration tests**: `npm run build` (incluye `check:ui`, `check:i18n`, `check:numbers`, `tsc -b` y Vite) y `go build ./...`.
- **E2E manual (navegador, CDP)** — repetir en **360**, **390**, **640**, **768** y **1280** px, en tema claro y oscuro, idioma es y en:
  1. Abrir `/home/:id?tab=maintenance`, `?tab=reports`, `?tab=devices`, `?tab=rental` y (si aplica) `?tab=common`.
  2. Medir con `Runtime.evaluate` el `getBoundingClientRect()` del botón de alta y del contenedor de contenido; comparar `right` con tolerancia 1 px.
  3. Leer `getComputedStyle` del botón: `width`, `height`, `borderRadius`, `borderColor`, `backgroundColor`, `color`; comparar entre tabs y contra el del tab Alquiler.
  4. Abrir cada menú, medir el panel (borde derecho vs botón), alto de filas, y confirmar que no se sale del viewport con scroll al final de la página.
  5. Verificar `aria-expanded` antes/después, Escape con foco de retorno y cierre por click fuera.
  6. Crear un registro `demo-*` desde cada menú y confirmar el destino; volver y confirmar que el listado sigue igual.
  7. Capturar PNG por tab y viewport en `/tmp/p40la-qa-SPEC-186/shots/` (evidencia de QA).
- **Regresión de los 22 consumidores de `CreateMenu`**: abrir al menos casas, autos, bancos, servicios y deudas a 390 y 1280 px y confirmar que el botón de alta se ve bien y el menú abre en el lugar correcto.
- **Carga/Performance**: no aplica; no hay cálculo ni datos nuevos.

### 7.4 Proceso y entrega

- [ ] `CA-TEST-SERVER`: `./scripts/check-server.sh` responde `{"status":"ok"}` en el puerto aislado (`8088 + 186 % 100`).
- [ ] `CA-TEST-KILLALL`: el server de prueba se detiene por PID propio (`kill $(cat /tmp/p40la-dev-SPEC-186.pid)`); nunca `killall`/`pkill` sobre otras sesiones.
- [ ] `CA-TEST-TESTUSER`: la prueba autenticada usa `./scripts/create-test-user.sh` con `DB_PATH` y `COOKIE_JAR` bajo `/tmp`.
- [ ] `CA-TEST-USER-FLOW`: se pregunta 🤖 antes de correr el server y antes de cerrar la spec; no se marcan criterios hasta la confirmación.
- [ ] `CA-TEST-ROBOT`: las preguntas de flujo usan 🤖.
- [ ] `CA-TEST-CHECKLIST`: la checklist de `docs/rules/60-testing.md` está completa antes de `pending_release`.
- [ ] `CA-SEC-HOOKS`: hooks instalados; commit sin `--no-verify`.
- [ ] `CA-SEC-LOGS`: no se agregaron logs con datos de entidades.
- [ ] `CA-DELIV-WORKTREE`: trabajo en `../p40la-ihost-spec-186` sobre `feature/SPEC-186`; `./scripts/check-worktree.sh` verde.
- [ ] `CA-DELIV-PARALLEL`: no se tocan ramas ni worktrees ajenos.
- [ ] `CA-DELIV-CONFIRM`: merge y push con confirmación explícita, sin `--force`.
- [ ] `CA-DELIV-COMMIT`: commits con formato `SPEC-186: ...`.
- [ ] `CA-DELIV-HOOKS`: hooks instalados e idempotentes.
- [ ] `CA-DELIV-MCP-IMPACT`: `./scripts/check-mcp-impact.sh --files` antes de codificar y `--staged --gate` antes del commit.
- [ ] `CA-DELIV-MCP-IMPACT-SUBAGENT`: la sección 6.6 registra agente, sesión y veredicto.
- [ ] `CA-DELIV-MCP-CRUD`: `./scripts/check-mcp-crud-coverage.sh --staged` pasa con «Sin entidades CRUD».
- [ ] `CA-DELIV-LABELS`: labels `spec/draft` → `spec/pending-execution` → `spec/in-progress` → `spec/pending-release` → `spec/released`, sin labels genéricos.
- [ ] `CA-DELIV-RELEASE`: merge, push, tracker, label, cierre y limpieza en el mismo ciclo.
- [ ] `CA-DELIV-CHECKRELEASE`: `/spec-check-release` ejecutado tras el release, sin specs colgadas.
- [ ] `CA-DELIV-DEPLOY`: el deploy al iHost lo autoriza el usuario; `/health` verificado y sin afirmar que la versión nueva está desplegada sin evidencia.

---

## 8. Plan de Implementación

### 8.1 Fases

| Fase | Descripción | Estimación | Dependencias |
|---|---|---|---|
| 1 | `CreateMenu`: cromo 44×44 con borde/fondo, filas ≥44 px, título i18n, `aria-*` y Escape | 45 min | Ninguna |
| 2 | Mantenimiento y Reportes: alta con `CreateMenu` + envoltura de alineación derecha | 30 min | Fase 1 |
| 3 | Dispositivos: envoltura de alineación derecha (conserva `CreateMenu`) | 10 min | Fase 1 |
| 4 | Alquiler y Gastos comunes: `CreateMenu` y alineación (P1) | 20 min | Fase 1 |
| 5 | `npm run build`, verificación CDP en 360/390/640/768/1280, claro/oscuro, es/en, regresión de los 22 consumidores | 1 h | Fases 2–4 |

### 8.2 Milestones

1. **MVP**: los tres tabs con `CreateMenu` alineado a la derecha y paridad visual entre ellos.
2. **V1.0**: Alquiler y Gastos comunes alineados con el mismo componente; a11y del menú; regresión validada en toda la app.

### 8.3 Notas de implementación

- No usar clases de tamaño por `buttonClassName`: el tamaño se fija en `CreateMenu` (precedente SPEC-171/ADR-005 sobre el orden de clases de Tailwind).
- Mantener el `stopPropagation` y el cierre por click fuera que ya existen; solo agregar Escape con retorno de foco.
- No convertir el menú de cada tarjeta: `CardMenu` y su `absolute top-3 right-3` son el patrón correcto y el usuario lo aprobó.
- Si `npm run build` regenera hashes distintos en `public/assets`, commitear los artefactos junto con el código en el mismo commit (el repo versiona `public/`).
- Verificar que `CheckMenu`/`CreateMenu` no quede dentro de un contenedor con `overflow-hidden` en las páginas tocadas.

---

## 9. Riesgos y Mitigaciones

| Riesgo | Probabilidad | Impacto | Mitigación |
|---|---|---|---|
| El cromo nuevo de `CreateMenu` afecta cabeceras de los 22 consumidores actuales (botón 8 px más grande, con borde) | Media | Bajo | Verificación visual de casas, autos, bancos, servicios y deudas a 390/1280; si una cabecera queda apretada, se ajusta su contenedor, no el componente |
| El usuario interpretaba el defecto como el menú de cada tarjeta y no el de alta (supuestos S-1..S-3) | Baja | Medio | La evidencia de DOM muestra que los menús de tarjeta ya están dentro y a la derecha; la spec fija criterios de no regresión para ellos y QA entrega capturas comparativas de ambos menús para confirmar la interpretación |
| Convertir el tab Alquiler a `CreateMenu` cambia algo que el usuario consideraba correcto | Baja | Bajo | `CreateMenu` adopta el mismo cromo (ADR-002), así que el botón se ve igual salvo +4 px de área táctil; solo cambia el panel de portal a `absolute` en una barra sin recortes |
| El panel `absolute` de `CreateMenu` se recorta o se sale del viewport en móvil | Baja | Medio | Criterio `CA-MENU-DROPDOWN` a 360 px + verificación con la página escroleada al final |
| Regresión en los menús de tarjeta al tocar `CardMenu` | Baja | Medio | `CardMenu` no se modifica; criterio de no regresión `CA-MENU-CARDS-NO-REGRESSION` |
| Confusión de alcance con la deuda de otros tabs que usan `CardMenu inline` | Media | Bajo | Se documenta en el handoff como P2/deuda, sin tocarlos (`REQ-013`, `CA-OUT-OF-SCOPE-PARITY`) |

---

## 10. Notas y Referencias

- Reglas aplicadas: `docs/rules/00-index.md`, `20-ui.md` (`UI-CREATE-MENU`, `UI-LIST-PATTERN`, `UI-STYLE`, `UI-INPUT-TOKENS`, `UI-DARKMODE`, `UI-I18N`, `UI-EDIT-LABEL`, `UI-TABS`), `30-ux.md` (`UX-DETAIL-ACTIONS`), `50-security.md`, `60-testing.md`, `70-delivery.md`.
- Componentes: `frontend/src/components/CreateMenu.tsx`, `frontend/src/components/CardMenu.tsx`.
- Specs previas: `SPEC-166` (tab de dispositivos y `CreateMenu`), `SPEC-167` (menú de 3 puntos para agregar en casa y autos), `SPEC-171` (legibilidad de cards y área táctil de 44 px), `SPEC-173` (posicionamiento del panel de `CardMenu`).
- Issue raíz del pipeline: **AGE-93** (`c9ed1b3e-4987-4ad8-9ac0-db02fa1bbdb6`).
- Referencias externas: Apple HIG (menús y tamaño de objetivo táctil), Material Design 3 (overflow menu), WCAG 2.5.8/2.5.5.

---

## 11. Historial de Cambios

| Fecha | Autor | Descripción |
|-------|-------|-------------|
| 2026-12-08 | opencode | Creación inicial de la especificación con evidencia de DOM (Chrome/CDP a 390 y 1280 px): el menú de alta cae a la izquierda en < 640 px en Mantenimiento, Reportes y Dispositivos, y el panel de Dispositivos se desprende del botón; `CreateMenu` no tiene el cromo ni la a11y de `CardMenu` |
| 2026-12-08 | opencode | Spec lista para implementar: decisión de unificar el alta en `CreateMenu` con cromo de 44 px (ADR-001/002), alineación por contenedor (ADR-003) y criterios de no regresión; impacto MCP validado por subagente |
| 2026-12-09 | Developer | Implementación completa en `feature/SPEC-186` (commit `be2a4265`): `CreateMenu` 44×44 con cromo y a11y, cinco tabs alineados a la derecha; verificada por DOM a 360–1280 px en claro/oscuro y es/en |
| 2026-12-08 | DevOps | QA (AGE-110) PASS con 26 criterios y Security (AGE-111) APROBADO sin hallazgos; spec preparada para release (`pending_release`) y label `spec/pending-release` |
| 2026-12-08 | DevOps | Release `v0.5.41` publicado (workflow `48237019005`), merge `d98dcaa6`, bump `8f161c32`; spec marcada `released` y issue #189 cerrado |
