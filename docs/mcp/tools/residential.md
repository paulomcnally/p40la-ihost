---
title: "Tools de residenciales y gastos comunes"
sidebar_position: 16
description: "Referencia de residentials_create, residentials_get, residentials_list, residentials_update, residentials_delete, residential_expenses_create, residential_expenses_get, residential_expenses_list, residential_expenses_update y residential_expenses_delete"
---

# Tools de residenciales y gastos comunes

Las diez tools —cuatro de lectura y seis de escritura— operan sobre el módulo `home.residential` (SPEC-180): un **residencial** agrupa N casas y sus **gastos comunes** de un solo pago (reparar el portón, pintar la calle interna, cuotas extraordinarias, limpieza). `residentials_list` y `residentials_get` consultan los residenciales; `residentials_create` y `residentials_update` los dan de alta y los editan; `residentials_delete` los elimina de forma lógica. `residential_expenses_list` y `residential_expenses_get` consultan los gastos; `residential_expenses_create`, `residential_expenses_update` y `residential_expenses_delete` los registran, editan y eliminan.

Una casa pertenece a **lo sumo a un residencial**: se asigna con `residential`/`residential_id` en `homes_create` o `homes_update`, y la lectura del vínculo está en `homes_get` y `entities_search` (ver [entities.md](entities.md)). Un gasto común puede imputarse a **una** casa (`home_id`) o quedar como **general del residencial** (sin `home_id`). Los gastos generales no se suman a las finanzas de ninguna casa; los imputados aparecen en el tab Finanzas de la casa con la categoría `residential` (ver [rental.md](rental.md)). El `residential_id` y el `home_id` son los mismos de la UI (`/homes/{id}`).

Las cuatro tools de lectura son de **solo lectura**: no escriben, no dependen de la compuerta y no requieren permisos adicionales. Las seis de escritura respetan la compuerta `P40LA_MCP_ALLOW_WRITES` (`P40LA_MCP_REMOTE_WRITES` en HTTP). `residentials_create` y `residentials_update` **no** tienen `dry_run`: escriben en una sola llamada. `residentials_delete`, `residential_expenses_create`, `residential_expenses_update` y `residential_expenses_delete` previsualizan con `dry_run=true` por defecto.

El MCP no accede a SQLite: cada tool llama a la API HTTP existente (`/api/residentials`, `/api/residentials/{id}` y `/api/residential-expenses`, `/api/residential-expenses/{id}`). Las tools validan la **forma** de la entrada; las **reglas de dominio** las valida el backend. Las escrituras se envían con origen `mcp` (`X-P40LA-Source`).

## Resumen

| Tool | Tipo | Llamadas HTTP | Qué hace |
|---|---|---|---|
| `residentials_list` | Lectura | 1 `GET` | Lista residenciales activos (default) o todos, con búsqueda por nombre |
| `residentials_get` | Lectura | 1 `GET` | Detalle de un residencial con la cantidad de casas y gastos asociados |
| `residentials_create` | Escritura | 1 `GET` + 1 `POST` | Crea un residencial y verifica duplicados por nombre antes del POST |
| `residentials_update` | Escritura | 1 `GET` + 1 `PUT` | Edita nombre, dirección, notas y estado con merge parcial |
| `residentials_delete` | Escritura | 1 `GET`; +1 `DELETE` si borra | Elimina de forma lógica; `dry_run` por defecto; rechaza si está en uso |
| `residential_expenses_list` | Lectura | 1–2 `GET` | Lista gastos con filtros y totales pagados/pendientes por moneda |
| `residential_expenses_get` | Lectura | 1 `GET` | Detalle de un gasto común |
| `residential_expenses_create` | Escritura | 1–2 `GET`; +1 `POST` si escribe | Crea un gasto de un solo pago, imputado a una casa o general |
| `residential_expenses_update` | Escritura | 1 `GET`; +1 `PUT` si escribe | Edita un gasto con merge parcial; `clear_home` lo hace general |
| `residential_expenses_delete` | Escritura | 1 `GET`; +1 `DELETE` si borra | Elimina de forma lógica; `dry_run` por defecto |

