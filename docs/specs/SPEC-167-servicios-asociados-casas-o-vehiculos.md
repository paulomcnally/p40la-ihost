---
title: "Servicios asociados a casas o vehículos"
id: "SPEC-167"
status: "released"
author: "opencode"
created: "2026-11-28"
updated: "2026-11-29"
github_issue: 170
release: "2026-11-29: app v0.5.26 (workflow 46232415652), MCP mcp-v0.6.6 multi-arch (workflow 46232418800), merge 88d3c6db, bump ad7c47d3, issue #170 cerrado"
---

# Servicios asociados a casas o vehículos

**ID**: SPEC-167  
**Estado**: released  
**Autor**: opencode  
**Release**: 2026-11-29 — app `v0.5.26` (workflow `46232415652`); MCP `mcp-v0.6.6` multi-arch (workflow `46232418800`); merge `88d3c6db`; bump `ad7c47d3`; issue #170 cerrado  
**Creado**: 2026-11-28  
**Actualizado**: 2026-11-29

---

## 1. Resumen Ejecutivo

Hoy todo servicio pertenece obligatoriamente a una casa (`services.home_id NOT NULL`) y todos sus gastos se imputan a esa casa: los resúmenes de vivienda (SPEC-143), el calendario y las gráficas de facturas (SPEC-120) y las facturas pendientes (SPEC-031) derivan la casa desde el servicio. Los seguros de vehículo ya existen, pero viven en un modelo paralelo: `auto_services` asocia un auto a un servicio (SPEC-091) sin cambiar la imputación del gasto, y el servicio sigue exigiendo una casa. El resultado es que un seguro de auto se contabiliza como gasto de una casa aunque su destino real sea el vehículo.

Esta spec separa la **asociación** del servicio de su **imputación de gasto**. Agrega `services.scope` (`home` | `auto`, con `home` por defecto), vuelve opcional `services.home_id` y agrega `services.auto_id` como destino único del vehículo. El formulario de alta pregunta primero el tipo de servicio; con `Casa` se comporta como hoy y con `Auto` muestra el selector de vehículo en lugar del de casa. Los reportes y listados filtrados por casa excluyen los servicios de auto, y la vista global de facturas del mes los muestra identificando el vehículo como destino. En paralelo, `institutions.scope` (`home` | `auto` | `both`, con `both` por defecto) permite que una aseguradora se ofrezca solo a autos, solo a casas o a ambos, sin romper las instituciones existentes.

El cambio es incremental y compatible: ningún servicio existente cambia de destino en la migración, `auto_services` se conserva como ficha de la póliza y los seguros de auto ya asociados siguen funcionando. Todo se resuelve con SQLite y Go sin dependencias nuevas; el costo en el iHost es una migración de rebuild única y dos columnas más.

**Ampliación (2026-11-28)**: la lista de vehículos replica el resumen de la lista de casas (ingresos, gastos, neto y pendientes) y permite registrar **alquileres de vehículos por día**. El ingreso se prorratea por los días del alquiler que caen en el mes; los gastos son las facturas de los servicios `scope='auto'` del vehículo.

> **Las reglas no se copian en la spec.** Se citan por ID desde `docs/rules/` y se declaran en la sección 2.

---

## 2. Cumplimiento de reglas

Reglas del proyecto aplicables a esta spec (índice: `docs/rules/00-index.md`).

| Regla | Cómo la cumple la spec | Criterio |
|---|---|---|
| `ARCH-STACK` | Sin dependencias nuevas; Go + SQLite + React + Tailwind existentes | `CA-ARCH-STACK` |
| `ARCH-LAYERS` | Validación de ámbito y exclusividad en `services/`; SQL solo en `storage/`; handlers solo parsean | `CA-ARCH-LAYERS` |
| `ARCH-MODULES` | N/A: se modifica código legacy (`internal/{api,services,storage,models}`), no se crea un módulo nuevo | — |
| `ARCH-IHOST` | Dos columnas y una migración de rebuild; sin procesos ni dependencias nuevas | `CA-ARCH-IHOST` |
| `ARCH-MCP-TOOLS-MAP` | Las tools afectadas se declaran en `docs/mcp/tools/impact.json` y el contrato se actualiza en el mismo ciclo | `CA-MCP-IMPACT` |
| `UI-SELECT` | El tipo de servicio, la casa, el vehículo, la cobertura y la visibilidad de institución usan `Select`; no se agrega `<select>` nativo | `CA-UI-SELECT` |
| `UI-SELECT-ADD` | El alta rápida de institución conserva `addOption(t('app.add'))` al final del dropdown | `CA-UI-SELECT-ADD` |
| `UI-NUMBER-INPUT` | N/A: no se agregan ni modifican campos numéricos; los montos del servicio no cambian | — |
| `UI-INPUT-TOKENS` | Los campos nuevos son `Select`; no se agregan inputs de texto con colores hardcodeados | `CA-UI-INPUT-TOKENS` |
| `UI-DARKMODE` | El formulario de servicio y el de institución se verifican en darkmode | `CA-UI-DARKMODE` |
| `UI-TOGGLE` | N/A: no se agregan booleanos de entidad; el ámbito es un enum de 3 valores, no un booleano | — |
| `UI-LIST-PATTERN` | Los listados de servicios e instituciones mantienen cards y menú de 3 puntos | `CA-UI-LIST-PATTERN` |
| `UI-CREATE-MENU` | Las acciones de crear siguen en `CreateMenu`; solo cambia el destino con `?scope=` | `CA-UI-CREATE-MENU` |
| `UI-EDIT-LABEL` | Las acciones de edición siguen usando `app.edit` | `CA-UI-EDIT-LABEL` |
| `UI-I18N` | Claves nuevas en `frontend/public/i18n/{es,en}.json` con paridad; `check:i18n` pasa | `CA-UI-I18N` |
| `UX-BACK` | N/A: no se agregan rutas; `/services/new`, `/services/edit/:id` y `/institutions/*` ya están en `BACK_ROUTES` | — |
| `UX-MODAL` | El modal de confirmación de cambio de ámbito no cierra por click fuera, tiene cierre visible y respeta la escala de capas | `CA-UX-MODAL` |
| `UX-MODAL-CONFIRM` | N/A: además del modal de confirmación normal no se agrega confirmación por palabra | — |
| `UX-DETAIL-ACTIONS` | N/A: no se agregan acciones sueltas en detalles; el cambio de ámbito vive en el formulario de edición | — |
| `UX-DETAIL-READONLY` | N/A: no se convierte ningún detalle en formulario | — |
| `UX-PREREQ` | Un servicio de auto exige al menos un auto; backend (`400 invalid_request`) y frontend (bloqueo + aviso) lo validan | `CA-UX-PREREQ` |
| `UX-EMPTY` | Sin autos o sin instituciones compatibles se muestra `EmptyCard`/aviso con acción, no un selector vacío | `CA-UX-EMPTY` |
| `UX-LOADING` | Guardar se deshabilita mientras la operación está en curso | `CA-UX-LOADING` |
| `UX-FEEDBACK` | Errores de validación junto al campo; toast de éxito al guardar | `CA-UX-FEEDBACK` |
| `UX-FORMS` | Guardar/Cancelar únicos; el tipo de servicio es el primer campo y controla la visibilidad del resto | `CA-UX-FORMS` |
| `DATA-SQLITE` | Migración SQLite sin ORM; `journal_mode=WAL` intacto | `CA-DATA-SQLITE` |
| `DATA-MIGRATIONS` | `migrations/0064_services_scope_institutions_scope.up.sql`, `0065_auto_rentals.up.sql`, `0066_auto_inspection_cost.up.sql`, `0067_entity_photos.up.sql` y sus `.down.sql`; down reversible con pérdida documentada | `CA-DATA-MIGRATIONS` |
| `DATA-NO-DROP` | No se toca `data/app.db`; pruebas con DB sintética en `/tmp` | `CA-DATA-NO-DROP` |
| `DATA-PRODCOPY` | La migración y los reportes se validan contra una copia de producción en `/tmp` (conteos, no datos) | `CA-DATA-PRODCOPY` |
| `DATA-PROTECTED-SCHEMA` | N/A: no se toca el esquema de `debts` / `debt_bills` | — |
| `SEC-NO-PII` | Spec, issue, tests y ejemplos usan solo datos sintéticos `demo-*` | `CA-SEC-NO-PII` |
| `SEC-SYNTHETIC` | Casas, autos, instituciones y montos ficticios | `CA-SEC-SYNTHETIC` |
| `SEC-COMMIT` | `git diff --cached` revisado antes del commit | `CA-SEC-COMMIT` |
| `TEST-LOCAL` | `go build ./...`, `go test ./...`, guardrails de UI y build de Vite | `CA-TEST-LOCAL` |
| `TEST-MCP-CONTRACT` | `go test ./internal/mcp/...` y `TestMCPBackendContract`; golden revisado si cambia el contrato | `CA-TEST-MCP-CONTRACT` |
| `TEST-SERVER` | `./scripts/check-server.sh` antes de avisar | `CA-TEST-SERVER` |
| `TEST-KILLALL` | Solo `killall`, nunca `pkill` | `CA-TEST-KILLALL` |
| `TEST-USER-FLOW` | Se pide validación manual antes de cerrar la spec | `CA-TEST-USER-FLOW` |
| `DELIV-WORKTREE` | Trabajo exclusivo en `../p40la-ihost-spec-167` (`feature/SPEC-167`) | `CA-DELIV-WORKTREE` |
| `DELIV-CONFIRM` | Merge y push solo con confirmación; en esta spec el push de la rama está autorizado por el modo `solo spec draft` | `CA-DELIV-CONFIRM` |
| `DELIV-COMMIT` | Mensaje `SPEC-167: ...` | `CA-DELIV-COMMIT` |
| `DELIV-HOOKS` | Hooks instalados, sin `--no-verify` | `CA-DELIV-HOOKS` |
| `DELIV-MCP-DOCS` | `docs/mcp/tools/entities.md`, `bills.md` y `contracts.json` se actualizan en el mismo commit | `CA-MCP-DOCS` |
| `DELIV-MCP-DOCS-SUBAGENT` | La documentación MCP se delega a un subagente y se integra en el mismo ciclo | `CA-MCP-DOCS-SUBAGENT` |
| `DELIV-MCP-IMPACT` | Sección obligatoria con tools, ruta de dependencia y contrato | `CA-MCP-IMPACT` |
| `DELIV-MCP-IMPACT-SUBAGENT` | `Validación subagente:` registrada con agente, sesión y veredicto | `CA-MCP-IMPACT-SUBAGENT` |
| `DELIV-MCP-CRUD` | `services`, `institutions`, `auto_rentals` y `auto_inspections` declaradas en `crud-coverage.json` con create/read-list/update/delete; 12 tools nuevas en el contrato | `CA-DELIV-MCP-CRUD` |

---

## 3. Requerimientos

### 3.1 Requerimientos Funcionales (P0 - Obligatorios)

