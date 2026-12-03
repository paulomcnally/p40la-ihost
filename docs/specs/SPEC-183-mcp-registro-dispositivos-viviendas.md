---
title: "MCP: registro de dispositivos por vivienda"
id: "SPEC-183"
status: "released"
author: "opencode"
created: "2026-12-03"
updated: "2026-12-03"
github_issue: 186
release: "2026-12-03 — app v0.5.38 / MCP mcp-v0.6.14 (merge 7860947e, bump dbe89573)"
---

# MCP: registro de dispositivos por vivienda

**ID**: SPEC-183
**Estado**: released
**Autor**: opencode
**Creado**: 2026-12-03
**Actualizado**: 2026-12-03
**Release**: app `v0.5.38` / MCP `mcp-v0.6.14` — 2026-12-03

---

## 1. Resumen Ejecutivo

SPEC-166 liberó en la app web el **inventario de dispositivos por vivienda** (`home.device`): un dispositivo tiene nombre, tipo de un catálogo abierto, marca, modelo, año, número de serie, ubicación, notas, datos técnicos libres, capabilities declaradas y metadatos de integración no secretos (`protocol`, `host`, `mac`, `integration_ref`). El módulo HTTP ya expone `GET|POST /api/device-types`, `GET|POST /api/homes/{id}/devices`, `GET|PUT|DELETE /api/homes/{id}/devices/{device_id}` y `POST /api/homes/{id}/devices/{device_id}/status`. SPEC-166 dejó explícito que las tools MCP quedaban para una especificación posterior (§6.2 de esa spec).

Hoy un agente conectado al servidor MCP **no puede registrar un dispositivo en una casa**: no existe ninguna tool del dominio `home_device_*` ni forma de descubrir los tipos disponibles. La solicitud del usuario es directa: «agrega una tool o las necesarias para poder registrar dispositivos a las casas». Esta spec agrega un toolset `home_device_*` que envuelve la API existente, con las tools mínimas para completar el ciclo (descubrir tipos, crear, consultar, listar, editar, archivar/restaurar y eliminar) sin tocar el backend, el esquema ni el frontend.

El resultado esperado es un agente que pueda resolver una vivienda por nombre, resolver el tipo de dispositivo por catálogo, registrar el dispositivo con sus datos, verificar el resultado y corregirlo o retirarlo, respetando la compuerta de escritura del MCP y sin inventar capacidades de control: las tools **registran inventario**, no controlan el dispositivo, no abren conexiones de red y no guardan secretos.

**iHost**: cero dependencias nuevas y cero procesos nuevos. El MCP sigue siendo un cliente HTTP del backend (una lectura o una escritura por llamada); no abre SQLite, no escribe en el volumen de datos y no contacta dispositivos. La entrega no agrega migraciones ni modifica la app web.

---

## 2. Cumplimiento de reglas

Reglas del proyecto aplicables (índice: `docs/rules/00-index.md`). Las reglas no se copian: se citan por ID.

| Regla | Cómo la cumple la spec | Criterio |
|---|---|---|
| `ARCH-STACK` | Go + `net/http` + SDK MCP existentes; sin dependencias nuevas en `go.mod`. | `CA-ARCH-STACK` |
| `ARCH-LAYERS` | El MCP es cliente HTTP: las tools validan forma y arman el request; el backend (`handlers → service → storage`) sigue siendo la única capa con reglas de negocio y SQL. La tool `home_device_update` hace merge en el cliente porque el `PUT` del backend reemplaza el registro completo. | `CA-ARCH-LAYERS` |
| `ARCH-MODULES` | No se modifica el módulo `home.device`; el nuevo paquete `internal/mcp/tools/devices/` sigue el patrón de `workrequest`/`homemaint`. | `CA-ARCH-MODULES` |
| `ARCH-MCP-TOOLS-MAP` | Las tools nuevas se registran con `mcp.AddTool(server, &mcp.Tool{Name: "..."})` literal y se declaran en `docs/mcp/tools/impact.json`. | `CA-ARCH-MCP-TOOLS-MAP` |
| `ARCH-IHOST` | Sin cron, sin red saliente hacia dispositivos, sin procesos auxiliares; listas acotadas a 500. | `CA-ARCH-IHOST` |
| `ARCH-GO` | `gofmt`, nombres de código en inglés, errores explícitos. | `CA-ARCH-GO` |
| `DELIV-MCP-IMPACT` | Sección §6 completa con todas las tools marcadas y `./scripts/check-mcp-impact.sh --staged --gate` verde antes del commit. | `CA-DELIV-MCP-IMPACT` |
| `DELIV-MCP-IMPACT-SUBAGENT` | Análisis delegado a un subagente `explore`; sesión y veredicto citados en §6.6. | `CA-DELIV-MCP-IMPACT-SUBAGENT` |
| `DELIV-MCP-CRUD` | `home_devices` se promueve a `kind: crud` en `docs/mcp/tools/crud-coverage.json` con create/read/list/update/delete; §6.7 declara la cobertura y justifica las tablas hijas. | `CA-DELIV-MCP-CRUD` |
| `DELIV-MCP-DOCS` | El mismo commit actualiza `docs/mcp/tools/home-devices.md`, `tools/README.md`, `tools/impact.md`, `README.md` y `architecture.md`. | `CA-DELIV-MCP-DOCS` |
| `DELIV-MCP-DOCS-SUBAGENT` | La documentación de `docs/mcp/` la redacta un subagente y el agente principal la integra (se declara en la spec y en el commit). | `CA-DELIV-MCP-DOCS-SUBAGENT` |
| `TEST-MCP-CONTRACT` | `TestToolContracts` congela las tools nuevas en `contracts.json`; `TestMCPBackendContract` recorre la cadena real con el módulo `home.device` registrado. | `CA-TEST-MCP-CONTRACT` |
| `TEST-LOCAL` | `go build ./...`, `go test ./...`, `go test ./internal/mcp/...` y `go test ./internal/api -run TestMCPBackendContract` antes del commit. | `CA-TEST-LOCAL` |
| `TEST-SERVER` | `./scripts/check-server.sh` verde antes de avisar al usuario (con puerto aislado de la spec, `R-004`). | `CA-TEST-SERVER` |
| `TEST-TESTUSER` | Prueba manual con `./scripts/create-test-user.sh` y datos sintéticos. | `CA-TEST-TESTUSER` |
| `TEST-USER-FLOW` | El Developer pregunta 🤖 antes de las pruebas manuales y antes de cerrar la spec. | `CA-TEST-USER-FLOW` |
| `TEST-KILLALL` | Si hace falta detener el server de la spec, se usa su PID (`R-004`); no se usa `pkill`. | `CA-TEST-KILLALL` |
| `SEC-NO-PII` | Spec, tests y fixtures solo con datos sintéticos; no se commitean DBs, ni MAC/IP/teléfonos reales; el listado no devuelve `notes`, `host` ni `integration_ref`. | `CA-SEC-NO-PII` |
| `SEC-SYNTHETIC` | Ejemplos con `Casa Demo`, `Luz Sala Demo`, `Proveedor Demo`, `demo-serial-001`, `192.0.2.10`, `02:00:00:00:00:01`. | `CA-SEC-SYNTHETIC` |
| `SEC-COMMIT` | `git diff --cached` revisado: sin PII, secretos, DBs ni exports. | `CA-SEC-COMMIT` |
| `SEC-LOGS` | La auditoría del MCP no registra argumentos ni resultados; los identificadores de dispositivo no aparecen en logs. | `CA-SEC-LOGS` |
| `DATA-PRODCOPY` | `N/A` justificado: no hay migraciones ni cambios de datos; la validación usa una DB temporal (`t.TempDir()`). | — |
| `DATA-NO-DROP` / `DATA-PROTECTED-SCHEMA` | `N/A`: no se toca `data/app.db`, ni `debts`/`debt_bills`, ni el esquema. | — |
| `UI-*` / `UX-*` | `N/A` justificado: la spec no agrega ni modifica pantallas, componentes, rutas ni i18n. El registro web de SPEC-166 queda intacto. | — |
| `DELIV-WORKTREE` | Trabajo en `/home/paulomcnally/github/p40la-ihost-spec-183`, rama `feature/SPEC-183`. | `CA-DELIV-WORKTREE` |
| `DELIV-CONFIRM` | Esta tarea solo pushea la rama de la spec; merge, release y deploy requieren confirmación explícita del usuario. | `CA-DELIV-CONFIRM` |
| `DELIV-HOOKS` | Commits `SPEC-183: …` con hooks instalados, sin `--no-verify`. | `CA-DELIV-HOOKS` |
| `DELIV-DOCKER` / `DELIV-DEPLOY` | `N/A`: el deploy y el release los ejecuta DevOps; esta spec no construye imágenes. | — |

---

## 3. Requerimientos

### 3.1 Requerimientos Funcionales (P0 - Obligatorios)

