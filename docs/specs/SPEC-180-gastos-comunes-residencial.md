---
title: "Gastos comunes de residencial por casa"
id: "SPEC-180"
status: "released"
author: "opencode"
created: "2026-12-02"
updated: "2026-12-02"
github_issue: 184
release: "2026-12-02 — merge directo a main, sin release.sh por instrucción del usuario"
---

# Gastos comunes de residencial por casa

**ID**: SPEC-180<br>
**Estado**: released<br>
**Autor**: opencode<br>
**Creado**: 2026-12-02<br>
**Actualizado**: 2026-12-02<br>
**Release**: 2026-12-02 — merge `1a130365`, sin `release.sh` por instrucción del usuario

---

## 1. Resumen Ejecutivo

Hoy una casa administra sus costos recurrentes como **servicios** (agua, luz, seguridad, etc.) y sus costos puntuales como reparaciones o reportes de vivienda. Sin embargo, cuando la casa pertenece a un **residencial** (casas con calles internas, numeración y portón de acceso), aparecen gastos que no son de la casa sino de las **áreas comunes**: reparar el portón, pintar la calle interna, cuotas extraordinarias, limpieza. Esos gastos no tienen hoy un lugar donde registrarse y terminan perdidos en notas o fuera del sistema.

Esta spec agrega una configuración en la casa para indicar a qué residencial pertenece. Cuando la casa tiene residencial, el detalle de la casa habilita un tab **Gastos comunes** donde se registran movimientos de **un solo pago** (concepto, tipo, monto, moneda, fecha, estado pagado/pendiente e imputación opcional a la casa). En una segunda fase, los **servicios recurrentes** (por ejemplo seguridad) pueden marcarse como gasto común del residencial: siguen viviendo en Servicios —con su motor de facturas, ciclos y generación automática— pero se muestran también en el tab de gastos comunes y siguen contando dentro de los costos de la casa.

El resultado esperado es que el usuario vea, en un solo lugar por casa, tanto lo recurrente del residencial como los gastos puntuales de áreas comunes, sin duplicar el motor de facturación ni agregar dependencias. En el iHost el impacto es bajo: dos tablas nuevas, índices acotados, SQLite sin ORM y cero dependencias nuevas; el frontend solo suma un tab y un modal dentro del bundle existente.

> **Las reglas no se copian en la spec.** Se citan por ID desde `docs/rules/` y se declaran en la sección 2.

---

## 2. Cumplimiento de reglas

Reglas aplicables según `docs/rules/00-index.md`. La spec toca backend, DB, frontend, i18n, MCP y release, por lo que se cargan los dominios 10, 20, 30, 40, 50, 60 y 70.

