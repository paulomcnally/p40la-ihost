---
title: "Tools de pensión"
sidebar_position: 6
description: "Referencia de las nueve tools de pensión: resumen del mes, finanzas por rango, catálogos y CRUD de registros con pago"
---

# Tools de pensión

El toolset cubre el módulo de **Pensión Alimenticia**: registros mensuales de manutención, pagos de salario, cierre del mes y los catálogos que alimentan la generación automática. Tiene **nueve tools**: cinco de lectura (`pension_month_summary`, `pension_finance_summary`, `pension_catalogs_list`, `pension_records_list` y `pension_records_get`) y cuatro de escritura (`pension_records_create`, `pension_records_update`, `pension_records_delete` y `pension_records_pay`).

Las de lectura reutilizan endpoints HTTP existentes y no acceden a SQLite. Las de escritura también usan la API HTTP, pero exigen `dry_run=false` y la compuerta `P40LA_MCP_ALLOW_WRITES` (y `P40LA_MCP_REMOTE_WRITES` en modo HTTP). SPEC-179 agregó el endpoint `DELETE /api/pension/records/{id}` y SPEC-182 el resumen financiero por rango con el endpoint `GET /api/pension/finance/summary`; no hay migraciones ni cambios de esquema.

## Resumen

| Tool | Tipo | Llamadas HTTP | Qué hace |
|---|---|---|---|
| `pension_month_summary` | Lectura | 3 | Registros y pagos de salario de un mes, con totales por moneda y estado de cierre |
| `pension_finance_summary` | Lectura | 1 | Totales por moneda y desgloses por categoría, hijo, estado y mes en un rango de hasta 60 meses |
| `pension_catalogs_list` | Lectura | 5 | Hijos, categorías (con descripción), salarios, configuraciones de generación, monedas y formas de pago |
| `pension_records_create` | Escritura | 2 o 3 | Crea **un** registro validando mes abierto y duplicado; `dry_run=true` por defecto |
| `pension_records_list` | Lectura | 1 | Listado CRUD de registros del período, filtrable por hijo y estado, con totales por moneda |
| `pension_records_get` | Lectura | 1 | Detalle de **un** registro con hijo, categoría y `has_proof`, sin el comprobante |
| `pension_records_update` | Escritura | 2 o 3 | Edita monto, categoría o notas de **un** registro `pending` con merge parcial; `dry_run=true` por defecto |
| `pension_records_delete` | Escritura | 2 o 3 | Elimina **un** registro `pending` de un mes abierto; `dry_run=true` por defecto |
| `pension_records_pay` | Escritura | 1 a 3 | Marca como pagado **un** registro `pending` por el monto completo; `dry_run=true` por defecto |

`pension_records_create` hace 2 requests en la vista previa (cierre + búsqueda de duplicado) y 3 al ejecutar (agrega el `POST`). `update`, `delete` y `pay` leen el registro y consultan el cierre: 2 requests en la vista previa y 3 en la ejecución. Si el pago encuentra el registro ya pagado o rechazado, termina en 1 request sin consultar el cierre.

