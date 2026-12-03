---
title: "Finanzas de pensión: dashboard de gastos por categoría, mes e hijo"
id: "SPEC-182"
status: "released"
author: "opencode"
created: "2026-12-02"
updated: "2026-12-02"
github_issue: 185
release: "2026-12-02 — app v0.5.37, MCP mcp-v0.6.13"
---

# Finanzas de pensión: dashboard de gastos por categoría, mes e hijo

**ID**: SPEC-182<br>
**Estado**: released<br>
**Autor**: opencode<br>
**Creado**: 2026-12-02<br>
**Actualizado**: 2026-12-02<br>
**Release**: 2026-12-02 — app `v0.5.37` (workflow `47042307137`), MCP `mcp-v0.6.13` (workflow `47042310578`), merge `8b9c19ab`, bump `899bd253`, issue #185 cerrado

---

## 1. Resumen Ejecutivo

El módulo de Pensión Alimenticia ya registra cada gasto mensual (colegiatura, transporte, matrícula, libros, seguro, actividades y útiles) y permite pagarlo. Pero no existe una vista consolidada: para responder “cuánto gasté este año”, “en qué categoría se va el dinero” o “cómo viene la evolución”, el usuario debe entrar mes por mes a **Registros mensuales** y sumar mentalmente. Tampoco hay una tool MCP que exponga esa información agregada: `pension_month_summary` y `pension_records_list` trabajan sobre un único período.

Esta spec agrega una página **Finanzas** dentro de Pensión, con un dashboard mobile-first que muestra el estado del mes, la evolución de 12 meses, el desglose por categoría y por hijo, y un detalle filtrable que enlaza a Registros. Agrega además el endpoint de agregación `GET /api/pension/finance/summary` y la tool MCP de solo lectura `pension_finance_summary`, para que un agente pueda consultar la misma información sin hacer N llamadas.

El cambio no altera el esquema de `support_records` ni de `pension_categories` (sin migraciones) y no incorpora librerías de gráficos: reutiliza los componentes SVG propios y los tokens del tema, respetando las restricciones del iHost (ARM64, RAM limitada). El backend resuelve toda la agregación en una sola consulta agrupada y separa siempre los totales por moneda para no sumar córdobas con dólares.

---

## 2. Cumplimiento de reglas

Reglas aplicables según `docs/rules/00-index.md`. La spec toca frontend, backend, API y MCP; no toca la base de datos ni rutas de detalle nuevas.