| Regla | Cómo la cumple la spec | Criterio |
|---|---|---|
| `ARCH-STACK` | Solo Go stdlib, SQLite y React/Tailwind existentes; sin dependencias nuevas | `CA-ARCH-STACK` |
| `ARCH-FOLDERS` | Módulo nuevo en `internal/modules/home/residential/`; frontend en `frontend/src/components/home/` | `CA-ARCH-FOLDERS` |
| `ARCH-LAYERS` | `handlers → service → storage → model` dentro del módulo; sin SQL en handlers | `CA-ARCH-LAYERS` |
| `ARCH-MODULES` | Módulo `home.residential` con `module.go`, `model.go`, `storage.go`, `service.go`, `handlers.go` y tests; registro en `internal/modules/all/register.go` | `CA-ARCH-MODULES` |
| `ARCH-GO` | Nombres en inglés, `gofmt`, errores explícitos, `log/slog` | `CA-ARCH-GO` |
| `ARCH-IHOST` | Dos tablas e índices pequeños, sin procesos ni dependencias nuevas, sin caché | `CA-ARCH-IHOST` |
| `ARCH-MCP-TOOLS-MAP` | Toda tool nueva se declara en `docs/mcp/tools/impact.json` con dependencias y endpoints | `CA-ARCH-MCP-TOOLS-MAP` |
| `UI-SELECT` | Selector de residencial, moneda, tipo y año usan `components/Select.tsx` (buscable donde aplica); sin `<select>` nativo | `CA-UI-SELECT` |
| `UI-SELECT-ADD` | La opción de alta dentro del selector de residencial usa `addOption(t('app.add'))` con ícono plus; el modal sí tiene título específico | `CA-UI-SELECT-ADD` |
| `UI-NUMBER-INPUT` | El monto del gasto común usa `NumberInput`; no se usa `<input type="number">` | `CA-UI-NUMBER-INPUT` |
| `UI-PHONE-INPUT` | N/A: la spec no agrega campos de teléfono | — |
| `UI-INPUT-TOKENS` | Inputs, textarea y Select usan tokens `bg-card`/`text-text`; sin colores hardcodeados | `CA-UI-INPUT-TOKENS` |
| `UI-DARKMODE` | El formulario y el tab se verifican en darkmode (texto, placeholders y badges) | `CA-UI-DARKMODE` |
| `UI-TOGGLE` | «Pagado» y «Imputar a esta casa» usan `components/Toggle.tsx`; prohibido checkbox nativo | `CA-UI-TOGGLE` |
| `UI-LIST-PATTERN` | El tab lista cards con menú de 3 puntos y `EmptyCard` cuando no hay gastos | `CA-UI-LIST-PATTERN` |
| `UI-CREATE-MENU` | El alta de gasto común se dispara desde `CreateMenu` en el header del tab; sin botón «Crear»/«+» | `CA-UI-CREATE-MENU` |
| `UI-EDIT-LABEL` | La acción de edición del menú usa `app.edit` («Editar») | `CA-UI-EDIT-LABEL` |
| `UI-TABS` | El tab Gastos comunes usa `components/Tabs.tsx` dentro del tab bar existente del detalle de casa | `CA-UI-TABS` |
| `UI-I18N` | Claves nuevas en `frontend/public/i18n/{es,en}.json`, con paridad es/en y sin apuntar a objetos padre | `CA-UI-I18N` |
| `UX-BACK` | N/A: no se agregan páginas de detalle con lista padre; el formulario es un modal dentro del tab | — |
| `UX-MODAL` | Modal de gasto común con cierre explícito, overlay bloqueante y escala de capas (`z-[60]`, nested `z-[70]`, `DeleteModal` `z-[80]`, `Select` `z-[90]`) | `CA-UX-MODAL` |
| `UX-MODAL-CONFIRM` | El borrado usa `DeleteModal` con palabra de confirmación, foco automático y Enter | `CA-UX-MODAL-CONFIRM` |
| `UX-DETAIL-ACTIONS` | Editar/Eliminar del gasto viven en el `CardMenu`; el alta en el `CreateMenu` | `CA-UX-DETAIL-ACTIONS` |
| `UX-DETAIL-READONLY` | N/A: el tab es un listado operativo, no una página de detalle de entidad | — |
| `UX-PREREQ` | El gasto común exige residencial; backend y frontend validan que la casa tenga residencial antes de crear | `CA-UX-PREREQ` |
| `UX-EMPTY` | Sin gastos se muestra `EmptyCard` explicando qué es un gasto común; sin tabla vacía | `CA-UX-EMPTY` |
| `UX-LOADING` | El tab muestra spinner/skeleton y deshabilita las acciones mientras guarda | `CA-UX-LOADING` |
| `UX-FEEDBACK` | Alta/edición/borrado/pago muestran toast; errores junto al campo o toast de error | `CA-UX-FEEDBACK` |
| `UX-FORMS` | Un solo Guardar y un Cancelar; validación bloquea el guardado; obligatorios marcados | `CA-UX-FORMS` |
| `DATA-SQLITE` | Tablas nuevas con `database/sql`, sin ORM y con `journal_mode=WAL` heredado | `CA-DATA-SQLITE` |
| `DATA-MIGRATIONS` | Migraciones `0072_residentials`, `0073_residential_expenses` y `0074_services_residential_id` con `down` reversible | `CA-DATA-MIGRATIONS` |
| `DATA-NO-DROP` | La migración solo agrega tablas/columnas nullable; no borra ni reemplaza `data/app.db` | `CA-DATA-NO-DROP` |
| `DATA-PRODCOPY` | Toda validación con datos se corre contra copia de producción en `/tmp`, nunca contra `data/app.db` | `CA-DATA-PRODCOPY` |
| `DATA-PROTECTED-SCHEMA` | N/A: no se toca el esquema de `debts`/`debt_bills` | — |
| `SEC-NO-PII` | Spec, tests y ejemplos usan «Residencial Demo», «Casa Demo» y montos ficticios; sin datos reales | `CA-SEC-NO-PII` |
| `SEC-SYNTHETIC` | Fixtures con `demo-*`, `+1 555 0100`, `F000000000000001` cuando aplique | `CA-SEC-SYNTHETIC` |
| `SEC-PRODCOPY` | Copias de producción solo en `/tmp`, borradas al terminar | `CA-SEC-PRODCOPY` |
| `SEC-COMMIT` | Revisión manual de `git diff --cached` antes de cada commit | `CA-SEC-COMMIT` |
| `SEC-HOOKS` | Hooks instalados; sin `--no-verify` | `CA-SEC-HOOKS` |
| `TEST-LOCAL` | `go build ./...`, `go test ./...` y checks de frontend antes de commit | `CA-TEST-LOCAL` |
| `TEST-MCP-CONTRACT` | `go test ./internal/mcp/...` + `TestMCPBackendContract` verdes; golden `contracts.json` regenerado y revisado | `CA-TEST-MCP-CONTRACT` |
| `TEST-SERVER` | `./scripts/check-server.sh` antes de avisar al usuario | `CA-TEST-SERVER` |
| `TEST-KILLALL` | Se usa `killall p40la-ihost`, nunca `pkill` | `CA-TEST-KILLALL` |
| `TEST-TESTUSER` | Endpoints protegidos probados con `./scripts/create-test-user.sh` | `CA-TEST-TESTUSER` |
| `TEST-USER-FLOW` | Se corre el server local y se pide confirmación explícita antes de cerrar la spec | `CA-TEST-USER-FLOW` |
| `TEST-CHECKLIST` | Checklist de `60-testing.md` completo antes de `pending_release` | `CA-TEST-CHECKLIST` |
| `DELIV-WORKTREE` | Trabajo en `/home/paulomcnally/github/p40la-ihost-spec-180`, rama `feature/SPEC-180`; `main` intacto | `CA-DELIV-WORKTREE` |
| `DELIV-PARALLEL` | No se tocan worktrees ni ramas de otras specs | `CA-DELIV-PARALLEL` |
| `DELIV-CONFIRM` | Merge y push solo con confirmación explícita del usuario | `CA-DELIV-CONFIRM` |
| `DELIV-COMMIT` | Commits `SPEC-180: descripción corta` | `CA-DELIV-COMMIT` |
| `DELIV-RELEASE` | Release desde `main`, label `spec/released` y cierre del issue; `release.sh` omitido por instrucción explícita del usuario | `CA-DELIV-RELEASE` |
| `DELIV-CHECKRELEASE` | `/spec-check-release` antes de declarar terminada la spec | `CA-DELIV-CHECKRELEASE` |
| `DELIV-HOOKS` | Hooks y plugin activos; sin atajos | `CA-DELIV-HOOKS` |
| `DELIV-MCP-DOCS` | `docs/mcp/` actualizado en el mismo commit que la superficie MCP | `CA-DELIV-MCP-DOCS` |
| `DELIV-MCP-DOCS-SUBAGENT` | La documentación MCP la redacta un subagente y el agente principal la integra | `CA-DELIV-MCP-DOCS-SUBAGENT` |
| `DELIV-MCP-IMPACT` | Sección completa + `./scripts/check-mcp-impact.sh --staged --gate` | `CA-DELIV-MCP-IMPACT` |
| `DELIV-MCP-IMPACT-SUBAGENT` | Análisis delegado a subagente y registrado en `Validación subagente:` | `CA-DELIV-MCP-IMPACT-SUBAGENT` |
| `DELIV-MCP-CRUD` | `residentials` y `residential_expenses` con create/read/list/update/delete y declaradas en `crud-coverage.json` | `CA-DELIV-MCP-CRUD` |
| `DELIV-DOCKER` | Sin cambios de imagen ni nuevas dependencias; se mantiene multi-arch | `CA-DELIV-DOCKER` |
| `DELIV-LABELS` | Issue con label `spec/draft` y transiciones `spec/*` | `CA-DELIV-LABELS` |
| `DELIV-DEPLOY` | Deploy aprobado por el usuario y verificado con `/health` | `CA-DELIV-DEPLOY` |
| `DELIV-ESCALATION` | Si se bloquea >3 días, se documenta en riesgos y se escala | `CA-DELIV-ESCALATION` |

---

## 3. Requerimientos

### 3.1 Requerimientos Funcionales (P0 - Obligatorios)

