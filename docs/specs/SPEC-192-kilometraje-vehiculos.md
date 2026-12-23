---
title: "Kilometraje y nivel de combustible por vehículo"
id: "SPEC-192"
status: "released"
author: "Arquitecto de Specs (Paperclip)"
created: "2026-12-23"
updated: "2026-12-23"
release: "v0.5.46 / mcp-v0.6.20 — 2026-12-23 — commit e684095a"
github_issue: 195
---

# Kilometraje y nivel de combustible por vehículo

**ID**: SPEC-192  
**Estado**: released  
**Release**: app `v0.5.46` (workflow `51365384188`) y MCP `mcp-v0.6.20` (workflow `51365391176`) — 2026-12-23 — commit `e684095a`  
**Autor**: Arquitecto de Specs (Paperclip)  
**Creado**: 2026-12-23  
**Actualizado**: 2026-12-23

---

## 1. Resumen Ejecutivo

Hoy la ficha de un vehículo (pestañas Finanzas, Alquileres, Mantenimientos, Inspecciones, Seguros y Combustible) no permite registrar la evolución del odómetro ni el nivel del tanque. El único kilometraje que existe es el campo `mileage` de cada mantenimiento, que no sirve como historial independiente, y el nivel de combustible no se registra en ningún lado.

Esta spec agrega a **Vehículos**:

1. Una configuración del vehículo: **barras de combustible** (`fuel_bars`, entero 2..20), la cantidad de líneas o barras del indicador que el usuario cuenta en el tablero (p. ej. a partir de una foto). No hay carga ni análisis de fotos: el usuario cuenta las líneas y las escribe.
2. La pestaña **Kilometraje** con un registro mínimo: **valor entero positivo** y **fecha y hora** y, cuando el vehículo tiene `fuel_bars`, el **nivel de combustible** elegido en barras, con medias barras (p. ej. 4.5 = entre la barra 4 y 5) dentro del rango 1..`fuel_bars`. El porcentaje se deriva de `fuel_level / fuel_bars * 100`. Un registro de kilometraje no puede ser inferior a otro anterior: la secuencia ordenada por fecha y hora debe ser no decreciente.

La funcionalidad se expone por API HTTP y por MCP: configuración de `fuel_bars` en `autos_create`/`autos_update`/`autos_list` y CRUD completo de `auto_mileage_logs` (`auto_mileage_logs_create`, `auto_mileage_logs_list`, `auto_mileage_logs_update`, `auto_mileage_logs_delete`), con la tool de registro y la carga del nivel de combustible al marcar el kilometraje. El diseño MCP/UI fue pensado con dos subagentes en paralelo (ver sección 6).

Impacto en el iHost: una migración aditiva (`0079_auto_mileage_logs`) que agrega una columna nullable a `autos`, crea una tabla liviana con un índice y es reversible; sin dependencias nuevas, sin borrar ni invalidar datos y sin Node en runtime.

> **Las reglas no se copian en la spec.** Se citan por ID desde `docs/rules/` y se declaran en la sección 2.

---

## 2. Cumplimiento de reglas

| Regla | Cómo la cumple la spec | Criterio |
|---|---|---|
| `ARCH-STACK` | Go + SQLite (`database/sql`) + React/Tailwind; sin dependencias nuevas ni Node en runtime | `CA-NF-001` |
| `ARCH-FOLDERS` | Modelo en `internal/models/`, storage en `internal/storage/`, lógica en `internal/services/`, HTTP en `internal/api/`, tools en `internal/mcp/tools/autos/` | `CA-ARCH-LAYERS` |
| `ARCH-LAYERS` | `handlers → service → storage → model`; el handler solo parsea y traduce errores; SQL solo en storage | `CA-ARCH-LAYERS` |
| `ARCH-MODULES` | `N/A`: no se crea un módulo nuevo; el cambio vive en las carpetas legacy de autos | `N/A` |
| `ARCH-MCP-TOOLS-MAP` | Cada tool nueva se registra literal con `mcp.AddTool` y se declara en `docs/mcp/tools/impact.json` | `CA-MCP-IMPACT` |
| `ARCH-GO` | `gofmt`, nombres en inglés en código, errores explícitos, `log/slog` | `CA-ARCH-LAYERS` |
| `ARCH-IHOST` | Migración aditiva liviana con un índice; sin dependencias nuevas; lista acotada al historial de un vehículo | `CA-NF-001` |
| `ARCH-CONFIG` | `AGENTS.md` y `docs/rules/` sin cambios | `N/A` |
| `UI-SELECT` | `N/A`: no se agregan desplegables nuevos; `fuel_type` y tipo de vehículo siguen con `Select` | `N/A` |
| `UI-SELECT-ADD` | `N/A`: no hay selector con opción de agregar entidad | `N/A` |
| `UI-NUMBER-INPUT` | `fuel_bars` (formulario del vehículo) y `mileage` (modal de kilometraje) usan `components/NumberInput.tsx`; prohibido `type="number"` nuevo. El nivel de combustible no es un input numérico: es el selector de barras `FuelBarSelector` (botones/segmentos, sin `type="range"` nativo) | `CA-UI-NUMBER-INPUT` |
| `UI-PHONE-INPUT` | `N/A`: no hay teléfonos | `N/A` |
| `UI-INPUT-TOKENS` | Inputs, modal y selector de barras usan `bg-card`, `bg-bg`, `text-text`, `text-text-secondary`, `border-border`, `bg-primary`, `bg-warning`, `bg-danger`; sin colores hardcodeados | `CA-UI-TOKENS` |
| `UI-DARKMODE` | Formulario del vehículo, modal de kilometraje, selector de barras, card y pestaña verificados en darkmode antes de `pending_release` | `CA-UI-DARKMODE` |
| `UI-TOGGLE` | `N/A`: no hay booleanos de entidad en la UI | `N/A` |
| `UI-LIST-PATTERN` | La pestaña lista cards (`AutoMileageLogCard`) con menú de 3 puntos; estado vacío con ícono y explicación; sin formularios inline | `CA-UI-LIST` |
| `UI-CREATE-MENU` | El alta se dispara desde `CardMenu` de 3 puntos en la pestaña; no hay botón «Crear»/«+» directo en el estado vacío | `CA-UI-CREATE-MENU` |
| `UI-EDIT-LABEL` | El menú de cada registro usa `app.edit` («Editar») y `app.delete` | `CA-UI-EDIT-LABEL` |
| `UI-TABS` | La pestaña `kilometraje` se agrega al `Tabs` existente con ícono `toll` y contador; no se implementa `role="tablist"` a mano | `CA-UI-TABS` |
| `UI-I18N` | Claves nuevas en `frontend/public/i18n/{es,en}.json` con paridad y como strings planos; nunca se edita `public/i18n/` | `CA-UI-I18N` |
| `UI-STYLE` | Reutiliza `rounded-ios`, `shadow-ios`, cards y tokens del tema | `CA-UI-TOKENS` |
| `UI-GUARDRAIL` | `npm run check:ui`, `check:i18n` y `check:numbers` verdes; sin `<select>`, `type="number"` ni `role="tablist"` manual | `CA-TEST-LOCAL` |
| `UX-BACK` | `N/A`: no se agregan rutas ni páginas de detalle; el CTA «Configurar barras» navega a la ruta existente `/autos/edit/:id` | `N/A` |
| `UX-MODAL` | `MileageLogModal` usa `z-[60]`, overlay bloqueante sin `onClick`, cierre visible (X y Cancelar) en todos los estados | `CA-UX-MODAL` |
| `UX-MODAL-CONFIRM` | El borrado usa `DeleteModal`, que exige escribir `confirmo`, enfoca el input y confirma con Enter cuando es válido | `CA-UX-MODAL-CONFIRM` |
| `UX-DETAIL-ACTIONS` | Editar y Eliminar viven en el `CardMenu` de cada card; solo el alta está en el menú de la pestaña | `CA-UX-DETAIL-ACTIONS` |
| `UX-DETAIL-READONLY` | La pestaña muestra solo lectura; la edición abre el modal explícito | `CA-UX-DETAIL-READONLY` |
| `UX-PREREQ` | El auto debe existir: backend devuelve 404 `not_found`; si falta `fuel_bars`, la UI muestra banner y bloquea Guardar con CTA para configurarlo, y el backend devuelve `fuel_bars_required` | `CA-UX-PREREQ` |
| `UX-EMPTY` | Sin registros: ícono, texto «Aún no hay registros de kilometraje» y menú de alta en el encabezado | `CA-UI-LIST` |
| `UX-LOADING` | Se carga junto con el resto del detalle (`Promise.all`); controles y Guardar se deshabilitan mientras envía | `CA-UI-LOADING` |
| `UX-FEEDBACK` | Éxito y error por toast; errores de validación junto al campo (valor, fecha/hora, barras, orden, rango de combustible) | `CA-UX-FEEDBACK` |
| `UX-FORMS` | Formulario con una acción primaria (Guardar) y una secundaria (Cancelar); campos obligatorios marcados; validación bloquea el guardado | `CA-UX-FORMS` |
| `DATA-SQLITE` | `database/sql` sobre SQLite; sin ORM; cambios en `migrations/` | `CA-DATA-MIGRATION` |
| `DATA-MIGRATIONS` | `0079_auto_mileage_logs.up.sql` / `.down.sql`; la baja revierte índice, tabla y columna | `CA-DATA-MIGRATION` |
| `DATA-NO-DROP` | No se toca `data/app.db` ni producción; ningún dato existente se borra ni se invalida | `CA-DATA-COMPAT` |
| `DATA-PRODCOPY` | La validación con datos se hace sobre copia de producción en `/tmp`, solo lectura, eliminada al terminar | `CA-DATA-PRODCOPY` |
| `DATA-PROTECTED-SCHEMA` | `N/A`: no se modifica el esquema de `debts`/`debt_bills` | `N/A` |
| `DATA-SSH` | `N/A`: no se opera el iHost para crear la spec | `N/A` |
| `SEC-NO-PII` | La spec y las pruebas usan solo datos sintéticos; sin kilómetros, niveles, fotos ni datos reales | `CA-SEC-SYNTHETIC` |
| `SEC-SYNTHETIC` | Ejemplos con `Demo`, `auto_id: 1`, `mileage: 15200`, `fuel_level: 4.5`, `demo@example.com`, `F000000000000001` | `CA-SEC-SYNTHETIC` |
| `SEC-PRODCOPY` | Copias de producción solo en `/tmp` y borradas al terminar | `CA-DATA-PRODCOPY` |
| `SEC-COMMIT` | `git diff --cached` revisado; sin DBs, PDFs, exports, fotos ni secretos | `CA-SEC-COMMIT` |
| `SEC-HOOKS` | Hooks activos (`core.hooksPath=.githooks`), sin `--no-verify` | `CA-SEC-COMMIT` |
| `SEC-INCIDENT` | `N/A`: no hay secretos ni PII involucrados | `N/A` |
| `SEC-LOGS` | `N/A`: no se publican logs ni capturas con datos reales | `N/A` |
| `TEST-LOCAL` | `go build ./...`, `go test ./...`, `npm run check:ui/check:i18n/check:numbers`, `npm test`, `npm run build` | `CA-TEST-LOCAL` |
| `TEST-MCP-CONTRACT` | Golden regenerado con las 4 tools nuevas y las descripciones/schemas de `autos_*`; `TestToolContracts` y `TestMCPBackendContract` verdes | `CA-MCP-CONTRACT` |
| `TEST-SERVER` | `./scripts/check-server.sh` antes de pedir pruebas al usuario | `CA-TEST-SERVER` |
| `TEST-KILLALL` | Solo `killall` si hace falta detener procesos | `N/A` |
| `TEST-TESTUSER` | Usuario de prueba con `./scripts/create-test-user.sh` para validar endpoints | `CA-TEST-SERVER` |
| `TEST-USER-FLOW` | No se cierra ni pasa a `pending_release` sin pruebas manuales satisfactorias del usuario | `CA-TEST-USER-FLOW` |
| `TEST-ROBOT` | Las preguntas de flujo usan 🤖 | `CA-TEST-USER-FLOW` |
| `TEST-CHECKLIST` | Checklist completa de `docs/rules/60-testing.md` antes de `pending_release` | `CA-TEST-LOCAL` |
| `DELIV-WORKTREE` | La spec y el código se trabajan en `../p40la-ihost-spec-192`, rama `feature/SPEC-192`; `main` sin editar | `CA-DELIV-WORKTREE` |
| `DELIV-PARALLEL` | No se tocan ramas ni worktrees de otras specs | `CA-DELIV-WORKTREE` |
| `DELIV-CONFIRM` | Merge y push solo con confirmación explícita del usuario | `CA-DELIV-CONFIRM` |
| `DELIV-COMMIT` | Commits `SPEC-192: descripción` | `CA-DELIV-COMMIT` |
| `DELIV-RELEASE` | El release solo se hace cuando la spec esté implementada y confirmada | `CA-DELIV-RELEASE` |
| `DELIV-CHECKRELEASE` | `/spec-check-release` antes de declarar terminada | `CA-DELIV-RELEASE` |
| `DELIV-HOOKS` | Hooks instalados; sin `--no-verify` | `CA-SEC-COMMIT` |
| `DELIV-MCP-DOCS` | `docs/mcp/` (autos, READMEs, impact, contracts, crud-coverage) actualizado en el mismo commit | `CA-MCP-DOCS` |
| `DELIV-MCP-DOCS-SUBAGENT` | La redacción de `docs/mcp/` se delegó a un subagente `general` (sesión `ses_d5c956613ffeQtCSC135jSu4KQ`) y el agente principal la revisó e integró | `CA-MCP-DOCS` |
| `DELIV-MCP-IMPACT` | Sección 6 cubre todas las tools que nombra el gate y declara la validación de subagentes | `CA-MCP-IMPACT` |
| `DELIV-MCP-IMPACT-SUBAGENT` | `Validación subagente:` con agentes, sesiones y veredictos | `CA-MCP-IMPACT` |
| `DELIV-MCP-CRUD` | `auto_mileage_logs` declarada en `crud-coverage.json` con create/read-list/update/delete y la migración `0079` declarada en `auto_mileage_logs` y en `autos` | `CA-MCP-CRUD` |
| `DELIV-DOCKER` | `N/A`: no se cambia la imagen ni el deploy | `N/A` |
| `DELIV-LABELS` | Issue con label `spec/draft`; nunca un label genérico | `CA-DELIV-COMMIT` |
| `DELIV-DEPLOY` | `N/A`: no hay deploy en el alcance de la spec | `N/A` |
| `DELIV-ESCALATION` | `N/A`: no hay bloqueo vigente | `N/A` |

