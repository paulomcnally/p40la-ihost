---
title: "Tools de dispositivos por vivienda"
sidebar_position: 17
description: "Referencia de las tools home_device_* para registrar y mantener el inventario de dispositivos de una vivienda"
---

# Tools de dispositivos por vivienda

Las ocho tools —tres de lectura y cinco de escritura— operan sobre el **inventario de dispositivos por vivienda** (`home.device`, SPEC-166). Permiten descubrir el catálogo de tipos, registrar un dispositivo, consultarlo, listarlo, editarlo con merge parcial, archivarlo/restaurarlo y eliminarlo. El `home_id` es el mismo de `/homes/{id}` en la UI.

**Inventario, no control.** Las tools registran y mantienen datos; **no** encienden, apagan ni controlan el dispositivo, no abren conexiones de red, no resuelven DNS y no aceptan tokens, PSK ni contraseñas. `protocol`, `host`, `mac`, `serial_number` e `integration_ref` son metadatos no secretos. El único tráfico saliente del MCP es hacia `P40LA_BASE_URL`.

Las tres tools de lectura son de **solo lectura**: no escriben y no dependen de la compuerta. Las cinco de escritura respetan `dry_run` (`true` por defecto) y la compuerta `P40LA_MCP_ALLOW_WRITES` (`P40LA_MCP_REMOTE_WRITES` en HTTP). El MCP no accede a SQLite: cada tool llama a la API HTTP existente y el backend sigue siendo la fuente de verdad de las validaciones.

## Flujo de registro

El camino mínimo para registrar un dispositivo es:

1. **Resolver la vivienda.** `entities_search` con `entity=home` o `homes_get` devuelve el `home_id`.
2. **Resolver el tipo.** `home_device_type_list` devuelve `id`, `slug`, `name`, `icon`, `is_system` y `sort_order`; el `type_id` es obligatorio en el alta. Acepta `query` para filtrar por nombre o slug.
3. **Previsualizar.** `home_device_create` con `dry_run=true` (default) devuelve `status=planned` y el resumen; no escribe.
4. **Crear.** Repetir con `dry_run=false` y la compuerta activa; devuelve `status=created` y el dispositivo completo.
5. **Verificar.** `home_device_get` devuelve el detalle con `type`, `attributes`, `capabilities`, `protocol`, `host`, `mac` e `integration_ref`; `home_device_list` confirma que aparece en la vivienda.
6. **Corregir o retirar.** `home_device_update` corrige con merge parcial; `home_device_status` archiva (`archived`) o restaura (`active`); `home_device_delete` borra en cascada y es el último recurso.

## Resumen

| Tool | Tipo | dry_run | Llamadas HTTP | Qué hace |
|---|---|---|---|---|
| `home_device_type_list` | Lectura | No | 1 `GET` | Lista el catálogo de tipos, con filtro opcional por nombre o slug |
| `home_device_list` | Lectura | No | 1 `GET` | Lista los dispositivos de una vivienda con filtros y una proyección acotada |
| `home_device_get` | Lectura | No | 1 `GET` | Detalle completo de un dispositivo |
| `home_device_create` | Escritura | Sí (`true`) | 0 en `dry_run`; 1 `POST` al escribir | Registra un dispositivo `active` |
| `home_device_update` | Escritura | Sí (`true`) | 1 `GET` + 1 `PUT` si hay cambios | Edita con merge parcial y devuelve `changed_fields` |
| `home_device_delete` | Escritura destructiva | Sí (`true`) | 1 `GET` en `dry_run`; +1 `DELETE` al borrar | Borra el dispositivo y sus atributos/capabilities en cascada |
| `home_device_status` | Escritura | Sí (`true`) | 1 `GET` + 1 `POST` si cambia | Archiva o restaura sin borrar datos |
| `home_device_type_create` | Escritura (P1) | Sí (`true`) | 0 en `dry_run`; 1 `POST` al escribir | Crea un tipo propio del catálogo |

`home_device_create` no hace llamadas en `dry_run` porque todos los datos vienen en la entrada. `home_device_update` y `home_device_status` hacen siempre un `GET` previo; la escritura agrega el `PUT`/`POST` solo con `dry_run=false` y un cambio efectivo. `home_device_delete` hace el `GET` de vista previa y, con `dry_run=false`, el `DELETE`.

