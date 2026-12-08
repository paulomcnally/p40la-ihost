---
title: "Seguridad"
sidebar_position: 5
description: "API key global, OAuth, compuerta de escritura, datos y protocolo de incidentes"
---

# Seguridad

## Principios

1. **Dos credenciales separadas**: OAuth 2.1 protege la entrada remota; la API key global protege la salida hacia la API del sistema.
2. **Sin contraseña del dashboard en el MCP**: el agente usa una API key, no las credenciales del usuario. La contraseña del MCP remoto es otra credencial, solo para autorizar clientes OAuth.
3. **Menor exposición**: las credenciales se guardan hasheadas, se muestran una vez y se pueden revocar.
4. **Confirmación humana**: toda tool de escritura exige confirmación del usuario antes de ejecutar. Las de facturas, autos, deudas, presupuesto, reparaciones, reportes de vivienda, pensión, dispositivos, borrados de residenciales y gastos comunes previsualizan con `dry_run`; las de banca no tienen `dry_run` y el agente debe mostrar el resumen (banco y moneda resueltos, cuerpo y duplicados) antes de escribir. Las altas de entidades y de residenciales tampoco tienen `dry_run`: se muestra el cuerpo y si ya existe un duplicado. `homes_update` es una edición directa: se muestra el hogar resuelto y los campos que cambian. En deudas, la edición de la referencia muestra la referencia anterior y la propuesta antes de sobrescribir, y la corrección de la fecha de pago muestra la fecha anterior, la propuesta y los días contra el vencimiento. En presupuesto, la edición muestra `before`/`after` y el borrado exige `confirm=true` además de mostrar la transacción. En pensión, el alta muestra hijo, categoría, período, monto y moneda, y el pago muestra fecha, forma de pago y referencia. En gastos comunes, la previsualización muestra el residencial, la casa imputada (o que es general) y el monto con su moneda.
5. **Datos mínimos**: los logs no incluyen montos, tokens, cookies ni payloads.
6. **Lectura por defecto en remoto**: publicar el MCP en Internet no habilita escrituras.

## Dos superficies, dos credenciales

| Superficie | Quién la usa | Credencial | Dónde se valida |
|---|---|---|---|
| `/mcp` (HTTPS público) | claude.ai / cliente remoto | Bearer token OAuth | `internal/mcp/server/oauth` |
| API de p40la-ihost (`:8088`) | el binario MCP | API key global `p40la_...` | `SessionOrAPIKeyMiddleware` |

Un token OAuth **no** sirve contra la API del backend y la API key **no** sirve contra `/mcp`. Si se filtra una, la otra sigue siendo válida: hay que rotar la comprometida y revisar si la otra pudo obtenerse por el mismo canal.

## Superficie remota

Con `P40LA_MCP_TRANSPORT=http` y Funnel activo, Internet puede alcanzar:

| Ruta | Autenticación | Notas |
|---|---|---|
| `POST /mcp` | Bearer OAuth obligatorio | Sin token: `401` + `WWW-Authenticate` |
| `/.well-known/*` | Ninguna | Discovery público por diseño |
| `POST /register` | Ninguna, 10/h por IP | DCR limitado a redirect URIs allowlisted |
| `GET\|POST /authorize` | Contraseña bcrypt | 5 intentos/min por IP |
| `POST /token` | Código + PKCE o refresh | 20 req/min por IP |
| `/healthz`, `/admin/revoke` | Solo loopback | **Nunca** publicar por Funnel |

El listener administrativo (`P40LA_MCP_ADMIN_LISTEN`) no está detrás de Funnel. Su única protección es el bind a loopback y la verificación de `RemoteAddr`; no agregues un proxy público delante.

## OAuth 2.1