1. **REQ-001 — Descubrir el catálogo de tipos.** `home_device_type_list` lista el catálogo abierto de tipos de dispositivo (`id`, `slug`, `name`, `icon`, `is_system`, `sort_order`) desde `GET /api/device-types`. Acepta `query` opcional (≤ 60 caracteres) que filtra por nombre o `slug` sin distinguir mayúsculas ni acentos en el cliente MCP. Es de solo lectura y no depende de la compuerta de escritura. Devuelve `count`, `total` y `types[]`.
2. **REQ-002 — Listar dispositivos de una vivienda.** `home_device_list` lista los dispositivos de `home_id` con filtros opcionales `status` (`active`/`archived`), `type_id` y `query` (≤ 120), y `limit` (1..500, default 100). Devuelve `home_id`, `count`, `home_total`, `active_count`, `archived_count`, `truncated` y `devices[]` con una **proyección acotada** (sin `notes`, `host` ni `integration_ref`).
3. **REQ-003 — Consultar un dispositivo.** `home_device_get` devuelve el detalle completo de `device_id` en `home_id`: identificación, `type`, `attributes[]`, `capabilities[]`, `protocol`, `host`, `mac`, `integration_ref`, `status` y marcas de tiempo. Es de solo lectura.
4. **REQ-004 — Registrar un dispositivo.** `home_device_create` crea un dispositivo `active` en `home_id` con `name` y `type_id` obligatorios y el resto opcional (`brand`, `model`, `year`, `serial_number`, `location`, `notes`, `protocol`, `host`, `mac`, `integration_ref`, `attributes[]`, `capabilities[]`). El backend calcula la unicidad por vivienda; la tool no envía campos que el usuario no indicó. Devuelve `status=created` y el dispositivo completo, o `status=planned` con la vista previa en `dry_run`.
5. **REQ-005 — Editar con merge parcial.** `home_device_update` edita `name`, `type_id`, `brand`, `model`, `year`, `serial_number`, `location`, `notes`, `protocol`, `host`, `mac`, `integration_ref`, `attributes` y `capabilities`. Los campos omitidos conservan su valor; `year: 0` limpia el año; una cadena vacía limpia el campo de texto; `attributes: []` y `capabilities: []` limpian la lista. No cambia `status` (eso es `home_device_status`). Devuelve `status` (`planned`/`updated`/`unchanged`), `changed_fields` y el dispositivo resultante.
6. **REQ-006 — Eliminar un dispositivo.** `home_device_delete` borra el dispositivo y sus atributos/capabilities en cascada. Por ser destructivo, `dry_run` viene en `true` por defecto y la vista previa devuelve identificación y conteos de hijos. Requiere `P40LA_MCP_ALLOW_WRITES=true` (y `P40LA_MCP_REMOTE_WRITES=true` en transporte HTTP).
7. **REQ-007 — Archivar y restaurar.** `home_device_status` cambia el estado a `archived` o `active`. Archivado conserva todos los datos y lo oculta de la unicidad de activos; restaurar vuelve a validar la unicidad y devuelve `409` si otro dispositivo activo ya usa el nombre, serial o MAC. La tool recomienda archivar antes que eliminar.
8. **REQ-008 — Compuerta de escritura y `dry_run`.** Todas las tools de escritura (`create`, `update`, `delete`, `status` y, si se implementa, `type_create`) respetan `dry_run=true` por defecto y la compuerta del MCP. Si `dry_run=false` y las escrituras están deshabilitadas, devuelven `writes_disabled` con el hint de configuración. Las tools de lectura no dependen de la compuerta.
9. **REQ-009 — Errores estables y accionables.** La tool propaga el código estable del backend (`home_not_found`, `device_not_found`, `invalid_type`, `device_name_taken`, `serial_taken`, `mac_taken`, `invalid_year`, `invalid_mac`, `invalid_host`, `invalid_capability`, `too_many_attributes`, `invalid_status`, `invalid_request`) y agrega un `hint` que indica la tool con la que se resuelve. `toolkit.APIError` suma los casos nuevos; los existentes no cambian.
10. **REQ-010 — Contrato, manifiesto y documentación.** Las tools se registran en `internal/mcp/tools/all/register.go`, se declaran en `impact.json`, se congelan en `contracts.json`, se documentan en `docs/mcp/` y se cubren con tests unitarios del cliente y del toolset, además de `TestMCPBackendContract` con el módulo `home.device` real.

### 3.2 Requerimientos Funcionales (P1 - Importantes)

1. **REQ-011 — Crear un tipo propio.** `home_device_type_create` crea un tipo del catálogo con `name` (1..80) e `icon` opcional (≤ 40, default `other`), para que un agente pueda registrar un dispositivo de un tipo que no esté entre las 16 semillas. Es de escritura: respeta `dry_run` y la compuerta. Un nombre/slug ya existente devuelve `409 type_exists` con hint a `home_device_type_list` (el catálogo no se deduplica automáticamente).
2. **REQ-012 — Flujo de registro en una llamada de lectura y una de escritura.** El camino mínimo para registrar un dispositivo es: resolver la vivienda (`entities_search` con `entity=home` o `homes_get`), resolver el tipo (`home_device_type_list`), crear (`home_device_create`) y verificar (`home_device_get` o `home_device_list`). La documentación de la tool describe este flujo.
3. **REQ-013 — Salida accionable.** Las tools de escritura devuelven `status` (`planned`/`created`/`updated`/`unchanged`/`archived`/`restored`/`deleted`), `dry_run` y `changed_fields` cuando aplica; un `dry_run` nunca hace POST/PUT/DELETE. `home_device_update` sin cambios efectivos devuelve `status=unchanged` sin escribir.

### 3.3 Requerimientos Funcionales (P2 - Deseables, fuera de alcance de esta spec)

1. **REQ-014 — Idempotencia y upsert por clave natural.** `client_request_id` en `home_device_create` con índice único parcial `(home_id, client_request_id)` y/o `on_conflict: reuse|fail` con deduplicación MAC → serial → nombre, devolviendo `outcome` y `matched_on`. Requiere migración y cambios en el módulo `home.device`; queda para una spec propia (§4.3, ADR-006).
2. **REQ-015 — Alta masiva.** `home_device_create_many` para registrar varios dispositivos en una llamada (por ejemplo, los artefactos de una habitación). Requiere decisión de producto sobre el resultado parcial.
3. **REQ-016 — Foto del dispositivo.** Adjuntar una imagen de referencia reutilizando el patrón de evidencia de SPEC-165; hoy es P2 en SPEC-166 y no existe superficie MCP.
4. **REQ-017 — Búsqueda transversal.** Un listado global de dispositivos por nombre entre todas las viviendas, equivalente a `/devices` (P2 de SPEC-166).

### 3.4 Requerimientos No Funcionales

- **Dependencias**: cero nuevas en `go.mod`; se reutilizan `internal/mcp/api`, `toolkit` y el SDK MCP.
- **iHost**: el MCP no abre SQLite ni el volumen de datos; una llamada HTTP por lectura y como máximo una lectura previa más una escritura por edición.
- **Rendimiento**: listar 200 dispositivos de una vivienda en < 100 ms; la lista no hace una consulta por dispositivo (el backend ya devuelve los conteos).
- **Memoria**: el listado se acota a 500 elementos y no carga atributos ni capabilities (solo el detalle los trae).
- **Seguridad**: autenticación por API key existente; todas las rutas filtran por `home_id` en el backend; sin secretos; sin red saliente hacia dispositivos; el MCP no registra argumentos ni resultados.
- **Alcance**: no se modifica la app web, el backend, el esquema ni las migraciones; solo el MCP, sus tests y su documentación.
- **Compatibilidad**: el contrato existente (`contracts.json`) no cambia para las 104 tools previas; solo se agregan entradas nuevas.

---

## 4. Investigación y Decisiones Técnicas

### 4.1 Contexto investigado

**Repo (subagente `explore`, informe integrado)**:

- El módulo `internal/modules/home/device/` (SPEC-166) tiene `module.go`, `model.go`, `storage.go`, `service.go`, `handlers.go` y tests; `Info()` declara `ID: "home.device"`, `Migrations: ["0069_home_devices"]`. Ya está registrado en `internal/modules/all/register.go` y sus rutas se montan por `RegisterRoutes` desde `internal/api/routes.go`.
- El contrato HTTP exacto está en `handlers.go` (8 rutas) y la validación en `service.go`: nombre obligatorio ≤ 120 con `name_normalized`; marca/modelo/ubicación ≤ 80; notas ≤ 1000; serial/host/MAC/`integration_ref` ≤ 120; año `1900..añoActual+1`; MAC `^([0-9A-Fa-f]{2}:){5}[0-9A-Fa-f]{2}$`; host IPv4 o hostname sin resolver DNS; protocolo en `manual|ewelink-ihost|sony-bravia|sonoff-diy|matter|other`; hasta 30 atributos (`label` ≤ 60, `value` ≤ 200, `unit` ≤ 20); capabilities de un vocabulario fijo de 22 valores con `source` `template|manual`; unicidad de nombre/serial/MAC por vivienda entre dispositivos `active` con `409` `device_name_taken`/`serial_taken`/`mac_taken`; `PUT` reemplaza el registro completo; `POST .../status` alterna `active`/`archived`.
- El patrón canónico de toolset MCP es `internal/mcp/tools/workrequest/` y `internal/mcp/tools/homemaint/`: paquete propio, `Toolset` con `client`, `cfg` y `now`, `Register(server, client, cfg)`, `writeMode(requested *bool)` que resuelve `dry_run` y la compuerta, `toolkit.JSONResult`/`ToolError`/`APIError`, y un archivo por tool.
- `api.FullAPI` (`internal/mcp/api/autos.go`) es la unión de contratos; cada dominio declara su interfaz en `internal/mcp/api/<dominio>.go` y el `Client` implementa los métodos con `doJSON`/`send` (`Authorization: Bearer`, `X-P40LA-Source: mcp`, respuesta máxima 1 MiB) y `decodeAPIError` → `*api.APIError{Status, Code, Message}`.
- `internal/mcp/tools/all/register.go` es el único punto de entrada del catálogo; `internal/mcp/tools/all/contract_test.go` usa un stub `contractAPI` que implementa **todo** `api.FullAPI`, por lo que agregar métodos a una interfaz obliga a completar el stub y a regenerar `contracts.json` con `-update-contracts`.
- `internal/api/mcp_backend_contract_test.go` arma el registry real con algunos módulos; hoy **no** registra `device.New(database)`. Cubrir la cadena real exige registrarlo y ejecutar cada tool nueva contra el router.
- `docs/mcp/tools/impact.json` declara 104 tools y `shared.affects_all` incluye `internal/mcp/api/`, `internal/mcp/tools/all/` y `internal/mcp/tools/toolkit/toolkit.go`; `docs/mcp/tools/crud-coverage.json` tiene `home_devices`, `home_device_types`, `home_device_attributes` y `home_device_capabilities` como `kind: support` sin operaciones (SPEC-166).
- Conteos escritos a mano a actualizar: `docs/mcp/README.md` («104 tools: 45 de lectura y 59 de escritura»), `docs/mcp/tools/README.md` (mismo conteo, tabla y notas por toolset) y `docs/mcp/tools/impact.md` (conteo y detalle de tools por spec).
- No existe ninguna tool `home_device_*` ni `device_*`; el prefijo está libre. `entities_search` soporta `entity=home|service|bank|institution|residential` (no dispositivos) y `homes_get` resuelve una vivienda por ID. No hay tool que liste los tipos de dispositivo.

**Investigación externa (subagente `general`, verificado)**:

- La guía de tools del SDK/especificación MCP recomienda nombres estables, descripciones que digan cuándo usar la tool, esquemas con `required` explícito y `annotations` honestas: `readOnlyHint` para lectura, `destructiveHint` cuando la acción puede destruir datos, `idempotentHint` cuando repetir no cambia el resultado y `openWorldHint=false` para sistemas cerrados.
- Los servidores MCP maduros devuelven errores estructurados con un código estable y un mensaje accionable (`isError=true`) en lugar de lanzar excepciones opacas; el agente decide el siguiente paso leyendo el código.
- La idempotencia **no** está resuelta de forma uniforme en la industria: GitHub MCP y Linear no deduplican, mientras Kubernetes, Home Assistant y Zendesk usan una clave estable (nombre elegido, `identifiers`/MAC, email) y devuelven el registro existente. Stripe usa `Idempotency-Key` con replay del primer resultado. El patrón convergente es «misma clave → mismo resultado», no un conflicto; pero exige una clave estable y un escape hatch para duplicados legítimos (dos lámparas idénticas sin MAC ni serial).
- Las acciones destructivas se exponen con vista previa y confirmación en dos pasos; la evidencia muestra que un `dry_run` mal implementado puede ignorarse, por lo que debe ser una compuerta del servidor con un test de «cero filas escritas», no una promesa al modelo. Es el patrón que el catálogo del proyecto ya usa en facturas, deudas, reparaciones, reportes y pensión.
- Modelos de domótica (Home Assistant `area_id`, SmartThings `locationId`/`roomId`, eWeLink `familyid`) asocian el dispositivo al contenedor con una **referencia plana**, no con un objeto anidado, y deduplican por identificadores físicos (serial, MAC) o por nombre único dentro del contenedor. Home Assistant hace `get_or_create` por `identifiers` y luego por `connections` (MAC), y no exige que `serial_number` sea único. Esto coincide con el modelo de SPEC-166: `home_id` como referencia plana y unicidad por vivienda entre activos.

### 4.2 Opciones evaluadas

| Opción | Pros | Contras | Decisión |
|---|---|---|---|
| Una tool genérica `home_device_manage(action=…)` | Menos tools | Pierde esquemas tipados, validación por acción y anotaciones honestas; no sigue la convención del catálogo | ❌ Rechazada |
| Tools por verbo (`list`/`get`/`create`/`update`/`delete`/`status`) | Contratos claros, descubribles, validación por tool, patrón del repo | Seis tools nuevas | ✅ Seleccionada |
| Solo `home_device_create` | Mínimo esfuerzo | El agente no puede verificar, corregir ni descubrir el tipo; no cumple `DELIV-MCP-CRUD` | ❌ Rechazada |
| Resolver el tipo por `slug`/nombre además de `type_id` | Una llamada menos | Ambigüedad de nombres, lógica de resolución duplicada y más tests | ❌ Rechazada (se resuelve con `home_device_type_list`) |
| `type_id` obligatorio + tool de catálogo | Determinista, sin ambigüedad, catálogo pequeño | Una lectura extra | ✅ Seleccionada |
| Editar reemplazando todo el registro (semántica del `PUT`) | Una sola llamada, sin lectura previa | Un agente que omite campos borra datos sin querer | ❌ Rechazada |
| Editar con merge parcial (GET + merge + PUT) | Seguro para agentes, `changed_fields` auditable, patrón de `workrequest`/`homemaint` | Una lectura extra por edición | ✅ Seleccionada |
| Borrado físico directo | Menos código | Irreversible y en cascada; un agente puede equivocarse | ❌ Rechazada sin `dry_run` |
| `dry_run` + archivar como alternativa | Reversible, patrón del catálogo | Una tool más | ✅ Seleccionada |

### 4.3 Decisiones arquitectónicas (ADRs)

**ADR-001 — Las tools envuelven el módulo HTTP existente; no hay backend nuevo.**
- **Contexto**: el CRUD web ya existe y está liberado; el pedido es exponerlo a un agente.
- **Decisión**: `internal/mcp/api/home_device.go` + `internal/mcp/tools/devices/` consumen las rutas existentes de `home.device`. No se agregan endpoints, migraciones ni columnas.
- **Consecuencias**: el release publica solo la imagen del MCP; la app web no cambia y no hay riesgo de datos. Cualquier regla nueva de negocio se implementa antes en el módulo y luego se expone.

**ADR-002 — Una tool por verbo, con anotaciones honestas.**
- **Contexto**: el catálogo usa verbo al final y esquemas congelados.
- **Decisión**: `home_device_type_list` (lectura), `home_device_list` (lectura), `home_device_get` (lectura), `home_device_create` (escritura), `home_device_update` (escritura), `home_device_delete` (escritura destructiva), `home_device_status` (escritura destructiva por cambio de estado) y `home_device_type_create` (P1, escritura).
- **Consecuencias**: contratos claros y validación por tool; el agente descubre capacidades por nombre y por `annotations`.

**ADR-003 — `type_id` obligatorio; el catálogo se consulta con otra tool.**
- **Contexto**: el tipo es una FK a un catálogo abierto (semillas + tipos propios). Resolver por nombre exige normalizar y desambiguar.
- **Decisión**: `home_device_create`/`update` reciben `type_id` entero y la tool `home_device_type_list` entrega `id`, `slug` y `name`. La descripción de la tool indica el flujo.
- **Consecuencias**: determinismo y menos código; el agente hace una lectura extra que es barata (catálogo pequeño). Si el tipo no existe, `invalid_type` con hint a `home_device_type_list`.

**ADR-004 — La edición es merge parcial con reglas de limpieza explícitas.**
- **Contexto**: el `PUT` del backend reemplaza el registro; un agente que envía solo `notes` borraría marca, modelo y atributos.
- **Decisión**: `home_device_update` hace GET, aplica solo los campos enviados y envía el cuerpo completo. Reglas: campo omitido conserva; `year: 0` limpia; cadena vacía limpia; `attributes: []`/`capabilities: []` limpian la lista; una lista no vacía reemplaza la completa. Devuelve `changed_fields` y `status=unchanged` si no hay diferencias.
- **Consecuencias**: edición segura para agentes; el costo es una lectura previa. La comparación usa una proyección estable de los campos enviados al `PUT`.

**ADR-005 — Eliminar es destructivo y secundario; archivar es el camino recomendado.**
- **Contexto**: el `DELETE` es físico y en cascada sobre atributos y capabilities; el inventario puede ser difícil de reconstruir.
- **Decisión**: `home_device_delete` exige `dry_run=false` explícito y la compuerta; su descripción recomienda `home_device_status` con `archived`. `home_device_status` es reversible y también exige `dry_run=false`.
- **Consecuencias**: el agente no borra por accidente; archivar conserva datos y libera la unicidad entre activos.

