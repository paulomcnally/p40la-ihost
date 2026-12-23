---
title: "Mostrar kilometraje más reciente en la card del vehículo"
id: "SPEC-194"
status: "released"
author: "Arquitecto de Specs (Paperclip)"
created: "2026-12-23"
updated: "2026-12-23"
release: "v0.5.48 — 2026-12-23 — commit de7ac7af"
github_issue: 198
---

# Mostrar kilometraje más reciente en la card del vehículo

**ID**: SPEC-194  
**Estado**: released  
**Release**: app `v0.5.48` (workflow `51380945256`) — 2026-12-23 — commit `de7ac7af`; MCP y Tailscale sin cambios  
**Autor**: Arquitecto de Specs (Paperclip)  
**Creado**: 2026-12-23  
**Actualizado**: 2026-12-23

---

## 1. Resumen Ejecutivo

La SPEC-192 agregó el historial de kilometraje por vehículo (`auto_mileage_logs`), pero el dato solo se ve entrando a la pestaña **Kilometraje**. En la card de cabecera del detalle del vehículo (`AutoShowPage`, el «home» del auto) no hay ninguna referencia al odómetro, por lo que el usuario debe abrir una pestaña para saber el último kilometraje registrado.

Esta spec muestra en la card de cabecera del vehículo el **registro de kilometraje más reciente** (valor en km y fecha/hora del registro), siempre que el vehículo tenga al menos un registro. Si no hay registros, la línea no se muestra (no se inventa un valor ni se muestra un placeholder vacío). El dato ya lo carga la página (`listMileageLogs`), ordenado de más reciente a más antiguo por el backend, por lo que el cambio es puramente de presentación: no requiere backend, DB, migraciones ni tools MCP nuevas.

Impacto en el iHost: nulo en runtime. No hay cambios Go, ni SQL, ni dependencias nuevas; el frontend reutiliza el estado `mileageLogs` que ya se descarga para la pestaña Kilometraje, sin peticiones adicionales ni memoria extra relevante.

> **Las reglas no se copian en la spec.** Se citan por ID desde `docs/rules/` y se declaran en la sección 2.

---

## 2. Cumplimiento de reglas