- **Obligatorio**: sin `Authorization: Bearer` válido, `/mcp` no ejecuta ninguna tool. No existe modo “URL secreta”.
- **Usuario único**: la contraseña se guarda como hash bcrypt (costo 12) en `P40LA_MCP_OAUTH_PASSWORD_HASH`; el `subject` es opaco (`owner`).
- **Clientes públicos**: DCR solo acepta `token_endpoint_auth_method=none`; no hay `client_secret`.
- **PKCE S256 obligatorio**; el código de autorización es de un solo uso y dura 5 minutos.
- **Redirect URIs allowlisted**: solo `https://claude.ai/api/mcp/auth_callback` y loopback `http://localhost|127.0.0.1|::1/callback` con cualquier puerto. Cualquier otro destino se rechaza en el registro y en `/authorize`.
- **Tokens opacos**: 32 bytes aleatorios, guardados como SHA-256 en `oauth.json` (`0600`). No son JWT: no se pueden validar offline ni reutilizar fuera de este servidor.
- **Vigencias**: access token 1 hora; refresh token 30 días con rotación (el anterior se invalida al usarlo).
- **Sin CORS**: el flujo está pensado para redirects del lado del servidor, no para llamadas desde JavaScript de terceros.

Detalle del flujo y troubleshooting en [oauth.md](oauth.md).

## API key global

- La key tiene **todos los permisos**; equivale a un usuario con acceso completo.
- Se guarda como hash SHA-256 en `system_settings`; el texto plano solo existe al generarla.
- Se crea/rota con `scripts/create-api-key.sh` o `POST /api/api-key/regenerate` (sesión).
- Se revoca con `DELETE /api/api-key` o rotándola.
- `last_used_at` permite detectar uso inesperado.
- Si se filtra: rotar de inmediato, revisar `last_used_at` y avisar al usuario.

La administración de la key es **solo por sesión**: una key no puede crear ni rotar otras keys.

## Compuerta de escritura

`P40LA_MCP_ALLOW_WRITES` debe ser exactamente `true` para que **cualquier** tool de escritura ejecute cambios: `bills_generate` y `bills_pay`, `debt_bills_pay`, `debt_bills_payment_reference_update` y `debt_bills_payment_date_update` (con `dry_run=false`), las `autos_*` y `auto_fuel_logs_*` que escriben, las siete tools de reparaciones del hogar (`home_maintenance_create`, `home_maintenance_update`, `home_maintenance_labor_register`, `home_maintenance_supplies_register`, `home_maintenance_item_update`, `home_maintenance_item_delete` y `home_maintenance_item_move`, con `dry_run=false`), las siete tools de reportes de vivienda (`home_work_request_create`, `home_work_request_update`, `home_work_request_convert`, `home_work_request_status`, `home_work_request_attachment_upload_link`, `home_work_request_attachment_add` y `home_work_request_attachment_delete`, con `dry_run=false`), las tres tools de escritura de presupuesto (`budget_transactions_create`, `budget_transactions_update` y `budget_transactions_delete`, con `dry_run=false`), las cuatro tools de escritura de pensión (`pension_records_create`, `pension_records_update`, `pension_records_delete` y `pension_records_pay`, con `dry_run=false`), `homes_update`/`homes_delete` (el borrado con `dry_run=false`), las seis tools de escritura de residenciales y gastos comunes (`residentials_create`, `residentials_update`, `residentials_delete`, `residential_expenses_create`, `residential_expenses_update` y `residential_expenses_delete`; las de gastos y el borrado con `dry_run=false`), `bank_accounts_create`/`bank_accounts_update`, `credit_cards_create`/`credit_cards_update`, las cinco tools de escritura de dispositivos (`home_device_create`, `home_device_update`, `home_device_delete`, `home_device_status` y `home_device_type_create`, con `dry_run=false`) y las `*_create` de entidades (directas). En modo HTTP se suma `P40LA_MCP_REMOTE_WRITES=true`; **ambas** deben estar encendidas.

| Modo | Escritura con compuertas apagadas | Escritura con compuertas encendidas |
|---|---|---|
| stdio | `writes_disabled`; no llama a la API | Ejecuta con origen `mcp` |
| HTTP | `writes_disabled` si falta cualquiera de las dos | Ejecuta con origen `mcp` y auditoría local |