**ADR-006 — Sin upsert en esta iteración; el conflicto se propaga con código y hint.**
- **Contexto**: el backend ya impone unicidad de nombre/serial/MAC entre dispositivos activos de una vivienda. La evidencia externa muestra que Kubernetes, Home Assistant y Zendesk devuelven el registro existente ante la misma clave, y que un `409` cuesta un round trip; pero también que la deduplicación exige una clave estable y un escape hatch para duplicados legítimos.
- **Alternativas evaluadas**: (a) `client_request_id` con índice único: requiere migración y cambios en el módulo; (b) «create-or-existing» por MAC → serial → nombre: la búsqueda del backend (`q`) cubre nombre, marca, modelo y serial, **no MAC**, así que localizar un conflicto de MAC exigiría listar hasta 500 dispositivos y comparar en el cliente, y fusionar por nombre puede ocultar dos dispositivos distintos con el mismo nombre; (c) propagar el `409` estable con hint.
- **Decisión**: (c). `home_device_create` propaga `device_name_taken`/`serial_taken`/`mac_taken` con un hint que indica `home_device_list` (nombre o serial) y `home_device_update` para corregir; el código ya identifica el campo en conflicto. `home_device_create` declara `idempotentHint=false` porque repetir puede devolver conflicto. No se agrega `client_request_id` ni `on_conflict`.
- **Consecuencias**: reintentar un alta que ya se aplicó devuelve un conflicto localizable, no un duplicado, y nunca se fusionan silenciosamente dos dispositivos distintos. La idempotencia explícita y el upsert por clave natural quedan como evolución (REQ-014), y si se implementan deben apoyarse en el índice único con `ON CONFLICT` dentro de una transacción, no en check-then-act, y ofrecer `on_conflict: reuse|fail`.

**ADR-007 — Inventario, no control: sin red, sin secretos.**
- **Contexto**: SPEC-166 separó registro (etapa 1) de control (etapa 2). Las tools MCP deben respetar esa frontera.
- **Decisión**: las tools nunca contactan el dispositivo, no resuelven DNS, no prueban conexión y no aceptan tokens/PSK/contraseñas. `protocol`, `host`, `mac`, `serial_number` e `integration_ref` son metadata no secreta. La descripción de `create` lo dice explícitamente.
- **Consecuencias**: cero riesgo de SSRF o credenciales en claro; si el usuario pide control, corresponde otra spec con revisión de seguridad.

**ADR-008 — `home_devices` se promueve a CRUD; las tablas hijas quedan como soporte.**
- **Contexto**: `DELIV-MCP-CRUD` exige tools create/read/list/update/delete para toda entidad CRUD tocada. El backend expone el CRUD completo de `home_devices` y solo `GET|POST` de tipos.
- **Decisión**: `home_devices` pasa a `kind: crud` con `create=home_device_create`, `read=home_device_get`, `list=home_device_list`, `update=home_device_update`, `delete=home_device_delete`. `home_device_types` queda `kind: support` con la tool de lectura (y la de alta en P1) porque el dominio no tiene endpoints de edición ni borrado de tipos. `home_device_attributes` y `home_device_capabilities` quedan `support`: se administran embebidas en el alta/edición del dispositivo, no como entidades independientes.
- **Consecuencias**: el guardrail `mcp-crud` valida la cobertura real; no se inventan tools de edición/borrado de tipos que el backend no soporta. Si se agregan esos endpoints, la entidad se promueve en esa spec.

---

## 5. Diseño Técnico

### 5.1 Diagrama

```
[Agente MCP]
     │
     ▼
tools: home_device_type_list / home_device_list / home_device_get
       home_device_create / home_device_update / home_device_delete / home_device_status
       (P1) home_device_type_create
     │
     ▼
api.Client (internal/mcp/api/home_device.go)
     │  HTTP + Authorization: Bearer + X-P40LA-Source: mcp
     ▼
módulo home.device (SPEC-166, sin cambios)
     │
     ▼
home_devices / home_device_attributes / home_device_capabilities / home_device_types
```

### 5.2 Componentes

#### 5.2.1 Cliente API — `internal/mcp/api/home_device.go` (nuevo)
- **Responsabilidad**: DTOs y métodos HTTP del dominio `home.device`.
- **Interfaz**:
  ```go
  type HomeDeviceAPI interface {
      ListHomeDeviceTypes(ctx context.Context) ([]HomeDeviceType, error)
      CreateHomeDeviceType(ctx context.Context, req HomeDeviceTypeRequest) (*HomeDeviceType, error)
      ListHomeDevices(ctx context.Context, homeID int64, filter HomeDeviceFilter) (*HomeDeviceList, error)
      GetHomeDevice(ctx context.Context, homeID, deviceID int64) (*HomeDevice, error)
      CreateHomeDevice(ctx context.Context, homeID int64, req HomeDeviceRequest) (*HomeDevice, error)
      UpdateHomeDevice(ctx context.Context, homeID, deviceID int64, req HomeDeviceRequest) (*HomeDevice, error)
      DeleteHomeDevice(ctx context.Context, homeID, deviceID int64) error
      SetHomeDeviceStatus(ctx context.Context, homeID, deviceID int64, status string) (*HomeDevice, error)
  }
  ```
- **DTOs**: `HomeDeviceType{ID, Slug, Name, Icon, IsSystem, SortOrder}`, `HomeDevice{ID, HomeID, TypeID, Type *HomeDeviceType, Name, Brand, Model, Year *int, SerialNumber, Location, Notes, Protocol, Host, MAC, IntegrationRef, Status, AttributeCount, CapabilityCount, Attributes []HomeDeviceAttribute, Capabilities []HomeDeviceCapability, CreatedAt, UpdatedAt}`, `HomeDeviceFilter{Status, TypeID, Query, Limit}`, `HomeDeviceList{Items, Total, ActiveCount, ArchivedCount}`, `HomeDeviceRequest` con `Attributes []HomeDeviceAttributeRequest` y `Capabilities []HomeDeviceCapabilityRequest`, `HomeDeviceTypeRequest{Name, Icon}`.
- **Endpoints consumidos**: `GET /api/device-types` (respuesta `{"items": [...]}` — el cliente desenvuelve), `POST /api/device-types`, `GET /api/homes/{id}/devices`, `POST /api/homes/{id}/devices`, `GET|PUT|DELETE /api/homes/{id}/devices/{device_id}`, `POST /api/homes/{id}/devices/{device_id}/status`.
- **Dependencias**: `net/http`, `context`, `toolkit.WithQuery`; sin SDK nuevo.
- **Ubicación**: `internal/mcp/api/home_device.go` + `internal/mcp/api/home_device_test.go`.
- **Integración**: `HomeDeviceAPI` se suma a `api.FullAPI` en `internal/mcp/api/autos.go`; el `*Client` existente lo implementa.

#### 5.2.2 Toolset — `internal/mcp/tools/devices/` (nuevo)
- **Archivos**: `devices.go` (Toolset, `Register`, `writeMode`, vocabularios y límites), `type_list.go`, `type_create.go` (P1), `list.go`, `get.go`, `create.go`, `update.go`, `delete.go`, `status.go` y `devices_test.go`.
- **Responsabilidad**: validar forma y enums, resolver `dry_run`, hacer el merge de `update`, proyectar el listado y mapear errores a hints.
- **Registro**: `all.Register` agrega `devices.Register(server, client, cfg)`; sin tocar `cmd/mcp-server/main.go`.

#### 5.2.3 Toolset — constantes compartidas
- `maxListLimit = 500`, `defaultListLimit = 100`, `maxQueryLen = 120`, `maxTypeQueryLen = 60`, `maxNameLen = 120`, `maxBrandLen = 80`, `maxModelLen = 80`, `maxLocationLen = 80`, `maxNotesLen = 1000`, `maxBindingLen = 120`, `maxAttributes = 30`, `maxAttributeLabel = 60`, `maxAttributeValue = 200`, `maxAttributeUnit = 20`, `minYear = 1900`, `maxTypeNameLen = 80`, `maxIconLen = 40`.
- Vocabularios: `validProtocols` (6), `validCapabilities` (22) y `validSources` (`template`, `manual`).

### 5.3 Modelo de datos

**Sin migraciones.** La spec no crea ni altera tablas; consume las cuatro tablas de SPEC-166 (`home_device_types`, `home_devices`, `home_device_attributes`, `home_device_capabilities`).

### 5.4 APIs / Contratos de las tools MCP

Todas las tools devuelven texto JSON y `structuredContent` con el mismo objeto (patrón `toolkit.JSONResult`). Las tools de escritura respetan `dry_run` (default `true`) y `P40LA_MCP_ALLOW_WRITES`.

#### `home_device_type_list` (lectura)
**Annotations**: `readOnlyHint=true`, `openWorldHint=false`.
**Input**:
```json
{"query": "caf"}
```
`query` opcional, ≤ 60; filtra por `name` o `slug` normalizados (minúsculas, sin acentos) en el MCP.
**Output**:
```json
{
  "count": 17,
  "total": 17,
  "types": [
    {"id": 1, "slug": "light", "name": "Luz", "icon": "bolt", "is_system": true, "sort_order": 10}
  ]
}
```