1. **REQ-001**: La casa debe poder declarar a qué **residencial** pertenece (opcional). El residencial es una entidad propia con `name`, `address` y `notes`; una casa pertenece a lo sumo a un residencial y un residencial agrupa N casas.
2. **REQ-002**: El formulario de casa debe incluir un selector de residencial con opción «Agregar» que abre un modal para crear el residencial sin salir de la casa. La casa debe poder quedar sin residencial.
3. **REQ-003**: El detalle de la casa debe mostrar el nombre del residencial cuando exista y habilitar un tab **Gastos comunes**; si no tiene residencial, el tab no aparece.
4. **REQ-004**: El tab Gastos comunes debe listar los gastos del residencial en cards con concepto, tipo, fecha, monto, moneda, estado (pagado/pendiente) y una marca de imputación («Esta casa» o «General del residencial»).
5. **REQ-005**: Debe permitirse crear un gasto común de un solo pago con concepto, tipo (`maintenance`, `security`, `cleaning`, `fee`, `other`), monto, moneda, fecha, notas, estado pagado y toggle «Imputar a esta casa».
6. **REQ-006**: Debe permitirse editar y eliminar un gasto común; el borrado usa `DeleteModal` con confirmación por palabra y es soft delete.
7. **REQ-007**: Marcar un gasto como pagado debe registrar la fecha de pago; desmarcarlo la limpia.
8. **REQ-008**: El tab debe mostrar totales por moneda del año seleccionado, separando pagado y pendiente, y un filtro por año y por tipo.
9. **REQ-009**: El backend debe rechazar con error accionable: residencial inexistente, casa que no pertenece a ese residencial, monto ≤ 0, moneda inexistente, concepto vacío y borrado de un residencial en uso.
10. **REQ-010**: Toda el alta/edición/borrado de gastos comunes y residenciales debe existir también en el servidor MCP (create/read/list/update/delete). Como la casa pasa a ser una entidad CRUD modificada, se cierra su cobertura MCP con `homes_get` y `homes_delete` (soft delete con `dry_run`).

### 3.2 Requerimientos Funcionales (P1 - Importantes)

1. **REQ-011**: Un servicio recurrente de una casa con residencial puede marcarse como **gasto común del residencial**. El servicio sigue en Servicios (facturas, ciclos, generación automática) y se muestra además en el tab Gastos comunes, sin duplicar datos.
2. **REQ-012**: El tab Gastos comunes debe listar los servicios recurrentes del residencial en una sección de solo lectura con enlace a sus facturas.
3. **REQ-013**: El tab Finanzas de la casa (`GET /api/rental/portfolio/homes/{id}/finances`, `HomeFinances`) debe incluir los gastos comunes **imputados a esa casa** como una categoría propia del breakdown y del detalle mensual. Los gastos «Generales del residencial» no se suman a una casa para evitar doble conteo. `rental_portfolio_summary` no cambia de contrato: su cálculo de resumen no incorpora gastos comunes en esta fase.

### 3.3 Requerimientos Funcionales (P2 - Deseables)

1. **REQ-014**: Prerrateo de un gasto general entre las casas del residencial (por partes iguales o porcentaje configurable).
2. **REQ-015**: Adjuntar comprobante/foto al gasto común reutilizando el almacenamiento de fotos de entidades.
3. **REQ-016**: Registrar automáticamente una transacción de presupuesto al marcar el gasto como pagado.

### 3.4 Requerimientos No Funcionales

- **Rendimiento**: el listado de gastos comunes resuelve con índices por `(residential_id, expense_date)` y no hace más de dos consultas por request; el tab no bloquea el resto del detalle.
- **Memoria**: el módulo no mantiene caché en proceso; el binario no suma dependencias.
- **Almacenamiento**: dos tablas nuevas y una columna nullable; el crecimiento esperado es de decenas a cientos de filas por año.
- **Seguridad**: todos los endpoints van detrás de `authMiddleware`; no se exponen datos de otras casas más allá del residencial compartido.
- **iHost**: sin jobs, sin cron nuevo y sin llamadas de red; el cálculo se hace on-demand.
- **Compatibilidad**: la migración es aditiva; las casas existentes quedan con `residential_id NULL` y el tab oculto.

---

## 4. Investigación y Decisiones Técnicas

### 4.1 Contexto investigado

- `internal/models/home.go` y `internal/storage/home.go`: la casa hoy tiene `name`, `address`, `sort_order`, `usage` y foto; no tiene agrupación.
- `internal/modules/home/` ya contiene módulos namespaced (`home.device`, `home.maintenance`, `home.workrequest`), patrón a seguir para `home.residential` (`ARCH-MODULES`).
- `internal/modules/realestate/portfolio/service.go` calcula el tab Finanzas de la casa a partir de servicios (facturas), mantenimientos y comisiones; es el punto donde sumar el nuevo breakdown.
- `services` ya resuelve recurrencia, ciclos, facturas, generación automática y compuerta MCP; duplicar ese motor para gastos comunes recurrentes sería costoso y riesgoso.
- `frontend/src/pages/HomeFormPage.tsx` y `ServiceFormPage.tsx` ya usan `Select` con `addOption` y modal de alta rápida; `HomeMaintenanceTab.tsx` es la referencia de tab con `CreateMenu`, `CardMenu` y `DeleteModal`.
- `docs/mcp/tools/impact.json` declara `internal/models/`, `migrations/` y `internal/api/routes.go` en `shared.affects_all`, por lo que este cambio marcará todas las tools en el gate (ver sección 6).

### 4.2 Opciones evaluadas

| Opción | Pros | Contras | Decisión |
|--------|------|---------|----------|
| A. `homes.is_residential` + `homes.residential_name` (texto) | Cambio mínimo; sin entidad nueva | Duplica el nombre en cada casa; no agrupa gastos compartidos; renombrar obliga a editar N casas | ❌ Rechazada |
| B. Entidad `residentials` + `homes.residential_id` | Agrupa N casas; un gasto común se registra una vez; permite crecer a prorrateo | Una tabla y dos endpoints más | ✅ Seleccionada |
| C. Entidad `residentials` + tabla puente N:M | Permite una casa en varios residenciales | El caso real es 1 casa → 1 residencial; complejidad innecesaria | ❌ Rechazada |
| D. Gastos comunes recurrentes con motor propio en `residential_expenses` | Todo el residencial en una sola tabla | Duplica facturas, ciclos, generación automática y compuerta MCP | ❌ Rechazada |
| E. Gastos comunes recurrentes como servicios etiquetados | Reutiliza motor y costos existentes; sin duplicar datos | Requiere columna y campo opcional en Servicios | ✅ Seleccionada (P1) |

### 4.3 Decisiones arquitectónicas (ADRs)

**ADR-001: Residencial como entidad, no como texto en la casa**
- **Contexto**: varias casas pueden compartir áreas comunes y un mismo gasto.
- **Decisión**: tabla `residentials` con soft delete y `homes.residential_id` nullable.
- **Consecuencias**: registrar una reparación de portón una sola vez; renombrar el residencial es una sola edición; el borrado debe bloquearse si está en uso.