---

## 3. Requerimientos

### 3.1 Requerimientos Funcionales (P0 - Obligatorios)

1. **REQ-001 — Pestaña Kilometraje en Vehículos.** El detalle de cada vehículo (`AutoShowPage`) muestra una pestaña **Kilometraje** (`?tab=kilometraje`) con la lista de registros del auto, ordenada de más reciente a más antigua. Aplica a todos los `vehicle_type`; no se agrega una capacidad nueva a la matriz.
2. **REQ-002 — Barras de combustible configurables en el vehículo.** Cada vehículo puede configurar `fuel_bars`: la cantidad de líneas/barras del indicador de combustible (entero entre 2 y 20; `null` = no configurado). Se edita en `AutoFormPage` con `NumberInput` y es opcional. Sólo aplica a vehículos con capacidad de combustible (`car`, `motorcycle`) y `fuel_type` distinto de `electric`; en el resto el campo se oculta y el backend rechaza un `fuel_bars` no nulo con `400 capability_not_applicable`. No hay carga ni OCR de fotos: el usuario cuenta las líneas del indicador y las escribe (el texto de ayuda lo indica).
3. **REQ-003 — Formulario mínimo de kilometraje.** El alta y la edición usan un modal con dos campos base: `mileage` (valor entero positivo, en kilómetros) y `recorded_at` (fecha y hora, formato canónico `YYYY-MM-DDTHH:MM`, hora local, compatible con `datetime-local`) y, cuando el vehículo tiene `fuel_bars`, el **nivel de combustible** en barras. No tiene monto, moneda, institución, notas ni descripción.
4. **REQ-004 — Selector de barras en la UI.** El nivel de combustible se elige con un control de barras (`FuelBarSelector`): tocar/clickear una barra fija el nivel entero (1..`fuel_bars`); los botones táctiles `−` / `+` (44 px) y las flechas del teclado cambian media barra (0.5), de modo que se puede elegir 4.5 (entre la barra 4 y 5). El control muestra el readout `X½ / N · P %` (p. ej. `4½ / 8 · 56 %`), donde `P = round(fuel_level / fuel_bars * 100)` se deriva y no se persiste como verdad. El valor nunca puede ser `0`: el mínimo es 1 barra.
5. **REQ-005 — Nivel de combustible obligatorio al registrar kilometraje.** Si el vehículo tiene `fuel_bars` configurado, `fuel_level` es **obligatorio** en el alta y debe cumplir `1 ≤ fuel_level ≤ fuel_bars` y ser múltiplo de `0.5` (medias barras). Faltar → `400 fuel_level_required`; fuera de rango → `400 fuel_level_out_of_range`; no múltiplo de 0.5 o no finito → `400 invalid_request`. Si `fuel_bars` es `NULL` y se envía `fuel_level` → `400 fuel_bars_required` (en vehículos sin capacidad de combustible o eléctricos → `400 capability_not_applicable`). En tipos sin capacidad de combustible o eléctricos, `fuel_level` se omite y no es obligatorio.
6. **REQ-006 — `fuel_percent` derivado.** La API y el MCP devuelven `fuel_percent` como número de hasta 2 decimales (`round(fuel_level / fuel_bars * 100, 2)`), o `null` cuando `fuel_level` o `fuel_bars` son nulos. La UI puede redondearlo a entero para mostrar (`Math.round`). No se persiste.
7. **REQ-007 — Validación del kilometraje.** `mileage` debe ser un entero estrictamente mayor que cero (`> 0`); se rechazan decimales, cero, negativos y texto. En la UI se usa `NumberInput` y la validación bloquea el guardado mostrando el error junto al campo; en backend un valor inválido devuelve `400 invalid_request`.
8. **REQ-008 — Fecha y hora válida.** `recorded_at` debe ser fecha y hora válidas en el formato canónico `YYYY-MM-DDTHH:MM`; si faltan o son inválidas devuelve `400 invalid_request`. Se guarda como texto en el mismo formato para que el orden cronológico sea lexicográfico.
9. **REQ-009 — Secuencia no decreciente.** Para cada auto, la secuencia ordenada por `(recorded_at ASC, id ASC)` debe ser no decreciente en `mileage`: ningún registro puede tener un valor inferior al de otro registro anterior. En el alta, el nuevo registro debe cumplir `mileage >= mileage` de todo registro anterior y `mileage <= mileage` de todo registro posterior; en la edición se valida igual excluyendo el propio registro. La violación devuelve `400 mileage_out_of_order`. Aplica también cuando el registro tiene `fuel_level`.
10. **REQ-010 — Altas, ediciones y bajas.** `POST /api/autos/{id}/mileage-logs` crea (201); `PUT /api/autos/{id}/mileage-logs/{log_id}` acepta merge parcial de `mileage`, `recorded_at` y/o `fuel_level` (200); si `fuel_level` se omite conserva el valor actual (no se puede limpiar con `null`); `DELETE` elimina (200) y repetir devuelve `404 not_found`. `GET /api/autos/{id}/mileage-logs` devuelve la lista ordenada por `recorded_at DESC, id DESC`; auto inexistente → `404 not_found`.
11. **REQ-011 — Invariantes al cambiar `fuel_bars`.** Al editar `fuel_bars` de un vehículo:
    - un nuevo valor menor que el máximo `fuel_level` ya registrado en sus kilometrajes devuelve `400 fuel_bars_below_recorded_level`;
    - limpiar `fuel_bars` (`NULL`) cuando existen registros con `fuel_level` devuelve `409 fuel_bars_in_use`;
    - subir `fuel_bars` se permite; los porcentajes históricos se recalculan con el `fuel_bars` vigente (no hay snapshot por registro).
    `PUT /api/autos/{id}` reemplaza el valor como el resto de campos (omitido = `NULL`); el MCP conserva el actual si se omite y limpia con `clear_fuel_bars=true`.
12. **REQ-012 — Borrado en cascada.** `DELETE /api/autos/{id}` (y `autos_delete` del MCP) elimina también los registros de kilometraje por `ON DELETE CASCADE`; la descripción y los warnings del `dry_run` de `autos_delete` incluyen los registros de kilometraje.
13. **REQ-013 — MCP de registro y CRUD completo de kilometraje.** Se agregan `auto_mileage_logs_create` (la tool de registro pedida, con `fuel_level` opcional según el vehículo), `auto_mileage_logs_list` (read/list, con filtro opcional `log_id`; devuelve `fuel_level` y `fuel_percent`), `auto_mileage_logs_update` (merge parcial, incluido `fuel_level`) y `auto_mileage_logs_delete`. Las tres de escritura tienen `dry_run=true` por defecto y exigen `P40LA_MCP_ALLOW_WRITES=true`; la tool de registro valida forma (`auto_id > 0`, `mileage > 0` entero, `recorded_at` no vacío, `fuel_level >= 1` y múltiplo de 0.5 si se envía) y el backend valida las reglas de dominio.
14. **REQ-014 — MCP de configuración del vehículo.** `autos_create` agrega `fuel_bars` opcional; `autos_update` agrega `fuel_bars` opcional y `clear_fuel_bars` opcional (si se omite `fuel_bars`, conserva el actual; ambos juntos → `invalid_request`); `autos_list` devuelve `fuel_bars` cuando está configurado. `autos_delete` actualiza su descripción por los registros de kilometraje.
15. **REQ-015 — UI de lista y acciones.** La pestaña usa `CardMenu` de 3 puntos en el encabezado para el alta y cada card (`AutoMileageLogCard`) muestra kilometraje, fecha/hora y, si aplica, barras compactas con readout y porcentaje, con `CardMenu` de `app.edit` y `app.delete`; el borrado pide confirmación con `DeleteModal` (palabra `confirmo`). Sin registros se muestra un estado vacío explicativo; si falta `fuel_bars` en un vehículo con combustible, se muestra un banner con CTA «Configurar barras» que navega a `/autos/edit/:id` y el modal bloquea Guardar explicando el prerequisito.
16. **REQ-016 — i18n y tokens.** Todas las etiquetas nuevas están en `frontend/public/i18n/es.json` y `en.json` con paridad y como strings; el formulario, el modal y la pestaña se verifican en darkmode.