En facturas, autos, deudas, presupuesto, reparaciones del hogar, reportes de vivienda, pensión, dispositivos y gastos comunes, “escritura” significa `dry_run=false`; `home_maintenance_list`, `home_maintenance_get`, `home_work_request_list`, `home_work_request_get`, `home_work_request_attachment_list`, `budget_categories_list`, `budget_accounts_list`, `budget_transactions_list`, `budget_transactions_get`, `budget_month_view`, `pension_records_list`, `pension_records_get`, `residentials_list`, `residentials_get`, `residential_expenses_list`, `residential_expenses_get`, `home_device_type_list`, `home_device_list`, `home_device_get` y `homes_get` son de lectura y no dependen de la compuerta. En dispositivos, `home_device_list` no devuelve `notes`, `host` ni `integration_ref`; solo `home_device_get` y las respuestas de escritura los exponen. En deudas, `debt_bills_pay` paga **una** cuota por llamada por el monto completo, valida que la cuota pertenezca a la deuda, no acepta fechas futuras ni pagos parciales y declara `destructiveHint=true` porque el pago no se revierte desde la API ni por MCP; repetir una cuota ya pagada devuelve `status=already_paid` con `paid=false`, que **no** es un error. `debt_bills_payment_reference_update` edita **solo** la referencia de una cuota ya pagada, no cambia `status` ni `paid_at`, rechaza referencias duplicadas (`reference_in_use`) y cambios concurrentes (`reference_conflict`) y declara `destructiveHint=true` porque sobrescribe la referencia anterior sin conservarla. `debt_bills_payment_date_update` corrige **solo** `paid_at` de una cuota ya pagada, no cambia `status`, monto, vencimiento ni referencia, exige una fecha de calendario no futura, admite `expected_paid_at` (`paid_at_conflict`) y declara `destructiveHint=true` porque sobrescribe la fecha anterior sin conservarla. `paid_at` es la fecha real de la transacción bancaria, no la de la carga: una carga masiva puede dejar muchas cuotas con la misma fecha y producir badges de atraso falsos. En reparaciones, `home_maintenance_create` solo crea la cabecera; `home_maintenance_update` e `home_maintenance_item_update` reemplazan la cabecera o la línea completa (por eso declaran `destructiveHint=true`); `home_maintenance_item_delete` es **destructiva** porque borra una línea de forma permanente y puede dejar la reparación sin líneas, aunque nunca elimina la cabecera; y `home_maintenance_item_move` con `delete_source_if_empty=true` puede borrar la reparación de origen vacía, por eso también declara `destructiveHint=true`. En reportes de vivienda, `home_work_request_create` da de alta un reporte `reported` sin costos y, con `client_request_id`, evita duplicados; `home_work_request_update` edita la cabecera y conserva el estado; `home_work_request_convert` crea una reparación vacía y enlaza `maintenance_id` (destructiva porque crea una entidad); `home_work_request_status` descarta o reactiva el reporte, por eso declara `destructiveHint=true`; `home_work_request_attachment_upload_link` emite un token de corta vida; `home_work_request_attachment_add` carga un archivo pequeño y deduplica por `sha256`; y `home_work_request_attachment_delete` borra un adjunto de forma permanente, por eso declara `destructiveHint=true`. En presupuesto, `budget_transactions_create` es aditiva y `budget_transactions_update` hace un reemplazo parcial; ambas declaran `destructiveHint=false`. `budget_transactions_update` no reemplaza el objeto completo: solo cambia los campos enviados, y `document_ref` ausente conserva la referencia de la factura. `budget_transactions_delete` es **destructiva** (`destructiveHint=true`): exige `confirm=true` en todas las llamadas —sin él devuelve `confirm_required`—, previsualiza con `dry_run=true` por defecto y hace un **borrado lógico** (la fila deja de aparecer en listados y cálculos, pero se conserva en la base). La compuerta se evalúa antes de `confirm` y antes de leer la transacción, así que sin permisos la respuesta es `writes_disabled`. En residenciales, `residentials_create` verifica el nombre normalizado antes de escribir y `residentials_update` es una edición directa (la API rechaza duplicados con `residential_exists`); `residentials_delete` previsualiza con `dry_run=true` y la API lo rechaza con `residential_in_use` si el residencial tiene casas o gastos. En gastos comunes, `residential_expenses_create`/`update`/`delete` previsualizan con `dry_run=true`, la moneda se valida por `currency_id` y la casa imputada debe pertenecer al residencial (`home_not_in_residential`). En banca no hay `dry_run`: si la compuerta está activa, la tool escribe directamente y verifica duplicados antes de llamar a la API; si está apagada, devuelve `writes_disabled` sin llamar a la API. Las lecturas (`bills_list`, `bank_accounts_search`, `credit_cards_search`, `home_maintenance_list`, `home_maintenance_get`, `home_work_request_list`, `home_work_request_get`, `home_work_request_attachment_list`, `budget_transactions_get` y el resto de las tools de presupuesto que leen) funcionan siempre, con o sin compuerta.