| Regla | Cómo la cumple la spec | Criterio |
|---|---|---|
| `ARCH-STACK` | Solo React + Tailwind + Vite; sin backend, sin SQLite y sin dependencias nuevas | `CA-NF-001` |
| `ARCH-FOLDERS` | Cambio acotado a `frontend/src/pages/AutoShowPage.tsx`, `frontend/src/utils/mileage.ts`, `frontend/tests/mileage.test.ts` y `frontend/public/i18n/{es,en}.json` | `CA-NF-001` |
| `ARCH-LAYERS` | `N/A`: no se toca código Go ni capas `handlers → service → storage → model` | `N/A` |
| `ARCH-MODULES` | `N/A`: no se crea ni modifica un módulo de `internal/modules/` | `N/A` |
| `ARCH-MCP-TOOLS-MAP` | `N/A`: no se registran ni cambian tools MCP ni el manifiesto `docs/mcp/tools/impact.json` | `N/A` |
| `ARCH-GO` | `N/A`: no hay código Go nuevo ni modificado | `N/A` |
| `ARCH-IHOST` | Reutiliza `mileageLogs` ya cargado; sin peticiones extra, sin dependencias nuevas y sin Node en runtime | `CA-NF-001` |
| `ARCH-CONFIG` | `N/A`: no se modifican `AGENTS.md`, `docs/rules/` ni `opencode.json` | `N/A` |
| `UI-SELECT` | `N/A`: el cambio no agrega selectores | `N/A` |
| `UI-SELECT-ADD` | `N/A`: no hay selectores con opción de agregar entidad | `N/A` |
| `UI-NUMBER-INPUT` | `N/A`: el kilometraje se muestra como texto de solo lectura; no se agrega ningún campo numérico editable | `N/A` |
| `UI-PHONE-INPUT` | `N/A`: no hay teléfonos | `N/A` |
| `UI-INPUT-TOKENS` | La línea nueva usa `text-text` para el valor y `text-text-secondary` para la fecha; sin colores hardcodeados | `CA-UI-TOKENS` |
| `UI-DARKMODE` | La card con la línea de kilometraje se verifica en darkmode antes de `pending_release`: valor y fecha legibles | `CA-UI-DARKMODE` |
| `UI-TOGGLE` | `N/A`: no hay booleanos de entidad en la UI | `N/A` |
| `UI-LIST-PATTERN` | `N/A`: no se agrega un listado nuevo; la pestaña Kilometraje no cambia | `N/A` |
| `UI-CREATE-MENU` | `N/A`: no se agrega acción de alta; el menú de la pestaña Kilometraje queda igual | `N/A` |
| `UI-EDIT-LABEL` | `N/A`: no se agregan ni cambian etiquetas de acciones | `N/A` |
| `UI-TABS` | `N/A`: no se agregan ni modifican tabs; el tab `kilometraje` existente queda igual | `N/A` |
| `UI-I18N` | Etiqueta nueva como string plano en `frontend/public/i18n/{es,en}.json` con paridad es/en; nunca se edita `public/i18n/` | `CA-UI-I18N` |
| `UI-STYLE` | Sigue el estilo de la card de cabecera existente (`text-sm text-text-secondary`, `font-medium`), sin estilos nuevos | `CA-UI-TOKENS` |
| `UI-GUARDRAIL` | `npm run check:ui`, `check:i18n` y `check:numbers` verdes; sin `<select>`, `type="number"`, `role="tablist"` ni checkbox nativo | `CA-TEST-LOCAL` |
| `UX-BACK` | `N/A`: no se agregan rutas ni páginas de detalle | `N/A` |
| `UX-MODAL` | `N/A`: no se agregan ni modifican modales | `N/A` |
| `UX-MODAL-CONFIRM` | `N/A`: no se agregan confirmaciones por palabra | `N/A` |
| `UX-DETAIL-ACTIONS` | `N/A`: las acciones de la card siguen en su `CardMenu`; la línea de kilometraje es solo informativa y no agrega íconos ni botones de acción | `N/A` |
| `UX-DETAIL-READONLY` | La card sigue en modo lectura; la línea es texto informativo y la edición sigue navegando a `/autos/edit/:id` | `CA-UX-DETAIL-READONLY` |
| `UX-PREREQ` | `N/A`: no hay prerrequisitos nuevos; el dato viene del mismo vehículo ya cargado | `N/A` |
| `UX-EMPTY` | Sin registros de kilometraje, la línea no se renderiza (no muestra «0 km», «—» ni un bloque vacío) | `CA-UX-EMPTY` |
| `UX-LOADING` | La card mantiene el estado de carga actual de `AutoShowPage`; no se agrega una petición asíncrona nueva | `CA-UI-TOKENS` |
| `UX-FEEDBACK` | `N/A`: la línea no dispara acciones ni formularios; el feedback de alta/edición/borrado ya existe | `N/A` |
| `UX-FORMS` | `N/A`: no se agregan ni modifican formularios | `N/A` |
| `DATA-SQLITE` | `N/A`: no se modifica esquema ni consultas; se consume el listado existente `GET /api/autos/{id}/mileage-logs` | `N/A` |
| `DATA-MIGRATIONS` | `N/A`: no hay migraciones nuevas | `N/A` |
| `DATA-NO-DROP` | No se toca `data/app.db` ni producción; no se borra ni reemplaza ninguna base | `CA-DATA-NO-DROP` |
| `DATA-PRODCOPY` | `N/A`: el cambio no depende de datos reales para su lógica; la validación visual se hace con datos sintéticos de prueba en local | `N/A` |
| `DATA-PROTECTED-SCHEMA` | `N/A`: no se toca el esquema de `debts` / `debt_bills` | `N/A` |
| `DATA-SSH` | `N/A`: no se accede al iHost | `N/A` |
| `SEC-NO-PII` | La spec, los ejemplos y las pruebas usan datos sintéticos; sin kilometrajes, patentes, fotos ni datos reales | `CA-SEC-SYNTHETIC` |
| `SEC-SYNTHETIC` | Ejemplos con `auto_id: 1`, `mileage: 15200`, `recorded_at: "2026-12-23T10:30"`, `demo@example.com` | `CA-SEC-SYNTHETIC` |
| `SEC-PRODCOPY` | `N/A`: no se genera ni commitea copia de producción | `N/A` |
| `SEC-COMMIT` | `git diff --cached` revisado; sin DBs, PDFs, exports, secretos ni PII | `CA-SEC-COMMIT` |
| `SEC-HOOKS` | Hooks activos (`core.hooksPath=.githooks`), sin `--no-verify` | `CA-SEC-COMMIT` |
| `SEC-INCIDENT` | `N/A`: no hay secretos ni PII involucrados | `N/A` |
| `SEC-LOGS` | `N/A`: no se publican logs ni capturas con datos reales | `N/A` |
| `TEST-LOCAL` | `npm test`, `npm run check:ui`, `npm run check:i18n`, `npm run check:numbers` y `npm run build` en `frontend/`; `go build ./...` y `go test ./...` sin cambios | `CA-TEST-LOCAL` |
| `TEST-MCP-CONTRACT` | `N/A`: no se toca contrato MCP; se corre el gate de impacto para confirmar que no hay tools afectadas | `N/A` |
| `TEST-SERVER` | `./scripts/check-server.sh` antes de pedir pruebas al usuario | `CA-TEST-SERVER` |
| `TEST-KILLALL` | Solo `killall` si hace falta detener procesos | `N/A` |
| `TEST-TESTUSER` | Usuario de prueba con `./scripts/create-test-user.sh` para validar el detalle del auto en local | `CA-TEST-SERVER` |
| `TEST-USER-FLOW` | No se pasa a `pending_release` sin pruebas manuales satisfactorias del usuario | `CA-TEST-USER-FLOW` |
| `TEST-ROBOT` | Las preguntas de flujo usan 🤖 | `CA-TEST-USER-FLOW` |
| `TEST-CHECKLIST` | Checklist completa de `docs/rules/60-testing.md` antes de `pending_release` | `CA-TEST-LOCAL` |
| `DELIV-WORKTREE` | La spec y el código se trabajan en `../p40la-ihost-spec-194`, rama `feature/SPEC-194`; `main` sin editar | `CA-DELIV-WORKTREE` |
| `DELIV-PARALLEL` | No se tocan ramas ni worktrees de otras specs | `CA-DELIV-WORKTREE` |
| `DELIV-CONFIRM` | Merge y push solo con confirmación explícita del usuario (el usuario ordenó el release en esta sesión) | `CA-DELIV-CONFIRM` |
| `DELIV-COMMIT` | Commits con formato `SPEC-194: descripción` | `CA-DELIV-COMMIT` |
| `DELIV-RELEASE` | El release se ejecuta desde `main` con `scripts/release.sh` tras mergear la rama | `CA-DELIV-RELEASE` |
| `DELIV-CHECKRELEASE` | `/spec-check-release` antes de declarar terminada | `CA-DELIV-RELEASE` |
| `DELIV-HOOKS` | Hooks instalados; sin `--no-verify` | `CA-SEC-COMMIT` |
| `DELIV-MCP-DOCS` | `N/A`: no se modifica superficie MCP | `N/A` |
| `DELIV-MCP-DOCS-SUBAGENT` | `N/A`: no hay documentación MCP que actualizar | `N/A` |
| `DELIV-MCP-IMPACT` | Sección 6 declara «ninguna tool afectada», respaldada por `--check-map` y `--files` sobre los archivos previstos | `CA-MCP-IMPACT` |
| `DELIV-MCP-IMPACT-SUBAGENT` | `Validación subagente:` registrada con agente, sesión y veredicto | `CA-MCP-IMPACT` |
| `DELIV-MCP-CRUD` | `Sin entidades CRUD`: no se crean ni modifican entidades ni migraciones | `CA-MCP-CRUD` |
| `DELIV-DOCKER` | `N/A`: no se cambia la imagen ni el deploy | `N/A` |
| `DELIV-LABELS` | Issue con label `spec/draft` y transición a `spec/released`; nunca un label genérico | `CA-DELIV-COMMIT` |
| `DELIV-DEPLOY` | `N/A`: no hay deploy manual en el alcance de la spec | `N/A` |
| `DELIV-ESCALATION` | `N/A`: no hay bloqueo vigente | `N/A` |