### 3.2 Requerimientos Funcionales (P1 - Importantes)

1. **REQ-017 — Feedback.** Guardar y eliminar muestran toast de éxito; los errores del backend se muestran junto al campo correspondiente (`mileage_out_of_order` bajo Kilometraje, `fuel_level_out_of_range` bajo el selector) o en toast, sin cerrar el modal ni perder lo ingresado.
2. **REQ-018 — Modal bloqueante y accesible.** `MileageLogModal` no se cierra al hacer click fuera; tiene X y Cancelar visibles en todos los estados; Guardar y los controles se deshabilitan mientras envía. El selector de barras expone `role="slider"`, `aria-valuemin/max/now/valuetext`, soporte de teclado (flechas ±0.5, PageUp/Down ±1, Home/End) y botones `−`/`+` con `aria-label`.
3. **REQ-019 — Edición precargada.** Al editar, el modal precarga `mileage`, `recorded_at` y `fuel_level`; si el valor histórico supera el `fuel_bars` actual (solo posible tras una corrección de datos), la UI muestra el error de rango y exige ajustarlo antes de guardar.
4. **REQ-020 — Modo lectura en el detalle.** `AutoShowPage` muestra `fuel_bars` en la cabecera de datos del vehículo (junto a `fuel_type`) cuando está configurado.

### 3.3 Requerimientos Funcionales (P2 - Deseables)

1. **REQ-021 — Unidad configurable o captura por foto.** `N/A`: el kilometraje se registra en kilómetros enteros y las barras se cuentan manualmente desde el tablero; no se agrega OCR ni unidad configurable.

### 3.4 Requerimientos No Funcionales

- **Rendimiento**: el índice `(auto_id, recorded_at DESC, id DESC)` mantiene la consulta acotada al historial de un vehículo. Objetivo: < 50 ms en el iHost para cientos de registros.
- **Seguridad**: todas las rutas HTTP quedan detrás de `authMiddleware`; las tools de escritura respetan `dry_run` y `P40LA_MCP_ALLOW_WRITES`.
- **Integridad**: `fuel_bars` y `fuel_level` validados en backend; `CHECK` en SQLite como última barrera; precisión de media barra (0.5).
- **Almacenamiento**: una columna nullable en `autos`, una tabla mínima con un índice; impacto despreciable.
- **Disponibilidad**: sin procesos nuevos ni cambios de deploy; `GET /health` sin cambios.
- **iHost**: sin dependencias nuevas, sin ORM y sin Node en runtime.

---

## 4. Investigación y Decisiones Técnicas

### 4.1 Contexto investigado

- Precedente directo: **SPEC-175** (`auto_fuel_logs`), con migración `0070_auto_fuel_logs.up.sql`, modelo/storage/service/handlers, tools `auto_fuel_logs_{list,create,update,delete}`, `FuelLogModal.tsx`, `AutoFuelLogCard.tsx`, claves `autos.fuel.*` y su registro en `crud-coverage.json`, `impact.json`, `contracts.json` y `docs/mcp/tools/autos.md`.
- **SPEC-191** define `vehicle_type` y la matriz de capacidades (`fuelLogs`, `insurance`, `inspection`, `plate`) con `models.VehicleCapabilitiesFor` y su réplica en `frontend/src/constants/vehicleTypes.ts`; `car` y `motorcycle` tienen `fuelLogs`, y `fuel_type` (`gasoline`, `diesel`, `electric`) ya se valida en `AutoService`.
- El router (`internal/api/routes.go`) registra subrecursos de autos con `parseAutoPathID(r)` y `parsePathID(r, "log_id")`; `respondAutoRecordError` traduce errores de servicios.
- `NumberInput` es obligatorio para campos numéricos (`UI-NUMBER-INPUT`); `AutoFormPage` figura en `number-input-legacy.txt`, pero no se agregan nuevos `type="number"`. `DeleteModal` usa `useConfirmWordInput` con la palabra `confirmo` (por eso `UX-MODAL-CONFIRM` sí aplica).
- El diseño de UI y el de MCP se delegaron a dos subagentes en paralelo: `general` (sesión `ses_d5ca6a142ffeFZ71v5ZDRRUviO`) para la UI/UX y `explore` (sesión `ses_d5ca6a135ffeefKuAC37Hhz4jW`) para MCP/API/datos.

### 4.2 Opciones evaluadas

| Opción | Pros | Contras | Decisión |
|--------|------|---------|----------|
| Migración única `0079` con `ALTER TABLE autos ADD fuel_bars` + `CREATE TABLE auto_mileage_logs` | Cambio atómico, reversible, una sola versión; `fuel_level` no tiene sentido sin `fuel_bars` | La migración toca dos entidades del `crud-coverage` | ✅ Seleccionada |
| Dos migraciones `0079`/`0080` | Separación por entidad | Más superficie y orden de aplicación innecesario | ❌ Rechazada |
| `fuel_level` como porcentaje 0–100 | Simple | El usuario pidió barras (4.5 entre barra 4 y 5); el porcentaje depende de `fuel_bars` | ❌ Rechazada |
| `fuel_level` en barras (1..`fuel_bars`, medias barras) y `fuel_percent` derivado | Refleja el tablero y el pedido; UI y MCP hablan el mismo idioma | El porcentaje depende del `fuel_bars` vigente | ✅ Seleccionada |
| Snapshot de `fuel_bars` en cada registro | Porcentaje histórico inmutable | Más columnas y lógica; el usuario no lo pidió | ❌ Rechazada (se documenta el recálculo y se protegen bajadas) |
| Guardar `fuel_bars` en una tabla de configuración aparte | Separa configuración | Una columna nullable en `autos` alcanza y sigue el patrón de `fuel_type`/`vehicle_type` | ❌ Rechazada |
| Subir y analizar una foto del tablero (OCR) | Automatiza el conteo | Dependencias nuevas y fuera del alcance pedido | ❌ Rechazada |

### 4.3 Decisiones arquitectónicas (ADRs)

**ADR-001**: Validar la monotonicidad y el rango de combustible en el servicio, no solo en el frontend.
- **Contexto**: las reglas deben cumplirse también desde MCP y llamadas directas a la API.
- **Decisión**: `AutoMileageLogService` consulta los vecinos del auto por `(recorded_at, id)` y el `fuel_bars` vigente; rechaza orden inválido con `ErrMileageOutOfOrder` → `400 mileage_out_of_order` y nivel fuera de rango con `ErrMileageFuelLevelOutOfRange` → `400 fuel_level_out_of_range`. `AutoService` valida `fuel_bars` y sus invariantes con el historial.
- **Consecuencias**: dos escrituras concurrentes podrían violar el orden de forma transitoria (SQLite serializa escrituras); se acepta y se documenta, sin triggers.

**ADR-002**: Formato canónico `YYYY-MM-DDTHH:MM` para `recorded_at`.
- **Contexto**: `datetime-local` entrega ese formato y la app no define zona horaria.
- **Decisión**: aceptar y almacenar estrictamente `YYYY-MM-DDTHH:MM` (hora local); validar con `time.Parse("2006-01-02T15:04", ...)`. El orden cronológico es el orden lexicográfico.
- **Consecuencias**: sin segundos; dos registros en el mismo minuto se desempatan por `id`.

**ADR-003**: Nivel en barras con medias barras y `fuel_percent` derivado.
- **Contexto**: los indicadores muestran barras; el usuario pidió poder poner 4.5 entre la barra 4 y 5, de 1 al máximo de barras.
- **Decisión**: `fuel_level` es `REAL` múltiplo de `0.5` en `[1, fuel_bars]`; la API/MCP devuelven `fuel_percent` calculado (`round2(level/bars*100)`, `null` si no hay datos). La UI dibuja barras llenas y media barra y muestra el porcentaje derivado.
- **Consecuencias**: no hay `0`; el mínimo es 1 barra. El porcentaje no se persiste; si cambia `fuel_bars` se recalcula, y se bloquean bajadas/limpiezas que invalidarían niveles registrados.

**ADR-004**: `auto_mileage_logs` como entidad CRUD con cuatro tools y `fuel_bars` en las tools de `autos`.
- **Contexto**: el pedido menciona una tool para registrar y que el MCP soporte configurar el vehículo; `DELIV-MCP-CRUD` exige create/read-list/update/delete para toda entidad CRUD tocada.
- **Decisión**: exponer `auto_mileage_logs_create`, `auto_mileage_logs_list` (read/list), `auto_mileage_logs_update`, `auto_mileage_logs_delete`; ampliar `autos_create`/`autos_update`/`autos_list`/`autos_delete` para `fuel_bars` y su cascada.
- **Consecuencias**: cuatro tools nuevas (catálogo 131 → 135: 56 lectura / 79 escritura), contrato golden regenerado, `impact.json` y `crud-coverage.json` con `0079` declarada en `autos` y `auto_mileage_logs`.

**ADR-005**: `fuel_bars` sólo en vehículos con combustible no eléctricos.
- **Contexto**: `vehicle_type` con `fuelLogs` (`car`, `motorcycle`) y `fuel_type=electric` no tienen tanque de gasolina; el resto de tipos tampoco registra combustible.
- **Decisión**: la UI sólo muestra el campo si `vehicleCapabilities(t).fuelLogs && fuelType !== 'electric'`; el backend rechaza un `fuel_bars` no nulo con `400 capability_not_applicable`.
- **Consecuencias**: los vehículos existentes y los tipos sin combustible quedan con `fuel_bars = NULL`; la pestaña Kilometraje funciona igual para todos, con `fuel_level` sólo cuando aplica.

---

## 5. Diseño Técnico

### 5.1 Diagrama de arquitectura

```
[AutoFormPage fuel_bars] --(PUT/POST /api/autos)--> [AutoService] --> autos.fuel_bars
[AutoShowPage pestaña Kilometraje / MileageLogModal] --(api.autos.*MileageLog)--> [auto_mileage_log_handlers]
                                                                          |
                                                                          v
                                                    [AutoMileageLogService] --(orden + rango fuel_level)--> [AutoMileageLogStorage] --> auto_mileage_logs
                                                                          ^
[MCP auto_mileage_logs_* + autos_*] --(internal/mcp/api/autos.go)---------+
```

### 5.2 Componentes

#### 5.2.1 Modelos
- `internal/models/auto.go`: `Auto` agrega `FuelBars *int64` (`json:"fuel_bars,omitempty"`); `AutoRequest`/input lo agregan.
- `internal/models/auto_mileage_log.go`: `AutoMileageLog` (`ID`, `AutoID`, `Mileage`, `FuelLevel *float64`, `FuelPercent *float64`, `RecordedAt`, `CreatedAt`, `UpdatedAt`), `AutoMileageLogInput` (`Mileage int64`, `RecordedAt string`, `FuelLevel *float64`) y `AutoMileageLogUpdateInput` (punteros para merge parcial).