## Compuerta de escritura

Las lecturas no dependen de la compuerta. Las cinco de escritura sí, pero solo cuando `dry_run=false`:

| Transporte | Requisito |
|---|---|
| stdio | `P40LA_MCP_ALLOW_WRITES=true` |
| HTTP | `P40LA_MCP_ALLOW_WRITES=true` **y** `P40LA_MCP_REMOTE_WRITES=true` |

Con `dry_run=false` y las escrituras apagadas, la tool responde `writes_disabled` sin leer ni escribir:

```json
{
  "error": "writes_disabled",
  "message": "Las escrituras están deshabilitadas en este servidor MCP.",
  "hint": "Definí P40LA_MCP_ALLOW_WRITES=true y P40LA_MCP_REMOTE_WRITES=true, o repetí con dry_run=true para previsualizar."
}
```

En stdio el `hint` solo menciona `P40LA_MCP_ALLOW_WRITES`. `dry_run=true` no pasa por la compuerta.

## Validaciones comunes

La tool valida la forma antes de llamar; el backend repite todas las validaciones.

- `home_id` y `device_id` deben ser mayores que `0`.
- `name`: recortado, 1..120. `brand`/`model`/`location` ≤ 80; `notes` ≤ 1000; `serial_number`/`host`/`mac`/`integration_ref` ≤ 120.
- `year`: `1900..añoActual+1`; `0` limpia en una edición (la tool lo traduce a `null`) y omitido conserva.
- `mac`: si no está vacía, `^([0-9A-Fa-f]{2}:){5}[0-9A-Fa-f]{2}$`.
- `host`: si no está vacío, IPv4 o hostname válido; **sin resolver DNS**.
- `protocol`: `manual|ewelink-ihost|sony-bravia|sonoff-diy|matter|other`; vacío → `manual`.
- `attributes`: máximo 30; `label` ≤ 60, `value` ≤ 200, `unit` ≤ 20.
- `capabilities`: vocabulario fijo; `source` ∈ `template|manual` (default `template`).
- `limit` 1..500 (default 100); `query` ≤ 120 (≤ 60 en tipos); `status` ∈ `active|archived`; `type_id` > 0.

## `home_device_type_list`

Lista el catálogo abierto de tipos de dispositivo. Solo lectura.

### Entrada

| Campo | Tipo | Obligatorio | Descripción |
|---|---|---|---|
| `query` | string | No | Filtra por nombre o slug normalizados; máximo 60 caracteres |

### Ejemplo

```json
{"query": "caf"}
```

### Salida

```json
{
  "count": 17,
  "total": 17,
  "types": [
    {"id": 1, "slug": "light", "name": "Luz", "icon": "bolt", "is_system": true, "sort_order": 10}
  ]
}
```

### Errores

| Código | Cuándo |
|---|---|
| `invalid_request` | `query` de más de 60 caracteres |
| `auth_failed` | API key inválida, revocada o rotada |
| `upstream_error` | Error de red, timeout o respuesta inesperada |

## `home_device_list`

Lista los dispositivos de una vivienda con filtros opcionales. Solo lectura.

### Entrada

| Campo | Tipo | Obligatorio | Descripción |
|---|---|---|---|
| `home_id` | integer | Sí | ID de la vivienda; mayor que `0` |
| `status` | string | No | `active` o `archived` |
| `type_id` | integer | No | Filtra por tipo; mayor que `0` |
| `query` | string | No | Filtra por nombre, marca o modelo; máximo 120 caracteres |
| `limit` | integer | No | 1..500; default `100` |

### Ejemplo

```json
{"home_id": 3, "status": "active", "type_id": 1, "query": "sala", "limit": 100}
```

### Salida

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

### Reglas

- **Proyección acotada (`SEC-NO-PII`)**: cada fila incluye solo `id`, `name`, `type_id`, `type`, `brand`, `model`, `year`, `serial_number`, `location`, `protocol`, `mac`, `status`, `attribute_count`, `capability_count`, `created_at` y `updated_at`. **No** devuelve `notes`, `host` ni `integration_ref`.
- **`truncated`** es `true` cuando `len(devices) == limit`; puede haber más resultados.
- `count` es la cantidad devuelta; `home_total`, `active_count` y `archived_count` son los conteos de la vivienda.
- Una vivienda inexistente devuelve `home_not_found`.