La compuerta se valida en el MCP **y** el backend valida el origen. No protege contra un usuario que ya tiene la API key: es una defensa contra escrituras accidentales del agente y contra un conector remoto mal configurado.

En pensión, las cuatro tools de escritura exigen `dry_run=false` y la compuerta. `pension_records_create` pre-valida mes cerrado y duplicado y no crea un segundo registro para el mismo hijo, categoría y período; `pension_records_update` solo opera sobre registros `pending` y hace merge parcial; `pension_records_delete` solo borra `pending` de meses abiertos con `DELETE /api/pension/records/{id}` y declara `destructiveHint=true`; y `pension_records_pay` lleva un `pending` a `paid` por el monto completo, declara `destructiveHint=true` porque el pago no se revierte desde la API ni por MCP, y repetir devuelve `status=already_paid` con `paid=false`, que **no** es un error. Ninguna tool sube, descarga ni borra comprobantes: el detalle expone `has_proof` y nunca `proof_file_name` ni rutas. El borrado no habilita borrar pagos conciliados y el pago no admite monto propio ni pagos parciales.

Recomendación: dejar `P40LA_MCP_REMOTE_WRITES=false` de forma permanente si claude.ai solo necesita consultar. Para escribir, usar Claude Code local por stdio o habilitar el remoto de forma temporal y con aprobación explícita.

## Evidencia y links de carga

La carga de fotos y videos por MCP usa un **token de carga** separado de la API key y de OAuth:

| Control | Implementación |
|---|---|
| Secreto | `UPLOAD_TOKEN_SECRET` en el backend, mínimo 32 caracteres; si está vacío, los links se deshabilitan (`upload_link_disabled`) |
| Firma | HMAC-SHA256 sobre `v1.<payload>`; payload con `hid`, `wid`, `exp`, `jti` y `max_files` |
| Alcance | Un `home_id` y un `work_request_id`; solo permite agregar archivos, no listar, descargar, borrar ni editar |
| Vigencia | Default `10m`, máximo `30m` (`ttl_minutes` 1..30). Rotar el secreto invalida todos los links emitidos |
| Cupo | `max_files` 1..10 por link; se persiste el `jti` y solo los archivos nuevos consumen cupo |
| Transporte | `Authorization: Bearer <token>` en `POST /api/work-request-uploads`; **nunca** en la URL, logs, auditoría MCP ni mensajes de error |
| Rate limit | 30 requests/min por hash de token; `429` con `Retry-After` |
| Endpoint | `POST /api/work-request-uploads` no acepta sesión ni API key global; solo el token de carga |
| Estado | Solo reportes `reported`; un `dismissed` devuelve `invalid_status` con hint para reactivar y un `converted` rechaza la carga |

