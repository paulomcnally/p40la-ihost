---
title: "Tools de entidades"
sidebar_label: "Tools de entidades"
sidebar_position: 3
description: "Referencia de entities_search, services_get, homes_create, homes_update, homes_get, homes_delete, institutions_create, institutions_update, institutions_delete, banks_create, services_create, services_update y services_delete"
---

# Tools de entidades

Las cuatro tools de alta crean entidades base del sistema: hogares, instituciones, bancos y servicios. Todas **escriben**, comprueban duplicados antes del POST y no tienen `dry_run`: se ejecutan en una sola llamada y dependen de la compuerta de escritura.

`homes_update`, `institutions_update` y `services_update` completan el paquete con la **edición** de entidades existentes: hacen merge parcial, conservan lo omitido y dependen de la misma compuerta. `homes_delete`, `institutions_delete` y `services_delete` agregan el **borrado** con `dry_run=true` por defecto; al confirmar con `false` también exigen la compuerta. Las ediciones de hogares, servicios e instituciones no tienen `dry_run`.

`entities_search` es la contraparte de **solo lectura**: busca esas mismas entidades por nombre y devuelve sus IDs para usarlos en las tools de alta, en `homes_update` o en las de facturas.

`services_get` completa esa lectura con el **detalle** de un servicio: configuración de facturación, vigencia, contrato y último estado de factura, sin escribir nada. `homes_get` hace lo mismo con una casa: devuelve sus datos y el residencial al que pertenece.

Desde SPEC-180 un hogar puede pertenecer a un **residencial** (agrupación de casas con áreas comunes). El vínculo se asigna con `residential`/`residential_id` en `homes_create`/`homes_update`, se lee en `homes_get` y `entities_search`, y se borra con `homes_delete`. El CRUD de residenciales y sus gastos comunes vive en [residential.md](residential.md).

Un servicio tiene un **único destino**: una casa (`scope=home`, con `home_id`) o un vehículo (`scope=auto`, con `auto_id`). En un servicio de auto, `home_id` es `null`; en uno de casa, `auto_id` no aplica. Las instituciones, en cambio, declaran visibilidad con `scope=home|auto|both`.

## `entities_search`

Busca servicios, hogares, bancos, instituciones y residenciales por nombre y devuelve los candidatos con su `id` y el contexto necesario para desambiguarlos. **No distingue mayúsculas ni acentos** y ordena los resultados por calidad de coincidencia.

Es una tool de **solo lectura**: no requiere `P40LA_MCP_ALLOW_WRITES` ni `P40LA_MCP_REMOTE_WRITES`, no crea ni modifica nada y está disponible en stdio y HTTP.

### Entrada

| Campo | Tipo | Obligatorio | Descripción |
|---|---|---|---|
| `entity` | string | Sí | `service`, `home`, `bank`, `institution` o `residential` |
| `query` | string | No | Texto a buscar por nombre, hasta 100 caracteres. Vacío lista las primeras entidades |
| `home` | string | No | Solo para `service`: nombre del hogar para filtrar |
| `home_id` | integer | No | Solo para `service`: ID del hogar; gana sobre `home` |
| `scope` | string | No | Solo para `service` o `institution`: filtra por ámbito `home` o `auto` |
| `limit` | integer | No | Máximo de resultados, `1..50`; default `10` |

`home` y `home_id` solo aplican a `service` y se ignoran en las demás entidades. Si vienen ambos, gana `home_id`. `home` se resuelve por nombre exacto normalizado; si no existe devuelve `not_found` y si hay más de un hogar con ese nombre devuelve `ambiguous_reference` con los candidatos en el `hint`.

`scope` solo se admite con `entity=service` o `entity=institution`; en las demás entidades devuelve `invalid_request`. En servicios el filtro es exacto (`home` o `auto`); en instituciones incluye las visibles para ese ámbito y también las `both`.

Con `entity=residential` se buscan los residenciales por nombre; se devuelven activos e inactivos con su `address` y `active`, y sirve para obtener el `residential_id` que usan `homes_create`/`homes_update`, `services_create`/`services_update` o las tools de [residential.md](residential.md).

### Coincidencias y orden

- La comparación normaliza mayúsculas, acentos (`á` → `a`, `ñ` → `n`) y espacios al inicio y al final.
- Puntaje: **exacto** (`0`) → **prefijo** (`1`) → **contenido** (`2`). Sin `query`, todas las entidades se consideran con puntaje `3`.
- Se ordena por puntaje ascendente; en empate, por nombre normalizado y luego por `id`.
- Los bancos también coinciden por `short_code`; se conserva el mejor puntaje entre nombre y código.

### Salida

```json
{
  "entity": "home",
  "query": "demo",
  "count": 1,
  "total": 1,
  "truncated": false,
  "items": [
    {
      "id": 7,
      "name": "Hogar Demo",
      "address": "Calle Demo 123",
      "usage": "rental",
      "residential_id": 4,
      "residential_name": "Residencial Demo"
    }
  ]
}
```

| Campo | Descripción |
|---|---|
| `entity` | Entidad buscada, normalizada a minúsculas |
| `query` | Texto buscado, ya recortado (`""` si se listó sin filtro) |
| `count` | Cantidad de items devueltos |
| `total` | Total de coincidencias encontradas |
| `truncated` | `true` cuando `total` supera `limit` |
| `items` | Candidatos, con los campos de la entidad |
| `hint` | Solo aparece cuando `total` es `0`; explica cómo seguir |

Campos por entidad (los opcionales se omiten cuando están vacíos):

| `entity` | Campos de cada item |
|---|---|
| `home` | `id`, `name`, `address`, `usage`, `residential_id`, `residential_name` |
| `service` | `id`, `name`, `scope`, `home_id`, `auto_id`, `institution`, `currency_id`, `frequency`, `suggested_amount`, `active`, `residential_id` |
| `bank` | `id`, `name`, `short_code`, `country`, `active` |
| `institution` | `id`, `name`, `category_id`, `scope` |
| `residential` | `id`, `name`, `address`, `active` |

En servicios, `home_id` es **nullable**: un servicio de auto devuelve `home_id: null` y su destino es `auto_id`; un servicio de casa omite `auto_id`. En instituciones, `scope` es `home`, `auto` o `both`.

En hogares, `residential_id` y `residential_name` aparecen solo cuando la casa tiene residencial. En servicios, `residential_id` aparece cuando el servicio recurrente está etiquetado como gasto común del residencial (SPEC-180, P1).

Sin coincidencias **no es un error**: la tool devuelve `count: 0`, `items: []` y un `hint`, con `isError=false`.

La tool nunca elige una entidad por su cuenta: devuelve todos los candidatos con contexto (`scope`, `home_id`, `auto_id`, `short_code`) para que el agente los muestre y el usuario desambigüe.

### Ejemplo: servicios de un hogar

```json
{
  "entity": "service",
  "query": "internet",
  "home": "Hogar Demo",
  "limit": 5
}
```

```json
{
  "entity": "service",
  "query": "internet",
  "count": 1,
  "total": 1,
  "truncated": false,
  "items": [
    {
      "id": 12,
      "name": "Internet Demo",
      "scope": "home",
      "home_id": 7,
      "institution": "Proveedor Demo",
      "currency_id": 1,
      "frequency": "monthly",
      "suggested_amount": 1000.00,
      "active": true
    }
  ]
}
```