#### 5.2.2 Storage
- `internal/storage/auto_mileage_log.go`: `ListByAuto` (`recorded_at DESC, id DESC`), `GetByID`, `Create`, `Update`, `Delete` (con `RowsAffected`) y consultas de vecinos para la regla de orden (`GetPrevious`, `GetNext` o equivalente).
- `internal/storage/auto.go`: incluir `fuel_bars` en `SELECT`, `INSERT`, `UPDATE` y `scanAutoRecord` (con `sql.NullInt64`); consulta de máximo `fuel_level` registrado por auto para las invariantes.

#### 5.2.3 Services
- `internal/services/auto_mileage_log.go`: valida auto existente, entero positivo, formato de fecha/hora, orden no decreciente, `fuel_level` requerido/omitido según `fuel_bars` y rango/múltiplo de 0.5; calcula `fuel_percent`. Errores: `ErrMileageLogNotFound`, `ErrMileageLogInvalidValue`, `ErrMileageLogInvalidRecordedAt`, `ErrMileageLogOutOfOrder`, `ErrMileageFuelLevelRequired`, `ErrMileageFuelBarsRequired`, `ErrMileageFuelLevelOutOfRange`, `ErrMileageFuelNotApplicable`.
- `internal/services/auto.go`: valida `fuel_bars` (entero 2..20, aplicabilidad por tipo/`fuel_type`), reducción bajo el máximo registrado (`fuel_bars_below_recorded_level`) y limpieza con historial (`fuel_bars_in_use`); conserva el comportamiento actual del resto de campos.

#### 5.2.4 Handlers HTTP
- `internal/api/auto_mileage_log_handlers.go`: `ListMileageLogs`, `CreateMileageLog`, `UpdateMileageLog`, `DeleteMileageLog`; parseo con `parseAutoPathID` / `parsePathID(r, "log_id")`; mapeo de errores en `respondAutoRecordError`.
- `internal/api/auto_handlers.go` (o el handler existente de autos): `fuel_bars` en `autoRequest`/respuesta y mapeo de códigos nuevos.
- Wiring en `internal/api/handlers.go`, `internal/api/routes.go` y `cmd/server/main.go`.

#### 5.2.5 MCP
- `internal/mcp/tools/autos/mileage.go`: registra las cuatro tools con `mcp.AddTool`, valida forma, respeta `dry_run`/`P40LA_MCP_ALLOW_WRITES` con `writeMode`.
- `internal/mcp/tools/autos/create.go`, `update.go`, `list.go`, `delete.go`: `fuel_bars`, `clear_fuel_bars`, salida con `fuel_bars` y textos de borrado.
- `internal/mcp/api/autos.go`: `AutosAPI` suma `ListMileageLogs`, `CreateMileageLog`, `UpdateMileageLog`, `DeleteMileageLog`; structs `AutoMileageLog`, `AutoMileageLogRequest`; `Auto`/`AutoRequest` con `FuelBars *int64`.
- `internal/mcp/tools/autos/results.go`: `WriteOutput` agrega `MileageLog`; hints para los códigos nuevos.

#### 5.2.6 Frontend
- **`AutoFormPage.tsx`**: campo `fuel_bars` (sólo `vehicleCapabilities(vehicleType).fuelLogs && fuelType !== 'electric'`), `NumberInput`, opcional, rango 2..20, help text de conteo de líneas, validación inline; se limpia a `null` al cambiar a tipo sin combustible o a `electric`.
- **`AutoShowPage.tsx`**: nuevo `TabKey` `kilometraje` (al final de las pestañas, ícono `toll`, contador), estado `mileageLogs`, carga en el `Promise.all`, muestra `fuel_bars` en la cabecera cuando existe, banner de prerequisito cuando falta, menú de alta, lista de `AutoMileageLogCard` y `DeleteModal`.
- **`frontend/src/components/auto/MileageLogModal.tsx`**: modal `z-[60]` de dos campos base (`NumberInput` para `mileage`; `input type="datetime-local"` estilizado para `recorded_at`) + `FuelBarSelector` cuando aplica; errores inline; bloque informativo y Guardar deshabilitado si falta `fuel_bars`; CTA «Configurar barras» navega a `/autos/edit/:id`; Cancelar/X siempre visibles.
- **`frontend/src/components/auto/FuelBarSelector.tsx`**: control accesible de barras (slider `role="slider"` con segmentos clicables + botones `−`/`+` de 44 px + teclado) y componente presentacional `FuelBarGauge` para la card; helpers puros (`formatBarValue` → `4½`, `fuelPercent`, clamp a `[1, bars]`, paso 0.5) testeables.
- **`frontend/src/components/auto/AutoMileageLogCard.tsx`**: card de lectura con kilometraje (`km`), fecha/hora y, si aplica, `FuelBarGauge` compacto + `4½ / 8 barras · 56 %`, y `CardMenu` con `app.edit`/`app.delete`.
- **`frontend/src/api/index.ts` y `types/index.ts`**: `fuel_bars` en `Auto`, tipos `AutoMileageLog`/`AutoMileageLogInput` (`fuel_level`, `fuel_percent`), métodos `listMileageLogs`, `createMileageLog`, `updateMileageLog`, `deleteMileageLog`; exponer el código de error del backend para el mapeo inline.
- **i18n**: claves nuevas en `es.json` y `en.json` (sección 5.6).

### 5.3 Modelo de datos

```
Entidad: autos (columna nueva, migración 0079)
- fuel_bars: INTEGER NULL CHECK (fuel_bars IS NULL OR (fuel_bars >= 2 AND fuel_bars <= 20))
  (NULL = no configurado; sólo aplica a car/motorcycle con fuel_type != electric)

Entidad: auto_mileage_logs (migración 0079)
- id: INTEGER PK AUTOINCREMENT
- auto_id: INTEGER NOT NULL — FK autos(id) ON DELETE CASCADE
- mileage: INTEGER NOT NULL CHECK (mileage > 0) — entero positivo en kilómetros
- recorded_at: TEXT NOT NULL — fecha y hora local YYYY-MM-DDTHH:MM
- fuel_level: REAL NULL CHECK (fuel_level IS NULL OR fuel_level >= 1.0)
  — nivel en barras, múltiplo de 0.5, 1..autos.fuel_bars (tope dinámico validado en servicio)
- created_at: DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
- updated_at: DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
- Relaciones: autos (1:N)
- Índice: idx_auto_mileage_logs_auto_recorded (auto_id, recorded_at DESC, id DESC)
- fuel_percent: derivado en lectura, no persistido
```

DDL de referencia (`0079_auto_mileage_logs.up.sql`):

```sql
ALTER TABLE autos ADD COLUMN fuel_bars INTEGER
    CHECK (fuel_bars IS NULL OR (fuel_bars >= 2 AND fuel_bars <= 20));

CREATE TABLE IF NOT EXISTS auto_mileage_logs (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    auto_id INTEGER NOT NULL,
    mileage INTEGER NOT NULL CHECK (mileage > 0),
    recorded_at TEXT NOT NULL,
    fuel_level REAL CHECK (fuel_level IS NULL OR fuel_level >= 1.0),
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (auto_id) REFERENCES autos(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_auto_mileage_logs_auto_recorded
    ON auto_mileage_logs(auto_id, recorded_at DESC, id DESC);
```

`0079_auto_mileage_logs.down.sql`:

```sql
DROP INDEX IF EXISTS idx_auto_mileage_logs_auto_recorded;
DROP TABLE IF EXISTS auto_mileage_logs;
ALTER TABLE autos DROP COLUMN fuel_bars;
```

### 5.4 APIs / Contratos

#### Autos: `POST /api/autos`, `PUT /api/autos/{id}`, `GET /api/autos`, `GET /api/autos/{id}`

- `fuel_bars` (opcional, entero 2..20 o `null`). `POST`: omitido/null → `NULL`. `PUT`: reemplazo completo como el resto de campos (omitido/null limpia; reenviar el valor para conservarlo).
- Errores: `400 fuel_bars_invalid` (rango), `400 capability_not_applicable` (tipo sin `fuelLogs` o `fuel_type=electric` con valor no nulo), `400 fuel_bars_below_recorded_level`, `409 fuel_bars_in_use`.

#### Endpoint: `GET /api/autos/{id}/mileage-logs`

**Response 200**:
```json
[
  {
    "id": 1,
    "auto_id": 1,
    "mileage": 15200,
    "recorded_at": "2026-12-20T09:30",
    "fuel_level": 4.5,
    "fuel_percent": 56.25,
    "created_at": "2026-12-20T09:31:00Z",
    "updated_at": "2026-12-20T09:31:00Z"
  }
]
```
(`fuel_bars` del vehículo de ejemplo: 8; `fuel_percent = round(4.5 / 8 * 100, 2)`).

#### Endpoint: `POST /api/autos/{id}/mileage-logs`

**Request**:
```json
{ "mileage": 15200, "recorded_at": "2026-12-20T09:30", "fuel_level": 4.5 }
```
Si el vehículo no tiene `fuel_bars`, `fuel_level` se omite o es `null`.

**Response 201**: el registro creado (misma forma que la lista).  
**Response 400**:
```json
{ "error": "invalid_request", "message": "el kilometraje debe ser un entero mayor que cero" }
```
```json
{ "error": "mileage_out_of_order", "message": "el kilometraje no puede ser inferior a un registro anterior" }
```
```json
{ "error": "fuel_level_required", "message": "el nivel de combustible es obligatorio" }
```
```json
{ "error": "fuel_bars_required", "message": "configurá las barras de combustible del vehículo" }
```
```json
{ "error": "fuel_level_out_of_range", "message": "el nivel de combustible debe estar entre 1 y 8 barras" }
```
**Response 404**: `{ "error": "not_found", "message": "..." }` si el auto no existe.

#### Endpoint: `PUT /api/autos/{id}/mileage-logs/{log_id}`

**Request** (merge parcial; al menos uno de `mileage`, `recorded_at`, `fuel_level`; si `fuel_level` se omite se conserva el actual y no se puede limpiar):
```json
{ "mileage": 15400, "fuel_level": 5 }
```
**Response 200**: registro actualizado con `fuel_percent` recalculado. **Response 404** si auto o registro no existen. **Response 400** por valor, fecha, orden, rango o aplicabilidad inválidos.

#### Endpoint: `DELETE /api/autos/{id}/mileage-logs/{log_id}`

**Response 200**: `{ "message": "Registro de kilometraje eliminado" }`. **Response 404** si no existe (incluso al repetir).

#### Tabla de códigos de error