- **El token se devuelve al agente** como parte del resultado de `home_work_request_attachment_upload_link`, porque lo necesita para el `curl`; por eso es de corta vida, está acotado a un reporte y a `max_files`, y no sirve para otro reporte ni para listar, descargar o borrar.
- **No se registran nombres de archivo ni contenido**: el endpoint no escribe el header `Authorization`, el token, el nombre del archivo ni los bytes en logs, auditoría MCP o mensajes de error.
- **La vía inline expone los bytes al proveedor del modelo**: `home_work_request_attachment_add` envía el archivo en base64 como argumento de la tool, así que el contenido viaja a Anthropic. Para archivos grandes o sensibles, preferí `attachment_upload_link` + `curl`, que no pasa los bytes por el modelo.
- **Sin Funnel ni proxy nuevo**: el endpoint queda en el mismo origen del backend. `P40LA_UPLOAD_PUBLIC_URL` solo clasifica `reachability=public` y compone `upload_url`; no publica el endpoint. Exponerlo a Internet requiere una decisión operativa separada con aprobación explícita y un proxy limitado al path de carga.
- **Rotación**: cambiar `UPLOAD_TOKEN_SECRET` y reiniciar el backend invalida todos los links pendientes; no requiere migración. Para revocar un link puntual se puede borrar su fila `jti` de `work_request_upload_tokens`.

## Dispositivos por vivienda

- Las tools `home_device_type_list`, `home_device_list` y `home_device_get` son de solo lectura y no dependen de la compuerta. `home_device_create`, `home_device_update`, `home_device_delete`, `home_device_status` y `home_device_type_create` son de escritura, previsualizan con `dry_run=true` por defecto y exigen `P40LA_MCP_ALLOW_WRITES=true` (y `P40LA_MCP_REMOTE_WRITES=true` por HTTP) cuando `dry_run=false`.
- **Inventario, no control**: el MCP no contacta el dispositivo, no abre conexiones, no resuelve DNS y no prueba conectividad. El único tráfico saliente es hacia `P40LA_BASE_URL`.
- **Sin secretos**: `protocol`, `host`, `mac`, `serial_number` e `integration_ref` son metadatos no secretos. La tool no acepta tokens, PSK ni contraseñas; `notes`, `integration_ref` y `attributes[].value` no son un almacén de credenciales.
- **Identificadores**: la auditoría no guarda argumentos ni resultados, así que `mac`, `host` y `serial_number` no llegan a `audit.jsonl`; los mensajes de error informan el campo en conflicto (`serial_taken`, `mac_taken`) sin repetir el valor.
- **Proyección**: `home_device_list` no devuelve `notes`, `host` ni `integration_ref`; solo `home_device_get` y las respuestas de escritura del dispositivo afectado los exponen.

## Datos que viajan a Anthropic

Cuando se usa un conector remoto, las llamadas a tools y sus resultados se procesan en la infraestructura de Anthropic:

- Viajan el nombre de la tool, sus argumentos (IDs, períodos, referencias de banco y moneda, alias, montos, fechas y `dry_run` cuando aplica; en deudas, `debt_id`, `bill_id`, `paid_at`, `expected_paid_at` (en la corrección de la fecha), `payment_reference`, `expected_reference` (en la edición de la referencia) y `dry_run`; en presupuesto, `id` de la transacción, `document_ref` de la factura, categoría, cuenta, `payee`, `memo` y `cleared` cuando aplica; en autos, marca, modelo, placa, VIN y póliza; en reparaciones, área, descripción y montos de mano de obra e insumos, los campos que cambian en una edición y sus valores propuestos, el `item_id` de una línea que se edita o se borra y, en un movimiento, los IDs de la reparación de origen, del destino y de las líneas; en reportes de vivienda, título, descripción, categoría, prioridad, `client_request_id`, IDs de adjuntos y, en la vía inline, el contenido del archivo en base64; en pensión, `record_id`, `child_id`, `pension_category_id`, `period`, `amount`, `currency`, `notes`, `status`, `paid_at`, `payment_method`, `payment_reference`, `evidence_notes` y, con conversión, `original_amount`, `original_currency` y `exchange_rate`; en residenciales y gastos comunes, `residential_id`, `expense_id`, `home_id`, `concept`, `kind`, `amount`, `currency_id`, `expense_date`, `paid`, `notes` y `dry_run` cuando aplica; en dispositivos, `home_id`, `device_id`, `name`, `type_id`, `brand`, `model`, `year`, `serial_number`, `location`, `notes`, `protocol`, `host`, `mac`, `integration_ref`, `attributes`, `capabilities` y `dry_run`; el resultado incluye el dispositivo completo en `home_device_get` y la proyección acotada en `home_device_list`) y el resultado (facturas, cuentas, tarjetas, estados, montos, registros de autos, transacciones del presupuesto con su `document_ref`, registros de pensión con su estado y `has_proof` —sin comprobantes ni rutas—, líneas de reparaciones, reportes y metadatos de evidencia, incluidos `file_name` y `sha256`, además del token de carga cuando se emite un link).
- El canal es HTTPS 443; el contenido lo procesa Anthropic para generar la respuesta del modelo.
- El binario no envía datos a ningún otro destino: solo llama a `P40LA_BASE_URL`.
- La auditoría local no guarda argumentos ni resultados; el proveedor del modelo sí los ve para razonar.