#### `home_device_list` (lectura)
**Annotations**: `readOnlyHint=true`, `openWorldHint=false`.
**Input**:
```json
{"home_id": 3, "status": "active", "type_id": 1, "query": "sala", "limit": 100}
```
`home_id` obligatorio; `status` opcional (`active`/`archived`); `type_id` opcional (> 0); `query` opcional (≤ 120); `limit` opcional (1..500, default 100).
**Output**:
```json
{
  "home_id": 3,
  "count": 1,
  "home_total": 2,
  "active_count": 1,
  "archived_count": 1,
  "truncated": false,
  "devices": [
    {
      "id": 10, "name": "Luz Sala Demo", "type_id": 1,
      "type": {"id": 1, "slug": "light", "name": "Luz", "icon": "bolt", "is_system": true, "sort_order": 10},
      "brand": "Proveedor Demo", "model": "Modelo Demo", "year": 2024,
      "serial_number": "demo-serial-001", "location": "Sala",
      "protocol": "ewelink-ihost", "mac": "02:00:00:00:00:01",
      "status": "active", "attribute_count": 2, "capability_count": 3,
      "created_at": "2026-12-03T00:00:00Z", "updated_at": "2026-12-03T00:00:00Z"
    }
  ]
}
```
**Proyección obligatoria** (allowlist, `SEC-NO-PII`): `id`, `name`, `type_id`, `type`, `brand`, `model`, `year`, `serial_number`, `location`, `protocol`, `mac`, `status`, `attribute_count`, `capability_count`, `created_at`, `updated_at`. **No** devuelve `notes`, `host` ni `integration_ref`. `truncated` es `true` cuando `len(devices) == limit` (puede haber más resultados que los devueltos).
**Errores**: `400 invalid_request` (`limit`/`query`/`type_id` inválidos), `400 invalid_status`, `400 invalid_type`, `404 home_not_found`.

#### `home_device_get` (lectura)
**Annotations**: `readOnlyHint=true`, `openWorldHint=false`.
**Input**: `{"home_id": 3, "device_id": 10}`
**Output**:
```json
{
  "device": {
    "id": 10, "home_id": 3, "type_id": 1,
    "type": {"id": 1, "slug": "light", "name": "Luz", "icon": "bolt", "is_system": true, "sort_order": 10},
    "name": "Luz Sala Demo", "brand": "Proveedor Demo", "model": "Modelo Demo",
    "year": 2024, "serial_number": "demo-serial-001", "location": "Sala", "notes": "",
    "protocol": "ewelink-ihost", "host": "192.0.2.10", "mac": "02:00:00:00:00:01",
    "integration_ref": "demo-hub-001", "status": "active",
    "attribute_count": 1, "capability_count": 2,
    "attributes": [{"id": 5, "device_id": 10, "label": "Voltaje", "value": "110", "unit": "V"}],
    "capabilities": [{"capability": "power.onoff", "source": "template"}],
    "created_at": "2026-12-03T00:00:00Z", "updated_at": "2026-12-03T00:00:00Z"
  }
}
```
**Errores**: `404 home_not_found`, `404 device_not_found` (también si el dispositivo pertenece a otra vivienda).

#### `home_device_create` (escritura)
**Annotations**: `readOnlyHint=false`, `destructiveHint=false`, `idempotentHint=false`, `openWorldHint=false`.
**Input**:
```json
{
  "home_id": 3,
  "name": "Luz Sala Demo",
  "type_id": 1,
  "brand": "Proveedor Demo",
  "model": "Modelo Demo",
  "year": 2024,
  "serial_number": "demo-serial-001",
  "location": "Sala",
  "notes": "",
  "protocol": "ewelink-ihost",
  "host": "192.0.2.10",
  "mac": "02:00:00:00:00:01",
  "integration_ref": "demo-hub-001",
  "attributes": [{"label": "Voltaje", "value": "110", "unit": "V"}],
  "capabilities": [{"capability": "power.onoff", "source": "template"}],
  "dry_run": true
}
```
Obligatorios: `home_id`, `name`, `type_id`. `protocol` default `manual`; `source` de cada capability default `template`.
**Output `dry_run=true`**:
```json
{"status": "planned", "dry_run": true, "planned": {"name": "Luz Sala Demo", "type_id": 1, "protocol": "manual", "attribute_count": 1, "capability_count": 1}}
```
**Output `dry_run=false`**: `{"status": "created", "dry_run": false, "device": {…detalle completo…}}`
**Errores**: `400 invalid_request` (`home_id`/`name`/límites), `400 invalid_type`, `400 invalid_year`, `400 invalid_mac`, `400 invalid_host`, `400 invalid_capability`, `400 too_many_attributes`; `404 home_not_found`; `409 device_name_taken`, `409 serial_taken`, `409 mac_taken`; `writes_disabled` según la compuerta del MCP.

#### `home_device_update` (escritura)
**Annotations**: `readOnlyHint=false`, `destructiveHint=true`, `idempotentHint=true`, `openWorldHint=false`.
**Input** (todos opcionales salvo los IDs; al menos uno):
```json
{"home_id": 3, "device_id": 10, "location": "Comedor", "year": 0, "attributes": [], "dry_run": true}
```
**Semántica**: GET previo → merge → validar → si no hay cambios `status=unchanged` → `dry_run` devuelve `current`/`proposed`/`changed_fields` → `dry_run=false` hace `PUT` con el cuerpo completo.
**Output**: `{"status": "planned|updated|unchanged", "dry_run": true|false, "changed_fields": ["location", "year", "attributes"], "device": {…} }` (en `planned` se devuelven `current` y `proposed` en lugar de `device`).
**Errores**: los de `create` más `404 device_not_found`; `409` si el nuevo nombre/serial/MAC choca con otro activo.

#### `home_device_delete` (escritura destructiva)
**Annotations**: `readOnlyHint=false`, `destructiveHint=true`, `idempotentHint=true`, `openWorldHint=false`.
**Input**: `{"home_id": 3, "device_id": 10, "dry_run": true}`
**Output `dry_run=true`**: `{"status": "planned", "dry_run": true, "device": {"id": 10, "name": "Luz Sala Demo", "status": "active", "attribute_count": 1, "capability_count": 2}}`
**Output `dry_run=false`**: `{"status": "deleted", "dry_run": false, "device_id": 10}`
**Errores**: `404 home_not_found`, `404 device_not_found`, `writes_disabled`.

#### `home_device_status` (escritura)
**Annotations**: `readOnlyHint=false`, `destructiveHint=true`, `idempotentHint=true`, `openWorldHint=false`.
**Input**: `{"home_id": 3, "device_id": 10, "status": "archived", "dry_run": true}`
`status` ∈ `active|archived`.
**Output**: `{"status": "planned|archived|restored|unchanged", "dry_run": true|false, "device": {…}}` (`archived` = pasó a archivado; `restored` = pasó a activo; `unchanged` = ya estaba en ese estado).
**Errores**: `400 invalid_status`, `404 home_not_found`, `404 device_not_found`, `409 device_name_taken`/`serial_taken`/`mac_taken` al restaurar, `writes_disabled`.

#### `home_device_type_create` (P1, escritura)
**Annotations**: `readOnlyHint=false`, `destructiveHint=false`, `idempotentHint=false`, `openWorldHint=false`.
**Input**: `{"name": "Purificador de aire", "icon": "other", "dry_run": true}`
**Output**: `{"status": "planned|created", "dry_run": true|false, "type": {"id": 17, "slug": "purificador-de-aire", "name": "Purificador de aire", "icon": "other", "is_system": false, "sort_order": 0}}`
**Errores**: `400 invalid_request` (nombre vacío o > 80, ícono > 40), `409 type_exists`, `writes_disabled`.

### 5.5 Validaciones en la tool

La tool valida **antes** de llamar para dar errores rápidos y accionables; el backend sigue siendo la fuente de verdad y repite todas las validaciones.

- `home_id` > 0 y `device_id` > 0; si no, `invalid_request`.
- `name`: trim, 1..120; `brand`/`model`/`location` ≤ 80; `notes` ≤ 1000; `serial_number`/`host`/`mac`/`integration_ref` ≤ 120.
- `year`: omitido conserva (update) o `NULL` (create); `0` limpia (update) — la tool traduce `0` a `year: null` en el cuerpo del `PUT`, porque el backend rechaza `0` con `invalid_year`; valor válido `1900..añoActual+1`; fuera de rango `invalid_year`. El año actual se toma del reloj del toolset (`SetClock` en tests), no de una constante.
- `mac`: si no está vacío, `^([0-9A-Fa-f]{2}:){5}[0-9A-Fa-f]{2}$`; se normaliza a mayúsculas (lo hace el backend).
- `host`: si no está vacío, IPv4 o hostname válido; **sin resolver DNS**.
- `protocol`: uno de `manual|ewelink-ihost|sony-bravia|sonoff-diy|matter|other`; vacío → `manual`.
- `attributes`: máximo 30; cada fila con `label` no vacío ≤ 60, `value` ≤ 200, `unit` ≤ 20; las filas totalmente vacías se descartan.
- `capabilities`: máximo 22, sin duplicados, del vocabulario fijo; `source` ∈ `template|manual` (default `template`); `observed` no se acepta.
- `limit` 1..500 (default 100); `query` ≤ 120 (≤ 60 en tipos); `status` ∈ `active|archived`; `type_id` > 0 cuando se envía.
- `home_device_update` sin ningún campo editable devuelve `invalid_request` («Enviá al menos un campo para editar»).
- Editar un dispositivo `archived` no revalida la unicidad (comportamiento del backend de SPEC-166): la tool lo permite y no lo bloquea; restaurar con `home_device_status` sí revalida y puede devolver `409`.
- Nota de contrato: `GET /api/device-types` responde `{"items":[...]}` (el cliente lo desenvuelve); el listado de dispositivos responde el objeto `List` directo; `DELETE` responde `204` sin cuerpo; `POST` de dispositivo y tipo responden `201`.