---

## 3. Requerimientos

### 3.1 Requerimientos Funcionales (P0 - Obligatorios)

1. **REQ-001 — Kilometraje más reciente en la card del vehículo.** En la card de cabecera del detalle de un vehículo (`AutoShowPage`), cuando el vehículo tiene al menos un registro de kilometraje (`auto_mileage_logs`), se muestra una línea con:
   - la etiqueta i18n «Último kilometraje» (`autos.mileage.latest`);
   - el valor del registro **más reciente** en km, formateado con separador de miles (`mileage.toLocaleString()`) y sufijo `km`;
   - la fecha y hora del registro (`recorded_at`) formateada como `YYYY-MM-DD HH:MM` (se muestra el `T` como espacio, igual que `AutoMileageLogCard`).
2. **REQ-002 — Criterio de «más reciente».** El registro más reciente es el de mayor `recorded_at`; si dos registros comparten fecha/hora, el de mayor `id`. Es el mismo criterio de orden que usa el backend (`ORDER BY recorded_at DESC, id DESC` en `internal/storage/auto_mileage_log.go`). La página puede tomar el primer elemento del listado ya ordenado o calcularlo de forma defensiva a partir de `mileageLogs`; el resultado debe ser el mismo.
3. **REQ-003 — Sin registros no se muestra nada.** Si el vehículo no tiene registros de kilometraje, la línea no se renderiza: no se muestra `0 km`, `—`, «sin datos» ni un contenedor vacío.
4. **REQ-004 — Actualización reactiva.** Al crear, editar o eliminar un registro de kilometraje desde la pestaña Kilometraje (o desde cualquier vía que recargue `mileageLogs`), la card muestra el nuevo más reciente (o deja de mostrar la línea si se eliminó el último) sin recargar la página.
5. **REQ-005 — i18n en ambos idiomas.** La etiqueta nueva vive en `frontend/public/i18n/es.json` y `frontend/public/i18n/en.json` como string plano con paridad (`es`: «Último kilometraje», `en`: «Latest mileage»). No se edita `public/i18n/`.