Esto incluye datos financieros. El usuario debe aceptarlo antes de habilitar el conector. Si no lo acepta, usar stdio local (el modelo recibe los mismos datos, pero no hay exposición pública) o mantener el remoto en modo lectura.

## Datos y PII

- La documentación, los ejemplos y los tests usan datos sintéticos (`demo@example.com`, `demo-node.example.ts.net`, montos ficticios).
- Los logs del MCP usan `slog` a **stderr**. En HTTP registran método, path, estado y duración; **no** headers, tokens, cuerpos ni IPs.
- La auditoría JSONL registra `tool`, `result` y `duration_ms`, sin argumentos ni resultados.
- El contenido de una tool incluye montos porque es el dato que el usuario pidió operar; no se guarda en el repo ni en logs.
- `payment_reference` de `debt_bills_pay`, `debt_bills_payment_reference_update`, `bills_pay` y `pension_records_pay` se devuelve tal como se registró y puede ser una **referencia bancaria**: no la loguees, no la pegues en issues ni la reproduzcas en capturas. Lo mismo aplica a `expected_reference` de la edición y a `evidence_notes` del pago de pensión. Las fechas de pago de deudas (`paid_at`, `previous_paid_at`, `expected_paid_at`) son datos financieros: no las uses en ejemplos con datos reales ni las pegues en issues. La auditoría MCP guarda `tool`, `result` y `duration_ms`, sin argumentos ni el valor de la referencia.
- Las tools de pensión no exponen `proof_file_name`, rutas de archivo ni binarios: solo el booleano `has_proof`. No suben, descargan ni borran comprobantes por MCP.
- Prohibido pegar respuestas reales, capturas con montos, `audit.jsonl`, `oauth.json` o dumps en issues, specs o PRs.

## Higiene del repositorio público

Este repositorio es público. Nunca commitees:

- el FQDN real de la tailnet ni nombres de nodos;
- direcciones del rango CGNAT de Tailscale (`100.64/10`), rangos privados (`192.168/16`, `10/8`) o MACs;
- API keys, bearer tokens, refresh tokens, `client_id` reales, hashes bcrypt o contraseñas;
- `oauth.json`, `audit.jsonl`, `.env`, capturas de la pantalla de autorización o de claude.ai con datos reales;
- logs de Tailscale, `tailscale status`, `funnel status` o configuraciones con el dominio real.

En docs, issues y ejemplos usá `demo-node.example.ts.net`, `192.0.2.10`, `demo@example.com`, `demo-api-key` y UUID cero (`00000000-0000-4000-8000-000000000000`). Ver `SEC-NO-PII`, `SEC-SYNTHETIC` y `SEC-LOGS`.

## Auditoría

- `bill_history.source = mcp` identifica las operaciones del agente en el backend.
- Una petición autenticada por API key fuerza `source=mcp`; el header `X-P40LA-Source` no puede simular `dashboard`.
- El historial conserva el diff de campos en altas y pagos.
- En HTTP, `audit.jsonl` agrega una capa local por cada `tools/call`: `ts`, `request_id`, `subject`, `tool`, `result`, `duration_ms`. Sin argumentos, resultados, montos ni tokens.
- El `request_id` es aleatorio por request y permite correlacionar una llamada con los logs del proceso, que tampoco incluyen payloads.
- Los archivos de auditoría son `0600`, rotan por tamaño y no se envían a ningún servicio externo.