**ADR-002: Gastos de un solo pago en `residential_expenses`; recurrentes en `services`**
- **Contexto**: el usuario pide gastos puntuales y también que la seguridad recurrente quede dentro de los costos de la casa.
- **Decisión**: los puntuales viven en `residential_expenses`; los recurrentes se marcan con `services.residential_id` y siguen usando el motor de Servicios.
- **Consecuencias**: una sola fuente de verdad por tipo de gasto; el tab mezcla ambas lecturas; no hay doble facturación.

**ADR-003: Módulo namespaced `home.residential`**
- **Contexto**: `ARCH-MODULES` aplica a módulos nuevos y ya existe el prefijo `home.*`.
- **Decisión**: `internal/modules/home/residential/` con `module.go`, `model.go`, `storage.go`, `service.go`, `handlers.go` y tests; registro en `internal/modules/all`.
- **Consecuencias**: aislamiento de SQL y capas; la integración con casas y portfolio se hace por interfaces inyectadas.

**ADR-004: Imputación opcional a una casa, sin prorrateo automático (P2)**
- **Contexto**: un gasto general del residencial no debe sumarse a todas las casas.
- **Decisión**: `home_id` opcional; si está vacío el gasto es «General del residencial» y no entra en las finanzas de ninguna casa.
- **Consecuencias**: cero doble conteo; el prorrateo queda como evolución.

---

## 5. Diseño Técnico

### 5.1 Diagrama de arquitectura

```
[HomeFormPage] --POST/PUT /api/homes--> [HomeService] --residential_id--> [HomeStorage]
      |                                        |
      |                                        +--valida--> [ResidentialLookup]
      |
[HomeShowPage] --tab Gastos comunes--> [HomeResidentialTab]
      |                                        |
      |                                        +--GET /api/residential-expenses--> [home.residential]
      |                                        +--GET /api/residentials/{id}/services--> [ServiceStorage]
      |
[HomeFinancesTab] <--GET /api/rental/portfolio/homes/{id}/finances-- [portfolio.Service] --ResidentialExpenseSource--> [home.residential]
```

### 5.2 Componentes

#### 5.2.1 Módulo `home.residential`
- **Responsabilidad**: CRUD de residenciales y de gastos comunes; lectura de servicios recurrentes etiquetados.
- **Interfaz**: `GET/POST /api/residentials`, `GET/PUT/DELETE /api/residentials/{id}`, `GET/POST /api/residential-expenses`, `GET/PUT/DELETE /api/residential-expenses/{id}`, `GET /api/residentials/{id}/services`.
- **Dependencias**: `*sql.DB`; interfaces `HomeLookup` (casa existe y su residencial) y `CurrencyLookup` provistas por servicios legacy.
- **Ubicación**: `internal/modules/home/residential/`.

#### 5.2.2 Integración con casas
- **Responsabilidad**: persistir y exponer `residential_id` en la casa.
- **Interfaz**: `Home` gana `residential_id` y `residential_name`; `POST/PUT /api/homes` aceptan `residential_id` (0/null limpia).
- **Dependencias**: `HomeService` recibe un `ResidentialLookup` para validar existencia.
- **Ubicación**: `internal/models/home.go`, `internal/storage/home.go`, `internal/services/home.go`, `internal/api/home_handlers.go`.

#### 5.2.3 Integración con Servicios (P1)
- **Responsabilidad**: etiquetar un servicio como gasto común del residencial.
- **Interfaz**: `Service` gana `residential_id`; `POST/PUT /api/services` lo aceptan; se valida que la casa del servicio pertenezca a ese residencial.
- **Dependencias**: `HomeService`/`ResidentialLookup`.
- **Ubicación**: `internal/models/service.go`, `internal/storage/service.go`, `internal/services/service.go`, `internal/api/service_handlers.go`, `frontend/src/pages/ServiceFormPage.tsx`.

#### 5.2.4 Integración con finanzas de la casa (P1)
- **Responsabilidad**: sumar los gastos imputados a la casa al tab Finanzas.
- **Interfaz**: `portfolio.Service` recibe `ResidentialExpenseSource` con `ExpensesByHome(ctx, homeID, from, to)`; el breakdown agrega `kind: "residential"` y los items `type: "residential"`.
- **Dependencias**: módulo `home.residential` inyectado en `main.go`.
- **Ubicación**: `internal/modules/realestate/portfolio/{service.go,model.go}`, `frontend/src/components/home/HomeFinancesTab.tsx`.

#### 5.2.5 Frontend
- **Responsabilidad**: configurar el residencial y operar los gastos comunes.
- **Interfaz**: `HomeFormPage` (Select + modal de alta), `HomeShowPage` (badge y tab condicional), `HomeResidentialTab` (listado, filtros, totales, `CreateMenu`, `CardMenu`, `DeleteModal`), `ResidentialExpenseModal` (alta/edición), `HomeFinancesTab` (breakdown P1).
- **Dependencias**: `Select`, `NumberInput`, `Toggle`, `Money`, `Tabs`, `EmptyCard`, `CreateMenu`, `CardMenu`, `DeleteModal`, i18n.
- **Ubicación**: `frontend/src/pages/`, `frontend/src/components/home/`.

### 5.3 Modelo de datos

```
Entidad: residentials
- id: INTEGER PK
- name: TEXT NOT NULL
- address: TEXT NOT NULL DEFAULT ''
- notes: TEXT NOT NULL DEFAULT ''
- active: BOOLEAN NOT NULL DEFAULT 1
- deleted_at: DATETIME NULL
- created_at / updated_at: DATETIME
- Relaciones: homes (1:N), residential_expenses (1:N)

Entidad: homes (columna nueva)
- residential_id: INTEGER NULL → residentials(id)
- Índice: idx_homes_residential (residential_id) WHERE deleted_at IS NULL

Entidad: residential_expenses
- id: INTEGER PK
- residential_id: INTEGER NOT NULL → residentials(id)
- home_id: INTEGER NULL → homes(id)   (imputación opcional)
- concept: TEXT NOT NULL
- kind: TEXT NOT NULL DEFAULT 'other' CHECK (kind IN ('maintenance','security','cleaning','fee','other'))
- amount: REAL NOT NULL CHECK (amount > 0)
- currency_id: INTEGER NOT NULL → currencies(id)
- expense_date: TEXT NOT NULL (YYYY-MM-DD)
- paid: BOOLEAN NOT NULL DEFAULT 0
- paid_at: DATETIME NULL
- notes: TEXT NOT NULL DEFAULT ''
- deleted_at: DATETIME NULL
- created_at / updated_at: DATETIME
- Índices: (residential_id, expense_date), (home_id, expense_date)

Entidad: services (columna nueva, P1)
- residential_id: INTEGER NULL → residentials(id)
- Índice: idx_services_residential (residential_id) WHERE deleted_at IS NULL
```