En el ejemplo, `currency_id: 1` corresponde a la moneda `NIO`. Sin `query` y con `home_id: 7`, la misma búsqueda listaría los primeros servicios del hogar, por ejemplo `Internet Demo` y `Servicio Demo`.

### Ejemplo: servicios de un auto

```json
{
  "entity": "service",
  "query": "seguro",
  "scope": "auto"
}
```

```json
{
  "entity": "service",
  "query": "seguro",
  "count": 1,
  "total": 1,
  "truncated": false,
  "items": [
    {
      "id": 14,
      "name": "Seguro Demo",
      "scope": "auto",
      "home_id": null,
      "auto_id": 1,
      "institution": "Aseguradora Demo",
      "currency_id": 1,
      "frequency": "yearly",
      "suggested_amount": 320.00,
      "active": true
    }
  ]
}
```

El item devuelve `home_id: null` porque el destino es el vehículo `auto_id: 1` (`Toyota Demo Hilux Demo`, placa `DEMO-001`).

### Ejemplo: instituciones visibles para autos

```json
{
  "entity": "institution",
  "query": "demo",
  "scope": "auto"
}
```

```json
{
  "entity": "institution",
  "query": "demo",
  "count": 2,
  "total": 2,
  "truncated": false,
  "items": [
    {
      "id": 9,
      "name": "Aseguradora Demo",
      "category_id": 3,
      "scope": "auto"
    },
    {
      "id": 4,
      "name": "Proveedor Demo",
      "category_id": 3,
      "scope": "both"
    }
  ]
}
```

Con `scope: "auto"` se devuelven las instituciones `auto` y también las `both`; una institución `home` no aparece.

### Ejemplo: residencial

```json
{
  "entity": "residential",
  "query": "demo"
}
```

```json
{
  "entity": "residential",
  "query": "demo",
  "count": 1,
  "total": 1,
  "truncated": false,
  "items": [
    {
      "id": 4,
      "name": "Residencial Demo",
      "address": "Calle Demo 100",
      "active": true
    }
  ]
}
```

### Ejemplo: banco por código corto

```json
{
  "entity": "bank",
  "query": "DEMO"
}
```

```json
{
  "entity": "bank",
  "query": "DEMO",
  "count": 1,
  "total": 1,
  "truncated": false,
  "items": [
    {
      "id": 2,
      "name": "Banco Demo",
      "short_code": "DEMO",
      "country": "NI",
      "active": true
    }
  ]
}
```

### Ejemplo: sin coincidencias

```json
{
  "entity": "home",
  "query": "zzz"
}
```

```json
{
  "entity": "home",
  "query": "zzz",
  "count": 0,
  "total": 0,
  "truncated": false,
  "items": [],
  "hint": "No se encontraron coincidencias. Probá con otro término o sin query para listar."
}
```

### Errores

| Código | Cuándo |
|---|---|
| `invalid_value` | `entity` fuera de `service`, `home`, `bank`, `institution` o `residential`; `scope` distinto de `home` o `auto`; o `limit` fuera de `1..50` |
| `invalid_request` | `query` supera los 100 caracteres, o se envía `scope` con una entidad distinta de `service` o `institution` |
| `not_found` | El filtro `home` no coincide con ningún hogar; el `hint` lista hasta 10 opciones `id=nombre` |
| `ambiguous_reference` | El filtro `home` coincide con más de un hogar; el `hint` trae los candidatos y hay que usar `home_id` |
| `api_error` | La API rechazó la consulta con un error de negocio propio |
| `upstream_error` | Error de red o respuesta del servidor no interpretable |

`entities_search` nunca devuelve `writes_disabled`: no escribe y no consulta la compuerta.

### Flujo recomendado: buscar → elegir ID → operar

1. Llamar `entities_search` con `entity` y `query`; para servicios, agregar `scope` y, si se conoce el destino de casa, `home` o `home_id`.
2. Si `count` es `0`, probar otro término o repetir sin `query` para listar. No es un error: usar el `hint`.
3. Si hay varios candidatos, mostrarlos al usuario con su contexto (`scope`, `home_id`, `auto_id`, `short_code`) y pedir que elija.
4. Usar el `id` elegido en `bills_list`, `bills_generate` o `bills_pay`, en `homes_update` o en las tools de alta (`services_create`, `institutions_create`, etc.).
5. Si `truncated` es `true`, subir `limit` o afinar `query` antes de concluir que no existe la entidad.

## Requisitos comunes

Estos requisitos aplican a las tools de escritura: las cuatro de alta (`homes_create`, `institutions_create`, `banks_create`, `services_create`), las ediciones (`homes_update`, `institutions_update`, `services_update`) y los borrados (`homes_delete`, `institutions_delete`, `services_delete`). `entities_search`, `services_get` y `homes_get` son de solo lectura y no dependen de ellos.

### Compuerta de escritura

La compuerta se evalúa **antes** de validar la entrada. Sin ella, la tool devuelve `writes_disabled` y no llama a la API. El hint cubre altas, ediciones y borrados: «Definí P40LA_MCP_ALLOW_WRITES=true para ejecutar cambios.»

| Transporte | Requisito |
|---|---|
| stdio | `P40LA_MCP_ALLOW_WRITES=true` |
| HTTP | `P40LA_MCP_ALLOW_WRITES=true` **y** `P40LA_MCP_REMOTE_WRITES=true` |

### Resolución por nombre o ID

Las tools de alta y edición aceptan referencias por nombre o por ID donde aplica. La comparación ignora mayúsculas, acentos y espacios sobrantes.

- **Hogar** (`services_create`/`services_update`, solo `scope=home`): en el alta se exige exactamente uno de `home`/`home_id`; en la edición ambos son opcionales, si vienen ambos gana `home_id` y lo omitido conserva el hogar actual.
- **Residencial** (`homes_create`/`homes_update` y `services_create`/`services_update`): `residential` o `residential_id`; si vienen ambos, gana el ID. En `homes_update`, `clear_residential=true` desasocia. En servicios, solo aplica a `scope=home` y debe coincidir con el residencial de la casa.
- **Vehículo** (`services_create`/`services_update`, solo `scope=auto`): en el alta se exige exactamente uno de `auto`/`auto_id`; en la edición ambos son opcionales, si vienen ambos gana `auto_id` y lo omitido conserva el vehículo actual. `auto` acepta la placa (`DEMO-001`) o `Marca Modelo` (`Toyota Demo Hilux Demo`).
- **Moneda** (`services_create`/`services_update`): en el alta se exige exactamente uno de `currency`/`currency_id`; en la edición ambos son opcionales, si vienen ambos gana `currency_id` y lo omitido conserva la moneda actual.
- **Hogar** (`homes_update`): `home` o `home_id`; si vienen ambos, gana el ID. Sin ninguno de los dos devuelve `invalid_request`.
- **Institución** (`services_create`/`services_update`): `institution` o `institution_id`; si vienen ambos, gana el ID. En `services_update`, si se omite, conserva la institución actual.
- **Categoría** (`institutions_create`/`institutions_update`): `category` acepta clave o nombre; si viene `category_id`, gana el ID. En `institutions_update`, si se omite, conserva la categoría actual.
- Si la referencia por nombre no existe: `not_found`, con un `hint` de hasta 10 opciones en formato `id=nombre` (moneda usa `id=código`, categoría `id=clave` y auto usa `id=Marca Modelo (placa)`).
- Si más de una entidad coincide: `ambiguous_reference`, con los candidatos en el `hint`. La solución es repetir con el `*_id` (`home_id`, `auto_id`, `currency_id`, `institution_id` o `category_id`).