`residentials_update` y `residentials_delete` resuelven el residencial por ID o por nombre; las tools de gastos que reciben `expense_id` leen el gasto actual con un `GET` y, al crear, resuelven el residencial. `residentials_delete` y las tres tools de escritura de gastos solo agregan el `DELETE`/`POST`/`PUT` cuando `dry_run=false` y la compuerta está activa. `residentials_create` y `residentials_update` escriben directamente, sin `dry_run`; `residentials_create` hace un `GET` de la lista para comparar el nombre normalizado antes del `POST`.

## `residentials_list`

Lista los residenciales, con búsqueda opcional por nombre. Solo lectura.

### Entrada

| Campo | Tipo | Obligatorio | Descripción |
|---|---|---|---|
| `active` | boolean | No | `true` (default) devuelve solo los activos; `false` incluye los inactivos |
| `query` | string | No | Búsqueda parcial por nombre, sin distinguir mayúsculas; vacía lista todos |

### Ejemplo

```json
{
  "query": "demo"
}
```

### Salida

```json
{
  "count": 1,
  "items": [
    {
      "id": 4,
      "name": "Residencial Demo",
      "address": "Calle Demo 100",
      "notes": "Acceso por portón demo",
      "active": true,
      "home_count": 2,
      "expense_count": 3
    }
  ]
}
```

### Reglas

- `active=true` (default) filtra los activos; con `active=false` se incluyen los inactivos.
- `home_count` y `expense_count` cuentan casas y gastos **no eliminados**.
- `count` es la cantidad de residenciales devueltos, no el total del sistema.
- `address` y `notes` se omiten cuando están vacíos.

### Errores

| Código | Cuándo |
|---|---|
| `auth_failed` | API key inválida, revocada o rotada |
| `upstream_error` | Error de red, timeout o respuesta del servidor no interpretable |

## `residentials_get`

Devuelve un residencial con la cantidad de casas y gastos asociados. Solo lectura.

### Entrada

| Campo | Tipo | Obligatorio | Descripción |
|---|---|---|---|
| `residential_id` | integer | Sí | ID del residencial; debe ser mayor que `0` |

### Ejemplo

```json
{
  "residential_id": 4
}
```

### Salida

```json
{
  "id": 4,
  "name": "Residencial Demo",
  "address": "Calle Demo 100",
  "notes": "Acceso por portón demo",
  "active": true,
  "home_count": 2,
  "expense_count": 3
}
```

### Reglas

- `home_count` y `expense_count` cuentan solo registros no eliminados.
- Un `residential_id` inexistente devuelve `residential_not_found` (la API responde `404`).
- Un `residential_id` menor o igual a `0` devuelve `invalid_request` sin llamar a la API.

### Errores

| Código | Cuándo |
|---|---|
| `invalid_request` | `residential_id` es `0` o negativo |
| `residential_not_found` | El residencial no existe o fue eliminado |
| `auth_failed` | API key inválida, revocada o rotada |
| `upstream_error` | Error de red, timeout o respuesta del servidor no interpretable |

## `residentials_create`

Crea un residencial. Requiere la compuerta de escritura y **no tiene `dry_run`**.

### Entrada

| Campo | Tipo | Obligatorio | Descripción |
|---|---|---|---|
| `name` | string | Sí | Nombre del residencial |
| `address` | string | No | Dirección |
| `notes` | string | No | Notas |

### Ejemplo

```json
{
  "name": "Residencial Demo",
  "address": "Calle Demo 100",
  "notes": "Acceso por portón demo"
}
```

### Salida

```json
{
  "status": "created",
  "residential": {
    "id": 4,
    "name": "Residencial Demo",
    "address": "Calle Demo 100",
    "notes": "Acceso por portón demo",
    "active": true,
    "home_count": 0,
    "expense_count": 0
  }
}
```

### Reglas