| Regla | Cómo la cumple la spec | Criterio |
|---|---|---|
| `ARCH-STACK` | Solo Go stdlib, React + Tailwind + Vite y los componentes existentes; sin librería de charts | `CA-ARCH-STACK` |
| `ARCH-FOLDERS` | Página en `frontend/src/pages/`; handler en `internal/api/`; servicio en `internal/services/`; storage en `internal/storage/`; tool en `internal/mcp/tools/pension/` | `CA-ARCH-FOLDERS` |
| `ARCH-LAYERS` | handler → servicio → storage; el MCP solo llama al endpoint HTTP, sin SQL | `CA-ARCH-LAYERS` |
| `ARCH-MODULES` | `N/A`: no se crea módulo nuevo; Pensión sigue en las carpetas legacy existentes | — |
| `ARCH-MCP-TOOLS-MAP` | La tool nueva se registra con `mcp.AddTool` y nombre literal; se declara en `docs/mcp/tools/impact.json` | `CA-ARCH-MCP-TOOLS-MAP` |
| `ARCH-GO` | `gofmt`, nombres en inglés en código, errores explícitos y `toolkit.ToolError` | `CA-ARCH-GO` |
| `ARCH-IHOST` | Una sola consulta agrupada, sin cachés ni procesos auxiliares; respuesta acotada y SVG propio | `CA-ARCH-IHOST` |
| `ARCH-CONFIG` | `N/A`: no cambia `opencode.json` ni la carga de reglas | — |
| `UI-SELECT` | Filtros de hijo y categoría con `Select` searchable; sin `<select>` nativo | `CA-UI-SELECT` |
| `UI-SELECT-ADD` | `N/A`: los filtros no crean entidades | — |
| `UI-NUMBER-INPUT` | `N/A`: la página no tiene campos numéricos editables | — |
| `UI-PHONE-INPUT` | `N/A`: no hay teléfonos | — |
| `UI-INPUT-TOKENS` | Filtros y controles con `bg-card`, `text-text` y tokens del tema | `CA-UI-INPUT-TOKENS` |
| `UI-DARKMODE` | Dashboard y gráficos verificados en darkmode, con colores desde tokens | `CA-UI-DARKMODE` |
| `UI-TOGGLE` | `N/A`: no hay booleanos persistidos | — |
| `UI-LIST-PATTERN` | El detalle usa cards con `CardMenu`; estado vacío con `EmptyCard`; sin formularios inline | `CA-UI-LIST-PATTERN` |
| `UI-CREATE-MENU` | `N/A`: la página es analítica y no crea registros; el alta vive en Registros | — |
| `UI-EDIT-LABEL` | `N/A`: no agrega acciones de edición propias | — |
| `UI-TABS` | `N/A`: no agrega tabs; es un ítem del sidebar de Pensión | — |
| `UI-I18N` | Claves nuevas en `frontend/public/i18n/{es,en}.json` con paridad es/en | `CA-UI-I18N` |
| `UI-STYLE` | Cards iOS (`rounded-ios`, `shadow-ios`), sidebar y header sticky existentes | `CA-UI-STYLE` |
| `UI-GUARDRAIL` | `check:ui` pasa; la página no usa `<select>` ni checkboxes nativos | `CA-UI-GUARDRAIL` |
| `UX-BACK` | `N/A`: `/pension/finanzas` es un listado raíz del sidebar; conserva la hamburguesa | — |
| `UX-MODAL` | `N/A`: la página no abre modales | — |
| `UX-MODAL-CONFIRM` | `N/A`: no hay confirmaciones por palabra | — |
| `UX-DETAIL-ACTIONS` | `N/A`: no hay página de detalle de una entidad | — |
| `UX-DETAIL-READONLY` | La vista es de solo lectura; editar/pagar navega a Registros | `CA-UX-DETAIL-READONLY` |
| `UX-PREREQ` | Si no hay hijos o categorías, `EmptyCard` con CTA a la sección correspondiente, validado también por el backend (404/400 accionable) | `CA-UX-PREREQ` |
| `UX-EMPTY` | Mes sin registros y filtros sin resultados muestran `EmptyCard` explicativo, no ceros | `CA-UX-EMPTY` |
| `UX-LOADING` | Skeletons por sección, sin salto de layout | `CA-UX-LOADING` |
| `UX-FEEDBACK` | Error inline con reintento; chip de “desactualizado” si falla un refresh | `CA-UX-FEEDBACK` |
| `UX-FORMS` | `N/A`: no hay formularios | — |
| `DATA-SQLITE` | `N/A`: no cambia la configuración de SQLite | — |
| `DATA-MIGRATIONS` | `N/A`: sin migraciones; solo lectura del esquema existente | `CA-DATA-MIGRATIONS` |
| `DATA-NO-DROP` | `N/A`: no se toca `data/app.db` | — |
| `DATA-PRODCOPY` | Las pruebas con datos dependientes se corren contra copia de producción en `/tmp` | `CA-DATA-PRODCOPY` |
| `DATA-PROTECTED-SCHEMA` | `N/A`: no se toca `debts` / `debt_bills` | — |
| `DATA-PROD-WRITE` | `N/A`: la feature solo lee; ninguna prueba escribe en producción | — |
| `DATA-SSH` | `N/A`: no se accede al iHost | — |
| `SEC-NO-PII` | La respuesta agregada omite `payment_reference`, `evidence_notes`, `proof_file_name` y montos individuales | `CA-SEC-NO-PII` |
| `SEC-SYNTHETIC` | Ejemplos y fixtures con `Hijo Demo`, `Colegio Demo`, `demo-account-001` | `CA-SEC-SYNTHETIC` |
| `SEC-COMMIT` | `git diff --cached` revisado; sin DBs, PDFs ni exports | `CA-SEC-COMMIT` |
| `SEC-HOOKS` | Hooks instalados; sin `--no-verify` | `CA-SEC-HOOKS` |
| `SEC-INCIDENT` | Si un monto real se filtra en logs o capturas, se trata como incidente | `CA-SEC-INCIDENT` |
| `TEST-LOCAL` | Build, tests de Go y guardrails de frontend antes de commit | `CA-TEST-LOCAL` |
| `TEST-MCP-CONTRACT` | Regenerar `contracts.json` de forma intencional y correr los tests de contrato | `CA-TEST-MCP-CONTRACT` |
| `TEST-SERVER` | Verificar `/health` antes de avisar al usuario | `CA-TEST-SERVER` |
| `TEST-KILLALL` | `N/A`: no se matan procesos | — |
| `TEST-TESTUSER` | Usuario de prueba para validar el endpoint protegido | `CA-TEST-TESTUSER` |
| `TEST-USER-FLOW` | Pedir confirmación manual antes de cerrar la spec | `CA-TEST-USER-FLOW` |
| `TEST-CHECKLIST` | Checklist pre-release completo | `CA-TEST-CHECKLIST` |
| `DELIV-WORKTREE` | Trabajo en `../p40la-ihost-spec-182`, rama `feature/SPEC-182` | `CA-DELIV-WORKTREE` |
| `DELIV-CONFIRM` | Merge y push solo con confirmación explícita | `CA-DELIV-CONFIRM` |
| `DELIV-COMMIT` | Commits con prefijo `SPEC-182:` | `CA-DELIV-COMMIT` |
| `DELIV-MCP-IMPACT` | Sección de impacto completa, `check-mcp-impact.sh` y gate verdes | `CA-DELIV-MCP-IMPACT` |
| `DELIV-MCP-IMPACT-SUBAGENT` | Validación delegada a subagente con sesión registrada | `CA-DELIV-MCP-IMPACT-SUBAGENT` |
| `DELIV-MCP-DOCS` | `docs/mcp/` actualizado en el mismo commit que la tool | `CA-DELIV-MCP-DOCS` |
| `DELIV-MCP-DOCS-SUBAGENT` | Documentación MCP delegada a un subagente | `CA-DELIV-MCP-DOCS-SUBAGENT` |
| `DELIV-MCP-CRUD` | `### Cobertura CRUD`: sin entidades CRUD nuevas; `support_records` no cambia | `CA-DELIV-MCP-CRUD` |
| `DELIV-DOCKER` | `N/A`: la spec no cambia la imagen ni el deploy | — |
| `DELIV-LABELS` | Issue con `spec/draft` y transiciones con labels válidos | `CA-DELIV-LABELS` |
| `DELIV-DEPLOY` | `N/A`: no hay deploy en esta spec | — |
| `DELIV-ESCALATION` | `N/A`: la spec no queda bloqueada > 3 días al momento de creación | — |

---

## 3. Requerimientos

### 3.1 Requerimientos Funcionales (P0 - Obligatorios)