### Edición parcial

Las tres ediciones hacen merge parcial: la tool obtiene el registro actual y completa con esos valores los campos omitidos antes de enviar el `PUT`, así que el agente solo envía lo que cambia.

- `homes_update` completa `name`, `address`, `usage` y `residential_id`.
- `institutions_update` completa `name`, `category_id` y `scope`.
- `services_update` completa el destino, el residencial, la moneda, la institución y todos los campos de facturación y vigencia.

Ninguna de las tres tiene `dry_run`: resuelven la entidad, validan la entrada y escriben en una sola llamada después de la compuerta.

### Borrado con `dry_run`

`homes_delete`, `services_delete` e `institutions_delete` previsualizan con `dry_run=true` (default), que devuelve `status: "planned"` con el registro completo. Con `dry_run=false` y la compuerta activa ejecutan el borrado y devuelven `status: "deleted"`.

- `homes_delete` es un **borrado lógico**: marca la casa como eliminada y no borra sus servicios ni su historial.
- `services_delete` es un **borrado lógico**: marca el servicio como eliminado y no borra sus facturas.
- `institutions_delete` es un **borrado físico**: la API lo rechaza si la institución tiene registros asociados (servicios, deudas, etc.). La previsualización permite revisar la institución antes de confirmar.

### Duplicados

Las tools de alta comparan siempre el nombre normalizado. `homes_update` solo compara cuando el `name` cambia: si el nombre nuevo pertenece a otro hogar, devuelve `already_exists` con el `id` y `name` del existente y **no** ejecuta el PUT. Cambiar solo mayúsculas o acentos del mismo nombre no se considera duplicado.

Cada tool de alta hace un GET de la lista correspondiente y compara el nombre normalizado:

- Hogares, instituciones y bancos: nombre único en toda la tabla.
- Servicios: nombre único **dentro del destino**: dentro del hogar con `scope=home` y dentro del vehículo con `scope=auto`.

En un alta, si el nombre ya existe, la tool devuelve `already_exists` con el `id` existente y **no** ejecuta el POST.

Una tool de alta no es idempotente en el sentido estricto: repetir la misma llamada devuelve `already_exists` en lugar de un éxito nuevo. Si una llamada falla por red después de crear el registro, reintentar y recibir `already_exists` con el `id` es el resultado correcto: tratá ese `id` como el alta ya realizada.

## `homes_create`

Crea un hogar.

### Entrada

| Campo | Tipo | Obligatorio | Descripción |
|---|---|---|---|
| `name` | string | Sí | Nombre del hogar |
| `address` | string | No | Dirección |
| `usage` | string | No | `rental` (default), `inhabited` o `unused` |
| `residential_id` | integer | No | ID del residencial; gana sobre `residential` |
| `residential` | string | No | Nombre del residencial |

`residential`/`residential_id` son opcionales: sin ellos la casa queda sin residencial. Si el residencial no existe, la tool devuelve `not_found` o `residential_not_found` y no crea la casa.

### Ejemplo

```json
{
  "name": "Hogar Demo",
  "address": "Calle Demo 123",
  "usage": "rental",
  "residential_id": 4
}
```

### Salida

```json
{
  "id": 7,
  "name": "Hogar Demo",
  "address": "Calle Demo 123",
  "usage": "rental",
  "residential_id": 4,
  "residential_name": "Residencial Demo"
}
```

## `homes_update`

Edita un hogar existente con **edición parcial**: lo que se omite conserva su valor actual. Requiere la compuerta de escritura y **no tiene `dry_run`**.

### Entrada

| Campo | Tipo | Obligatorio | Descripción |
|---|---|---|---|
| `home_id` | integer | Selector | ID del hogar a editar |
| `home` | string | Selector | Nombre del hogar a editar |
| `name` | string | No | Nombre nuevo; si se omite, conserva el actual |
| `address` | string | No | Dirección nueva; si se omite, conserva la actual y `""` la limpia |
| `usage` | string | No | `rental`, `inhabited` o `unused`; si se omite, conserva el actual |
| `residential_id` | integer | No | ID del residencial nuevo; si se omite, conserva el actual |
| `residential` | string | No | Nombre del residencial nuevo; si se omite, conserva el actual |
| `clear_residential` | boolean | No | `true` desasocia el residencial |

Hace falta `home_id` o `home`; si vienen ambos, gana `home_id`. Sin ninguno de los dos, la tool devuelve `invalid_request`. Para cambiar el residencial, enviá `residential`/`residential_id` (gana el ID); `clear_residential=true` lo quita y no se combina con los anteriores.

### Ejemplo

```json
{
  "home": "Hogar Demo",
  "usage": "inhabited",
  "residential": "Residencial Demo"
}
```

### Salida

```json
{
  "id": 7,
  "name": "Hogar Demo",
  "address": "Calle Demo 123",
  "usage": "inhabited",
  "residential_id": 4,
  "residential_name": "Residencial Demo"
}
```

### Reglas

- `usage` se normaliza a minúsculas; un valor fuera de `rental`, `inhabited` o `unused` devuelve `invalid_value`.
- `name` vacío o solo espacios devuelve `invalid_request`; para conservar el nombre, omitilo.
- Si `name` cambia a un nombre que ya pertenece a otro hogar, devuelve `already_exists` con el `id` y `name` del existente y **no** ejecuta el PUT. Cambiar solo mayúsculas o acentos del mismo nombre no se considera duplicado.
- `address` vacío limpia la dirección; para conservarla, omitila.
- `residential`/`residential_id` asignan el residencial; un ID o nombre inexistente devuelve `residential_not_found` o `not_found` sin escribir. `clear_residential=true` lo desasocia.
- Si el hogar tiene un contrato o reserva activa, no se puede cambiar el uso a `inhabited` o `unused`: la API responde `409 home_has_active_rental` y la tool lo devuelve con un hint accionable. `name`, `address` y el residencial sí se pueden editar.
- Es idempotente: repetir la misma edición deja el hogar en el mismo estado.

### Errores propios

| Código | Cuándo |
|---|---|
| `already_exists` | El `name` nuevo ya pertenece a otro hogar (comparación normalizada); el `hint` trae el `id` y el `name` del existente y no se ejecuta el PUT |
| `home_has_active_rental` | El hogar tiene un contrato o reserva activa y se intentó cambiar el uso fuera de `rental`; el `hint` pide cerrar el contrato o la reserva y aclara que `name`/`address` se pueden editar |
| `residential_not_found` | El `residential_id` no existe |
| `not_found` | El `residential` por nombre no existe |

Los errores de resolución (`not_found`, `ambiguous_reference`), de validación (`invalid_request`, `invalid_value`) y de compuerta (`writes_disabled`) están en la tabla general.

## `homes_get`

Devuelve el detalle de una casa, incluido el residencial cuando lo tiene. Es la contraparte de lectura de `homes_create`/`homes_update` y **no escribe nada**.

