---
title: "Seguros de auto vigentes, cuenta regresiva y registro de combustible"
id: "SPEC-175"
status: "released"
author: "opencode"
created: "2026-11-29"
updated: "2026-12-01"
github_issue: 178
release: "2026-12-01: app v0.5.34 (workflow 46672250146); MCP mcp-v0.6.10 (workflow 46672255766); merge 08bd4a30; bump be6e9e78; issue #178 cerrado"
---

# SPEC-175 — Seguros de auto vigentes, cuenta regresiva y registro de combustible

**ID**: SPEC-175  
**Estado**: released  
**Autor**: opencode  
**Release**: 2026-12-01 — app `v0.5.34` (workflow [46672250146](https://github.com/paulomcnally/p40la-ihost/actions/runs/46672250146)); MCP `mcp-v0.6.10` (workflow [46672255766](https://github.com/paulomcnally/p40la-ihost/actions/runs/46672255766)); merge `08bd4a30`; bump `be6e9e78`; issue #178 cerrado  
**Creado**: 2026-11-29  
**Actualizado**: 2026-12-01

---

## 1. Resumen Ejecutivo

La pestaña **Seguros** del detalle de vehículo mezcla hoy pólizas vigentes y vencidas en una sola lista agrupada por institución y ordenada por nombre. Con varias renovaciones cargadas (por ejemplo, la póliza 2025–2026 y la 2026–2027) la póliza vencida puede quedar arriba y la vigente abajo, y el usuario no ve a simple vista cuál seguro lo cubre hoy ni cuánto falta para que venza. Además, el **número de aseguradora** se muestra como texto plano y no permite llamar desde el celular.

Esta spec resuelve tres frentes del detalle del auto: (1) separar **Vigentes** y **Vencidos** en sub-pestañas, con las vigentes primero y ordenadas por vencimiento más próximo; (2) mostrar una **cuenta regresiva con semáforo** (rojo a ≤30 días, amarillo a ≤180 días, verde al resto) y convertir el número de aseguradora en un enlace `tel:` cuando sea un teléfono; y (3) agregar el **tipo de combustible** al auto (gasolina, diésel o eléctrico) y una nueva pestaña **Combustible** para registrar cargas (fecha, litros o galones, monto, moneda y gasolinera), con el tipo precargado desde el auto.

La **gasolinera no es texto libre**: es una institución de la nueva categoría **Gasolineras** (`gas_station`), con ámbito **Auto**. El selector de gasolinera lista solo esas instituciones y ofrece la opción «Agregar» al final; el alta rápida abre el formulario de institución con la categoría fijada en Gasolineras y el ámbito fijado en Auto, sin permitir Casa ni Ambos. Así se reutiliza el CRUD de instituciones (incluidas sus tools MCP) y no se duplica el catálogo de proveedores.

El impacto en el iHost es bajo: una migración aditiva (`0070`) con una columna, una tabla pequeña y una categoría sembrada, una consulta ordenada por fecha y cálculos de cuenta regresiva que corren en el navegador. No se agregan dependencias de Go ni de frontend; la cuenta regresiva usa un helper propio con textos es/en. Todo el código nuevo respeta las capas `handler → service → storage` y las reglas de UI del proyecto.

---

## 2. Cumplimiento de reglas

Reglas del proyecto aplicables a esta spec (índice: `docs/rules/00-index.md`).

| Regla | Cómo la cumple la spec | Criterio |
|---|---|---|
| `ARCH-STACK` | Go + SQLite + React/Tailwind existentes; sin dependencias nuevas. La cuenta regresiva usa un helper propio | `CA-NF-002` |
| `ARCH-FOLDERS` / `ARCH-LAYERS` | Nuevos archivos `model`, `storage`, `service`, `handlers`; el SQL vive solo en `internal/storage`; el handler solo parsea | `CA-ARCH-LAYERS` |
| `ARCH-MODULES` | N/A: la feature se integra al dominio autos existente (`internal/{models,storage,services,api}`), no crea un módulo con namespace | — |
| `ARCH-IHOST` | Una tabla pequeña, un índice y una consulta; sin procesos ni memoria adicional en el iHost; el cálculo va en el cliente | `CA-ARCH-IHOST` |
| `ARCH-GO` | `gofmt`, errores explícitos, nombres en inglés, `log/slog` si hace falta | `CA-TEST-LOCAL` |
| `ARCH-MCP-TOOLS-MAP` | Las 4 tools nuevas se registran con `mcp.AddTool` y nombre literal; se actualiza `impact.json`; `--check-map` pasa | `CA-DELIV-MCP-IMPACT` |
| `UI-SELECT` | Tipo de combustible, unidad (litros/galones), moneda y gasolinera usan `components/Select.tsx`; moneda y gasolinera son `searchable` | `CA-UI-SELECT` |
| `UI-SELECT-ADD` | El selector de gasolinera agrega al final la opción «Agregar» con `addOption`; al elegirla abre el alta rápida de institución con categoría Gasolineras y ámbito Auto | `CA-UI-SELECT-ADD` |
| `UI-NUMBER-INPUT` | Cantidad y monto usan `NumberInput`; no se agregan archivos nuevos a `number-input-legacy.txt` (el año de `AutoFormPage` sigue en la lista legacy existente) | `CA-UI-NUMBER-INPUT` |
| `UI-PHONE-INPUT` | N/A: no se agrega un campo de teléfono. `insurer_number` sigue siendo un identificador de texto libre; el enlace `tel:` se genera solo cuando el valor normaliza a 5–15 dígitos. No se migra el dato ni se cambia su formato | `CA-AUTO-PHONE-001` |
| `UI-INPUT-TOKENS` | Inputs del modal de combustible usan `bg-card`, `text-text`, `border-border` y `min-h-[44px]` | `CA-UI-DARKMODE` |
| `UI-DARKMODE` | La pestaña, las tarjetas, el modal y los chips se verifican en tema claro y oscuro | `CA-UI-DARKMODE` |
| `UI-TOGGLE` | N/A: no hay booleanos nuevos | — |
| `UI-LIST-PATTERN` | Seguros y cargas de combustible usan cards con `CardMenu`; no hay formularios inline | `CA-UI-LIST-PATTERN` |
| `UI-CREATE-MENU` | El alta de carga usa `CardMenu` de 3 puntos con la opción «Registrar carga»; no hay botón «+» ni «Crear» suelto | `CA-UI-CREATE-MENU` |
| `UI-EDIT-LABEL` | Editar/Eliminar de pólizas y cargas usan `app.edit` / `app.delete` | `CA-UI-EDIT-LABEL` |
| `UI-TABS` | Las sub-pestañas Vigentes/Vencidos y la pestaña Combustible usan `components/Tabs.tsx`; no se implementan roles a mano | `CA-UI-TABS` |
| `UI-I18N` | Textos estáticos nuevos en `frontend/public/i18n/{es,en}.json` con paridad; la cuenta regresiva tiene patrones es/en en el helper | `CA-UI-I18N` |
| `UI-STYLE` | Tokens `rounded-ios`, `shadow-ios`, `bg-card`, `text-text-secondary`; patrón iOS | `CA-UI-STYLE` |
| `UI-GUARDRAIL` | `npm run check:ui`, `check:i18n`, `check:numbers` y `npm run build` pasan | `CA-UI-GUARDRAIL` |
| `UX-MODAL` | `FuelLogModal` usa `z-[60]`, no cierra por click fuera y siempre muestra X/Cancelar; `DeleteModal` existente se reutiliza | `CA-UX-MODAL` |
| `UX-MODAL-CONFIRM` | N/A: no se agrega confirmación por palabra | — |
| `UX-BACK` | N/A: no se agregan rutas; Combustible es una pestaña del detalle existente | — |
| `UX-DETAIL-ACTIONS` | Editar/Eliminar de pólizas y cargas viven en el `CardMenu`; no hay íconos sueltos | `CA-UX-DETAIL-ACTIONS` |
| `UX-DETAIL-READONLY` | Las cards de póliza y carga son de solo lectura; los cambios se hacen en modales | `CA-UX-DETAIL-READONLY` |
| `UX-PREREQ` | La carga exige un auto existente, un auto no eléctrico y una institución de categoría Gasolineras; se valida en backend (404/400) y en frontend (aviso y acción oculta) | `CA-UX-PREREQ` |
| `UX-EMPTY` | Sin pólizas vigentes se muestra un estado vacío con acceso a Vencidos; sin cargas se muestra un estado vacío explicativo | `CA-UX-EMPTY` |
| `UX-LOADING` | Se mantiene el spinner de carga; el botón Guardar se deshabilita mientras guarda | `CA-UX-LOADING` |
| `UX-FEEDBACK` | Alta/edición/borrado de cargas muestran toast de éxito o error; los errores de validación se ven junto al campo | `CA-UX-FEEDBACK` |
| `UX-FORMS` | El modal tiene una acción primaria (Guardar) y una secundaria (Cancelar); valida antes de enviar | `CA-UX-FORMS` |
| `DATA-SQLITE` | SQL crudo con `database/sql`; WAL se mantiene | `CA-DATA-MIGRATIONS` |
| `DATA-MIGRATIONS` | `0070_auto_fuel_logs.up.sql` / `.down.sql`, reversibles; se prueban sobre copia de producción en `/tmp` | `CA-DATA-MIGRATIONS` |
| `DATA-NO-DROP` | No se toca `data/app.db`; las pruebas usan `/tmp/test-app.db` o copia de producción en `/tmp` | `CA-DATA-PRODCOPY` |
| `DATA-PRODCOPY` | Orden de pólizas, migración y conteos se validan contra una copia de producción en `/tmp`, luego se borra | `CA-DATA-PRODCOPY` |
| `DATA-PROTECTED-SCHEMA` | N/A: no se modifica `debts` ni `debt_bills` | — |
| `SEC-NO-PII` | Sin nombres, teléfonos, pólizas, montos ni gasolineras reales en la spec, tests o commits; ejemplos `demo-*` | `CA-SEC-SYNTHETIC` |
| `SEC-SYNTHETIC` | Ejemplos con `Proveedor Demo`, `F000000000000001`, `+1 555 0100`, `DEMO-001` | `CA-SEC-SYNTHETIC` |
| `SEC-COMMIT` / `SEC-HOOKS` | `git diff --cached` revisado; hooks instalados; sin `--no-verify` | `CA-SEC-COMMIT` |
| `SEC-INCIDENT` | N/A si no hay incidente; protocolo vigente | — |
| `TEST-LOCAL` / `TEST-CHECKLIST` | `go build`, `go test`, `npm test`, `npm run check:*`, `npm run build` y prueba manual en local | `CA-TEST-LOCAL` |
| `TEST-MCP-CONTRACT` | Se regenera `contracts.json` con intención; `go test ./internal/mcp/...` y `TestMCPBackendContract` verdes | `CA-TEST-MCP-CONTRACT` |
| `TEST-SERVER` / `TEST-TESTUSER` | Server local verificado con `check-server.sh` y usuario de prueba de `create-test-user.sh` | `CA-TEST-SERVER` |
| `TEST-KILLALL` | Si hay que reiniciar el server, se usa `killall p40la-ihost` | `CA-TEST-SERVER` |
| `TEST-USER-FLOW` | No se marca la spec como terminada sin confirmación manual del usuario (🤖) | `CA-TEST-USER-FLOW` |
| `DELIV-WORKTREE` | Todo el trabajo ocurre en `/home/paulomcnally/github/p40la-ihost-spec-175`, rama `feature/SPEC-175` | `CA-DELIV-WORKTREE` |
| `DELIV-CONFIRM` | Merge y push solo con confirmación explícita; sin `--force` | `CA-DELIV-CONFIRM` |
| `DELIV-COMMIT` | Commits `SPEC-175: ...` | `CA-DELIV-COMMIT` |
| `DELIV-LABELS` | Issue con `spec/draft`; transiciones con labels válidos | `CA-DELIV-LABELS` |
| `DELIV-PARALLEL` / `DELIV-RELEASE` | Release posterior con `release.sh`, sin tocar ramas ajenas | — |
| `DELIV-MCP-DOCS` / `DELIV-MCP-DOCS-SUBAGENT` | `docs/mcp/tools/autos.md` y contadores actualizados por un subagente en el mismo commit | `CA-DELIV-MCP-DOCS` |
| `DELIV-MCP-IMPACT` / `DELIV-MCP-IMPACT-SUBAGENT` | Sección 6 completa, catálogo afectado y validación de subagente `explore` | `CA-DELIV-MCP-IMPACT` |
| `DELIV-MCP-CRUD` | `auto_fuel_logs` declarada como `crud` con create/read/list/update/delete; `autos` sigue `support` y declara `0070` | `CA-DELIV-MCP-CRUD` |

---

## 3. Requerimientos

### 3.1 Requerimientos Funcionales (P0 — Obligatorios)

1. **REQ-001 — Orden de pólizas en la API.** `GET /api/autos/{id}/services` devuelve primero las pólizas vigentes (sin `end_date`, o con `end_date >= hoy`) ordenadas por `end_date` ascendente (la que vence antes primero; las sin fecha al final de las vigentes) y después las vencidas (`end_date < hoy`) ordenadas por `end_date` descendente. El desempate es institución y nombre.
2. **REQ-002 — Sub-pestañas Vigentes/Vencidos.** La pestaña Seguros muestra una sub-pestaña **Vigentes** (inicial) y otra **Vencidos** solo cuando hay al menos una póliza vencida. Cada una lleva ícono, etiqueta y contador con `Tabs`. La clasificación se hace por fecha (`end_date`), no por el flag `active`.
3. **REQ-003 — Estado sin vigentes.** Si no hay pólizas vigentes pero sí vencidas, la sub-pestaña Vigentes muestra un estado vacío que explica la situación y ofrece un botón «Ver vencidos (N)» que cambia a la otra sub-pestaña. Si no hay ninguna póliza, se mantiene el estado vacío actual con el menú de alta.
4. **REQ-004 — Agrupación por institución.** Las vigentes conservan la agrupación por institución de SPEC-171. El orden de los grupos es el de la primera póliza vigente según REQ-001 (institución con vencimiento más próximo primero); dentro de cada grupo las pólizas quedan por vencimiento ascendente. Los vencidos se muestran en una lista plana ordenada por vencimiento descendente, sin encabezados de institución.
5. **REQ-005 — Cuenta regresiva con semáforo.** Cada póliza vigente con `end_date` muestra un chip de cuenta regresiva calculado en el navegador: **rojo** si faltan ≤30 días, **amarillo** si faltan 31–180 días y **verde** si faltan más de 180 días. El texto usa meses, semanas o días según se acerque (ver §5.4). El color nunca es el único indicador: el texto acompaña al punto de color.
6. **REQ-006 — Cuenta regresiva vencida.** En la sub-pestaña Vencidos, cada card muestra el badge `services.expired` existente y, como P1, el texto «Vencida hace …» usando el mismo helper. No se muestra semáforo verde en una póliza vencida.
7. **REQ-007 — Número de aseguradora clickeable.** Si `insurer_number` contiene un teléfono (5–15 dígitos, con o sin `+`, espacios, guiones, paréntesis o puntos), se renderiza como enlace `tel:` con ícono de teléfono y etiqueta accesible «Llamar a {institución}». Si contiene letras u otro formato, se muestra como texto plano, sin enlace.
8. **REQ-008 — Tipo de combustible del auto.** `autos` incorpora `fuel_type` con valores `gasoline`, `diesel`, `electric` o vacío (legado). El formulario de alta y edición muestra un `Select` obligatorio con Gasolina, Diésel y Eléctrico; el detalle del auto muestra el valor cuando existe. El backend acepta vacío para no romper autos existentes y rechaza cualquier otro valor.
9. **REQ-009 — Pestaña Combustible.** El detalle del auto suma la pestaña **Combustible** (ícono `fuel`, contador de cargas) después de Seguros. Lista las cargas en cards ordenadas por fecha descendente, con monto, cantidad/unidad, gasolinera (nombre de la institución) y tipo de combustible.
10. **REQ-010 — Alta de carga.** El alta se hace desde el `CardMenu` de 3 puntos de la pestaña («Registrar carga»), en un modal con: fecha (default hoy), tipo de combustible (precargado desde el auto si es gasolina/diésel), cantidad (`NumberInput` > 0), unidad (`Select`: litros/galones), monto (`NumberInput` > 0), moneda (`Select` searchable) y gasolinera (`Select` searchable de instituciones de categoría Gasolineras, con la opción «Agregar» al final que abre el alta rápida de institución). Al guardar se muestra toast y se refresca el listado.
11. **REQ-011 — Edición y borrado de carga.** Cada card tiene `CardMenu` con Editar y Eliminar. Editar abre el mismo modal con los valores actuales; Eliminar usa `DeleteModal` y muestra toast.
12. **REQ-012 — Tipo de combustible en la carga.** La carga guarda un snapshot de `fuel_type` (`gasoline` o `diesel`). Si el auto tiene tipo configurado, el modal lo precarga y lo muestra como valor del auto; si el auto no tiene tipo, el usuario debe elegir. Un auto `electric` no permite cargas: la pestaña muestra un aviso y no ofrece el menú de alta; el backend rechaza la operación con `400`.
13. **REQ-013 — Validaciones de la carga.** El backend valida: auto existente (404), carga existente y perteneciente al auto (404), `filled_on` con formato `YYYY-MM-DD`, `fuel_type` en `gasoline|diesel`, `quantity > 0`, `unit` en `liters|gallons`, `amount > 0`, `currency_id` existente, `institution_id` existente y con categoría `gas_station` (ámbito `auto` o `both`). Errores con el envelope `{error, message}` existente.
14. **REQ-014 — Migración aditiva.** `0070_auto_fuel_logs.up.sql` agrega `autos.fuel_type` con default `''`, siembra la categoría `gas_station` («Gasolineras», ícono `fuel`) con `INSERT OR IGNORE` y crea `auto_fuel_logs` con FK a `autos` (`ON DELETE CASCADE`), FK a `institutions` y a `currencies`, más un índice `(auto_id, filled_on DESC, id DESC)`. `.down.sql` elimina el índice y la tabla, borra la categoría solo si ninguna institución la usa y hace `DROP COLUMN` de `autos.fuel_type`.
15. **REQ-015 — i18n.** Todos los textos nuevos (pestañas, campos, placeholders, toasts, estados vacíos, avisos) existen en `frontend/public/i18n/es.json` y `en.json` con paridad; no se editan los JSON de `public/i18n/`.
16. **REQ-016 — Accesibilidad.** El chip de cuenta regresiva tiene `title`/`aria-label` con la fecha de vencimiento; el enlace `tel:` es focusable y tiene etiqueta accesible; las sub-pestañas usan `Tabs` con `aria-selected`.
17. **REQ-017 — Sin regresiones.** Se conservan el alta/edición de pólizas, la agrupación y el bloqueo de borrado del vehículo destino (SPEC-167/171), los costos por póliza y las acciones existentes.
18. **REQ-018 — MCP.** Se agregan `auto_fuel_logs_list`, `auto_fuel_logs_create`, `auto_fuel_logs_update` y `auto_fuel_logs_delete`; `autos_list`, `autos_create` y `autos_update` exponen `fuel_type`; `institutions_create`/`institutions_update` documentan y validan la categoría Gasolineras con ámbito Auto. Manifiesto, contrato, cobertura CRUD y documentación se actualizan en el mismo ciclo.
19. **REQ-019 — Gasolineras como instituciones de ámbito Auto.** La categoría `gas_station` se siembra en `institution_categories`; el selector de gasolinera lista solo instituciones de esa categoría (ámbito `auto` o `both`) y excluye al resto. La opción «Agregar» abre `QuickInstitutionModal` con la categoría fijada en Gasolineras y el ámbito fijado en Auto (dropdown deshabilitado que solo muestra Auto); la institución creada se selecciona automáticamente. En el formulario completo de institución, elegir Gasolineras fuerza Auto y deshabilita Casa. El backend rechaza crear o editar una institución `gas_station` con ámbito `home`/`both` y rechaza borrar la categoría `gas_station`. Una carga con una institución que no sea gasolinera responde `400`. No se reclassifican automáticamente instituciones existentes: si una gasolinera está bajo otra categoría (por ejemplo `transport`), el usuario la cambia a Gasolineras desde Instituciones.

### 3.2 Requerimientos Funcionales (P1 — Importantes)

1. **REQ-020 — Texto de vencidos.** En Vencidos se muestra «Vencida hace N días/semanas/meses» con el mismo helper de cuenta regresiva, en tono `danger`.
2. **REQ-021 — Resumen de cargas.** La pestaña Combustible muestra un resumen del mes actual por unidad: cantidad total y monto total de las cargas del mes, sin sumar litros con galones. Si hay ambas unidades, muestra dos líneas.
3. **REQ-022 — Filtro por año.** La pestaña Combustible permite filtrar por año (incluido «Todos») mediante un `Select`; el default es el año actual.

### 3.3 Requerimientos Funcionales (P2 — Deseables)

1. **REQ-023 — Conversión de unidades.** Mostrar el equivalente en litros de las cargas en galones (1 galón = 3.78541 L) para reportes, sin cambiar el valor guardado.
2. **REQ-024 — Integración financiera.** Incluir el gasto de combustible en `autos_finance_summary`. Queda fuera de alcance de esta spec.
3. **REQ-025 — Cargas eléctricas.** Registrar kWh para autos eléctricos. Queda fuera de alcance; por ahora la pestaña solo informa que no aplica.

### 3.4 Requerimientos No Funcionales

- **Rendimiento**: la lista de pólizas y de cargas se sirve en una sola consulta indexada; con 1.000 cargas por auto el endpoint debe responder por debajo de 150 ms en el iHost. La cuenta regresiva se calcula en el cliente y no genera llamadas.
- **Memoria**: la tabla nueva ocupa ~100 bytes por carga; 1.000 cargas ≈ 100 KB. Sin cachés ni workers nuevos.
- **Seguridad**: todos los endpoints nuevos pasan por `authMiddleware`; las tools MCP respetan `dry_run` y `P40LA_MCP_ALLOW_WRITES`. No se guardan datos de tarjetas ni PII.
- **Almacenamiento**: migración aditiva y reversible; no se reescriben tablas existentes salvo `ALTER TABLE autos ADD COLUMN`.
- **Disponibilidad**: sin cambios en el health check ni en el arranque.
- **iHost**: sin dependencias nuevas de Go ni npm; el binario no crece de forma apreciable.

---

## 4. Investigación y Decisiones Técnicas

### 4.1 Contexto investigado

- Las pólizas de auto son `services` con `scope='auto'` y `auto_services` como ficha (SPEC-167). `services.start_date`/`end_date` guardan la vigencia y `AutoServiceStorage.ListByAuto` devuelve el detalle con `ORDER BY inst.name, svc.name` (`internal/storage/auto_service.go`).
- `AutoInsuranceCard` ya muestra `services.expired` cuando `end_date < now` y la vigencia; el detalle agrupa por institución desde SPEC-171.
- `AutoFormPage` ya tiene el patrón de `Select` para color y un listado legacy con `<input type="number">` para el año (`frontend/scripts/number-input-legacy.txt`).
- La cuenta regresiva se resuelve con un helper puro y patrones es/en; no suma dependencias ni bundle.
- El MCP expone autos, seguros, mantenimientos e inspecciones; no existe una tool de cargas de combustible ni un campo de tipo de combustible.

### 4.2 Opciones evaluadas — UX de vencidos

| Opción | Pros | Contras | Decisión |
|---|---|---|---|
| A. Una sola lista, vigentes arriba y vencidas abajo | Sin navegación extra; todo visible | Las vencidas ocupan espacio y ruido; con muchas renovaciones el scroll crece | ❌ Rechazada |
| B. Sub-pestañas Vigentes / Vencidos | La vista inicial muestra solo lo que cubre hoy; contadores claros; historial a un toque; reutiliza `Tabs` | Una fila extra de tabs y un toque para ver historial | ✅ Seleccionada |
| C. Enlace «Ver vencidos (N)» que expande una sección | Mínimo chrome | Menos descubrible; estado de expansión que mantener; no es un tab real | ❌ Rechazada |

Se elige **B** porque el objetivo declarado es «ver primero un seguro activo y no uno vencido». Las sub-pestañas solo aparecen si hay vencidos, así que un auto con una sola póliza vigente no suma chrome. Si no hay vigentes, el estado vacío ofrece el acceso a Vencidos para no ocultar el problema.

### 4.3 Decisiones arquitectónicas (ADRs)

**ADR-001 — La vigencia se decide por fecha, no por `services.active`**
- **Contexto**: `active` controla la generación de facturas/automatización; una póliza puede estar inactiva para cobro y seguir vigente hasta `end_date`.
- **Decisión**: Vigente = `end_date` vacío o `>= hoy`; vencida = `end_date < hoy`. El badge «Inactivo» existente se conserva como información secundaria.
- **Consecuencias**: la clasificación es predecible y coincide con las alertas de seguros existentes. Un seguro inactivo pero no vencido sigue en Vigentes con su badge.

**ADR-002 — El backend ordena; el frontend reclasifica con la fecha local**
- **Contexto**: el servidor puede correr en UTC y el usuario vive en otra zona; la medianoche puede diferir.
- **Decisión**: la consulta SQL ordena con `date('now')` para dar un orden estable a la API y a MCP; la UI vuelve a separar y ordenar con la fecha local del dispositivo mediante un helper puro. La UI es la fuente de verdad de las sub-pestañas.
- **Consecuencias**: no hay pólizas en la pestaña equivocada por zona horaria. Se duplica una comparación simple (no la consulta) y se cubre con tests.

**ADR-003 — Cuenta regresiva con helper localizado propio**
- **Contexto**: se necesitan textos como «en 3 meses», «en 5 semanas», «en 12 días» y «hace 2 meses» en español e inglés sin inflar el i18n con decenas de claves.
- **Decisión**: helper puro `policyCountdown(endDate, lang, today)` que elige la unidad (día/semana/mes/año) y arma textos concisos: «en 3 meses», «en 4 semanas», «en 13 días», «hace 2 meses», «hoy»/«today». El tono se calcula con días: `<=30` rojo, `<=180` amarillo, `>180` verde.
- **Consecuencias**: textos concisos y plurales correctos sin claves nuevas; los umbrales y las unidades quedan testeables con una fecha fija.

**ADR-004 — `fuel_type` en el auto y snapshot en la carga**
- **Contexto**: el usuario quiere que el tipo de combustible del auto precargue la carga; si el auto cambia de combustible, el historial no debe reescribirse.
- **Decisión**: `autos.fuel_type` es la preferencia actual; `auto_fuel_logs.fuel_type` guarda el valor usado en cada carga. El modal precarga el del auto, pero la carga persiste su propio valor.
- **Consecuencias**: el historial es fiel; editar el auto no altera cargas pasadas. Un auto eléctrico no permite cargas de gasolina/diésel.

**ADR-005 — La gasolinera es una institución de categoría Gasolineras**
- **Contexto**: el usuario quiere un dropdown de gasolineras que salga de las instituciones y permita agregar una nueva. Crear una tabla `gas_stations` duplicaría el CRUD de instituciones, sus tools MCP y la cobertura; además las gasolineras ya son proveedores con nombre.
- **Decisión**: se reutiliza `institutions` con una categoría nueva `gas_station` («Gasolineras», ícono `fuel`), sembrada en la migración. `auto_fuel_logs` guarda `institution_id`, no texto. El selector lista solo instituciones `gas_station` con ámbito `auto`/`both`; la opción «Agregar» abre el alta rápida con categoría fijada y ámbito fijado en Auto. La categoría no se puede borrar y el backend rechaza instituciones `gas_station` con ámbito `home`/`both`.
- **Consecuencias**: no se agrega una entidad ni tools MCP nuevas para gasolineras: se reutilizan `institutions_create`, `institutions_update`, `institutions_delete` y `entities_search` (con `category_id`/`scope` en la búsqueda). La migración siembra datos y debe ser idempotente. Las instituciones existentes no se reclassifican: una gasolinera bajo `transport` debe cambiarse a Gasolineras manualmente. Borrar una gasolinera con cargas queda bloqueado por la FK y se muestra el error. Los selectores de servicios de auto siguen listando todas las instituciones `auto`; si una gasolinera aparece ahí, se filtrará en una spec posterior.

**ADR-006 — Enlace `tel:` sobre `insurer_number` sin cambio de esquema**
- **Contexto**: `insurer_number` se usa hoy como identificador libre («ASE-DEMO-01») y el usuario quiere llamar desde el celular.
- **Decisión**: no se migra el dato ni se agrega un campo nuevo. En la card, si el valor contiene 5–15 dígitos, se normaliza (se conserva `+`, se quitan espacios/guiones/paréntesis/puntos) y se renderiza `tel:`. Si no, se muestra texto plano.
- **Consecuencias**: los datos históricos siguen funcionando; los valores alfanuméricos no generan enlaces inválidos. Queda como P2 agregar un campo de teléfono dedicado si el uso real lo pide.

**ADR-007 — La pestaña Combustible no entra en finanzas**
- **Contexto**: `autos_finance_summary` agrega alquileres, servicios y mantenimientos; sumar combustible cambia reportes existentes.
- **Decisión**: esta spec solo registra y lista cargas; la integración financiera queda en REQ-024 (P2).
- **Consecuencias**: no hay regresiones en reportes; el dato queda disponible para una spec posterior.

---

## 5. Diseño Técnico

### 5.1 Diagrama de arquitectura

```
[AutoShowPage · pestaña Seguros]
  └─ Tabs Vigentes/Vencidos ──> AutoInsuranceCard
        ├─ policyCountdown() (local)
        ├─ tel: insurer_number (si aplica)
        └─ CardMenu Editar/Eliminar ──> AddInsuranceModal / DeleteModal
[AutoShowPage · pestaña Combustible]
  ├─ CardMenu "Registrar carga" ──> FuelLogModal
  └─ AutoFuelLogCard ──> CardMenu Editar/Eliminar
        │
        ▼
[api.autos.fuelLogs.*] ──HTTP──> [AutoFuelLogHandlers] ──> [AutoFuelLogService] ──> [AutoFuelLogStorage] ──> SQLite
                                                                                         └─ auto_fuel_logs
[MCP] autos_* / auto_fuel_logs_* ──HTTP──> mismos endpoints ──> mismas capas
```

### 5.2 Componentes

#### 5.2.1 Backend — migración y modelo

- **Responsabilidad**: persistir `autos.fuel_type` y las cargas de combustible.
- **Ubicación**:
  - `migrations/0070_auto_fuel_logs.up.sql`
  - `migrations/0070_auto_fuel_logs.down.sql`
  - `internal/models/auto.go` (`FuelType string \`json:"fuel_type"\``)
  - `internal/models/auto_fuel_log.go` (nuevo: `AutoFuelLog`, `AutoFuelLogInput`)
- **Validaciones de dominio**: constantes `FuelTypeGasoline`, `FuelTypeDiesel`, `FuelTypeElectric`, `FuelUnitLiters`, `FuelUnitGallons`; helper `normalizeFuelType`.

#### 5.2.2 Backend — storage

- **Responsabilidad**: SQL de `auto_fuel_logs` y orden de pólizas.
- **Ubicación**:
  - `internal/storage/auto.go`: incluir `fuel_type` en `SELECT`, `INSERT` y `UPDATE`; `scanAuto`/`scanAutos` toleran `NULL`/`''`.
  - `internal/storage/auto_fuel_log.go` (nuevo): `ListByAuto`, `GetByID`, `Create`, `Update`, `Delete`.
  - `internal/storage/auto_service.go`: cambiar el `ORDER BY` de `ListByAuto` por el de REQ-001.
- **Consulta de cargas**:
  ```sql
  SELECT l.id, l.auto_id, l.filled_on, l.fuel_type, l.quantity, l.unit,
         l.amount, l.currency_id, l.institution_id, COALESCE(i.name, ''),
         l.created_at, l.updated_at
  FROM auto_fuel_logs l
  LEFT JOIN institutions i ON i.id = l.institution_id
  WHERE l.auto_id = ?
  ORDER BY l.filled_on DESC, l.id DESC
  ```
- **Borrado en cascada**: la FK de `auto_fuel_logs` a `autos` usa `ON DELETE CASCADE`; la FK a `institutions` queda en `RESTRICT` para no perder el historial si se intenta borrar una gasolinera con cargas.

#### 5.2.3 Backend — service

- **Responsabilidad**: validar y orquestar.
- **Ubicación**:
  - `internal/services/auto.go`: `Create` y `Update` reciben `fuelType` como último parámetro, lo normalizan y validan (incluye `''`).
  - `internal/services/auto_fuel_log.go` (nuevo): `List`, `Create`, `Update`, `Delete`; valida auto existente, auto no eléctrico, moneda existente (mismo patrón que `AutoMaintenanceService`), institución gasolinera, fecha, cantidad, unidad y monto.
  - `internal/services/institution.go`: recibe `*storage.InstitutionCategoryStorage` mediante `SetCategoryStorage` (sin cambiar la firma de `NewInstitutionService`) para validar la categoría `gas_station`; fuerza `scope=auto` cuando el ámbito viene vacío y rechaza `home`/`both`. En `Update`, resuelve la categoría/ámbito actuales antes de validar el merge parcial. Si la categoría es `gas_station` y el storage de categorías no está configurado, responde error de configuración (no permite datos inválidos).
  - `internal/services/institution_category.go`: rechaza borrar la categoría `gas_station` (categoría del sistema).
- **Reglas**:
  - Si `fuel_type` de la carga viene vacío, se usa `auto.fuel_type`.
  - Si el auto es `electric`, responde error de validación «un auto eléctrico no registra combustible».
  - Si el auto no tiene `fuel_type` y la carga tampoco lo trae, error «el tipo de combustible es requerido».
  - `institution_id` debe existir, tener categoría `gas_station` y ámbito `auto`/`both`; si no, error «la institución no es una gasolinera». En el update, si `institution_id` no cambia, no se revalida la categoría (permite editar monto/fecha aunque la institución haya cambiado de categoría).
  - `filled_on` se valida con `time.Parse("2006-01-02", ...)`.
  - El update permite merge parcial de campos; si cambia `fuel_type` o `institution_id`, se revalida.
- **Instituciones**: al crear una institución `gas_station`, el ámbito por defecto es `auto`; `home`/`both` responde error. En `Update`, si `CategoryID` o `Scope` vienen vacíos se conserva el valor actual; si la categoría final es `gas_station`, el ámbito final debe ser `auto`. La categoría `gas_station` no se puede eliminar desde `DELETE /api/institution-categories/{id}`. El borrado de una gasolinera con cargas queda bloqueado por la FK y el handler devuelve `409`.

#### 5.2.4 Backend — API y rutas

- **Ubicación**:
  - `internal/api/auto_handlers.go`: `autoRequest` suma `FuelType string \`json:"fuel_type"\``; `CreateAuto`/`UpdateAuto` lo pasan al service.
  - `internal/api/auto_fuel_log_handlers.go` (nuevo): `ListFuelLogs`, `CreateFuelLog`, `UpdateFuelLog`, `DeleteFuelLog`.
  - `internal/api/institution_handlers.go`: `DeleteInstitution` traduce el error de institución en uso a `409 conflict`.
  - `internal/api/institution_category_handlers.go`: traduce la protección de `gas_station` a `400 invalid_request`.
  - `internal/api/handlers.go`: campo `autoFuelLog *AutoFuelLogHandlers` y `SetAutoFuelLogHandlers`.
  - `internal/api/routes.go`: rutas bajo `authMiddleware`.
  - `cmd/server/main.go`: construir `AutoFuelLogStorage`, `AutoFuelLogService` y handlers; inyectar `InstitutionCategoryStorage` en `InstitutionService`.
- **Rutas**:
  - `GET /api/autos/{id}/fuel-logs`
  - `POST /api/autos/{id}/fuel-logs`
  - `PUT /api/autos/{id}/fuel-logs/{log_id}`
  - `DELETE /api/autos/{id}/fuel-logs/{log_id}`

#### 5.2.5 Frontend — tipos, API y helpers

- **Ubicación**:
  - `frontend/src/types/index.ts`: `Auto.fuel_type?: AutoFuelType | ''`; `AutoFuelType = 'gasoline' | 'diesel' | 'electric'`; `AutoFuelUnit = 'liters' | 'gallons'`; `AutoFuelLog` (`institution_id`, `institution_name`) y `AutoFuelLogInput`.
  - `frontend/src/api/index.ts`: `autos.fuelLogs.list/create/update/delete`; se reutilizan `institutions.list('auto')` e `institutionCategories.list()` para el selector de gasolinera.
  - `frontend/src/utils/policyCountdown.ts` (nuevo): `policyCountdown`, `sortInsurancePolicies`, `telHref`.
  - `frontend/src/utils/auto.ts`: `gasStationOptions(institutions, categories)` (filtra `gas_station` + ámbito `auto`/`both`).
  - `frontend/tests/policyCountdown.test.ts` (nuevo) y `frontend/tests/auto.test.ts` (nuevo o ampliado).
- **`policyCountdown(endDate, lang, today?)`** devuelve `{ days, tone, text } | null`:
  - `today` por defecto `new Date()`; se compara a medianoche local.
  - Días = diferencia de días calendario (`end - today`).
  - Unidad: `|días| < 14` → día; `< 60` → semana (`trunc(|días|/7)`); `< 365` → mes (`trunc(|días|/30)`); `>=365` → año (`trunc(|días|/365)`).
  - Texto: patrones es/en con singular/plural: `en {n} día(s)/semana(s)/mes(es)/año(s)` y `hace {n} …`; 0 días → «hoy»/«today».
  - Tono: `days <= 30` → `danger`; `days <= 180` → `warning`; resto → `success`. Vencido (`days < 0`) → `danger`.
- **`sortInsurancePolicies(items, today?)`** devuelve `{ current, expired }` con el orden de REQ-001; `end_date` vacío/null cuenta como vigente sin fecha y va al final de `current`. No usa `active`.
- **`telHref(value)`** devuelve `string | null`: recorta, conserva `+` inicial, quita todo lo que no sea dígito; exige 5–15 dígitos; devuelve `tel:<+?digits>` o `null`.
- **Sin dependencias nuevas**: todo usa APIs nativas del navegador y TypeScript.

#### 5.2.6 Frontend — detalle del auto

- **Ubicación**:
  - `frontend/src/pages/AutoShowPage.tsx`
    - `TabKey` suma `'combustible'`; el parámetro `?tab=combustible` se reconoce.
    - Nuevo estado `insuranceView: 'active' | 'expired'` y `fuelLogs`, `fuelLogsLoading`, `showFuelModal`, `editFuelLog`, `deleteFuelLogTarget`.
    - `loadFuelLogs` se suma al `Promise.all` inicial.
    - Pestaña Seguros: sub-`Tabs` Vigentes/Vencidos (solo si hay vencidos), lista de vigentes agrupada por institución, vencidos en lista plana.
    - Pestaña Combustible: `CardMenu` de alta, cards, estado vacío y aviso para eléctricos.
  - `frontend/src/components/auto/AutoInsuranceCard.tsx`
    - Recibe `today?: Date` o calcula localmente; muestra el chip de cuenta regresiva en vigentes.
    - La fila «Nº aseguradora» usa `telHref` y renderiza `<a href="tel:...">` con ícono `phone` cuando aplica.
    - `DetailRow.value` pasa a `React.ReactNode` para admitir el enlace.
  - `frontend/src/components/auto/AutoFuelLogCard.tsx` (nuevo): card de lectura con fecha, gasolinera (`institution_name`), tipo, cantidad/unidad y monto; `CardMenu` Editar/Eliminar.
  - `frontend/src/components/auto/FuelLogModal.tsx` (nuevo): modal de alta/edición. Al abrirse carga `institutions.list('auto')` y `institutionCategories.list()` en paralelo, resuelve la categoría `gas_station` y arma el `Select` searchable de gasolineras con `addOption(t('app.add'))` al final. Si la categoría no existe, muestra un error y deshabilita Guardar. Al elegir «Agregar» abre `QuickInstitutionModal` con `categoryID` de gasolineras, `categoryName` y `scope='auto'`; al crear, agrega la institución a la lista y la selecciona.
  - `frontend/src/components/QuickInstitutionModal.tsx`: nueva prop `scope?: 'home' | 'auto' | 'both'` (default `both` para no romper talleres). Con `scope='auto'` muestra un `Select` deshabilitado con la única opción Auto y guarda `scope: 'auto'`; la categoría viene fijada por prop y no se puede cambiar.
  - `frontend/src/pages/InstitutionFormPage.tsx`: si la categoría elegida es `gas_station`, fuerza `visible_auto=true`, `visible_home=false` y deshabilita la opción Casa; el backend igual rechaza `home`/`both`.
  - `frontend/src/pages/AutoFormPage.tsx`: `Select` de combustible obligatorio; incluye `fuel_type` en el payload; carga el valor en edición.
- **Detalle del auto**: agregar una fila «Combustible» en el bloque de motor/chasis/VIN cuando `auto.fuel_type` no esté vacío, con la etiqueta traducida.

#### 5.2.7 Frontend — componentes y patrones

- **Sub-pestañas**: `Tabs<TabKey>` con `items` filtrados; `Vigentes` con ícono `check` y contador; `Vencidos` con ícono `clock`, contador y `dot: 'danger'` si hay vencidos.
- **Cards**: `AutoInsuranceCard` conserva `CardMenu` y el aviso de bloqueo; `AutoFuelLogCard` sigue el mismo patrón.
- **Modal**: `FuelLogModal` usa `fixed inset-0 ... z-[60]`, sin `onClick` de cierre en el overlay, X visible y botones Cancelar/Guardar; `onClick={e => e.stopPropagation()}` en el panel.
- **Formulario**: `Field`/labels existentes, `NumberInput` para cantidad y monto, `Select` para unidad/moneda/tipo/gasolinera, `input type="date"` para fecha. La gasolinera es `Select` searchable con las instituciones de categoría `gas_station` y la opción «Agregar» (`addOption`) al final; no hay input de texto libre.
- **Moneda**: cargar `currencies` con `loadCurrencies()` y resolver el símbolo como en `MaintenanceModal`.
- **Estados**: spinner al cargar; botón Guardar deshabilitado mientras `submitting`; toast de éxito/error.
- **i18n nuevo**: `autos.tabs.fuel`, `autos.fuel.*` (título, fecha, gasolinera, placeholder, requerida, cantidad, unidad, litros, galones, monto, tipo, avisos, toasts, estado vacío, «Registrar carga», «Agregar gasolinera»), `institutions.quick_scope_auto` («Se creará visible solo para autos») y las etiquetas de categoría se toman del nombre que devuelve la API.

### 5.3 Modelo de datos

```
autos (existente)
├─ id, year, model, brand, color, icon, motor, chasis, vin, placa, ...
└─ fuel_type TEXT NOT NULL DEFAULT '' CHECK ('', 'gasoline', 'diesel', 'electric')

auto_fuel_logs (nueva)
├─ id INTEGER PK
├─ auto_id INTEGER NOT NULL FK autos(id) ON DELETE CASCADE
├─ filled_on TEXT NOT NULL            -- YYYY-MM-DD
├─ fuel_type TEXT NOT NULL            -- gasoline | diesel (snapshot)
├─ quantity REAL NOT NULL             -- > 0
├─ unit TEXT NOT NULL                 -- liters | gallons
├─ amount REAL NOT NULL               -- > 0
├─ currency_id INTEGER NOT NULL FK currencies(id)
├─ institution_id INTEGER NOT NULL FK institutions(id)   -- gasolinera
├─ created_at, updated_at
└─ INDEX (auto_id, filled_on DESC, id DESC)

institution_categories (dato sembrado)
└─ ('gas_station', 'Gasolineras', 'Estaciones de servicio y combustible', 'fuel')
```

`institution_name` no se guarda: se obtiene con `JOIN institutions` para la API y las tools.

Migración `0070_auto_fuel_logs.up.sql` (resumen):

```sql
ALTER TABLE autos ADD COLUMN fuel_type TEXT NOT NULL DEFAULT ''
    CHECK (fuel_type IN ('', 'gasoline', 'diesel', 'electric'));

INSERT OR IGNORE INTO institution_categories (key, name, description, icon_key)
VALUES ('gas_station', 'Gasolineras', 'Estaciones de servicio y combustible', 'fuel');

CREATE TABLE IF NOT EXISTS auto_fuel_logs (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    auto_id INTEGER NOT NULL,
    filled_on TEXT NOT NULL,
    fuel_type TEXT NOT NULL CHECK (fuel_type IN ('gasoline', 'diesel')),
    quantity REAL NOT NULL CHECK (quantity > 0),
    unit TEXT NOT NULL CHECK (unit IN ('liters', 'gallons')),
    amount REAL NOT NULL CHECK (amount > 0),
    currency_id INTEGER NOT NULL,
    institution_id INTEGER NOT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (auto_id) REFERENCES autos(id) ON DELETE CASCADE,
    FOREIGN KEY (currency_id) REFERENCES currencies(id),
    FOREIGN KEY (institution_id) REFERENCES institutions(id)
);

CREATE INDEX IF NOT EXISTS idx_auto_fuel_logs_auto_date
    ON auto_fuel_logs(auto_id, filled_on DESC, id DESC);
```

Down: `DROP INDEX`, `DROP TABLE`, borrar la categoría solo si ninguna institución la usa (`DELETE ... WHERE key='gas_station' AND NOT EXISTS (...)`), y `ALTER TABLE autos DROP COLUMN fuel_type`.

La tabla `institutions` no cambia de esquema: la categoría es un dato y el ámbito se valida en el servicio.

### 5.4 APIs / Contratos

#### Endpoint: `GET /api/autos/{id}/fuel-logs`

**Response 200**:
```json
[
  {
    "id": 1,
    "auto_id": 1,
    "filled_on": "2026-11-15",
    "fuel_type": "diesel",
    "quantity": 40,
    "unit": "liters",
    "amount": 45.5,
    "currency_id": 1,
    "institution_id": 7,
    "institution_name": "Estación Demo",
    "created_at": "2026-11-15T10:00:00Z",
    "updated_at": "2026-11-15T10:00:00Z"
  }
]
```

#### Endpoint: `POST /api/autos/{id}/fuel-logs`

**Request**:
```json
{
  "filled_on": "2026-11-15",
  "fuel_type": "diesel",
  "quantity": 40,
  "unit": "liters",
  "amount": 45.5,
  "currency_id": 1,
  "institution_id": 7
}
```

**Response 201**: la carga creada.  
**Errores**: `400 invalid_request` (validación, incluida institución que no es gasolinera), `404 not_found` (auto inexistente).

#### Endpoint: `PUT /api/autos/{id}/fuel-logs/{log_id}`

**Request**: campos parciales o completos; los omitidos conservan su valor.  
**Response 200**: la carga actualizada.  
**Errores**: `400 invalid_request`, `404 not_found`.

#### Endpoint: `DELETE /api/autos/{id}/fuel-logs/{log_id}`

**Response 200**: `{"message":"Carga eliminada"}`.  
**Errores**: `404 not_found`.

#### Endpoints de apoyo para el selector de gasolinera

No cambian: `GET /api/institutions?scope=auto` y `GET /api/institution-categories` se reutilizan para listar las instituciones y resolver la categoría `gas_station`. El filtro por categoría se hace en el frontend (lista pequeña) y el backend valida la categoría al guardar la carga. El alta rápida usa `POST /api/institutions` con `category_id` de Gasolineras y `scope=auto`.

#### Endpoint: `GET /api/autos/{id}/services` (cambio de orden)

Mismo contrato JSON; cambia el orden de los elementos según REQ-001. No se agregan campos.

#### Contrato MCP (resumen)

- `auto_fuel_logs_list`: `{ auto_id, log_id? }` → lista de cargas con `institution_id` e `institution_name`.
- `auto_fuel_logs_create`: `{ auto_id, filled_on, quantity, unit, amount, currency_id, institution_id, fuel_type?, dry_run? }`.
- `auto_fuel_logs_update`: `{ auto_id, log_id, filled_on?, fuel_type?, quantity?, unit?, amount?, currency_id?, institution_id?, dry_run? }`.
- `auto_fuel_logs_delete`: `{ auto_id, log_id, dry_run? }`.
- `autos_create` / `autos_update`: suma `fuel_type?` (`gasoline|diesel|electric|""`).
- `autos_list`: la salida incluye `fuel_type`.
- `institutions_create` / `institutions_update`: sin cambios de schema; sí cambian descripción y validación: `category=gas_station` exige `scope=auto` (si se omite, se asume `auto`) y rechaza `home`/`both`. `entities_search` devuelve `category_id` y `scope` como antes.
- `institution_categories` no tiene tools propias; la categoría se siembra y se protege en el servicio.

### 5.5 Dependencias

- **Internas**: `models`, `storage`, `services` (autos e instituciones), `api`, `mcp/api`, `mcp/tools/autos`, `mcp/tools/entities`, `AutoShowPage`, `AutoFormPage`, `AutoInsuranceCard`, `AddInsuranceModal` (sin cambios funcionales), `QuickInstitutionModal`, `InstitutionFormPage`, `Tabs`, `CardMenu`, `NumberInput`, `Select`, `DeleteModal`, `Toast`.
- **Externas**: ninguna nueva. El helper no usa librerías de fechas.
- **Base de datos**: SQLite (modernc), migración `0070`.

---

## 6. Impacto en tools MCP

> Obligatorio (`DELIV-MCP-IMPACT`). Análisis con `./scripts/check-mcp-impact.sh --files ...` y validación de subagente (`DELIV-MCP-IMPACT-SUBAGENT`).

### 6.1 Tools con cambio funcional o de contrato

| Tool | ¿Afectada? | Motivo / ruta de dependencia | Contrato |
|---|---|---|---|
| `autos_list` | Sí | `internal/mcp/tools/autos/list.go` → `GET /api/autos` → `AutoHandlers.ListAutos` → `storage/auto.go` → `autos` | La salida suma `fuel_type`; el input no cambia. El golden no congela `output_schema`, se cubre con test explícito |
| `autos_create` | Sí | `create.go` → `api.AutoRequest` → `POST /api/autos` → `services/auto.go` → `storage/auto.go` → `autos` | Input suma `fuel_type?`; salida suma `fuel_type` |
| `autos_update` | Sí | `update.go` → `GET/PUT /api/autos/{id}` → `services/auto.go` → `storage/auto.go` → `autos` | Input suma `fuel_type?`; salida suma `fuel_type` |
| `auto_fuel_logs_list` | Sí (nueva) | `fuel.go` → `internal/mcp/api/autos.go` → `GET /api/autos/{id}/fuel-logs` → `AutoFuelLogHandlers` → `AutoFuelLogService` → `AutoFuelLogStorage` + `InstitutionStorage.GetCategoryKey` → `auto_fuel_logs` + `institutions` | Nueva, `readOnlyHint=true`; salida con `institution_id` e `institution_name` |
| `auto_fuel_logs_create` | Sí (nueva) | `fuel.go` → `POST /api/autos/{id}/fuel-logs` → mismas capas; valida institución `gas_station` | Nueva, escritura con `dry_run`; input `institution_id` |
| `auto_fuel_logs_update` | Sí (nueva) | `fuel.go` → `PUT /api/autos/{id}/fuel-logs/{log_id}` → mismas capas | Nueva, escritura con `dry_run`; input `institution_id` |
| `auto_fuel_logs_delete` | Sí (nueva) | `fuel.go` → `DELETE /api/autos/{id}/fuel-logs/{log_id}` → mismas capas | Nueva, escritura con `dry_run` |
| `institutions_create` | Sí | `entities/institutions.go` → `POST /api/institutions` → `InstitutionHandlers.CreateInstitution` → `InstitutionService.Create` → `InstitutionStorage.Create` → `institutions` + `institution_categories` | Sin cambio de schema; cambia descripción y validación: `gas_station` fuerza/valida `scope=auto` |
| `institutions_update` | Sí | `entities/institutions.go` → `PUT /api/institutions/{id}` → `InstitutionService.Update` → `InstitutionStorage.Update` | Sin cambio de schema; cambia descripción y validación de categoría/ámbito; el merge parcial resuelve la categoría actual |
| `institutions_delete` | Sí | `entities/institutions.go` → `DELETE /api/institutions/{id}` → `InstitutionService.Delete` → `InstitutionStorage.Delete` → `institutions` (FK `auto_fuel_logs.institution_id` RESTRICT) | Sin cambio de schema; cambia el comportamiento: borrar una gasolinera con cargas devuelve `409` y conserva el historial |

### 6.2 Tools afectadas solo por dependencia de manifiesto (sin cambio de contrato)

| Tool | Motivo |
|---|---|
| `autos_maintenance_register`, `autos_inspection_register`, `autos_insurance_register` | Dependen de `internal/mcp/tools/autos/` y de `internal/mcp/api/autos.go`, que se editan para las tools nuevas. El orden de pólizas no se expone en ninguna tool: `autos_insurance_register` solo lista para detectar duplicados |
| `auto_inspections_list`, `auto_inspections_update`, `auto_inspections_delete`, `auto_inspections_ignore` | Dependen de `internal/mcp/tools/autos/` y de modelos/storage de autos |
| `auto_rentals_list`, `auto_rentals_create`, `auto_rentals_update`, `auto_rentals_delete`, `autos_finance_summary`, `autos_inspection_alerts` | Dependen de `internal/storage/auto.go` y `internal/mcp/api/autos.go` |
| `entities_search`, `services_create`, `services_update`, `services_delete` | Dependen de `internal/services/institution.go` / `internal/storage/auto.go` / `internal/storage/auto_service.go` y de modelos compartidos. `entities_search` ya devuelve `category_id`/`scope`; sin cambio de contrato |
| `homes_create`, `homes_update`, `institutions_create`, `institutions_update`, `institutions_delete`, `banks_create`, `bank_accounts_search`, `bank_accounts_create`, `bank_accounts_update`, `credit_cards_search`, `credit_cards_create`, `credit_cards_update`, `bills_list`, `bills_generate`, `bills_pay`, `bills_by_month`, `bills_summary`, `bills_projection`, `pension_month_summary`, `pension_catalogs_list`, `rental_leases_list`, `rental_lease_get`, `rental_home_status`, `rental_portfolio_summary`, `debt_bills_list`, `credit_card_statements_list`, `credit_card_statements_get`, `home_maintenance_list`, `home_maintenance_labor_register`, `home_maintenance_supplies_register`, `home_maintenance_create`, `home_maintenance_item_move`, `home_maintenance_get`, `home_maintenance_update`, `home_maintenance_item_update`, `home_maintenance_item_delete`, `home_work_request_list`, `home_work_request_get`, `home_work_request_create`, `home_work_request_update`, `home_work_request_convert`, `home_work_request_status`, `home_work_request_attachment_list`, `home_work_request_attachment_upload_link`, `home_work_request_attachment_add`, `home_work_request_attachment_delete`, `automation_accounts_list`, `automation_runs_list`, `alerts_list`, `settings_status`, `budget_categories_list`, `budget_accounts_list`, `budget_transactions_create`, `budget_transactions_list`, `budget_month_view` | `shared.affects_all` incluye `cmd/server/`, `internal/api/routes.go`, `internal/api/handlers.go`, `internal/models/`, `internal/db/`, `migrations/` e `internal/mcp/api/`, que esta spec toca. Sin cambio de contrato |

> Catálogo completo afectado por archivos compartidos (78 tools existentes + 4 nuevas = 82): `bills_list`, `bills_generate`, `bills_pay`, `homes_create`, `homes_update`, `institutions_create`, `banks_create`, `services_create`, `entities_search`, `autos_list`, `autos_create`, `autos_update`, `autos_maintenance_register`, `autos_inspection_register`, `autos_insurance_register`, `bank_accounts_search`, `bank_accounts_create`, `bank_accounts_update`, `credit_cards_search`, `credit_cards_create`, `credit_cards_update`, `pension_month_summary`, `pension_catalogs_list`, `rental_leases_list`, `rental_lease_get`, `rental_home_status`, `rental_portfolio_summary`, `debt_bills_list`, `credit_card_statements_list`, `credit_card_statements_get`, `home_maintenance_list`, `home_maintenance_labor_register`, `home_maintenance_supplies_register`, `home_maintenance_create`, `home_maintenance_item_move`, `home_maintenance_get`, `home_maintenance_update`, `home_maintenance_item_update`, `home_maintenance_item_delete`, `autos_inspection_alerts`, `bills_by_month`, `bills_summary`, `bills_projection`, `services_get`, `automation_accounts_list`, `automation_runs_list`, `alerts_list`, `settings_status`, `budget_categories_list`, `budget_accounts_list`, `budget_transactions_create`, `budget_transactions_list`, `budget_month_view`, `home_work_request_list`, `home_work_request_get`, `home_work_request_create`, `home_work_request_update`, `home_work_request_convert`, `home_work_request_status`, `home_work_request_attachment_list`, `home_work_request_attachment_upload_link`, `home_work_request_attachment_add`, `home_work_request_attachment_delete`, `auto_rentals_create`, `auto_rentals_delete`, `auto_rentals_list`, `auto_rentals_update`, `autos_finance_summary`, `institutions_delete`, `institutions_update`, `services_delete`, `services_update`, `auto_inspections_list`, `auto_inspections_update`, `auto_inspections_delete`, `auto_inspections_ignore`, `debt_bills_pay`, `debt_bills_payment_reference_update`, `auto_fuel_logs_list`, `auto_fuel_logs_create`, `auto_fuel_logs_update`, `auto_fuel_logs_delete`.

### 6.3 Cobertura CRUD

| Entidad | Tipo | Operaciones | Tools | Migraciones |
|---|---|---|---|---|
| `auto_fuel_logs` | `crud` | create / read / list / update / delete | `auto_fuel_logs_create`, `auto_fuel_logs_list` (read y list), `auto_fuel_logs_update`, `auto_fuel_logs_delete` | `0070_auto_fuel_logs.up.sql`, `0070_auto_fuel_logs.down.sql` |
| `autos` | `support` | create / read / list / update (sin `autos_delete` MCP; el borrado sigue por UI/HTTP) | `autos_create`, `autos_list`, `autos_update` | `0070_auto_fuel_logs.up.sql`, `0070_auto_fuel_logs.down.sql` |
| `institutions` | `crud` | create / read / list / update / delete (ya cubiertas; se reutilizan para gasolineras) | `institutions_create`, `entities_search` (read y list), `institutions_update`, `institutions_delete` | Sin cambio de esquema; la categoría `gas_station` es un dato sembrado |

`docs/mcp/tools/crud-coverage.json` debe declarar `auto_fuel_logs` como `crud` con las cuatro tool names y agregar `SPEC-175` + `0070` a la entrada `autos` (`kind: support`), porque la migración altera esa tabla. `institutions` ya está declarada como `crud`; la spec no cambia su esquema, así que no requiere tools nuevas. El guardrail `./scripts/check-mcp-crud-coverage.sh --staged` lo valida.

### 6.4 Manifiesto, contrato y tests

- **Manifiesto**: agregar las 4 tools a `docs/mcp/tools/impact.json` con `docs`, `entrypoints`, `dependencies`, `endpoints` y `tests`; `./scripts/check-mcp-impact.sh --check-map` debe pasar (78 → 82 tools al integrarse con SPEC-177/178).
- **Contrato**: regenerar `docs/mcp/tools/contracts.json` con `go test ./internal/mcp/tools/all -run TestToolContracts -update-contracts` y revisar el diff. El cambio es intencional: 4 tools nuevas, `fuel_type` en `autos_create`/`autos_update` y descripciones de `institutions_create`/`institutions_update` con la regla de gasolineras.
- **Fakes**: agregar los métodos de fuel logs a `api.AutosAPI`; actualizar `contractAPI` (`internal/mcp/tools/all/contract_test.go`) y `fakeAPI` (`internal/mcp/tools/autos/tools_test.go`).
- **Contrato backend**: ampliar `TestMCPBackendContract` con un flujo API key → `GET/POST/PUT/DELETE /api/autos/{id}/fuel-logs` → servicio → storage → JSON, verificar `fuel_type` en autos y que una carga con una institución que no es gasolinera sea rechazada.
- **Tests MCP**: `internal/mcp/tools/autos/fuel_test.go` (o dentro de `tools_test.go`): list/create/update/delete, dry_run, auto eléctrico, validaciones.
- **Docs**: `docs/mcp/tools/autos.md` (nuevas tools, `fuel_type`, `institution_id`) y `docs/mcp/tools/entities.md` (gasolineras: categoría `gas_station`, ámbito auto), más los contadores de tools en `docs/mcp/tools/README.md` / `docs/mcp/README.md`; delegar la redacción a un subagente (`DELIV-MCP-DOCS-SUBAGENT`).

**Validación subagente:** `explore` — sesión `ses_dd692765cffeW8JsQBN3DOilnH` — veredicto actualizado: SÍ hay impacto MCP; 4 tools nuevas (`auto_fuel_logs_list/create/update/delete`) con input `institution_id` y output `institution_name`; cambio de contrato de entrada en `autos_create`/`autos_update` y de salida en `autos_list`/`autos_create`/`autos_update` por `fuel_type`; cambio funcional sin cambio de schema en `institutions_create`/`institutions_update` (gas_station ⇒ scope auto) y en `institutions_delete` (FK RESTRICT bloquea borrar gasolineras con cargas); `entities_search` solo por dependencia (ya devuelve `category_id`/`scope`). No se agregan tools de gasolineras: se reutilizan las de instituciones. Requiere regenerar `contracts.json` (descripciones de `institutions_*` y `autos_*`), actualizar `impact.json`, `crud-coverage.json` (`auto_fuel_logs` crud + `0070` en `autos`; `institutions` no cambia), `autos.md`, `entities.md` y contadores 76→80.

**Manifest**: `docs/mcp/tools/impact.json`  
**Contrato**: `docs/mcp/tools/contracts.json`  
**Cobertura CRUD**: `docs/mcp/tools/crud-coverage.json`

---

## 7. Criterios de Aceptación

### 7.1 Funcionales

- [ ] `CA-AUTO-ORDER-001`: Con pólizas 2025–2026 (vencida) y 2026–2027 (vigente), `GET /api/autos/{id}/services` devuelve primero la 2026–2027; entre dos vigentes, primero la que vence antes; entre dos vencidas, primero la más reciente.
- [ ] `CA-AUTO-TABS-001`: La pestaña Seguros abre en Vigentes; Vencidos aparece solo si hay al menos una vencida y muestra el contador correcto; con 0 vigentes y N vencidas, Vigentes muestra el estado vacío y el botón «Ver vencidos (N)» cambia de sub-pestaña.
- [ ] `CA-AUTO-COUNTDOWN-001`: Una póliza que vence en 30 días muestra chip rojo; en 31 días, amarillo; en 180 días, amarillo; en 181 días, verde. El texto usa días (<14), semanas (14–59), meses (60–364) y años (≥365), en español e inglés.
- [ ] `CA-AUTO-COUNTDOWN-002`: Una póliza sin `end_date` no muestra chip y queda al final de Vigentes; una que vence hoy muestra chip rojo («hoy») y una vencida muestra «hace …» en Vencidos.
- [ ] `CA-AUTO-PHONE-001`: Un `insurer_number` `+1 555 0100` se renderiza como `<a href="tel:+15550100">`; `ASE-DEMO-01` se renderiza como texto plano; un valor con menos de 5 dígitos no genera enlace; el enlace tiene etiqueta accesible y foco visible.
- [ ] `CA-AUTO-FUEL-TYPE-001`: Crear un auto exige elegir Gasolina, Diésel o Eléctrico; el valor se guarda y se muestra en el detalle; editar un auto legado sin tipo exige elegirlo; el backend acepta `''` por API/MCP y rechaza `nafta` u otro valor.
- [ ] `CA-AUTO-FUEL-LOG-001`: Crear una carga con fecha, cantidad, unidad, monto, moneda y una gasolinera de la lista la muestra en la pestaña Combustible con el nombre de la institución; editar y eliminar actualizan la lista y muestran toast.
- [ ] `CA-AUTO-FUEL-LOG-002`: Con auto Diésel, el modal precarga Diésel; con auto Gasolina, Gasolina; con auto sin tipo, obliga a elegir; con auto Eléctrico, no hay alta y el backend responde `400`.
- [ ] `CA-AUTO-FUEL-LOG-003`: La lista ordena por fecha descendente y desempata por id; el contador de la pestaña coincide con las cargas; sin cargas se muestra el estado vacío.
- [ ] `CA-AUTO-FUEL-LOG-004`: Cantidad 0 o negativa, monto 0 o negativo, unidad inválida, moneda inexistente, institución inexistente o de otra categoría, o carga de otro auto responden `400`/`404` con mensaje claro y no persisten datos.
- [ ] `CA-AUTO-GASSTATION-001`: El selector de gasolinera lista solo instituciones con categoría `gas_station` y ámbito `auto`/`both`; no muestra instituciones de otras categorías ni de ámbito `home`.
- [ ] `CA-AUTO-GASSTATION-002`: La opción «Agregar» del selector abre el alta rápida con categoría Gasolineras fijada y ámbito Auto en un `Select` deshabilitado; al crear, la institución queda con `scope=auto`, aparece seleccionada y se usa al guardar la carga. El formulario completo de institución también fuerza Auto al elegir Gasolineras.
- [ ] `CA-AUTO-GASSTATION-003`: El backend rechaza crear/editar una institución `gas_station` con ámbito `home`/`both`, rechaza borrar la categoría `gas_station` y rechaza una carga con una institución que no sea gasolinera. Borrar una gasolinera con cargas devuelve un error claro y no elimina el historial.
- [ ] `CA-DATA-MIGRATIONS`: `0070` sube y baja sin errores sobre una copia de producción en `/tmp`; siembra la categoría `gas_station` una sola vez; `PRAGMA foreign_key_check` sin filas; los autos existentes quedan con `fuel_type=''`; las pólizas, instituciones y cargas previas no se alteran; el `down` conserva la categoría si quedó en uso.
- [ ] `CA-MCP-TOOLS-001`: `auto_fuel_logs_list` es de solo lectura; create/update/delete respetan `dry_run` y `P40LA_MCP_ALLOW_WRITES`; `autos_create`/`autos_update` aceptan `fuel_type` y `autos_list` lo devuelve; las tools de fuel logs usan `institution_id`.
- [ ] `CA-MCP-INSTITUTION-001`: `institutions_create`/`institutions_update` aceptan `category=gas_station` y validan `scope=auto` (default auto si se omite; rechazan home/both); `entities_search` sigue devolviendo `category_id`/`scope`; las descripciones del contrato se actualizan.
- [ ] `CA-MCP-CONTRACT-001`: `TestToolContracts` pasa con el golden regenerado; `TestMCPBackendContract` cubre el CRUD de fuel logs y la validación de gasolinera; `./scripts/check-mcp-impact.sh --staged --gate` pasa.
- [ ] `CA-MCP-CRUD-001`: `auto_fuel_logs` figura como `crud` con create/read/list/update/delete; `autos` figura como `support` con `0070`; `./scripts/check-mcp-crud-coverage.sh --staged` pasa.

### 7.2 UI / UX

- [ ] `CA-UI-SELECT`: Tipo de combustible, unidad, moneda y gasolinera usan `Select` (moneda y gasolinera `searchable`); `npm run check:ui` pasa.
- [ ] `CA-UI-SELECT-ADD`: La opción de agregar gasolinera usa `addOption(t('app.add'))`, ícono `plus`, al final de la lista; abre el alta rápida con el título específico «Agregar gasolinera».
- [ ] `CA-UI-NUMBER-INPUT`: Cantidad y monto usan `NumberInput`; no se agregó ningún archivo nuevo a `number-input-legacy.txt`; `npm run check:numbers` pasa.
- [ ] `CA-UI-TABS`: Sub-pestañas y pestaña Combustible usan `Tabs`; no hay `role="tablist"` fuera del componente; `check:ui` pasa.
- [ ] `CA-UI-CREATE-MENU`: El alta de carga está solo en el `CardMenu` de 3 puntos; no hay botón «+» ni «Crear» en el header ni en el estado vacío.
- [ ] `CA-UI-EDIT-LABEL`: Las acciones de edición dicen «Editar» (`app.edit`).
- [ ] `CA-UX-DETAIL-ACTIONS`: Editar/Eliminar de pólizas y cargas están dentro del `CardMenu`, sin íconos sueltos.
- [ ] `CA-UX-DETAIL-READONLY`: Las cards no tienen inputs ni botones Guardar; la edición va por modal.
- [ ] `CA-UX-MODAL`: `FuelLogModal` no cierra por click fuera, el overlay bloquea el fondo, la X está siempre visible, usa `z-[60]` y `DeleteModal` `z-[80]`.
- [ ] `CA-UX-EMPTY`: Sin pólizas se mantiene el estado vacío actual; sin vigentes se explica y se ofrece Vencidos; sin cargas se explica cómo registrar.
- [ ] `CA-UX-FEEDBACK`: Alta/edición/borrado de cargas muestran toast; los errores se ven junto al campo o en el toast.
- [ ] `CA-UX-FORMS`: El modal tiene Guardar/Cancelar, deshabilita Guardar mientras guarda y bloquea el envío con campos inválidos.
- [ ] `CA-UI-DARKMODE`: La pestaña Combustible, las sub-pestañas, los chips y el modal se ven legibles en tema oscuro y claro.
- [ ] `CA-UI-I18N`: `check:i18n` pasa; todas las claves nuevas existen en `es` y `en`; no se editó `public/i18n/`.
- [ ] `CA-UI-STYLE`: Se usan tokens `rounded-ios`, `shadow-ios`, `bg-card`, `text-text-secondary`; sin colores hardcodeados.

### 7.3 No funcionales

- [ ] `CA-NF-001`: Con 1.000 cargas en un auto, `GET /fuel-logs` responde <150 ms en local; la migración <1 s sobre la copia de producción.
- [ ] `CA-NF-002`: No se agregaron dependencias a `go.mod` ni a `frontend/package.json`; el bundle no incorpora librerías de fechas.
- [ ] `CA-NF-003`: El endpoint y las tools requieren autenticación/API key; sin acceso anónimo.

### 7.4 Testing

- **Unit tests Go**: validación de `fuel_type` (auto), validaciones de carga, default desde el auto, auto eléctrico, pertenencia de la carga al auto, orden de pólizas en storage.
- **Integration tests Go**: handlers `GET/POST/PUT/DELETE /fuel-logs`; migración 0070 sobre DB temporal; `TestMCPBackendContract`.
- **Frontend tests**: `policyCountdown` (umbrales 30/31/180/181, unidades, es/en, hoy, vencido, sin fecha), `sortInsurancePolicies` (vigentes/vencidas, null, empates) y `telHref` (`+`, espacios, guiones, alfanumérico, corto). Se agrega un helper puro `gasStationOptions(institutions, categories)` con test: solo devuelve instituciones de categoría `gas_station` y ámbito `auto`/`both`.
- **MCP tests**: tools nuevas, dry_run, escrituras deshabilitadas, contrato; validación de institución gasolinera; `institutions_create`/`institutions_update` con categoría gas_station y ámbito inválido; `TestToolContracts`.
- **Manual**: móvil 360–400 px, tema claro/oscuro, auto Diésel/Gasolina/Eléctrico, póliza vigente y vencida, enlace `tel:` en un teléfono real, alta rápida de gasolinera desde el selector (solo Auto) y selección automática de la nueva institución.
- **Datos**: validar la migración y el orden contra una copia de producción en `/tmp` (borrarla al terminar).

### 7.5 Proceso, reglas y entrega

- [ ] `CA-ARCH-LAYERS`: el SQL de `auto_fuel_logs` vive solo en `internal/storage`; el handler no tiene lógica de negocio; el service no tiene SQL.
- [ ] `CA-ARCH-IHOST`: no se agregan procesos, workers, cachés ni dependencias; la migración es aditiva y la tabla nueva es pequeña.
- [ ] `CA-UI-LIST-PATTERN`: Seguros y Combustible usan cards con `CardMenu`; no hay formularios inline en los listados.
- [ ] `CA-UX-LOADING`: el detalle muestra spinner mientras carga y el botón Guardar se deshabilita durante el guardado.
- [ ] `CA-UX-PREREQ`: crear una carga con un auto inexistente responde `404`; con un auto eléctrico responde `400`; con una institución que no es gasolinera responde `400`; el frontend oculta el alta eléctrica y solo ofrece gasolineras válidas antes de llamar a la API.
- [ ] `CA-UI-GUARDRAIL`: `npm run check:ui`, `npm run check:i18n`, `npm run check:numbers` y `npm run build` pasan.
- [ ] `CA-SEC-SYNTHETIC`: la spec, los tests y los ejemplos usan `Proveedor Demo`, `Estación Demo`, `DEMO-001`, `+1 555 0100`; no hay pólizas, teléfonos, montos ni gasolineras reales.
- [ ] `CA-SEC-COMMIT`: `git diff --cached` revisado; sin DBs, PDFs, exports, secretos ni PII; hooks instalados y sin `--no-verify`.
- [ ] `CA-TEST-LOCAL`: `go build ./...`, `go test ./...`, `npm test`, `npm run check:*` y `npm run build` pasan antes del commit.
- [ ] `CA-TEST-MCP-CONTRACT`: `go test ./internal/mcp/...` y `go test ./internal/api -run TestMCPBackendContract` pasan; el golden `contracts.json` fue regenerado y revisado.
- [ ] `CA-TEST-SERVER`: el server local responde `{"status":"ok"}` en `/health` (`./scripts/check-server.sh`) y la prueba manual usa el usuario de `./scripts/create-test-user.sh`; si se reinicia, se usa `killall p40la-ihost`.
- [ ] `CA-TEST-USER-FLOW`: no se marca la spec como terminada sin la confirmación explícita del usuario sobre las pruebas manuales (🤖).
- [ ] `CA-DATA-PRODCOPY`: la migración, el orden y los conteos se validan contra una copia de producción en `/tmp`, que se borra al terminar; nunca se escribe en producción.
- [ ] `CA-DELIV-WORKTREE`: el trabajo ocurre en `/home/paulomcnally/github/p40la-ihost-spec-175`, rama `feature/SPEC-175`; `main` no se modifica.
- [ ] `CA-DELIV-CONFIRM`: merge y push solo con confirmación explícita del usuario; sin `--force`.
- [ ] `CA-DELIV-COMMIT`: los commits usan `SPEC-175: descripción corta`.
- [ ] `CA-DELIV-LABELS`: el issue usa `spec/draft` y las transiciones usan labels válidos.
- [ ] `CA-DELIV-MCP-DOCS`: `docs/mcp/tools/autos.md` y los contadores de tools se actualizan en el mismo commit, redactados por un subagente.
- [ ] `CA-DELIV-MCP-IMPACT`: la sección 6 declara las 82 tools afectadas por contrato o por manifiesto y registra `Validación subagente:`; `./scripts/check-mcp-impact.sh --staged --gate` pasa.
- [ ] `CA-DELIV-MCP-CRUD`: `auto_fuel_logs` está en `crud-coverage.json` con create/read/list/update/delete; `autos` declara `0070`; `./scripts/check-mcp-crud-coverage.sh --staged` pasa.

---

## 8. Plan de Implementación

### 8.1 Fases

| Fase | Descripción | Estimación | Dependencias |
|---|---|---|---|
| 1 | Migración 0070 (fuel logs + categoría gas_station), modelos, storage, orden de pólizas, validación de instituciones y services + tests | 1 día | — |
| 2 | Handlers, rutas, wiring y tests de API | 0.5 día | Fase 1 |
| 3 | Cliente MCP, tools, validación de gasolineras en instituciones, manifiesto, contrato, CRUD coverage y tests | 1 día | Fase 2 |
| 4 | Helpers frontend (`policyCountdown`, `sortInsurancePolicies`, `telHref`) + tests | 0.5 día | — |
| 5 | `AutoFormPage` fuel type + detalle; `AutoShowPage` sub-pestañas, cuenta regresiva y tel | 1 día | Fase 4 |
| 6 | Pestaña Combustible: card, modal con selector de gasolineras + alta rápida, API client, i18n | 1 día | Fases 2 y 5 |
| 7 | Guardrails, build, pruebas manuales y validación contra copia de producción | 0.5 día | Todas |
| 8 | Documentación MCP (subagente) y cierre de spec | 0.5 día | Fase 3 |

### 8.2 Archivos previstos

**Backend**
- `migrations/0070_auto_fuel_logs.up.sql`, `.down.sql`
- `internal/models/auto.go`, `internal/models/auto_fuel_log.go`
- `internal/storage/auto.go`, `internal/storage/auto_fuel_log.go`, `internal/storage/auto_service.go`
- `internal/services/auto.go`, `internal/services/auto_fuel_log.go`
- `internal/services/institution.go`, `internal/services/institution_category.go`
- `internal/api/auto_handlers.go`, `internal/api/auto_fuel_log_handlers.go`, `internal/api/institution_handlers.go`, `internal/api/institution_category_handlers.go`, `internal/api/handlers.go`, `internal/api/routes.go`
- `cmd/server/main.go`

**MCP**
- `internal/mcp/api/autos.go`
- `internal/mcp/tools/autos/fuel.go`, `tools.go`, `create.go`, `update.go`, `list.go`, `results.go`
- `internal/mcp/tools/entities/tools.go`, `internal/mcp/tools/entities/institutions.go` (descripciones/validación de gasolineras)
- `internal/mcp/tools/autos/tools_test.go`, `protocol_test.go`
- `internal/mcp/tools/entities/tools_test.go`
- `internal/mcp/tools/all/contract_test.go`
- `internal/api/mcp_backend_contract_test.go`
- `docs/mcp/tools/impact.json`, `contracts.json`, `crud-coverage.json`, `autos.md`, `entities.md`, `README.md`

**Frontend**
- `frontend/src/types/index.ts`, `frontend/src/api/index.ts`
- `frontend/src/utils/policyCountdown.ts`, `frontend/src/utils/auto.ts`
- `frontend/src/pages/AutoShowPage.tsx`, `frontend/src/pages/AutoFormPage.tsx`, `frontend/src/pages/InstitutionFormPage.tsx`
- `frontend/src/components/auto/AutoInsuranceCard.tsx`, `AutoFuelLogCard.tsx`, `FuelLogModal.tsx`
- `frontend/src/components/QuickInstitutionModal.tsx`
- `frontend/public/i18n/es.json`, `en.json`
- `frontend/tests/policyCountdown.test.ts`, `frontend/tests/auto.test.ts`

---

## 9. Riesgos y Mitigaciones

| Riesgo | Impacto | Mitigación |
|---|---|---|
| Cambiar la firma de `AutoService.Create/Update` rompe callers y tests | Alto | Agregar `fuelType` como último parámetro, compilar y correr `go test ./...`; actualizar todos los call sites en el mismo commit |
| `ALTER TABLE autos ADD COLUMN` con `CHECK` en SQLite antiguo | Medio | modernc 1.32 soporta `ADD COLUMN` con `CHECK`; se prueba sobre copia de producción y en test de migración |
| Diferencias de zona horaria en la cuenta regresiva | Medio | Comparación por fecha local en el helper; backend solo ordena; tests con fecha fija |
| Textos de cuenta regresiva con plurales incorrectos | Bajo | Tests con fechas fijas para días/semanas/meses/años y es/en |
| Enlace `tel:` con un identificador alfanumérico | Bajo | `telHref` exige 5–15 dígitos; si no, texto plano |
| Gasolinera visible en selectores de servicios de auto | Bajo | La categoría es de proveedor; si molesta, se filtra `gas_station` en `ServiceFormPage` en una spec posterior. Se documenta en ADR-005 |
| Borrar una gasolinera con cargas | Medio | FK `RESTRICT` + error claro; el historial no se pierde. El usuario debe borrar o reasignar cargas primero |
| Borrar o renombrar la categoría `gas_station` | Medio | El servicio rechaza borrarla; el `key` es inmutable y el nombre se puede cambiar sin romper el filtro |
| Update parcial de institución con categoría/ámbito incompletos | Medio | El servicio resuelve la categoría y el ámbito actuales antes de validar el merge; tests de `institutions_update` |
| `InstitutionService` sin `SetCategoryStorage` en tests o arranque | Medio | Se inyecta en `cmd/server/main.go`; si la categoría es `gas_station` y falta el storage, el servicio responde error de configuración en vez de aceptar datos inválidos |
| Crecimiento de la tabla por cargas históricas | Bajo | Índice por auto/fecha; 1.000 filas ≈ 100 KB |
| Regenerar `contracts.json` sin justificar | Alto | Cambio declarado en esta spec; revisar el diff; gate `--staged --gate` |
| `autos` sigue sin `autos_delete` MCP | Medio | Se mantiene `kind: support`; la spec no cambia el ciclo de vida del auto; se declara `0070` y se actualizan las tools que exponen `fuel_type` |

---

## 10. Historial de Cambios

| Fecha | Versión | Cambio | Autor |
|---|---|---|---|
| 2026-11-29 | 1.0 | Creación de la spec (draft) | opencode |
| 2026-11-29 | 1.1 | Gasolinera pasa de texto libre a institución con categoría `gas_station` y ámbito auto; alta rápida con ámbito fijo; impacto MCP de `institutions_create`/`institutions_update` | opencode |
| 2026-11-29 | 1.2 | Implementación P0/P1 en el worktree: migración 0070, backend, frontend, MCP, tests y documentación | opencode |
| 2026-11-29 | 1.3 | La cuenta regresiva usa un helper localizado propio (textos concisos «en 3 meses»), no `Intl.RelativeTimeFormat` | opencode |
| 2026-12-01 | 1.4 | Integración con `main` (SPEC-177/178): catálogo 78 → 82 tools; filtro por año y resumen mensual de combustible (REQ-021/REQ-022); migración validada contra copia de producción; listo para release | opencode |
| 2026-12-01 | 1.5 | Release: merge `08bd4a30`; app `v0.5.34` (workflow `46672250146`) y MCP `mcp-v0.6.10` (workflow `46672255766`) multi-arch; bump `be6e9e78`; Tailscale sin cambios; issue #178 cerrado; worktree y rama liberados | opencode |