| Situación | HTTP | Código |
|---|---|---|
| `mileage` no entero positivo; `recorded_at` inválido; `fuel_level` no finito o no múltiplo de 0.5; JSON malformado | 400 | `invalid_request` |
| Orden de kilometraje inválido (anterior o posterior) | 400 | `mileage_out_of_order` |
| `fuel_bars` fuera de 2..20 | 400 | `fuel_bars_invalid` |
| `fuel_bars` o `fuel_level` en tipo sin `fuelLogs` o `fuel_type=electric` | 400 | `capability_not_applicable` |
| Alta de kilometraje sin `fuel_level` con `fuel_bars` configurado | 400 | `fuel_level_required` |
| Enviar `fuel_level` con `fuel_bars` NULL | 400 | `fuel_bars_required` |
| `fuel_level` fuera de 1..`fuel_bars` | 400 | `fuel_level_out_of_range` |
| Bajar `fuel_bars` por debajo del máximo `fuel_level` registrado | 400 | `fuel_bars_below_recorded_level` |
| Limpiar `fuel_bars` existiendo `fuel_level` registrados | 409 | `fuel_bars_in_use` |
| Auto o registro inexistente | 404 | `not_found` |

### 5.5 MCP y contrato

#### Tools nuevas (4)

| Tool | Tipo | Entrada | Salida / notas |
|---|---|---|---|
| `auto_mileage_logs_list` | Lectura (`readOnlyHint: true`) | `auto_id` (int, oblig.), `log_id` (int?, filtro de uno) | `{auto_id, count, items: []AutoMileageLog}` con `fuel_level` y `fuel_percent`; cubre `read` y `list` |
| `auto_mileage_logs_create` | Escritura | `auto_id`, `mileage` (entero > 0), `recorded_at` (string), `fuel_level` (number, 1..`fuel_bars` en medios; obligatorio si el vehículo tiene `fuel_bars`), `dry_run?` (default true) | Es la tool de «registrar kilometraje». Valida forma en MCP (`auto_id > 0`, `mileage > 0`, `recorded_at` no vacío, `fuel_level >= 1` y múltiplo de 0.5); el backend valida orden, rango y aplicabilidad |
| `auto_mileage_logs_update` | Escritura | `auto_id`, `log_id`, `mileage?`, `recorded_at?`, `fuel_level?`, `dry_run?` | Merge parcial; el omitido conserva; al menos uno; el backend revalida orden y rango |
| `auto_mileage_logs_delete` | Escritura | `auto_id`, `log_id`, `dry_run?` | Borrado simple; repetir devuelve `not_found` |

Las tres de escritura usan `writeMode(dryRun)` (`dry_run=true` por defecto, `P40LA_MCP_ALLOW_WRITES` para escribir) y propagan los códigos del backend con hints en `results.go`.

#### Cambios en tools existentes

- `autos_create`: input suma `fuel_bars` (`integer | null`, opcional); valida 2..20 y aplicabilidad; `dry_run` lo incluye en `planned`.
- `autos_update`: input suma `fuel_bars` (`integer | null`, opcional) y `clear_fuel_bars` (boolean, opcional); si ambos se informan → `invalid_request`; si se omiten, conserva el valor actual (la tool consulta el auto); con `clear_fuel_bars=true` envía `fuel_bars: null`.
- `autos_list`: la salida agrega `fuel_bars` cuando está configurado; se actualiza la descripción.
- `autos_delete`: descripción y warnings del `dry_run` incluyen los registros de kilometraje; la cascada FK los elimina.
- El resto de tools no cambia funcionalmente ni de contrato.

#### Documentación e inventarios MCP

- `docs/mcp/tools/autos.md`: portada, contador interno (38 → **42 tools**: 28 escritura / 14 lectura), sección de kilometraje y nivel de combustible, `fuel_bars` en `autos_create/update/list`, `clear_fuel_bars`, cascada en `autos_delete`, ejemplos sintéticos (`auto_id: 1`, `mileage: 15200`, `fuel_bars: 8`, `fuel_level: 4.5`, `fuel_percent: 56.25`).
- `docs/mcp/README.md`, `docs/mcp/tools/README.md` y `docs/mcp/tools/impact.md`: contadores **131 → 135 tools** (56 lectura / 79 escritura), tablas y narrativa de SPEC-192.
- `docs/mcp/tools/contracts.json`: regenerar con `go test ./internal/mcp/tools/all -run TestToolContracts -update-contracts`; el diff debe contener las 4 tools nuevas, `fuel_bars` en `autos_create`/`autos_update`, `clear_fuel_bars` en `autos_update`, y las descripciones actualizadas de `autos_list`/`autos_delete`.
- `docs/mcp/tools/crud-coverage.json`: alta de `auto_mileage_logs` (`kind: "crud"`, `specs: ["SPEC-192"]`, `migrations` con `0079` up/down, operaciones create/read/list/update/delete) y ampliación de `autos` (`specs` suma `"SPEC-192"`, `migrations` suma `0079_auto_mileage_logs.up.sql` y `.down.sql`); sus operaciones no cambian.
- Redacción de `docs/mcp/` delegada a un subagente (`DELIV-MCP-DOCS-SUBAGENT`).

### 5.6 i18n y UI (resumen de claves)

Todas las claves se agregan a `frontend/public/i18n/es.json` y `en.json` con paridad y como strings planos. Reutiliza `app.edit`, `app.delete`, `app.add`, `app.cancel`, `app.save`, `app.saving`, `errors.generic`, `autos.optional`.

| Clave | ES | EN |
|---|---|---|
| `autos.fuel_bars` | Barras de combustible | Fuel bars |
| `autos.fuel_bars_placeholder` | Ej: 8 | e.g. 8 |
| `autos.fuel_bars_hint` | Contá las barras o líneas del indicador en el tablero (por ejemplo, 4, 6 u 8). Se usan para registrar el nivel de combustible en cada kilometraje. | Count the bars or lines on the dashboard fuel gauge (for example, 4, 6, or 8). They are used to record the fuel level at each mileage entry. |
| `autos.fuel_bars_invalid` | Ingresá un número entero entre 2 y 20 | Enter a whole number between 2 and 20 |
| `autos.tabs.mileage` | Kilometraje | Mileage |
| `autos.mileage.add` | Registrar kilometraje | Record mileage |
| `autos.mileage.edit` | Editar registro de kilometraje | Edit mileage entry |
| `autos.mileage.empty` | Aún no hay registros de kilometraje | No mileage entries yet |
| `autos.mileage.empty_hint` | Registrá el odómetro para seguir su evolución. | Record the odometer to track its progression. |
| `autos.mileage.mileage` | Kilometraje (km) | Mileage (km) |
| `autos.mileage.mileage_placeholder` | Ej: 15200 | e.g. 15200 |
| `autos.mileage.recorded_at` | Fecha y hora | Date and time |
| `autos.mileage.fuel_level` | Nivel de combustible | Fuel level |
| `autos.mileage.fuel_level_hint` | Tocá una barra para el nivel entero; usá − / + para media barra. | Tap a bar for a whole level; use − / + for a half bar. |
| `autos.mileage.fuel_value_text` | {value} de {bars} barras ({percent} %) | {value} of {bars} bars ({percent}%) |
| `autos.mileage.fuel_unit_bars` | barras | bars |
| `autos.mileage.fuel_decrease` | Bajar media barra | Decrease half a bar |
| `autos.mileage.fuel_increase` | Subir media barra | Increase half a bar |
| `autos.mileage.fuel_missing_title` | Faltan las barras de combustible | Fuel bars not configured |
| `autos.mileage.fuel_missing_hint` | Configurá cuántas barras tiene el indicador del vehículo para registrar el nivel. | Set how many bars the vehicle gauge has to record the level. |
| `autos.mileage.fuel_missing_action` | Configurar barras | Set fuel bars |
| `autos.mileage.saved` | Kilometraje registrado | Mileage recorded |
| `autos.mileage.updated` | Registro actualizado | Entry updated |
| `autos.mileage.deleted` | Registro eliminado | Entry deleted |
| `autos.mileage.delete_title` | Eliminar registro de kilometraje | Delete mileage entry |
| `autos.mileage.delete_subtitle` | ¿Eliminar el registro de {mileage} km del {date}? | Delete the {mileage} km entry from {date}? |
| `autos.mileage.errors.mileage_required` | Ingresá un kilometraje entero mayor que cero | Enter a whole mileage greater than zero |
| `autos.mileage.errors.recorded_at_required` | Seleccioná la fecha y hora | Select the date and time |
| `autos.mileage.errors.recorded_at_invalid` | La fecha y hora no son válidas | The date and time is invalid |
| `autos.mileage.errors.fuel_required` | Indicá el nivel de combustible | Select the fuel level |
| `autos.mileage.errors.fuel_out_of_range` | El nivel debe estar entre 1 y {bars} barras, en medios | The level must be between 1 and {bars} bars, in halves |
| `autos.mileage.errors.mileage_out_of_order` | El kilometraje no puede ser inferior al de un registro anterior ni superior al de uno posterior | Mileage cannot be lower than an earlier entry or higher than a later one |
| `autos.mileage.errors.fuel_level_out_of_range` | El nivel de combustible está fuera del rango configurado (1 a {bars} barras) | The fuel level is outside the configured range (1 to {bars} bars) |
| `autos.mileage.errors.invalid` | Los datos del registro no son válidos | The entry data is invalid |
| `autos.mileage.errors.not_found` | El vehículo o el registro ya no existe | The vehicle or entry no longer exists |

### 5.7 Dependencias

- **Internas**: `internal/models`, `internal/storage`, `internal/services`, `internal/api`, `internal/mcp/api`, `internal/mcp/tools/autos`, `cmd/server/main.go`, `frontend/src/pages/AutoFormPage.tsx`, `frontend/src/pages/AutoShowPage.tsx`, `frontend/src/components/auto/{FuelBarSelector,MileageLogModal,AutoMileageLogCard}.tsx`, `frontend/src/api`, `frontend/src/types`, `frontend/public/i18n/*`.
- **Externas**: ninguna nueva. Se reutilizan `database/sql`, `net/http`, `mcp-go-sdk` y los componentes React existentes.

---

## 6. Impacto en tools MCP

> Obligatorio (`DELIV-MCP-IMPACT`). Análisis con `./scripts/check-mcp-impact.sh --check-map` y `--files` sobre los archivos previstos, y validación delegada a subagentes (`DELIV-MCP-IMPACT-SUBAGENT`; diseño UI y MCP en paralelo).

### 6.1 Veredicto

**Sí hay impacto MCP.** Se agregan cuatro tools de `auto_mileage_logs` (una de lectura y tres de escritura) y cambian funcionalmente `autos_create` (campo `fuel_bars`), `autos_update` (`fuel_bars`/`clear_fuel_bars`), `autos_list` (salida con `fuel_bars`) y `autos_delete` (descripción/warnings por la cascada del historial). La migración `0079` altera `autos` y crea `auto_mileage_logs`, por lo que ambas entidades se declaran en `crud-coverage.json`. Además, el cambio toca `internal/models/`, `internal/api/routes.go`, `internal/api/handlers.go`, `internal/mcp/api/` y `migrations/`, rutas declaradas en `shared.affects_all`, por lo que el analizador marca **todas las tools** del manifiesto (135 tras agregar las cuatro nuevas); funcionalmente el resto no cambia.

### 6.2 Tools con impacto funcional