### Entrada

| Campo | Tipo | Obligatorio | Descripción |
|---|---|---|---|
| `home_id` | integer | Selector | ID del hogar |
| `home` | string | Selector | Nombre del hogar |

Hace falta `home_id` o `home`; si vienen ambos, gana `home_id`.

### Ejemplo

```json
{
  "home_id": 7
}
```

### Salida

```json
{
  "id": 7,
  "name": "Hogar Demo",
  "address": "Calle Demo 123",
  "usage": "rental",
  "residential_id": 4,
  "residential_name": "Residencial Demo"
}
```

### Reglas

- `residential_id` y `residential_name` se omiten cuando la casa no tiene residencial.
- Un `home_id` o `home` que no existe devuelve `not_found` con hasta 10 opciones `id=nombre` en el `hint`.
- Sin selector devuelve `invalid_request`.

### Errores

| Código | Cuándo |
|---|---|
| `invalid_request` | No se envió `home_id` ni `home` |
| `not_found` | El hogar no existe o fue eliminado |
| `auth_failed` | API key inválida, revocada o rotada |
| `upstream_error` | Error de red o respuesta del servidor no interpretable |

## `homes_delete`

Elimina **lógicamente** una casa. No borra sus servicios, facturas ni historial. Tiene `dry_run=true` por defecto.

### Entrada

| Campo | Tipo | Obligatorio | Descripción |
|---|---|---|---|
| `home_id` | integer | Selector | ID del hogar |
| `home` | string | Selector | Nombre del hogar |
| `dry_run` | boolean | No | `true` por defecto: previsualiza sin escribir |

### Ejemplo: previsualizar

```json
{
  "home_id": 7
}
```

### Salida con `dry_run`

```json
{
  "status": "planned",
  "dry_run": true,
  "home": {
    "id": 7,
    "name": "Hogar Demo",
    "address": "Calle Demo 123",
    "usage": "rental",
    "residential_id": 4,
    "residential_name": "Residencial Demo"
  },
  "hint": "Repetí con dry_run=false para eliminar el hogar."
}
```

### Salida con escritura

```json
{
  "status": "deleted",
  "dry_run": false,
  "home_id": 7
}
```

### Reglas

- `dry_run=true` (default) no llama al `DELETE`: devuelve la casa y `status: "planned"`.
- Con `dry_run=false` y la compuerta activa ejecuta el borrado lógico y devuelve `status: "deleted"`.
- El borrado también elimina la foto de la casa si existe, pero no toca servicios, facturas, gastos comunes ni contratos.
- **No es idempotente**: repetir el borrado devuelve `not_found`.

### Errores

| Código | Cuándo |
|---|---|
| `invalid_request` | No se envió `home_id` ni `home` |
| `not_found` | El hogar no existe o ya fue eliminado |
| `writes_disabled` | `dry_run=false` sin la compuerta de escritura |
| `api_error` | La API rechazó la operación con un error de negocio propio |
| `auth_failed` | API key inválida, revocada o rotada |
| `upstream_error` | Error de red o respuesta del servidor no interpretable |

## `institutions_create`

Crea una institución o proveedor y declara para qué ámbito es visible.

### Entrada

| Campo | Tipo | Obligatorio | Descripción |
|---|---|---|---|
| `name` | string | Sí | Nombre de la institución |
| `category_id` | integer | No | ID de la categoría; gana sobre `category` |
| `category` | string | No | Clave o nombre de la categoría |
| `scope` | string | No | Visibilidad: `home`, `auto` o `both` (default `both`; `gas_station` exige `auto`) |

`category` se resuelve contra `GET /api/institution-categories`. Acepta la clave (`insurance`) o el nombre (`Seguros`). Si se envían `category_id` y `category`, se usa `category_id`. Si no se envía ninguno, no se manda `category_id` al backend.

`scope` se normaliza a minúsculas; un valor fuera de `home`, `auto` o `both` devuelve `invalid_value`. La respuesta siempre incluye el `scope` persistido.

Las **gasolineras** se crean como una institución con `category=gas_station` (nombre «Gasolineras») y `scope=auto`. La API asume `auto` cuando el ámbito llega vacío y rechaza `home` y `both` con `invalid_request`; como esta tool completa `scope` con `both` si se omite, enviá `scope: "auto"` explícito. Solo una institución con categoría `gas_station` se puede usar en `auto_fuel_logs_create`.

### Ejemplo

```json
{
  "name": "Aseguradora Demo",
  "category": "insurance",
  "scope": "auto"
}
```

### Salida

```json
{
  "id": 9,
  "name": "Aseguradora Demo",
  "category_id": 3,
  "scope": "auto"
}
```

### Ejemplo: gasolinera

```json
{
  "name": "Gasolinera Demo",
  "category": "gas_station",
  "scope": "auto"
}
```

```json
{
  "id": 7,
  "name": "Gasolinera Demo",
  "category_id": 12,
  "scope": "auto"
}
```

Crear una gasolinera con `scope: "home"` o `scope: "both"` devuelve `invalid_request` («las gasolineras solo pueden tener ámbito auto»).

## `institutions_update`

Edita una institución existente con **merge parcial**: lo omitido conserva su valor actual. No tiene `dry_run` y requiere la compuerta de escritura.

### Entrada

| Campo | Tipo | Obligatorio | Descripción |
|---|---|---|---|
| `institution_id` | integer | Sí | ID de la institución; debe ser mayor que `0` |
| `name` | string | No | Nombre nuevo; si se omite, conserva el actual |
| `category_id` | integer | No | ID de la categoría; si se omite, conserva la actual y gana sobre `category` |
| `category` | string | No | Clave o nombre de la categoría |
| `scope` | string | No | Visibilidad: `home`, `auto` o `both`; si se omite, conserva la actual (`gas_station` exige `auto`) |

`category` se resuelve contra `GET /api/institution-categories`; `scope` se normaliza a minúsculas. La respuesta es la institución actualizada con `id`, `name`, `category_id` y `scope`.

### Ejemplo

```json
{
  "institution_id": 9,
  "name": "Aseguradora Demo Plus",
  "scope": "both"
}
```

### Salida

```json
{
  "id": 9,
  "name": "Aseguradora Demo Plus",
  "category_id": 3,
  "scope": "both"
}
```

### Reglas

- `name` vacío o solo espacios devuelve `invalid_request`; para conservar el nombre, omitilo.
- `scope` fuera de `home`, `auto` o `both` devuelve `invalid_value`.
- Si la institución (o la categoría que se asigna) es `gas_station`, `scope` debe ser `auto`: `home` y `both` devuelven `invalid_request`. Omitir `scope` conserva el actual, y si ese valor es válido se mantiene.
- `category`/`category_id` inexistente devuelve `not_found`; más de una categoría con el mismo nombre devuelve `ambiguous_reference`.
- Es idempotente: repetir la misma edición deja la institución en el mismo estado.
- No hace preflight de duplicados: si el nombre nuevo ya existe, la API rechaza la edición con `invalid_request`.

### Ejemplo: gasolinera

```json
{
  "institution_id": 7,
  "name": "Gasolinera Demo Norte",
  "scope": "auto"
}
```

```json
{
  "id": 7,
  "name": "Gasolinera Demo Norte",
  "category_id": 12,
  "scope": "auto"
}
```