- `name` vacío o solo espacios devuelve `invalid_request`; el máximo es 120 caracteres. `notes` admite hasta 500.
- Antes del `POST`, la tool lista los residenciales y compara el nombre sin distinguir mayúsculas; si ya existe uno con el mismo nombre devuelve `already_exists` y **no** crea nada.
- El residencial nace `active=true` y sin casas ni gastos.
- No es idempotente en sentido estricto: repetir la llamada devuelve `already_exists` en lugar de un segundo alta.

### Errores

| Código | Cuándo |
|---|---|
| `invalid_request` | `name` queda vacío |
| `already_exists` | Ya existe un residencial con el mismo nombre (comparación sin distinguir mayúsculas) |
| `residential_exists` | La API rechazó el alta por nombre duplicado (`409`), por ejemplo en una carrera |
| `writes_disabled` | La compuerta de escritura está apagada; se evalúa antes de validar |
| `api_error` | La API rechazó el alta con un error de negocio propio |
| `auth_failed` | API key inválida, revocada o rotada |
| `upstream_error` | Error de red o respuesta del servidor no interpretable |

## `residentials_update`

Edita un residencial con **merge parcial**: lo que se omite conserva su valor actual. Requiere la compuerta de escritura y **no tiene `dry_run`**.

### Entrada

| Campo | Tipo | Obligatorio | Descripción |
|---|---|---|---|
| `residential_id` | integer | Selector | ID del residencial a editar |
| `residential` | string | Selector | Nombre del residencial a editar |
| `name` | string | No | Nombre nuevo; si se omite, conserva el actual |
| `address` | string | No | Dirección nueva; `""` la limpia |
| `notes` | string | No | Notas nuevas; `""` las limpia |
| `active` | boolean | No | Estado; si se omite, conserva el actual |

Hace falta `residential_id` o `residential`; si vienen ambos, gana `residential_id`. Sin ninguno de los dos, la tool devuelve `invalid_request`.

### Ejemplo

```json
{
  "residential": "Residencial Demo",
  "notes": "Cuota extraordinaria demo"
}
```

### Salida

```json
{
  "status": "updated",
  "residential": {
    "id": 4,
    "name": "Residencial Demo",
    "address": "Calle Demo 100",
    "notes": "Cuota extraordinaria demo",
    "active": true,
    "home_count": 2,
    "expense_count": 3
  }
}
```

### Reglas

- `name` vacío o solo espacios devuelve `invalid_request`; el máximo es 120 caracteres y `notes` admite hasta 500. Para conservar un valor, omitilo.
- Si el nombre nuevo ya pertenece a otro residencial, la API responde `residential_exists` (`409`) y la tool la devuelve como `residential_exists`.
- Desactivar (`active=false`) un residencial con casas o gastos activos devuelve `residential_in_use` (`409`); primero hay que reasignar esos registros.
- Es idempotente: repetir la misma edición deja el residencial en el mismo estado.

### Errores

| Código | Cuándo |
|---|---|
| `invalid_request` | Falta `residential_id`/`residential` o `name` queda vacío |
| `not_found` | La referencia por nombre no coincide con ningún residencial |
| `residential_not_found` | El `residential_id` no existe |
| `residential_exists` | El `name` nuevo ya pertenece a otro residencial (`409`) |
| `residential_in_use` | Se intenta desactivar con casas o gastos asociados (`409`) |
| `writes_disabled` | La compuerta de escritura está apagada |
| `api_error` | La API rechazó la edición con un error de negocio propio |
| `auth_failed` | API key inválida, revocada o rotada |
| `upstream_error` | Error de red o respuesta del servidor no interpretable |

## `residentials_delete`

Elimina **lógicamente** un residencial. Tiene `dry_run=true` por defecto.

### Entrada

| Campo | Tipo | Obligatorio | Descripción |
|---|---|---|---|
| `residential_id` | integer | Selector | ID del residencial |
| `residential` | string | Selector | Nombre del residencial |
| `dry_run` | boolean | No | `true` por defecto: previsualiza sin escribir |