1. **REQ-001**: Agregar `services.scope TEXT NOT NULL DEFAULT 'home'` con `CHECK (scope IN ('home','auto'))`.
2. **REQ-002**: Volver nullable `services.home_id` y agregar `services.auto_id INTEGER NULL REFERENCES autos(id)`. Garantizar con `CHECK` que un servicio tiene exactamente un destino: `scope='home'` ⇒ `home_id NOT NULL AND auto_id IS NULL`; `scope='auto'` ⇒ `home_id IS NULL AND auto_id NOT NULL`. Índices en `scope`, `home_id` y `auto_id`.
3. **REQ-003**: `POST /api/services` y `PUT /api/services/{id}` aceptan `scope` (default `home`), `home_id`, `auto_id` y un bloque opcional `policy` (`coverage_type`, `policy_number`, `certificate`, `insurer_number`). Un `scope=auto` sin `auto_id` responde `400 invalid_request`; un `scope=home` sin `home_id` responde `400 invalid_request`. El handler aplica `412 NO_HOMES` solo cuando `scope=home` (el chequeo se hace después de parsear el body); `412 NO_INSTITUTIONS` se mantiene para ambos ámbitos.
4. **REQ-004**: La creación de un servicio `auto` con `policy` crea el servicio y la fila de `auto_services` en una **misma transacción**; si falla cualquiera de las dos, no queda ninguna. Se aplica `daños_a_terceros` como cobertura por defecto si el cliente no la envía (mismo default que `AddPolicyModal`).
5. **REQ-005**: En `ServiceFormPage`, el **primer campo** es `Tipo de servicio` (`Select` con `Casa` y `Auto`, default `Casa`). Con `Casa` se muestra el selector de casa actual; con `Auto` se oculta la casa y se muestra `Vehículo` (obligatorio). El bloque de póliza (`Tipo de cobertura`, `Póliza`, `Certificado`, `Nº aseguradora`) se muestra cuando la institución seleccionada tiene categoría `insurance`; en ese caso el frontend envía `policy` con `coverage_type` default `daños_a_terceros`. Sin institución o con otra categoría solo se envía `auto_id`. El cambio de tipo limpia el destino que deja de aplicar. El bloqueo por falta de casas (`ServiceFormPage:136-146`) y la carga de edición (`:96-127`) dejan de depender de que existan casas: solo bloquean cuando el tipo es `Casa`; un servicio `Auto` se crea y edita sin casas.
6. **REQ-006**: Agregar `institutions.scope TEXT NOT NULL DEFAULT 'both'` con `CHECK (scope IN ('home','auto','both'))`. `POST/PUT /api/institutions` aceptan `scope`; el formulario de institución lo expone con el label `Visible para` (`Casa`, `Auto`, `Ambos`, default `Ambos`). El alta rápida desde el formulario de servicio crea con `scope='both'` y no agrega campos.
7. **REQ-007**: `GET /api/institutions` acepta `?scope=home|auto` y devuelve las instituciones cuyo `scope` coincide **o** es `both`. Sin parámetro devuelve todas. El selector de institución del formulario de servicio consulta con el ámbito elegido; en edición, si la institución actual no coincide, se incluye igual para no perderla y se muestra un aviso.
8. **REQ-008**: La imputación del gasto se deriva del servicio. Las consultas que agrupan gastos **por casa** filtran `services.scope='home'` (o `home_id IS NOT NULL`) y no escanean `home_id NULL` en un `int64`: `ExpensesByHome` (SPEC-143/SPEC-164), `HomeFinanceWindow` y cualquier listado con filtro de casa. Las facturas **pendientes** de servicios `auto` **sí** se muestran (no se oculta una obligación de pago): `ListPendingWithDetails` usa `LEFT JOIN homes` + `LEFT JOIN autos` y expone el destino como vehículo en `home_name`/`target_label`, con `home_id=0`; el resumen diario, el email y Telegram las agrupan por ese label.
9. **REQ-009**: `GET /api/service-bills` (vista global por período) incluye las facturas de servicios `auto` con `LEFT JOIN homes` y expone `target_type` (`home`/`auto`) y `target_label` (nombre de casa o `Marca Modelo (placa)`), sin romper el filtro `home_id`. Cuando se filtra por casa, los servicios de auto no aparecen.
10. **REQ-010**: `GET /api/services` devuelve `scope` y `auto_id`; sin filtro incluye servicios de casa y de auto. El listado `/services` muestra el destino de cada card (`casa` o vehículo) y el filtro `?home=` sigue excluyendo los de auto. El early return por "no hay casas" (`ServicesPage:145-165`) solo se mantiene si **no hay casas y no hay servicios de auto**; con servicios de auto, el listado se muestra y el filtro de casa se oculta o deshabilita.
11. **REQ-011**: Cambiar el ámbito de un servicio existente se permite desde el formulario de edición. Si el servicio tiene facturas, el frontend muestra un modal de confirmación que advierte que los reportes históricos se recalcularán (la imputación es derivada) y el backend exige `confirm_scope_change: true`; sin ese flag responde `409 scope_change_requires_confirmation`. Al pasar a `auto` con pólizas de varios vehículos responde `409 service_has_multiple_autos`; si la póliza no coincide con `auto_id`, `409 auto_mismatch`. Al pasar a `home`, el servicio conserva sus pólizas como datos históricos pero deja de imputarles gasto.
12. **REQ-012**: Un servicio `auto` no puede quedarse sin vehículo: `DELETE /api/autos/{id}/services/{service_id}` responde `409 service_requires_auto` si es el vínculo del `auto_id` del servicio; el frontend deshabilita la acción con explicación.
13. **REQ-013**: Migración `0064`: rebuild de `services` para quitar `NOT NULL` de `home_id` y agregar `scope`/`auto_id` + `CHECK`; `ALTER TABLE institutions ADD COLUMN scope`. **Sin backfill de ámbito**: todo servicio existente queda `scope='home'` y conserva su `home_id`. El `down` restaura `NOT NULL` asignando los servicios `auto` a la casa de menor `id` (pérdida documentada).
14. **REQ-021**: Agregar `auto_rentals` (`0065`) con `auto_id`, `start_date`, `end_date` (rango inclusivo), `daily_amount`, `currency_id`, `status` (`pending|paid`), `tenant`, `notes`, `paid_at` y timestamps. `CHECK (end_date >= start_date)` y `CHECK (daily_amount >= 0)`. El total y los días se calculan en el backend.
15. **REQ-022**: Exponer `GET/POST /api/autos/{id}/rentals`, `PUT/DELETE /api/autos/{id}/rentals/{rental_id}` y `GET /api/autos/finance/summary?year=&month=`. Los alquileres pagados alimentan ingresos; los pendientes alimentan "por cobrar".
16. **REQ-023**: El resumen mensual por vehículo prorratea el ingreso de cada alquiler por los días que caen en el mes (`daily_amount × días`), toma como gastos las facturas de servicios `scope='auto'`, **los mantenimientos realizados en el mes** y **las inspecciones con costo del mes** del vehículo, y calcula neto = ingresos − gastos. Los gastos pendientes se muestran como "por pagar".
17. **REQ-024**: `AutosPage` muestra el mismo bloque de resumen que `HomesPage` (ingresos, gastos, neto, por cobrar, por pagar), con navegación de mes, y el neto del mes en cada card del vehículo.
18. **REQ-025**: `AutoShowPage` agrega la pestaña `Alquileres` con alta, edición y borrado. El monto diario usa `NumberInput`; las fechas usan inputs `date`; el estado se elige con `Select`; el listado muestra rango, días, total, cliente y estado.
19. **REQ-026**: Todas las claves nuevas de alquileres y finanzas de vehículos existen en `es` y `en`; `check:i18n` pasa.
20. **REQ-027**: En el formulario de mantenimiento, el selector de taller incluye la opción genérica `Agregar` al final (`UI-SELECT-ADD`). Al elegirla se abre un modal que crea una institución con categoría `workshop` y la selecciona; se elimina el aviso "No hay talleres mecánicos registrados. Crear institución".
21. **REQ-028**: El detalle `/autos/{id}` (incluida la pestaña `mantenimientos`) muestra la flecha de volver a `/autos` también en desktop, igual que las páginas de detalle de mantenimiento/inspección (`UX-BACK`).
22. **REQ-029**: En el formulario de inspección, el selector de centro incluye la opción genérica `Agregar` al final (`UI-SELECT-ADD`). Al elegirla se abre un modal que crea una institución con categoría `mechanical_inspection` y la selecciona; se elimina el aviso "No hay centros de inspección mecánica registrados. Crear institución".
23. **REQ-030**: Las inspecciones mecánicas aceptan un costo opcional (`amount >= 0`) con moneda (`currency_id`, obligatoria si el costo es mayor que cero). La migración `0066` agrega ambas columnas a `auto_inspections`; el costo se persiste, se muestra en el detalle y el listado de inspecciones, y **se contabiliza como gasto del vehículo** en el resumen mensual (`autos_finance_summary` y `/autos`) del mes de `performed_at`, junto a facturas de servicios `auto` y mantenimientos. El formulario de inspección usa `NumberInput` y `Select` de monedas. Las tools MCP `autos_inspection_register`, `auto_inspections_list`, `auto_inspections_update` y `auto_inspections_delete` exponen el costo y su moneda.
24. **REQ-031**: Los autos y las casas pueden tener una foto. La foto se elige al crear o editar, se recorta en el cliente con una relación 16:10 y **solo se sube y persiste el recorte**; el archivo original se descarta. El servidor valida que sea JPEG/PNG, limita a 8 MB y 2400 px por lado, re-codifica a JPEG y guarda un archivo determinístico por entidad. El listado `/autos` y `/home` muestra la foto como banner de la card; sin foto se mantiene el ícono. Los endpoints son `POST/GET/DELETE /api/autos/{id}/photo` y `POST/GET/DELETE /api/homes/{id}/photo`, autenticados. `photo_updated_at` versiona la URL para invalidar caché y se limpia al quitar la foto o borrar la entidad.
25. **REQ-032**: El detalle `/autos/{id}` incluye la pestaña `Finanzas`, con el resumen del mes elegido (ingresos, gastos, neto, por cobrar y por pagar), navegación de mes, selector de moneda y una serie de 12 meses. El endpoint es `GET /api/autos/{id}/finances?year=&month=`; reutiliza el prorrateo de alquileres y los gastos de servicios, mantenimientos e inspecciones.
26. **REQ-033**: Todo tab bar del sistema usa el componente compartido `frontend/src/components/Tabs.tsx` (`UI-TABS`). Estilo único: grilla responsive de tarjetas, activo `bg-primary text-white`, ícono obligatorio, contador/punto de estado opcional, altura mínima 44 px y scroll al contenido al cambiar. Aplica a autos, casas, servicios, deudas, facturas, bancos, mantenimientos, formularios y modales. `check:ui` falla si aparece `role="tab"`/`role="tablist"` fuera de ese componente.
27. **REQ-034**: En bancos, las pestañas `Cuentas` y `Tarjetas` tienen el mismo header de sección: solo el menú de **3 puntos** (`CreateMenu`) alineado a la derecha; **no** se repite el nombre del tab como título ni se ofrecen botones azules de alta en el estado vacío. La misma regla aplica a cualquier tab con alta de entidades.
28. **REQ-035**: El orden de los tabs del detalle del auto es `Finanzas`, `Alquileres`, `Mantenimientos`, `Inspecciones`, `Seguros`; `Finanzas` es el tab inicial. Cada tab conserva ícono, contador y punto de alerta cuando corresponde.
29. **REQ-036**: El detalle de casa elimina el tab `Resumen`; nombre, dirección y estado viven en el header. El orden es `Finanzas`, `Alquiler`, `Mantenimiento`, `Reportes`, con íconos y `Finanzas` por defecto. `?tab=rental` abre `Alquiler` y el tab bar hace scroll al contenido.
30. **REQ-037**: Las altas de seguros, mantenimientos, inspecciones y alquileres del auto, y de mantenimientos, reportes y alquileres de casa, se hacen desde un menú de **3 puntos** con la opción `Agregar` (o `Nuevo contrato`/`Nueva reserva` en alquiler). **No** hay botones azules de alta en el header ni en los estados vacíos; dentro de un tab no se repite el título del tab.
31. **REQ-038**: En Finanzas (auto y casa), si hay ingresos en una moneda distinta a la de mayores gastos, el selector arranca en la moneda **con ingresos** para que el cobro sea visible; el usuario puede cambiar de moneda. El resumen de la card muestra `—` cuando no hay movimientos en vez de ocultar la línea de neto.
32. **REQ-039**: Un contrato de casa en `draft` es visible: el detalle muestra una tarjeta de contrato en borrador y el detalle del contrato muestra un aviso con el faltante (inquilino con email) o el CTA para activarlo. La UI explica que los ingresos se calculan con **cobros registrados** y que los cargos impagos van a `Por cobrar`.
33. **REQ-040**: En las cards de autos y casas el banner de foto se muestra siempre: con la foto real o con el ícono de respaldo si no hay foto; se conservan nombre, estado, dirección y neto. En el detalle, en desktop la foto va a la izquierda y la información a la derecha; en móvil la foto va arriba.
34. **REQ-041**: Las páginas de detalle `/home/{id}` y `/leases/{id}` muestran la flecha de volver en desktop, igual que `/autos/{id}`.