### 5.4 APIs / Contratos

#### Endpoint: `GET /api/residentials`
**Response 200**:
```json
[
  { "id": 1, "name": "Residencial Demo", "address": "Calle Demo 100", "notes": "", "active": true, "home_count": 2, "expense_count": 3 }
]
```

#### Endpoint: `POST /api/residentials`
**Request**:
```json
{ "name": "Residencial Demo", "address": "Calle Demo 100", "notes": "" }
```
**Response 201**: el residencial creado. **409** `residential_exists` si el nombre está duplicado.

#### Endpoint: `PUT /api/residentials/{id}` y `DELETE /api/residentials/{id}`
- `PUT` acepta `name`, `address`, `notes`, `active` con merge parcial.
- `DELETE` es soft delete; **409** `residential_in_use` si tiene casas o gastos no eliminados.

#### Endpoint: `GET /api/residential-expenses?residential_id=1&home_id=5&year=2026&kind=maintenance&paid=1`
**Response 200**:
```json
{
  "items": [
    {
      "id": 10,
      "residential_id": 1,
      "home_id": 5,
      "home_name": "Casa Demo",
      "concept": "Reparación de portón demo",
      "kind": "maintenance",
      "amount": 1000,
      "currency_id": 1,
      "currency_code": "NIO",
      "expense_date": "2026-11-15",
      "paid": true,
      "paid_at": "2026-11-16T10:00:00Z",
      "notes": ""
    }
  ],
  "totals": {
    "paid": [{ "currency": "NIO", "amount": 1000 }],
    "pending": []
  }
}
```

#### Endpoint: `POST /api/residential-expenses`
**Request**:
```json
{
  "residential_id": 1,
  "concept": "Reparación de portón demo",
  "kind": "maintenance",
  "amount": 1000,
  "currency_id": 1,
  "expense_date": "2026-11-15",
  "paid": false,
  "home_id": 5,
  "notes": ""
}
```
**Errores**: `422 residential_expense_invalid` (monto/fecha/concepto), `404 residential_not_found`, `422 home_not_in_residential`, `404 currency_not_found`.

#### Endpoint: `GET/PUT/DELETE /api/residential-expenses/{id}`
- `PUT` acepta merge parcial de todos los campos; `paid` cambia y fija/limpia `paid_at`.
- `DELETE` es soft delete y devuelve el gasto eliminado.

#### Endpoint: `GET /api/residentials/{id}/services` (P1)
**Response 200**:
```json
[
  { "id": 7, "name": "Seguridad Demo", "home_id": 5, "home_name": "Casa Demo", "frequency": "monthly", "suggested_amount": 500, "currency_id": 1, "active": true }
]
```

### 5.5 Dependencias

- **Internas**: `HomeService` (validación de residencial), `ServiceStorage` (servicios etiquetados), `portfolio.Service` (finanzas), `HomeStorage` (join del nombre), `CurrencyService` (validación de moneda).
- **Externas**: ninguna nueva; se usan `net/http`, `database/sql` y React/Tailwind existentes.

---

## 6. Impacto en tools MCP

> Obligatorio (`DELIV-MCP-IMPACT`). Verificado con `./scripts/check-mcp-impact.sh --check-map` y `--files` y validado por subagente (`DELIV-MCP-IMPACT-SUBAGENT`).

### 6.1 Veredicto

**Sí hay impacto MCP.** El cambio toca `internal/models/`, `migrations/`, `internal/api/routes.go` y `internal/storage/service.go`, todos declarados en `shared.affects_all`, por lo que el analizador marcará **todas las tools** del manifiesto. Funcionalmente cambian las tools de casas, servicios y búsqueda; se agregan **12 tools**: 10 para las dos entidades nuevas y 2 (`homes_get`, `homes_delete`) para cerrar la cobertura CRUD de `homes`, que deja de ser `support`. El catálogo pasa de 92 a 104 tools.

### 6.2 Tools con impacto funcional

| Tool | ¿Afectada? | Motivo / ruta de dependencia | Contrato |
|---|---|---|---|
| `homes_create` | **Sí — cambia** | Tool (`entities/homes.go`) → `POST /api/homes` → `HomeService.Create` → `HomeStorage.Create` → `homes.residential_id` | **Cambia**: input opcional `residential`/`residential_id`; salida agrega `residential_id`, `residential_name` |
| `homes_update` | **Sí — cambia** | Tool → `PUT /api/homes/{id}` → `HomeService.Update` → `HomeStorage.Update` | **Cambia**: permite asignar/limpiar el residencial con merge parcial; salida agrega los campos |
| `homes_get` | **Sí — nueva** | Tool → `GET /api/homes` (resuelve por ID o nombre) → `HomeService.GetByID` → `HomeStorage.GetByID` | **Nueva**: lectura de una casa con `residential_id`/`residential_name` |
| `homes_delete` | **Sí — nueva** | Tool → `GET /api/homes` (preview) + `DELETE /api/homes/{id}` → `HomeService.Delete` (soft delete + foto) | **Nueva**: `dry_run` default true |
| `entities_search` | **Sí — cambia** | Tool (`entities/search.go`) → `GET /api/homes` y `GET /api/services` | **Cambia**: casas devuelven `residential_id`/`residential_name`; servicios devuelven `residential_id` (P1); `entity` acepta `residential` |
| `services_create` | **Sí — cambia (P1)** | Tool (`entities/services.go`) → `POST /api/services` → `ServiceService.CreateWithPolicy` → `ServiceStorage.Create` → `services.residential_id` | **Cambia**: input opcional `residential`/`residential_id` validado contra la casa |
| `services_update` | **Sí — cambia (P1)** | Tool → `GET/PUT /api/services/{id}` → `ServiceService.UpdateWithPolicy` | **Cambia**: merge parcial del `residential_id` |
| `services_get` | **Sí — cambia (P1)** | Tool → `GET /api/services/{id}` → `scanService` | **Cambia**: salida agrega `residential_id` |
| `services_delete` | **Sí — cambia (P1)** | Tool → `GET /api/services/{id}` (preview) → `ServiceStorage` | **Cambia**: el preview incluye `residential_id`; sin cambio de flujo |
| `rental_portfolio_summary` | No funcional (dependencia de archivo) | Tool → `GET /api/rental/portfolio/summary` → `portfolio.Service.Summary`; la spec toca `portfolio/service.go`, pero el resumen **no** incorpora gastos comunes | Sin cambios de contrato |
| `rental_home_status` | No | Lee el estado de alquiler; no consume finanzas ni residenciales | Sin cambios |
| `pension_finance_summary` | No | Tool de pensión (SPEC-182); solo aparece por `shared.affects_all` | Sin cambios |
| `bills_list`, `bills_by_month`, `bills_summary`, `bills_projection`, `bills_generate`, `bills_pay` | No | Operan por `service_id`; `services.residential_id` es una columna extra que no altera el scan de facturas | Sin cambios de schema (verificar con tests) |
| `home_maintenance_*`, `home_work_request_*`, `home_work_request_attachment_*` | No | No leen residenciales; solo aparecen por `shared.affects_all` | Sin cambios |
| `residentials_create` | **Sí — nueva** | Tool → `POST /api/residentials` → módulo `home.residential` | **Nueva** |
| `residentials_get` | **Sí — nueva** | Tool → `GET /api/residentials/{id}` | **Nueva** |
| `residentials_list` | **Sí — nueva** | Tool → `GET /api/residentials` | **Nueva** |
| `residentials_update` | **Sí — nueva** | Tool → `PUT /api/residentials/{id}` | **Nueva** |
| `residentials_delete` | **Sí — nueva** | Tool → `DELETE /api/residentials/{id}` con `dry_run` | **Nueva** |
| `residential_expenses_create` | **Sí — nueva** | Tool → `POST /api/residential-expenses` | **Nueva** |
| `residential_expenses_get` | **Sí — nueva** | Tool → `GET /api/residential-expenses/{id}` | **Nueva** |
| `residential_expenses_list` | **Sí — nueva** | Tool → `GET /api/residential-expenses` | **Nueva** |
| `residential_expenses_update` | **Sí — nueva** | Tool → `PUT /api/residential-expenses/{id}` | **Nueva** |
| `residential_expenses_delete` | **Sí — nueva** | Tool → `DELETE /api/residential-expenses/{id}` con `dry_run` | **Nueva** |