1. **REQ-001 — Entrada “Finanzas” en Pensión.** Agregar la ruta `/pension/finanzas` y el ítem “Finanzas” en el sidebar de Pensión (ícono `chart`), sin flecha atrás.
2. **REQ-002 — Selector de período.** Un único stepper de mes (`‹ Diciembre 2026 ›`) que ancla la tendencia de 12 meses y el detalle. Persistir `year` y `month` en `searchParams`.
3. **REQ-003 — Filtros globales.** Filtros de hijo y categoría con `Select` searchable (opción “Todos/Todas”); afectan a todas las secciones. Chips de filtros activos con “Limpiar”.
4. **REQ-004 — KPIs del mes.** Mostrar registrado, pagado (monto y %), pendiente y atrasado (pendiente de meses anteriores al seleccionado). El monto “registrado” es la **parte que corresponde registrar** (`support_records.amount`), no el gasto bruto del concepto; la UI lo rotula “Parte registrada”. El gasto bruto (`amount * 100 / share_percent`) es P1.
5. **REQ-005 — Barra de estado del mes.** Barra segmentada pagado / pendiente sobre el total registrado, con etiquetas y valores; los estados se distinguen por ícono + texto, no solo por color.
6. **REQ-006 — Tendencia de 12 meses.** Barras apiladas pagado/pendiente por mes, con línea de promedio; el mes seleccionado resaltado. Tap/click en un mes cambia el período.
7. **REQ-007 — Desglose por categoría.** Donut con top 5 + “Otros” (centro con total) y lista rankeada con monto, porcentaje y barra proporcional. Tap/click filtra el detalle por categoría.
8. **REQ-008 — Desglose por hijo.** Card por hijo con total del mes, % pagado y categoría principal. Tap/click filtra por hijo.
9. **REQ-009 — Detalle filtrable.** Lista de registros del mes seleccionado (cards con `CardMenu`), filtro de estado dentro del detalle (`pending`, `paid`, `rejected`) y enlace “Ver todo en Registros” con los filtros aplicados en la URL.
10. **REQ-010 — Monedas separadas.** Nunca sumar monedas distintas: los KPIs, la tendencia y los desgloses se agrupan por moneda y muestran una nota cuando hay más de una.
11. **REQ-011 — Endpoint de agregación.** `GET /api/pension/finance/summary` autenticado, con rango `from`/`to`, filtros `child_id`, `category_id`, `status`, `include_series`.
12. **REQ-012 — Tool MCP de lectura.** `pension_finance_summary` con los mismos filtros y salida agregada por moneda.
13. **REQ-013 — Estados vacíos, carga y error.** Skeletons por sección; `EmptyCard` para “sin hijos”, “sin categorías”, “mes sin registros” y “filtros sin resultados”; error inline con reintento.
14. **REQ-014 — i18n y darkmode.** Todas las cadenas en `es`/`en` y verificación visual en darkmode.

### 3.2 Requerimientos Funcionales (P1 - Importantes)

1. **REQ-015 — Esperado vs registrado.** Usar `child_support_configs` para mostrar el monto esperado por hijo/categoría y el “no registrado” del mes.
2. **REQ-021 — Gasto bruto del concepto.** Mostrar, como métrica secundaria y con etiqueta clara, el gasto bruto (`amount * 100 / share_percent`) frente a la parte registrada, para conciliar contra la factura del colegio.
2. **REQ-016 — Comparación año contra año.** Δ % contra el mismo mes del año anterior en la lista de categorías.
3. **REQ-017 — Promedio 12 meses** y **% del salario** del mes (usando `salary_payments`) como métricas secundarias.
4. **REQ-018 — Proyección anual estimada** solo con ≥3 meses de datos, etiquetada como estimación.

### 3.3 Requerimientos Funcionales (P2 - Deseables)

1. **REQ-019 — Heatmap categoría × 6 meses** colapsable, desktop-first.
2. **REQ-020 — Exportar el resumen del rango** a CSV (sin PII) desde la página.

### 3.4 Requerimientos No Funcionales

- **Rendimiento**: una sola consulta SQL agrupada por rango (≤ 60 meses); respuesta ≤ 1 MiB; sin N+1.
- **Memoria**: sin librerías de charts; SVG/CSS propio; sin caché en memoria.
- **Seguridad**: endpoint autenticado; la respuesta agregada no incluye referencias de pago, notas de evidencia ni comprobantes.
- **iHost**: mismo binario Go; cero dependencias nuevas; sin archivos temporales.
- **Accesibilidad**: contraste ≥ 3:1 en gráficos y ≥ 4.5:1 en texto; drill-down operable por teclado; tooltips por foco y tap; resumen textual por gráfico.

---

## 4. Investigación y Decisiones Técnicas

### 4.1 Contexto investigado

Se delegó la investigación de UI/UX a un subagente (`general`) con foco en dashboards de finanzas personales, mobile-first, accesibilidad y restricciones de iHost. Hallazgos principales:

- Un dashboard debe responder en menos de 5 segundos: cuánto corresponde, cuánto está pagado/pendiente y cómo evoluciona. La lista completa es detalle bajo demanda.
- Los gastos escolares son estacionales (matrícula, útiles, libros): la comparación año contra año es más útil que mes contra mes.
- Un solo control de fecha evita contradicciones; los filtros deben afectar toda la página.
- Los estados deben comunicarse con ícono + texto, no solo color.
- Donut con máximo 5–6 porciones + lista rankeada; las angulaciones se comparan mal sin números.
- En gastos, superar lo esperado es una alerta (warning/danger), nunca verde.
- No rellenar meses sin datos con cero: usar huecos o “sin datos”.