Hace falta `residential_id` o `residential`.

### Ejemplo: previsualizar

```json
{
  "residential_id": 4
}
```

### Salida con `dry_run`

```json
{
  "status": "planned",
  "dry_run": true,
  "residential": {
    "id": 4,
    "name": "Residencial Demo",
    "address": "Calle Demo 100",
    "active": true,
    "home_count": 2,
    "expense_count": 3
  },
  "hint": "Repetí con dry_run=false para eliminar. La API rechaza si tiene casas o gastos."
}
```

### Salida con escritura

```json
{
  "status": "deleted",
  "dry_run": false,
  "residential_id": 4
}
```

### Reglas

- `dry_run=true` (default) no llama al `DELETE`: devuelve el residencial y `status: "planned"`.
- Con `dry_run=false` y la compuerta activa ejecuta el borrado lógico y devuelve `status: "deleted"`.
- Si el residencial tiene casas o gastos no eliminados, la API responde `residential_in_use` (`409`) y no se borra nada.
- **No es idempotente**: repetir el borrado devuelve `not_found` o `residential_not_found`.

### Errores

| Código | Cuándo |
|---|---|
| `invalid_request` | Falta `residential_id`/`residential` |
| `not_found` | La referencia por nombre no existe |
| `residential_not_found` | El `residential_id` no existe o ya fue eliminado |
| `residential_in_use` | Tiene casas o gastos asociados (`409`) |
| `writes_disabled` | `dry_run=false` sin la compuerta de escritura |
| `api_error` | La API rechazó la operación con un error de negocio propio |
| `auth_failed` | API key inválida, revocada o rotada |
| `upstream_error` | Error de red o respuesta del servidor no interpretable |

## `residential_expenses_list`

Lista los gastos comunes y devuelve los totales pagados y pendientes **por moneda**. Solo lectura.

### Entrada

| Campo | Tipo | Obligatorio | Descripción |
|---|---|---|---|
| `residential_id` | integer | No | ID del residencial |
| `residential` | string | No | Nombre del residencial; se resuelve antes de listar |
| `home_id` | integer | No | Solo los gastos imputados a esa casa |
| `year` | integer | No | Año `YYYY` de `expense_date` |
| `kind` | string | No | `maintenance`, `security`, `cleaning`, `fee` u `other` |
| `paid` | boolean | No | `true` filtra pagados; `false`, pendientes |

Los filtros se combinan con AND. Sin `residential_id`/`residential` se listan los gastos de todos los residenciales.

### Ejemplo

```json
{
  "residential_id": 4,
  "year": 2026,
  "kind": "maintenance"
}
```

### Salida

```json
{
  "items": [
    {
      "id": 10,
      "residential_id": 4,
      "home_id": 7,
      "home_name": "Casa Demo",
      "concept": "Reparación de portón demo",
      "kind": "maintenance",
      "amount": 1000,
      "currency_id": 1,
      "currency_code": "NIO",
      "expense_date": "2026-11-15",
      "paid": true,
      "paid_at": "2026-11-16T10:00:00Z"
    },
    {
      "id": 11,
      "residential_id": 4,
      "home_id": null,
      "concept": "Limpieza de áreas comunes demo",
      "kind": "cleaning",
      "amount": 500,
      "currency_id": 1,
      "currency_code": "NIO",
      "expense_date": "2026-11-20",
      "paid": false
    }
  ],
  "totals": {
    "paid": [
      {
        "currency": "NIO",
        "amount": 1000
      }
    ],
    "pending": [
      {
        "currency": "NIO",
        "amount": 500
      }
    ]
  }
}
```

### Reglas

- Un gasto sin `home_id` es **general del residencial**: `home_id` viene `null` y `home_name` no aparece.
- `paid_at` aparece solo en gastos pagados; `notes` se omite cuando está vacío.
- `totals.paid` y `totals.pending` son pares `currency` + `amount`; **nunca** se suman monedas distintas y se omiten los importes en cero.
- `kind` fuera de la lista devuelve `invalid_request` sin llamar a la API.
- `year` sin `residential_id` filtra por año en todos los residenciales.
- Un `residential` por nombre inexistente devuelve `not_found`; un `residential_id` inexistente, `residential_not_found`.
- No hay paginación: el endpoint devuelve el conjunto filtrado completo.