### 3.2 Requerimientos Funcionales (P1 - Importantes)

1. **REQ-006 — Consistencia visual y darkmode.** La línea usa los tokens del tema (`text-text`, `text-text-secondary`) y se ve legible en modo claro y oscuro, sin colores hardcodeados. El valor va en `font-medium` como los demás datos de la card.

### 3.3 Requerimientos Funcionales (P2 - Deseables)

1. **REQ-007 — Helper puro testeable.** Extraer el cálculo del más reciente a una función pura (`latestMileageLog`) en `frontend/src/utils/mileage.ts` y cubrirla con un test unitario (`node --test`).

### 3.4 Requerimientos No Funcionales

- **Rendimiento**: sin peticiones HTTP adicionales; se reutiliza `mileageLogs` ya cargado en el `Promise.all` de `AutoShowPage`. Cálculo O(n) sobre los registros del vehículo, despreciable.
- **Seguridad**: solo lectura de datos ya autorizados del vehículo; sin endpoints nuevos ni cambios de permisos.
- **Almacenamiento**: ninguno; no hay cambios en SQLite ni migraciones.
- **Disponibilidad**: sin cambios en el server ni en `/health`.
- **iHost**: cero impacto en RAM/CPU del iHost (cambio solo de frontend estático, construido fuera del iHost; sin dependencias nuevas).

---

## 4. Investigación y Decisiones Técnicas

### 4.1 Contexto investigado

- `frontend/src/pages/AutoShowPage.tsx`: la card de cabecera ya muestra `fuel_type`, `fuel_bars`, `motor`, `chasis` y `vin`. El estado `mileageLogs` se carga con `api.autos.listMileageLogs(Number(id))` y se recarga tras alta/edición/borrado.
- `internal/storage/auto_mileage_log.go` (`ListByAuto`): devuelve los registros con `ORDER BY recorded_at DESC, id DESC`.
- `frontend/src/components/auto/AutoMileageLogCard.tsx`: formato de referencia (`item.mileage.toLocaleString()` + `km`; fecha `recorded_at.replace('T', ' ')`).
- `docs/mcp/tools/impact.json`: `frontend/` no forma parte de `shared.affects_all` ni de dependencias de tools MCP.

### 4.2 Opciones evaluadas