### Errores

| Código | Cuándo |
|---|---|
| `invalid_request` | `institution_id` es `0` o negativo, `name` queda vacío, el nombre nuevo ya existe, o una institución `gas_station` recibe `scope` `home`/`both` |
| `invalid_value` | `scope` fuera de `home`, `auto` o `both` |
| `not_found` | La institución o la categoría no existen; el `hint` lista opciones |
| `ambiguous_reference` | Más de una categoría coincide con `category` |
| `writes_disabled` | La compuerta de escritura está apagada; se evalúa antes de validar |
| `api_error` | La API rechazó la edición con un error de negocio propio |
| `auth_failed` | API key inválida, revocada o rotada |
| `upstream_error` | Error de red o respuesta del servidor no interpretable |

## `institutions_delete`

Elimina una institución existente. Es un **borrado físico** y la API lo rechaza si la institución tiene registros asociados (servicios, deudas, cargas de combustible, etc.). Tiene `dry_run=true` por defecto.

### Entrada

| Campo | Tipo | Obligatorio | Descripción |
|---|---|---|---|
| `institution_id` | integer | Sí | ID de la institución; debe ser mayor que `0` |
| `dry_run` | boolean | No | `true` por defecto: previsualiza sin escribir |

### Ejemplo: previsualizar

```json
{
  "institution_id": 9
}
```

### Salida con `dry_run`

```json
{
  "status": "planned",
  "dry_run": true,
  "institution": {
    "id": 9,
    "name": "Aseguradora Demo",
    "category_id": 3,
    "scope": "auto"
  }
}
```

### Salida con escritura

```json
{
  "status": "deleted",
  "dry_run": false,
  "institution_id": 9
}
```

### Reglas

- `dry_run=true` (default) no llama al `DELETE`: devuelve la institución y `status: "planned"`.
- Con `dry_run=false` y la compuerta activa elimina la institución y devuelve `status: "deleted"`.
- Si la institución tiene servicios u otros registros asociados, la API rechaza el borrado con `409` y la tool devuelve `institution_in_use`. En una gasolinera, las cargas de combustible (`auto_fuel_logs.institution_id`) cuentan como registros asociados: el historial se conserva y la institución no se elimina.
- Un `institution_id` inexistente devuelve `not_found` sin escribir.
- **No es idempotente**: repetir el borrado devuelve `not_found`.

### Ejemplo: gasolinera con cargas

```json
{
  "institution_id": 7,
  "dry_run": false
}
```

```json
{
  "error": "institution_in_use",
  "message": "la institución tiene registros asociados"
}
```

Para borrar la gasolinera hay que eliminar antes sus cargas con `auto_fuel_logs_delete`; el historial no se borra en cascada.

### Errores

| Código | Cuándo |
|---|---|
| `invalid_request` | `institution_id` es `0` o negativo |
| `not_found` | La institución no existe o ya fue eliminada |
| `institution_in_use` | La institución tiene registros asociados (servicios, deudas o cargas de combustible) y la API responde `409` |
| `writes_disabled` | `dry_run=false` sin la compuerta de escritura |
| `api_error` | La API rechazó la operación con un error de negocio propio |
| `auth_failed` | API key inválida, revocada o rotada |
| `upstream_error` | Error de red o respuesta del servidor no interpretable |

## `banks_create`

Crea un banco.

### Entrada

| Campo | Tipo | Obligatorio | Descripción |
|---|---|---|---|
| `name` | string | Sí | Nombre del banco |
| `short_code` | string | No | Código corto |
| `country` | string ISO-2 | No | Dos letras; se normaliza a mayúsculas (`NI`) |
| `notes` | string | No | Notas |
| `active` | boolean | No | Default `true` |

`country` debe tener exactamente dos letras A-Z. Cualquier otro valor devuelve `invalid_value`.

### Ejemplo

```json
{
  "name": "Banco Demo",
  "short_code": "BDEMO",
  "country": "NI",
  "notes": "Sucursal demo",
  "active": true
}
```

### Salida

```json
{
  "id": 2,
  "name": "Banco Demo",
  "short_code": "BDEMO",
  "country": "NI",
  "notes": "Sucursal demo",
  "active": true
}
```

## `services_create`

Crea un servicio asociado a una casa (`scope=home`) o a un vehículo (`scope=auto`) y una moneda. El destino es único.

### Entrada

| Campo | Tipo | Obligatorio | Descripción |
|---|---|---|---|
| `name` | string | Sí | Nombre del servicio |
| `scope` | string | No | `home` (default) o `auto` |
| `home` | string | Selector | Nombre del hogar; solo con `scope=home`; exactamente uno de `home`/`home_id` |
| `home_id` | integer | Selector | ID del hogar; solo con `scope=home`; exactamente uno de `home`/`home_id` |
| `auto` | string | Selector | Placa (`DEMO-001`) o `Marca Modelo` (`Toyota Demo Hilux Demo`); solo con `scope=auto`; exactamente uno de `auto`/`auto_id` |
| `auto_id` | integer | Selector | ID del auto; solo con `scope=auto`; exactamente uno de `auto`/`auto_id` |
| `currency` | string | Selector | Código o nombre de la moneda |
| `currency_id` | integer | Selector | ID de la moneda |
| `institution` | string | No | Nombre de la institución |
| `institution_id` | integer | No | ID de la institución; gana sobre `institution` |
| `policy` | object | No | Póliza del seguro; solo con `scope=auto` y pensada para una institución de categoría `insurance` |
| `policy.coverage_type` | string | Sí si se envía `policy` | `daños_a_terceros` o `full_cover`; vacío se normaliza a `daños_a_terceros` |
| `policy.policy_number` | string | Sí si se envía `policy` | Número de póliza |
| `policy.certificate` | string | No | Número de certificado |
| `policy.insurer_number` | string | Sí si se envía `policy` | Número de aseguradora |
| `frequency` | string | No | `monthly` (default) o `yearly` |
| `suggested_amount` | number | No | Monto sugerido; default `0`; no puede ser negativo |
| `icon_key` | string | No | Clave de ícono; default `other` |
| `billing_type` | string | No | `fixed` o `variable` (default) |
| `billing_day` | integer | No | Día de facturación, `1..31` |
| `active` | boolean | No | Default `true`; con `true` se genera la factura del período actual |
| `auto_generate` | boolean | No | Generación automática; default `false` |
| `is_recurring` | boolean | No | Recurrente; default `false` |
| `start_date` | string `YYYY-MM-DD` | No | Fecha de inicio |
| `end_date` | string `YYYY-MM-DD` | No | Fecha de fin |
| `residential_id` | integer | No | ID del residencial del que es gasto común; solo `scope=home`; gana sobre `residential` |
| `residential` | string | No | Nombre del residencial del que es gasto común; solo `scope=home` |

`scope` se normaliza a minúsculas. Con `home` se exige **exactamente uno** de `home`/`home_id` y se rechazan `auto`/`auto_id`; con `auto` se exige **exactamente uno** de `auto`/`auto_id` y se rechazan `home`/`home_id`. En ambos ámbitos se exige **exactamente uno** de `currency`/`currency_id`. Una combinación incorrecta devuelve `invalid_request`.

### Reglas