### 6.3 Tools nombradas por el gate (todas las del manifiesto)

`bills_list`, `bills_generate`, `bills_pay`, `homes_create`, `homes_update`, `institutions_create`, `banks_create`, `services_create`, `entities_search`, `autos_list`, `autos_create`, `autos_update`, `autos_maintenance_register`, `autos_inspection_register`, `autos_insurance_register`, `auto_fuel_logs_list`, `auto_fuel_logs_create`, `auto_fuel_logs_update`, `auto_fuel_logs_delete`, `bank_accounts_search`, `bank_accounts_create`, `bank_accounts_update`, `credit_cards_search`, `credit_cards_create`, `credit_cards_update`, `pension_month_summary`, `pension_catalogs_list`, `rental_leases_list`, `rental_lease_get`, `rental_home_status`, `rental_portfolio_summary`, `debt_bills_list`, `debt_bills_pay`, `debt_bills_payment_reference_update`, `credit_card_statements_list`, `credit_card_statements_get`, `home_maintenance_list`, `home_maintenance_labor_register`, `home_maintenance_supplies_register`, `home_maintenance_create`, `home_maintenance_item_move`, `home_maintenance_get`, `home_maintenance_update`, `home_maintenance_item_update`, `home_maintenance_item_delete`, `autos_inspection_alerts`, `bills_by_month`, `bills_summary`, `bills_projection`, `services_get`, `automation_accounts_list`, `automation_runs_list`, `alerts_list`, `settings_status`, `budget_categories_list`, `budget_accounts_list`, `budget_transactions_create`, `budget_transactions_list`, `budget_month_view`, `home_work_request_list`, `home_work_request_get`, `home_work_request_create`, `home_work_request_update`, `home_work_request_convert`, `home_work_request_status`, `home_work_request_attachment_list`, `home_work_request_attachment_upload_link`, `home_work_request_attachment_add`, `home_work_request_attachment_delete`, `auto_rentals_create`, `auto_rentals_delete`, `auto_rentals_list`, `auto_rentals_update`, `autos_finance_summary`, `institutions_delete`, `institutions_update`, `services_delete`, `services_update`, `auto_inspections_list`, `auto_inspections_update`, `auto_inspections_delete`, `auto_inspections_ignore`, `budget_transactions_get`, `budget_transactions_update`, `budget_transactions_delete`, `pension_records_create`, `pension_records_list`, `pension_records_get`, `pension_records_update`, `pension_records_delete`, `pension_records_pay`, `pension_finance_summary`.

Las 12 tools nuevas también se nombran por el gate una vez declaradas en el manifiesto: `residentials_create`, `residentials_get`, `residentials_list`, `residentials_update`, `residentials_delete`, `residential_expenses_create`, `residential_expenses_get`, `residential_expenses_list`, `residential_expenses_update`, `residential_expenses_delete`, `homes_get`, `homes_delete`.

### 6.4 Cobertura CRUD

`DELIV-MCP-CRUD`: las dos entidades nuevas se declaran en `docs/mcp/tools/crud-coverage.json`, y `homes` pasa de `support` a `crud` porque la spec modifica la tabla.

| Entidad | Create | Read / List | Update | Delete |
|---|---|---|---|---|
| `residentials` | `residentials_create` | `residentials_get` / `residentials_list` | `residentials_update` | `residentials_delete` |
| `residential_expenses` | `residential_expenses_create` | `residential_expenses_get` / `residential_expenses_list` | `residential_expenses_update` | `residential_expenses_delete` |
| `homes` | `homes_create` | `homes_get` / `entities_search` | `homes_update` | `homes_delete` |

Migraciones por entidad: `residentials` → `0072_residentials`; `homes` → `0067_entity_photos` + `0072_residentials`; `residential_expenses` → `0073_residential_expenses`; `services` → `0064_services_scope_institutions_scope` + `0074_services_residential_id`. El parser de `scripts/mcp-crud` normaliza tablas de rebuild y exige que toda migración staged que cree o altere una tabla figure en su entidad.

### 6.5 Manifiesto, contrato y documentación