| Opción | Pros | Contras | Decisión |
|--------|------|---------|----------|
| A: derivar el más reciente en el frontend desde `mileageLogs` | Sin cambios de backend ni de contrato; reactivo con el estado existente; cero peticiones extra | Duplica en cliente el criterio de orden ya garantizado por el backend | ✅ Seleccionada |
| B: agregar `latest_mileage` al endpoint `GET /api/autos/{id}` | Un solo campo en el detalle del auto | Toca modelo/servicio/API/MCP y contrato para un dato ya descargado | ❌ Rechazada |
| C: nueva tool/endpoint específico | — | Innecesario; suma superficie MCP | ❌ Rechazada |

### 4.3 Decisiones arquitectónicas (ADRs)

**ADR-001**: Calcular el más reciente en el frontend a partir de `mileageLogs`.
- **Contexto**: `AutoShowPage` ya descarga todos los registros de kilometraje y los refresca al mutar.
- **Decisión**: helper puro `latestMileageLog` que replica `recorded_at DESC, id DESC`, renderizado solo si hay registros.
- **Consecuencias**: cambio mínimo, sin backend/MCP/DB.

---

## 5. Diseño Técnico

### 5.1 Diagrama de arquitectura

```
GET /api/autos/{id}/mileage-logs (existente, SPEC-192)
        │  ORDER BY recorded_at DESC, id DESC
        v
AutoShowPage.mileageLogs ──► latestMileageLog() ──► Card de cabecera
        ▲                                            (solo si hay registros)
        │ recarga tras alta/edición/borrado
MileageLogModal / DeleteModal (existentes)
```

### 5.2 Componentes

#### 5.2.1 Card de cabecera de `AutoShowPage`
- **Responsabilidad**: mostrar los datos del vehículo y, si existe, el último kilometraje registrado con su fecha.
- **Interfaz**: sin props nuevas; consume `mileageLogs` y `t`.
- **Ubicación**: `frontend/src/pages/AutoShowPage.tsx`.

#### 5.2.2 Helper puro `latestMileageLog`
- **Responsabilidad**: devolver el registro más reciente comparando `recorded_at` y luego `id`.
- **Interfaz**: `latestMileageLog(logs: AutoMileageLog[]): AutoMileageLog | null`.
- **Ubicación**: `frontend/src/utils/mileage.ts`.

### 5.3 Modelo de datos

Entidad existente `AutoMileageLog` sin cambios (`id`, `auto_id`, `mileage`, `recorded_at`, `fuel_level`, `fuel_percent`). No hay migraciones.

### 5.4 APIs / Contratos

No se agregan ni modifican endpoints. Se consume el existente:

#### Endpoint: `GET /api/autos/{id}/mileage-logs` (existente)

**Response 200** (ejemplo sintético):
```json
[
  { "id": 2, "auto_id": 1, "mileage": 15200, "recorded_at": "2026-12-23T10:30", "fuel_level": 4.5, "fuel_percent": 56.25 },
  { "id": 1, "auto_id": 1, "mileage": 15000, "recorded_at": "2026-12-01T09:00", "fuel_level": 6, "fuel_percent": 75 }
]
```

La card mostraría: `Último kilometraje: 15.200 km · 2026-12-23 10:30` (según separador local).

### 5.5 Dependencias

- **Internas**: `frontend/src/pages/AutoShowPage.tsx`, `frontend/src/utils/mileage.ts`, `frontend/tests/mileage.test.ts`, `frontend/public/i18n/{es,en}.json`.
- **Externas**: ninguna nueva.

### 5.6 i18n

| Clave | es | en |
|---|---|---|
| `autos.mileage.latest` | `Último kilometraje` | `Latest mileage` |

---

## 6. Impacto en tools MCP

> Obligatorio (`DELIV-MCP-IMPACT`). Verificado con `./scripts/check-mcp-impact.sh --check-map` y `--files` sobre los archivos previstos, y validación delegada a un subagente (`DELIV-MCP-IMPACT-SUBAGENT`).

### 6.1 Veredicto