- `scope` distinto de `home` o `auto` devuelve `invalid_value`.
- `auto` se resuelve por placa o por `Marca Modelo`, sin distinguir mayúsculas ni acentos. Si no existe devuelve `not_found`; si más de un vehículo coincide, `ambiguous_reference` con los candidatos en el `hint`.
- `policy` solo se admite con `scope=auto`; con `scope=home` devuelve `invalid_request`. La cobertura fuera de `daños_a_terceros`/`full_cover` devuelve `invalid_value`. El servicio y su póliza se crean en una misma transacción.
- `frequency` y `billing_type` se normalizan a minúsculas; los valores fuera de la lista devuelven `invalid_value`.
- `suggested_amount` negativo, `billing_day` fuera de `1..31` o fechas con formato inválido devuelven `invalid_value`.
- El nombre es único dentro del destino: si ya existe un servicio con ese nombre en la misma casa o en el mismo vehículo, la tool devuelve `already_exists` y no crea nada.
- Un servicio de auto no requiere casa: `home_id` queda `null` y el destino es `auto_id`. Un servicio de casa no incluye `auto_id`.
- `residential`/`residential_id` solo aplican a `scope=home`: etiquetan el servicio como gasto común del residencial (SPEC-180, P1). El residencial debe ser el **mismo de la casa**; si no coincide, la API responde `residential_mismatch` y no crea el servicio. Con `scope=auto` se ignoran.
- Con `active=true` (default), el backend genera la factura del período actual y la salida informa `current_bill_generated: true`.
- Con `active=false`, no se genera factura y `current_bill_generated` es `false`.

### Ejemplo: servicio de una casa

```json
{
  "name": "Internet Demo",
  "scope": "home",
  "home": "Hogar Demo",
  "currency": "NIO",
  "institution": "Proveedor Demo",
  "frequency": "monthly",
  "suggested_amount": 1000.00,
  "billing_type": "fixed",
  "billing_day": 5,
  "active": true
}
```

### Salida: servicio de una casa

```json
{
  "id": 12,
  "name": "Internet Demo",
  "frequency": "monthly",
  "suggested_amount": 1000.00,
  "active": true,
  "currency_id": 1,
  "scope": "home",
  "home_id": 7,
  "residential_id": 4,
  "institution": "Proveedor Demo",
  "icon_key": "other",
  "billing_type": "fixed",
  "billing_day": 5,
  "current_bill_generated": true
}
```

### Ejemplo: seguro de un auto

```json
{
  "name": "Seguro Demo",
  "scope": "auto",
  "auto": "DEMO-001",
  "currency": "NIO",
  "institution": "Aseguradora Demo",
  "frequency": "yearly",
  "suggested_amount": 320.00,
  "billing_type": "fixed",
  "billing_day": 10,
  "active": true,
  "policy": {
    "coverage_type": "daños_a_terceros",
    "policy_number": "POL-DEMO-001",
    "certificate": "CERT-DEMO-001",
    "insurer_number": "ASE-DEMO-001"
  }
}
```

### Salida: seguro de un auto

```json
{
  "id": 14,
  "name": "Seguro Demo",
  "frequency": "yearly",
  "suggested_amount": 320.00,
  "active": true,
  "currency_id": 1,
  "scope": "auto",
  "home_id": null,
  "auto_id": 1,
  "institution": "Aseguradora Demo",
  "icon_key": "other",
  "billing_type": "fixed",
  "billing_day": 10,
  "current_bill_generated": true
}
```

`services_create` **no edita** servicios: para cambiar el ámbito de un servicio existente usá `services_update`; allí se documentan los `409` de ese cambio.

## `services_update`

Edita un servicio existente con **merge parcial**: lo omitido conserva su valor actual. Permite cambiar el destino (`scope=home|auto`), la casa o el vehículo, la moneda, la institución, la facturación y la póliza. No tiene `dry_run` y requiere la compuerta de escritura.

### Entrada

| Campo | Tipo | Obligatorio | Descripción |
|---|---|---|---|
| `service_id` | integer | Sí | ID del servicio; debe ser mayor que `0` |
| `scope` | string | No | Nuevo destino: `home` o `auto`; si se omite, conserva el actual |
| `home` | string | No | Nombre del hogar; solo aplica con `scope=home` |
| `home_id` | integer | No | ID del hogar; gana sobre `home` |
| `auto` | string | No | Placa (`DEMO-001`) o `Marca Modelo` (`Toyota Demo Hilux Demo`); solo aplica con `scope=auto` |
| `auto_id` | integer | No | ID del auto; gana sobre `auto` |
| `name` | string | No | Nombre nuevo; si se omite, conserva el actual |
| `currency` | string | No | Código o nombre de la moneda; si se omite, conserva la actual |
| `currency_id` | integer | No | ID de la moneda; gana sobre `currency` |
| `institution` | string | No | Nombre de la institución |
| `institution_id` | integer | No | ID de la institución; gana sobre `institution` |
| `policy` | object | No | Solo con `scope=auto`; actualiza o crea la ficha de póliza |
| `frequency` | string | No | `monthly` o `yearly` |
| `suggested_amount` | number | No | Monto sugerido; no puede ser negativo |
| `icon_key` | string | No | Clave de ícono |
| `billing_type` | string | No | `fixed` o `variable` |
| `billing_day` | integer | No | Día de facturación, `1..31` |
| `active` | boolean | No | Activo |
| `auto_generate` | boolean | No | Generación automática |
| `is_recurring` | boolean | No | Recurrente |
| `start_date` | string `YYYY-MM-DD` | No | Fecha de inicio; `""` la limpia |
| `end_date` | string `YYYY-MM-DD` | No | Fecha de fin; `""` la limpia |
| `residential_id` | integer | No | ID del residencial; solo `scope=home`; gana sobre `residential` |
| `residential` | string | No | Nombre del residencial; solo `scope=home` |
| `clear_residential` | boolean | No | `true` quita la etiqueta de gasto común del residencial |
| `confirm_scope_change` | boolean | No | Confirma el cambio de ámbito cuando el servicio tiene facturas |

`policy` acepta los mismos campos que en `services_create`: `coverage_type` (`daños_a_terceros` default o `full_cover`), `policy_number`, `certificate` y `insurer_number`.

### Reglas

- El destino se resuelve según el `scope` resultante. Si cambiás de `home` a `auto` y el servicio actual no tiene `auto_id`, tenés que enviar `auto` o `auto_id`; si cambiás de `auto` a `home`, tenés que enviar `home` o `home_id`. Sin destino disponible devuelve `invalid_request`.
- Si `scope` no cambia, los selectores del destino son opcionales y lo omitido conserva el valor actual. Solo se usa el selector del ámbito resultante.
- `policy` solo se admite con `scope=auto`; con `home` devuelve `invalid_request`. La cobertura fuera de `daños_a_terceros`/`full_cover` devuelve `invalid_value`.
- `residential`/`residential_id` solo aplican al `scope` resultante `home`: etiquetan el servicio como gasto común del residencial y deben coincidir con el residencial de la casa (`residential_mismatch` si no). `clear_residential=true` quita la etiqueta; si el `scope` resultante es `auto`, la etiqueta se limpia automáticamente.
- `name` vacío o solo espacios devuelve `invalid_request`; para conservar el nombre, omitilo.
- `frequency` y `billing_type` se normalizan a minúsculas. Los valores inválidos los rechaza la API con `invalid_request`.
- `suggested_amount` negativo, `billing_day` fuera de `1..31` o fechas con formato inválido devuelven `invalid_value`.
- Es idempotente: repetir la misma edición deja el servicio en el mismo estado.
- No hace preflight de duplicados de nombre; el nombre no se usa para identificar el servicio.