## Rate limit y límites

| Límite | Valor | Respuesta |
|---|---|---|
| `/mcp` por token | 60 req/min (1–600) | `429` + `Retry-After` |
| `POST /authorize` por IP | 5/min | `429` |
| `POST /register` por IP | 10/h | `429` |
| `POST /token` por IP | 20/min | `429` |
| `POST /api/work-request-uploads` por hash de token | 30/min | `429` + `Retry-After` |
| Body de `/mcp` | 1 MiB | `413` |
| Headers | 64 KiB en el listener público | `431`/cierre |
| Lectura | 30 s | timeout |

Los contadores viven en memoria y se reinician con el proceso. No son una defensa contra un atacante con muchos recursos, pero reducen fuerza bruta y abuso accidental. El límite por token usa el hash del bearer; los endpoints OAuth usan la IP (priorizando `X-Forwarded-For`).

## Rotación y revocación

| Credencial | Rotar | Revocar | Efecto |
|---|---|---|---|
| API key | Script o `POST /api/api-key/regenerate` | `DELETE /api/api-key` | La key anterior deja de funcionar de inmediato |
| Access/refresh OAuth | Automática (refresh rotativo) | `POST /admin/revoke` | Todos los tokens y códigos se invalidan; los clientes se conservan |
| Contraseña OAuth | Nuevo hash + reinicio | — | Solo afecta autorizaciones nuevas; **revocar** después |
| `UPLOAD_TOKEN_SECRET` | Nuevo secreto + reinicio del backend | Borrar la fila `jti` del link | Invalida todos los links de carga emitidos; no requiere migración |
| Estado OAuth completo | Borrar `oauth.json` con el proceso detenido | — | Se pierden clientes y tokens |

Al rotar la contraseña, los tokens ya emitidos siguen vigentes hasta su vencimiento o hasta `revoke`. Si se sospecha una filtración, rotar **y** revocar.

## Backfill en producción

Antes de generar facturas históricas contra el iHost:

1. Ejecutar `bills_list` para revisar el estado actual.
2. Ejecutar `bills_generate` con `dry_run=true` y mostrar el resumen.
3. Tomar un respaldo de la DB según `docs/rules/40-data.md` (`DATA-PROD-WRITE`).
4. Confirmar con el usuario.
5. Ejecutar con `dry_run=false` (y `P40LA_MCP_REMOTE_WRITES=true` si es por HTTP).
6. Verificar con `bills_list` y el historial de una factura (`source=mcp`).

Nunca se valida con escrituras contra la DB local del usuario ni se usa `data/app.db` como conejillo de indias.

## Protocolo de incidente

Si se filtra una API key, un bearer token, un refresh token, la contraseña de administración, el nombre real de la tailnet o un dato real:

1. **Contener**: si el token OAuth se filtró, `POST /admin/revoke`; si la API key, rotarla; si el endpoint está comprometido, `tailscale funnel reset` y detener el contenedor.
2. **Rotar**: generar una contraseña nueva y su hash; rotar la API key; reiniciar el proceso con las credenciales nuevas.
3. **Purgar**: eliminar el dato del árbol **y de la historia** de git si se commiteó (no alcanza con un commit posterior).
4. **Revisar**: `audit.jsonl`, `last_used_at` de la API key, `tailscale funnel status` y logs del contenedor para detectar uso indebido.
5. **Documentar** el incidente y avisar al usuario.

Ver `docs/rules/50-security.md` (`SEC-INCIDENT`).

## Errores seguros

El MCP no devuelve stack traces ni SQL. Los errores tienen código estable y mensaje accionable:

| Código | Significado |
|---|---|
| `auth_failed` | API key inválida, revocada o rotada |
| `writes_disabled` | Escritura sin compuerta local o remota |
| `invalid_range` | Rango de períodos inválido o futuro |
| `invalid_selector` | Selector de pago ausente o múltiple |
| `invalid_paid_at` | Fecha de pago inválida o futura |
| `invalid_payment_method` | Forma de pago fuera del enum de cinco valores (pensión) |
| `invalid_period` | Período `YYYY-MM` inválido o fuera del rango 2000–2100 |
| `invalid_currency` | Código de moneda distinto de 3 letras ASCII |
| `duplicate_record` | Ya existe un registro de pensión para ese hijo, categoría y período (HTTP 409) |
| `month_closed` | El mes de pensión está cerrado y no admite cambios (HTTP 409) |
| `invalid_child` | El hijo no existe (HTTP 400) |
| `invalid_category` | La categoría de pensión no existe (HTTP 400) |
| `invalid_status` | El recurso no está en el estado requerido para la operación (HTTP 409) |
| `home_not_found` | La vivienda no existe (HTTP 404) |
| `device_not_found` | El dispositivo no existe o no pertenece a la vivienda (HTTP 404) |
| `invalid_type` | El tipo de dispositivo no existe (HTTP 400) |
| `device_name_taken` | Otro dispositivo activo usa el mismo nombre (HTTP 409) |
| `serial_taken` | Otro dispositivo activo usa el mismo serial (HTTP 409) |
| `mac_taken` | Otro dispositivo activo usa la misma MAC (HTTP 409) |
| `invalid_year` | Año fuera de `1900..añoActual+1` (HTTP 400) |
| `invalid_mac` | MAC con formato inválido (HTTP 400) |
| `invalid_host` | Host que no es IPv4 ni hostname válido (HTTP 400) |
| `invalid_capability` | Capability fuera del vocabulario o `source` inválido (HTTP 400) |
| `too_many_attributes` | Más de 30 atributos (HTTP 400) |
| `type_exists` | El tipo de dispositivo ya existe (HTTP 409) |
| `invalid_document_ref` | Referencia de documento de más de 64 caracteres o con caracteres de control (HTTP 400) |
| `transaction_not_found` | La transacción del presupuesto no existe o fue eliminada (HTTP 404) |
| `confirm_required` | `budget_transactions_delete` sin `confirm=true`; no borra |
| `invalid_bill` | La cuota (`bill_id`) no pertenece a la deuda (`debt_id`) o tiene un estado inesperado |
| `invalid_reference` | Referencia vacía, de más de 255 caracteres, con caracteres de control o de formato bidireccional (HTTP 400) |
| `bill_not_paid` | La cuota no está pagada; solo se editan la referencia o la fecha de una cuota pagada (HTTP 409) |
| `reference_in_use` | La referencia ya pertenece a otra cuota no eliminada (HTTP 409) |
| `reference_conflict` | `expected_reference` no coincide con la referencia actual (HTTP 409) |
| `paid_at_conflict` | `expected_paid_at` no coincide con la fecha de pago actual (HTTP 409) |
| `service_not_found` | Servicio inexistente |
| `service_inactive` | Servicio inactivo al generar |
| `amount_unresolved` | No se pudo determinar el monto |
| `deleted_slot` | Período ocupado por una factura eliminada |
| `upstream_error` | Falla de red o del servidor |
| `invalid_token` | Bearer OAuth ausente, vencido o revocado (HTTP 401); también token de carga inválido |
| `expired_token` | Token de carga vencido (HTTP 401) |
| `too_many_requests` | Rate limit alcanzado (HTTP 429) |
| `payload_too_large` | Body mayor a 1 MiB (HTTP 413) |
| `attachment_limit` | El reporte ya tiene 10 adjuntos (HTTP 409) |
| `attachment_not_found` | El adjunto no existe (HTTP 404); `attachment_delete` lo trata como `unchanged` |
| `upload_token_exhausted` | El token de carga agotó su cupo de archivos (HTTP 409) |
| `invalid_file` | Archivo vacío, tipo no permitido o multipart inválido (HTTP 400) |
| `unsupported_media` | El request de carga no es `multipart/form-data` (HTTP 415) |
| `request_too_large` | Archivo o lote de carga supera el límite (HTTP 413) |
| `upload_link_disabled` | Falta `UPLOAD_TOKEN_SECRET` en el backend (HTTP 503) |