### 5.6 Proyecciones y privacidad

- `home_device_list` usa una allowlist de campos; `notes`, `host` e `integration_ref` solo se devuelven en `home_device_get` y en la respuesta de escritura del dispositivo afectado.
- La auditoría del MCP no registra argumentos ni resultados (`internal/mcp/audit`), por lo que `mac`, `host` y `serial_number` no llegan a `audit.jsonl`.
- Ningún mensaje de error incluye el valor completo de `mac`/`serial_number`: se informa el campo en conflicto (`serial_taken`), no el valor.
- `integration_ref`, `notes` y `attributes[].value` son texto libre: la tool **no** los trata como almacén de credenciales y la documentación advierte que no se peguen tokens, PSK ni contraseñas (`ADR-007`).
- El `dry_run` de `delete` informa cuántas filas hijas se borran (`attribute_count`, `capability_count`) para que la confirmación sea informada.

### 5.7 Archivos previstos

| Archivo | Acción |
|---|---|
| `internal/mcp/api/home_device.go` | Crear (DTOs + cliente) |
| `internal/mcp/api/home_device_test.go` | Crear |
| `internal/mcp/api/autos.go` | Editar (`HomeDeviceAPI` en `FullAPI`) |
| `internal/mcp/tools/devices/{devices,type_list,type_create,list,get,create,update,delete,status}.go` | Crear |
| `internal/mcp/tools/devices/devices_test.go` | Crear |
| `internal/mcp/tools/all/register.go` | Editar (registrar el toolset) |
| `internal/mcp/tools/all/contract_test.go` | Editar (stub `contractAPI` con los métodos de `FullAPI`) |
| `internal/mcp/tools/toolkit/toolkit.go` | Editar (hints de los códigos nuevos) |
| `internal/api/mcp_backend_contract_test.go` | Editar (registrar `device.New(database)` y cubrir las tools nuevas) |
| `docs/mcp/tools/home-devices.md` | Crear |
| `docs/mcp/tools/impact.json` | Editar (entradas nuevas) |
| `docs/mcp/tools/contracts.json` | Regenerar con `-update-contracts` |
| `docs/mcp/tools/crud-coverage.json` | Editar (`home_devices` → `crud`) |
| `docs/mcp/tools/README.md`, `docs/mcp/tools/impact.md`, `docs/mcp/README.md`, `docs/mcp/architecture.md` | Editar (catálogo, conteos `104 → 111` o `112` con P1, tabla de toolsets, bloque de anotaciones) |
| `docs/mcp/security.md` | Editar (identificadores de dispositivo, sin secretos, sin red; listas de tools de lectura/escritura y tabla de errores seguros) |
| `docs/mcp/configuration.md` | Editar (lista de tools de escritura sujetas a `P40LA_MCP_ALLOW_WRITES`) |

### 5.8 Dependencias

- **Internas**: `internal/mcp/api` (cliente y `APIError`), `internal/mcp/tools/toolkit`, `internal/mcp/config` (`WritesEnabled`, `IsHTTP`), `internal/mcp/registry`, módulo `home.device` (sin cambios) y `entities_search`/`homes_get` para resolver la vivienda.
- **Externas**: ninguna nueva; `net/http`, `context`, `sort`, `strings`, `unicode/utf8` y `time` de la stdlib.

### 5.9 Supuestos (a validar por el usuario)

- **Un solo administrador.** No hay ownership por usuario; cualquier agente autenticado ve todas las viviendas. Se mantiene el comportamiento actual.
- **El agente resuelve la vivienda y el tipo con tools de lectura.** No se agrega resolución por nombre en `home_device_create`.
- **El inventario no controla.** Cualquier expectativa de encender/apagar un dispositivo pertenece a la etapa 2 de SPEC-166 y a otra spec.
- **Sin idempotencia explícita.** Un reintento de alta con los mismos datos devuelve `409` y el agente localiza el registro con `home_device_list`.

---

## 6. Impacto en tools MCP

> Obligatorio (`DELIV-MCP-IMPACT`). Análisis con `./scripts/check-mcp-impact.sh --files ...` y validación de un subagente (`DELIV-MCP-IMPACT-SUBAGENT`).

### 6.1 Veredicto

**Tools nuevas, sin cambios de contrato en las existentes.** La feature agrega **8 tools** (`home_device_type_list`, `home_device_list`, `home_device_get`, `home_device_create`, `home_device_update`, `home_device_delete`, `home_device_status` y, en P1, `home_device_type_create`) que consumen endpoints ya existentes de `home.device`. No se modifica ningún endpoint, tag JSON, ruta, middleware ni modelo del backend; no hay migraciones.

Cambios compartidos que **no** alteran contratos existentes:
- `internal/mcp/api/home_device.go` (nuevo) y `HomeDeviceAPI` en `FullAPI`: agregan métodos a una interfaz; las tools existentes no cambian.
- `internal/mcp/tools/toolkit/toolkit.go`: `APIError` suma hints para códigos nuevos; los hints no forman parte de `tools/list` ni de `contracts.json`.
- `internal/mcp/tools/all/register.go`: registra el toolset nuevo.

### 6.2 Tools nuevas y ruta de dependencia

| Tool | Endpoints | Dependencias principales | Contrato |
|---|---|---|---|
| `home_device_type_list` | `GET /api/device-types` | `internal/mcp/tools/devices/type_list.go` → `internal/mcp/api/home_device.go` → `internal/modules/home/device/{handlers,service,storage}.go` → `home_device_types` | Nuevo en `contracts.json` |
| `home_device_type_create` (P1) | `POST /api/device-types` | `type_create.go` → cliente → módulo → `home_device_types` | Nuevo |
| `home_device_list` | `GET /api/homes/{id}/devices` | `list.go` → cliente → módulo → `home_devices` (+ tipos) | Nuevo |
| `home_device_get` | `GET /api/homes/{id}/devices/{device_id}` | `get.go` → cliente → módulo → `home_devices`, `home_device_attributes`, `home_device_capabilities` | Nuevo |
| `home_device_create` | `POST /api/homes/{id}/devices` | `create.go` → cliente → módulo → `home_devices` (+ hijas) | Nuevo |
| `home_device_update` | `GET`/`PUT /api/homes/{id}/devices/{device_id}` | `update.go` → cliente → módulo → `home_devices` (+ hijas) | Nuevo |
| `home_device_delete` | `DELETE /api/homes/{id}/devices/{device_id}` | `delete.go` → cliente → módulo → `home_devices` (+ cascada) | Nuevo |
| `home_device_status` | `POST /api/homes/{id}/devices/{device_id}/status` | `status.go` → cliente → módulo → `home_devices` | Nuevo |

Contrato congelado: las 8 entradas nuevas se agregan a `docs/mcp/tools/contracts.json` con `-update-contracts`; el diff debe contener **solo adiciones** (ninguna tool existente cambia de descripción, schema o anotación).

### 6.3 Tools existentes afectadas

Ninguna con cambio funcional ni de contrato. `entities_search` y `homes_get` siguen siendo la vía para resolver `home_id`; no se modifican.

### 6.4 Nota de guardrail: `shared.affects_all`

`docs/mcp/tools/impact.json` declara en `shared.affects_all` las rutas `internal/mcp/api/`, `internal/mcp/tools/all/` y `internal/mcp/tools/toolkit/toolkit.go`. Como esta spec toca las tres, `./scripts/check-mcp-impact.sh --staged --gate` marca técnicamente **las 104 tools existentes más las 8 nuevas**. El impacto real es: (a) las 8 tools nuevas son contrato nuevo; (b) los hints de `toolkit.APIError` no cambian `tools/list`; (c) `FullAPI` suma una interfaz sin alterar las existentes. Para que el gate pase, se declaran todas las tools marcadas:

```
alerts_list, auto_fuel_logs_create, auto_fuel_logs_delete, auto_fuel_logs_list, auto_fuel_logs_update, auto_inspections_delete,
auto_inspections_ignore, auto_inspections_list, auto_inspections_update, auto_rentals_create, auto_rentals_delete, auto_rentals_list,
auto_rentals_update, automation_accounts_list, automation_runs_list, autos_create, autos_finance_summary, autos_inspection_alerts,
autos_inspection_register, autos_insurance_register, autos_list, autos_maintenance_register, autos_update, bank_accounts_create,
bank_accounts_search, bank_accounts_update, banks_create, bills_by_month, bills_generate, bills_list,
bills_pay, bills_projection, bills_summary, budget_accounts_list, budget_categories_list, budget_month_view,
budget_transactions_create, budget_transactions_delete, budget_transactions_get, budget_transactions_list, budget_transactions_update, credit_card_statements_get,
credit_card_statements_list, credit_cards_create, credit_cards_search, credit_cards_update, debt_bills_list, debt_bills_pay,
debt_bills_payment_reference_update, entities_search, home_device_create, home_device_delete, home_device_get, home_device_list,
home_device_status, home_device_type_create, home_device_type_list, home_device_update, home_maintenance_create, home_maintenance_get,
home_maintenance_item_delete, home_maintenance_item_move, home_maintenance_item_update, home_maintenance_labor_register, home_maintenance_list, home_maintenance_supplies_register,
home_maintenance_update, home_work_request_attachment_add, home_work_request_attachment_delete, home_work_request_attachment_list, home_work_request_attachment_upload_link, home_work_request_convert,
home_work_request_create, home_work_request_get, home_work_request_list, home_work_request_status, home_work_request_update, homes_create,
homes_delete, homes_get, homes_update, institutions_create, institutions_delete, institutions_update, pension_catalogs_list,
pension_finance_summary, pension_month_summary, pension_records_create, pension_records_delete, pension_records_get, pension_records_list,
pension_records_pay, pension_records_update, rental_home_status, rental_lease_get, rental_leases_list, rental_portfolio_summary,
residential_expenses_create, residential_expenses_delete, residential_expenses_get, residential_expenses_list, residential_expenses_update, residentials_create,
residentials_delete, residentials_get, residentials_list, residentials_update, services_create, services_delete,
services_get, services_update, settings_status
```