Fuentes consultadas:
- NN/g — *Dashboards: Making Charts and Graphs Easier to Understand*: https://www.nngroup.com/articles/dashboards-preattentive/
- NN/g — *Designing Empty States in Complex Applications*: https://www.nngroup.com/articles/empty-state-interface-design/
- Observable — *Seven essential tips for designing better dashboards*: https://old.observablehq.com/blog/seven-ways-design-better-dashboards
- Smashing Magazine — *How Accessibility Standards Can Empower Better Chart Visual Design*: https://www.smashingmagazine.com/2024/02/accessibility-standards-empower-better-chart-visual-design/
- Fizz Studio — *Accessible Data Visualization Style Guide*: https://fizzstudio.github.io/dataviz-style-guide/
- USWDS — *Data visualizations*: https://designsystem.digital.gov/components/data-visualizations/
- Kinetico — *Fintech UX Design: Making Dense Financial Data Usable*: https://www.kinetico.agency/blog/fintech-dashboards
- Metabase — *Budget vs. Actuals Dashboard*: https://www.metabase.com/dashboards/budget-vs-actuals

### 4.2 Opciones evaluadas

| Opción | Pros | Contras | Decisión |
|---|---|---|---|
| A. Dashboard de tarjetas + donut + tendencia | Responde “¿cómo voy?” de un vistazo; reutiliza componentes; mobile-first | Requiere endpoint agregado; riesgo de duplicar Registros | ✅ Seleccionada |
| B. Lista analítica con filtros + resumen compacto | Precisa y fácil de auditar | No muestra evolución; mucho scroll en móvil | ❌ Solo como detalle inferior |
| C. Calendario/heatmap como vista principal | Bueno para estacionalidad | Tercer modelo mental; costoso en móvil | ❌ P2, colapsable |

### 4.3 Decisiones arquitectónicas (ADRs)

**ADR-001 — Endpoint de agregación nuevo, sin tocar `GET /api/pension/records`.**
- **Contexto**: `pension_month_summary` y `pension_records_list` dependen de `GET /api/pension/records`; modificarlo para aceptar rangos rompería el contrato y la detección de duplicados.
- **Decisión**: crear `GET /api/pension/finance/summary` con handler, servicio y storage nuevos.
- **Consecuencias**: menor riesgo de regresión; una consulta agrupada; el MCP usa `ReadAPI.ReadJSON` sin ampliar `PensionAPI`.

**ADR-002 — Agregar en Go sobre filas agrupadas por SQL.**
- **Contexto**: se necesitan cinco cortes (totales, categoría, hijo, estado, mes) sobre el mismo conjunto.
- **Decisión**: una consulta `GROUP BY year, month, child_id, pension_category_id, currency, status` con `SUM(amount)` y `COUNT(*)`; el servicio agrega en memoria.
- **Consecuencias**: una sola ida a SQLite; volumen máximo acotado (60 meses); código de agregación testeable.

**ADR-003 — Moneda como dimensión obligatoria.**
- **Contexto**: hay registros en NIO y USD; sumarlos es incorrecto.
- **Decisión**: todas las salidas son arreglos por moneda; la UI muestra una nota si hay más de una.
- **Consecuencias**: contratos más explícitos; la UI no necesita convertir.

**ADR-004 — Finanzas analiza; Registros opera.**
- **Contexto**: Registros ya tiene stepper, KPIs y acciones de pago/cierre.
- **Decisión**: Finanzas no reimplementa pagos ni edición; enlaza a Registros con filtros en la URL.
- **Consecuencias**: menos duplicación y un modelo mental claro.

**ADR-005 — Sin librería de charts.**
- **Contexto**: iHost con RAM limitada y componentes SVG propios ya probados.
- **Decisión**: reutilizar `FinanceBars` y `FinanceDonut` de `frontend/src/components/home/HomeFinanceCharts.tsx` (genéricos, reciben puntos/slices calculados) y, si hace falta una variante apilada, extender ese archivo; no crear una librería nueva.
- **Consecuencias**: cero dependencias nuevas; control total de tokens y accesibilidad; menos código nuevo.

**ADR-006 — “Gasto” = parte registrada, con bruto como métrica secundaria.**
- **Contexto**: `support_records.amount` guarda la parte que corresponde registrar (50 % o 100 % según `share_percent`), no el total de la factura. El importador y el `ExportCSV` distinguen `amount_total` de `amount_to_record`.
- **Decisión**: todos los KPIs y agregados usan `amount` y se rotulan “Parte registrada”; el bruto se calcula como `amount * 100 / share_percent` y se muestra como métrica secundaria P1.
- **Consecuencias**: no se inflan los gastos ni se duplican importes; queda explícito qué se está midiendo.

**ADR-007 — La página nueva corrige el manejo multimoneda.**
- **Contexto**: `RegistrosPage` suma montos de todas las monedas y rotula con la moneda del primer registro.
- **Decisión**: el endpoint agrupa por moneda y la página muestra cada moneda por separado más una nota cuando hay más de una.
- **Consecuencias**: no se mezclan córdobas con dólares; Registros se deja como está en esta spec.

---

## 5. Diseño Técnico

### 5.1 Diagrama de arquitectura

```
PensionFinancePage (React)
   │  GET /api/pension/finance/summary
   ▼
PensionFinanceHandlers ──► PensionFinanceService ──► PensionFinanceStorage
                                                          │
                                                          ▼
                                                   support_records
                                                   JOIN children
                                                   JOIN pension_categories

MCP pension_finance_summary ──► GET /api/pension/finance/summary
```

### 5.2 Componentes

#### 5.2.1 Backend — modelo
- **Responsabilidad**: structs del resumen y filtros.
- **Ubicación**: `internal/models/pension_finance.go`.
- **Tipos**: `PensionFinanceFilters`, `PensionFinanceRow`, `PensionFinanceTotal`, `PensionFinanceGroup`, `PensionFinanceStatus`, `PensionFinanceMonth`, `PensionFinanceSummary`.