| Tool | ¿Afectada? | Motivo / ruta de dependencia | Contrato |
|---|---|---|---|
| `auto_mileage_logs_create` | **Sí — nueva** | `internal/mcp/tools/autos/mileage.go` → `POST /api/autos/{id}/mileage-logs` → `AutoMileageLogService.Create` → `AutoMileageLogStorage.Create` → `auto_mileage_logs` | **Nueva**: `auto_id`, `mileage`, `recorded_at`, `fuel_level?` (1..`fuel_bars`, en medios), `dry_run=true`; errores `fuel_level_required`, `fuel_bars_required`, `fuel_level_out_of_range`, `mileage_out_of_order` |
| `auto_mileage_logs_list` | **Sí — nueva** | `GET /api/autos/{id}/mileage-logs` → `AutoMileageLogService.List` → `AutoMileageLogStorage.ListByAuto` | **Nueva**: `auto_id`, `log_id` opcional; devuelve `fuel_level` y `fuel_percent`; solo lectura |
| `auto_mileage_logs_update` | **Sí — nueva** | `PUT /api/autos/{id}/mileage-logs/{log_id}` → `AutoMileageLogService.Update` | **Nueva**: `auto_id`, `log_id`, `mileage?`/`recorded_at?`/`fuel_level?`, `dry_run=true`; merge parcial |
| `auto_mileage_logs_delete` | **Sí — nueva** | `DELETE /api/autos/{id}/mileage-logs/{log_id}` → `AutoMileageLogService.Delete` | **Nueva**: `auto_id`, `log_id`, `dry_run=true`; repetir devuelve `not_found` |
| `autos_create` | **Sí — cambia** | `internal/mcp/tools/autos/create.go` → `POST /api/autos` → `AutoService.Create` → `autos.fuel_bars` | **Cambia**: input opcional `fuel_bars` (entero 2..20 nullable); descripción y validaciones |
| `autos_update` | **Sí — cambia** | `internal/mcp/tools/autos/update.go` → `GET/PUT /api/autos/{id}` → `AutoService.Update` | **Cambia**: input opcional `fuel_bars` y `clear_fuel_bars`; omitido conserva; invariantes `fuel_bars_below_recorded_level` / `fuel_bars_in_use` |
| `autos_list` | **Sí — cambia la salida** | `internal/mcp/tools/autos/list.go` → `GET /api/autos` → `AutoStorage.List` | **Cambia**: la salida agrega `fuel_bars` cuando está configurado; descripción actualizada |
| `autos_delete` | **Sí — comportamiento y contrato** | `DELETE /api/autos/{id}` → `AutoService.Delete` → cascada FK de `auto_mileage_logs`; `internal/mcp/tools/autos/delete.go` (warnings) y `tools.go` (descripción) | **Cambia**: la descripción y los warnings incluyen los registros de kilometraje |
| `autos_finance_summary`, `autos_inspection_alerts`, `autos_maintenance_register`, `autos_inspection_register`, `autos_insurance_register`, `auto_fuel_logs_*`, `auto_inspections_*`, `auto_maintenances_*`, `auto_rentals_*`, `auto_claims_*`, `auto_claim_event*` | No funcional | Comparten `internal/mcp/api/autos.go` (la interfaz `AutosAPI` suma métodos de kilometraje) y/o `internal/models/` y `migrations/` por `shared.affects_all`; su contrato y comportamiento no cambian | Sin cambios |
| Resto del catálogo | No | Solo aparece por `shared.affects_all` (`internal/models/`, `internal/api/routes.go`, `internal/api/handlers.go`, `internal/mcp/api/`, `migrations/`) | Sin cambios |

### 6.3 Tools nombradas por el gate (todas las del manifiesto)

`alerts_list`, `auto_claim_event_attachment_add`, `auto_claim_event_attachment_delete`, `auto_claim_event_attachment_list`, `auto_claim_events_create`, `auto_claim_events_delete`, `auto_claim_events_get`, `auto_claim_events_list`, `auto_claim_events_update`, `auto_claims_create`, `auto_claims_delete`, `auto_claims_get`, `auto_claims_list`, `auto_claims_update`, `auto_fuel_logs_create`, `auto_fuel_logs_delete`, `auto_fuel_logs_list`, `auto_fuel_logs_update`, `auto_inspections_delete`, `auto_inspections_ignore`, `auto_inspections_list`, `auto_inspections_update`, `auto_maintenances_delete`, `auto_maintenances_get`, `auto_maintenances_list`, `auto_maintenances_update`, `auto_mileage_logs_create`, `auto_mileage_logs_delete`, `auto_mileage_logs_list`, `auto_mileage_logs_update`, `auto_rentals_create`, `auto_rentals_delete`, `auto_rentals_list`, `auto_rentals_update`, `automation_accounts_list`, `automation_runs_list`, `autos_create`, `autos_delete`, `autos_finance_summary`, `autos_inspection_alerts`, `autos_inspection_register`, `autos_insurance_register`, `autos_list`, `autos_maintenance_register`, `autos_update`, `bank_accounts_create`, `bank_accounts_search`, `bank_accounts_update`, `banks_create`, `bills_by_month`, `bills_generate`, `bills_list`, `bills_pay`, `bills_projection`, `bills_summary`, `budget_accounts_list`, `budget_categories_list`, `budget_month_view`, `budget_transactions_create`, `budget_transactions_delete`, `budget_transactions_get`, `budget_transactions_list`, `budget_transactions_update`, `credit_card_statements_get`, `credit_card_statements_list`, `credit_cards_create`, `credit_cards_search`, `credit_cards_update`, `debt_bills_list`, `debt_bills_pay`, `debt_bills_payment_date_update`, `debt_bills_payment_reference_update`, `entities_search`, `home_device_create`, `home_device_delete`, `home_device_get`, `home_device_list`, `home_device_status`, `home_device_type_create`, `home_device_type_list`, `home_device_update`, `home_maintenance_create`, `home_maintenance_get`, `home_maintenance_item_delete`, `home_maintenance_item_move`, `home_maintenance_item_update`, `home_maintenance_labor_register`, `home_maintenance_list`, `home_maintenance_supplies_register`, `home_maintenance_update`, `home_work_request_attachment_add`, `home_work_request_attachment_delete`, `home_work_request_attachment_list`, `home_work_request_attachment_upload_link`, `home_work_request_convert`, `home_work_request_create`, `home_work_request_get`, `home_work_request_list`, `home_work_request_status`, `home_work_request_update`, `homes_create`, `homes_delete`, `homes_get`, `homes_update`, `institutions_create`, `institutions_delete`, `institutions_update`, `pension_catalogs_list`, `pension_finance_summary`, `pension_month_summary`, `pension_records_create`, `pension_records_delete`, `pension_records_get`, `pension_records_list`, `pension_records_pay`, `pension_records_update`, `rental_home_status`, `rental_lease_get`, `rental_leases_list`, `rental_portfolio_summary`, `residential_expenses_create`, `residential_expenses_delete`, `residential_expenses_get`, `residential_expenses_list`, `residential_expenses_update`, `residentials_create`, `residentials_delete`, `residentials_get`, `residentials_list`, `residentials_update`, `services_create`, `services_delete`, `services_get`, `services_update`, `settings_status`

### 6.4 Cobertura CRUD

`DELIV-MCP-CRUD`: la migración `0079_auto_mileage_logs` altera `autos` y crea `auto_mileage_logs`; ambas entidades se declaran en `docs/mcp/tools/crud-coverage.json` con la migración `0079` (`.up` y `.down`).

| Entidad | Create | Read / List | Update | Delete |
|---|---|---|---|---|
| `auto_mileage_logs` | `auto_mileage_logs_create` | `auto_mileage_logs_list` | `auto_mileage_logs_update` | `auto_mileage_logs_delete` |
| `autos` | `autos_create` | `autos_list` | `autos_update` | `autos_delete` |

Migraciones declaradas: `auto_mileage_logs` → `0079_auto_mileage_logs.up.sql`, `0079_auto_mileage_logs.down.sql`; `autos` → suma `0079_auto_mileage_logs.up.sql` y `.down.sql` a las ya declaradas (y suma `"SPEC-192"` a `specs`). Las operaciones de `autos` no cambian.

### 6.5 Manifiesto, contrato y documentación

- **Manifest** (`docs/mcp/tools/impact.json`): agregar las cuatro tools de `auto_mileage_logs` con `docs: ["docs/mcp/tools/autos.md"]`, `entrypoints: ["internal/mcp/tools/autos/mileage.go"]`, `dependencies` (`mileage.go`, `tools.go`, `results.go`, `internal/mcp/api/autos.go`, `internal/api/auto_mileage_log_handlers.go`, `internal/services/auto_mileage_log.go`, `internal/services/auto.go`, `internal/storage/auto_mileage_log.go`, `internal/storage/auto.go`, `internal/models/auto_mileage_log.go`, `internal/models/auto.go`, `migrations/0079_auto_mileage_logs.up.sql`, `migrations/0079_auto_mileage_logs.down.sql`), `endpoints` (`GET`/`POST /api/autos/{id}/mileage-logs`, `PUT`/`DELETE /api/autos/{id}/mileage-logs/{log_id}`) y `tests` (`mileage_test.go`, `tools_test.go`, `protocol_test.go`, `contract_test.go`, `mcp_backend_contract_test.go`, `auto_mileage_log_handlers_test.go`, `auto_mileage_log_test.go`, `storage/auto_mileage_log_test.go`, `db/migrate_079_test.go`). Ampliar `autos_create`, `autos_update`, `autos_list` y `autos_delete` con `internal/models/auto.go` y las migraciones `0079` (y `internal/services/auto_test.go`/`auto_handlers_test.go` si aplica).
- **Contrato** (`docs/mcp/tools/contracts.json`): regenerar con `go test ./internal/mcp/tools/all -run TestToolContracts -update-contracts`; el diff debe contener las 4 tools nuevas, `fuel_bars` en `autos_create`/`autos_update`, `clear_fuel_bars` en `autos_update`, la descripción actualizada de `autos_list`/`autos_delete`. El catálogo pasa de 131 a **135 tools** (56 de lectura y 79 de escritura). Ampliar `contractAPI` y el fake de `AutosAPI` en `internal/mcp/tools/all/contract_test.go` y `internal/mcp/tools/autos/tools_test.go`.
- **Documentación** (`DELIV-MCP-DOCS-SUBAGENT`): actualizar `docs/mcp/tools/autos.md` (kilometraje, `fuel_level`/`fuel_percent`, `fuel_bars`/`clear_fuel_bars`, regla de orden, errores, cascada, referencias y contador interno 42 = 28+14), `docs/mcp/README.md`, `docs/mcp/tools/README.md` (contadores 135/56/79 y tablas) y `docs/mcp/tools/impact.md` (narrativa y contadores). La redacción se delega a un subagente en la implementación.
- **`crud-coverage.json`**: alta de `auto_mileage_logs` y ampliación de `autos` según 6.4.
- **Wiring y tests**: `cmd/server/main.go` construye storage/service/handlers y los inyecta; `internal/api/mcp_backend_contract_test.go` cubre el camino real API key → router → handler → service → storage → JSON con `fuel_bars`, `fuel_level`, `fuel_percent`, `mileage_out_of_order`, `fuel_level_required`, `fuel_level_out_of_range` y `source=mcp`; `go test ./internal/mcp/...` y `go test ./internal/api -run TestMCPBackendContract` verdes.