### Ejemplo: edición parcial

```json
{
  "service_id": 12,
  "name": "Servicio Demo Plus",
  "suggested_amount": 1200.00,
  "active": false
}
```

### Salida

```json
{
  "id": 12,
  "scope": "home",
  "home_id": 3,
  "name": "Servicio Demo Plus",
  "institution": "Proveedor Demo",
  "institution_id": 7,
  "currency_id": 1,
  "frequency": "monthly",
  "suggested_amount": 1200.00,
  "active": false,
  "icon_key": "internet",
  "billing_type": "fixed",
  "billing_day": 5,
  "auto_generate": false,
  "is_recurring": true,
  "is_insurance": false,
  "start_date": "2026-01-01",
  "latest_bill_status": "pending",
  "has_contract": true,
  "created_at": "2026-01-01T12:00:00Z",
  "updated_at": "2026-11-28T12:00:00Z"
}
```

### Ejemplo: cambio de ámbito a auto

```json
{
  "service_id": 14,
  "scope": "auto",
  "auto": "DEMO-001",
  "confirm_scope_change": true,
  "policy": {
    "coverage_type": "full_cover",
    "policy_number": "POL-DEMO-001",
    "insurer_number": "ASE-DEMO-001"
  }
}
```

La salida es el servicio actualizado con `scope: "auto"`, `home_id: null`, `auto_id: 1` y la póliza asociada al vehículo.

### Errores de ámbito (409)

| Código | Cuándo |
|---|---|
| `scope_change_requires_confirmation` | El servicio tiene facturas y el `scope` cambia sin `confirm_scope_change: true`; el cambio recalcula los reportes históricos |
| `service_has_multiple_autos` | Se intenta pasar a `auto` y el servicio tiene pólizas de más de un vehículo; hay que quitar las sobrantes antes del cambio |
| `auto_mismatch` | La póliza del servicio pertenece a un vehículo distinto del `auto_id` elegido; hay que elegir el auto de la póliza |

Ejemplo de respuesta:

```json
{
  "error": "scope_change_requires_confirmation",
  "message": "el cambio de ámbito recalcula los reportes históricos; enviá confirm_scope_change=true"
}
```

### Errores

| Código | Cuándo |
|---|---|
| `invalid_request` | `service_id` es `0` o negativo, falta el destino al cambiar de ámbito, `name` queda vacío, se envía `policy` con `scope=home` o la API rechaza un valor de facturación |
| `invalid_value` | `scope`, `suggested_amount`, `billing_day`, fechas o `coverage_type` fuera de rango |
| `not_found` | El servicio, hogar, auto, moneda o institución no existe; el `hint` lista opciones |
| `ambiguous_reference` | Más de un hogar, auto, moneda o institución coincide con el nombre; repetir con el `*_id` |
| `writes_disabled` | La compuerta de escritura está apagada; se evalúa antes de validar |
| `scope_change_requires_confirmation` | Cambio de ámbito con facturas sin `confirm_scope_change: true` (409) |
| `service_has_multiple_autos` | Cambio a `auto` con pólizas de varios vehículos (409) |
| `auto_mismatch` | La póliza pertenece a otro vehículo distinto de `auto_id` (409) |
| `residential_mismatch` | El residencial enviado no es el de la casa del servicio |
| `api_error` | La API rechazó la edición con un error de negocio propio |
| `auth_failed` | API key inválida, revocada o rotada |
| `upstream_error` | Error de red o respuesta del servidor no interpretable |

## `services_delete`

Elimina lógicamente un servicio. El registro deja de aparecer en los listados, pero sus facturas se conservan. Tiene `dry_run=true` por defecto.

### Entrada

| Campo | Tipo | Obligatorio | Descripción |
|---|---|---|---|
| `service_id` | integer | Sí | ID del servicio; debe ser mayor que `0` |
| `dry_run` | boolean | No | `true` por defecto: previsualiza sin escribir |

### Ejemplo: previsualizar

```json
{
  "service_id": 12
}
```

### Salida con `dry_run`

`service` repite el detalle de `services_get`; aquí se muestra lo esencial.

```json
{
  "status": "planned",
  "dry_run": true,
  "service": {
    "id": 12,
    "name": "Servicio Demo Plus",
    "scope": "home",
    "home_id": 3
  }
}
```

### Salida con escritura

```json
{
  "status": "deleted",
  "dry_run": false,
  "service_id": 12
}
```

### Reglas

- `dry_run=true` (default) no llama al `DELETE`: devuelve el servicio y `status: "planned"`.
- Con `dry_run=false` y la compuerta activa ejecuta el borrado lógico y devuelve `status: "deleted"`.
- El borrado no elimina las facturas ni la ficha de póliza asociada.
- Un `service_id` inexistente devuelve `not_found` sin escribir.
- **No es idempotente**: repetir el borrado devuelve `not_found` porque el servicio ya no aparece como activo.

### Errores

| Código | Cuándo |
|---|---|
| `invalid_request` | `service_id` es `0` o negativo |
| `not_found` | El servicio no existe o ya fue eliminado |
| `writes_disabled` | `dry_run=false` sin la compuerta de escritura |
| `api_error` | La API rechazó la operación con un error de negocio propio |
| `auth_failed` | API key inválida, revocada o rotada |
| `upstream_error` | Error de red o respuesta del servidor no interpretable |

## Errores

Todos los errores devuelven `isError=true` y un objeto `{error, message, hint?}`.

| Código | Cuándo |
|---|---|
| `invalid_request` | Falta `name` en un alta, falta el destino o la moneda, se enviaron ambos selectores, se combinaron campos de casa y auto, `service_id`/`institution_id` es inválido, `name` queda vacío en una edición, se envió `policy` con `scope=home`, o `homes_update` recibió ningún selector de hogar |
| `invalid_value` | `scope`, `usage` (en alta o edición), `country`, `coverage_type`, `frequency`, `billing_type`, `billing_day`, `suggested_amount` o fechas fuera de rango |
| `writes_disabled` | La compuerta de escritura está apagada; se evalúa antes de validar en altas, ediciones y borrados con `dry_run=false` |
| `not_found` | La referencia por nombre o ID no existe (servicio, hogar, residencial, auto, moneda, institución o categoría); el `hint` lista hasta 10 opciones. En `homes_update` aplica tanto a `home_id` como a `home` |
| `ambiguous_reference` | Más de una entidad coincide con el nombre; el `hint` trae los candidatos. Repetir con `home_id`, `auto_id`, `currency_id`, `institution_id` o `category_id` según la tool |
| `home_has_active_rental` | El hogar tiene un contrato o reserva activa y se intentó cambiar el uso a `inhabited` o `unused` (409); el `hint` aclara que `name` y `address` sí se pueden editar |
| `already_exists` | Ya existe una entidad con ese nombre; en servicios, dentro del mismo destino (casa o auto). El `hint` trae el `id` existente y su nombre. En `homes_update` aplica cuando el `name` nuevo pertenece a otro hogar |
| `institution_in_use` | La API rechazó el borrado de una institución porque tiene registros asociados (servicios, deudas o cargas de combustible) |
| `residential_not_found` | El `residential_id` no existe o fue eliminado |
| `residential_mismatch` | El residencial de un servicio no coincide con el de su casa |
| `api_error` | La API rechazó la operación con un error de negocio propio |
| `auth_failed` | API key inválida, revocada o rotada |
| `upstream_error` | Error de red o respuesta del servidor no interpretable |