#### 5.2.2 Backend — storage
- **Responsabilidad**: única capa con SQL; devuelve filas agrupadas.
- **Ubicación**: `internal/storage/pension_finance.go`.
- **Método**: `Summary(ctx, filters) ([]models.PensionFinanceRow, error)`.
- **SQL**: `SELECT year, month, child_id, pension_category_id, currency, status, SUM(amount), COUNT(*) FROM support_records WHERE (year*100+month) BETWEEN ? AND ? [AND child_id=?] [AND pension_category_id=?] [AND status=?] GROUP BY year, month, child_id, pension_category_id, currency, status`.
- **Índices**: usa `idx_support_records_year_month`, `idx_support_records_child_id`, `idx_support_records_pension_category_id` existentes.

#### 5.2.3 Backend — servicio
- **Responsabilidad**: validar rango/filtros, aplicar defaults y agregar por moneda.
- **Ubicación**: `internal/services/pension_finance.go`.
- **Reglas**: `from`/`to` en `YYYY-MM`; default últimos 12 meses incluyendo el actual; máximo 60 meses; `from <= to`; `status ∈ {pending, paid, rejected}`; `child_id`/`category_id` > 0. No suma monedas distintas.

#### 5.2.4 Backend — handler y ruta
- **Ubicación**: `internal/api/pension_finance_handlers.go` y `internal/api/routes.go`.
- **Endpoint**: `GET /api/pension/finance/summary` protegido por `authMiddleware`.

#### 5.2.5 MCP — tool de lectura
- **Ubicación**: `internal/mcp/tools/pension/finance.go`; registro en `pension.go`.
- **Nombre**: `pension_finance_summary`.
- **Implementación**: `t.client.ReadJSON(ctx, toolkit.WithQuery("/api/pension/finance/summary", query), &output)`; sin `dry_run` ni compuerta de escritura.
- **Descripciones**: `pension_month_summary` y `pension_records_list` se ajustan para remitir a la tool de rango.

#### 5.2.6 Frontend — página
- **Ubicación**: `frontend/src/pages/PensionFinancePage.tsx`; ruta en `frontend/src/App.tsx`; ítem en `frontend/src/components/Sidebar.tsx` (`pensionItems`).
- **Secciones**: header con stepper de mes; KPIs; barra de estado; tendencia 12 meses; categoría (donut + ranking); hijos; detalle filtrable.
- **Componentes reutilizados**: `FinanceBars` y `FinanceDonut` (`frontend/src/components/home/HomeFinanceCharts.tsx`), `DonutChart`, `Select`, `CardMenu`, `LoadingSpinner`, `Money`, `Badge`, `SectionCard` (`frontend/src/components/rental/RentalUI.tsx`).
- **Componentes nuevos**: solo `PensionFinanceKpi` si no se reutiliza el `Kpi` local de `HomeFinancesTab`; la tendencia apilada se implementa extendiendo `FinanceBars` con una variante `stacked`.
- **Patrón de referencia**: `HomeFinancesTab.tsx` (KPIs + bars + donut + movimientos) y `RegistrosPage.tsx` (stepper de mes y `searchParams`).

#### 5.2.7 i18n
- **Ubicación**: `frontend/public/i18n/{es,en}.json`.
- **Prefijo**: `pensionFinance.*` (no usar `pension.finance.*`: `pension` es un objeto plano y no admite anidamiento sin refactor).
- **Claves**: `title`, `kpi_registered`, `kpi_paid`, `kpi_pending`, `kpi_overdue`, `trend_title`, `category_title`, `child_title`, `status_paid`, `status_pending`, `status_rejected`, `empty_month`, `empty_filters`, `vs_last_year`, `avg_12m`, `estimated`, `mixed_currency_note`, `view_all_records`, `registered_part_note`.

### 5.3 Modelo de datos

No hay migraciones. Se leen:

```
support_records
- id, child_id, pension_category_id, year, month
- amount, currency, status, paid_at

children
- id, first_name, last_name

pension_categories
- id, name, share_percent, currency

child_support_configs (P1)
- child_id, pension_category_id, amount, currency, active
```

### 5.4 APIs / Contratos

#### Endpoint: `GET /api/pension/finance/summary`

**Query**:

| Parámetro | Tipo | Obligatorio | Regla |
|---|---|---|---|
| `from` | `YYYY-MM` | No | Default: 11 meses antes del actual |
| `to` | `YYYY-MM` | No | Default: mes actual |
| `child_id` | int | No | > 0 |
| `category_id` | int | No | > 0 |
| `status` | enum | No | `pending` / `paid` / `rejected` |
| `include_series` | bool | No | Default `true` |

**Response 200**:

```json
{
  "range": { "from": "2025-12", "to": "2026-11", "months": 12 },
  "filters": { "child_id": null, "category_id": null, "status": null },
  "records_count": 24,
  "totals": [
    { "currency": "NIO", "total": 45000.0, "paid": 30000.0, "pending": 15000.0, "rejected": 0.0, "count": 18 }
  ],
  "by_category": [
    { "pension_category_id": 5, "category_name": "Colegio Demo", "currency": "NIO", "total": 24000.0, "paid": 18000.0, "pending": 6000.0, "rejected": 0.0, "count": 12 }
  ],
  "by_child": [
    { "child_id": 1, "child_name": "Hijo Demo", "currency": "NIO", "total": 45000.0, "paid": 30000.0, "pending": 15000.0, "rejected": 0.0, "count": 18 }
  ],
  "by_status": [
    { "status": "paid", "currency": "NIO", "total": 30000.0, "count": 12 }
  ],
  "by_month": [
    { "period": "2026-01", "currency": "NIO", "total": 4500.0, "paid": 4500.0, "pending": 0.0, "rejected": 0.0, "count": 2 }
  ]
}
```