- **Manifest** (`docs/mcp/tools/impact.json`): agregar las 12 tools nuevas con `docs`, `entrypoints`, `dependencies`, `endpoints` y `tests`; ampliar `homes_create`/`homes_update`/`entities_search`/`services_create`/`services_update`/`services_get`/`services_delete`/`rental_portfolio_summary` con las dependencias y endpoints nuevos (`internal/modules/home/residential/`, `/api/residentials...`, `/api/residential-expenses...`).
- **Contrato** (`docs/mcp/tools/contracts.json`): regenerar con `go test ./internal/mcp/tools/all -run TestToolContracts -update-contracts` y revisar el diff de los contratos modificados y los 12 nuevos.
- **DTOs MCP**: `internal/mcp/api/types.go` (`Home.ResidentialID`, `Home.ResidentialName`, `Service.ResidentialID`), `internal/mcp/api/entities.go` (`Residential*Request`, `HomeCreateRequest`/`HomeUpdateRequest` con `residential_id`), y el cliente HTTP para los endpoints nuevos.
- **Registro**: `internal/mcp/tools/all/register.go` registra el paquete `residential`; `contract_test.go` amplía el fake de `api.FullAPI` con los métodos nuevos.
- **Documentación** (`docs/mcp/`): nueva página `docs/mcp/tools/residential.md`, actualización de `entities.md` (casas y servicios), `rental.md` (nota de finanzas), `docs/mcp/tools/README.md` y `docs/mcp/tools/impact.md` (catálogo: 92 → 104 tools; 40 lectura / 52 escritura → 45 lectura / 59 escritura), `docs/mcp/security.md` (nuevas tools de escritura con `dry_run`) y `docs/mcp/README.md`. Se delega la redacción a un subagente (`DELIV-MCP-DOCS-SUBAGENT`).
- **Tests**: `go test ./internal/mcp/...` (incluye `TestToolContracts` y el fake de contrato), `go test ./internal/api -run TestMCPBackendContract` con casa + residencial + gasto sintético, `internal/mcp/tools/residential/*_test.go`, `internal/mcp/tools/entities/{tools,search}_test.go`, `internal/api/residential_handlers_test.go`, `internal/modules/home/residential/*_test.go` y `internal/modules/realestate/portfolio/service_test.go` con fixtures sintéticos.

**Validación subagente**: `general` — sesión `ses_dc60a9394ffepjPXDU3ZutvLL5` — veredicto: sí hay impacto MCP, magnitud alta. Marca las 91 tools por `shared.affects_all`; 28 tienen dependencia real y 9 cambian comportamiento o contrato (`homes_create`, `homes_update`, `entities_search`, `services_create`, `services_update`, `services_get`, `services_delete`, `rental_portfolio_summary` solo por dependencia de archivo). Recomienda 12 tools nuevas (10 de las entidades nuevas + `homes_get`/`homes_delete` para cerrar el CRUD de `homes`), actualizar manifiesto, golden, `crud-coverage.json` y documentación, y anotar que el tab Finanzas usa `GET /api/rental/portfolio/homes/{id}/finances`, que no está expuesto por MCP.

---

## 7. Criterios de Aceptación

> IDs canónicos por dominio (`CA-<PREFIJO>-<NOMBRE>`) para auditoría con grep.

### 7.1 Funcionales

- [x] CA-RES-01: Dado el formulario de una casa, cuando se elige un residencial existente o se crea uno nuevo desde «Agregar», entonces la casa guarda `residential_id` y el detalle muestra el nombre.
- [x] CA-RES-02: Dada una casa sin residencial, cuando se abre su detalle, entonces el tab Gastos comunes no aparece; al asignarle un residencial, el tab aparece sin recargar la página.
- [x] CA-RES-03: Dado el tab Gastos comunes, cuando se crea un gasto con concepto, tipo, monto, moneda, fecha y «Imputar a esta casa» activo, entonces se lista como «Esta casa» y los totales del año se actualizan.
- [x] CA-RES-04: Dado un gasto común, cuando se edita o se elimina con la palabra de confirmación, entonces los cambios se reflejan y el borrado es soft delete.
- [x] CA-RES-05: Dado un gasto pendiente, cuando se activa «Pagado», entonces se guarda `paid_at`; al desactivarlo, `paid_at` vuelve a `NULL`.
- [x] CA-RES-06: Dado un residencial con casas o gastos, cuando se intenta eliminar, entonces el backend responde 409 `residential_in_use` y la UI muestra el error.
- [x] CA-RES-07: Dado un gasto con `home_id` de otra casa, cuando se intenta crear/editar, entonces el backend responde 422 `home_not_in_residential`.
- [x] CA-RES-08: Dado un gasto «General del residencial» (`home_id NULL`), cuando se revisan las finanzas de una casa, entonces no se suma a ninguna casa.
- [x] CA-RES-09 (P1): Dado un servicio de una casa con residencial marcado como gasto común, entonces aparece en la sección de servicios del tab y sigue contando en las finanzas de la casa.
- [x] CA-RES-10 (P1): Dado el tab Finanzas con gastos comunes imputados, entonces el breakdown muestra la categoría `residential` y el detalle enlaza al tab Gastos comunes.
- [x] CA-RES-11: Dadas las 12 tools MCP nuevas, cuando se ejecutan create/get/list/update/delete (con `dry_run` en escrituras), entonces respetan las mismas validaciones que la API y devuelven errores accionables.
- [x] CA-RES-12: Dada una casa con residencial, cuando se ejecuta `homes_get`, entonces devuelve `residential_id`/`residential_name`; `homes_delete` con `dry_run=false` hace soft delete y quita la foto.

### 7.2 Reglas de UI/UX

- [x] CA-UI-SELECT: Los selectores de residencial, moneda, tipo y año usan `Select`; no hay `<select>` nativo.
- [x] CA-UI-SELECT-ADD: La opción de alta del selector muestra `app.add` con ícono plus; el modal se titula «Nuevo residencial».
- [x] CA-UI-NUMBER-INPUT: El monto usa `NumberInput`; permite vacío mientras se edita y no produce `01`.
- [x] CA-UI-TOGGLE: «Pagado» e «Imputar a esta casa» usan `Toggle` con etiqueta accesible.
- [x] CA-UI-INPUT-TOKENS: Inputs y textarea usan tokens del tema.
- [x] CA-UI-DARKMODE: Formulario, tab y badges se verificaron en darkmode.
- [x] CA-UI-LIST-PATTERN: El tab usa cards con `CardMenu` y `EmptyCard`.
- [x] CA-UI-CREATE-MENU: El alta se dispara desde `CreateMenu`; no hay botón «Crear» ni «+» en el header ni en el estado vacío.
- [x] CA-UI-EDIT-LABEL: La acción de edición dice «Editar» (`app.edit`).
- [x] CA-UI-TABS: El tab se integra con `Tabs` y respeta el orden del tab bar.
- [x] CA-UI-I18N: Todas las claves existen en `es.json` y `en.json`; `npm run check:i18n` pasa.
- [x] CA-UX-MODAL: El modal no cierra por click fuera, el overlay bloquea y hay cierre visible en todos los estados.
- [x] CA-UX-MODAL-CONFIRM: `DeleteModal` enfoca el input y acepta Enter con la palabra válida.
- [x] CA-UX-DETAIL-ACTIONS: Editar/Eliminar del gasto están en el `CardMenu`, no como íconos sueltos.
- [x] CA-UX-PREREQ: Sin residencial no se puede crear un gasto común; backend y frontend lo validan.
- [x] CA-UX-EMPTY: Sin gastos se muestra `EmptyCard` explicativo.
- [x] CA-UX-LOADING: El tab muestra carga y deshabilita acciones mientras guarda.
- [x] CA-UX-FEEDBACK: Alta/edición/borrado/pago muestran toast de éxito o error.
- [x] CA-UX-FORMS: Un solo Guardar y un Cancelar; obligatorios marcados y validados.