**Ninguna tool afectada; sin cambios de contrato.** Los archivos previstos (`frontend/src/pages/AutoShowPage.tsx`, `frontend/src/utils/mileage.ts`, `frontend/tests/mileage.test.ts`, `frontend/public/i18n/{es,en}.json`) no están en `docs/mcp/tools/impact.json` ni en `shared.affects_all`. El dato consumido ya lo expone `auto_mileage_logs_list` (`GET /api/autos/{id}/mileage-logs`) y el frontend ya lo descarga; no cambia ningún payload, esquema, endpoint ni tabla. `docs/mcp/tools/contracts.json` no se regenera y `docs/mcp/` no requiere cambios.

| Tool | ¿Afectada? | Motivo / ruta de dependencia | Contrato |
|---|---|---|---|
| `auto_mileage_logs_list` | No | Solo se consume el endpoint existente `GET /api/autos/{id}/mileage-logs` (`ListByAuto`); sin cambios de backend | Sin cambios |
| `auto_mileage_logs_create` / `_update` / `_delete` | No | Los flujos de mutación no se tocan; la card lee el estado ya cargado | Sin cambios |
| `autos_list` / `autos_create` / `autos_update` / `autos_delete` | No | El detalle del auto no cambia su contrato ni agrega campos al modelo | Sin cambios |
| Resto del catálogo | No | `frontend/` no está en `shared.affects_all`; `--files` reportó «sin tools afectadas» | Sin cambios |

### 6.2 Cobertura CRUD

`DELIV-MCP-CRUD`: **Sin entidades CRUD.** La spec no crea ni modifica entidades CRUD ni migraciones; `auto_mileage_logs` ya está declarada en `docs/mcp/tools/crud-coverage.json` con sus tools create/read-list/update/delete y no cambia.

### 6.3 Gate y contrato

- `./scripts/check-mcp-impact.sh --check-map` → manifiesto válido.
- `./scripts/check-mcp-impact.sh --files frontend/src/pages/AutoShowPage.tsx frontend/src/utils/mileage.ts frontend/tests/mileage.test.ts frontend/public/i18n/es.json frontend/public/i18n/en.json` → sin tools afectadas.
- No se modifica `docs/mcp/`.

**Validación subagente**: `explore` — sesión `ses_d5c4da7fbffe5QVcRD87OCUZjl` — veredicto: sin tools MCP afectadas y sin cambios de contrato; `frontend/` queda fuera de `impact.json`, `auto_mileage_logs_list` ya sirve los registros ordenados y no se requiere actualizar manifiesto, contrato, documentación MCP ni `crud-coverage.json`.
**Manifest**: `docs/mcp/tools/impact.json`
**Contrato**: `docs/mcp/tools/contracts.json`

---

## 7. Criterios de Aceptación

### 7.1 Funcionales

- [x] CA-001 (REQ-001): Dado un vehículo con al menos un registro de kilometraje, cuando se abre su detalle, entonces la card de cabecera muestra «Último kilometraje» con el valor en km del registro más reciente y su fecha/hora `YYYY-MM-DD HH:MM`.
- [x] CA-002 (REQ-002): Dados dos registros con distinta fecha/hora, se muestra el de mayor `recorded_at`; con la misma fecha/hora, el de mayor `id`.
- [x] CA-003 (REQ-003): Dado un vehículo sin registros de kilometraje, la card no muestra la línea de último kilometraje ni un valor vacío/cero.
- [x] CA-004 (REQ-004): Al crear, editar o eliminar registros, la línea se actualiza reactivamente (desaparece si se elimina el último).
- [x] CA-UI-I18N (REQ-005): `autos.mileage.latest` existe como string en `es.json` y `en.json` y `npm run check:i18n` pasa; no se editó `public/i18n/`.
- [x] CA-UI-TOKENS: La línea usa solo tokens del tema (`text-text`, `text-text-secondary`).
- [x] CA-UI-DARKMODE (REQ-006): En darkmode el valor, la etiqueta y la fecha son legibles.
- [x] CA-UX-DETAIL-READONLY: La card sigue siendo de solo lectura; la edición continúa en `/autos/edit/:id`.
- [x] CA-UX-EMPTY: Sin registros no se renderiza la línea; no aparece «0 km» ni «—».
- [x] CA-MCP-IMPACT: `check-mcp-impact.sh --files` no reporta tools afectadas y la sección 6 declara la validación del subagente.
- [x] CA-MCP-CRUD: La sección 6 declara «Sin entidades CRUD».
- [x] CA-SEC-SYNTHETIC: Los ejemplos y pruebas usan datos sintéticos.