**Errores**:

| Código | Cuándo |
|---|---|
| `400 invalid_period` | Formato inválido, `from > to` o rango > 60 meses |
| `400 invalid_filter` | `child_id`/`category_id` ≤ 0 o `status` inválido |
| `401` | Sin sesión o API key válida |
| `500` | Error de base de datos |

### 5.5 Dependencias

- **Internas**: `internal/api/routes.go`, `internal/api/handlers.go`, `internal/services/pension_finance.go`, `internal/storage/pension_finance.go`, `internal/models/pension_finance.go`, `internal/mcp/tools/pension/{pension.go,finance.go}`, `frontend/src/App.tsx`, `frontend/src/components/Sidebar.tsx`.
- **Externas**: ninguna nueva.

---

## 6. Impacto en tools MCP

> Obligatorio (`DELIV-MCP-IMPACT`). Verificado con `./scripts/check-mcp-impact.sh --files ...` y validado por subagente (`DELIV-MCP-IMPACT-SUBAGENT`).

### 6.1 Veredicto

**Sí hay impacto MCP.** El cambio toca `internal/api/routes.go`, `internal/models/` y `internal/mcp/api/`, que están en `shared.affects_all` del manifiesto, por lo que el analizador marca **las 91 tools existentes** (impacto de compilación, no de comportamiento). Además se agrega **una tool nueva de lectura** (`pension_finance_summary`, 92 en total) y se ajustan las descripciones de `pension_month_summary` y `pension_records_list` para desambiguar un mes vs. un rango.

`./scripts/check-mcp-impact.sh --check-map` → `✓ manifiesto válido: 91 tools registradas y todas sus rutas existen`.

`./scripts/check-mcp-impact.sh --files <archivos previstos>` → 91 tools afectadas por rutas compartidas.

### 6.2 Tools con impacto funcional

| Tool | ¿Afectada? | Motivo / ruta de dependencia | Contrato |
|---|---|---|---|
| `pension_finance_summary` | **Sí — nueva** | Tool (`internal/mcp/tools/pension/finance.go`) → `GET /api/pension/finance/summary` → `PensionFinanceHandlers.Summary` → `PensionFinanceService.Summary` → `PensionFinanceStorage.Summary` → `support_records` | **Nueva**: entrada en `contracts.json`, `readOnlyHint=true` |
| `pension_month_summary` | **Sí — descripción** | Tool → `GET /api/pension/records` + `GET /api/pension/closing/{y}/{m}`; se aclara que es un solo mes y se remite a `pension_finance_summary` para rangos | **Cambia**: solo `description` |
| `pension_records_list` | **Sí — descripción** | Tool → `GET /api/pension/records`; se aclara que es un período y se remite a la tool de rangos | **Cambia**: solo `description` |
| `pension_catalogs_list` | No | No se toca; sigue entregando hijos, categorías y monedas | Sin cambios |
| `pension_records_create` | No funcional | Comparte `internal/api/routes.go` por `affects_all`; su endpoint no cambia | Sin cambios |
| `pension_records_get` | No funcional | Ídem | Sin cambios |
| `pension_records_update` | No funcional | Ídem | Sin cambios |
| `pension_records_delete` | No funcional | Ídem | Sin cambios |
| `pension_records_pay` | No funcional | Ídem | Sin cambios |

### 6.3 Tools nombradas por el gate (las 91 existentes)

`alerts_list`, `auto_fuel_logs_create`, `auto_fuel_logs_delete`, `auto_fuel_logs_list`, `auto_fuel_logs_update`, `auto_inspections_delete`, `auto_inspections_ignore`, `auto_inspections_list`, `auto_inspections_update`, `auto_rentals_create`, `auto_rentals_delete`, `auto_rentals_list`, `auto_rentals_update`, `automation_accounts_list`, `automation_runs_list`, `autos_create`, `autos_finance_summary`, `autos_inspection_alerts`, `autos_inspection_register`, `autos_insurance_register`, `autos_list`, `autos_maintenance_register`, `autos_update`, `bank_accounts_create`, `bank_accounts_search`, `bank_accounts_update`, `banks_create`, `bills_by_month`, `bills_generate`, `bills_list`, `bills_pay`, `bills_projection`, `bills_summary`, `budget_accounts_list`, `budget_categories_list`, `budget_month_view`, `budget_transactions_create`, `budget_transactions_delete`, `budget_transactions_get`, `budget_transactions_list`, `budget_transactions_update`, `credit_card_statements_get`, `credit_card_statements_list`, `credit_cards_create`, `credit_cards_search`, `credit_cards_update`, `debt_bills_list`, `debt_bills_pay`, `debt_bills_payment_reference_update`, `entities_search`, `home_maintenance_create`, `home_maintenance_get`, `home_maintenance_item_delete`, `home_maintenance_item_move`, `home_maintenance_item_update`, `home_maintenance_labor_register`, `home_maintenance_list`, `home_maintenance_supplies_register`, `home_maintenance_update`, `home_work_request_attachment_add`, `home_work_request_attachment_delete`, `home_work_request_attachment_list`, `home_work_request_attachment_upload_link`, `home_work_request_convert`, `home_work_request_create`, `home_work_request_get`, `home_work_request_list`, `home_work_request_status`, `home_work_request_update`, `homes_create`, `homes_update`, `institutions_create`, `institutions_delete`, `institutions_update`, `pension_catalogs_list`, `pension_month_summary`, `pension_records_create`, `pension_records_delete`, `pension_records_get`, `pension_records_list`, `pension_records_pay`, `pension_records_update`, `rental_home_status`, `rental_lease_get`, `rental_leases_list`, `rental_portfolio_summary`, `services_create`, `services_delete`, `services_get`, `services_update`, `settings_status`.