### Errores

| Código | Cuándo |
|---|---|
| `invalid_request` | `kind` fuera de `maintenance`, `security`, `cleaning`, `fee` u `other` |
| `not_found` | El `residential` por nombre no existe |
| `residential_not_found` | El `residential_id` no existe |
| `auth_failed` | API key inválida, revocada o rotada |
| `upstream_error` | Error de red, timeout o respuesta del servidor no interpretable |

## `residential_expenses_get`

Devuelve un gasto común por ID. Solo lectura.

### Entrada

| Campo | Tipo | Obligatorio | Descripción |
|---|---|---|---|
| `expense_id` | integer | Sí | ID del gasto; debe ser mayor que `0` |

### Ejemplo

```json
{
  "expense_id": 10
}
```

### Salida

```json
{
  "id": 10,
  "residential_id": 4,
  "home_id": 7,
  "home_name": "Casa Demo",
  "concept": "Reparación de portón demo",
  "kind": "maintenance",
  "amount": 1000,
  "currency_id": 1,
  "currency_code": "NIO",
  "expense_date": "2026-11-15",
  "paid": true,
  "paid_at": "2026-11-16T10:00:00Z"
}
```

### Reglas

- Un `expense_id` inexistente devuelve `residential_expense_not_found` (la API responde `404`).
- Un `expense_id` menor o igual a `0` devuelve `invalid_request` sin llamar a la API.

### Errores

| Código | Cuándo |
|---|---|
| `invalid_request` | `expense_id` es `0` o negativo |
| `residential_expense_not_found` | El gasto no existe o fue eliminado |
| `auth_failed` | API key inválida, revocada o rotada |
| `upstream_error` | Error de red, timeout o respuesta del servidor no interpretable |

## `residential_expenses_create`

Crea un gasto común de **un solo pago**. Tiene `dry_run=true` por defecto.

### Entrada

| Campo | Tipo | Obligatorio | Descripción |
|---|---|---|---|
| `residential_id` | integer | Selector | ID del residencial |
| `residential` | string | Selector | Nombre del residencial; se resuelve antes de crear |
| `concept` | string | Sí | Concepto del gasto |
| `amount` | number | Sí | Monto mayor que `0` |
| `currency_id` | integer | Sí | ID de la moneda |
| `expense_date` | string `YYYY-MM-DD` | Sí | Fecha del gasto |
| `kind` | string | No | `maintenance`, `security`, `cleaning`, `fee` u `other` (default `other`) |
| `home_id` | integer | No | Casa que asume el gasto; omitido = general del residencial |
| `paid` | boolean | No | Default `false`; con `true` el backend registra `paid_at` |
| `notes` | string | No | Notas |
| `dry_run` | boolean | No | `true` por defecto: previsualiza sin escribir |

Hace falta `residential_id` o `residential`. El gasto **no** acepta moneda por código: se envía `currency_id` y no hay resolución por nombre en esta tool (a diferencia de `services_create`).

### Ejemplo

```json
{
  "residential": "Residencial Demo",
  "concept": "Reparación de portón demo",
  "kind": "maintenance",
  "amount": 1000,
  "currency_id": 1,
  "expense_date": "2026-11-15",
  "home_id": 7,
  "paid": false,
  "notes": "Trabajo demo"
}
```

### Salida con `dry_run`

```json
{
  "status": "planned",
  "dry_run": true,
  "residential": {
    "id": 4,
    "name": "Residencial Demo",
    "active": true,
    "home_count": 2,
    "expense_count": 3
  },
  "planned": {
    "residential_id": 4,
    "home_id": 7,
    "concept": "Reparación de portón demo",
    "kind": "maintenance",
    "amount": 1000,
    "currency_id": 1,
    "expense_date": "2026-11-15",
    "paid": false,
    "notes": "Trabajo demo"
  }
}
```