### Ejemplo: referencia ambigua

```json
{
  "error": "ambiguous_reference",
  "message": "Hay 2 hogares que coinciden con \"Hogar Demo\".",
  "hint": "Usá home_id. Opciones: 7=Hogar Demo, 8=Hogar Demo"
}
```

### Ejemplo: duplicado

```json
{
  "error": "already_exists",
  "message": "Ya existe un hogar con ese nombre.",
  "hint": "Usá el existente: id=7, name=\"Hogar Demo\""
}
```

## `services_get`

Devuelve el detalle completo de un servicio: facturación, día de cobro, recurrencia, vigencia, vínculo con automatización, contrato y último estado de factura. Es la contraparte de detalle de `entities_search` y **no crea facturas**.

Es de **solo lectura**: no requiere la compuerta de escritura. A diferencia de `GET /api/services` (listado, que reconcilia facturas del período), este endpoint no escribe.

### Entrada

| Campo | Tipo | Obligatorio | Descripción |
|---|---|---|---|
| `service_id` | integer | Sí | ID del servicio; debe ser mayor que `0` |

### Ejemplo

```json
{
  "service_id": 12
}
```

### Salida: servicio de una casa

```json
{
  "id": 12,
  "scope": "home",
  "home_id": 3,
  "residential_id": 4,
  "name": "Servicio Demo",
  "institution": "Proveedor Demo",
  "institution_id": 7,
  "currency_id": 1,
  "frequency": "monthly",
  "suggested_amount": 1000.00,
  "active": true,
  "icon_key": "internet",
  "billing_type": "fixed",
  "billing_day": 5,
  "auto_generate": false,
  "is_recurring": true,
  "is_insurance": false,
  "start_date": "2026-01-01",
  "latest_bill_status": "pending",
  "has_contract": true,
  "created_at": "2026-01-01T12:00:00Z",
  "updated_at": "2026-11-01T12:00:00Z"
}
```

### Ejemplo: servicio de un auto

```json
{
  "service_id": 14
}
```

### Salida: servicio de un auto

```json
{
  "id": 14,
  "scope": "auto",
  "home_id": null,
  "auto_id": 1,
  "name": "Seguro Demo",
  "institution": "Aseguradora Demo",
  "institution_id": 9,
  "currency_id": 1,
  "frequency": "yearly",
  "suggested_amount": 320.00,
  "active": true,
  "icon_key": "insurance",
  "billing_type": "fixed",
  "billing_day": 10,
  "auto_generate": false,
  "is_recurring": true,
  "is_insurance": true,
  "latest_bill_status": "pending",
  "has_contract": false,
  "created_at": "2026-11-01T12:00:00Z",
  "updated_at": "2026-11-01T12:00:00Z"
}
```

### Reglas

- `scope` es `home` o `auto`. En un servicio de auto, `home_id` es `null` y `auto_id` identifica el vehículo; en uno de casa, `auto_id` se omite.
- `frequency` es `monthly` o `yearly`; `billing_type` es `fixed` o `variable`.
- `billing_day` puede ser `null` si el servicio no define día de facturación.
- `latest_bill_status` es `pending`, `paid` o `null` si el servicio no tiene facturas.
- `has_contract` indica si existe un PDF de contrato en el volumen; no lo descarga.
- `start_date` y `end_date` aparecen solo si están definidas; `end_date` marca el fin de vigencia.
- `residential_id` aparece en un servicio de casa etiquetado como gasto común del residencial (SPEC-180); en un servicio de auto no aplica.
- `automation_account_id` aparece cuando el servicio está vinculado a una cuenta de automatización.
- Un `service_id` inexistente devuelve `not_found` (la API responde `404`).
- Un `service_id` menor o igual a `0` devuelve `invalid_request` sin llamar a la API.

### Privacidad y datos ocultos

La tool omite `webhook_uuid` de la respuesta porque es un secreto (`SEC-NO-PII`); el resto del registro se devuelve tal como lo entrega la API. No reproduzcas UUIDs de webhook en respuestas, logs ni capturas, y no los uses para construir URLs.

### Errores

| Código | Cuándo |
|---|---|
| `invalid_request` | `service_id` es `0` o negativo |
| `not_found` | El servicio no existe |
| `auth_failed` | API key inválida, revocada o rotada |
| `upstream_error` | Error de red o respuesta del servidor no interpretable |

## Flujo recomendado para un agente

1. Reunir los datos mínimos con el usuario: nombre y, para servicios, el destino (casa o auto) y la moneda; si es auto, el vehículo y la póliza opcional; si la casa pertenece a un residencial, su nombre o ID; para editar o borrar, el `home_id`/`service_id`/`institution_id` y los campos que cambian.
2. **Buscar antes de crear o editar**: usar `entities_search` para reutilizar hogares, instituciones, bancos, residenciales o servicios existentes y evitar duplicados; en servicios e instituciones, filtrar con `scope`. Con el `home_id` devuelto, `homes_get` da el detalle y `homes_update` edita el hogar sin reenviar el resto de los campos. Con el `id` del servicio, `services_get` da el detalle antes de crear facturas, editarlo o borrarlo.
3. Respetar las dependencias: hogar o auto → institución o banco → servicio.
4. Mostrar al usuario lo que se va a crear, editar o borrar y pedir confirmación explícita. Las altas y las ediciones (`homes_update`, `institutions_update`, `services_update`) no tienen `dry_run`; los borrados sí lo tienen activado por defecto.
5. Ejecutar una llamada por entidad.
6. Si llega `not_found` o `ambiguous_reference`, usar el `hint` o `entities_search` para elegir el `*_id` correcto o preguntar al usuario.
7. Si llega `already_exists` en un alta o en un cambio de nombre, no reintentar con otro nombre a ciegas: usar el `id` del `hint` o pedir otro nombre al usuario.
8. Reportar el `id` creado, actualizado o eliminado y, en servicios, el `scope`/destino y si se generó la factura del período actual.
9. Si `homes_update` devuelve `home_has_active_rental`, no reintentar con otro uso: cerrar el contrato o la reserva, o editar solo `name` y `address`.
10. Si `services_update` devuelve `scope_change_requires_confirmation`, mostrar el aviso y repetir con `confirm_scope_change=true` solo después de la confirmación explícita. Si devuelve `service_has_multiple_autos` o `auto_mismatch`, no forzar el cambio: resolver las pólizas del servicio.
11. Si `institutions_delete` falla porque la institución tiene registros asociados, no reintentar: reasignar o eliminar primero esos registros.

No reintentes una escritura que falló por red sin revisar el resultado: el alta pudo completarse y el reintento devolverá `already_exists` con el `id`. En un borrado, repetir devuelve `not_found` si ya se completó.