### 6.5 Condición de diseño para no tocar el contrato existente

No se modifica `internal/modules/home/device/**`, `internal/api/*_handlers.go`, `internal/api/routes.go`, `internal/models/`, `internal/services/` ni `internal/storage/`. Las únicas ediciones fuera del toolset y su cliente son `register.go`, el stub del test de contrato, `toolkit.go` (solo hints) y el test backend↔MCP.

### 6.6 Validación subagente

Validación subagente: explore — sesión `ses_dc492ee39ffew2V5j6DFKGvITp` — veredicto: **sin cambios de contrato en las 104 tools existentes; 8 tools nuevas**. El módulo `home.device` ya está registrado en el servidor real y expone los 8 endpoints que consumen las tools; `internal/mcp/api/`, `internal/mcp/tools/all/` y `internal/mcp/tools/toolkit/` están en `shared.affects_all`, por lo que el analizador marca las 104 tools solo por recompilación compartida, sin cambio de contrato. `docs/mcp/tools/crud-coverage.json` debe promover `home_devices` a `kind: crud`; las tablas hijas y el catálogo de tipos quedan `support` porque el backend no expone edición/borrado de tipos y los hijos se administran embebidos.

**Manifest**: `docs/mcp/tools/impact.json`
**Contrato**: `docs/mcp/tools/contracts.json`

### 6.7 Cobertura CRUD

`home_devices` es una entidad CRUD completa y se promueve en `docs/mcp/tools/crud-coverage.json`:

| Entidad | Kind | Create | Read | List | Update | Delete |
|---|---|---|---|---|---|---|
| `home_devices` | `crud` | `home_device_create` | `home_device_get` | `home_device_list` | `home_device_update` | `home_device_delete` |
| `home_device_types` | `support` | `home_device_type_create` (P1) | `home_device_type_list` | `home_device_type_list` | — | — |
| `home_device_attributes` | `support` | — (embebido en `home_device_create`) | `home_device_get` | — | — (embebido en `home_device_update`) | — (cascada de `home_device_delete`) |
| `home_device_capabilities` | `support` | — (embebido en `home_device_create`) | `home_device_get` | — | — (embebido en `home_device_update`) | — (cascada de `home_device_delete`) |

Justificación de los `support`: `home_device_types` no tiene endpoints de edición ni borrado en el dominio (solo `GET|POST`), por lo que declararlo `crud` obligaría a inventar tools sin backend. Los atributos y capabilities no son entidades independientes: su ciclo de vida está contenido en el alta/edición/borrado del dispositivo. Si una spec futura agrega edición/borrado de tipos, `home_device_types` se promueve a `crud`. El manifiesto `crud-coverage` mantiene las migraciones `0069_home_devices.up.sql`/`.down.sql` y suma `SPEC-183` a `specs`.

---

## 7. Criterios de Aceptación

> IDs canónicos (`CA-<PREFIJO>-<NOMBRE>`) para auditoría con grep. Todos los nombres, seriales y MAC son sintéticos.

### 7.1 Funcionales

- [ ] `CA-MCP-DEV-001`: Un agente resuelve la vivienda con `entities_search` (`entity=home`) o `homes_get`, obtiene el catálogo con `home_device_type_list` y registra un dispositivo con `home_device_create` (`dry_run=false`); `home_device_get` devuelve el dispositivo completo con `type`, `attributes` y `capabilities`.
- [ ] `CA-MCP-DEV-002`: `home_device_type_list` devuelve las 16 categorías semilla con `id`, `slug`, `name`, `icon`, `is_system` y `sort_order`; con `query="caf"` devuelve solo los tipos cuyo nombre o slug coincide sin distinguir mayúsculas ni acentos.
- [ ] `CA-MCP-DEV-003`: `home_device_create` con `name` vacío o > 120, `type_id` inexistente, `year=1800`, `mac` inválida o `protocol` fuera del enum devuelve el código estable correspondiente y **no** escribe.
- [ ] `CA-MCP-DEV-004`: `home_device_create` con 31 atributos devuelve `too_many_attributes`; con una capability fuera del vocabulario devuelve `invalid_capability`; con `source=observed` devuelve `invalid_capability`.
- [ ] `CA-MCP-DEV-005`: Dos dispositivos activos de la misma vivienda con el mismo nombre (sin distinguir mayúsculas ni acentos), serial o MAC devuelven `409` con `device_name_taken`, `serial_taken` o `mac_taken` y un hint que apunta a `home_device_list`/`home_device_update`.
- [ ] `CA-MCP-DEV-006`: `home_device_update` con solo `location` cambia la ubicación y conserva marca, modelo, año, atributos y capabilities; `changed_fields` es `["location"]`.
- [ ] `CA-MCP-DEV-007`: `home_device_update` sin cambios efectivos devuelve `status=unchanged` y no hace `PUT`; sin ningún campo devuelve `invalid_request`.
- [ ] `CA-MCP-DEV-008`: `home_device_update` con `year=0` limpia el año; con `attributes=[]` deja el dispositivo sin atributos; con una lista nueva la reemplaza por completo.
- [ ] `CA-MCP-DEV-009`: `home_device_status` archiva (`archived`) sin borrar datos y restaura (`active`); restaurar con un nombre/serial/MAC ya usado por otro activo devuelve `409` y no cambia el estado.
- [ ] `CA-MCP-DEV-010`: `home_device_delete` con `dry_run=true` (default) devuelve `status=planned` con conteos y no borra; con `dry_run=false` borra el dispositivo y sus atributos/capabilities en cascada y devuelve `status=deleted`.
- [ ] `CA-MCP-DEV-011`: `home_device_list` filtra por `status`, `type_id` y `query` y devuelve `count`, `home_total`, `active_count`, `archived_count` y `truncated` coherentes; la respuesta **no** incluye `notes`, `host` ni `integration_ref`.
- [ ] `CA-MCP-DEV-012`: `home_device_list` con `limit=0`, `limit=501`, `status=otro` o `type_id` inexistente devuelve `invalid_request`/`invalid_status`/`invalid_type` sin llamar al backend para los casos de forma.
- [ ] `CA-MCP-DEV-013`: `home_device_get` de un `device_id` de otra vivienda devuelve `404 device_not_found` sin filtrar datos; un `home_id` inexistente devuelve `404 home_not_found`.
- [ ] `CA-MCP-DEV-014`: Con `P40LA_MCP_ALLOW_WRITES` deshabilitado, las tools de escritura devuelven `writes_disabled` sin escribir; las de lectura siguen funcionando.
- [ ] `CA-MCP-DEV-015`: `home_device_create` con `dry_run=true` (default) devuelve `status=planned` y no crea el registro; repetir con `dry_run=false` lo crea.
- [ ] `CA-MCP-DEV-016` (P1): `home_device_type_create` crea un tipo propio con `slug` normalizado y `is_system=false`; repetir el mismo nombre devuelve `409 type_exists` con hint a `home_device_type_list`.
- [ ] `CA-MCP-DEV-017`: `home_device_list` y `home_device_get` no contactan ningún dispositivo ni resuelven DNS; el único tráfico saliente es hacia `P40LA_BASE_URL`.
- [ ] `CA-MCP-DEV-018`: La documentación `docs/mcp/tools/home-devices.md` describe el flujo completo (resolver vivienda → resolver tipo → crear → verificar), el `dry_run` y que el inventario no controla dispositivos.

### 7.2 No funcionales