Las cuatro tools de escritura comparten la compuerta y la semántica de `dry_run`; el detalle está en [Errores comunes y compuerta de escritura](#errores-comunes-y-compuerta-de-escritura).

## `pension_month_summary`

Resume un mes de pensión: trae los registros de manutención, los pagos de salario y el estado de cierre, y calcula conteos por estado y **totales agrupados por moneda**. Solo lectura; no modifica datos. Para rangos de varios meses o desgloses por categoría e hijo usá `pension_finance_summary`.

### Entrada

| Campo | Tipo | Obligatorio | Descripción |
|---|---|---|---|
| `period` | string `YYYY-MM` | No | Período a consultar; default el mes actual en `P40LA_TIMEZONE` |
| `child_id` | integer | No | Filtra **solo los registros de manutención** por hijo; debe ser mayor que `0` |

### Ejemplo

```json
{
  "period": "2026-11",
  "child_id": 1
}
```

### Salida

```json
{
  "year": 2026,
  "month": 11,
  "period": "2026-11",
  "closed": false,
  "records_count": 2,
  "paid_count": 1,
  "pending_count": 1,
  "rejected_count": 0,
  "record_totals": [
    {
      "currency": "NIO",
      "amount": 150.00,
      "count": 2
    }
  ],
  "salary_count": 1,
  "received_count": 1,
  "salary_totals": [
    {
      "currency": "NIO",
      "amount": 900.00,
      "count": 1
    }
  ],
  "records": [
    {
      "id": 1,
      "child_id": 1,
      "child_name": "Hijo Demo",
      "pension_category_id": 1,
      "category_name": "Colegio",
      "year": 2026,
      "month": 11,
      "amount": 100.00,
      "currency": "NIO",
      "status": "paid",
      "paid_at": "2026-11-05T10:00:00Z",
      "payment_method": "transfer"
    },
    {
      "id": 2,
      "child_id": 1,
      "child_name": "Hijo Demo",
      "pension_category_id": 1,
      "category_name": "Colegio",
      "year": 2026,
      "month": 11,
      "amount": 50.00,
      "currency": "NIO",
      "status": "pending"
    }
  ],
  "salary_payments": [
    {
      "id": 9,
      "salary_id": 1,
      "employer": "Proveedor Demo",
      "year": 2026,
      "month": 11,
      "amount": 900.00,
      "currency": "NIO",
      "status": "received",
      "received_amount": 900.00,
      "received_at": "2026-11-15T09:30:00Z"
    }
  ]
}
```

### Reglas

- `records_count` y `salary_count` son la cantidad de filas devueltas; `paid_count`, `pending_count` y `rejected_count` cuentan solo esos tres estados de registro, y `received_count` cuenta pagos de salario con `status: "received"`.
- `record_totals` y `salary_totals` agrupan por `currency` y suman `amount` con dos decimales. Nunca se suman monedas distintas.
- `closed_at` solo aparece cuando `closed` es `true`; el valor es una fecha RFC 3339. Un mes abierto devuelve `closed: false` sin `closed_at`.
- `child_id` filtra únicamente los registros de manutención: la API de pagos de salario no acepta ese filtro, así que `salary_payments` sigue cubriendo todo el mes.
- Los arrays vacíos se devuelven como `[]`, nunca `null`.
- `status` de un registro puede ser `paid`, `pending` o `rejected`; un valor distinto se cuenta en `records_count` pero no en los conteos por estado.
- La tool hace siempre **3 llamadas**: registros, pagos de salario y estado de cierre. Si cualquiera falla, responde error y no devuelve un resumen parcial.
- **Un mes vs un rango**: esta tool cubre **un solo mes** e incluye pagos de salario y cierre. Para varios meses, comparar categorías o hijos, o una serie mensual, usá `pension_finance_summary`.

### Errores

| Código | Cuándo |
|---|---|
| `invalid_period` | `period` no tiene formato `YYYY-MM`, el año está fuera de `1900..2100` o el mes fuera de `1..12` |
| `invalid_request` | `child_id` es `0` o negativo |
| `auth_failed` | API key inválida, revocada o rotada |
| `upstream_error` | Error de red, timeout o respuesta del servidor no interpretable |

## `pension_finance_summary`

Resume las finanzas de pensión en un **rango de meses**: totales por moneda y desgloses por categoría, hijo, estado y mes. Es de **solo lectura**, no modifica datos y hace **1 request** a `GET /api/pension/finance/summary`. No requiere `dry_run` ni la compuerta de escritura.

La regla central es la misma de todo el toolset: **nunca suma monedas distintas**. Cada corte (`totals`, `by_category`, `by_child`, `by_status` y `by_month`) tiene una fila por moneda.

Usala para períodos de varios meses o para comparar categorías e hijos. Para **un único mes** con pagos de salario y estado de cierre está `pension_month_summary`; para el listado CRUD de registros de un mes está `pension_records_list`.

### Anotaciones MCP

| Anotación | Valor |
|---|---|
| `readOnlyHint` | `true` |
| `openWorldHint` | `false` |

### Entrada

| Campo | Tipo | Obligatorio | Default | Regla |
|---|---|---|---|---|
| `from` | string | No | 11 meses antes del mes actual | `YYYY-MM`; año 1900–2100; debe enviarse junto con `to` |
| `to` | string | No | Mes actual en `P40LA_TIMEZONE` | `YYYY-MM`; año 1900–2100; debe enviarse junto con `from` |
| `child_id` | integer | No | — | Mayor que `0`; filtra por hijo |
| `category_id` | integer | No | — | Mayor que `0`; filtra por categoría de pensión (`pension_category_id`) |
| `status` | string | No | Todos | `pending`, `paid` o `rejected`; se normaliza a minúsculas; vacío = todos |
| `include_series` | boolean | No | `true` | `false` omite `by_month` de la respuesta |

`from` y `to` se envían **juntos o ninguno**: si falta uno, devuelve `invalid_range`. El rango es inclusivo y admite hasta **60 meses**; un rango invertido (`from` posterior a `to`) o mayor a 60 meses devuelve `invalid_period`.

```json
{
  "from": "2026-01",
  "to": "2026-03",
  "include_series": true
}
```

Con `child_id`, `category_id` o `status`, `filters` refleja los valores aplicados y todos los cortes se calculan sobre el subconjunto filtrado.

Sin `from` ni `to`, el rango por defecto son los **últimos 12 meses**, terminando en el mes actual.

### Ejemplo: salida

```json
{
  "range": {
    "from": "2026-01",
    "to": "2026-03",
    "months": 3
  },
  "filters": {
    "child_id": null,
    "category_id": null,
    "status": null
  },
  "records_count": 4,
  "totals": [
    {
      "currency": "NIO",
      "total": 350.00,
      "paid": 300.00,
      "pending": 50.00,
      "rejected": 0.00,
      "count": 3
    },
    {
      "currency": "USD",
      "total": 60.00,
      "paid": 60.00,
      "pending": 0.00,
      "rejected": 0.00,
      "count": 1
    }
  ],
  "by_category": [
    {
      "pension_category_id": 2,
      "category_name": "Colegio Demo",
      "currency": "NIO",
      "total": 350.00,
      "paid": 300.00,
      "pending": 50.00,
      "rejected": 0.00,
      "count": 3
    },
    {
      "pension_category_id": 3,
      "category_name": "Salud Demo",
      "currency": "USD",
      "total": 60.00,
      "paid": 60.00,
      "pending": 0.00,
      "rejected": 0.00,
      "count": 1
    }
  ],
  "by_child": [
    {
      "child_id": 1,
      "child_name": "Hijo Demo",
      "currency": "NIO",
      "total": 350.00,
      "paid": 300.00,
      "pending": 50.00,
      "rejected": 0.00,
      "count": 3
    },
    {
      "child_id": 1,
      "child_name": "Hijo Demo",
      "currency": "USD",
      "total": 60.00,
      "paid": 60.00,
      "pending": 0.00,
      "rejected": 0.00,
      "count": 1
    }
  ],
  "by_status": [
    {
      "status": "paid",
      "currency": "NIO",
      "total": 300.00,
      "count": 2
    },
    {
      "status": "paid",
      "currency": "USD",
      "total": 60.00,
      "count": 1
    },
    {
      "status": "pending",
      "currency": "NIO",
      "total": 50.00,
      "count": 1
    }
  ],
  "by_month": [
    {
      "period": "2026-01",
      "currency": "NIO",
      "total": 100.00,
      "paid": 100.00,
      "pending": 0.00,
      "rejected": 0.00,
      "count": 1
    },
    {
      "period": "2026-02",
      "currency": "NIO",
      "total": 50.00,
      "paid": 0.00,
      "pending": 50.00,
      "rejected": 0.00,
      "count": 1
    },
    {
      "period": "2026-03",
      "currency": "NIO",
      "total": 200.00,
      "paid": 200.00,
      "pending": 0.00,
      "rejected": 0.00,
      "count": 1
    },
    {
      "period": "2026-03",
      "currency": "USD",
      "total": 60.00,
      "paid": 60.00,
      "pending": 0.00,
      "rejected": 0.00,
      "count": 1
    }
  ]
}
```

### Reglas

- **Todo por moneda**: no hay un total global. Para responder «cuánto se pagó en total» hay que dar una cifra por moneda, nunca la suma de `NIO` + `USD`.
- `records_count` es la cantidad de registros incluidos en el rango y los filtros; coincide con la suma de `count` de `totals`.
- `totals` trae una fila por moneda con `total`, `paid`, `pending`, `rejected` y `count`.
- `by_category`, `by_child` y `by_month` repiten el desglose por estado; `by_status` solo trae `total` y `count` porque el estado ya está en la fila.
- `by_category` se ordena por `total` descendente; `by_child` por nombre y moneda; `by_status` por `paid`, `pending`, `rejected` y luego moneda; `by_month` por período y moneda; `totals` por moneda.
- Los montos se redondean a dos decimales. `rejected` suma los registros rechazados y **no** se descuenta de `total`.
- `filters` refleja solo lo aplicado: `child_id`, `category_id` y `status` quedan en `null` cuando no se filtraron.
- Con `include_series: false` el campo `by_month` **no aparece** en la respuesta (no se devuelve como `[]`); los demás cortes se calculan igual.
- Sin registros en el rango, `records_count` es `0` y los arrays son `[]`; no es un error.
- Los arrays vacíos se devuelven como `[]`, nunca `null`.
- La tool hace **1 request**; no consulta cierre, salarios ni comprobantes.
- **Privacidad**: no devuelve `payment_reference`, `notes`, comprobantes ni rutas; solo agregados y los nombres de hijo y categoría necesarios para desambiguar.

### Errores

| Código | Cuándo |
|---|---|
| `invalid_range` | Se envía solo uno de `from`/`to`, alguno no tiene formato `YYYY-MM`, o el año sale de `1900..2100` |
| `invalid_filter` | `child_id` o `category_id` es `0` o negativo, o `status` está fuera de `pending`, `paid` y `rejected` |
| `invalid_period` | `from` es posterior a `to` o el rango supera los 60 meses (lo valida el backend) |
| `auth_failed` | API key inválida, revocada o rotada |
| `upstream_error` | Error de red, timeout o respuesta no interpretable |

## `pension_catalogs_list`

Devuelve los catálogos necesarios para operar pensión: hijos, categorías de pensión (conceptos o **tipos de pago**, con su descripción), salarios, configuraciones de generación automática, monedas y **formas de pago**. Solo lectura. No recibe parámetros.

Desde SPEC-179 suma `payment_methods` y el campo `description` de cada categoría. Es la llamada obligatoria antes de crear o pagar un registro: entrega los IDs válidos de hijo, categoría y moneda, y el enum de `payment_method`.

### Entrada

La tool no recibe campos: se llama con un objeto vacío.

### Ejemplo

```json
{}
```

### Salida

```json
{
  "children": [
    {
      "id": 1,
      "first_name": "Hijo",
      "last_name": "Demo",
      "birth_date": "2015-06-01"
    }
  ],
  "pension_categories": [
    {
      "id": 2,
      "name": "Colegio Demo",
      "description": "Educación",
      "share_percent": 100,
      "currency": "NIO",
      "auto_generate": false
    }
  ],
  "salaries": [
    {
      "id": 1,
      "employer": "Proveedor Demo",
      "amount": 900.00,
      "currency_id": 1,
      "payment_day": 15,
      "active": true
    }
  ],
  "configs": [
    {
      "id": 1,
      "child_id": 1,
      "child_name": "Hijo Demo",
      "pension_category_id": 2,
      "category_name": "Colegio Demo",
      "amount": 100.00,
      "currency": "NIO",
      "is_active": true,
      "auto_generate": true
    }
  ],
  "currencies": [
    {
      "id": 1,
      "code": "NIO",
      "name": "Córdoba",
      "symbol": "C$"
    }
  ],
  "payment_methods": [
    { "value": "bank_transfer", "label": "Transferencia bancaria" },
    { "value": "cash", "label": "Efectivo" },
    { "value": "check", "label": "Cheque" },
    { "value": "mobile", "label": "Pago móvil" },
    { "value": "other", "label": "Otro" }
  ]
}
```

### Reglas

- Cada catálogo es una lista independiente; si uno viene vacío se devuelve `[]`.
- La tool hace **5 llamadas** (una por catálogo). Si una falla, responde error y no devuelve un resultado parcial.
- `payment_methods` es una lista **estática de cinco formas de pago** con `value` (lo que se envía en `payment_method`) y `label` en español (lo que se muestra al usuario). No hay tabla, endpoint ni migración: la lista vive en la tool y **replica el enum de la web** (`RegistrosPage.tsx`). Si la UI agrega una forma de pago, hay que actualizar la tool en el mismo cambio; es un acoplamiento conocido.
- Los campos son una **allowlist**: se omiten notas, comprobantes, referencias de pago y marcas de tiempo que la API sí devuelve.
- `share_percent` es el porcentaje de participación de la categoría; `auto_generate` indica si la configuración genera registros automáticamente.
- `currency_id` de un salario se resuelve con el catálogo `currencies` de la misma respuesta.
- `description` de una categoría puede venir vacía u omitida; no es obligatoria.

### Errores

| Código | Cuándo |
|---|---|
| `auth_failed` | API key inválida, revocada o rotada |
| `upstream_error` | Error de red, timeout o respuesta del servidor no interpretable |

## `pension_records_create`

Crea **un** registro de manutención (`support_records`) para un hijo, una categoría de pensión y un período, con monto y moneda. Es una tool de **escritura** con `dry_run=true` por defecto y depende de la compuerta.

Antes de escribir —también en la vista previa— consulta `GET /api/pension/closing/{year}/{month}` y `GET /api/pension/records?year&month&child_id`, y falla temprano con `month_closed` o `duplicate_record`. El duplicado se busca entre **todos los estados** del hijo en el período (`pending`, `paid` y `rejected`), comparando la categoría.

### Anotaciones MCP

| Anotación | Valor |
|---|---|
| `readOnlyHint` | `false` |
| `destructiveHint` | `false` (es un alta aditiva) |
| `idempotentHint` | `false` (repetir no crea otro registro: devuelve `duplicate_record`) |
| `openWorldHint` | `false` |

### Entrada

| Campo | Tipo | Obligatorio | Default | Regla |
|---|---|---|---|---|
| `child_id` | integer | Sí | — | Mayor que `0`; obtenelo de `pension_catalogs_list` |
| `pension_category_id` | integer | Sí | — | Mayor que `0`; obtenelo de `pension_catalogs_list` |
| `period` | string | No | Mes actual en `P40LA_TIMEZONE` | `YYYY-MM`; año 2000–2100 |
| `amount` | number | Sí | — | Mayor que `0` |
| `currency` | string | No | `NIO` | 3 letras ASCII; se normaliza a mayúsculas |
| `notes` | string | No | `""` | Se recorta (`trim`); máximo 500 caracteres |
| `dry_run` | boolean | No | `true` | `false` exige `P40LA_MCP_ALLOW_WRITES=true`; en HTTP también `P40LA_MCP_REMOTE_WRITES=true` |

```json
{
  "child_id": 1,
  "pension_category_id": 2,
  "period": "2026-12",
  "amount": 150.00,
  "currency": "NIO",
  "notes": "Cuota de diciembre",
  "dry_run": true
}
```

### Ejemplo: vista previa

Con `dry_run=true` no se escribe: devuelve `created: false`, `status: "pending"` y los valores validados. `record` se omite porque todavía no existe.

```json
{
  "dry_run": true,
  "created": false,
  "child_id": 1,
  "pension_category_id": 2,
  "period": "2026-12",
  "year": 2026,
  "month": 12,
  "amount": 150.00,
  "currency": "NIO",
  "status": "pending",
  "notes": "Cuota de diciembre",
  "month_closed": false,
  "message": "Se creará un registro de 150.00 NIO para el hijo 1 y la categoría 2 en 2026-12."
}
```

### Ejemplo: ejecución

Con `dry_run=false` y la compuerta activa, la tool llama `POST /api/pension/records` con `child_id`, `pension_category_id`, `year`, `month`, `amount`, `currency`, `notes` y el header `X-P40LA-Source: mcp`. Devuelve `created: true` y el registro creado con `id`, `child_name`, `category_name`, `period` y `has_proof: false`.

```json
{
  "dry_run": false,
  "created": true,
  "child_id": 1,
  "pension_category_id": 2,
  "period": "2026-12",
  "year": 2026,
  "month": 12,
  "amount": 150.00,
  "currency": "NIO",
  "status": "pending",
  "notes": "Cuota de diciembre",
  "month_closed": false,
  "record": {
    "id": 10,
    "child_id": 1,
    "child_name": "Hijo Demo",
    "pension_category_id": 2,
    "category_name": "Colegio Demo",
    "year": 2026,
    "month": 12,
    "period": "2026-12",
    "amount": 150.00,
    "currency": "NIO",
    "status": "pending",
    "paid_at": null,
    "payment_method": null,
    "payment_reference": null,
    "evidence_notes": null,
    "notes": "Cuota de diciembre",
    "has_proof": false,
    "original_amount": null,
    "original_currency": null,
    "exchange_rate": null
  },
  "message": "Registro de Colegio Demo para Hijo Demo de 2026-12 creado por 150.00 NIO."
}
```

### Reglas

- **Una entidad por llamada**: no hay alta masiva ni generación del mes.
- La vista previa **sí** consulta el cierre y el duplicado; un mes cerrado o un registro existente fallan antes de mostrar el resumen y nunca escriben.
- El `hint` de `duplicate_record` incluye el `id` del registro existente y las tools para operarlo: `pension_records_pay` para pagarlo o `pension_records_update` para editarlo.
- Si el `POST` devuelve `409 duplicate_record` por una carrera entre la lectura y la escritura, la tool devuelve el mismo código **sin** inventar un `id`.
- `invalid_child` e `invalid_category` los valida el backend al ejecutar (`dry_run=false`); la vista previa no comprueba la existencia del hijo ni de la categoría.
- La moneda **no** se compara con la de la categoría (la UI tampoco lo hace). Podés leer la moneda de la categoría en `pension_catalogs_list`.
- `dry_run=true` funciona aunque las escrituras estén deshabilitadas. La compuerta se evalúa **después** de las validaciones y la vista previa.
- **Privacidad**: el alta no devuelve notas internas, comprobantes ni rutas; `notes` es texto que el usuario decidió guardar.
- La ejecución hace como máximo 3 requests HTTP.

### Errores

| Código | Cuándo |
|---|---|
| `invalid_request` | `child_id`, `pension_category_id` o `amount` ausentes o `<= 0`; `notes` supera los 500 caracteres |
| `invalid_period` | `period` no tiene formato `YYYY-MM` o el año está fuera de `2000..2100` |
| `invalid_currency` | `currency` no son 3 letras ASCII |
| `month_closed` | El período está cerrado; se detecta en la vista previa y en la ejecución |
| `duplicate_record` | Ya existe un registro para ese hijo, categoría y período (el `hint` trae el `id`) |
| `invalid_child` | El hijo no existe; lo devuelve el backend al ejecutar |
| `invalid_category` | La categoría no existe; la devuelve el backend al ejecutar |
| `writes_disabled` | `dry_run=false` con la compuerta de escritura apagada |
| `auth_failed` | API key inválida, revocada o rotada |
| `upstream_error` | Error de red, timeout o respuesta no interpretable |

## `pension_records_list`

Lista los registros de pensión de un período con filtros opcionales por hijo y estado, y devuelve **totales por moneda** del conjunto filtrado. Es la tool de **lectura** del CRUD; hace **1 request** a `GET /api/pension/records?year&month&child_id`.

### Anotaciones MCP

| Anotación | Valor |
|---|---|
| `readOnlyHint` | `true` |
| `openWorldHint` | `false` |

### Entrada

| Campo | Tipo | Obligatorio | Default | Regla |
|---|---|---|---|---|
| `period` | string | No | Mes actual en `P40LA_TIMEZONE` | `YYYY-MM`; año 2000–2100 |
| `child_id` | integer | No | — | Mayor que `0`; filtra por hijo |
| `status` | string | No | Todos | `pending`, `paid` o `rejected`; vacío = todos |

```json
{
  "period": "2026-12",
  "child_id": 1,
  "status": "pending"
}
```

### Ejemplo: salida

```json
{
  "period": "2026-12",
  "year": 2026,
  "month": 12,
  "count": 1,
  "records": [
    {
      "id": 10,
      "child_id": 1,
      "child_name": "Hijo Demo",
      "pension_category_id": 2,
      "category_name": "Colegio Demo",
      "year": 2026,
      "month": 12,
      "period": "2026-12",
      "amount": 150.00,
      "currency": "NIO",
      "status": "pending",
      "paid_at": null,
      "payment_method": null,
      "payment_reference": null,
      "evidence_notes": null,
      "notes": "Cuota de diciembre",
      "has_proof": false,
      "original_amount": null,
      "original_currency": null,
      "exchange_rate": null
    }
  ],
  "totals": [
    {
      "currency": "NIO",
      "amount": 150.00,
      "count": 1
    }
  ]
}
```

### Reglas

- El filtro `status` se aplica en la tool sobre la respuesta del backend; un valor fuera del enum devuelve `invalid_request`.
- Sin coincidencias devuelve `records: []`, `count: 0` y `totals: []`, sin error.
- `totals` agrupa por `currency` el conjunto **ya filtrado** y suma `amount` a dos decimales. Nunca suma monedas distintas.
- `count` es la cantidad de registros devueltos, no la del período completo.
- Los arrays vacíos se devuelven como `[]`, nunca `null`.

### Diferencia con `pension_month_summary`

| | `pension_records_list` | `pension_month_summary` |
|---|---|---|
| Alcance | Solo registros de manutención | Registros + pagos de salario + cierre |
| Filtro por estado | Sí (`pending`, `paid`, `rejected`) | No (solo conteos por estado) |
| DTO | Completo (`recordView`) | Proyección reducida |
| Requests | 1 | 3 |

Usá `pension_records_list` para revisar y elegir registros antes de editar, pagar o borrar; usá `pension_month_summary` para el panorama del mes con salarios y cierre. Para **varios meses** o agregados por categoría, hijo o serie mensual, usá `pension_finance_summary`.

### Errores

| Código | Cuándo |
|---|---|
| `invalid_period` | `period` inválido o fuera de rango |
| `invalid_request` | `child_id <= 0` o `status` fuera del enum |
| `auth_failed` | API key inválida, revocada o rotada |
| `upstream_error` | Error de red, timeout o respuesta no interpretable |

## `pension_records_get`

Devuelve **un** registro por `record_id` con las relaciones resueltas (`child_name`, `category_name`) y `has_proof`. Es de **lectura** y hace **1 request** a `GET /api/pension/records/{id}`.

Nunca devuelve `proof_file_name` ni la ruta del comprobante: solo el booleano `has_proof`.

### Anotaciones MCP

| Anotación | Valor |
|---|---|
| `readOnlyHint` | `true` |
| `openWorldHint` | `false` |

### Entrada

| Campo | Tipo | Obligatorio | Regla |
|---|---|---|---|
| `record_id` | integer | Sí | Mayor que `0`; obtenelo de `pension_records_list` |

```json
{
  "record_id": 10
}
```

### Ejemplo: salida

```json
{
  "id": 10,
  "child_id": 1,
  "child_name": "Hijo Demo",
  "pension_category_id": 2,
  "category_name": "Colegio Demo",
  "year": 2026,
  "month": 12,
  "period": "2026-12",
  "amount": 150.00,
  "currency": "NIO",
  "status": "pending",
  "paid_at": null,
  "payment_method": null,
  "payment_reference": null,
  "evidence_notes": null,
  "notes": "Cuota de diciembre",
  "has_proof": false,
  "original_amount": null,
  "original_currency": null,
  "exchange_rate": null
}
```

### Reglas

- El DTO es el mismo de todas las tools (`recordView`): incluye `period` derivado de `year`/`month`, los campos de pago y la conversión opcional.
- `has_proof` es `true` cuando el registro tiene un comprobante adjunto en la web. El nombre del archivo y su ruta se omiten siempre.
- `paid_at` es RFC 3339 cuando existe; los campos opcionales se devuelven como `null`.
- Un `record_id` inexistente devuelve `not_found`, no una lista vacía.

### Errores

| Código | Cuándo |
|---|---|
| `invalid_request` | `record_id` ausente, `0` o negativo |
| `not_found` | El registro no existe |
| `auth_failed` | API key inválida, revocada o rotada |
| `upstream_error` | Error de red, timeout o respuesta no interpretable |

## `pension_records_update`

Edita el monto, la categoría o las notas de **un** registro **`pending`** con **merge parcial**: los campos que no envíes conservan su valor actual. Es una tool de **escritura** con `dry_run=true` por defecto y depende de la compuerta.

**No cambia el estado ni registra pagos**; para pagar usá `pension_records_pay`. No opera sobre registros `paid` o `rejected`: esos se reactivan desde la web.

La tool lee el registro (`GET /api/pension/records/{id}`), exige `status = "pending"` y un mes abierto, y envía `PUT /api/pension/records/{id}` con los **tres** campos resueltos. El backend reemplaza `notes` por el valor recibido; el merge previo evita borrar las notas cuando no se envían.

### Anotaciones MCP

| Anotación | Valor |
|---|---|
| `readOnlyHint` | `false` |
| `destructiveHint` | `true` (reemplaza los valores del registro) |
| `idempotentHint` | `true` (reenviar el mismo merge deja el mismo estado) |
| `openWorldHint` | `false` |

### Entrada

| Campo | Tipo | Obligatorio | Default | Regla |
|---|---|---|---|---|
| `record_id` | integer | Sí | — | Mayor que `0`; debe existir y estar `pending` |
| `amount` | number | No | Valor actual | Mayor que `0` si se envía |
| `pension_category_id` | integer | No | Valor actual | Mayor que `0` si se envía; no puede duplicar el período del hijo |
| `notes` | string | No | Valor actual | Máximo 500; `""` vacía las notas |
| `dry_run` | boolean | No | `true` | `false` exige `P40LA_MCP_ALLOW_WRITES=true`; en HTTP también `P40LA_MCP_REMOTE_WRITES=true` |

Al menos uno de `amount`, `pension_category_id` o `notes` debe estar presente; si no, `invalid_request`.

```json
{
  "record_id": 10,
  "amount": 175.00,
  "pension_category_id": 2,
  "notes": "Ajuste por aumento",
  "dry_run": true
}
```

### Ejemplo: vista previa

Devuelve `updated: false`, el estado actual en `before` y el resultado proyectado en `after`. Si cambiás la categoría, `category_name` del `after` queda vacío porque la tool no resuelve el nombre nuevo sin otra llamada.

```json
{
  "dry_run": true,
  "updated": false,
  "record_id": 10,
  "before": {
    "amount": 150.00,
    "category_name": "Colegio Demo",
    "notes": "Cuota de diciembre"
  },
  "after": {
    "id": 10,
    "child_id": 1,
    "child_name": "Hijo Demo",
    "pension_category_id": 2,
    "category_name": "Colegio Demo",
    "year": 2026,
    "month": 12,
    "period": "2026-12",
    "amount": 175.00,
    "currency": "NIO",
    "status": "pending",
    "paid_at": null,
    "payment_method": null,
    "payment_reference": null,
    "evidence_notes": null,
    "notes": "Ajuste por aumento",
    "has_proof": false,
    "original_amount": null,
    "original_currency": null,
    "exchange_rate": null
  },
  "message": "Se actualizará el registro 10 de 2026-12: monto 175.00 NIO, categoría 2."
}
```

### Ejemplo: ejecución

Con `dry_run=false` y la compuerta activa, la tool envía el `PUT` con el header `X-P40LA-Source: mcp` y devuelve `updated: true` y `after` con los valores ya persistidos (incluido el `category_name` resuelto).

```json
{
  "dry_run": false,
  "updated": true,
  "record_id": 10,
  "before": {
    "amount": 150.00,
    "category_name": "Colegio Demo",
    "notes": "Cuota de diciembre"
  },
  "after": {
    "id": 10,
    "child_id": 1,
    "child_name": "Hijo Demo",
    "pension_category_id": 2,
    "category_name": "Colegio Demo",
    "year": 2026,
    "month": 12,
    "period": "2026-12",
    "amount": 175.00,
    "currency": "NIO",
    "status": "pending",
    "paid_at": null,
    "payment_method": null,
    "payment_reference": null,
    "evidence_notes": null,
    "notes": "Ajuste por aumento",
    "has_proof": false,
    "original_amount": null,
    "original_currency": null,
    "exchange_rate": null
  },
  "message": "Registro 10 de 2026-12 actualizado a 175.00 NIO."
}
```

### Reglas

- **Solo `pending`**: un registro `paid` o `rejected` devuelve `invalid_status` con `hint` a la web.
- **Solo mes abierto**: se consulta el cierre del período del registro; un mes cerrado devuelve `month_closed`.
- El merge es obligatorio porque el backend usa semántica de reemplazo: si sólo enviás `amount`, la tool reenvía la categoría y las notas actuales.
- `notes: ""` limpia las notas; `notes` ausente las conserva.
- La vista previa **no** consulta el `UNIQUE`: el choque de categoría se detecta al ejecutar, cuando el servicio valida `(child_id, pension_category_id, year, month)` excluyendo el propio registro, y devuelve `duplicate_record`.
- Reenviar la misma edición vuelve a escribir el `PUT`, aunque el estado final sea el mismo.
- `invalid_category` lo devuelve el backend al ejecutar si la categoría no existe.
- La tool hace **2 requests** en la vista previa (lectura + cierre) y **3** al ejecutar (agrega el `PUT`).
- **Privacidad**: no devuelve `proof_file_name` ni rutas; `notes` es texto del usuario.

### Errores

| Código | Cuándo |
|---|---|
| `invalid_request` | `record_id` ausente o `<= 0`; ningún campo editable; `amount <= 0`; categoría `<= 0`; `notes` supera los 500 caracteres |
| `not_found` | El registro no existe |
| `invalid_status` | El registro está `paid` o `rejected` |
| `duplicate_record` | El cambio de categoría choca con otro registro del mismo hijo y período |
| `invalid_category` | La categoría nueva no existe |
| `month_closed` | El período del registro está cerrado |
| `writes_disabled` | `dry_run=false` con la compuerta de escritura apagada |
| `auth_failed` | API key inválida, revocada o rotada |
| `upstream_error` | Error de red, timeout o respuesta no interpretable |

## `pension_records_delete`

Elimina **un** registro `pending` de un mes abierto. Es una tool de **escritura** con `dry_run=true` por defecto y depende de la compuerta. Usa el endpoint nuevo `DELETE /api/pension/records/{id}` (SPEC-179).

**No borra** registros `paid` ni `rejected`: para esos devuelve `invalid_status` con `hint` a la web. Es un borrado físico (el esquema no tiene soft delete); el backend borra además el comprobante en disco best-effort si existiera.

### Anotaciones MCP

| Anotación | Valor |
|---|---|
| `readOnlyHint` | `false` |
| `destructiveHint` | `true` (borra el registro) |
| `idempotentHint` | `true` (el estado final no cambia; el segundo intento devuelve `not_found`) |
| `openWorldHint` | `false` |

### Entrada

| Campo | Tipo | Obligatorio | Default | Regla |
|---|---|---|---|---|
| `record_id` | integer | Sí | — | Mayor que `0`; debe existir y estar `pending` |
| `dry_run` | boolean | No | `true` | `false` exige `P40LA_MCP_ALLOW_WRITES=true`; en HTTP también `P40LA_MCP_REMOTE_WRITES=true` |

```json
{
  "record_id": 10,
  "dry_run": true
}
```

### Ejemplo: vista previa

```json
{
  "dry_run": true,
  "deleted": false,
  "record_id": 10,
  "period": "2026-12",
  "status": "pending",
  "amount": 150.00,
  "currency": "NIO",
  "notes": "Cuota de diciembre",
  "message": "Se eliminará el registro pendiente 10 de 2026-12 por 150.00 NIO."
}
```

### Ejemplo: ejecución

Con `dry_run=false` y la compuerta activa, la tool llama `DELETE /api/pension/records/10` con `X-P40LA-Source: mcp` y devuelve `deleted: true`.

```json
{
  "dry_run": false,
  "deleted": true,
  "record_id": 10,
  "period": "2026-12",
  "status": "pending",
  "amount": 150.00,
  "currency": "NIO",
  "notes": "Cuota de diciembre",
  "message": "Registro 10 de 2026-12 eliminado."
}
```

### Reglas

- **Solo `pending`**: `paid` y `rejected` devuelven `invalid_status` y no llaman al `DELETE`.
- **Solo mes abierto**: el cierre se consulta siempre, también en la vista previa; un mes cerrado devuelve `month_closed` sin escribir.
- La tool lee el registro y consulta el cierre antes de borrar: **2 requests** en la vista previa y **3** al ejecutar (agrega el `DELETE`).
- Un `record_id` inexistente devuelve `not_found`. Un segundo borrado del mismo `id` también devuelve `not_found`, porque el registro ya no está.
- No borra hijos, categorías, pagos de salario ni registros de otros períodos.
- El endpoint responde `200 {"message":"Registro eliminado"}`; sus errores (`404 not_found`, `409 invalid_status`, `409 month_closed`, `400 invalid_id`) se mapean a los códigos de la tool.
- **Privacidad**: la vista previa muestra el monto y las notas del registro, no el comprobante ni su ruta.

### Errores

| Código | Cuándo |
|---|---|
| `invalid_request` | `record_id` ausente, `0` o negativo |
| `not_found` | El registro no existe (incluido el segundo intento) |
| `invalid_status` | El registro está `paid` o `rejected` |
| `month_closed` | El período del registro está cerrado |
| `writes_disabled` | `dry_run=false` con la compuerta de escritura apagada |
| `auth_failed` | API key inválida, revocada o rotada |
| `upstream_error` | Error de red, timeout o respuesta no interpretable |

## `pension_records_pay`

Marca como **pagado** **un** registro `pending`, por el **monto completo** del registro, con fecha, forma de pago, referencia y notas. Es una tool de **escritura** con `dry_run=true` por defecto y depende de la compuerta (SPEC-179).

> **Registro de pensión vs factura de servicio**: `pension_records_pay` opera `support_records`. Para facturas de servicios usá `bills_pay`; para cuotas de deuda, `debt_bills_pay`.

Antes de escribir, la tool lee el registro (`GET /api/pension/records/{id}`). Si ya está `paid`, devuelve `already_paid` **sin** llamar al `POST`; si está `rejected`, devuelve `invalid_status`; si el mes está cerrado, `month_closed`.

### Anotaciones MCP

| Anotación | Valor |
|---|---|
| `readOnlyHint` | `false` |
| `destructiveHint` | `true` (el pago no se revierte desde la API ni por MCP) |
| `idempotentHint` | `true` (repetir devuelve `already_paid` sin escribir) |
| `openWorldHint` | `false` |

### Entrada

| Campo | Tipo | Obligatorio | Default | Regla |
|---|---|---|---|---|
| `record_id` | integer | Sí | — | Mayor que `0`; el registro debe existir |
| `paid_at` | string | No | Hoy en `P40LA_TIMEZONE` | `YYYY-MM-DD`; no puede ser futuro |
| `payment_method` | string | No | `""` | Enum `bank_transfer`, `cash`, `check`, `mobile` u `other` (ver `pension_catalogs_list`) |
| `payment_reference` | string | No | `""` | Se recorta (`trim`); máximo 255 caracteres |
| `evidence_notes` | string | No | `""` | Se recorta (`trim`); máximo 1000 caracteres |
| `original_amount` | number | No | — | Mayor que `0`; exige `original_currency` |
| `original_currency` | string | No | — | 3 letras ASCII; si es `NIO`, el backend limpia la conversión |
| `exchange_rate` | number | No | — | Mayor que `0` |
| `dry_run` | boolean | No | `true` | `false` exige `P40LA_MCP_ALLOW_WRITES=true`; en HTTP también `P40LA_MCP_REMOTE_WRITES=true` |

```json
{
  "record_id": 10,
  "paid_at": "2026-12-05",
  "payment_method": "bank_transfer",
  "payment_reference": "demo-reference-001",
  "evidence_notes": "Transferencia demo",
  "dry_run": true
}
```

### Ejemplo: vista previa

Devuelve `paid: false`, `status: "pending"`, el registro actual y los datos de pago propuestos. No escribe.

```json
{
  "dry_run": true,
  "paid": false,
  "status": "pending",
  "record": {
    "id": 10,
    "child_id": 1,
    "child_name": "Hijo Demo",
    "pension_category_id": 2,
    "category_name": "Colegio Demo",
    "year": 2026,
    "month": 12,
    "period": "2026-12",
    "amount": 150.00,
    "currency": "NIO",
    "status": "pending",
    "paid_at": null,
    "payment_method": null,
    "payment_reference": null,
    "evidence_notes": null,
    "notes": "Cuota de diciembre",
    "has_proof": false,
    "original_amount": null,
    "original_currency": null,
    "exchange_rate": null
  },
  "paid_at": "2026-12-05",
  "payment_method": "bank_transfer",
  "payment_reference": "demo-reference-001",
  "message": "Se marcará como pagado el registro 10 (Colegio Demo, 2026-12) el 2026-12-05."
}
```

### Ejemplo: ejecución

Con `dry_run=false` y la compuerta activa, la tool llama `POST /api/pension/records/{id}/mark-paid` con los campos de pago y el header `X-P40LA-Source: mcp`, y devuelve `paid: true`, `status: "paid"` y el registro actualizado.

```json
{
  "dry_run": false,
  "paid": true,
  "status": "paid",
  "record": {
    "id": 10,
    "child_id": 1,
    "child_name": "Hijo Demo",
    "pension_category_id": 2,
    "category_name": "Colegio Demo",
    "year": 2026,
    "month": 12,
    "period": "2026-12",
    "amount": 150.00,
    "currency": "NIO",
    "status": "paid",
    "paid_at": "2026-12-05T14:30:00Z",
    "payment_method": "bank_transfer",
    "payment_reference": "demo-reference-001",
    "evidence_notes": "Transferencia demo",
    "notes": "Cuota de diciembre",
    "has_proof": false,
    "original_amount": null,
    "original_currency": null,
    "exchange_rate": null
  },
  "paid_at": "2026-12-05",
  "payment_method": "bank_transfer",
  "payment_reference": "demo-reference-001",
  "message": "Registro 10 (Colegio Demo, 2026-12) marcado como pagado el 2026-12-05."
}
```

El backend dispara además una **notificación email/Telegram** (`SendRecordPaid`) como efecto lateral best-effort. La tool **no** la espera ni confirma su entrega, y no sube comprobantes.

### Ejemplo: registro ya pagado

`already_paid` **no es un error**: la tool no vuelve a escribir y devuelve `paid: false` con la fecha y la referencia existentes.

```json
{
  "dry_run": true,
  "paid": false,
  "status": "already_paid",
  "record": {
    "id": 10,
    "child_id": 1,
    "child_name": "Hijo Demo",
    "pension_category_id": 2,
    "category_name": "Colegio Demo",
    "year": 2026,
    "month": 12,
    "period": "2026-12",
    "amount": 150.00,
    "currency": "NIO",
    "status": "paid",
    "paid_at": "2026-12-04T10:00:00Z",
    "payment_method": "bank_transfer",
    "payment_reference": "demo-reference-001",
    "evidence_notes": "Transferencia demo",
    "notes": "Cuota de diciembre",
    "has_proof": false,
    "original_amount": null,
    "original_currency": null,
    "exchange_rate": null
  },
  "paid_at": "2026-12-04",
  "payment_method": "bank_transfer",
  "payment_reference": "demo-reference-001",
  "message": "El registro 10 ya estaba pagado el 2026-12-04."
}
```

### Reglas

- **Un registro por llamada**: no hay pago masivo, por rango ni por período.
- **Sin monto ni pagos parciales**: la tool no acepta `amount`; siempre paga el monto completo del registro.
- **Sin archivos**: no sube, descarga ni borra comprobantes; el flujo de comprobantes sigue en la web.
- **Solo `pending`**: `rejected` devuelve `invalid_status`; `paid` devuelve `already_paid` (no-error) y no escribe. `already_paid` también se devuelve en `dry_run=false`, sin llamar al `POST`.
- **Solo mes abierto**: el cierre se consulta también en la vista previa; un mes cerrado devuelve `month_closed` sin escribir.
- `paid_at` debe ser `YYYY-MM-DD` y no futuro; el default es hoy en `P40LA_TIMEZONE`. Una fecha inválida o futura devuelve `invalid_paid_at` con la fecha de hoy en el `hint`.
- `payment_method` vacío se acepta (el campo es opcional); un valor fuera del enum de cinco formas devuelve `invalid_payment_method`. El enum vive en la tool y replica el de la UI: descubrilo con `pension_catalogs_list`.
- `payment_reference` admite hasta **255** caracteres y `evidence_notes` hasta **1000**, después del `trim`.
- **Conversión opcional**: `original_amount` exige `original_currency`; `exchange_rate` debe ser mayor que `0` si se envía. Si `original_currency` es `NIO`, el backend limpia la conversión y el registro queda sin `original_amount`, `original_currency` ni `exchange_rate`.
- La tool lee el registro antes de escribir. Si por una carrera entre la lectura y el `POST` el registro ya se hubiera pagado, el backend **sobrescribe** la fecha; no reintentes un pago en paralelo.
- Los estados de resultado son `pending` (vista previa), `paid` (ejecución) y `already_paid` (no-error).
- **Privacidad**: `payment_reference` puede ser una **referencia bancaria**. No la loguees, no la pegues en issues ni la reproduzcas en capturas. La tool nunca devuelve comprobantes ni rutas.
- La ejecución hace **3 requests** HTTP (lectura + cierre + pago). La vista previa hace 2; si el registro ya está pagado o rechazado, la tool termina en 1 request.

### Errores

| Código | Cuándo |
|---|---|
| `invalid_request` | `record_id` ausente o `<= 0`; `payment_reference` > 255; `evidence_notes` > 1000; `original_amount <= 0`; `original_amount` sin `original_currency`; `exchange_rate <= 0` |
| `invalid_paid_at` | `paid_at` no tiene formato `YYYY-MM-DD` o es una fecha futura |
| `invalid_payment_method` | `payment_method` fuera del enum de cinco formas |
| `invalid_currency` | `original_currency` no son 3 letras ASCII |
| `not_found` | El registro no existe |
| `invalid_status` | El registro está `rejected`; se reactiva desde la web |
| `month_closed` | El período del registro está cerrado |
| `writes_disabled` | `dry_run=false` con la compuerta de escritura apagada |
| `auth_failed` | API key inválida, revocada o rotada |
| `upstream_error` | Error de red, timeout o respuesta no interpretable |

`already_paid` **no** aparece en la tabla: es un resultado no-error con `status: "already_paid"` y `paid: false`.

## DTO de registro (`recordView`)

Las tools de registros (`create`, `list`, `get`, `update` y `pay`) devuelven el mismo DTO:

```json
{
  "id": 10,
  "child_id": 1,
  "child_name": "Hijo Demo",
  "pension_category_id": 2,
  "category_name": "Colegio Demo",
  "year": 2026,
  "month": 12,
  "period": "2026-12",
  "amount": 150.00,
  "currency": "NIO",
  "status": "pending",
  "paid_at": null,
  "payment_method": null,
  "payment_reference": null,
  "evidence_notes": null,
  "notes": "Cuota de diciembre",
  "has_proof": false,
  "original_amount": null,
  "original_currency": null,
  "exchange_rate": null
}
```

Se omiten `proof_file_name`, las rutas de archivo y los campos internos (`created_at`, `updated_at`).

## Privacidad y datos ocultos

Todas las tools de pensión proyectan una allowlist de campos (`SEC-NO-PII`). No exponen:

- `proof_file_name`: el nombre del archivo de comprobante.
- Rutas de archivo, binarios ni descargas.
- `payment_reference` de otros registros en las lecturas de resumen: `pension_month_summary` y `pension_finance_summary` la omiten, y `pension_records_list`/`get` la devuelven solo del registro consultado.
- Campos internos de hijos, categorías, salarios y configuraciones.

`pension_finance_summary` devuelve solo agregados y los nombres de hijo y categoría; no incluye notas, referencias de pago ni comprobantes.

Los hijos devuelven `first_name`, `last_name` y `birth_date`: son datos personales. Usalos solo para desambiguar y no los reproduzcas en respuestas extensas, logs ni capturas.

`payment_reference` y `evidence_notes` pueden contener datos del banco o del comprobante. La auditoría MCP registra `tool`, `result` y `duration_ms`, **nunca** los argumentos; aun así, no pegues esos valores en issues, specs, PRs ni capturas (`SEC-LOGS`).

## Errores comunes y compuerta de escritura

| Código | Qué significa |
|---|---|
| `writes_disabled` | `dry_run=false` sin la compuerta de escritura habilitada; la tool no llama al backend |
| `auth_failed` | API key inválida, revocada o rotada |
| `upstream_error` | Falla de red, timeout o respuesta no interpretable |
| `invalid_request` | Entrada inválida (IDs, montos, longitudes) |
| `invalid_period` | Período fuera de `YYYY-MM` o del rango 2000–2100 |
| `month_closed` | El mes está cerrado y no admite cambios |
| `not_found` | El registro no existe |
| `invalid_status` | El registro no está `pending` para la operación pedida |

Las cuatro tools de escritura (`create`, `update`, `delete` y `pay`) declaran `dry_run` con **`true` por defecto**:

- Un `dry_run=true` funciona aunque las escrituras estén deshabilitadas.
- En **stdio**, para ejecutar cambios se necesitan **dos** condiciones: `dry_run=false` y `P40LA_MCP_ALLOW_WRITES=true`.
- En **HTTP**, se agrega una tercera: `P40LA_MCP_REMOTE_WRITES=true`.
- Sin la compuerta, la tool devuelve:

```json
{
  "error": "writes_disabled",
  "message": "Las escrituras están deshabilitadas en este servidor MCP.",
  "hint": "Definí P40LA_MCP_ALLOW_WRITES=true y P40LA_MCP_REMOTE_WRITES=true, o repetí con dry_run=true para previsualizar."
}
```

En stdio el `hint` omite la variable remota. Las lecturas (`pension_month_summary`, `pension_finance_summary`, `pension_catalogs_list`, `pension_records_list` y `pension_records_get`) funcionan siempre, con o sin compuerta.

## Flujo recomendado para un agente

1. Llamar `pension_catalogs_list` para obtener los IDs de hijo, categoría y moneda, y el enum de `payment_methods`.
2. Leer el estado actual con `pension_records_list` o `pension_records_get` antes de tocar un registro existente; para tendencias o comparaciones de varios meses, usar `pension_finance_summary`.
3. Llamar la tool de escritura con `dry_run=true` y mostrar al usuario la vista previa: hijo, categoría, período, monto, moneda y, en el pago, fecha, forma de pago y referencia.
4. Pedir **confirmación humana** explícita.
5. Repetir con `dry_run=false` (y la compuerta activa) y reportar el resultado.
6. Verificar con una lectura y reportar **totales por moneda** (nunca una suma entre monedas) y los conteos por estado.
7. Si el mes está cerrado (`closed: true`), aclarar que cualquier corrección se hace desde la web: el MCP solo consulta el cierre, no lo abre ni lo cierra.