Las restantes no tienen impacto funcional: aparecen por `shared.affects_all` (`internal/api/routes.go`, `internal/models/`, `internal/mcp/api/`).

### 6.4 Cobertura CRUD

`DELIV-MCP-CRUD`: **Sin entidades CRUD.** Esta spec no crea, modifica ni elimina entidades: solo lee `support_records`, `children` y `pension_categories` (ya existentes). `support_records` ya está declarada por SPEC-179 y no cambia de esquema. `pension_categories` queda fuera de alcance (su CRUD MCP es deuda separada; `pension_catalogs_list` ya la lista).

### 6.5 Manifiesto, contrato y documentación

- **Manifest**: `docs/mcp/tools/impact.json` — agregar `pension_finance_summary` con `docs: docs/mcp/tools/pension.md`, entrypoint `internal/mcp/tools/pension/finance.go`, dependencias (`internal/mcp/tools/pension/pension.go`, `internal/mcp/api/pension.go`, `internal/mcp/api/reads.go`, `internal/mcp/api/client.go`, `internal/mcp/config/config.go`, `internal/mcp/tools/toolkit/toolkit.go`, `internal/mcp/tools/toolkit/read.go`, `internal/api/routes.go`, `internal/api/pension_finance_handlers.go`, `internal/services/pension_finance.go`, `internal/storage/pension_finance.go`, `internal/models/pension_finance.go`), endpoint `GET /api/pension/finance/summary` y tests.
- **Contrato**: `docs/mcp/tools/contracts.json` — regenerar con `go test ./internal/mcp/tools/all -run TestToolContracts -update-contracts`; revisar el diff (nueva tool + descripciones de `pension_month_summary` y `pension_records_list`).
- **Docs**: `docs/mcp/tools/pension.md` (8 → 9 tools), `docs/mcp/tools/README.md`, `docs/mcp/README.md` (91 → 92; lectura 39 → 40) y `docs/mcp/tools/impact.md`. Delegar a un subagente (`DELIV-MCP-DOCS-SUBAGENT`).
- **Tests**: `internal/mcp/tools/pension/finance_test.go`, `internal/services/pension_finance_test.go`, `internal/storage/pension_finance_test.go`, `TestMCPBackendContract` para el endpoint nuevo, y `go test ./internal/mcp/...`.

Validación subagente: `general` — sesión `ses_dc5e01be5ffe6heP0vLwoXUVKu` — veredicto: sí hay impacto MCP; 91 tools existentes por rutas compartidas, 1 tool nueva de lectura (`pension_finance_summary`) y cambio de descripción en `pension_month_summary` y `pension_records_list`. Cobertura CRUD: sin entidades CRUD.

---

## 7. Criterios de Aceptación

### 7.1 Funcionales

- [x] `CA-REQ-001`: existe `/pension/finanzas`, el ítem “Finanzas” aparece en el sidebar de Pensión y la página no muestra flecha atrás.
- [x] `CA-REQ-002`: el stepper cambia el mes y persiste `year`/`month` en la URL; la tendencia cubre 12 meses terminando en ese mes.
- [x] `CA-REQ-003`: los filtros de hijo y categoría usan `Select` searchable, afectan todas las secciones y muestran chips con “Limpiar”.
- [x] `CA-REQ-004`: los KPIs muestran registrado, pagado (monto y %), pendiente y atrasado del mes seleccionado.
- [x] `CA-REQ-005`: la barra de estado distingue pagado/pendiente con ícono y texto, no solo color.
- [x] `CA-REQ-006`: la tendencia muestra 12 meses con pagado/pendiente apilados y resalta el mes seleccionado; click/tap cambia el período.
- [x] `CA-REQ-007`: el donut muestra top 5 + “Otros” con total al centro y la lista rankeada incluye monto y porcentaje.
- [x] `CA-REQ-008`: hay una card por hijo con total, % pagado y categoría principal.
- [x] `CA-REQ-009`: el detalle lista los registros del mes con filtro de estado y “Ver todo en Registros” conserva los filtros en la URL.
- [x] `CA-REQ-010`: con registros en NIO y USD, los totales se muestran separados por moneda y aparece la nota de moneda mixta.
- [x] `CA-REQ-011`: `GET /api/pension/finance/summary` valida rango, filtros y moneda, y responde con `totals`, `by_category`, `by_child`, `by_status` y `by_month`.
- [x] `CA-REQ-012`: `pension_finance_summary` devuelve el mismo resumen, acepta `from`/`to`/`child_id`/`category_id`/`status`/`include_series` y es de solo lectura.
- [x] `CA-REQ-013`: sin hijos, sin categorías, mes vacío y filtros sin resultados muestran `EmptyCard`; la carga usa skeletons y el error tiene reintento.
- [x] `CA-REQ-014`: todas las cadenas existen en `es` y `en`; la página se verificó en darkmode.
- [x] `CA-REQ-021`: los montos se rotulan “Parte registrada”; el bruto (`amount * 100 / share_percent`) se muestra como métrica secundaria P1 sin duplicar los KPIs.

### 7.2 Reglas y no funcionales