- [ ] `CA-ARCH-STACK`: `go.mod` sin dependencias nuevas.
- [ ] `CA-ARCH-LAYERS`: el toolset no contiene SQL; el cliente solo hace HTTP.
- [ ] `CA-ARCH-MCP-TOOLS-MAP`: `./scripts/check-mcp-impact.sh --check-map` pasa con todas las tools del catálogo declaradas en `docs/mcp/tools/impact.json` (112 si se implementa P1; 111 sin `home_device_type_create`).
- [ ] `CA-DELIV-MCP-IMPACT`: `./scripts/check-mcp-impact.sh --staged --gate` pasa con la spec en curso.
- [ ] `CA-DELIV-MCP-IMPACT-SUBAGENT`: §6.6 registra agente, sesión y veredicto distintos de `pendiente`/`n/a`.
- [ ] `CA-DELIV-MCP-CRUD`: `./scripts/check-mcp-crud-coverage.sh --staged` pasa; `home_devices` figura como `crud` con las cinco operaciones y cada operación apunta a una tool con la anotación correcta (lectura vs escritura).
- [ ] `CA-DELIV-MCP-DOCS`: el commit incluye `docs/mcp/tools/home-devices.md` y los conteos actualizados en `README.md` y `tools/README.md`.
- [ ] `CA-TEST-MCP-CONTRACT`: `go test ./internal/mcp/...` verde, incluido `TestToolContracts` con el golden actualizado; `go test ./internal/api -run TestMCPBackendContract` verde con `device.New(database)` registrado.
- [ ] `CA-TEST-LOCAL`: `go build ./...` y `go test ./...` verdes.
- [ ] `CA-TEST-SERVER`: `./scripts/check-server.sh` responde `{"status":"ok"}` en el puerto de la spec antes de avisar al usuario.
- [ ] `CA-TEST-USER-FLOW`: el Developer pregunta 🤖 antes de las pruebas manuales y antes de cerrar la spec.
- [ ] `CA-SEC-NO-PII`: `git diff --cached` sin MAC/IP/seriales reales, sin DBs ni exports; los fixtures usan `demo-*`.
- [ ] `CA-SEC-SYNTHETIC`: todos los ejemplos de esta spec y de los tests usan `Casa Demo`, `Luz Sala Demo`, `Proveedor Demo`, `demo-serial-001`, `192.0.2.10`, `02:00:00:00:00:01`.
- [ ] `CA-SEC-COMMIT`: `git diff --cached` revisado.
- [ ] `CA-SEC-LOGS`: la auditoría no registra argumentos ni resultados; ningún log imprime `mac`, `host` ni `serial_number`.
- [ ] `CA-DELIV-WORKTREE`: el trabajo ocurre en `../p40la-ihost-spec-183`, rama `feature/SPEC-183`.
- [ ] `CA-DELIV-HOOKS`: commits con hooks instalados y sin `--no-verify`.

### 7.3 Testing

- **Unit — cliente** (`internal/mcp/api/home_device_test.go`): rutas, método, query string (`status`, `type_id`, `q`, `limit`), desempaquetado de `{"items": [...]}`, tags JSON de los DTOs y mapeo de errores (`404`, `409`, `400`) a `*api.APIError`.
- **Unit — toolset** (`internal/mcp/tools/devices/devices_test.go`): validaciones de forma y enums, `dry_run` por defecto, compuerta de escritura, merge de `update` (omitir conserva, `0`/`""`/`[]` limpian), `changed_fields`, `status=unchanged`, proyección del listado sin campos privados y hints por código de error.
- **Contrato** (`internal/mcp/tools/all/contract_test.go`): `TestToolContracts` con las 8 entradas nuevas y `-update-contracts` revisado.
- **Integración backend↔MCP** (`internal/api/mcp_backend_contract_test.go`): registrar `device.New(database)`, crear una vivienda sintética, ejecutar `home_device_type_list` → `home_device_create` → `home_device_list` → `home_device_get` → `home_device_update` → `home_device_status` → `home_device_delete` contra el router real y verificar `source=mcp` y los tags JSON.
- **Guardrails**: `./scripts/check-mcp-impact.sh --staged --gate` y `./scripts/check-mcp-crud-coverage.sh --staged`.
- **Manual**: server local en el puerto de la spec, usuario de prueba con `create-test-user.sh`, alta de `Luz Sala Demo` en `Casa Demo` y verificación en la web (`/home/:id?tab=devices`).

---

## 8. Plan de Implementación

### 8.1 Fases

| Fase | Descripción | Estimación | Dependencias |
|---|---|---|---|
| 1 | Cliente `internal/mcp/api/home_device.go` + DTOs + tests; `HomeDeviceAPI` en `FullAPI` | 0.5 día | Ninguna |
| 2 | Toolset `internal/mcp/tools/devices/` con las 7 tools P0 + `devices_test.go` | 1 día | Fase 1 |
| 3 | Registro en `all/register.go`, stub de `contract_test.go`, hints de `toolkit.APIError`, `TestMCPBackendContract` | 0.5 día | Fase 2 |
| 4 | `docs/mcp/` (home-devices.md, README, tools/README, tools/impact, architecture, security) delegado a un subagente | 0.5 día | Fase 2 |
| 5 | Manifiesto `impact.json`, golden `contracts.json`, `crud-coverage.json` | 0.5 día | Fases 3 y 4 |
| 6 | P1: `home_device_type_create` + tests | 0.25 día | Fase 2 |
| 7 | Verificación completa (build, tests, guardrails, server local, prueba manual) | 0.5 día | Todas |

### 8.2 Milestones

1. **MVP (P0)**: 7 tools, cliente, tests, contrato y guardrails verdes; un agente registra, consulta, edita, archiva y elimina dispositivos.
2. **V1.0 (P0 + P1)**: `home_device_type_create` y documentación completa.

---

## 9. Riesgos y Mitigaciones

| Riesgo | Probabilidad | Impacto | Mitigación |
|---|---|---|---|
| Un `update` que reemplace el registro completo borra datos | Media | Alto | Merge parcial obligatorio (`ADR-004`), prueba `CA-MCP-DEV-006` y `CA-MCP-DEV-008` |
| `DELETE` accidental desde un agente | Media | Alto | `dry_run=true` por defecto, compuerta de escritura, hint a archivar (`ADR-005`) |
| Duplicados por reintento del agente | Media | Medio | Unicidad natural del backend + `409` con hint localizable (`ADR-006`); idempotencia explícita en P2 |
| Drift entre el vocabulario de capabilities del MCP y el backend | Baja | Medio | El vocabulario se declara una vez en `devices.go`; el backend sigue validando y devuelve `invalid_capability` |
| El gate de impacto marca las 104 tools por `shared.affects_all` y bloquea el commit | Alta | Bajo | §6.4 declara todas las tools marcadas; el diff de `contracts.json` se revisa para confirmar que solo agrega |
| `crud-coverage` rechaza `home_device_types` como `support` con tools | Baja | Bajo | El script solo exige operaciones para `kind: crud`; se justifica en §6.7 y no se inventan endpoints |
| El agente espera controlar el dispositivo | Media | Bajo | Descripción de las tools y documentación dicen explícitamente «inventario, no control» (`ADR-007`) |
| `internal/api/mcp_backend_contract_test.go` dispara publicación de imagen de app aunque no cambie su runtime | Alta | Bajo | Documentarlo en el handoff/release (`R-005`); el cambio es solo de test |

---

## 10. Notas y Referencias

- Reglas aplicadas: `docs/rules/00-index.md`, `10-architecture.md`, `50-security.md`, `60-testing.md`, `70-delivery.md`.
- Spec precedente: `docs/specs/SPEC-166-registro-dispositivos-por-vivienda.md` (registro web, etapa 1; §6.2 deja las tools MCP para una spec posterior).
- Patrones de tools: `internal/mcp/tools/workrequest/` (SPEC-165) y `internal/mcp/tools/homemaint/` (SPEC-154/155/157/159).
- Guardrails: `scripts/mcp-impact`, `scripts/mcp-crud`, `docs/mcp/tools/impact.md`.
- Recetas: `R-003` (build y tests), `R-004` (server local aislado), `R-005` (release; el test de contrato puede disparar la imagen de app), `R-006` (impacto MCP y subagentes).
- MCP Tools spec: <https://modelcontextprotocol.io/specification/2026-07-28/server/tools>; anotaciones de tools: <https://blog.modelcontextprotocol.io/posts/2026-03-16-tool-annotations/>.
- Diseño de tools para agentes: <https://www.anthropic.com/engineering/writing-tools-for-agents>.
- Idempotencia: Stripe <https://docs.stripe.com/api/idempotent_requests>; Home Assistant device registry <https://developers.home-assistant.io/docs/device_registry_index/>.
- Modelo de dispositivo: SmartThings <https://developer.smartthings.com/docs/devices/device-basics>; eWeLink CUBE Open API <https://ewelink.cc/ewelink-cube/introduce-open-api/document/>.
- iHost Open API (contexto de etapa 2, no usado acá): <https://ewelink.cc/ewelink-cube/introduce-open-api/document>.
- Investigación externa delegada: `general` — sesión `ses_dc492ee37ffe5wG2JU6Awk4ezN`.

---

## 11. Historial de Cambios

| Fecha | Autor | Descripción |
|---|---|---|
| 2026-12-03 | opencode | Creación inicial: tools MCP `home_device_*` sobre el módulo `home.device` de SPEC-166 |
| 2026-12-03 | opencode | Spec lista para implementar: estado `pending_execution`, issue #186 |
| 2026-12-03 | developer | Implementación de las 8 tools `home_device_*`, cliente, tests, contrato, manifiestos y documentación MCP; estado `in_progress` |
| 2026-12-03 | opencode | Se integra la investigación externa: evidencia de idempotencia (Stripe/HA/K8s) y decisión de no hacer upsert en esta iteración (`ADR-006`); nota de privacidad de `integration_ref` |
| 2026-12-03 | qa | QA aprobó `CA-MCP-DEV-001..018` y los no funcionales con datos sintéticos; estado `pending_release` |
| 2026-12-03 | security | Security aprobó sin hallazgos (AGE-97); listo para release |
| 2026-12-03 | devops | Release: merge `7860947e`, app `v0.5.38` (workflow `47092167570`), MCP `mcp-v0.6.14` (workflow `47092171769`), bump `dbe89573`; estado `released` |