### Salida con escritura

```json
{
  "status": "created",
  "dry_run": false,
  "expense": {
    "id": 12,
    "residential_id": 4,
    "home_id": 7,
    "home_name": "Casa Demo",
    "concept": "Reparación de portón demo",
    "kind": "maintenance",
    "amount": 1000,
    "currency_id": 1,
    "currency_code": "NIO",
    "expense_date": "2026-11-15",
    "paid": false,
    "notes": "Trabajo demo"
  }
}
```

### Reglas

- `concept` vacío, `amount` menor o igual a `0`, `currency_id` inválido o `expense_date` sin formato `YYYY-MM-DD` devuelven `invalid_request` sin escribir. `concept` admite hasta 200 caracteres y `notes` hasta 500.
- `kind` se normaliza a minúsculas y, si se omite, se envía `other`.
- Si se envía `home_id`, la casa debe existir y **pertenecer al residencial**; si no, la API responde `home_not_in_residential` (`422`). Una casa inexistente devuelve `home_not_found`.
- Sin `home_id` el gasto es general del residencial y no se imputa a ninguna casa.
- `paid=true` registra `paid_at` con la fecha de pago del backend.
- En `dry_run` la tool igual resuelve el residencial (una llamada `GET`), pero no crea nada; el `planned` muestra el cuerpo que se enviaría.
- No es idempotente: repetir con `dry_run=false` crea otro gasto.

### Errores

| Código | Cuándo |
|---|---|
| `invalid_request` | Falta el residencial, `concept` vacío, `amount` ≤ `0`, `currency_id` inválido, fecha mal formada o `kind` fuera de la lista |
| `not_found` | El `residential` por nombre no existe |
| `residential_not_found` | El `residential_id` no existe |
| `residential_expense_invalid` | La API rechaza concepto, monto o fecha (`422`) |
| `home_not_found` | La casa indicada en `home_id` no existe (`404`) |
| `home_not_in_residential` | La casa no pertenece al residencial (`422`) |
| `currency_not_found` | La moneda no existe (`404`) |
| `writes_disabled` | `dry_run=false` sin la compuerta de escritura |
| `api_error` | La API rechazó el alta con un error de negocio propio |
| `auth_failed` | API key inválida, revocada o rotada |
| `upstream_error` | Error de red o respuesta del servidor no interpretable |

## `residential_expenses_update`

Edita un gasto común con **merge parcial**: lo omitido conserva su valor. Tiene `dry_run=true` por defecto. No permite mover el gasto a otro residencial.

### Entrada

| Campo | Tipo | Obligatorio | Descripción |
|---|---|---|---|
| `expense_id` | integer | Sí | ID del gasto a editar |
| `concept` | string | No | Concepto nuevo |
| `kind` | string | No | Tipo nuevo |
| `amount` | number | No | Monto nuevo, mayor que `0` |
| `currency_id` | integer | No | Moneda nueva |
| `expense_date` | string `YYYY-MM-DD` | No | Fecha nueva |
| `home_id` | integer | No | Reasigna la casa; si se omite, conserva la actual |
| `clear_home` | boolean | No | `true` desasigna la casa y deja el gasto como general |
| `paid` | boolean | No | `true` marca pagado y fija `paid_at`; `false` lo limpia |
| `notes` | string | No | Notas nuevas |
| `dry_run` | boolean | No | `true` por defecto: previsualiza sin escribir |

### Ejemplo: marcar pagado

```json
{
  "expense_id": 12,
  "paid": true
}
```

### Salida con `dry_run`

```json
{
  "status": "planned",
  "dry_run": true,
  "current": {
    "id": 12,
    "residential_id": 4,
    "home_id": 7,
    "home_name": "Casa Demo",
    "concept": "Reparación de portón demo",
    "kind": "maintenance",
    "amount": 1000,
    "currency_id": 1,
    "currency_code": "NIO",
    "expense_date": "2026-11-15",
    "paid": false
  },
  "planned": {
    "paid": true
  }
}
```

