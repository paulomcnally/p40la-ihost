---
title: "Buscador de texto en las páginas principales de listados"
id: "SPEC-184"
status: "released"
author: "opencode"
created: "2026-12-04"
updated: "2026-12-04"
github_issue: 187
release: "2026-12-04 — app v0.5.39, commit 6242872e, workflow https://github.com/paulomcnally/p40la-ihost/actions/runs/47410686100 (MCP y Tailscale sin cambios)"
---

# Buscador de texto en las páginas principales de listados

**ID**: SPEC-184<br>
**Estado**: released<br>
**Autor**: opencode<br>
**Creado**: 2026-12-04<br>
**Actualizado**: 2026-12-04<br>
**Release**: app `v0.5.39` — 2026-12-04, commit `6242872e`, [workflow 47410686100](https://github.com/paulomcnally/p40la-ihost/actions/runs/47410686100); MCP y Tailscale sin cambios<br>

---

## 1. Resumen Ejecutivo

Hoy las páginas principales de listados (casas, instituciones, servicios, autos y el resto de las secciones raíz del sidebar) no tienen búsqueda de texto. Para encontrar un elemento hay que recorrer todas las tarjetas o usar los filtros de estado/ámbito, que no buscan por nombre ni por datos visibles. El usuario pidió explícitamente un buscador de servicios y pidió llevarlo a **cada página principal que liste elementos**, citando casas, instituciones, servicios y autos como ejemplos.

Esta spec agrega un **buscador de texto instantáneo, local y reutilizable** en las 14 páginas raíz de listado del sidebar. El filtrado ocurre en el navegador sobre las listas que la UI ya carga completas por HTTP, es insensible a mayúsculas y acentos, busca sobre los campos que cada tarjeta muestra (y algunos identificadores útiles como placa, VIN o número de deuda), se combina con los filtros existentes (AND) y persiste en el parámetro de URL `q` para sobrevivir a la navegación al detalle y volver. Se distingue «sin datos» de «sin resultados» y se agrega una acción para limpiar la búsqueda.

El cambio es **solo frontend**: no toca backend, esquema, migraciones, permisos ni tools MCP. No agrega dependencias (la normalización usa `String.prototype.normalize` de la stdlib) y el impacto en el iHost es nulo: el filtrado corre en el navegador del cliente, sobre listas pequeñas, con `useDeferredValue` para no bloquear la escritura en dispositivos de gama baja. Se reutiliza el patrón de normalización que ya usa `Select` (SPEC-118/SPEC-181) y se extrae a una utilidad compartida con tests.

---

## 2. Cumplimiento de reglas

Reglas del proyecto aplicables (índice: `docs/rules/00-index.md`). Las reglas no se copian: se citan por ID. La spec toca **frontend, UI, UX, i18n y accesibilidad**; no toca backend, DB, migraciones ni MCP.

| Regla | Cómo la cumple la spec | Criterio |
|---|---|---|
| `ARCH-STACK` | React + Tailwind + Vite existentes; sin dependencias nuevas ni Node en runtime | `CA-ARCH-STACK` |
| `ARCH-FOLDERS` | Utilidad, hook y componentes en `frontend/src/{utils,hooks,components}/`; páginas en sus rutas actuales | `CA-ARCH-FOLDERS` |
| `ARCH-LAYERS` | Solo frontend: filtrado en cliente sobre datos que ya devuelve la API; no se agrega lógica de negocio | `CA-ARCH-LAYERS` |
| `ARCH-MODULES` | **N/A**: no se crea módulo ni se migra código legacy | — |
| `ARCH-MCP-TOOLS-MAP` | **N/A**: no se agregan ni renombran tools MCP | — |
| `ARCH-GO` | **N/A**: no se escribe Go | — |
| `ARCH-IHOST` | Sin dependencias ni estado persistente; el filtrado corre en el cliente, no en el iHost | `CA-ARCH-IHOST` |
| `ARCH-CONFIG` | **N/A**: no cambia `AGENTS.md`, `opencode.json` ni reglas | — |
| `UI-SELECT` | **N/A**: no se agregan selectores; los existentes no cambian | — |
| `UI-SELECT-ADD` | **N/A**: no hay dropdowns con alta | — |
| `UI-NUMBER-INPUT` | **N/A**: no se agregan campos numéricos | — |
| `UI-PHONE-INPUT` | **N/A**: no hay teléfonos | — |
| `UI-INPUT-TOKENS` | El input usa `bg-card`, `text-text`, `placeholder:text-text-secondary`, `border-border`; sin colores hardcodeados | `CA-UI-INPUT-TOKENS` |
| `UI-DARKMODE` | Buscador, botón limpiar y estado sin resultados verificados en light y darkmode | `CA-UI-DARKMODE` |
| `UI-TOGGLE` | **N/A**: no hay booleanos nuevos | — |
| `UI-LIST-PATTERN` | El buscador es una barra de filtro sobre el listado, no un formulario inline de alta/edición; las cards y el `EmptyCard` se mantienen | `CA-UI-LIST-PATTERN` |
| `UI-CREATE-MENU` | No se agregan botones «Crear»/«+»; el `CreateMenu` de cada header no cambia | `CA-UI-CREATE-MENU` |
| `UI-EDIT-LABEL` | **N/A**: no se agregan ni renombran acciones de edición | — |
| `UI-TABS` | **N/A**: no se agregan tabs; en páginas con tabs el buscador vive dentro del tab de listado | `CA-UI-TABS` |
| `UI-I18N` | Se agregan 3 claves a `frontend/public/i18n/{es,en}.json` (`app.clear_search`, `app.search_results`, `app.search_no_results_hint`) y se reutilizan `app.search`/`app.no_results`; paridad es/en con `check:i18n` | `CA-UI-I18N` |
| `UI-STYLE` | Barra con `rounded-ios`, `min-h-[44px]`, ícono `search` y botón de limpiar con área táctil de 44 px | `CA-UI-STYLE` |
| `UI-GUARDRAIL` | `npm run check:ui` verde; no se introducen `<select>` ni checkboxes nativos | `CA-UI-GUARDRAIL` |
| `UX-BACK` | **N/A**: no se agregan rutas ni páginas de detalle | — |
| `UX-MODAL` | **N/A**: no se agregan modales | — |
| `UX-MODAL-CONFIRM` | **N/A**: no hay modales de confirmación | — |
| `UX-DETAIL-ACTIONS` | **N/A**: no hay páginas de detalle nuevas | — |
| `UX-DETAIL-READONLY` | **N/A**: no hay páginas de detalle nuevas | — |
| `UX-PREREQ` | **N/A**: no se agregan prerrequisitos; los existentes no cambian | — |
| `UX-EMPTY` | Se distingue «sin datos» (EmptyCard existente) de «sin resultados» (`SearchNoResults` con limpiar búsqueda) | `CA-UX-EMPTY` |
| `UX-LOADING` | Sin carga asíncrona nueva; las páginas conservan su `LoadingSpinner` y el filtro no altera el estado de carga | `CA-UX-LOADING` |
| `UX-FEEDBACK` | El conteo de resultados se anuncia en una región `role="status"`; limpiar la búsqueda devuelve el listado completo | `CA-UX-FEEDBACK` |
| `UX-FORMS` | **N/A**: no se agregan formularios; el buscador no tiene submit | — |
| `DATA-SQLITE` | **N/A**: no se modifica SQLite | — |
| `DATA-MIGRATIONS` | **N/A**: no hay migraciones | — |
| `DATA-NO-DROP` | **N/A**: no se ejecuta nada sobre `data/app.db` | — |
| `DATA-PRODCOPY` | **N/A**: el resultado no depende del contenido de producción; el filtrado es local | `CA-DATA-PRODCOPY` |
| `DATA-PROTECTED-SCHEMA` | **N/A**: no se tocan `debts` ni `debt_bills` | — |
| `DATA-PROD-WRITE` | **N/A**: la spec no ejecuta escrituras sobre la DB | — |
| `DATA-SSH` | **N/A**: no se accede al iHost | — |
| `SEC-NO-PII` | Ejemplos y pruebas con datos sintéticos (`Casa Demo`, `Servicio Demo`, `Auto Demo`, `demo-account-001`); no se commitean datos reales | `CA-SEC-NO-PII` |
| `SEC-SYNTHETIC` | Tests y criterios usan `Proveedor Demo`, `F000000000000001`, `+1 555 0100` | `CA-SEC-SYNTHETIC` |
| `SEC-PRODCOPY` | **N/A**: no se generan copias de producción | — |
| `SEC-COMMIT` | `git diff --cached` revisado: solo `.ts`/`.tsx`, i18n y la spec; sin PII, DBs, PDFs ni exports | `CA-SEC-COMMIT` |
| `SEC-HOOKS` | Hooks instalados (`./scripts/install-hooks.sh`); sin `--no-verify` | `CA-SEC-HOOKS` |
| `SEC-INCIDENT` | **N/A**: no se prevé incidente; si ocurre, se aplica el protocolo | — |
| `SEC-LOGS` | No se agregan logs con términos de búsqueda ni datos de entidades | `CA-SEC-LOGS` |
| `TEST-LOCAL` | `npm test`, `check:ui`, `check:i18n`, `check:numbers`, `npm run build`, `go build ./...` y `go test ./...` antes del commit | `CA-TEST-LOCAL` |
| `TEST-MCP-CONTRACT` | `go test ./internal/mcp/...` y `go test ./internal/api -run TestMCPBackendContract` verdes (los exige el gate) | `CA-TEST-MCP-CONTRACT` |
| `TEST-SERVER` | `PORT=<puerto propio> ./scripts/check-server.sh` antes de avisar al usuario | `CA-TEST-SERVER` |
| `TEST-KILLALL` | Detener solo el server propio por PID; nunca `killall`/`pkill` en sesiones paralelas | `CA-TEST-KILLALL` |
| `TEST-TESTUSER` | Prueba autenticada con `./scripts/create-test-user.sh` y `DATA_DIR` en `/tmp` | `CA-TEST-TESTUSER` |
| `TEST-USER-FLOW` | Se pregunta 🤖 antes de correr el server y antes de cerrar la spec | `CA-TEST-USER-FLOW` |
| `TEST-ROBOT` | Preguntas de flujo con 🤖 | `CA-TEST-ROBOT` |
| `TEST-CHECKLIST` | Checklist de `60-testing.md` completa antes de `pending_release` | `CA-TEST-CHECKLIST` |
| `DELIV-WORKTREE` | La spec vive en `../p40la-ihost-spec-184` sobre `feature/SPEC-184`; `./scripts/check-worktree.sh` verde | `CA-DELIV-WORKTREE` |
| `DELIV-PARALLEL` | No se tocan ramas ni worktrees ajenos; el release usa el lock de `release.sh` | `CA-DELIV-PARALLEL` |
| `DELIV-CONFIRM` | Merge y push requieren confirmación explícita; sin `--force` | `CA-DELIV-CONFIRM` |
| `DELIV-COMMIT` | Commits `SPEC-184: ...` | `CA-DELIV-COMMIT` |
| `DELIV-RELEASE` | Merge, push, tracker, label, cierre y limpieza en el mismo ciclo | `CA-DELIV-RELEASE` |
| `DELIV-CHECKRELEASE` | `/spec-check-release` tras el release | `CA-DELIV-CHECKRELEASE` |
| `DELIV-HOOKS` | Hooks instalados e idempotentes; sin `--no-verify` | `CA-DELIV-HOOKS` |
| `DELIV-MCP-DOCS` | **N/A**: no se toca superficie MCP (`cmd/mcp-server/`, `internal/mcp/`, etc.) | — |
| `DELIV-MCP-DOCS-SUBAGENT` | **N/A**: no hay documentación MCP que actualizar | — |
| `DELIV-MCP-IMPACT` | Sección 6 completa; `--files` antes de codificar y `--staged --gate` antes del commit | `CA-DELIV-MCP-IMPACT` |
| `DELIV-MCP-IMPACT-SUBAGENT` | Análisis delegado al subagente `general` (`ses_dbdb4c636ffelJ1Ehs7zBgF426`); veredicto citado en 6.6 | `CA-DELIV-MCP-IMPACT-SUBAGENT` |
| `DELIV-MCP-CRUD` | `### 6.4 Cobertura CRUD` declara «Sin entidades CRUD»; no se crean ni modifican tablas | `CA-DELIV-MCP-CRUD` |
| `DELIV-DOCKER` | **N/A**: no se modifica el Dockerfile ni la imagen | — |
| `DELIV-LABELS` | Issue `spec/draft` → `spec/pending-execution` → `spec/in-progress` → `spec/pending-release` → `spec/released` | `CA-DELIV-LABELS` |
| `DELIV-DEPLOY` | El deploy al iHost lo autoriza el usuario; verificación con `/health` | `CA-DELIV-DEPLOY` |
| `DELIV-ESCALATION` | **N/A**: la spec no prevé bloqueo mayor a 3 días | — |

> Las reglas no listadas no aplican porque la spec no toca su dominio.

---

## 3. Requerimientos

### 3.1 Requerimientos Funcionales (P0 - Obligatorios)

1. **REQ-001**: Toda página principal de listado incluida en la tabla 5.7 debe mostrar una barra de búsqueda de texto sobre el listado. El buscador aparece **solo cuando la vista activa es el listado de entidades** (en páginas con tabs, dentro del tab de listado).
2. **REQ-002**: El filtrado es **local** sobre el array que la página ya cargó; no se agregan requests, query params de backend ni endpoints.
3. **REQ-003**: La comparación es **insensible a mayúsculas y acentos**: `«marron»` encuentra `«Marrón»`, `«NUNEZ»` encuentra `«Núñez»`, `«demo-account-001»` encuentra `«Demo-Account-001»`. Se usa `String.prototype.normalize('NFD')` + eliminación de marcas diacríticas + `toLowerCase()`, sin dependencias nuevas.
4. **REQ-004**: Cada página busca sobre los campos declarados en la tabla 5.7 (los datos visibles en la tarjeta más identificadores útiles como placa, VIN, número de deuda o serie). El match es por **subcadena** sobre cualquiera de los campos: alcanza con que un campo contenga el texto buscado.
5. **REQ-005**: El término de búsqueda se persiste en el parámetro de URL `q` y se actualiza con `replace: true` (sin crear una entrada de historial por tecla). Al volver de una página de detalle, el listado conserva el filtro. `q` vacío o solo espacios se elimina de la URL.
6. **REQ-006**: El texto de `q` se valida como entrada no confiable: se recorta a 100 caracteres y se aplica `trim()` para decidir si filtra; nunca se evalúa como HTML ni se inyecta en el DOM.
7. **REQ-007**: El buscador se **combina con los filtros y tabs existentes** (AND). En `ServicesPage` y `DeudasPage` se respeta la vista seleccionada; en `HomesPage` el filtro de estado; en `InstitutionsPage` el selector de ámbito. Los contadores de los tabs no cambian por la búsqueda.
8. **REQ-008**: Se distingue:
   - **Sin datos**: el listado base está vacío → se mantiene el `EmptyCard`/estado vacío existente con la acción de alta.
   - **Sin resultados**: hay datos pero ninguno coincide → se reemplaza el listado por `SearchNoResults` con el texto `app.no_results`, una ayuda y un botón «Limpiar búsqueda» (`app.clear_search`).
9. **REQ-009**: El buscador incluye un botón visible para limpiar (ícono `cancel` de 16 px dentro de un área táctil de 44×44 px, `aria-label` `app.clear_search`), visible solo con texto, y la tecla **Escape** limpia el término dejando el foco en el input.
10. **REQ-010**: El conteo de resultados se anuncia a lectores de pantalla en una región `role="status"` persistente: `«N resultados»` con texto `app.search_results`, o `app.no_results` si no hay coincidencias. Con `q` vacío la región queda vacía (sin anuncio).
11. **REQ-011**: En las páginas con secciones auxiliares (`RegistrosPage`, `BudgetTransactionsPage`, `NotificationsPage`), cuando `q` no está vacío se muestra **solo** la sección principal filtrada y se ocultan las secciones auxiliares que no participan de la búsqueda; con `q` vacío se muestra todo como hoy.
12. **REQ-012**: `BudgetPage` filtra por nombre de grupo, nombre de categoría y nombres de servicios asociados: si el grupo coincide se muestran todas sus categorías; si solo coincide una categoría se muestra esa categoría con su grupo; los grupos sin coincidencias se ocultan.
13. **REQ-013**: El buscador no se autoenfoca al cargar la página (evita abrir el teclado en móvil y robar foco). El foco llega por Tab o por toque.
14. **REQ-014**: El buscador debe ser visible y usable a 360 px de ancho, con el input y el botón de limpiar sin solaparse y con área táctil mínima de 44 px.

### 3.2 Requerimientos Funcionales (P1 - Importantes)

1. **REQ-015**: En `ServicesPage` y `DeudasPage` el buscador solo existe en el tab de listado; no hay un control inerte en los tabs de análisis, calendario o gráfica. El término se conserva en `q` y se aplica al volver al tab de listado.
2. **REQ-016**: Para listas de más de 500 elementos, la página puede precalcular un `searchText` normalizado por ítem con `useMemo` para evitar normalizar en cada tecla. La decisión se mide con `performance.now()` en el dispositivo objetivo y se documenta en la spec si se aplica.
3. **REQ-017**: El término buscado se resalta en el texto de la tarjeta cuando el campo coincide (solo si la implementación puede hacerlo sin romper el render de la card). Si no, se documenta como no implementado.

### 3.3 Requerimientos Funcionales (P2 - Deseables)

1. **REQ-018**: Búsqueda por múltiples palabras separadas por espacios (todas deben aparecer, en cualquier orden) sobre el conjunto de campos.
2. **REQ-019**: Placeholder específico por página («Buscar casa…», «Buscar servicio…») con claves i18n propias.
3. **REQ-020**: Recordar el último término por página en `localStorage` cuando no hay `q` en la URL.
4. **REQ-021**: Migrar las copias restantes de normalización (`DebtInformationTemplateFormPage.tsx`, `TransferFormatEditor.tsx`, `constants/countries.ts`) a `foldText`, para que exista una sola regla de acentos en el frontend. No es necesario para el MVP; si se hace, se verifica con `npm test` y `check:i18n`.

### 3.4 Requerimientos No Funcionales

- **Rendimiento**: el filtro es O(n) sobre listas que hoy se cargan completas (<2000 ítems). Se usa `useDeferredValue` para la lista y `useMemo` para el resultado; el input nunca se debouncea. No se agregan requests ni dependencias. El filtrado no consume CPU del iHost.
- **Seguridad**: solo se usan rutas autenticadas existentes; no se agregan endpoints ni permisos. El término de búsqueda no se registra en logs ni se envía al backend. No se usa `dangerouslySetInnerHTML`.
- **Almacenamiento**: ninguno nuevo; `q` vive en la URL y no se persiste en la DB.
- **Disponibilidad**: idéntica al resto de la app; sin procesos auxiliares.
- **iHost**: impacto nulo en RAM/CPU del dispositivo; el build sigue siendo estático.
- **Accesibilidad**: `role="search"`, `input type="search"` con `aria-label`, botón de limpiar enfocable con nombre accesible, `role="status"` para el conteo, contraste y foco visibles en ambos temas.

---

## 4. Investigación y Decisiones Técnicas

### 4.1 Contexto investigado

**Repo** (worktree `SPEC-184`, rama `feature/SPEC-184`):

- Las páginas raíz del sidebar están en `frontend/src/components/Sidebar.tsx`: `home`, `services`, `automation`, `deudas`, `bancos`, `institutions`, `autos`, `pension/hijos`, `pension/categorias`, `pension/salarios`, `pension/registros`, `pension/finanzas`, `pension/notificaciones`, `budget`, `budget/transacciones` y `settings`.
- Ninguna de las páginas de listado principales tiene búsqueda de texto. Solo hay búsquedas puntuales: `SettingsPage` (índice de ajustes, con un input propio), los tabs de análisis (`ServiceAnalysis`, `DebtAnalysis`), los pickers modales (`ServicePickerModal`, `AnalyzerPickerModal`, `HousePickerModal`) y `Select` searchable (SPEC-118/SPEC-181). Esas búsquedas usan solo `.toLowerCase()` y **no** quitan acentos.
- La normalización sin acentos está duplicada en el frontend: `Select.tsx:33` (`normalizeText`), `DebtInformationTemplateFormPage.tsx:67` (`normalizeSearch`), `TransferFormatEditor.tsx:40` (`normalizeSearch`) y `constants/countries.ts:267` (`normalizeText`). No hay un helper compartido ni un componente de búsqueda de listados.
- `HomeDeviceTab` (sub-listado de dispositivos dentro del detalle de una casa) es el único buscador con debounce (300 ms) y `q` en backend; queda fuera de alcance porque no es una página principal.
- `HomesPage` usa `SortableGrid` con drag & drop; cuando el filtro de estado está activo renderiza un grid plano (`HomesPage.tsx:227-234`) para no reordenar una lista parcial. El buscador debe seguir el mismo camino.
- Los listados se cargan completos en cliente: `api.homes.list()`, `api.institutions.list()`, `api.services.list()`, `api.autos.list()`, `api.banks.list()`, `api.debts.list()`, etc. (sin paginación).
- `ServicesPage` y `DeudasPage` tienen tabs; el listado de entidades vive en los tabs `servicios` y `deudas` respectivamente (el tab por defecto es `analisis`). `BillsPage` es una página de detalle por servicio, no un listado principal.
- `HomesPage` tiene un filtro por estado (`filterOpen`, `visibleHomes`); `InstitutionsPage` filtra por ámbito (`scopeFilter`); `ServicesPage` filtra por estado (`pending`/`paid`/`inactive`); `DeudasPage` filtra por estado (`pending`/`paid`/`paused`).
- `BudgetPage` renderiza grupos con categorías en una tabla; `BudgetTransactionsPage` renderiza transacciones y transferencias en cards (móvil) y tabla (desktop); `RegistrosPage` mezcla salarios, registros del mes y formularios inline; `NotificationsPage` lista destinatarios y un placeholder de historial.
- `frontend/package.json` tiene `npm test` (`node --test "tests/*.test.ts"`). Hay tests de utilidades puras en `frontend/tests/` (p. ej. `auto.test.ts`, `cardMenuPosition.test.ts`, `debtPayoff.test.ts`), así que la lógica de búsqueda se puede testear sin DOM.
- El ícono `search` existe en `frontend/src/components/Icons.tsx:552`; el ícono `cancel` (X) existe en la línea 98.
- `frontend/public/i18n/{es,en}.json` ya tienen `app.search` («Buscar»/«Search») y `app.no_results` («Sin resultados»/«No results»).

**Web** (subagente `general`, 2026-12-04):

- Con datos ya cargados en el cliente y <2000 ítems, filtrar en cliente es el patrón correcto; el server-side se justifica cuando el corpus no cabe, cambia seguido o necesita ranking/full-text (Codemia, RnR Vibe).
- No conviene debouncear el input: React recomienda `useDeferredValue` para separar el valor urgente (input) del diferido (lista filtrada) y evitar jank (react.dev).
- La normalización estándar sin dependencias es `normalize('NFD')` + `replace(/[\u0300-\u036f]/g, '')` (MDN).
- Accesibilidad: landmark `search`, `input type="search"` con nombre accesible, región `role="status"` persistente para el conteo y botón de limpiar propio (W3C ARIA22, MDN, Carbon).
- Persistir el término en `?q=` con `replace` por tecla sobrevive a refresh, back y links compartidos, sin llenar el historial (LogRocket, Next.js Learn).
- Los design systems distinguen «no data» de «no results» y ofrecen una acción para limpiar el filtro (Carbon, Supabase, Stripe).

### 4.2 Opciones evaluadas

| Opción | Pros | Contras | Decisión |
|---|---|---|---|
| A. Filtrado en cliente + utilidad compartida + `ListSearch` + `useListSearch` con `?q=` | Sin backend, sin dependencias, reutilizable, testeable, consistente en todas las páginas | Hay que tocar 14 páginas y sus estados vacíos | ✅ Seleccionada |
| B. Agregar `?q=` a los endpoints HTTP y filtrar en SQL | Escala a listas grandes | Toca backend, handlers, servicios y storage; dispara impacto MCP y re-validación de contrato; las listas hoy son chicas | ❌ Rechazada |
| C. Un buscador distinto por página (copiar y pegar) | Cambio local mínimo | Duplica lógica, normalización y accesibilidad; deriva visual y de comportamiento | ❌ Rechazada |
| D. Usar una librería de búsqueda (Fuse.js, MiniSearch) | Fuzzy, ranking, tolerancia a errores | Dependencia nueva en un runtime con recursos limitados; el usuario no pidió fuzzy | ❌ Rechazada |
| E. Mostrar el buscador en el header de la página, encima de los tabs | Visible en todos los tabs | En `analisis`/`calendario`/`grafica` sería un control muerto o forzaría un cambio de tab sorpresivo | ❌ Rechazada |
| F. Incluir también páginas de detalle y sub-listados (facturas de un servicio, cuotas de una deuda, plantillas) | Cobertura total | Aumenta el alcance sin que el usuario lo haya pedido; cada sub-listado tiene su propio contexto y filtros | ❌ Rechazada |

### 4.3 Decisiones arquitectónicas (ADRs)

**ADR-001: Filtrado en cliente, sin cambios de API**
- **Contexto**: las listas principales se cargan completas y son chicas; el iHost no debe procesar búsquedas.
- **Decisión**: filtrar en el navegador sobre el array ya cargado; no se agregan query params ni endpoints.
- **Consecuencias**: cero impacto MCP y de contrato; el rendimiento depende del cliente y se mitiga con `useDeferredValue` + `useMemo`.

**ADR-002: Una utilidad, un hook y un componente compartidos**
- **Contexto**: 14 páginas necesitan el mismo comportamiento; copiar lógica deriva en inconsistencias.
- **Decisión**: `foldText`/`filterBySearch` en `frontend/src/utils/search.ts`, `useListSearch` en `frontend/src/hooks/useListSearch.ts`, `ListSearch` y `SearchNoResults` en `frontend/src/components/`.
- **Consecuencias**: la lógica se testea una vez y todas las páginas heredan accesibilidad y estilos.

**ADR-003: El término vive en `?q=`**
- **Contexto**: el usuario navega al detalle y vuelve; el estado local se pierde al desmontar.
- **Decisión**: leer y escribir `q` con `useSearchParams` y `replace: true`, preservando el resto de los params con actualización funcional.
- **Consecuencias**: el filtro sobrevive refresh/back y es compartible; la URL puede quedar algo más larga, pero `q` se elimina cuando está vacío.

**ADR-004: Buscar en el tab de listado, no en los tabs de análisis**
- **Contexto**: `ServicesPage` y `DeudasPage` abren en `analisis` (gráficos) y el listado de entidades está en otro tab.
- **Decisión**: el buscador se renderiza dentro del tab de listado (`servicios`/`deudas`); no se auto-cambia de tab ni se filtra el análisis.
- **Consecuencias**: no hay controles muertos ni navegación sorpresiva. El término se conserva en `q` al cambiar de tab y se aplica al volver al listado.

**ADR-005: Extraer `normalizeText` de `Select` a una utilidad compartida**
- **Contexto**: `Select` ya tiene la normalización correcta y probada en producción (SPEC-118/SPEC-181); duplicarla crearía dos comportamientos que pueden divergir.
- **Decisión**: mover la función a `frontend/src/utils/search.ts` como `foldText` y hacer que `Select.tsx` la importe, sin cambiar su comportamiento.
- **Consecuencias**: un solo lugar con la regla de acentos; el riesgo se acota con el test de la utilidad y la verificación de los dropdowns existentes. Las otras tres copias (`DebtInformationTemplateFormPage.tsx`, `TransferFormatEditor.tsx`, `constants/countries.ts`) quedan como deuda opcional en REQ-021 para no ampliar el alcance del MVP.

**ADR-006: Alcance = páginas raíz de listado del sidebar**
- **Contexto**: el usuario pidió «cada página principal que liste cosas» y dio 4 ejemplos; hay páginas de detalle, sub-listados, dashboards y ajustes que también listan elementos.
- **Decisión**: incluir las 14 páginas raíz de listado del sidebar (tabla 5.7). Excluir dashboards (`PensionFinancePage`), páginas de detalle (`HomeShowPage`, `AutoShowPage`, `InstitutionShowPage`, `BankDetailPage`, `DebtBillsPage`, `BillsPage`), sub-listados de sección (`DebtInformationTemplatesPage`, `AutomationPluginsPage`) y ajustes (`SettingsPage` ya tiene su propio buscador; `SettingsCurrenciesPage` es un catálogo de configuración).
- **Consecuencias**: cobertura acorde al pedido, sin invadir contextos donde la búsqueda compite con otra navegación. Queda documentado como supuesto para validación.

---

## 5. Diseño Técnico

### 5.1 Diagrama de arquitectura

```
Página de listado (p. ej. ServicesPage, tab "servicios")
   │  const [query, setQuery] = useListSearch()        // ?q=
   │  const deferred = useDeferredValue(query)
   │  const visible = useMemo(() => filterBySearch(items, deferred, fields), [...])
   ├── <ListSearch value={query} onChange={setQuery} resultCount={visible.length} />
   │        └── role="search" + input[type=search] + limpiar + role="status"
   ├── visible.length === 0 && items.length > 0
   │        └── <SearchNoResults onClear={() => setQuery('')} />
   └── visible.map(...)  // cards existentes, sin cambios de render
```

No hay backend, DB ni MCP en el flujo.

### 5.2 Componentes

#### 5.2.1 `frontend/src/utils/search.ts` (nuevo)

- **Responsabilidad**: plegar texto (acentos/mayúsculas) y filtrar listas por subcadena sobre varios campos.
- **Interfaz**:

```ts
export type SearchField = string | number | null | undefined

export function foldText(value: string): string
export function matchesSearch(query: string, fields: SearchField[]): boolean
export function filterBySearch<T>(
  items: T[],
  query: string,
  fields: (item: T) => SearchField[],
): T[]
```

- **Comportamiento**:
  - `foldText('Marrón') === 'marron'`; `foldText('Núñez') === 'nunez'`.
  - `matchesSearch('', ...) === true` y `filterBySearch(items, '   ', ...) === items`.
  - `null`/`undefined` se ignoran; números se convierten a string (`2026` encuentra el año).
  - Subcadena, sin fuzzy ni ranking.
- **Reutilización**: `Select.tsx` importa `foldText` y elimina su `normalizeText` privada (mismo comportamiento).

#### 5.2.2 `frontend/src/hooks/useListSearch.ts` (nuevo)

- **Responsabilidad**: leer y escribir `?q=` preservando el resto de los params.
- **Interfaz**: `useListSearch(param = 'q'): [string, (value: string) => void]`.
- **Comportamiento**:
  - Lee `searchParams.get('q') ?? ''` y recorta a 100 caracteres.
  - Escribe con `setSearchParams(prev => ..., { replace: true })` para no llenar el historial.
  - Si el valor queda vacío o solo espacios, elimina `q`.
  - No toca `tab`, `status`, `year`, `month`, `home`, `scope` ni ningún otro param.

#### 5.2.3 `frontend/src/components/ListSearch.tsx` (nuevo)

- **Props**: `{ value: string; onChange: (value: string) => void; resultCount?: number }`.
- **Render**:
  - Contenedor `<div role="search" aria-label={t('app.search')}>`.
  - Ícono `search` envuelto en un `<span aria-hidden="true">` (el componente `Icon` no acepta `aria-hidden`).
  - `<input type="search" value={value} onChange={...} maxLength={100} autoComplete="off" spellCheck={false} placeholder={t('app.search')} aria-label={t('app.search')} />`.
  - `onKeyDown`: `Escape` → `onChange('')`.
  - Botón de limpiar (ícono `cancel` de 16 px en un área táctil de `w-11 h-11` = 44×44 px, `aria-label={t('app.clear_search')}`) visible solo con `value !== ''`; al limpiar devuelve el foco al input. El input reserva `pr-14` para que el texto no quede debajo del botón.
  - `<span role="status" aria-live="polite" className="sr-only">` con `''` si `value.trim() === ''`, `t('app.no_results')` si `resultCount === 0`, o `` `${resultCount} ${t('app.search_results')}` ``.
- **Estilos**: `min-h-[44px]`, `bg-card`, `text-text`, `placeholder:text-text-secondary`, `border-border`, `rounded-ios`, foco visible. Se oculta el botón nativo de `type="search"` con `[&::-webkit-search-cancel-button]:hidden` para no duplicar la X.

#### 5.2.4 `frontend/src/components/SearchNoResults.tsx` (nuevo)

- **Props**: `{ onClear: () => void }`.
- **Render**: card centrada con ícono `search`, título `t('app.no_results')`, texto `t('app.search_no_results_hint')` y botón «Limpiar búsqueda» (`t('app.clear_search')`, ícono `cancel`, `min-h-[44px]`).
- **Uso**: solo cuando `items.length > 0 && visible.length === 0`.

#### 5.2.5 Páginas (modificación)

Cada página sigue la misma receta (ver 5.7 para campos y puntos de inserción):

1. `const [query, setQuery] = useListSearch()`.
2. `const deferredQuery = useDeferredValue(query)`.
3. `const visible = useMemo(() => filterBySearch(baseFiltrada, deferredQuery, (item) => [ ...campos ]), [baseFiltrada, deferredQuery])`.
4. Insertar `<ListSearch value={query} onChange={setQuery} resultCount={visible.length} />` encima del listado.
5. Renderizar `SearchNoResults` en lugar del listado cuando `base.length > 0 && visible.length === 0`.
6. Mantener el estado vacío «sin datos» existente cuando `base.length === 0`.
7. Componer con el filtro/tab existente: la búsqueda se aplica **después** del filtro de vista/estado/ámbito.

### 5.3 Modelo de datos

Sin cambios. No hay tablas, columnas ni migraciones nuevas. El término de búsqueda no se persiste en SQLite: vive en la URL (`?q=`).

### 5.4 APIs / Contratos

Sin cambios. No se crean ni modifican endpoints, DTOs ni query params de la API HTTP. Los listados se siguen obteniendo con las llamadas actuales (`GET /api/homes`, `GET /api/institutions`, `GET /api/services`, `GET /api/autos`, `GET /api/banks`, `GET /api/debts`, etc.).

### 5.5 Dependencias

- **Internas**: `frontend/src/components/Icons.tsx`, `useI18nStore`, `useSearchParams` de `react-router-dom`, `useDeferredValue`/`useMemo` de React 19, `Select.tsx` (importa `foldText`).
- **Externas**: ninguna nueva. No se agrega Fuse.js, MiniSearch ni librería de debounce.

### 5.6 i18n

Agregar a `frontend/public/i18n/es.json` y `en.json` (fuente de verdad; `frontend/src/i18n/` es copia generada por el build):

| Clave | es | en |
|---|---|---|
| `app.clear_search` | Limpiar búsqueda | Clear search |
| `app.search_results` | resultados | results |
| `app.search_no_results_hint` | Probá con otro término. | Try another term. |

Se reutilizan `app.search` y `app.no_results`. No se edita `public/i18n/` a mano.

### 5.7 Alcance por página y campos de búsqueda

| # | Página | Ruta / vista | Campos buscados |
|---|---|---|---|
| 1 | Casas — `HomesPage` | `/home` | `name`, `address` |
| 2 | Servicios — `ServicesPage` | `/services?tab=servicios` | `name`, `institution`, `targetLabel` (nombre de casa o `marca modelo (placa)` del auto) |
| 3 | Instituciones — `InstitutionsPage` | `/institutions` | `name`, nombre de categoría (`getCategoryName`), etiqueta de ámbito localizada |
| 4 | Autos — `AutosPage` | `/autos` | `brand`, `model`, `year`, `placa`, `vin`, `autoColorLabel(color)` |
| 5 | Deudas — `DeudasPage` | `/deudas?tab=deudas` | `description`, `institution_name`, `identifier` |
| 6 | Bancos — `BanksPage` | `/bancos` | `name`, `short_code`, `notes`, nombre localizado del país (`countryName`) y código ISO |
| 7 | Hijos — `HijosPage` | `/pension/hijos` | `first_name`, `last_name`, `notes` |
| 8 | Categorías — `CategoriasPage` | `/pension/categorias` | `name`, `description` |
| 9 | Salarios — `SalariesPage` | `/pension/salarios` | `employer`, `note` |
| 10 | Notificaciones — `NotificationsPage` | `/pension/notificaciones` | `name`, `email` (solo la lista de destinatarios) |
| 11 | Automatizaciones — `AutomationPage` | `/automation` | `label`, `identifier`, `institution_name`, `plugin_name` |
| 12 | Presupuesto — `BudgetPage` | `/budget` | nombre de grupo, nombre de categoría, `service_names[]` (ver REQ-012) |
| 13 | Transacciones — `BudgetTransactionsPage` | `/budget/transacciones` | `payee`, `memo`, `category_name`, `account_name` (solo transacciones) |
| 14 | Registros — `RegistrosPage` | `/pension/registros` | `child_name`, `category_name`, `notes`, `evidence_notes` (solo registros del mes) |

**Puntos de inserción y comportamiento por página**:

- **HomesPage**: la barra va debajo del header y encima del grid; se aplica sobre `visibleHomes` (filtro de estado ya aplicado). Mientras hay texto en `q`, se renderiza el **grid plano** (igual que la rama `filterActive`), no el `SortableGrid`, para no reordenar una lista parcial. El modal de filtro no cambia. Precedencia de estados: sin casas → `EmptyCard` existente; filtro de estado sin coincidencias → bloque `home.filter.no_matches` existente; con casas y filtro pero sin coincidencias de texto → `SearchNoResults`.
- **ServicesPage**: la barra va dentro de la rama `tab === 'servicios'`, encima del grid de `filteredServices`; se aplica sobre `filteredServices` (vista `pending`/`paid`/`inactive` ya aplicada). No aparece en `analisis`, `calendario` ni `grafica`.
- **InstitutionsPage**: la barra va debajo del header, a ancho completo, encima del grid; se aplica sobre `visibleInstitutions` (ámbito ya aplicado).
- **AutosPage**: la barra va debajo del resumen financiero y encima del grid.
- **DeudasPage**: dentro de la rama `tab === 'deudas'`, encima del grid de `filteredDebts` (vista ya aplicada).
- **BanksPage**: debajo del header/subtítulo y encima del grid.
- **HijosPage / CategoriasPage / SalariesPage / AutomationPage**: debajo del header y encima del grid.
- **NotificationsPage**: debajo del header y encima de la lista de destinatarios; con `q` no vacío se oculta el bloque de historial.
- **BudgetPage**: debajo del selector de mes/acciones y encima de los grupos; se filtran grupos y categorías según REQ-012; el conteo es la cantidad de categorías visibles.
- **BudgetTransactionsPage**: debajo del selector de mes y encima de la lista/tabla; con `q` no vacío se oculta la sección de transferencias.
- **RegistrosPage**: encima de la sección de registros del mes; con `q` no vacío se oculta la sección de salarios y se muestran solo los registros filtrados; el formulario de alta manual y la edición inline no cambian.

> Las páginas con listas en cards y en tabla (`BudgetTransactionsPage`) deben aplicar el mismo array filtrado a ambas representaciones.

### 5.8 Archivos previstos

| Archivo | Acción |
|---|---|
| `frontend/src/utils/search.ts` | Crear (`foldText`, `matchesSearch`, `filterBySearch`) |
| `frontend/tests/search.test.ts` | Crear (tests de la utilidad) |
| `frontend/src/hooks/useListSearch.ts` | Crear (sincronización con `?q=`) |
| `frontend/src/components/ListSearch.tsx` | Crear |
| `frontend/src/components/SearchNoResults.tsx` | Crear |
| `frontend/src/components/Select.tsx` | Modificar (importar `foldText`, eliminar la copia privada) |
| `frontend/src/pages/HomesPage.tsx` | Modificar |
| `frontend/src/pages/ServicesPage.tsx` | Modificar |
| `frontend/src/pages/InstitutionsPage.tsx` | Modificar |
| `frontend/src/pages/AutosPage.tsx` | Modificar |
| `frontend/src/pages/DeudasPage.tsx` | Modificar |
| `frontend/src/pages/BanksPage.tsx` | Modificar |
| `frontend/src/pages/HijosPage.tsx` | Modificar |
| `frontend/src/pages/CategoriasPage.tsx` | Modificar |
| `frontend/src/pages/SalariesPage.tsx` | Modificar |
| `frontend/src/pages/NotificationsPage.tsx` | Modificar |
| `frontend/src/pages/AutomationPage.tsx` | Modificar |
| `frontend/src/pages/BudgetPage.tsx` | Modificar |
| `frontend/src/pages/BudgetTransactionsPage.tsx` | Modificar |
| `frontend/src/pages/RegistrosPage.tsx` | Modificar |
| `frontend/public/i18n/es.json` / `en.json` | Modificar (3 claves nuevas) |
| `public/` | Salida del build de Vite: `index.html` y bundles con hash cambian |
| `frontend/tsconfig.tsbuildinfo` | Artefacto de `tsc -b` (se regenera con el build) |
| `docs/specs/SPEC-184-buscador-listados-principales.md` | Crear |

---

## 6. Impacto en tools MCP

> Obligatorio (`DELIV-MCP-IMPACT`). El cambio es 100 % frontend; no toca `cmd/mcp-server/`, `internal/mcp/`, `internal/api/`, `internal/services/`, `internal/storage/`, `internal/models/`, `migrations/` ni `docs/mcp/`.

### 6.1 Tools nuevas

Ninguna.

### 6.2 Tools existentes modificadas

Ninguna. Las tools de listado (`entities_search`, `autos_list`, `bank_accounts_search`, `credit_cards_search`, `debt_bills_list`, `bills_by_month`, etc.) ya filtran dentro del proceso MCP sobre las listas completas que devuelve la API (`internal/mcp/api/entities.go`, `internal/mcp/api/autos.go`) y no dependen de query params del HTTP. El buscador de la UI no cambia sus schemas ni su comportamiento.

### 6.3 Ruta de dependencia (tool → cliente → endpoint → handler → servicio → storage → tabla)

N/A: ninguna tool MCP participa en este flujo. La ruta de la feature es UI → `filterBySearch` en memoria; no hay endpoint nuevo ni modificado.

### 6.4 Cobertura CRUD

**Sin entidades CRUD.** La spec no crea ni modifica entidades, tablas, columnas ni migraciones; solo agrega filtrado de presentación en el cliente. `docs/mcp/tools/crud-coverage.json` no cambia.

### 6.5 Tools existentes afectadas por rutas compartidas

Ninguna: ningún archivo previsto figura en `shared.affects_all` ni en `entrypoints`/`dependencies` de `docs/mcp/tools/impact.json` (el manifiesto no declara rutas de `frontend/`).

```text
$ ./scripts/check-mcp-impact.sh --check-map
[mcp-impact] ✓ manifiesto válido: 112 tools registradas y todas sus rutas existen

$ ./scripts/check-mcp-impact.sh --files frontend/src/pages/HomesPage.tsx \
    frontend/src/pages/InstitutionsPage.tsx frontend/src/pages/ServicesPage.tsx \
    frontend/src/pages/AutosPage.tsx frontend/src/components/ListSearch.tsx \
    frontend/src/utils/search.ts frontend/src/hooks/useListSearch.ts \
    frontend/public/i18n/es.json frontend/public/i18n/en.json
[mcp-impact] sin tools afectadas
```

### 6.6 Validación del subagente

Validación subagente: `general` — sesión `ses_dbdb4c636ffelJ1Ehs7zBgF426` — veredicto: **ninguna tool afectada**; sin entidades CRUD.

Fundamento: el cambio no toca backend, esquema, migraciones ni `contracts.json`; las tools de listado ya filtran en el proceso MCP y no consumen query params del HTTP. Se evaluó además el escenario alternativo de agregar `q` a los endpoints (descartado en ADR-001): habría marcado `entities_search`, `autos_list`, `bills_list`, `debt_bills_list`, `bank_accounts_search`, `credit_cards_search` y las tools de `shared.affects_all`, por lo que se mantiene el filtro en cliente.

**Manifest**: `docs/mcp/tools/impact.json`<br>
**Contrato**: `docs/mcp/tools/contracts.json`

---

## 7. Criterios de Aceptación

### 7.1 Funcionales

- [ ] `CA-SEARCH-PAGES`: Las 14 páginas de la tabla 5.7 muestran una barra de búsqueda sobre su listado principal.
- [ ] `CA-SEARCH-TABS`: En `/services` el buscador aparece en el tab «Servicios» y no en «Análisis», «Calendario» ni «Gráfica»; en `/deudas` aparece en el tab «Deudas» y no en «Análisis», «Calendario» ni «Gráfica».
- [ ] `CA-SEARCH-MATCH`: Escribir `marron` filtra `Marrón`, `NUNEZ` filtra `Núñez` y `demo` filtra `Casa Demo` / `Servicio Demo`, sin distinguir mayúsculas ni acentos.
- [ ] `CA-SEARCH-FIELDS`: Para cada página, un término que exista solo en uno de los campos de la tabla 5.7 (p. ej. `placa` en autos, `identifier` en deudas, `email` en notificaciones, `service_names` en presupuesto) devuelve el elemento correspondiente.
- [ ] `CA-SEARCH-COMPOSE`: En `/home` con filtro de estado activo, la búsqueda se aplica sobre las casas ya filtradas; en `/institutions` con ámbito «Auto», solo busca entre las de ese ámbito; en `/services` y `/deudas` respeta la vista de estado seleccionada.
- [ ] `CA-SEARCH-URL`: Al escribir, la URL incluye `q=<término>`; al recargar se mantiene el filtro; al entrar a un detalle y volver con el botón atrás, el filtro sigue aplicado; limpiar elimina `q` de la URL; cambiar de tab no borra `q`.
- [ ] `CA-SEARCH-EMPTY`: Con datos y sin coincidencias se muestra `SearchNoResults` con «Sin resultados», la ayuda y «Limpiar búsqueda»; con el listado base vacío se mantiene el estado vacío existente con su acción de alta.
- [ ] `CA-SEARCH-HOMES`: En `/home`, mientras hay texto en `q` el listado se renderiza como grid plano (sin handles de arrastre); con `q` vacío vuelve el `SortableGrid` y el reordenamiento funciona. La precedencia de estados es la de 5.7.
- [ ] `CA-SEARCH-CLEAR`: El botón de limpiar (X) vacía el término, devuelve el foco al input y restaura el listado completo; `Escape` hace lo mismo.
- [ ] `CA-SEARCH-A11Y`: El contenedor tiene `role="search"`, el input tiene nombre accesible y `type="search"`, el botón de limpiar es enfocable con nombre accesible y el conteo se anuncia en `role="status"` (con `q` vacío no anuncia nada).
- [ ] `CA-SEARCH-DEFER`: Escribir rápido no bloquea el input; la lista se actualiza con `useDeferredValue` y no hay errores de render.
- [ ] `CA-SEARCH-SECTIONS`: En `/pension/registros`, `/budget/transacciones` y `/pension/notificaciones`, con `q` no vacío se ocultan las secciones auxiliares y se muestra solo la lista filtrada; con `q` vacío se ve todo como hoy.
- [ ] `CA-SEARCH-BUDGET`: En `/budget`, buscar un grupo muestra todas sus categorías; buscar una categoría muestra esa categoría con su grupo; los grupos sin coincidencias se ocultan; si nada coincide se muestra el estado sin resultados.
- [ ] `CA-SEARCH-TRANSACTIONS`: En `/budget/transacciones`, el mismo array filtrado se aplica a las cards móviles y a la tabla desktop.
- [ ] `CA-SEARCH-NO-AUTOFOCUS`: Al cargar cualquiera de las páginas, el buscador no roba el foco.
- [ ] `CA-SEARCH-MOBILE`: A 360 px de ancho el input y el botón de limpiar no se solapan y el área táctil es de al menos 44 px.
- [ ] `CA-UI-INPUT-TOKENS`: El input y el estado sin resultados usan `bg-card`, `text-text`, `text-text-secondary` y `border-border`; no hay `bg-white`, `text-black` ni colores hardcodeados.
- [ ] `CA-UI-STYLE`: La barra usa `rounded-ios`, `min-h-[44px]`, ícono `search` y botón de limpiar con área táctil de 44 px; el foco es visible en ambos temas.
- [ ] `CA-UI-DARKMODE`: Buscador, placeholder, botón de limpiar, conteo y estado sin resultados son legibles en light y darkmode.
- [ ] `CA-UI-I18N`: Las 3 claves nuevas existen como string en `es.json` y `en.json`; `npm run check:i18n` pasa; no se editó `public/i18n/` a mano.
- [ ] `CA-UI-LIST-PATTERN`: No se agregaron formularios inline; las cards, el `CreateMenu` y los `EmptyCard` se mantienen.
- [ ] `CA-UI-CREATE-MENU`: No se agregaron botones «Crear»/«+» en headers ni estados vacíos.
- [ ] `CA-UI-GUARDRAIL`: `npm run check:ui` pasa; no hay `<select>` ni `<input type="checkbox">` nuevos.
- [ ] `CA-UI-TABS`: No se agregaron tabs ni se modificó `Tabs.tsx`.
- [ ] `CA-UX-EMPTY`: Los dos estados vacíos son mutuamente excluyentes y el de «sin resultados» ofrece limpiar.
- [ ] `CA-UX-FEEDBACK`: El conteo de resultados se anuncia y limpiar restaura el listado.
- [ ] `CA-UX-LOADING`: El `LoadingSpinner` de cada página sigue funcionando y el buscador no se renderiza antes de que los datos estén disponibles.

### 7.2 No funcionales

- [ ] `CA-ARCH-IHOST`: Sin dependencias nuevas; el bundle no incorpora librerías de búsqueda; no hay requests adicionales.
- [ ] `CA-ARCH-STACK`: Solo React + TypeScript + Tailwind existentes; `go build ./...` sin cambios.
- [ ] `CA-ARCH-FOLDERS`: Los archivos nuevos están en `frontend/src/{utils,hooks,components}/` y el test en `frontend/tests/`.
- [ ] `CA-ARCH-LAYERS`: No se agregó lógica de negocio ni acceso a datos fuera de las capas existentes.
- [ ] `CA-DATA-PRODCOPY`: N/A justificado: el resultado no depende del contenido de producción.
- [ ] `CA-NF-PERF`: Con 500 ítems sintéticos, escribir en el buscador de una página no produce jank perceptible en un móvil de gama baja; se mide con `performance.now()` y se documenta.
- [ ] `CA-SEC-SYNTHETIC`: Tests y ejemplos usan `Casa Demo`, `Servicio Demo`, `Auto Demo`, `demo@example.com`, `+1 555 0100`, `F000000000000001`.
- [ ] `CA-SEC-NO-PII`: No se commitean nombres, teléfonos, emails ni montos reales.
- [ ] `CA-SEC-COMMIT`: `git diff --cached` solo contiene `.ts`/`.tsx`, i18n y la spec.
- [ ] `CA-TEST-LOCAL`: `cd frontend && npm test && npm run check:ui && npm run check:i18n && npm run check:numbers && npm run build`; `go build ./...` y `go test ./...` verdes.
- [ ] `CA-TEST-MCP-CONTRACT`: `go test ./internal/mcp/...` y `go test ./internal/api -run TestMCPBackendContract` verdes.

### 7.3 Testing

- **Unit tests** (`frontend/tests/search.test.ts`, `npm test`):
  - `foldText` pliega `á/é/í/ó/ú/ñ/ü/ç` y mayúsculas.
  - `matchesSearch` devuelve `true` con query vacía o solo espacios.
  - Ignora `null`/`undefined` y convierte números (`year: 2026`).
  - `filterBySearch` mantiene el orden original y no muta el array.
  - Campos múltiples: coincide por cualquiera.
  - Texto sin coincidencias devuelve `[]`.
- **Integration tests**: `npm run build` (incluye `check:ui`, `check:i18n`, `check:numbers`, `tsc -b` y Vite). `go test ./...` sin cambios de backend.
- **E2E manual** (usuario): para cada página de la tabla 5.7, escribir un término que exista y otro que no; verificar filtrado, sin resultados, limpiar, `?q=`, volver del detalle y darkmode. En `/services` y `/deudas`, verificar que el buscador solo aparece en el tab de listado. En `/budget`, `/budget/transacciones` y `/pension/registros`, verificar el ocultamiento de secciones auxiliares.
- **Carga/Performance**: sembrar 500 ítems sintéticos (o el máximo realista) en una copia de `/tmp` y medir el tiempo de filtrado con `performance.now()` en el navegador; documentar el resultado y si hace falta precalcular `searchText`.

### 7.4 Proceso y entrega

- [ ] `CA-TEST-SERVER`: `./scripts/check-server.sh` responde `{"status":"ok"}` antes de avisar al usuario.
- [ ] `CA-TEST-KILLALL`: el server de prueba se detiene por PID propio; no se usa `killall` ni `pkill` sobre servidores de otras sesiones.
- [ ] `CA-TEST-TESTUSER`: la prueba autenticada usa `./scripts/create-test-user.sh` con `DATA_DIR` en `/tmp`.
- [ ] `CA-TEST-USER-FLOW`: se pregunta 🤖 antes de correr el server y antes de cerrar la spec; no se marcan criterios hasta la confirmación.
- [ ] `CA-TEST-ROBOT`: las preguntas de flujo usan 🤖.
- [ ] `CA-TEST-CHECKLIST`: la checklist de `docs/rules/60-testing.md` está completa antes de `pending_release`.
- [ ] `CA-SEC-HOOKS`: hooks instalados y commit sin `--no-verify`.
- [ ] `CA-SEC-LOGS`: no se agregaron logs con términos de búsqueda ni datos de entidades.
- [ ] `CA-DELIV-WORKTREE`: trabajo en `../p40la-ihost-spec-184` sobre `feature/SPEC-184`; `./scripts/check-worktree.sh` verde.
- [ ] `CA-DELIV-PARALLEL`: no se tocan ramas ni worktrees ajenos.
- [ ] `CA-DELIV-CONFIRM`: merge y push con confirmación explícita, sin `--force`.
- [ ] `CA-DELIV-COMMIT`: commits con formato `SPEC-184: ...`.
- [ ] `CA-DELIV-RELEASE`: merge, push, tracker, label, cierre y limpieza en el mismo ciclo.
- [ ] `CA-DELIV-CHECKRELEASE`: `/spec-check-release` ejecutado tras el release.
- [ ] `CA-DELIV-HOOKS`: hooks instalados e idempotentes.
- [ ] `CA-DELIV-MCP-IMPACT`: `./scripts/check-mcp-impact.sh --files` antes de codificar y `--staged --gate` antes del commit.
- [ ] `CA-DELIV-MCP-IMPACT-SUBAGENT`: la sección 6 registra la validación del subagente con agente, sesión y veredicto.
- [ ] `CA-DELIV-MCP-CRUD`: `./scripts/check-mcp-crud-coverage.sh --staged` pasa con «Sin entidades CRUD».
- [ ] `CA-DELIV-LABELS`: labels `spec/draft` → `spec/pending-execution` → `spec/in-progress` → `spec/pending-release` → `spec/released`, sin labels genéricos.
- [ ] `CA-DELIV-DEPLOY`: el deploy al iHost lo autoriza el usuario; `/health` verificado.

---

## 8. Plan de Implementación

### 8.1 Fases

| Fase | Descripción | Estimación | Dependencias |
|---|---|---|---|
| 1 | `utils/search.ts` + `tests/search.test.ts`; extraer `foldText` de `Select` | 45 min | Ninguna |
| 2 | `useListSearch`, `ListSearch`, `SearchNoResults` y claves i18n | 1 h | Fase 1 |
| 3 | Páginas explícitas: Casas, Servicios, Instituciones, Autos | 1.5 h | Fase 2 |
| 4 | Resto de páginas: Deudas, Bancos, Hijos, Categorías, Salarios, Notificaciones, Automatizaciones | 2 h | Fase 3 |
| 5 | Páginas con secciones/tablas: Presupuesto, Transacciones, Registros | 2 h | Fase 4 |
| 6 | Guardrails, darkmode, inglés, medición de rendimiento y prueba manual | 1.5 h | Fase 5 |

### 8.2 Milestones

1. **MVP**: utilidad + componente + hook + las 4 páginas explícitas (casas, servicios, instituciones, autos) con `?q=`, sin resultados y limpiar.
2. **V1.0**: las 14 páginas, composición con filtros, secciones auxiliares, accesibilidad, i18n y darkmode verificados.

### 8.3 Notas de implementación

| Requerimiento | Estado | Detalle |
|---|---|---|
| REQ-001 a REQ-014 | Implementados | 14 páginas con `ListSearch`, `?q=`, `SearchNoResults`, limpiar con botón y Escape, conteo en `role="status"`, composición con filtros/tabs y secciones auxiliares ocultas al buscar. |
| REQ-015 | Implementado | En `/services` y `/deudas` el buscador vive dentro del tab de listado; `q` se conserva al cambiar de tab. |
| REQ-016 | No aplicado | No se precalcula `searchText`: las listas reales del producto están muy por debajo de 500 ítems y `useDeferredValue` + `useMemo` alcanzan sin jank en la prueba local. |
| REQ-017 | No implementado | No se resalta el término: hacerlo exigía reescribir el render de cada card y se priorizó no tocar el marcado existente. |
| REQ-018 | Implementado | Búsqueda por varias palabras: todas deben aparecer, en cualquier orden. |
| REQ-019 | No implementado | Placeholder genérico `app.search` en todas las páginas (P2). |
| REQ-020 | No implementado | Sin `localStorage`; el término vive solo en `?q=` (P2). |
| REQ-021 | No aplicado | Las otras copias de normalización quedan como deuda P2. |

- En `/budget` el conteo de resultados es la cantidad de **categorías visibles**; buscar un grupo muestra todas sus categorías.
- En `/budget/transacciones` el mismo array filtrado alimenta las cards móviles y la tabla de escritorio.
- En `/pension/registros` el cambio de mes ahora actualiza `year` y `month` preservando el resto de los parámetros (incluido `q`), para no perder la búsqueda al navegar el período.

---

## 9. Riesgos y Mitigaciones

| Riesgo | Probabilidad | Impacto | Mitigación |
|---|---|---|---|
| El alcance de 14 páginas deja alguna sin cubrir o con comportamiento distinto | Media | Medio | Tabla 5.7 con campos y puntos de inserción; checklist de QA página por página |
| `foldText` extraído de `Select` altera el filtrado de dropdowns existentes | Baja | Medio | Mismo algoritmo; test de la utilidad y prueba de los dropdowns con `addOption` (SPEC-181) |
| El hook de URL pisa `tab`/`status`/`year`/`month` de otras páginas | Baja | Medio | Actualización funcional de `URLSearchParams`; prueba manual de cambio de tab con `q` activo |
| El filtrado por tecla produce jank en un móvil de gama baja | Baja | Medio | `useDeferredValue` + `useMemo`; medición con 500 ítems; P1 de `searchText` precalculado |
| El usuario espera el buscador en el tab de análisis de servicios/deudas | Media | Bajo | ADR-004 documentado; el término se conserva en `q` y se aplica al volver al listado |
| Los grupos de presupuesto quedan vacíos o duplicados al filtrar | Media | Bajo | REQ-012 y `CA-SEARCH-BUDGET` con reglas explícitas |
| `type="search"` muestra dos botones de limpiar según el navegador | Media | Bajo | Ocultar `::-webkit-search-cancel-button`; verificar en Chrome y Safari |
| La búsqueda por país depende del idioma activo | Baja | Bajo | Incluir nombre localizado y código ISO en los campos |
| El término queda en la URL al compartir un enlace y confunde | Baja | Bajo | `q` se elimina si está vacío; el botón de limpiar es visible |

---

## 10. Notas y Referencias

- Reglas: `docs/rules/20-ui.md` (`UI-INPUT-TOKENS`, `UI-I18N`, `UI-DARKMODE`, `UI-LIST-PATTERN`, `UI-GUARDRAIL`), `docs/rules/30-ux.md` (`UX-EMPTY`, `UX-FEEDBACK`, `UX-LOADING`), `docs/rules/50-security.md`, `docs/rules/60-testing.md`, `docs/rules/70-delivery.md`.
- Precedentes: SPEC-118 (filtrado sin acentos en `Select`), SPEC-181 (buscador searchable y accesibilidad), SPEC-140 (`UI-SELECT`, `UI-NUMBER-INPUT`).
- Web: MDN `String.prototype.normalize` y `<input type="search">`; React `useDeferredValue`; W3C ARIA22 `role="status"`; W3C APG Search Landmark; Carbon y Supabase (empty states); LogRocket y Next.js Learn (`?q=` con `replace`).
- Páginas excluidas y por qué: ver ADR-006.
- Datos de ejemplo: `Casa Demo`, `Servicio Demo`, `Auto Demo`, `Proveedor Demo`, `demo@example.com`, `+1 555 0100`, `demo-account-001`, `F000000000000001`.

---

## 11. Historial de Cambios

| Fecha | Autor | Descripción |
|-------|-------|-------------|
| 2026-12-04 | opencode | Creación inicial de la especificación |
| 2026-12-04 | opencode | Issue #187 creado; spec lista para implementar (`pending_execution`) |
| 2026-12-04 | opencode | Implementación completa en `feature/SPEC-184` (`in_progress`): utilidad, hook, componentes, 14 páginas, i18n y tests |
| 2026-12-04 | opencode | Fix QA `CA-SEARCH-MOBILE` (área táctil de 44 px) en `c5f8814f` |
| 2026-12-04 | devops | QA aprobado (AGE-102/AGE-103) y Security aprobado sin hallazgos (AGE-104); spec preparada para release (`pending_release`) |
| 2026-12-04 | devops | Release `v0.5.39` publicado (workflow `47410686100`, multi-arch); merge `abbdafd6`, bump `6242872e`; spec `released` e issue #187 cerrado |