### 3.2 Requerimientos Funcionales (P1 - Importantes)

1. **REQ-014**: El detalle del auto muestra, en la pestaña `Seguros`, el costo del servicio asociado (facturas del año en curso y último pago) para un servicio `auto`. Solo lectura; reutiliza `GET /api/services/{id}/bills`.
2. **REQ-015**: `/services` agrega un filtro `?scope=home|auto` combinable con `?home=`, con chips o `Select` en el header.
3. **REQ-016**: `/institutions` muestra un badge de visibilidad (`Casa`, `Auto`, `Ambos`) y permite filtrar por ámbito en el listado.
4. **REQ-017**: `AddInsuranceModal` (alta de póliza desde el auto) solo ofrece servicios `scope='auto'` de instituciones `auto`/`both`; si no hay ninguno, muestra un estado vacío con enlace a `/services/new?scope=auto&auto=<id>`, que preselecciona tipo y vehículo.
5. **REQ-018**: En el formulario de edición de un servicio `home` con `auto_services` existentes, mostrar un aviso con la cantidad de vehículos asociados y un atajo para cambiar el tipo a `Auto` (sujeto a REQ-011).

### 3.3 Requerimientos Funcionales (P2 - Deseables)

1. **REQ-019**: Reporte consolidado de costo por vehículo (seguros + mantenimientos + inspecciones). **Fuera de alcance** de esta spec.
2. **REQ-020**: Póliza compartida entre varios vehículos con prorrateo del gasto. **Fuera de alcance**: se resuelve con un servicio por vehículo.

### 3.4 Requerimientos No Funcionales

- **Rendimiento**: dos columnas indexadas en `services`, una en `institutions` y un `LEFT JOIN autos` en la vista global de facturas; sin N+1. La migración de rebuild es O(filas) y en un hogar típico termina en milisegundos.
- **Seguridad**: todos los endpoints siguen detrás de `authMiddleware`; no se agregan permisos ni datos sensibles. El ámbito no es un dato personal.
- **Almacenamiento**: +3 columnas (`services.scope`, `services.auto_id`, `institutions.scope`) y 3 índices; sin tablas nuevas.
- **Disponibilidad**: la migración corre al arrancar; si falla, el server no levanta (comportamiento actual del migrador) y se restaura la copia previa.
- **iHost**: sin dependencias nuevas, sin procesos nuevos, sin cambios de RAM relevantes.

---

## 4. Investigación y Decisiones Técnicas

### 4.1 Contexto investigado

**Código actual (verificado en `main` al 2026-11-28):**

- `services.home_id` es `NOT NULL` desde `migrations/0004_create_services.up.sql:3`; columnas actuales: `id, home_id, name, institution, currency_id, frequency, suggested_amount, active, icon_key, deleted_at, created_at, updated_at, billing_type, billing_day, auto_generate, institution_id, institution_analyzer_id, start_date, end_date, is_recurring, webhook_uuid, last_webhook_request, automation_account_id`.
- `models.Service` expone `HomeID int64` (`internal/models/service.go:7`) y `ServiceService.validate` exige `HomeID != 0` (`internal/services/service.go:299`); el handler mapea `home_id` a int64 (`internal/api/service_handlers.go:28`).
- `auto_services` (`migrations/0010`, `0012`) asocia auto ↔ servicio con `coverage_type` obligatorio, póliza, certificado y aseguradora. `AutoServiceStorage.ListAvailableServices` ofrece servicios de instituciones con categoría `insurance` sin filtrar por ámbito (`internal/storage/auto_service.go:169-185`).
- Las facturas **no** guardan `home_id`: la casa se deriva del servicio. `BillStorage.ListPendingWithDetails` usa `JOIN homes h ON h.id = s.home_id` (`internal/storage/bill.go:277`) y `ListServiceBillsByPeriod` también (`internal/storage/service_bill.go:34`). Ambas consultas descartan filas con `home_id NULL`.
- `realestate.portfolio.ExpensesByHome` agrupa por `s.home_id` y escanea a `int64` (`internal/modules/realestate/portfolio/storage.go:36-58`): un `NULL` produciría error de scan, no solo una fila omitida.
- `institutions` no tiene ámbito; solo `name UNIQUE`, `category_id` y timestamps (`migrations/0008_create_institutions.up.sql`).
- El formulario de servicio elige la casa como primer campo y la institución sin filtro (`frontend/src/pages/ServiceFormPage.tsx:258-292`); el listado resuelve el nombre de casa desde `homes` (`frontend/src/pages/ServicesPage.tsx:205,238`).
- `AddInsuranceModal` consume `GET /api/autos/{id}/available-services` (`frontend/src/components/AddInsuranceModal.tsx:36`).
- El migrador ejecuta cada `.up.sql` dentro de una transacción (`internal/db/db.go:64-81`) y la conexión usa `_pragma=foreign_keys(1)` (`internal/db/db.go:16`). El driver es `modernc.org/sqlite v1.32.0` (SQLite ≈ 3.45), que **no** soporta `ALTER COLUMN ... DROP NOT NULL` (introducido en 3.53.0).
- SPEC-091 ya cubre pólizas, ciclos y renovación desde el detalle del servicio; esta spec **no** los modifica. SPEC-144 ya agregó el alta rápida de institución y el `?home=`; se reutilizan.

**Investigación externa (consultada 2026-11-28):**