### Errores

| Código | Cuándo |
|---|---|
| `invalid_request` | `home_id` no positivo, `limit` fuera de 1..500, `query` de más de 120 o `type_id` no positivo |
| `invalid_status` | `status` distinto de `active`/`archived` |
| `invalid_type` | `type_id` inexistente |
| `home_not_found` | La vivienda no existe |
| `auth_failed` | API key inválida, revocada o rotada |
| `upstream_error` | Error de red, timeout o respuesta inesperada |

## `home_device_get`

Devuelve el detalle completo de un dispositivo. Solo lectura.

### Entrada

| Campo | Tipo | Obligatorio | Descripción |
|---|---|---|---|
| `home_id` | integer | Sí | ID de la vivienda; mayor que `0` |
| `device_id` | integer | Sí | ID del dispositivo; mayor que `0` |

### Ejemplo

```json
{"home_id": 3, "device_id": 10}
```

### Salida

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

### Reglas

- Es la vía que devuelve los campos privados del listado (`notes`, `host`, `integration_ref`).
- Un dispositivo de otra vivienda devuelve `device_not_found` sin filtrar datos.

### Errores

| Código | Cuándo |
|---|---|
| `invalid_request` | `home_id` o `device_id` no positivos |
| `home_not_found` | La vivienda no existe |
| `device_not_found` | El dispositivo no existe o no pertenece al `home_id` |
| `auth_failed` | API key inválida, revocada o rotada |
| `upstream_error` | Error de red, timeout o respuesta inesperada |

## `home_device_create`

Registra un dispositivo `active` en una vivienda. El backend calcula la unicidad por vivienda entre activos. `dry_run=true` por defecto.

### Entrada

| Campo | Tipo | Obligatorio | Descripción |
|---|---|---|---|
| `home_id` | integer | Sí | ID de la vivienda; mayor que `0` |
| `name` | string | Sí | Nombre; 1..120 tras recortar |
| `type_id` | integer | Sí | Tipo del catálogo; mayor que `0` |
| `brand` | string | No | Marca; ≤ 80 |
| `model` | string | No | Modelo; ≤ 80 |
| `year` | integer | No | `1900..añoActual+1` |
| `serial_number` | string | No | Serial; ≤ 120 |
| `location` | string | No | Ubicación; ≤ 80 |
| `notes` | string | No | Notas; ≤ 1000 |
| `protocol` | string | No | Enum de 6 valores; default `manual` |
| `host` | string | No | IPv4 o hostname; ≤ 120; sin DNS |
| `mac` | string | No | MAC `AA:BB:CC:DD:EE:FF`; ≤ 120 |
| `integration_ref` | string | No | Referencia de integración no secreta; ≤ 120 |
| `attributes` | array | No | Máximo 30; `label` ≤ 60, `value` ≤ 200, `unit` ≤ 20 |
| `capabilities` | array | No | Vocabulario fijo; `source` `template`/`manual` (default `template`) |
| `dry_run` | boolean | No | `true` por defecto |