### Salida con escritura

```json
{
  "status": "updated",
  "dry_run": false,
  "expense": {
    "id": 12,
    "residential_id": 4,
    "home_id": 7,
    "home_name": "Casa Demo",
    "concept": "Reparación de portón demo",
    "kind": "maintenance",
    "amount": 1000,
    "currency_id": 1,
    "currency_code": "NIO",
    "expense_date": "2026-11-15",
    "paid": true,
    "paid_at": "2026-11-16T10:00:00Z"
  }
}
```

### Reglas

- El `residential_id` **no** se puede cambiar desde el update; para mover el gasto hay que eliminarlo y crearlo en otro residencial.
- `home_id` reasigna la casa y debe pertenecer al residencial del gasto; si no, `home_not_in_residential`. `clear_home=true` la desasigna y `home_id` ausente la conserva.
- `paid=true` fija `paid_at`; `paid=false` lo vuelve a `NULL`.
- `amount` ≤ `0`, `concept` vacío, `kind` fuera de la lista o `expense_date` mal formada devuelven `invalid_request` sin escribir; `concept` admite hasta 200 caracteres y `notes` hasta 500.
- Es idempotente: repetir la misma edición deja el gasto en el mismo estado.

### Errores

| Código | Cuándo |
|---|---|
| `invalid_request` | `expense_id` inválido, `amount` ≤ `0`, `kind` fuera de la lista o fecha mal formada |
| `residential_expense_not_found` | El gasto no existe |
| `home_not_found` | La casa indicada no existe (`404`) |
| `home_not_in_residential` | La casa no pertenece al residencial del gasto (`422`) |
| `currency_not_found` | La moneda no existe (`404`) |
| `writes_disabled` | `dry_run=false` sin la compuerta de escritura |
| `api_error` | La API rechazó la edición con un error de negocio propio |
| `auth_failed` | API key inválida, revocada o rotada |
| `upstream_error` | Error de red o respuesta del servidor no interpretable |

## `residential_expenses_delete`

Elimina **lógicamente** un gasto común. Tiene `dry_run=true` por defecto.

### Entrada

| Campo | Tipo | Obligatorio | Descripción |
|---|---|---|---|
| `expense_id` | integer | Sí | ID del gasto a eliminar |
| `dry_run` | boolean | No | `true` por defecto: previsualiza sin escribir |

### Ejemplo: previsualizar

```json
{
  "expense_id": 12
}
```

### Salida con `dry_run`

```json
{
  "status": "planned",
  "dry_run": true,
  "expense": {
    "id": 12,
    "residential_id": 4,
    "concept": "Reparación de portón demo",
    "kind": "maintenance",
    "amount": 1000,
    "currency_id": 1,
    "currency_code": "NIO",
    "expense_date": "2026-11-15",
    "paid": true,
    "paid_at": "2026-11-16T10:00:00Z"
  },
  "hint": "Repetí con dry_run=false para eliminar."
}
```

### Salida con escritura

```json
{
  "status": "deleted",
  "dry_run": false,
  "expense_id": 12
}
```

### Reglas

- `dry_run=true` (default) no llama al `DELETE`: devuelve el gasto y `status: "planned"`.
- Con `dry_run=false` y la compuerta activa hace el borrado lógico y devuelve `status: "deleted"`.
- **No es idempotente**: repetir el borrado devuelve `residential_expense_not_found`.

### Errores

| Código | Cuándo |
|---|---|
| `invalid_request` | `expense_id` es `0` o negativo |
| `residential_expense_not_found` | El gasto no existe o ya fue eliminado |
| `writes_disabled` | `dry_run=false` sin la compuerta de escritura |
| `api_error` | La API rechazó la operación con un error de negocio propio |
| `auth_failed` | API key inválida, revocada o rotada |
| `upstream_error` | Error de red o respuesta del servidor no interpretable |