**Validación subagente**: `explore` (MCP/API/datos) — sesión `ses_d5ca6a135ffeefKuAC37Hhz4jW`; `general` (UI/UX) — sesión `ses_d5ca6a142ffeFZ71v5ZDRRUviO` — veredicto: sí hay impacto MCP; se agregan cuatro tools (`auto_mileage_logs_list`, `auto_mileage_logs_create`, `auto_mileage_logs_update`, `auto_mileage_logs_delete`; `read` se cubre con `auto_mileage_logs_list` con `log_id` opcional), cambian `autos_create` (`fuel_bars`), `autos_update` (`fuel_bars`/`clear_fuel_bars`), `autos_list` (salida con `fuel_bars`) y `autos_delete` (descripción/warnings por cascada), y el resto del catálogo solo queda marcado por `shared.affects_all` sin cambio de contrato; la migración `0079` declara `auto_mileage_logs` y amplía `autos` en `crud-coverage.json`; el diseño UI validó el selector de barras con medias barras, el banner de `fuel_bars` faltante y la corrección de `UX-MODAL-CONFIRM` (palabra `confirmo`).
**Manifest**: `docs/mcp/tools/impact.json`
**Contrato**: `docs/mcp/tools/contracts.json`

---

## 7. Criterios de Aceptación

### 7.1 Funcionales

- [ ] CA-001: Dado un auto existente, cuando se abre su detalle, entonces se muestra la pestaña «Kilometraje» con la lista de registros o un estado vacío explicativo.
- [ ] CA-002: Dado el modal de alta de kilometraje, cuando se abre para un vehículo con `fuel_bars`, entonces tiene solo los campos «Kilometraje», «Fecha y hora» y el selector de barras «Nivel de combustible»; no hay monto, moneda, institución ni notas.
- [ ] CA-003: Dado `mileage = 15200` y `recorded_at = "2026-12-20T09:30"` con `fuel_bars = 8` y `fuel_level = 4.5`, cuando se guarda, entonces se crea el registro y la lista lo muestra con `fuel_level: 4.5` y `fuel_percent: 56.25`.
- [ ] CA-004: Dado un valor `0`, negativo, decimal o vacío para `mileage`, cuando se intenta guardar, entonces la validación bloquea y muestra el error junto al campo; el backend responde `400 invalid_request`.
- [ ] CA-005: Dado un registro previo con `mileage = 15200` en `2026-12-20T09:30`, cuando se intenta crear o editar otro registro con `mileage = 15100` y fecha/hora posterior, entonces el backend responde `400 mileage_out_of_order` y no se guarda nada.
- [ ] CA-006: Dado un registro previo con `mileage = 15200`, cuando se crea uno nuevo con `mileage = 15200` (igual) o mayor, entonces se acepta.
- [ ] CA-007: Dado un registro intermedio (`2026-12-21T10:00`, valor 16000) y uno posterior (`2026-12-22T10:00`, valor 17000), cuando se intenta crear uno con `recorded_at = 2026-12-21T12:00` y valor 18000, entonces se rechaza por superar al registro posterior (`mileage_out_of_order`).
- [ ] CA-008: Dado un registro existente, cuando se edita su `mileage`, `recorded_at` o `fuel_level` respetando el orden y el rango, entonces se actualiza; si rompe el orden devuelve `mileage_out_of_order` y si rompe el rango devuelve `fuel_level_out_of_range`.
- [ ] CA-009: Dado un registro existente, cuando se elimina confirmando con la palabra `confirmo`, entonces desaparece de la lista; repetir el `DELETE` devuelve `404 not_found`.
- [ ] CA-010: Dado un auto inexistente, cuando se llama a cualquier endpoint de kilometraje, entonces devuelve `404 not_found`.
- [ ] CA-011: Dado un auto con registros de kilometraje, cuando se elimina el auto, entonces sus registros de kilometraje desaparecen por cascada.
- [ ] CA-012: Dado el MCP con `auto_mileage_logs_create` y `dry_run=true`, entonces devuelve `planned` sin escribir; con `dry_run=false` y `P40LA_MCP_ALLOW_WRITES=true` crea el registro; sin la variable devuelve el error de escritura deshabilitada.
- [ ] CA-013: Dado `auto_mileage_logs_list`, cuando se llama con `auto_id`, entonces devuelve los registros ordenados de más reciente a más antiguo con `fuel_level` y `fuel_percent`; con `log_id` devuelve solo ese.
- [ ] CA-014: Dado `auto_mileage_logs_update` y `auto_mileage_logs_delete`, entonces respetan merge parcial, `dry_run`, `mileage_out_of_order`, `fuel_level_out_of_range` y `not_found` igual que la API.
- [ ] CA-015: Dado un vehículo `car`/`motorcycle` con `fuel_type` gasolina o diésel, cuando se edita en `AutoFormPage`, entonces se muestra el campo «Barras de combustible» (NumberInput, opcional, entero 2..20); con `bicycle`, `e_scooter`, `other` o `fuel_type = electric` el campo no se muestra y se envía `fuel_bars: null`.
- [ ] CA-016: Dado un `fuel_bars` fuera de 2..20 o no entero en la API, entonces devuelve `400 fuel_bars_invalid`; en tipo sin `fuelLogs` o eléctrico devuelve `400 capability_not_applicable`.
- [ ] CA-017: Dado un vehículo con `fuel_bars = 8` y un alta de kilometraje sin `fuel_level`, entonces el backend devuelve `400 fuel_level_required` y la UI bloquea Guardar con error junto al selector.
- [ ] CA-018: Dado un vehículo sin `fuel_bars`, cuando se envía `fuel_level` en un alta de kilometraje, entonces el backend devuelve `400 fuel_bars_required`; en un vehículo eléctrico o sin `fuelLogs` devuelve `400 capability_not_applicable`.
- [ ] CA-019: Dado `fuel_bars = 8`, cuando se envía `fuel_level = 0.5`, `0`, `8.5` o `9`, entonces el backend devuelve `400 fuel_level_out_of_range`; `4.5` (múltiplo de 0.5 dentro de 1..8) se acepta.
- [ ] CA-020: Dado `fuel_level = 4.25` (no múltiplo de 0.5) o no finito, entonces el backend devuelve `400 invalid_request`.
- [ ] CA-021: Dado un vehículo con `fuel_bars = 8` y un registro con `fuel_level = 4.5`, cuando se edita el vehículo a `fuel_bars = 4`, entonces el backend devuelve `400 fuel_bars_below_recorded_level`; a `fuel_bars = 6` se permite y el registro recalculado devuelve `fuel_percent: 75`.
- [ ] CA-022: Dado un vehículo con registros con `fuel_level`, cuando se intenta limpiar `fuel_bars` (`null` en HTTP o `clear_fuel_bars=true` en MCP), entonces el backend devuelve `409 fuel_bars_in_use`.
- [ ] CA-023: Dado `autos_create`, `autos_update`, `autos_list` y `autos_delete` del MCP, entonces `fuel_bars` se configura, se conserva si se omite en `autos_update`, se limpia con `clear_fuel_bars=true`, se devuelve en `autos_list` y la descripción/warnings de `autos_delete` mencionan los registros de kilometraje.
- [ ] CA-024: Dado un vehículo sin `fuel_bars` que registra combustible, cuando se abre la pestaña Kilometraje, entonces se muestra un banner con CTA «Configurar barras» que navega a `/autos/edit/:id`, y el modal muestra el bloque explicativo con Guardar deshabilitado.
- [ ] CA-UI-NUMBER-INPUT: `fuel_bars` y `mileage` usan `NumberInput` y no se agregan `<input type="number">`; `npm run check:numbers` pasa.
- [ ] CA-UI-SELECT: No se agregan `<select>` nativos; `npm run check:ui` pasa.
- [ ] CA-UI-LIST: La pestaña muestra el estado vacío con explicación y las cards con menú de 3 puntos.
- [ ] CA-UI-CREATE-MENU: El alta se dispara desde el `CardMenu` del encabezado de la pestaña, también en el estado vacío.
- [ ] CA-UI-EDIT-LABEL: Las acciones del menú de cada card se rotulan «Editar»/«Eliminar» (`app.edit`/`app.delete`).
- [ ] CA-UI-TABS: La pestaña usa `Tabs` con ícono `toll` y contador; no hay `role="tablist"` manual.
- [ ] CA-UI-I18N: Todas las claves nuevas existen en `es.json` y `en.json` con paridad; `npm run check:i18n` pasa.
- [ ] CA-UI-TOKENS: Inputs, modal y selector de barras usan `bg-card`, `bg-bg`, `text-text`, `text-text-secondary`, `border-border`, `bg-primary`, `bg-warning`, `bg-danger`; legibles en darkmode.
- [ ] CA-UI-FUEL-BARS-SELECTOR: El selector de barras permite elegir todo entero 1..`fuel_bars` tocando una barra y medias barras con los botones `−`/`+` de 44 px o flechas del teclado; muestra el readout `4½ / 8 · 56 %`; el rango se limita a `[1, fuel_bars]` y no usa `type="range"` nativo.
- [ ] CA-UI-FUEL-BARS-A11Y: El slider expone `role="slider"` con `aria-valuemin/max/now/valuetext`, soporta flechas ±0.5, PageUp/Down ±1, Home/End; los botones `−`/`+` tienen `aria-label` y se deshabilitan en los extremos.
- [ ] CA-UI-FUEL-BARS-CARD: `AutoMileageLogCard` muestra kilometraje (`km`), fecha/hora legible y, si aplica, barras compactas + `4½ / 8 barras · 56 %`; para vehículos eléctricos o sin `fuelLogs` no muestra bloque de combustible.
- [ ] CA-UX-MODAL: El modal no cierra por click fuera, tiene overlay bloqueante y cierre visible (X y Cancelar) en todos los estados.
- [ ] CA-UX-MODAL-CONFIRM: El borrado usa `DeleteModal` con la palabra `confirmo`; Enter confirma cuando el texto es válido.
- [ ] CA-UX-DETAIL-ACTIONS: Editar/Eliminar viven solo en el `CardMenu` de la card.
- [ ] CA-UX-FEEDBACK: Guardar y eliminar muestran toast; los errores de validación y de orden se ven junto al campo o en el modal sin cerrarlo.
- [ ] CA-UX-FORMS: Una acción primaria (Guardar) y una secundaria (Cancelar); los campos obligatorios se marcan.
- [ ] CA-UX-PREREQ: El backend exige `fuel_bars` para `fuel_level` (`fuel_bars_required`) y la UI muestra el banner/CTA y bloquea Guardar cuando falta.
- [ ] CA-DATA-MIGRATION: La migración `0079_auto_mileage_logs.up.sql` agrega `autos.fuel_bars`, crea `auto_mileage_logs` y su índice; la `.down.sql` los revierte sin errores (`DROP INDEX`, `DROP TABLE`, `DROP COLUMN`).
- [ ] CA-DATA-COMPAT: Ningún dato existente se borra ni se modifica; autos, cargas, mantenimientos y demás tablas quedan intactos; los autos existentes quedan con `fuel_bars NULL`.
- [ ] CA-DATA-PRODCOPY: La validación con datos se hace sobre copia en `/tmp` (solo lectura) y se borra al terminar.
- [ ] CA-ARCH-LAYERS: Handlers solo parsean/responden, servicios contienen orden/rango/invariantes, storage tiene todo el SQL, modelos sin dependencias de DB/HTTP.
- [ ] CA-NF-001: Sin dependencias nuevas ni Node en runtime; la lista de un auto responde en < 50 ms en el iHost con cientos de registros.
- [ ] CA-SEC-SYNTHETIC: Spec, tests y ejemplos usan datos sintéticos (`Demo`, `auto_id: 1`, `mileage: 15200`, `fuel_level: 4.5`, `demo@example.com`).
- [ ] CA-TEST-LOCAL: `go build ./...`, `go test ./...`, `npm test`, `npm run check:ui`, `check:i18n`, `check:numbers` y `npm run build` pasan.
- [ ] CA-MCP-CONTRACT: `TestToolContracts` y `TestMCPBackendContract` pasan; el golden agrega las cuatro tools nuevas y actualiza `autos_create`/`autos_update`/`autos_list`/`autos_delete`.
- [ ] CA-MCP-IMPACT: `./scripts/check-mcp-impact.sh --staged --gate` pasa; la sección 6 nombra todas las tools afectadas y registra la validación subagente.
- [ ] CA-MCP-CRUD: `./scripts/check-mcp-crud-coverage.sh --staged` pasa; `auto_mileage_logs` está en `crud-coverage.json` con sus cuatro operaciones y `autos` declara la migración `0079`.
- [ ] CA-MCP-DOCS: `docs/mcp/tools/autos.md` y los contadores de `docs/mcp/README.md`, `docs/mcp/tools/README.md` e `docs/mcp/tools/impact.md` actualizados en el mismo commit.
- [ ] CA-DELIV-WORKTREE: Todos los cambios se hacen en `../p40la-ihost-spec-192` (`feature/SPEC-192`); `main` intacto.
- [ ] CA-DELIV-COMMIT: Commits con formato `SPEC-192: ...`; sin `--no-verify`.
- [ ] CA-DELIV-CONFIRM: Merge y push solo con confirmación explícita del usuario.
- [ ] CA-DELIV-RELEASE: La spec no se marca `released` hasta completar el flujo de release.
- [ ] CA-TEST-SERVER: `./scripts/check-server.sh` responde `{"status":"ok"}` antes de pedir pruebas al usuario.
- [ ] CA-TEST-USER-FLOW: El usuario confirma que las pruebas manuales fueron satisfactorias antes de pasar a `pending_release`.
- [ ] CA-SEC-COMMIT: `git diff --cached` sin PII, secretos, DBs, PDFs ni exports.
- [ ] CA-UI-DARKMODE: El formulario del vehículo, el modal, el selector de barras y la pestaña se verifican en darkmode.