### Ejemplo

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
  "host": "192.0.2.10",
  "mac": "02:00:00:00:00:01",
  "integration_ref": "demo-hub-001",
  "attributes": [{"label": "Voltaje", "value": "110", "unit": "V"}],
  "capabilities": [{"capability": "power.onoff", "source": "template"}],
  "dry_run": true
}
```

### Salida con `dry_run=true`

```json
{
  "status": "planned",
  "dry_run": true,
  "planned": {
    "name": "Luz Sala Demo",
    "type_id": 1,
    "protocol": "manual",
    "attribute_count": 1,
    "capability_count": 1
  }
}
```

### Salida con `dry_run=false`

```json
{
  "status": "created",
  "dry_run": false,
  "device": { }
}
```

`device` contiene el detalle completo, con la misma forma que `home_device_get`.

### Errores

| Código | Cuándo |
|---|---|
| `invalid_request` | `home_id`/`name` inválidos o límites excedidos |
| `invalid_type` | `type_id` inexistente |
| `invalid_year` | Año fuera de `1900..añoActual+1` |
| `invalid_mac` | MAC con formato inválido |
| `invalid_host` | Host que no es IPv4 ni hostname válido |
| `invalid_capability` | Capability fuera del vocabulario o `source` inválido |
| `too_many_attributes` | Más de 30 atributos |
| `home_not_found` | La vivienda no existe |
| `device_name_taken` | Otro dispositivo activo usa el mismo nombre |
| `serial_taken` | Otro dispositivo activo usa el mismo serial |
| `mac_taken` | Otro dispositivo activo usa la misma MAC |
| `writes_disabled` | `dry_run=false` sin la compuerta |
| `auth_failed` | API key inválida, revocada o rotada |
| `upstream_error` | Error de red, timeout o respuesta inesperada |

## `home_device_update`

Edita un dispositivo con **merge parcial**: solo cambian los campos enviados y lo omitido conserva su valor. El backend usa semántica de reemplazo, así que la tool hace un `GET` y envía el cuerpo completo.

### Entrada

Todos los campos son opcionales salvo los IDs; debe venir al menos uno editable.

| Campo | Tipo | Obligatorio | Descripción |
|---|---|---|---|
| `home_id` | integer | Sí | ID de la vivienda; mayor que `0` |
| `device_id` | integer | Sí | ID del dispositivo; mayor que `0` |
| `name` | string | No | 1..120; omitir conserva |
| `type_id` | integer | No | Tipo válido; omitir conserva |
| `brand` | string | No | ≤ 80; vacío limpia |
| `model` | string | No | ≤ 80; vacío limpia |
| `year` | integer | No | `0` limpia; omitir conserva |
| `serial_number` | string | No | ≤ 120; vacío limpia |
| `location` | string | No | ≤ 80; vacío limpia |
| `notes` | string | No | ≤ 1000; vacío limpia |
| `protocol` | string | No | Enum; omitir conserva |
| `host` | string | No | IPv4/hostname; vacío limpia |
| `mac` | string | No | MAC; vacío limpia |
| `integration_ref` | string | No | ≤ 120; vacío limpia |
| `attributes` | array | No | `[]` limpia; una lista no vacía reemplaza la completa |
| `capabilities` | array | No | `[]` limpia; una lista no vacía reemplaza la completa |
| `dry_run` | boolean | No | `true` por defecto |

### Ejemplo

```json
{"home_id": 3, "device_id": 10, "location": "Comedor", "year": 0, "attributes": [], "dry_run": true}
```

### Semántica

`GET` previo → merge → validar → si no hay cambios devuelve `status=unchanged` sin `PUT` → `dry_run` devuelve `current`/`proposed`/`changed_fields` → `dry_run=false` hace `PUT` con el cuerpo completo.

### Salida

```json
{
  "status": "planned",
  "dry_run": true,
  "changed_fields": ["location", "year", "attributes"],
  "current": { },
  "proposed": { }
}
```

Con `dry_run=false`, `status` es `updated` o `unchanged` y se devuelve `device` en lugar de `current`/`proposed`. `unchanged` no es error y no ejecuta el `PUT`.

### Errores

| Código | Cuándo |
|---|---|
| `invalid_request` | IDs no positivos, ningún campo editable o límites excedidos |
| `invalid_type` / `invalid_year` / `invalid_mac` / `invalid_host` / `invalid_capability` / `too_many_attributes` | Igual que en el alta |
| `home_not_found` | La vivienda no existe |
| `device_not_found` | El dispositivo no existe o no pertenece al `home_id` |
| `device_name_taken` / `serial_taken` / `mac_taken` | El nuevo valor choca con otro activo |
| `writes_disabled` | `dry_run=false` sin la compuerta |
| `auth_failed` | API key inválida, revocada o rotada |
| `upstream_error` | Error de red, timeout o respuesta inesperada |

## `home_device_delete`

Borra el dispositivo y sus atributos/capabilities en cascada. Es destructivo: `dry_run=true` por defecto y la descripción recomienda **archivar antes que eliminar**.

### Entrada

| Campo | Tipo | Obligatorio | Descripción |
|---|---|---|---|
| `home_id` | integer | Sí | ID de la vivienda; mayor que `0` |
| `device_id` | integer | Sí | ID del dispositivo; mayor que `0` |
| `dry_run` | boolean | No | `true` por defecto |

### Ejemplo

```json
{"home_id": 3, "device_id": 10, "dry_run": true}
```

### Salida con `dry_run=true`

```json
{
  "status": "planned",
  "dry_run": true,
  "device": {"id": 10, "name": "Luz Sala Demo", "status": "active", "attribute_count": 1, "capability_count": 2}
}
```

### Salida con `dry_run=false`

```json
{"status": "deleted", "dry_run": false, "device_id": 10}
```

### Errores

| Código | Cuándo |
|---|---|
| `invalid_request` | `home_id` o `device_id` no positivos |
| `home_not_found` | La vivienda no existe |
| `device_not_found` | El dispositivo no existe o no pertenece al `home_id` |
| `writes_disabled` | `dry_run=false` sin la compuerta |
| `auth_failed` | API key inválida, revocada o rotada |
| `upstream_error` | Error de red, timeout o respuesta inesperada |

## `home_device_status`

Archiva (`archived`) o restaura (`active`). Archivado conserva todos los datos y lo oculta de la unicidad de activos; restaurar vuelve a validar la unicidad. `dry_run=true` por defecto.

### Entrada

| Campo | Tipo | Obligatorio | Descripción |
|---|---|---|---|
| `home_id` | integer | Sí | ID de la vivienda; mayor que `0` |
| `device_id` | integer | Sí | ID del dispositivo; mayor que `0` |
| `status` | string | Sí | `active` o `archived` |
| `dry_run` | boolean | No | `true` por defecto |

### Ejemplo

```json
{"home_id": 3, "device_id": 10, "status": "archived", "dry_run": true}
```

### Salida

```json
{"status": "planned", "dry_run": true, "device": { }}
```

Con `dry_run=false`, `status` es `archived`, `restored` o `unchanged`, según el estado destino y el estado actual.

### Errores

| Código | Cuándo |
|---|---|
| `invalid_status` | `status` distinto de `active`/`archived` |
| `invalid_request` | IDs no positivos |
| `home_not_found` | La vivienda no existe |
| `device_not_found` | El dispositivo no existe o no pertenece al `home_id` |
| `device_name_taken` / `serial_taken` / `mac_taken` | Al restaurar, otro activo ya usa el nombre/serial/MAC |
| `writes_disabled` | `dry_run=false` sin la compuerta |
| `auth_failed` | API key inválida, revocada o rotada |
| `upstream_error` | Error de red, timeout o respuesta inesperada |

## `home_device_type_create` (P1)

Crea un tipo propio del catálogo. Un nombre/slug ya existente devuelve `type_exists`; el catálogo no se deduplica automáticamente. `dry_run=true` por defecto.

### Entrada

| Campo | Tipo | Obligatorio | Descripción |
|---|---|---|---|
| `name` | string | Sí | 1..80 tras recortar |
| `icon` | string | No | ≤ 40; default `other` |
| `dry_run` | boolean | No | `true` por defecto |

### Ejemplo

```json
{"name": "Purificador de aire", "icon": "other", "dry_run": true}
```

### Salida

```json
{
  "status": "planned",
  "dry_run": true,
  "type": {"id": 17, "slug": "purificador-de-aire", "name": "Purificador de aire", "icon": "other", "is_system": false, "sort_order": 0}
}
```

Con `dry_run=false`, `status=created` y el mismo objeto `type`.

### Errores

| Código | Cuándo |
|---|---|
| `invalid_request` | Nombre vacío o de más de 80, o ícono de más de 40 |
| `type_exists` | El nombre o slug ya existe (HTTP 409) |
| `writes_disabled` | `dry_run=false` sin la compuerta |
| `auth_failed` | API key inválida, revocada o rotada |
| `upstream_error` | Error de red, timeout o respuesta inesperada |

## Errores y hints

| Código | Significado | Hint |
|---|---|---|
| `home_not_found` | La vivienda no existe | Resolvé la vivienda con `entities_search` (`entity=home`) o `homes_get` |
| `device_not_found` | El dispositivo no existe o no pertenece a la vivienda | Verificá `home_id` y el `device_id` con `home_device_list` |
| `invalid_type` | El tipo no existe en el catálogo | Consultá `home_device_type_list` y usá un `type_id` válido |
| `device_name_taken` | Otro dispositivo activo usa el mismo nombre | Localizá el existente con `home_device_list` o corregí con `home_device_update` |
| `serial_taken` | Otro dispositivo activo usa el mismo serial | Localizá el existente con `home_device_list` o corregí con `home_device_update` |
| `mac_taken` | Otro dispositivo activo usa la misma MAC | Localizá el existente con `home_device_list` o corregí con `home_device_update` |
| `invalid_year` | Año fuera de rango | Usá `1900..añoActual+1`; en una edición, `0` limpia el año |
| `invalid_mac` | MAC con formato inválido | Usá `AA:BB:CC:DD:EE:FF` |
| `invalid_host` | Host inválido | Usá IPv4 o un hostname; no se resuelve DNS |
| `invalid_capability` | Capability fuera del vocabulario o `source` inválido | Revisá el vocabulario y usá `template`/`manual` |
| `too_many_attributes` | Más de 30 atributos | Reducí la lista a 30 o menos |
| `invalid_status` | Estado no permitido | Usá `active` o `archived` |
| `type_exists` | El tipo ya existe | Consultá `home_device_type_list` |
| `invalid_request` | Forma o límites inválidos | Revisá IDs, longitudes, enums y `limit` |
| `writes_disabled` | Escritura sin compuerta | `P40LA_MCP_ALLOW_WRITES=true` (y `P40LA_MCP_REMOTE_WRITES=true` en HTTP), o `dry_run=true` |
| `auth_failed` | API key inválida | Rotá o revisá `P40LA_API_KEY` |
| `upstream_error` | Falla de red o del servidor | Reintentá y revisá `/health` |

Los errores de negocio responden con `isError=true` y `{"error", "message", "hint"?}`. Ningún mensaje repite el valor completo de `mac`, `host` ni `serial_number`: informa el campo en conflicto.

## Privacidad

- `home_device_list` usa una **allowlist** y **no devuelve** `notes`, `host` ni `integration_ref`; solo `home_device_get` y las respuestas de escritura del dispositivo afectado los exponen.
- La auditoría del MCP no registra argumentos ni resultados, así que `mac`, `host` y `serial_number` no llegan a `audit.jsonl`.
- `integration_ref`, `notes` y `attributes[].value` son texto libre: **no** son un almacén de credenciales. No pegues tokens, PSK ni contraseñas.
- **Sin red saliente hacia dispositivos**: las tools no abren conexiones, no resuelven DNS y no prueban conectividad; el único destino es `P40LA_BASE_URL`.
- La vista previa de `home_device_delete` informa `attribute_count` y `capability_count` para que la confirmación sea informada.

## Ejemplo de extremo a extremo

```text
1. entities_search  {"entity":"home","query":"Casa Demo"}        → home_id=3
2. home_device_type_list {"query":"luz"}                          → type_id=1 (light)
3. home_device_create {"home_id":3,"name":"Luz Sala Demo","type_id":1,"dry_run":true}
   → status=planned (no escribe)
4. home_device_create {…,"dry_run":false}                         → status=created, device.id=10
5. home_device_get {"home_id":3,"device_id":10}                  → detalle completo
6. home_device_list {"home_id":3,"status":"active"}              → confirma el alta
7. home_device_update {"home_id":3,"device_id":10,"location":"Comedor","dry_run":false}
   → status=updated, changed_fields=["location"]
8. home_device_status {"home_id":3,"device_id":10,"status":"archived","dry_run":false}
   → status=archived
9. home_device_delete {"home_id":3,"device_id":10,"dry_run":false}
   → status=deleted (solo si archivar no alcanza)
```

Todos los nombres, seriales, MAC e IPs son sintéticos (`Casa Demo`, `Luz Sala Demo`, `Proveedor Demo`, `demo-serial-001`, `02:00:00:00:00:01`, `192.0.2.10`, `demo-hub-001`).

## Ver también

- [Tools de entidades](entities.md) — resolver la vivienda con `entities_search`/`homes_get`.
- [Seguridad](../security.md) — compuerta de escritura y datos que viajan al proveedor.
- [Impacto y contrato de tools](impact.md) — manifiesto y contrato congelado.