- Las apps de finanzas personales open source no modelan "gasto imputado a casa/vehículo": Firefly III usa reglas de texto sobre `bills`, Actual Budget usa una cuenta opcional en `schedules`, HomeBank resuelve el costo del vehículo con categorías y GnuCash con cuentas de gasto. Fuentes: [Firefly III `Bill.php`](https://github.com/firefly-iii/firefly-iii/blob/develop/app/Models/Bill.php), [Actual `schedule.d.ts`](https://cdn.jsdelivr.net/npm/@actual-app/core@26.8.1/@types/src/types/models/schedule.d.ts), [HomeBank FAQ](https://www.gethomebank.org/en/faq.php), [GnuCash SQL](https://wiki.gnucash.org/wiki/SQL). Conclusión: si la imputación es una feature de primera clase, conviene una FK real y no una categoría.
- Para asociaciones polimórficas en SQL, la opción con integridad referencial es el **exclusive arc**: dos FKs nullable + `CHECK` de exclusividad. El patrón `entity_type`/`entity_id` no permite FK ni detectar huérfanos. Fuentes: [SQLite foreign keys](https://www.sqlite.org/foreignkeys.html), [Karwin en StackOverflow](https://stackoverflow.com/questions/922184/why-can-you-not-have-a-foreign-key-in-a-polymorphic-association), [Hashrocket](https://hashrocket.com/blog/posts/modeling-polymorphic-associations-in-a-relational-database), [mironsoft](https://www.mironsoft.de/en/blog/sql-polymorphic-associations-in-sql-design).
- El patrón de proveedores con múltiples capacidades es N:M (`provider_scopes`), como los `products` de Plaid o las líneas de negocio de seguros ([Plaid Institutions](https://plaid.com/docs/api/institutions/), [glosario LOB](https://getlapidar.com/glossary/line-of-business/)). Se documenta como alternativa; la UX pedida por el usuario es un único selector `Casa/Auto/Ambos`, que se modela con un enum.
- UX: los wizards reducen errores en procesos infrecuentes, pero agregan clics; los defaults casi nunca se cambian, por lo que el default debe ser el correcto ([NN/g Wizards](https://www.nngroup.com/articles/wizards/), [NN/g EAS](https://www.nngroup.com/articles/eas-framework-simplify-forms/), [GOV.UK question pages](https://design-system.service.gov.uk/patterns/question-pages/)).
- SQLite: quitar `NOT NULL` requiere rebuild en versiones < 3.53.0 y agregar un `CHECK` multi-columna también lo requiere; el procedimiento oficial es el de 12 pasos y advierte no renombrar la tabla vieja primero porque corrompe referencias ([SQLite ALTER TABLE](https://www.sqlite.org/lang_altertable.html)).

### 4.2 Opciones evaluadas

| Opción | Pros | Contras | Decisión |
|---|---|---|---|
| Dos FKs nullable (`home_id`, `auto_id`) + `CHECK` de exclusividad | Integridad real, `ON DELETE`/FK de SQLite, queries simples, sin dispatch | Rebuelta de tabla en la migración | ✅ Seleccionada |
| `entity_type` + `entity_id` | Agregar tipos no toca esquema | Sin FKs, huérfanos, joins condicionales | ❌ Rechazada |
| Tabla puente `service_targets` | N:M y tipos futuros | Tabla y joins extra; hoy solo hay 2 destinos y el destino es único | ❌ Rechazada |
| Mantener `home_id NOT NULL` y solo marcar `scope` | Cero migración estructural | Un servicio de auto seguiría exigiendo casa y el gasto seguiría ligado a ella | ❌ Rechazada |
| `scope` enum único en `institutions` (`home/auto/both`) | Es exactamente la UX pedida; una columna; default `both` no rompe nada | No modela "solo auto y hogar" sin `both` (sí lo hace) ni un tercer tipo sin migración | ✅ Seleccionada |
| N:M `provider_scopes(institution_id, scope)` | Extensible a más tipos; patrón de industria | Más tabla/joins y una UI multi-select que el usuario no pidió | ❌ Rechazada (documentada para el futuro) |
| Wizard de 2 pasos para el alta | Menos errores en procesos infrecuentes | Nuevo patrón de UI, más clics y rutas; el formulario actual es de una página | ❌ Rechazada |
| Formulario único con `Tipo de servicio` primero (default Casa) | Cumple "preguntar antes de la casa", cero rutas nuevas, reutiliza el form | El usuario puede cambiar el tipo y perder el destino elegido (se limpia) | ✅ Seleccionada |
| `bills.scope`/`bills.auto_id` como snapshot | Preserva la imputación histórica ante un cambio de ámbito | Duplica el destino y se desincroniza; hoy la casa ya es derivada | ❌ Rechazada |

### 4.3 Decisiones arquitectónicas (ADRs)

**ADR-001: Exclusive arc con `home_id`/`auto_id` nullable y `CHECK` de exclusividad**
- **Contexto**: el servicio tiene exactamente un destino (casa o vehículo) y se necesita integridad referencial en SQLite.
- **Decisión**: `scope` explícito + dos FKs nullable + `CHECK` que exige exactamente una. `scope` es redundante con las FKs pero hace explícita la intención y permite indexar/filtrar sin `CASE`.
- **Consecuencias**: agregar un tercer tipo requiere rebuild; se acepta porque el dominio tiene dos destinos y el `CHECK` detecta datos inconsistentes.

**ADR-002: El gasto se imputa por derivación, no por snapshot**
- **Contexto**: las facturas no guardan `home_id`; la casa siempre se derivó del servicio.
- **Decisión**: los reportes filtran por `services.scope`/`home_id`; no se agrega `bills.scope`. Cambiar el ámbito re-imputa también el histórico y por eso exige confirmación explícita (REQ-011).
- **Consecuencias**: una sola fuente de verdad y cero riesgo de desincronización. El usuario debe entender que el cambio es retroactivo; el modal lo dice.

**ADR-003: `services.auto_id` es el destino de costo; `auto_services` sigue siendo la ficha de la póliza**
- **Contexto**: `auto_services` es N:M y exige `coverage_type`, por lo que no sirve como destino único ni para servicios de auto que no son seguros.
- **Decisión**: `services.auto_id` identifica el vehículo al que se imputa el gasto. Cuando el servicio es de una institución de categoría `insurance`, la creación agrega además la fila de `auto_services` con los datos de póliza.
- **Consecuencias**: un servicio de auto pertenece a un solo vehículo; una póliza compartida se modela con un servicio por vehículo (REQ-020 fuera de alcance). La pestaña Pólizas de un servicio `auto` muestra solo el vehículo destino y no permite agregar otros.

**ADR-004: Compatibilidad sin backfill de ámbito**
- **Contexto**: existen seguros de auto creados como servicios de casa y asociados vía `auto_services`.
- **Decisión**: la migración deja todo `scope='home'`. El formulario de edición detecta `auto_services` y ofrece el cambio (REQ-018); no se reescribe el destino de forma silenciosa.
- **Consecuencias**: los gastos históricos no cambian de casa sin acción del usuario. Un seguro existente sigue contando como gasto de casa hasta que el usuario lo mueva.

**ADR-005: Visibilidad de institución como filtro blando, no como constraint**
- **Contexto**: una institución puede cambiar de ámbito y dejar servicios existentes apuntándola.
- **Decisión**: el backend no rechaza un servicio cuya institución no coincide con el ámbito; el `Select` filtra y el formulario avisa. En edición, la institución actual siempre se incluye.
- **Consecuencias**: no se rompen datos legacy ni se fuerza una migración de instituciones; el usuario ve el aviso y decide.

---

## 5. Diseño Técnico

### 5.1 Diagrama de arquitectura

```
[ServiceFormPage]
  ├── Tipo de servicio (home|auto) ── primer campo
  ├── scope=home → Select Casa ─────────────┐
  ├── scope=auto → Select Vehículo + póliza │
  └── Select Institución (filtrado por scope de institución)
        │
        ▼
POST/PUT /api/services ──► ServiceService.validate (scope, home/auto, policies)
        │                        │
        │                        ├── scope=auto + policy ──► tx: services + auto_services
        │                        └── scope=home ──────────► services (comportamiento actual)
        ▼
   SQLite: services(scope, home_id?, auto_id?) + institutions(scope)

Reportes:
  Gastos por casa  ──► bills ⋈ services WHERE services.home_id IS NOT NULL
  Facturas del mes ──► bills ⋈ services LEFT JOIN homes LEFT JOIN autos → target_label
```

### 5.2 Componentes

#### 5.2.1 `internal/models/service.go`
- **Responsabilidad**: exponer `Scope string`, `AutoID *int64` y `HomeID *int64`.
- **Cambio**: `HomeID` pasa a `*int64` para representar `NULL`; se agrega `AutoID *int64` y `Scope string` con `json:"scope"` y `json:"auto_id,omitempty"`.
- **Ubicación**: `internal/models/service.go`.

#### 5.2.2 `internal/models/institution.go`
- **Responsabilidad**: exponer `Scope string` (`home|auto|both`).
- **Ubicación**: `internal/models/institution.go`.

#### 5.2.3 `internal/storage/service.go`
- **Responsabilidad**: CRUD con `scope`/`auto_id`, filtros por `scope`, y creación transaccional con la póliza.
- **Interfaz nueva**:
  - `CreateWithPolicy(ctx, svc *models.Service, policy *models.AutoServicePolicy) (*models.Service, error)` — abre tx, inserta servicio y (si `policy != nil`) `auto_services`; rollback ante error.
  - `List(ctx, homeID *int64, scope *string)` — `homeID` y `scope` opcionales.
- **Nota**: `serviceColumns` y `serviceColumnsQualified` deben incluir `scope` y `auto_id`; el `scanService` debe manejar `sql.NullInt64` para `home_id` y `auto_id`.

#### 5.2.4 `internal/services/service.go`
- **Responsabilidad**: validar el ámbito.
- **Reglas**:
  - `scope` vacío ⇒ `home` (compatibilidad con clientes viejos).
  - `home` ⇒ `home_id > 0`, `home_id` existe, `auto_id` nulo.
  - `auto` ⇒ `auto_id > 0`, el auto existe, `home_id` nulo; si viene `policy`, validar `coverage_type` en `daños_a_terceros|full_cover` y crear la póliza.
  - `PUT` con cambio de ámbito y facturas existentes ⇒ exigir `confirm_scope_change`.
  - Al cambiar a `home`, limpiar `auto_id`.
  - Al cambiar a `auto`, limpiar `home_id` y exigir que exista **como máximo una** póliza en `auto_services`; si hay pólizas de varios autos, responder `409 service_has_multiple_autos` e indicar que se quiten las sobrantes antes del cambio (evita pólizas ocultas). Si hay una sola, debe coincidir con `auto_id`; si no, responder `409 auto_mismatch` y pedir que se elija el auto de la póliza.
- **Ubicación**: `internal/services/service.go`.

#### 5.2.5 `internal/services/institution.go` y `internal/storage/institution.go`
- **Responsabilidad**: persistir y validar `scope` (`home|auto|both`, default `both`), y filtrar el listado por `?scope=`.
- **Ubicación**: `internal/services/institution.go`, `internal/storage/institution.go`.

#### 5.2.6 `internal/storage/service_bill.go`
- **Responsabilidad**: no perder facturas de auto en la vista global, exponer el destino y no romper la proyección.
- **Cambio**:
  - `ListServiceBillsByPeriod`: `JOIN homes` pasa a `LEFT JOIN homes`; agregar `LEFT JOIN autos a ON a.id = s.auto_id`; `HomeID *int64`, `TargetType`, `TargetLabel` en `ServiceBillDetail`. El filtro `home_id` sigue aplicando sobre `s.home_id` (los `NULL` no matchean).
  - `ServiceBillsSummary`: sin cambio de contrato; los totales sin filtro ahora incluyen autos y el filtro por casa los excluye (documentar).
  - `ListServiceBillsForProjection` y `ListRecurringServicesForProjection`: `ProjectionServiceRow.HomeID` pasa a `*int64` (o se agrega `scope` y se excluye explícitamente del cálculo por casa) para que un servicio auto recurrente no rompa el scan (`:213,:236`).
- **Ubicación**: `internal/storage/service_bill.go`.

#### 5.2.7 `internal/modules/realestate/portfolio/storage.go`
- **Responsabilidad**: excluir servicios sin casa del resumen por vivienda.
- **Cambio**: `WHERE s.home_id IS NOT NULL` en `ExpensesByHome` (y en cualquier query que escanee `s.home_id` a `int64`).
- **Ubicación**: `internal/modules/realestate/portfolio/storage.go`.

#### 5.2.8 `internal/storage/bill.go`
- **Responsabilidad**: pendientes con contexto de destino, sin ocultar obligaciones de pago.
- **Cambio**: `ListPendingWithDetails` pasa a `LEFT JOIN homes` + `LEFT JOIN autos a ON a.id = s.auto_id`; `HomeID` se escanea con `sql.NullInt64` (0 si es auto) y `HomeName` se resuelve con `COALESCE(h.name, <label del auto>, '')`. `groupByHome` del email y Telegram ya agrupa por `HomeName`, por lo que las facturas de auto aparecen bajo el vehículo. Agregar `TargetType` (`home|auto`) al DTO para que el frontend distinga.
- **Ubicación**: `internal/storage/bill.go`, `internal/models/bill.go`.

#### 5.2.9 `internal/api/service_handlers.go`, `institution_handlers.go`, `auto_service_handlers.go`
- **Responsabilidad**: parsear `scope`, `auto_id`, `policy`, `confirm_scope_change` y `?scope=`; mapear errores a `400/404/409`.
- **Ubicación**: `internal/api/`.

#### 5.2.10 Frontend
- `frontend/src/pages/ServiceFormPage.tsx`: primer campo `Tipo de servicio`; render condicional de casa/vehículo; bloque de póliza cuando el servicio es de una institución `insurance`; filtro de instituciones por ámbito; modal de confirmación de cambio de ámbito; aviso de vehículos asociados (REQ-018); alta rápida con `scope='both'`.
- `frontend/src/pages/ServicesPage.tsx`: destino en la card (`Casa X` o `Marca Modelo (placa)`); resolución de autos con `api.autos.list()` una vez; filtro `?scope=` (P1).
- `frontend/src/pages/InstitutionsPage.tsx` / `InstitutionFormPage.tsx`: `Select` de visibilidad, badge en la card y filtro (P1).
- `frontend/src/components/AddInsuranceModal.tsx`: servicios disponibles filtrados por `scope='auto'` e institución `auto|both`; estado vacío con enlace (REQ-017).
- `frontend/src/types/index.ts`, `frontend/src/api/index.ts`, `frontend/public/i18n/{es,en}.json`.

### 5.3 Modelo de datos

```
Entidad: services (rebuild en 0064)
- id: INTEGER PK
- scope: TEXT NOT NULL DEFAULT 'home' CHECK (scope IN ('home','auto'))
- home_id: INTEGER NULL REFERENCES homes(id)
- auto_id: INTEGER NULL REFERENCES autos(id)
- ... (todas las columnas actuales se conservan)
- CHECK (
    (scope = 'home' AND home_id IS NOT NULL AND auto_id IS NULL)
    OR
    (scope = 'auto' AND home_id IS NULL AND auto_id IS NOT NULL)
  )
- Índices: idx_services_scope(scope), idx_services_home_id(home_id), idx_services_auto_id(auto_id)

Entidad: institutions (ALTER)
- scope: TEXT NOT NULL DEFAULT 'both' CHECK (scope IN ('home','auto','both'))
- Índice: idx_institutions_scope(scope)

Entidad: auto_services (sin cambios)
- Sigue siendo la ficha de la póliza: auto_id, service_id, coverage_type, policy_number,
  certificate, insurer_number, UNIQUE(auto_id, service_id)

Entidad: auto_rentals (0065, ampliación)
- id, auto_id → autos(id), start_date, end_date (inclusivo), daily_amount,
  currency_id → currencies(id), status (pending|paid), tenant, notes, paid_at,
  created_at, updated_at
- CHECK (end_date >= start_date), CHECK (daily_amount >= 0)
- Índices: auto_id, (start_date, end_date), status

Entidad: auto_inspections (ALTER en 0066)
- amount: REAL NOT NULL DEFAULT 0 CHECK (amount >= 0)
- currency_id: INTEGER NULL REFERENCES currencies(id)
- El costo se imputa al mes de performed_at en el resumen financiero del auto.

Entidad: autos y homes (ALTER en 0067)
- photo_updated_at: DATETIME NULL
- La foto vive en DATA_DIR/photos/{autos|homes}/{id}.jpg; la columna solo versiona la URL.
```

**Migración `0064_services_scope_institutions_scope`**:
1. `PRAGMA defer_foreign_keys=ON` al inicio del archivo (el migrador abre una tx y `foreign_keys` no se puede cambiar dentro de ella).
2. Crear `services_new` con el esquema final y el `CHECK`.
3. `INSERT INTO services_new SELECT ... FROM services` (lista explícita de las 23 columnas + `'home'` para `scope` + `NULL` para `auto_id`).
4. `DROP TABLE services`; `ALTER TABLE services_new RENAME TO services`.
5. Recrear `idx_services_home_id`, `idx_services_deleted_at`, `idx_services_webhook_uuid`, `idx_services_automation_account_id` + los nuevos.
6. `ALTER TABLE institutions ADD COLUMN scope TEXT NOT NULL DEFAULT 'both' CHECK (scope IN ('home','auto','both'))`; crear `idx_institutions_scope`.
7. `PRAGMA foreign_key_check` (debe devolver 0 filas) antes del commit.
- **Down**: rebuild de `services` con `home_id NOT NULL`; antes, `UPDATE services SET home_id = (SELECT MIN(id) FROM homes) WHERE home_id IS NULL` (pérdida documentada); eliminar `auto_id`/`scope` y el `scope` de instituciones (dropear `idx_institutions_scope` antes del `DROP COLUMN`).
- **Riesgo técnico**: si `DROP TABLE services` falla por FKs en el driver (`modernc.org/sqlite v1.32.0`), el fallback aprobado es que `internal/db.Migrate` ejecute `PRAGMA foreign_keys=OFF` en la conexión **antes** de `BEGIN` y lo restaure después, cubierto por un test. No se permite `PRAGMA writable_schema`.
- **Test obligatorio**: `internal/db/migrate_064_test.go` siembra casa + servicio + factura + `auto_services` + `service_cycles`, aplica 0064, verifica que no se perdió ninguna fila, que `scope='home'`, que `foreign_key_check` está vacío y que el `down` restaura `NOT NULL`.

**Migración `0066_auto_inspection_cost`**:
1. `ALTER TABLE auto_inspections ADD COLUMN amount REAL NOT NULL DEFAULT 0 CHECK (amount >= 0)`.
2. `ALTER TABLE auto_inspections ADD COLUMN currency_id INTEGER NULL REFERENCES currencies(id)`.
- **Down**: eliminar `currency_id` y `amount`; la pérdida del costo queda documentada.
- **Test obligatorio**: `internal/db/migrate_066_test.go` verifica las columnas, inserta una inspección con costo y moneda, rechaza `amount` negativo y comprueba que el `down` elimina ambas columnas.

**Migración `0067_entity_photos`**:
1. `ALTER TABLE autos ADD COLUMN photo_updated_at DATETIME`.
2. `ALTER TABLE homes ADD COLUMN photo_updated_at DATETIME`.
- **Down**: eliminar las dos columnas; los archivos de foto quedan huérfanos y se documenta la pérdida.
- **Test obligatorio**: `internal/db/migrate_067_test.go` verifica las columnas en ambas tablas, escribe una versión y comprueba que el `down` las elimina.

### 5.4 APIs / Contratos

#### `POST /api/services`

**Request**:
```json
{
  "scope": "auto",
  "auto_id": 3,
  "name": "Seguro Demo Auto",
  "institution_id": 5,
  "currency_id": 1,
  "frequency": "yearly",
  "suggested_amount": 320.00,
  "active": true,
  "icon_key": "insurance",
  "billing_type": "fixed",
  "policy": {
    "coverage_type": "daños_a_terceros",
    "policy_number": "POL-DEMO-001",
    "certificate": null,
    "insurer_number": "ASE-DEMO-01"
  }
}
```

**Response 201**: el servicio creado con `scope`, `auto_id`, `home_id: null` y `current_bill_generated` (si `active`).

**Errores**:
```json
{ "error": "invalid_request", "message": "scope=auto requiere auto_id" }
{ "error": "invalid_request", "message": "scope=home requiere home_id" }
{ "error": "not_found", "message": "el auto seleccionado no existe" }
{ "error": "invalid_value", "message": "coverage_type inválido" }
```

#### `PUT /api/services/{id}`

Acepta los mismos campos. Si cambia `scope` y el servicio tiene facturas:
```json
{ "error": "scope_change_requires_confirmation", "message": "el cambio de ámbito recalcula los reportes históricos; enviá confirm_scope_change=true" }
```

#### `GET /api/services?home_id=&scope=`

- `home_id` filtra por casa (comportamiento actual).
- `scope=home|auto` filtra por ámbito; sin parámetro devuelve todos.
- Cada item incluye `scope` y `auto_id`.

#### `GET /api/institutions?scope=home|auto`

- Sin parámetro: todas.
- Con `scope=home`: `scope IN ('home','both')`; con `scope=auto`: `scope IN ('auto','both')`.
- Cada item incluye `scope`.

#### `POST/PUT /api/institutions`

```json
{ "name": "Aseguradora Demo", "category_id": 3, "scope": "auto" }
```
`scope` ausente ⇒ `both` en creación; en `PUT`, ausente conserva el actual.

#### `GET /api/service-bills?year=&month=&home_id=`

`ServiceBillDetail` agrega:
```json
{
  "home_id": null,
  "home_name": "",
  "target_type": "auto",
  "target_label": "Toyota Hilux (DEMO-001)"
}
```
`home_id` pasa a `*int64`; `target_type` es `home|auto`; `target_label` es el nombre de la casa o `Marca Modelo (placa)`.

#### `DELETE /api/autos/{id}/services/{service_id}`

```json
{ "error": "service_requires_auto", "message": "el servicio tiene este vehículo como destino; cambiá el tipo de servicio antes de quitarlo" }
```

#### Alquileres de vehículos (ampliación)

`GET /api/autos/{id}/rentals`, `POST /api/autos/{id}/rentals`,
`PUT /api/autos/{id}/rentals/{rental_id}`, `DELETE /api/autos/{id}/rentals/{rental_id}`.

```json
{
  "start_date": "2026-01-30",
  "end_date": "2026-02-02",
  "daily_amount": 100,
  "currency_id": 1,
  "status": "paid",
  "tenant": "Cliente Demo",
  "notes": "Entrega en aeropuerto"
}
```

La respuesta agrega `days` (inclusivo) y `total` (`daily_amount × days`).

`GET /api/autos/finance/summary?year=2026&month=1`:

```json
{
  "year": 2026,
  "month": 1,
  "autos": [{
    "auto_id": 1,
    "name": "Toyota Demo Hilux Demo (DEMO-001)",
    "income": [{ "currency": "NIO", "amount": 200 }],
    "expenses": [{ "currency": "NIO", "amount": 50 }],
    "net": [{ "currency": "NIO", "amount": 150 }],
    "pending_income": [],
    "pending_expenses": [{ "currency": "NIO", "amount": 50 }]
  }],
  "totals": { "income": [], "expenses": [], "net": [], "pending_income": [], "pending_expenses": [] }
}
```

### 5.5 Dependencias

- **Internas**: `models.Service`, `models.Institution`, `models.AutoRental`, `storage/service.go`, `storage/institution.go`, `storage/service_bill.go`, `storage/bill.go`, `storage/auto_rental.go`, `services/service.go`, `services/institution.go`, `services/auto_rental.go`, `api/service_handlers.go`, `api/institution_handlers.go`, `api/auto_service_handlers.go`, `api/auto_rental_handlers.go`, `internal/modules/realestate/portfolio/storage.go`, `internal/mcp/tools/entities/*`, `internal/mcp/tools/bills/*`, `internal/mcp/tools/autos/*`.
- **Externas**: ninguna nueva.

---

## 6. Impacto en tools MCP

> Obligatorio (`DELIV-MCP-IMPACT`). Verificado con `./scripts/check-mcp-impact.sh --files ...` y validado por subagente (`DELIV-MCP-IMPACT-SUBAGENT`).

### 6.1 Veredicto

**Sí hay impacto MCP**, y es alto porque el cambio toca `internal/models/`, `migrations/` e `internal/storage/service.go`, que están en `shared.affects_all` del manifiesto. El analizador marcará **las 75 tools**; por eso se nombran todas en 6.3, igual que en SPEC-165.

### 6.2 Tools con impacto funcional

| Tool | ¿Afectada? | Motivo / ruta de dependencia | Contrato |
|---|---|---|---|
| `services_create` | **Sí — rompe** | Tool (`entities/services.go:54-58`) → `POST /api/services` → `ServiceService.validate` (`services/service.go:299`) → `ServiceStorage.Create` → `migrations/0004:3`. Hoy exige `home`/`home_id`; pasa a aceptar `scope`, `auto`/`auto_id` y `policy` | **Cambia**: nuevos inputs `scope`, `auto`, `auto_id`, `policy`; `home`/`home_id` exigidos solo con `scope=home` (default) |
| `services_get` | **Sí — 500** | Tool → `GET /api/services/{id}` → `ServiceStorage.scanService` (`storage/service.go:178`) escanea `home_id` en `int64`; con `NULL` falla | **Cambia**: `home_id` pasa a `*int64`; agrega `scope` y `auto_id` |
| `services_update` | **Sí — nueva** | Tool → `GET /api/services/{id}` + `PUT /api/services/{id}` → `ServiceService.UpdateWithPolicy` | **Nueva**: edición parcial con merge, cambio de ámbito y `confirm_scope_change`; 409 de ámbito |
| `services_delete` | **Sí — nueva** | Tool → `GET /api/services/{id}` + `DELETE /api/services/{id}` → soft delete | **Nueva**: `dry_run` default true; exige compuerta de escritura |
| `institutions_update` | **Sí — nueva** | Tool → `GET /api/institutions` + `PUT /api/institutions/{id}` → `InstitutionService.Update` | **Nueva**: merge de `name`, `category` y `scope` |
| `institutions_delete` | **Sí — nueva** | Tool → `GET /api/institutions` + `DELETE /api/institutions/{id}` | **Nueva**: `dry_run` default true; rechaza instituciones en uso |
| `auto_rentals_list` | **Sí — nueva** | Tool → `GET /api/autos/{id}/rentals` → `AutoRentalStorage.ListByAuto` | **Nueva**: lectura de alquileres diarios |
| `auto_rentals_create` | **Sí — nueva** | Tool → `POST /api/autos/{id}/rentals` → `AutoRentalService.Create` | **Nueva**: rango inclusivo, total calculado, `dry_run` |
| `auto_rentals_update` | **Sí — nueva** | Tool → `GET/PUT /api/autos/{id}/rentals/{rental_id}` | **Nueva**: merge parcial, `dry_run` |
| `auto_rentals_delete` | **Sí — nueva** | Tool → `GET/DELETE /api/autos/{id}/rentals/{rental_id}` | **Nueva**: `dry_run` default true |
| `autos_finance_summary` | **Sí — nueva** | Tool → `GET /api/autos/finance/summary` → `AutoRentalService.Summary` | **Nueva**: lectura de ingresos/gastos/neto por auto |
| `entities_search` | **Sí — inconsistente** | Tool (`entities/search.go:140-147`) hace `home := service.HomeID` y devuelve `home_id=0`; no expone `scope` en servicios ni instituciones | **Cambia**: `home_id` nullable; agrega `scope`/`auto_id` al servicio y `scope` a la institución; filtro `scope` opcional |
| `institutions_create` | **Sí — incompleto** | Tool (`entities/institutions.go`) → `POST /api/institutions` → `InstitutionService.Create` → `InstitutionStorage.Create` | **Cambia**: input opcional `scope` (`home|auto|both`, default `both`); la respuesta lo incluye |
| `autos_insurance_register` | **Sí — inconsistente** | Tool (`autos/insurance.go:55-77`) → `GET /api/autos/{id}/available-services` → `AutoServiceStorage.ListAvailableServices` (`storage/auto_service.go:168-185`) | **Cambia el comportamiento**: solo servicios `scope='auto'` de instituciones `auto|both`; el schema no cambia. Documentar en `autos.md` |
| `bills_list` | **Sí — 500 por dependencia** | Tool (`bills/list.go:78`) llama `GetService` para el nombre; con `home_id NULL` falla el scan. La factura en sí no cambia | **Sin cambio de schema**; se arregla `scanService` |
| `bills_by_month` | **Sí — omite datos** | Tool (`billviews/billviews.go:59-84`) → `GET /api/service-bills` → `ListServiceBillsByPeriod` (`storage/service_bill.go:34`) usa `JOIN homes` **INNER** | **Cambia**: `home_id` nullable; agrega `target_type` y `target_label` |
| `bills_summary` | **Sí — semántica** | `service_bill.go:99-155`: el filtro por casa excluye autos; los totales globales ahora incluyen servicios de auto | **Sin cambio de schema**; se documenta el nuevo significado |
| `bills_projection` | **Sí — 500** | `service_bill.go:211-253` selecciona `s.home_id` y lo escanea en `ProjectionServiceRow.HomeID int64` (`:236`); un servicio auto recurrente rompe la proyección | **Sin cambio de schema**; `HomeID` nullable o exclusión explícita |
| `autos_list`, `autos_create`, `autos_update`, `autos_maintenance_register`, `autos_inspection_register`, `autos_inspection_alerts` | **Sí — dependencia de manifiesto** | Las seis declaran `internal/storage/auto_service.go` y/o `internal/services/auto_service.go` en `dependencies`; el filtro por ámbito se implementa ahí. Sus schemas no cambian | **Sin cambios** |
| `bills_generate`, `bills_pay` | No | Operan por `service_id`; no leen `home_id` | Sin cambios (verificar con tests) |
| `homes_create`, `homes_update` | No | No dependen de servicios ni del ámbito de instituciones | Sin cambios |

### 6.3 Tools nombradas por el gate (las 75 del manifiesto)

`bills_list`, `bills_generate`, `bills_pay`, `homes_create`, `homes_update`, `institutions_create`, `banks_create`, `services_create`, `entities_search`, `autos_list`, `autos_create`, `autos_update`, `autos_maintenance_register`, `autos_inspection_register`, `autos_insurance_register`, `bank_accounts_search`, `bank_accounts_create`, `bank_accounts_update`, `credit_cards_search`, `credit_cards_create`, `credit_cards_update`, `pension_month_summary`, `pension_catalogs_list`, `rental_leases_list`, `rental_lease_get`, `rental_home_status`, `rental_portfolio_summary`, `debt_bills_list`, `credit_card_statements_list`, `credit_card_statements_get`, `home_maintenance_list`, `home_maintenance_labor_register`, `home_maintenance_supplies_register`, `home_maintenance_create`, `home_maintenance_item_move`, `home_maintenance_get`, `home_maintenance_update`, `home_maintenance_item_update`, `home_maintenance_item_delete`, `autos_inspection_alerts`, `bills_by_month`, `bills_summary`, `bills_projection`, `services_get`, `automation_accounts_list`, `automation_runs_list`, `alerts_list`, `settings_status`, `budget_categories_list`, `budget_accounts_list`, `budget_transactions_create`, `budget_transactions_list`, `budget_month_view`, `home_work_request_list`, `home_work_request_get`, `home_work_request_create`, `home_work_request_update`, `home_work_request_convert`, `home_work_request_status`, `home_work_request_attachment_list`, `home_work_request_attachment_upload_link`, `home_work_request_attachment_add`, `home_work_request_attachment_delete`, `services_update`, `services_delete`, `institutions_update`, `institutions_delete`, `auto_rentals_list`, `auto_rentals_create`, `auto_rentals_update`, `auto_rentals_delete`, `autos_finance_summary`, `auto_inspections_list`, `auto_inspections_update`, `auto_inspections_delete`.

Las restantes no tienen impacto funcional: solo aparecen por `shared.affects_all` (`internal/models/`, `migrations/`, `internal/mcp/api/`).

### 6.4 Cobertura CRUD

`DELIV-MCP-CRUD`: toda entidad CRUD tocada por esta spec tiene tools MCP para crear, leer/listar, editar y eliminar. Manifiesto: `docs/mcp/tools/crud-coverage.json`.

| Entidad | Create | Read / List | Update | Delete |
|---|---|---|---|---|
| `services` | `services_create` | `services_get` / `entities_search` | `services_update` | `services_delete` |
| `institutions` | `institutions_create` | `entities_search` | `institutions_update` | `institutions_delete` |
| `auto_rentals` | `auto_rentals_create` | `auto_rentals_list` | `auto_rentals_update` | `auto_rentals_delete` |
| `auto_inspections` | `autos_inspection_register` | `auto_inspections_list` | `auto_inspections_update` | `auto_inspections_delete` |

Además, `autos_finance_summary` expone la lectura del resumen de ingresos/gastos por vehículo. El guardrail `./scripts/check-mcp-crud-coverage.sh --staged` valida que las operaciones apunten a tools existentes con la anotación correcta, que las migraciones 0064/0065/0066 estén declaradas y que esta sección exista.

### 6.5 Manifiesto, contrato y documentación

- **Manifest**: `docs/mcp/tools/impact.json` — actualizar `dependencies`, `endpoints` y `tests` de `services_create`, `services_get`, `entities_search`, `institutions_create`, `autos_insurance_register`, `bills_list`, `bills_by_month`, `bills_summary` y `bills_projection`; agregar las 9 tools nuevas (`services_update`, `services_delete`, `institutions_update`, `institutions_delete`, `auto_rentals_list`, `auto_rentals_create`, `auto_rentals_update`, `auto_rentals_delete`, `autos_finance_summary`, `auto_inspections_list`, `auto_inspections_update`, `auto_inspections_delete`). Agregar `internal/api/mcp_backend_contract_test.go` a `tests` de las tools de alta/búsqueda que hoy no lo incluyen.
- **Cobertura CRUD**: `docs/mcp/tools/crud-coverage.json` — declarar `services`, `institutions`, `auto_rentals` y `auto_inspections` con sus operaciones y migraciones; el hook `./scripts/check-mcp-crud-coverage.sh --staged` lo valida (`DELIV-MCP-CRUD`).
- **Contrato**: `docs/mcp/tools/contracts.json` — regenerar con `go test ./internal/mcp/tools/all -run TestToolContracts -update-contracts` y revisar el diff.
- **DTOs MCP**: `internal/mcp/api/types.go` (`Service.HomeID *int64`, `Scope`, `AutoID`), `internal/mcp/api/entities.go` (`Institution.Scope`, `InstitutionCreateRequest.Scope`, `ServiceCreateRequest` con `Scope`/`AutoID` y `HomeID` opcional).
- **Filtros**: el filtro por ámbito en `entities_search` se resuelve en el cliente sobre el campo `scope` para **no** cambiar las firmas de `ListServices`/`ListInstitutions` ni el `contractAPI`. Si se opta por el filtro en servidor, actualizar `api.API` y `contractAPI`.
- **`services_create`**: resolver `auto`/`auto_id` con un helper análogo a `resolveHome` (`entities/resolve.go`); la validación de duplicado (`entities/services.go:125-135`) deja de usar `ListServices(ctx, &home.ID)` y pasa a comparar por `scope` + `auto_id` (o `home_id`), incluyendo el hint con el `auto_id`. `home`/`home_id` solo se exigen con `scope=home` (default); `auto`/`auto_id` con `scope=auto`.
- **Docs**: `docs/mcp/tools/entities.md`, `bills.md`, `autos.md`, `docs/mcp/tools/README.md`, `docs/mcp/README.md` y `docs/mcp/tools/crud-coverage.json`. Delegar la redacción a un subagente (`DELIV-MCP-DOCS-SUBAGENT`).
- **Tests**: ampliar `TestMCPBackendContract` con un servicio `scope='auto'` (fixture directo: el `INSERT` sigue funcionando porque `scope` tiene default `'home'`), `GetService` con `home_id:null`, `ListBills`/`GenerateBills`/`PayBills` por `service_id` y `service-bills` con destino auto.

**Validación subagente**: `explore` — sesión `ses_ddab09d5effeAPsmHROYzVCIZH` — veredicto original: sí hay impacto MCP; 9 tools con cambio funcional o de contrato (`services_create`, `services_get`, `entities_search`, `institutions_create`, `autos_insurance_register`, `bills_list`, `bills_by_month`, `bills_summary`, `bills_projection`) y 6 tools de autos por dependencia de manifiesto. La ampliación CRUD suma 9 tools (`services_update`, `services_delete`, `institutions_update`, `institutions_delete`, `auto_rentals_list`, `auto_rentals_create`, `auto_rentals_update`, `auto_rentals_delete`, `autos_finance_summary`); el costo de inspección suma 3 tools (`auto_inspections_list`, `auto_inspections_update`, `auto_inspections_delete`) y la migración 0066; el gate marca las 75 tools por `shared.affects_all`. Requiere regenerar `contracts.json`, ampliar `TestMCPBackendContract` y actualizar manifiesto, `crud-coverage.json` y documentación.

---

## 7. Criterios de Aceptación

### 7.1 Funcionales

- [ ] `CA-REQ-001`: `services.scope` existe con default `home`; un `INSERT` sin `scope` queda `home`.
- [ ] `CA-REQ-002`: Un `INSERT` con `scope='auto'` y `home_id NOT NULL`, o con `scope='home'` y `home_id NULL`, es rechazado por la DB (constraint).
- [ ] `CA-REQ-003`: `POST /api/services` con `scope=auto` sin `auto_id` responde `400 invalid_request`; con `scope=home` sin `home_id`, ídem.
- [ ] `CA-REQ-004`: Crear un servicio `auto` con `policy` deja exactamente una fila en `services` y una en `auto_services`; si la póliza falla, no queda servicio (rollback verificable).
- [ ] `CA-REQ-005`: `/services/new` muestra `Tipo de servicio` como primer campo con `Casa` seleccionado; al elegir `Auto` desaparece el selector de casa y aparece el de vehículo; con una institución `insurance` aparece el bloque de póliza; al volver a `Casa`, el vehículo se limpia. Sin casas, un servicio `Auto` se puede crear y editar; el aviso "primero creá una casa" solo aparece con el tipo `Casa`.
- [ ] `CA-REQ-006`: Al crear/editar una institución se eligen `Casa` y/o `Auto` con tarjetas de selección múltiple; ambas quedan activas por defecto, ninguna se rechaza con aviso y la API devuelve `scope`.
- [ ] `CA-REQ-007`: `GET /api/institutions?scope=auto` devuelve solo instituciones `auto` y `both`; `?scope=home` devuelve `home` y `both`; sin parámetro devuelve todas.
- [ ] `CA-REQ-008`: Un servicio `auto` con facturas no aparece en el resumen de gastos por casa ni en los listados filtrados por casa; el resumen no falla por `home_id NULL`.
- [ ] `CA-REQ-008A`: Una factura pendiente de un servicio `auto` aparece en `ListPendingWithDetails` (resumen diario, email y Telegram) agrupada por el label del vehículo; no se pierde ni rompe el render.
- [ ] `CA-REQ-009`: `GET /api/service-bills` sin filtro incluye la factura del servicio `auto` con `target_type="auto"` y `target_label` con marca/modelo/placa; con `home_id` de otra casa no la incluye.
- [ ] `CA-REQ-010`: `/services` sin filtro lista servicios de casa y de auto; la card de un servicio de auto muestra el vehículo y no una casa vacía; sin casas pero con servicios de auto, el listado se muestra.
- [ ] `CA-REQ-011`: Cambiar el ámbito con facturas sin `confirm_scope_change` responde `409`; con el flag, guarda y el reporte por casa deja de incluirlo. Pasar a `auto` con pólizas de varios autos responde `409 service_has_multiple_autos`; sin coincidencia de auto, `409 auto_mismatch`.
- [ ] `CA-REQ-012`: Quitar la póliza del vehículo destino de un servicio `auto` responde `409 service_requires_auto`; el botón está deshabilitado con explicación.
- [ ] `CA-REQ-013`: Tras aplicar 0064, todos los servicios existentes quedan `scope='home'` con su `home_id` intacto y ninguna fila se pierde.
- [ ] `CA-REQ-013A`: `GET /api/services/{id}`, `GET /api/services` y `bills_list` devuelven un servicio `auto` sin error de scan (`home_id:null`); el contrato MCP sigue siendo válido.
- [ ] `CA-REQ-013B`: `bills_projection` no falla con un servicio `auto` recurrente; el servicio no se imputa a ninguna casa.
- [ ] `CA-REQ-014`: El detalle del auto muestra el costo del servicio `auto` asociado (facturas del año y último pago) en modo lectura. *(P1)*
- [ ] `CA-REQ-015`: `/services?scope=auto` muestra solo servicios de auto y se combina con `?home=`. *(P1)*
- [ ] `CA-REQ-016`: `/institutions` muestra el badge de visibilidad y filtra por ámbito. *(P1)*
- [ ] `CA-REQ-017`: `AddInsuranceModal` no ofrece servicios de casa; sin servicios `auto` muestra un enlace a `/services/new?scope=auto&auto=<id>` que preselecciona ambos. *(P1)*
- [ ] `CA-REQ-018`: Editar un servicio de casa con `auto_services` muestra el aviso y el atajo para cambiar a `Auto`. *(P1)*
- [ ] `CA-REQ-021`: La migración 0065 crea `auto_rentals` con sus CHECKs y el `down` la elimina.
- [ ] `CA-REQ-022`: El alta/edición/borrado de alquileres funciona por auto y rechaza fechas invertidas o montos negativos.
- [ ] `CA-REQ-023`: Un alquiler pagado de 100/día del 30-ene al 2-feb aporta 200 en enero y 200 en febrero; un pendiente aporta a "por cobrar"; las facturas del servicio auto, los mantenimientos del mes y las inspecciones con costo del mes restan del neto.
- [ ] `CA-REQ-024`: `/autos` muestra el resumen mensual con ingresos, gastos, neto y pendientes, y el neto en cada card.
- [ ] `CA-REQ-025`: El detalle del auto permite crear/editar/borrar alquileres por día; el monto diario usa `NumberInput`.
- [ ] `CA-REQ-026`: `check:i18n` pasa con las claves nuevas en `es` y `en`.
- [ ] `CA-REQ-027`: El selector de taller muestra `Agregar` al final; crear un taller desde ahí lo deja seleccionado y no aparece el aviso de "no hay talleres".
- [ ] `CA-REQ-028`: `/autos/2?tab=mantenimientos` muestra la flecha de volver y navega a `/autos` en desktop y móvil.
- [ ] `CA-REQ-029`: El selector de centro de inspección muestra `Agregar` al final; crear un centro desde ahí lo deja seleccionado y no aparece el aviso de "no hay centros".
- [ ] `CA-REQ-030`: Una inspección con costo 40 NIO del 20-ene aparece en el resumen de enero con gasto +40 y reduce el neto; sin costo no altera los gastos. Guardar un costo sin moneda responde `400`; un costo negativo también. El detalle y el listado muestran el monto con su moneda.
- [ ] `CA-REQ-031`: Al crear/editar un auto o una casa se elige una foto, se abre el recorte 16:10, se guarda solo el recorte y la card del listado lo muestra. Quitar la foto vuelve al ícono. El servidor rechaza archivos que no sean imágenes, mayores a 8 MB o de más de 2400 px; `GET` sin foto responde `404` y el archivo original nunca queda en disco.
- [ ] `CA-REQ-032`: `/autos/{id}?tab=finanzas` muestra la pestaña, el resumen del mes, la navegación de mes, el selector de moneda y la serie de 12 meses; el detalle `/home/{id}` muestra la flecha de volver en desktop igual que `/autos/{id}`.
- [ ] `CA-REQ-033`: Todos los tab bars usan `Tabs`; `npm run check:ui` pasa; cada tab tiene ícono; los tabs de bancos muestran el header con 3 puntos y sin título repetido.
- [ ] `CA-REQ-034`: En autos el orden es Finanzas, Alquileres, Mantenimientos, Inspecciones, Seguros; en casa es Finanzas, Alquiler, Mantenimiento, Reportes, sin Resumen; `?tab=rental` abre Alquiler.
- [ ] `CA-REQ-035`: Las altas de autos y casa se hacen desde el menú de 3 puntos; no hay botones azules de alta en headers ni estados vacíos; no se repite el nombre del tab.
- [ ] `CA-REQ-036`: Finanzas prioriza la moneda con ingresos; la card muestra `—` cuando el neto está vacío; cambiar de tab hace scroll al contenido.
- [ ] `CA-REQ-037`: Un contrato en borrador aparece en el detalle de casa y en `/leases/{id}` con aviso de inquilino faltante o CTA de activación; la UI aclara que el ingreso sale de los cobros.
- [ ] `CA-REQ-038`: Las cards muestran banner de foto siempre (foto o ícono) sin perder información; el detalle usa foto izquierda/info derecha en desktop y foto arriba en móvil.
- [ ] `CA-REQ-039`: `/home/{id}` y `/leases/{id}` muestran flecha de volver en desktop.
- [ ] `CA-UI-SELECT`: Todos los selectores nuevos usan `Select`; `npm run check:ui` pasa.
- [ ] `CA-UI-SELECT-ADD`: El alta rápida de institución conserva `app.add` con ícono `plus` al final.
- [ ] `CA-UI-INPUT-TOKENS`: Los formularios usan `bg-card`/`text-text` y no colores hardcodeados.
- [ ] `CA-UI-DARKMODE`: Formularios y modales nuevos verificados en darkmode.
- [ ] `CA-UI-I18N`: `check:i18n` pasa; claves nuevas en `es` y `en` (`services.scope`, `services.scope_home`, `services.scope_auto`, `services.vehicle`, `services.coverage`, `services.policy_number`, `services.certificate`, `services.insurer_number`, `services.scope_change_title`, `services.scope_change_warning`, `services.requires_auto`, `institutions.scope`, `institutions.scope_home`, `institutions.scope_auto`, `institutions.scope_both`).
- [ ] `CA-UI-LIST-PATTERN`: Los listados mantienen cards y menú de 3 puntos.
- [ ] `CA-UI-CREATE-MENU`: Crear sigue en `CreateMenu`; el destino propaga `?scope=` cuando aplica.
- [ ] `CA-UI-EDIT-LABEL`: Editar usa `app.edit`.
- [ ] `CA-UX-MODAL`: El modal de cambio de ámbito no cierra por click fuera, tiene X/Cancelar visibles, overlay bloqueante y `z-[60]`.
- [ ] `CA-UX-PREREQ`: Sin autos, elegir `Auto` bloquea el guardado y muestra el aviso con enlace a crear un auto; el backend responde `400` si se fuerza.
- [ ] `CA-UX-EMPTY`: Sin instituciones compatibles se muestra un aviso con acción, no un selector vacío.
- [ ] `CA-UX-LOADING`: Guardar se deshabilita y muestra `app.saving` mientras se persiste.
- [ ] `CA-UX-FEEDBACK`: Errores junto al campo; éxito con toast `services.saved_success`.
- [ ] `CA-UX-FORMS`: Una acción primaria (Guardar) y una secundaria (Cancelar); el tipo controla la visibilidad del resto.
- [ ] `CA-MCP-001`: `services_create` acepta `scope=auto` + `auto`/`auto_id` y crea el servicio sin `home`; devuelve `scope` y `auto_id`.
- [ ] `CA-MCP-002`: `autos_insurance_register` y `GET /api/autos/{id}/available-services` solo ofrecen servicios `scope='auto'` de instituciones `auto`/`both`.
- [ ] `CA-MCP-003`: `institutions_create` acepta y devuelve `scope`; `entities_search` expone `scope` sin romper `home_id`.
- [ ] `CA-DATA-SQLITE`: La migración es SQL puro sin ORM y no altera `journal_mode=WAL`.
- [ ] `CA-DATA-MIGRATIONS`: 0064, 0065, 0066 y 0067 tienen `up` y `down`; los `up` verifican `foreign_key_check`; los `down` están probados y 0066 rechaza `amount` negativo.
- [ ] `CA-DATA-NO-DROP`: No se tocó `data/app.db`; las pruebas usaron `/tmp`.
- [ ] `CA-DATA-PRODCOPY`: Migración y reportes validados sobre copia de producción en `/tmp` (solo conteos).
- [ ] `CA-SEC-NO-PII`: Sin datos reales en spec, issue, tests ni capturas.
- [ ] `CA-SEC-SYNTHETIC`: Ejemplos con `demo-*`, `Toyota Demo`, `Casa Demo`, `Aseguradora Demo`.
- [ ] `CA-SEC-COMMIT`: `git diff --cached` sin PII, secretos ni DBs.

### 7.2 No funcionales

- [ ] `CA-NF-001`: El listado de servicios no hace N+1 con autos (una consulta de autos o un join).
- [ ] `CA-NF-002`: La vista global de facturas mantiene su tiempo de respuesta con el `LEFT JOIN` (sin full scan).
- [ ] `CA-NF-003`: Sin dependencias nuevas en `go.mod` ni `package.json`.
- [ ] `CA-TEST-LOCAL`: `go build ./...`, `go test ./...`, `check:ui`, `check:i18n`, `check:numbers` y build de Vite en verde.
- [ ] `CA-TEST-MCP-CONTRACT`: `go test ./internal/mcp/...` y `TestMCPBackendContract` verdes; golden revisado.
- [ ] `CA-MCP-IMPACT`: `./scripts/check-mcp-impact.sh --staged --gate` pasa.
- [ ] `CA-DELIV-MCP-CRUD`: `./scripts/check-mcp-crud-coverage.sh --staged` pasa; `services`, `institutions`, `auto_rentals` y `auto_inspections` tienen create/read-list/update/delete y las 12 tools nuevas están en el contrato.
- [ ] `CA-MCP-RENTALS`: `auto_rentals_*` y `autos_finance_summary` responden con datos reales de la API y respetan `dry_run`/la compuerta de escritura.
- [ ] `CA-MCP-IMPACT-SUBAGENT`: `Validación subagente:` registrada y válida.
- [ ] `CA-MCP-DOCS`: `docs/mcp/tools/{entities,bills,autos}.md` y `contracts.json` actualizados en el mismo commit.
- [ ] `CA-MCP-DOCS-SUBAGENT`: La documentación MCP fue redactada por un subagente y revisada por el agente principal.
- [ ] `CA-ARCH-STACK`: Sin dependencias nuevas.
- [ ] `CA-ARCH-LAYERS`: La validación de ámbito está en `services/` y el SQL en `storage/`.
- [ ] `CA-ARCH-IHOST`: Sin procesos ni dependencias nuevas; migración liviana.
- [ ] `CA-TEST-SERVER`: `./scripts/check-server.sh` responde `{"status":"ok"}` antes de avisar.
- [ ] `CA-TEST-KILLALL`: Solo `killall`.
- [ ] `CA-TEST-USER-FLOW`: Se pide validación manual antes de cerrar.
- [ ] `CA-DELIV-WORKTREE`: Trabajo en `feature/SPEC-167`.
- [ ] `CA-DELIV-CONFIRM`: Merge/push confirmados (el push de la rama está autorizado por el modo `solo spec draft`).
- [ ] `CA-DELIV-COMMIT`: Mensaje `SPEC-167: ...`.
- [ ] `CA-DELIV-HOOKS`: Hooks instalados, sin `--no-verify`.

### 7.3 Testing

- **Unit tests (storage)**: `CreateWithPolicy` (tx y rollback), `List` con `scope`/`home_id`, `scanService` con `home_id` y `auto_id` nulos, `ListServiceBillsByPeriod` con un servicio `auto` (no debe perderlo ni fallar el scan), `ListRecurringServicesForProjection` con `home_id NULL`, `InstitutionStorage` con `scope`, `AutoRentalStorage` con prorrateo por días y gastos de servicios auto.
- **Unit tests (rentals)**: validación de fechas/monto/estado, total inclusivo de días y resumen mensual con ingresos pagados/pendientes y gastos.
- **Tests MCP existentes a revisar**: `internal/storage/service_null_test.go` (scan de nulos), `internal/storage/auto_service_available_test.go` (filtro por ámbito), `internal/api/mcp_backend_contract_test.go` (fixture y cobertura nueva), `internal/mcp/tools/entities/{tools,search}_test.go` (`home_id` nullable y `scope`).
- **Unit tests (services)**: validación `scope`/`home_id`/`auto_id`; cambio de ámbito con y sin facturas; `coverage_type` inválido; borrado del último vínculo `auto`.
- **Integration (db)**: `migrate_064_test.go` con casa, servicio, factura, `auto_services` y `service_cycles`; verifica filas, `scope`, `foreign_key_check` y `down`.
- **Integration (api)**: `POST/PUT /api/services` con `scope=auto` (201/400/409), `GET /api/institutions?scope=`, `GET /api/service-bills` con destino auto.
- **MCP**: contrato congelado actualizado; `TestMCPBackendContract`.
- **Manual/E2E**: crear servicio de casa (default), crear servicio de auto con póliza, verlo en `/services` y en el auto, verificar que el resumen de casa no lo incluye y que el mes global sí; editar ámbito con confirmación; institución `auto` no aparece en el formulario de casa; darkmode.
- **Carga**: migración sobre copia de producción; medir tiempo de `GET /api/service-bills` antes/después (criterio: sin degradación perceptible).

---

## 8. Plan de Implementación

### 8.1 Fases

| Fase | Descripción | Estimación | Dependencias |
|---|---|---|---|
| 1 | Migración 0064 + test de migración + modelos (`Service`, `Institution`) | 0.5 día | Ninguna |
| 2 | Storage: `service.go` (scope/auto, tx con póliza), `institution.go` (scope), `scanService` | 1 día | Fase 1 |
| 3 | Services/API: validaciones, handlers, rutas, errores 409/400 | 1 día | Fase 2 |
| 4 | Reportes: `ExpensesByHome`, `service_bill.go` (LEFT JOIN + target), pendientes | 0.5 día | Fase 2 |
| 5 | Frontend: `ServiceFormPage` (tipo primero, vehículo, póliza, filtro de instituciones, confirmación) | 1.5 días | Fase 3 |
| 6 | Frontend: `ServicesPage` (destino), instituciones (form/list), `AddInsuranceModal`, i18n | 1 día | Fase 5 |
| 7 | MCP: contrato, docs, manifiesto, golden y tests | 0.5 día | Fase 3 |
| 8 | Guardrails, build, pruebas manuales y ajustes | 0.5 día | Fases 4-7 |
| 9 | Alquileres de vehículos por día + resumen financiero de `/autos` (ampliación) | 1 día | Fase 3 |

### 8.2 Milestones

1. **MVP (P0)**: migración, `scope`/`auto_id`, alta con tipo de servicio, institución con ámbito, imputación correcta en reportes y contrato MCP actualizado.
2. **V1.0 (P1)**: costo en el detalle del auto, filtros por ámbito en listados, atajo desde `AddInsuranceModal` y aviso de migración de seguros existentes.

---

## 9. Riesgos y Mitigaciones

| Riesgo | Probabilidad | Impacto | Mitigación |
|---|---|---|---|
| El rebuild de `services` falla por FKs dentro de la transacción del migrador | Media | Alto | `PRAGMA defer_foreign_keys=ON` + `foreign_key_check`; fallback aprobado: desactivar FKs en la conexión antes de `BEGIN`; test de migración con hijos (`bills`, `auto_services`, `service_cycles`) |
| Un reporte escanea `home_id NULL` a `int64` y rompe el resumen | Alta | Alto | Auditar todas las queries con `s.home_id`; `ExpensesByHome` con `IS NOT NULL`; tests con servicio auto |
| El seguro de auto existente sigue contando como gasto de casa | Alta | Medio | Aviso en edición (REQ-018) y modal de cambio; no se migra silenciosamente |
| El cambio de ámbito re-imputa el histórico y sorprende al usuario | Media | Medio | REQ-011 exige confirmación explícita y el modal lo explica |
| Una institución `auto` desaparece del formulario de casa y el usuario no la encuentra | Media | Bajo | Aviso + opción de incluir la actual en edición; filtro blando (no se rechaza en backend) |
| El contrato MCP se rompe por `home_id` nullable | Media | Alto | Actualizar `contracts.json` con `-update-contracts`, revisar diff y correr `TestMCPBackendContract` |
| `AddInsuranceModal` queda sin servicios disponibles | Media | Medio | Estado vacío con enlace a crear servicio de auto (REQ-017); documentar en `autos.md` |
| Duplicar el destino entre `services.auto_id` y `auto_services` | Media | Medio | `auto_id` es el destino de costo; la póliza se crea solo para instituciones `insurance`; Pólizas de un servicio `auto` limitada al vehículo destino |
| La migración `down` pierde la casa de los servicios auto | Baja | Medio | Asignación documentada a la casa de menor id; se prueba y se documenta como pérdida esperada |

### 9.1 Preguntas abiertas (no bloquean la spec draft)

1. **Re-imputación histórica**: se elige permitir el cambio de ámbito con confirmación (ADR-002). Alternativa: bloquear si hay facturas o guardar snapshot en `bills`. Validar con el Jefe de Desarrollo antes de implementar.
2. **Migración de seguros existentes**: se elige no automatizar (ADR-004). Alternativa: mover automáticamente a `auto` los servicios con `auto_services` e institución `insurance`. Validar.
3. **Default de institución**: se elige `both` para no romper datos existentes. Alternativa: `home`. Validar si el usuario prefiere que las instituciones nuevas nazcan visibles solo para casas.
4. **Póliza compartida**: se modela un servicio por vehículo. Si el usuario necesita prorrateo, evaluar REQ-020 en otra spec.

---

## 10. Notas y Referencias

- Reglas: `docs/rules/10-architecture.md`, `20-ui.md`, `30-ux.md`, `40-data.md`, `50-security.md`, `60-testing.md`, `70-delivery.md`.
- Specs relacionadas: SPEC-091 (pólizas, ciclos y renovación), SPEC-144 (casa filtrada y alta rápida de institución), SPEC-143 (resumen de ingresos/gastos por casa), SPEC-120 (calendario/gráficas/proyección), SPEC-031 (pendientes), SPEC-146 (tools MCP de alta), SPEC-153 (guardrail de impacto MCP).
- Issue raíz del pipeline: AGE-44 (`8f0a05e0-a5dc-48c6-90ea-9390c7498bff`).
- Issue de GitHub: #170.
- Investigación externa citada en 4.1.

---

## 11. Validación de release

- `go build ./...` y `go test ./...` verdes.
- `frontend && npm run build`, `check:ui`, `check:i18n` y `check:numbers` verdes.
- Smoke con Chrome headless y API real: tabs de autos/casas, Finanzas, Alquileres, fotos, header de bancos con menú de 3 puntos y contrato en borrador visible.
- Security: endpoints nuevos detrás de `authMiddleware`; fotos re-codificadas a JPEG sin EXIF, límite 8 MB y dimensiones máximas; sin secretos ni PII en el diff; sin dependencias nuevas.
- MCP: catálogo estable en 75 tools; sin cambios de contrato posteriores a la regeneración de `contracts.json`.

## 12. Historial de Cambios

| Fecha | Autor | Descripción |
|---|---|---|
| 2026-11-28 | opencode | Creación inicial de la especificación en estado draft |
| 2026-11-28 | opencode | Issue de GitHub #170 creado con label `spec/draft`; impacto MCP validado por subagente `explore` (sesión `ses_ddab09d5effeAPsmHROYzVCIZH`) |
| 2026-11-28 | opencode | Ampliación aprobada por el usuario: alquileres de vehículos por día y resumen de ingresos/gastos en `/autos` (REQ-021 a REQ-026, migración 0065) |
| 2026-11-29 | opencode | Implementación completa e incorporación de la regla `DELIV-MCP-CRUD`: 9 tools MCP nuevas (`services_update/delete`, `institutions_update/delete`, `auto_rentals_list/create/update/delete`, `autos_finance_summary`), manifiesto `crud-coverage.json` y hook `check-mcp-crud-coverage.sh`. Catálogo MCP 63 → 72 tools. |
| 2026-11-29 | opencode | Ajuste UX: el formulario de alquiler usa «Cliente» y el selector de taller permite crear una institución de categoría `workshop` desde el propio dropdown (REQ-027). |
| 2026-11-29 | opencode | Fix: los mantenimientos cuentan como gasto del vehículo en el resumen mensual; el detalle del auto muestra flecha de volver en desktop (REQ-028). |
| 2026-11-29 | opencode | Ajuste UX: el selector de centro de inspección permite crear una institución de categoría `mechanical_inspection` desde el dropdown (REQ-029); la visibilidad de institución usa tarjetas de selección múltiple en lugar de un dropdown. |
| 2026-11-29 | opencode | Costo de inspecciones mecánicas (REQ-030): migración 0066, gasto del vehículo en el resumen mensual, UI y tools `auto_inspections_list/update/delete`. Catálogo MCP 72 → 75 tools. |
| 2026-11-29 | opencode | Fotos de autos y casas (REQ-031): migración 0067, recorte 16:10 en el cliente, endpoints autenticados, banners en los listados y limpieza del archivo original. |
| 2026-11-29 | opencode | Pestaña Finanzas en el detalle del auto (REQ-032) con serie de 12 meses y selector de moneda; flecha de volver en desktop en el detalle de casa. || 2026-11-29 | opencode | Estandarización de tabs (REQ-033 a REQ-037): componente `Tabs`, orden e íconos en autos/casas, menús de 3 puntos para altas, bancos con header y sin títulos repetidos, y guardrail `UI-TABS`. |
| 2026-11-29 | opencode | Ajustes de UX (REQ-038 a REQ-041): moneda con ingresos por defecto, scroll al cambiar de tab, visibilidad de contratos en borrador, banner de foto en cards, layout foto/info en detalle y flecha de volver en casa/contrato. |
| 2026-11-29 | opencode | Preparación de release: spec documentada con REQ-033 a REQ-041, validaciones de build/tests/UI/security y estado `pending_release`. |
| 2026-11-29 | opencode | Release `v0.5.26` y `mcp-v0.6.6`: merge `88d3c6db`, bump `ad7c47d3`, workflows `46232415652`/`46232418800`, issue #170 cerrado. |