### 7.2 No funcionales

- [ ] CA-NF-002: La columna, la tabla y el índice no impactan perceptiblemente el tamaño de la DB ni el arranque del server en el iHost.

### 7.3 Testing

- **Unit tests**: `internal/services/auto_mileage_log_test.go` (mileage/fecha/orden, `fuel_level` requerido/omitido, rango 1..`fuel_bars`, múltiplo de 0.5, `fuel_percent` redondeado, `PUT` parcial); `internal/services/auto_test.go` (`fuel_bars` 2..20, aplicabilidad, `fuel_bars_below_recorded_level`, `fuel_bars_in_use`); `internal/storage/auto_mileage_log_test.go` (orden de lista, `RowsAffected`, cascada, `fuel_level` NULL/valor); `frontend` tests de helpers de barras (`formatBarValue`, `fuelPercent`, clamp, validación de `fuel_bars`).
- **Integration tests**: `internal/api/auto_mileage_log_handlers_test.go` (401, 400/404/409, CRUD completo, `mileage_out_of_order`, `fuel_level_required`, `fuel_bars_required`, `fuel_level_out_of_range`, cascada); `internal/api/auto_handlers_test.go` (`fuel_bars` y sus errores); `internal/mcp/tools/autos/mileage_test.go` (forma, `dry_run`, write gate, propagación de códigos); `internal/mcp/tools/all/contract_test.go` y `internal/mcp/tools/autos/tools_test.go` (fakes de `AutosAPI`); `internal/api/mcp_backend_contract_test.go` (camino real con `fuel_bars`/`fuel_level`/`fuel_percent` y `source=mcp`); `internal/db/migrate_079_test.go` (`up`/`down` sobre DB con filas legadas).
- **E2E tests**: verificación manual del flujo en la pestaña Kilometraje (configurar barras, alta con 4.5, edición, borrado con `confirmo`, error de orden, error de rango, banner de barras faltante, teclado/accesibilidad) en light y darkmode y viewport móvil 320–390 px.
- **Carga/Performance**: con copia de producción en `/tmp`, verificar que la lista de un vehículo con historial grande responde en < 50 ms y que `up`/`down` corren limpios.

---

## 8. Plan de Implementación

### 8.1 Fases

| Fase | Descripción | Estimación | Dependencias |
|------|-------------|------------|--------------|
| 1 | Migración `0079` (columna `fuel_bars` + tabla `auto_mileage_logs`), modelos, storage, services y tests | 1 día | Ninguna |
| 2 | Handlers HTTP (autos y kilometraje), rutas, wiring, tests de API y contrato backend↔MCP | 0.5 día | Fase 1 |
| 3 | Tools MCP (`autos_*` con `fuel_bars`/`clear_fuel_bars` y `auto_mileage_logs_*`), `AutosAPI`, manifiesto, contrato y docs MCP | 1 día | Fase 2 |
| 4 | UI: `AutoFormPage` (`fuel_bars`), tipos, API client, i18n, `FuelBarSelector`, `MileageLogModal`, `AutoMileageLogCard`, pestaña en `AutoShowPage` | 1.5 días | Fase 2 |
| 5 | QA local, darkmode, móvil, guards (`check:ui/i18n/numbers`), build y pruebas del usuario | 0.5 día | Fases 3 y 4 |

### 8.2 Milestones

1. **MVP**: migración + API HTTP (config `fuel_bars` y kilometraje con `fuel_level`) + pestaña con selector de barras y configuración en el vehículo.
2. **V1.0**: MCP completo (config y CRUD de kilometraje), contrato regenerado, documentación MCP actualizada, tests verdes y validación del usuario.

---

## 9. Riesgos y Mitigaciones

| Riesgo | Probabilidad | Impacto | Mitigación |
|--------|--------------|---------|------------|
| Cambiar `fuel_bars` altera el porcentaje de registros históricos | Media | Medio | El porcentaje se deriva del `fuel_bars` vigente; se bloquea bajar por debajo del máximo `fuel_level` registrado (`fuel_bars_below_recorded_level`) y limpiar con historial (`fuel_bars_in_use`); se documenta el recálculo |
| Violación de orden por escrituras concurrentes | Baja | Medio | SQLite serializa escrituras y el servicio relee los vecinos; se documenta que no hay trigger |
| Error de zona horaria al interpretar `recorded_at` | Media | Medio | Formato canónico sin zona (`YYYY-MM-DDTHH:MM`, hora local) documentado en UI y MCP; no se convierte a UTC |
| El usuario no configura `fuel_bars` y no puede registrar nivel | Media | Medio | La UI muestra banner con CTA «Configurar barras» y el modal explica el prerequisito; los vehículos sin `fuel_bars` siguen registrando kilometraje sin nivel |
| Ambigüedad de barras vs porcentaje | Media | Medio | El dato canónico es `fuel_level` en barras; `fuel_percent` es derivado y de solo lectura; ejemplos con `4.5 / 8 = 56.25 %` |
| Olvido de actualizar `crud-coverage.json` o el golden de contrato | Media | Alto | El hook `pre-commit` corre `check-mcp-impact` y `check-mcp-crud-coverage`; se declara en la checklist |
| Regresión en la interfaz de autos al tocar `AutoFormPage`/`AutoShowPage` | Baja | Medio | Cambios aditivos (columna nullable, nuevo `TabKey`, estado y pestaña); `check:ui`, `check:i18n` y validación manual del detalle |
| Migración no reversible | Baja | Medio | `.down.sql` con `DROP INDEX`, `DROP TABLE` y `DROP COLUMN`; se prueba `up`/`down` sobre copia |

---

## 10. Notas y Referencias

- Reglas aplicadas: `docs/rules/00-index.md`, `10-architecture.md`, `20-ui.md`, `30-ux.md`, `40-data.md`, `50-security.md`, `60-testing.md`, `70-delivery.md`.
- Precedentes: `docs/specs/SPEC-175-*.md` (cargas de combustible, `auto_fuel_logs`), `docs/specs/SPEC-191-*.md` (tipos de vehículo y aplicabilidad).
- MCP: `docs/mcp/tools/autos.md`, `docs/mcp/tools/impact.json`, `docs/mcp/tools/contracts.json`, `docs/mcp/tools/crud-coverage.json`, `docs/mcp/README.md`, `docs/mcp/tools/README.md`, `docs/mcp/tools/impact.md`.
- Código relacionado: `internal/api/auto_fuel_log_handlers.go`, `internal/mcp/tools/autos/fuel.go`, `internal/models/vehicle_type.go`, `frontend/src/constants/vehicleTypes.ts`, `frontend/src/pages/AutoFormPage.tsx`, `frontend/src/pages/AutoShowPage.tsx`, `frontend/src/components/auto/FuelLogModal.tsx`, `frontend/src/components/auto/AutoFuelLogCard.tsx`.
- Diseño multiagente: `general` — sesión `ses_d5ca6a142ffeFZ71v5ZDRRUviO` (UI/UX); `explore` — sesión `ses_d5ca6a135ffeefKuAC37Hhz4jW` (MCP/API/datos).

---

## 11. Historial de Cambios

| Fecha | Autor | Descripción |
|-------|-------|-------------|
| 2026-12-23 | Arquitecto de Specs (Paperclip) | Creación inicial de la especificación |
| 2026-12-23 | Arquitecto de Specs (Paperclip) | Ampliación: `autos.fuel_bars`, nivel de combustible en barras (medias barras) al registrar kilometraje, `fuel_percent` derivado, tools MCP de configuración y registro; diseño con subagentes UI y MCP |
| 2026-12-23 | Developer (OpenCode) | Implementación completa en `feature/SPEC-192` (migración 0079, API HTTP, MCP, UI, i18n, tests y docs MCP); estado `in_progress` |
| 2026-12-23 | DevOps (OpenCode) | Preparación de release: estado `pending_release` |
| 2026-12-23 | DevOps (OpenCode) | Release `v0.5.46` / `mcp-v0.6.20` — commit `e684095a`; merge `220f1051`; workflows app `51365384188` y MCP `51365391176`; estado `released` |