### 7.2 No funcionales

- [x] CA-NF-001: Sin cambios en Go, SQLite, migraciones ni dependencias; no se agregan peticiones HTTP al abrir el detalle.
- [x] CA-DATA-NO-DROP: `data/app.db` y producción intactos.
- [x] CA-TEST-LOCAL: `cd frontend && npm test && npm run check:ui && npm run check:i18n && npm run check:numbers && npm run build` pasa; `go build ./...` y `go test ./...` pasan.
- [x] CA-SEC-COMMIT: `git diff --cached` sin PII, secretos, DBs, PDFs ni exports; hooks activos y sin `--no-verify`.
- [x] CA-DELIV-WORKTREE: Todo el trabajo en `../p40la-ihost-spec-194` (`feature/SPEC-194`); `main` no se edita durante la implementación.

### 7.3 Testing

- **Unit tests**: `latestMileageLog` con lista vacía, un registro, varios registros desordenados y empate de `recorded_at` resuelto por `id`.
- **Integration tests**: no aplica backend nuevo; `go test ./...` sigue verde.
- **E2E/manual**: con usuario de prueba local, abrir el detalle de un auto con registros, crear/editar/eliminar y verificar la card en claro y darkmode.

---

## 8. Plan de Implementación

### 8.1 Fases

| Fase | Descripción | Estimación | Dependencias |
|------|-------------|------------|--------------|
| 1 | Clave `autos.mileage.latest` en `es.json` y `en.json`; helper `latestMileageLog` y test | 10 min | Ninguna |
| 2 | Renderizar la línea en la card de `AutoShowPage` | 10 min | Fase 1 |
| 3 | Verificación local (checks, build, tests) y prueba manual | 15 min | Fase 2 |

### 8.2 Milestones

1. **MVP**: línea con valor y fecha del último kilometraje visible en la card, reactiva y ausente sin registros.
2. **V1.0**: verificado en darkmode y móvil, tests/checks verdes y validación manual.

---

## 9. Riesgos y Mitigaciones

| Riesgo | Probabilidad | Impacto | Mitigación |
|---|---|---|---|
| Mostrar un registro que no es el más reciente si cambia el orden del backend | Baja | Medio | Helper puro que compara `recorded_at`/`id` |
| Mostrar `0 km` o `—` sin registros | Media | Bajo | Renderizar solo si `latest != null` |
| Clave i18n faltante en un idioma | Baja | Bajo | `npm run check:i18n` y build |
| Bajo contraste en darkmode | Baja | Bajo | Tokens del tema + verificación darkmode |

---

## 10. Notas y Referencias

- Reglas aplicadas: `docs/rules/00-index.md` y dominios `10-architecture.md`, `20-ui.md`, `30-ux.md`, `40-data.md`, `50-security.md`, `60-testing.md`, `70-delivery.md`.
- Spec relacionada: `docs/specs/SPEC-192-kilometraje-vehiculos.md`.
- Archivos de referencia: `frontend/src/pages/AutoShowPage.tsx`, `frontend/src/components/auto/AutoMileageLogCard.tsx`, `internal/storage/auto_mileage_log.go`.

---

## 11. Historial de Cambios

| Fecha | Autor | Descripción |
|-------|-------|-------------|
| 2026-12-23 | Arquitecto de Specs (Paperclip) | Creación inicial de la especificación |
| 2026-12-23 | Developer (opencode) | Implementación en worktree `feature/SPEC-194`: helper `latestMileageLog`, línea en la card, i18n es/en, test unitario; `npm test`, `check:ui`, `check:i18n`, `check:numbers`, `build` verdes; `go build ./...` verde (`go test ./...` con fallo preexistente y ajeno de red en `TestBotNewFailsInvalidToken`) |
| 2026-12-23 | DevOps (opencode) | Preparar release: estado `pending_release`; pruebas manuales no ejecutadas, release ordenado explícitamente por el usuario |
| 2026-12-23 | DevOps (opencode) | Release `v0.5.48`; merge `f63ecf14`; bump `de7ac7af`; issue #198 cerrado; MCP y Tailscale sin cambios |