## Servicios recurrentes del residencial

Un servicio recurrente de una casa con residencial puede marcarse como **gasto común del residencial** (`services.residential_id`, P1). El servicio sigue viviendo en Servicios —con su motor de facturas, ciclos y generación automática— y se muestra también en el tab Gastos comunes; **no** se duplica como `residential_expense`.

- Se marca en `services_create`/`services_update` con `residential` o `residential_id`, solo con `scope=home`. El residencial debe ser el **mismo de la casa**; si no coincide, la API responde `residential_mismatch`.
- `services_update` acepta `clear_residential=true` para quitar la etiqueta.
- `services_get` y `entities_search` devuelven `residential_id` en los servicios; las casas devuelven `residential_id` y `residential_name`.
- El endpoint `GET /api/residentials/{id}/services` lista los servicios etiquetados de un residencial, pero **no está expuesto por MCP**: usá `services_get` o `entities_search` para consultarlos.

## Finanzas de la casa

El tab Finanzas de la casa (`GET /api/rental/portfolio/homes/{id}/finances`) suma los gastos comunes **imputados a esa casa** con el breakdown `kind: "residential"` y los items `type: "residential"`. Los gastos generales del residencial no se suman a ninguna casa.

Ese endpoint **no está expuesto por MCP**. `rental_portfolio_summary` no cambia de contrato: su resumen no incorpora gastos comunes en esta fase (ver [rental.md](rental.md)).

## Errores comunes

Todos los errores devuelven `isError=true` y un objeto `{error, message, hint?}`. Además de los errores propios de cada tool:

| Código | Cuándo |
|---|---|
| `writes_disabled` | La compuerta de escritura está apagada; se evalúa antes de validar la entrada |
| `auth_failed` | API key inválida, revocada o rotada |
| `upstream_error` | Error de red, timeout o respuesta del servidor no interpretable |

Los errores de negocio del backend conservan su código (`residential_exists`, `residential_in_use`, `residential_not_found`, `residential_expense_not_found`, `home_not_found`, `home_not_in_residential`, `residential_invalid`, `residential_expense_invalid`, `currency_not_found`), de modo que el agente puede reaccionar sin adivinar.

## Notas de iHost

- El módulo `home.residential` no mantiene **estado en proceso**: cada tool es una llamada HTTP y el cálculo se hace on-demand.
- No agrega **dependencias nuevas** ni jobs, cron o llamadas de red salientes: usa `net/http`, `database/sql` y el frontend existente.
- Los listados se resuelven con índices por `(residential_id, expense_date)` y `(home_id, expense_date)`; el volumen esperado es de decenas a cientos de filas por año.
- Las migraciones son aditivas (`residentials`, `residential_expenses` y `services.residential_id` nullable), así que las casas existentes quedan sin residencial y el tab no aparece.
- Igual que el resto del MCP, el binario corre **fuera** del iHost cuando se usa desde un agente; el servidor solo expone la API HTTP.

## Flujo recomendado para un agente

1. Buscar el residencial con `residentials_list` o `entities_search` (`entity=residential`); si no existe, crearlo con `residentials_create` después de la confirmación del usuario.
2. Asignar la casa con `homes_update` (`residential`/`residential_id`) o crearla con `homes_create`.
3. Para un gasto puntual: `residential_expenses_create` con `dry_run=true` (default), mostrar el `planned`, y repetir con `dry_run=false` tras la confirmación.
4. Para consultar: `residential_expenses_list` con `residential_id`, `year` y, si aplica, `home_id`; reportar los totales **por moneda**.
5. Para marcar pagado o reasignar: `residential_expenses_update` con `paid: true` o `home_id`/`clear_home`, previsualizando primero.
6. Para eliminar: `residential_expenses_delete` o `residentials_delete` con `dry_run=true`, mostrar el registro y recién entonces repetir con `dry_run=false`.
7. Si llega `residential_in_use`, no forzar el borrado: reasignar o eliminar primero las casas y gastos asociados.