### 7.3 Datos y seguridad

- [x] CA-DATA-MIGRATIONS: Las migraciones 0072/0073/0074 tienen `down` reversible y se probaron sobre copia en `/tmp`.
- [x] CA-DATA-NO-DROP: No se borra ni reemplaza `data/app.db`.
- [x] CA-DATA-PRODCOPY: La validación con datos se hizo sobre copia de producción en `/tmp` y se borró al terminar.
- [x] CA-SEC-NO-PII: Spec, tests y ejemplos usan «Residencial Demo» y montos ficticios; sin PII.
- [x] CA-SEC-SYNTHETIC: Fixtures con datos `demo-*`.
- [x] CA-TEST-MCP-CONTRACT: `TestToolContracts` y `TestMCPBackendContract` verdes; golden revisado.
- [x] CA-DELIV-MCP-CRUD: `crud-coverage.json` declara ambas entidades y `./scripts/check-mcp-crud-coverage.sh --staged` pasa.

### 7.4 Testing

- **Unit tests**: validaciones del módulo `home.residential` (nombre duplicado, monto, fecha, casa de otro residencial, borrado en uso), `HomeService` con residencial y `portfolio` con breakdown `residential`.
- **Integration tests**: `internal/api/residential_handlers_test.go` con router real y auth; `TestMCPBackendContract` con una casa con residencial y un gasto común.
- **E2E manual**: casa sin residencial → asignar → crear gasto → editar → pagar → borrar → intentar borrar residencial en uso.
- **Performance**: verificar que el detalle de casa sigue respondiendo en <300 ms en el iHost con cientos de gastos.

---

## 8. Plan de Implementación

### 8.1 Fases

| Fase | Descripción | Estimación | Dependencias |
|------|-------------|------------|--------------|
| 1 | Migraciones 0072/0073/0074 y modelos `Residential`, `ResidentialExpense`, campos en `Home`/`Service` | 0.5 día | Ninguna |
| 2 | Módulo `home.residential`: storage, service, handlers, validaciones y tests | 1 día | Fase 1 |
| 3 | Integración con casas (modelo/storage/service/handlers) y validación de residencial | 0.5 día | Fase 1 |
| 4 | Frontend: Select + modal en `HomeFormPage`, badge y tab condicional en `HomeShowPage`, `HomeResidentialTab`, `ResidentialExpenseModal`, i18n | 1.5 días | Fase 2, 3 |
| 5 | Tools MCP de `residentials` y `residential_expenses`, contrato y documentación | 1 día | Fase 2 |
| 6 (P1) | `services.residential_id`, toggle en Servicios y sección de recurrentes en el tab | 1 día | Fase 2, 3 |
| 7 (P1) | Breakdown `residential` en finanzas de la casa | 0.5 día | Fase 6 |
| 8 | QA local, copia de producción, checklist y release | 1 día | Todas |

### 8.2 Milestones

1. **MVP (P0)**: configuración de residencial, tab Gastos comunes, CRUD de gastos puntuales y tools MCP.
2. **V1.0 (P1)**: servicios recurrentes etiquetados y breakdown en finanzas.
3. **V1.1 (P2)**: prorrateo, comprobantes y transacción de presupuesto.

---

## 9. Riesgos y Mitigaciones

| Riesgo | Probabilidad | Impacto | Mitigación |
|--------|--------------|---------|------------|
| El gate MCP marca todas las tools por `shared.affects_all` | Alta | Medio | Se nombran todas en 6.3 y se corre `--staged --gate` antes del commit |
| Doble conteo de gastos compartidos en varias casas | Media | Alto | `home_id` único opcional; los generales no entran en finanzas de casas |
| Borrar un residencial con datos deja huérfanos | Media | Alto | Soft delete + 409 `residential_in_use` + FKs |
| Migración sobre DB de producción con datos | Baja | Alto | Migración aditiva y nullable; probar sobre copia en `/tmp`; backup previo |
| Cambio en `services` rompe facturas/ciclos | Media | Alto | Columna nullable, tests de contrato y de facturas; P1 separado del MVP |
| Crecimiento del tab con muchos años | Baja | Bajo | Filtros por año/tipo e índices por fecha |
| Duplicar el motor de recurrencia | Baja | Medio | Los recurrentes reutilizan `services` (ADR-002) |

---

## 10. Notas y Referencias

- Reglas aplicadas: `docs/rules/{10-architecture,20-ui,30-ux,40-data,50-security,60-testing,70-delivery}.md`.
- Precedentes: SPEC-143 (uso de casa), SPEC-167 (ámbito de servicios y MCP), SPEC-135 (detalle de solo lectura y toggles), SPEC-140 (Select/NumberInput/PhoneInput), SPEC-153 (impacto MCP).
- Referencias de UI: `frontend/src/pages/HomeFormPage.tsx`, `frontend/src/pages/ServiceFormPage.tsx`, `frontend/src/components/home/HomeMaintenanceTab.tsx`, `frontend/src/components/home/HomeFinancesTab.tsx`.
- Referencias de backend: `internal/modules/home/device/` (patrón de módulo), `internal/modules/realestate/portfolio/service.go` (finanzas), `internal/services/home.go`.
- El acceso al iHost se documenta en `docs/ssh-ihost-access.md`.

---

## 11. Historial de Cambios

| Fecha | Autor | Descripción |
|-------|-------|-------------|
| 2026-12-02 | opencode | Creación inicial de la especificación (SPEC-180) a partir del pedido de gastos comunes de residencial. ID calculado desde `docs/specs/SPEC-*.md` e issues (máximo 179). Impacto MCP en análisis con subagente `general` |
| 2026-12-02 | opencode | **Released** sin `release.sh` por instrucción del usuario: merge `1a130365` a `main`, contrato MCP regenerado (104 tools), docs y tracker actualizados, issue #184 cerrado, worktree y rama limpiados |