- [x] `CA-ARCH-LAYERS`: no hay SQL fuera de `internal/storage/` ni lógica de negocio en handlers.
- [x] `CA-ARCH-IHOST`: no se agregan dependencias ni librerías de charts; la respuesta agregada es ≤ 1 MiB.
- [x] `CA-UI-SELECT`: no hay `<select>` nativo (`npm run check:ui` pasa) y los selects son searchable.
- [x] `CA-UI-I18N`: `npm run check:i18n` pasa con paridad es/en.
- [x] `CA-UI-DARKMODE`: contraste y legibilidad verificados en darkmode.
- [x] `CA-UX-EMPTY`, `CA-UX-LOADING`, `CA-UX-FEEDBACK`: estados vacíos, carga y error implementados.
- [x] `CA-UX-PREREQ`: sin hijos/categorías la UI guía a la sección correspondiente y el backend devuelve un error accionable.
- [x] `CA-SEC-NO-PII`: la respuesta agregada y los logs no exponen referencias de pago, notas de evidencia ni comprobantes.
- [x] `CA-SEC-SYNTHETIC`: fixtures y ejemplos usan datos `demo-*`.
- [x] `CA-DATA-PRODCOPY`: si la validación depende de datos, se corre contra copia en `/tmp`.
- [x] `CA-TEST-MCP-CONTRACT`: `go test ./internal/mcp/...` y `go test ./internal/api -run TestMCPBackendContract` pasan; el golden se regeneró de forma intencional.
- [x] `CA-DELIV-MCP-IMPACT`: `./scripts/check-mcp-impact.sh --staged --gate` pasa y la sección de impacto está completa.

### 7.3 Testing

- **Unit tests**: validación de rango y filtros; defaults de 12 meses; agregación por moneda/categoría/hijo/estado/mes; `include_series=false`; respuesta vacía.
- **Integration tests**: `TestMCPBackendContract` para `GET /api/pension/finance/summary` con API key; tool MCP contra el endpoint.
- **E2E/manual**: stepper, filtros, drill-down a Registros, moneda mixta, darkmode, móvil y desktop.
- **Performance**: medir la respuesta con 60 meses de datos sintéticos; verificar una sola consulta SQL.

---

## 8. Plan de Implementación

### 8.1 Fases

| Fase | Descripción | Estimación | Dependencias |
|------|-------------|------------|--------------|
| 1 | Modelo, storage y servicio de agregación + tests | 1 día | Ninguna |
| 2 | Handler, ruta y contrato HTTP + `TestMCPBackendContract` | 0.5 día | Fase 1 |
| 3 | Tool MCP `pension_finance_summary`, manifiesto, contrato y docs | 0.5 día | Fase 2 |
| 4 | Página React, componentes, i18n, sidebar y ruta | 1.5 días | Fase 2 |
| 5 | Guardrails, pruebas contra copia de producción, QA y ajustes | 0.5 día | Fases 3–4 |

### 8.2 Milestones

1. **MVP**: endpoint + tool + página con KPIs, tendencia, categoría, hijo y detalle.
2. **V1.0**: esperado vs registrado, año contra año, promedio 12 meses y % del salario.

---

## 9. Riesgos y Mitigaciones

| Riesgo | Probabilidad | Impacto | Mitigación |
|--------|--------------|---------|------------|
| Duplicar Registros y confundir al usuario | Media | Medio | Roles claros y deep-links; no reimplementar pagos |
| Sumar monedas distintas | Media | Alta | Dimensión obligatoria de moneda y nota en UI |
| Consulta lenta en iHost | Baja | Medio | Una consulta agrupada, rango máximo 60 meses, índices existentes |
| Gráfico ilegible en móvil | Media | Medio | Top 5 + Otros; lista rankeada; una columna |
| Estados confundidos (pendiente/rechazado/atrasado) | Media | Medio | Ícono + texto y definiciones en i18n |
| Sobrecarga de filtros | Media | Bajo | Máximo 3 filtros globales; estado solo en el detalle |
| Regenerar el golden sin justificación | Baja | Alto | Declarar el cambio en esta spec y revisar el diff |
| Confundir parte registrada con gasto bruto | Media | Alto | Rotular “Parte registrada” y dejar el bruto como métrica secundaria P1 |
| Pérdida de historial por borrado en cascada de hijo/categoría | Baja | Alto | Documentar la limitación; no se agrega soft delete en esta spec |

---

## 10. Notas y Referencias

- Reglas: `docs/rules/00-index.md`, `10-architecture.md`, `20-ui.md`, `30-ux.md`, `40-data.md`, `50-security.md`, `60-testing.md`, `70-delivery.md`.
- Precedentes: SPEC-154 (tools de lectura de pensión), SPEC-167 (`autos_finance_summary`), SPEC-179 (CRUD de registros de pensión).
- Investigación UI: informe del subagente `general` (sesión `ses_dc5e01befffefFqb43PyJOO0Vi`) con fuentes citadas en 4.1.
- Impacto MCP: informe del subagente `general` (sesión `ses_dc5e01be5ffe6heP0vLwoXUVKu`).

---

## 11. Historial de Cambios

| Fecha | Autor | Descripción |
|-------|-------|-------------|
| 2026-12-02 | opencode | Creación inicial de la especificación |
| 2026-12-02 | opencode | Inicio de implementación (in_progress) |
| 2026-12-02 | opencode | Implementados endpoint, tool MCP y página; `go test ./...`, checks de frontend y gates MCP verdes. QA/aprobación del usuario: criterios verificados; estado `pending_release` |
| 2026-12-02 | opencode | **Released** `v0.5.37` / `mcp-v0.6.13`: merge `8b9c19ab`, bump `899bd253`; app workflow `47042307137` y MCP workflow `47042310578` concluidos con éxito; catálogo MCP 91 → 92 tools; issue #185 cerrado; worktree y rama `feature/SPEC-182` limpiados |
