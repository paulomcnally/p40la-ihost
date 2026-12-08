---
title: "Tools de deudas"
sidebar_position: 8
description: "Referencia de debt_bills_list, debt_bills_pay, debt_bills_payment_reference_update y debt_bills_payment_date_update"
---

# Tools de deudas

El toolset de deudas tiene **cuatro tools**: `debt_bills_list` consulta las **cuotas** de las deudas registradas en el módulo de Deudas, `debt_bills_pay` registra el pago de **una** cuota, `debt_bills_payment_reference_update` corrige la referencia de pago de una cuota **ya pagada** y `debt_bills_payment_date_update` corrige **solo la fecha de pago** (`paid_at`) de una cuota **ya pagada**. Desde SPEC-177 el toolset ya no es de solo lectura: el pago, la edición de la referencia y la corrección de la fecha dependen de la compuerta `P40LA_MCP_ALLOW_WRITES` y se previsualizan con `dry_run`.

`debt_bills_pay` **no** paga facturas de servicios (`bills`): para eso existe `bills_pay`. Y `debt_bills_payment_reference_update` y `debt_bills_payment_date_update` **no** registran pagos: solo corrigen un dato de una cuota que ya está pagada. Las descripciones de las tools remiten a la correcta para no confundir una cuota de deuda con una factura de servicio ni tres operaciones distintas:

| Operación | Tool | Qué cambia | Cuándo usarla |
|---|---|---|---|
| Pagar | `debt_bills_pay` | `status` de `pending` a `paid`, `paid_at` y `payment_reference` | La cuota todavía no está pagada |
| Corregir la referencia | `debt_bills_payment_reference_update` | Solo `payment_reference` | La cuota ya está pagada y la referencia quedó mal cargada |
| Corregir la fecha de pago | `debt_bills_payment_date_update` | Solo `paid_at` | La cuota ya está pagada y la fecha de la transacción quedó mal cargada |

Ninguna de las tres revierte un pago, cambia el monto ni el vencimiento, ni sube o descarga comprobantes.

> Esta ola **no** expone un listado de deudas (`debts_list` quedó diferida). El `debt_id` se obtiene de la UI (`/deudas`), del modo por mes de `debt_bills_list`, que devuelve `debt_id` en cada cuota, o del `bill_id` que el usuario ya conoce. El `period` se consulta en la UI (`/deudas/calendario`).

## Resumen

| Tool | Tipo | Llamadas HTTP | Qué hace |
|---|---|---|---|
| `debt_bills_list` | Lectura | 1 | Lista cuotas por deuda o por mes, con estado, vencimiento y monto |
| `debt_bills_pay` | Escritura | 1 o 2 | Registra el pago de **una** cuota por el monto completo; `dry_run=true` por defecto |
| `debt_bills_payment_reference_update` | Escritura | 1 o 2 | Edita **solo** la referencia de pago de **una** cuota ya pagada; `dry_run=true` por defecto |
| `debt_bills_payment_date_update` | Escritura | 1 o 2 | Corrige **solo** la fecha de pago (`paid_at`) de **una** cuota ya pagada; `dry_run=true` por defecto |

`debt_bills_pay` hace una lectura previa de las cuotas de la deuda (`GET /api/debts/{debt_id}/bills`). Con `dry_run=true` termina ahí; con `dry_run=false` agrega el pago (`PUT /api/debt-bills/{bill_id}/pay`).

`debt_bills_payment_reference_update` usa la misma lectura previa para validar que la cuota pertenezca a la deuda y esté pagada. Con `dry_run=true` termina ahí; con `dry_run=false` agrega la edición (`PUT /api/debt-bills/{bill_id}/payment-reference`).

`debt_bills_payment_date_update` es la única que acepta llamarse sin `debt_id`. Si se envía `debt_id`, hace la lectura previa para validar pertenencia, estado y conflicto de fecha; si se omite, no hay lectura y la validación queda a cargo del endpoint al ejecutar (`PUT /api/debt-bills/{bill_id}/paid-at`).

## `debt_bills_list`

Lista las cuotas de una deuda o las cuotas de un mes, según el modo elegido. Solo lectura. Hay **exactamente dos modos** y se debe indicar uno solo:

| Modo | Campo | Endpoint |
|---|---|---|
| Por deuda | `debt_id` | `GET /api/debts/{id}/bills` |
| Por mes | `period` | `GET /api/debt-bills?year=&month=` |

### Entrada

| Campo | Tipo | Obligatorio | Descripción |
|---|---|---|---|
| `debt_id` | integer | Modo deuda | ID de la deuda; debe ser mayor que `0` |
| `period` | string `YYYY-MM` | Modo mes | Mes a consultar |

Enviar los dos campos o ninguno devuelve `invalid_request`. Un `period` vacío (`""`) se trata como ausente.

### Ejemplo: por deuda

```json
{
  "debt_id": 4
}
```

```json
{
  "mode": "debt",
  "debt_id": 4,
  "count": 2,
  "bills": [
    {
      "id": 10,
      "debt_id": 4,
      "debt_description": "Deuda Demo",
      "institution_name": "Banco Demo",
      "currency_code": "NIO",
      "installment_number": 1,
      "due_date": "2026-11-15",
      "amount": 1000.00,
      "status": "pending",
      "has_invoice": true,
      "has_receipt": false
    },
    {
      "id": 11,
      "debt_id": 4,
      "debt_description": "Deuda Demo",
      "institution_name": "Banco Demo",
      "currency_code": "NIO",
      "installment_number": 2,
      "due_date": "2026-12-15",
      "amount": 1000.00,
      "status": "paid",
      "paid_at": "2026-12-14T18:00:00Z",
      "has_invoice": false,
      "has_receipt": true
    }
  ]
}
```

### Ejemplo: por mes

```json
{
  "period": "2026-11"
}
```

```json
{
  "mode": "month",
  "period": "2026-11",
  "count": 1,
  "bills": [
    {
      "id": 10,
      "debt_id": 4,
      "debt_description": "Deuda Demo",
      "institution_name": "Banco Demo",
      "currency_code": "NIO",
      "installment_number": 1,
      "due_date": "2026-11-15",
      "amount": 1000.00,
      "status": "pending",
      "has_invoice": true,
      "has_receipt": false
    }
  ]
}
```

### Reglas

- `mode` indica qué modo se usó: `debt` o `month`. En modo deuda devuelve `debt_id`; en modo mes devuelve `period` normalizado (`YYYY-MM`).
- La vista por mes filtra por **fecha de vencimiento** de la cuota, no por el período del calendario de la deuda.
- Una deuda inexistente **no es un error**: devuelve `count: 0` y `bills: []`.
- Los estados de cuota son `pending` y `paid`.
- `installment_number` es el número de cuota dentro de la deuda y `due_date` su vencimiento (`YYYY-MM-DD`).
- `paid_at` es la **fecha real de la transacción bancaria**, no la fecha en que se cargó el dato. Desde SPEC-185 las cuotas nuevas y corregidas guardan `paid_at` como fecha de calendario (`YYYY-MM-DD`); las filas legacy pueden conservar hora (`2026-12-14T18:00:00Z`) y, en ese caso, la hora no es significativa. Si varias cuotas comparten la misma fecha de pago con vencimientos dispersos, sospechá de una carga masiva y corregí con `debt_bills_payment_date_update` (ver [Auditoría](#auditoría)).
- `has_invoice` y `has_receipt` indican si existen los PDFs de factura y comprobante en el servidor; no se descargan ni se devuelven como archivos.
- `count` es la cantidad de cuotas devueltas.
- La tool **no reconcilia** deudas ni crea cuotas faltantes: para eso existe la UI.

### Errores

| Código | Cuándo |
|---|---|
| `invalid_request` | Se enviaron `debt_id` y `period`, no se envió ninguno, o `debt_id` es `0` o negativo |
| `invalid_period` | `period` no tiene formato `YYYY-MM`, el año está fuera de `1900..2100` o el mes fuera de `1..12` |
| `auth_failed` | API key inválida, revocada o rotada |
| `upstream_error` | Error de red, timeout o respuesta del servidor no interpretable |

## `debt_bills_pay`

Registra el pago de **una** cuota de deuda (`debt_bills`) identificada por `debt_id` + `bill_id`, por el **monto completo** de la cuota. Es una tool de **escritura** con `dry_run=true` por defecto y depende de la compuerta de escritura.

Antes de escribir, la tool consulta `GET /api/debts/{debt_id}/bills` y verifica que `bill_id` pertenezca a esa deuda. Si no pertenece, devuelve `invalid_bill` y **no** llama al endpoint de pago.

> **Cuota de deuda vs factura de servicio**: `debt_bills_pay` opera cuotas de `debts`/`debt_bills`. Para facturas de servicios (`bills`) usá `bills_pay`.

### Anotaciones MCP

| Anotación | Valor |
|---|---|
| `readOnlyHint` | `false` |
| `destructiveHint` | `true` (el pago no se revierte desde la API ni por MCP) |
| `idempotentHint` | `true` (repetir no duplica; devuelve `already_paid`) |
| `openWorldHint` | `false` |

### Entrada

| Campo | Tipo | Obligatorio | Default | Regla |
|---|---|---|---|---|
| `debt_id` | integer | Sí | — | Mayor que `0` |
| `bill_id` | integer | Sí | — | Mayor que `0`; debe pertenecer a `debt_id` |
| `paid_at` | string | No | Hoy en `P40LA_TIMEZONE` | `YYYY-MM-DD`; fecha real de la transacción, no la de la carga; no puede ser futura |
| `payment_reference` | string | No | `""` | Se recorta (`trim`); máximo 255 caracteres |
| `dry_run` | boolean | No | `true` | `false` exige `P40LA_MCP_ALLOW_WRITES=true`; en HTTP también `P40LA_MCP_REMOTE_WRITES=true` |

```json
{
  "debt_id": 4,
  "bill_id": 10,
  "paid_at": "2026-11-20",
  "payment_reference": "demo-reference-001",
  "dry_run": true
}
```

### Ejemplo: vista previa

Con `dry_run=true` la tool no escribe: devuelve `status: "pending"`, `paid: false` y el detalle de la cuota.

```json
{
  "dry_run": true,
  "paid": false,
  "status": "pending",
  "debt_id": 4,
  "bill_id": 10,
  "debt_description": "Deuda Demo",
  "institution_name": "Banco Demo",
  "currency_code": "NIO",
  "installment_number": 1,
  "due_date": "2026-11-15",
  "amount": 1000.00,
  "paid_at": "2026-11-20",
  "payment_reference": "demo-reference-001",
  "message": "Cuota 1 de Deuda Demo por 1000.00 NIO, vence el 2026-11-15."
}
```

### Ejemplo: ejecución

Con `dry_run=false` y la compuerta activa, la tool llama `PUT /api/debt-bills/{bill_id}/pay` con `{"paid_at":"YYYY-MM-DD","payment_reference":"..."}` y el header `X-P40LA-Source: mcp`, y devuelve `status: "paid"` y `paid: true`. Si la deuda queda finalizada tras pagar la última cuota, agrega `debt_status`.

```json
{
  "dry_run": false,
  "paid": true,
  "status": "paid",
  "debt_id": 4,
  "bill_id": 10,
  "debt_description": "Deuda Demo",
  "institution_name": "Banco Demo",
  "currency_code": "NIO",
  "installment_number": 1,
  "due_date": "2026-11-15",
  "amount": 1000.00,
  "paid_at": "2026-11-20T14:30:00Z",
  "payment_reference": "demo-reference-001",
  "debt_status": "activa",
  "message": "Cuota 1 de Deuda Demo marcada como pagada el 2026-11-20."
}
```

### Ejemplo: cuota ya pagada

`already_paid` **no es un error**. La tool no vuelve a escribir y devuelve `paid: false` con la fecha de pago existente cuando puede releer la cuota.

> **Corregir una cuota ya pagada** no se hace con `debt_bills_pay`: usá `debt_bills_payment_reference_update` para la referencia y `debt_bills_payment_date_update` para la fecha de pago. El pago no se re-registra ni se revierte.

```json
{
  "dry_run": true,
  "paid": false,
  "status": "already_paid",
  "debt_id": 4,
  "bill_id": 10,
  "installment_number": 1,
  "due_date": "2026-11-15",
  "amount": 1000.00,
  "paid_at": "2026-11-14T18:00:00Z",
  "payment_reference": "demo-reference-001",
  "message": "La cuota 1 de Deuda Demo ya estaba pagada el 2026-11-14."
}
```

### Reglas

- **Una cuota por llamada**: no hay pago masivo ni por rango.
- **Sin monto ni pagos parciales**: la tool no acepta `amount`; siempre paga el monto completo de la cuota. Un pago parcial o un excedente no está soportado.
- **Sin archivos**: no acepta PDFs de factura ni de comprobante, y no sube ni descarga adjuntos.
- La validación de pertenencia usa `GET /api/debts/{debt_id}/bills` antes de cualquier escritura.
- `paid_at` debe tener formato `YYYY-MM-DD` y no puede ser futuro respecto del reloj del servidor MCP; el default es hoy en `P40LA_TIMEZONE`. Es la **fecha real de la transacción bancaria**, no la fecha en que se cargó el dato. Una fecha inválida o futura devuelve `invalid_paid_at` con la fecha de hoy en el `hint` y no escribe.
- `dry_run=true` funciona aunque las escrituras estén deshabilitadas.
- Con `dry_run=false` se requiere `P40LA_MCP_ALLOW_WRITES=true` (y `P40LA_MCP_REMOTE_WRITES=true` en modo HTTP); si falta, devuelve `writes_disabled` sin llamar al endpoint de pago.
- Estados de resultado: `pending` (vista previa), `paid` (ejecución) y `already_paid` (no es error).
- Para corregir la fecha de pago de una cuota ya pagada usá `debt_bills_payment_date_update`; esta tool no reescribe fechas de pagos existentes.
- **Privacidad**: no devuelve PDFs, rutas de archivo ni los campos `invoice_file`/`receipt_file` (`SEC-NO-PII`).
- `payment_reference` se devuelve tal como se registró y puede contener una **referencia bancaria**: no la loguees, no la pegues en issues ni la reproduzcas en capturas. La auditoría MCP registra tool y resultado, no argumentos.
- La ejecución hace como máximo 2 requests HTTP (lectura de cuotas + pago).

### Errores

| Código | Cuándo |
|---|---|
| `invalid_request` | `debt_id` o `bill_id` ausentes, `0` o negativos; `payment_reference` supera los 255 caracteres |
| `invalid_bill` | `bill_id` no pertenece a `debt_id` o la cuota tiene un estado inesperado |
| `invalid_paid_at` | `paid_at` no tiene formato `YYYY-MM-DD` o es una fecha futura |
| `writes_disabled` | `dry_run=false` con la compuerta de escritura apagada |
| `not_found` | La cuota ya no existe al ejecutar el pago |
| `auth_failed` | API key inválida, revocada o rotada |
| `upstream_error` | Error de red, timeout o respuesta no interpretable |
| `internal_error` | No se pudo serializar el resultado |

`already_paid` **no** aparece en la tabla: se devuelve como resultado no-error con `status: "already_paid"` y `paid: false`, también si el backend responde `400 already_paid` por una carrera entre la vista previa y la ejecución.

## `debt_bills_payment_reference_update`

Edita **solo** el campo `payment_reference` de **una** cuota de deuda (`debt_bills`) **ya pagada**, identificada por `debt_id` + `bill_id`. Es una tool de **escritura** con `dry_run=true` por defecto y depende de la compuerta de escritura (SPEC-178).

**No registra pagos**: no cambia `status`, `paid_at`, `amount` ni `due_date`, no acepta montos, fechas de pago ni archivos, y no revierte el pago. Para registrar el pago de una cuota pendiente usá `debt_bills_pay`; para facturas de servicios (`bills`) usá `bills_pay`.

Antes de escribir, la tool consulta `GET /api/debts/{debt_id}/bills` y verifica que `bill_id` pertenezca a esa deuda y que la cuota esté pagada. Si no pertenece, devuelve `invalid_bill`; si no está pagada, `bill_not_paid` con un `hint` que remite a `debt_bills_pay`. En ambos casos **no** llama al endpoint de edición.

> **Cuota de deuda vs factura de servicio**: opera cuotas de `debts`/`debt_bills`. Para facturas de servicios (`bills`) usá `bills_pay`.

### Anotaciones MCP

| Anotación | Valor |
|---|---|
| `readOnlyHint` | `false` |
| `destructiveHint` | `true` (sobrescribe la referencia anterior, que no se conserva) |
| `idempotentHint` | `true` (repetir la misma referencia devuelve `unchanged` sin escribir) |
| `openWorldHint` | `false` |

### Entrada

| Campo | Tipo | Obligatorio | Default | Regla |
|---|---|---|---|---|
| `debt_id` | integer | Sí | — | Mayor que `0` |
| `bill_id` | integer | Sí | — | Mayor que `0`; debe pertenecer a `debt_id` |
| `payment_reference` | string | Sí | — | Se recorta (`trim`); 1 a 255 caracteres; UTF-8 válido; sin caracteres de control ni de formato bidireccional |
| `expected_reference` | string | No | ausente | Si se envía, debe coincidir con la referencia actual (concurrencia optimista) |
| `dry_run` | boolean | No | `true` | `false` exige `P40LA_MCP_ALLOW_WRITES=true`; en HTTP también `P40LA_MCP_REMOTE_WRITES=true` |

```json
{
  "debt_id": 4,
  "bill_id": 10,
  "payment_reference": "demo-reference-002",
  "expected_reference": "demo-reference-001",
  "dry_run": true
}
```

### Resultado

| Campo | Qué informa |
|---|---|
| `dry_run` | Si la llamada fue vista previa (`true`) o ejecución (`false`) |
| `updated` | `true` solo cuando la referencia se escribió |
| `unchanged` | `true` cuando la referencia nueva es igual a la actual y no se escribió |
| `status` | Estado de la cuota; siempre `paid` |
| `debt_id`, `bill_id` | Identificadores de la deuda y de la cuota editada |
| `debt_description`, `institution_name`, `currency_code` | Contexto de la deuda |
| `installment_number`, `due_date`, `amount`, `paid_at` | Contexto de la cuota y del pago registrado |
| `previous_reference` | Referencia anterior; sirve para mostrar el cambio sin una segunda lectura |
| `payment_reference` | Referencia resultante |
| `had_reference` | `false` cuando la cuota no tenía referencia previa (alta de referencia faltante, no corrección) |
| `message` | Texto en español listo para mostrar al usuario |

### Ejemplo: vista previa

Con `dry_run=true` la tool no escribe: devuelve `updated: false` y la comparación entre la referencia actual y la propuesta.

```json
{
  "dry_run": true,
  "updated": false,
  "unchanged": false,
  "status": "paid",
  "debt_id": 4,
  "bill_id": 10,
  "debt_description": "Deuda Demo",
  "institution_name": "Banco Demo",
  "currency_code": "NIO",
  "installment_number": 1,
  "due_date": "2026-11-15",
  "amount": 1000.00,
  "paid_at": "2026-11-20T14:30:00Z",
  "previous_reference": "demo-reference-001",
  "payment_reference": "demo-reference-002",
  "message": "Vista previa: la referencia de la cuota 1 de Deuda Demo cambiará de demo-reference-001 a demo-reference-002."
}
```

### Ejemplo: ejecución

Con `dry_run=false` y la compuerta activa, la tool llama `PUT /api/debt-bills/{bill_id}/payment-reference` con `{"payment_reference":"...","expected_reference":"..."}` y el header `X-P40LA-Source: mcp`, y devuelve `updated: true`. La cuota sigue `paid` con la misma fecha de pago.

```json
{
  "dry_run": false,
  "updated": true,
  "unchanged": false,
  "status": "paid",
  "debt_id": 4,
  "bill_id": 10,
  "installment_number": 1,
  "previous_reference": "demo-reference-001",
  "payment_reference": "demo-reference-002",
  "message": "Referencia de la cuota 1 de Deuda Demo actualizada."
}
```

### Ejemplo: sin cambios

Si la referencia nueva es igual a la actual, la tool devuelve `updated: false` con `unchanged: true` y **no** llama al endpoint. No es un error.

```json
{
  "dry_run": false,
  "updated": false,
  "unchanged": true,
  "status": "paid",
  "debt_id": 4,
  "bill_id": 10,
  "payment_reference": "demo-reference-002",
  "message": "La cuota 1 de Deuda Demo ya tenía esa referencia."
}
```

### Reglas

- **Una cuota y un campo por llamada**: no hay edición masiva ni por rango, y el único campo que cambia es `payment_reference`.
- **Solo cuotas pagadas**: una cuota `pending` devuelve `bill_not_paid`; para registrar el pago existe `debt_bills_pay`.
- **La referencia es obligatoria**: se recorta y debe quedar entre 1 y 255 caracteres. Esta tool **no** permite vaciar una referencia; borrarla queda fuera de alcance.
- **Sin caracteres de control ni bidi**: los controles (`unicode.IsControl`) y los marcadores de dirección (`U+202A..U+202E`, `U+2066..U+2069`) se rechazan con `invalid_reference` para que la referencia sea conciliable y no rompa logs ni exportaciones.
- **Sin duplicados**: una referencia que ya pertenece a **otra** cuota no eliminada devuelve `reference_in_use`. La validación vive en el servicio, no en un índice único.
- **Sin cambios**: si la referencia nueva coincide con la actual, devuelve `unchanged` y no escribe.
- **`expected_reference` es opcional**: si se envía y no coincide con la referencia actual, la tool devuelve `reference_conflict` sin escribir (también durante la vista previa); en la ejecución el backend hace además un `UPDATE` condicional. Sin el campo, la operación es *last-write-wins*; el `hint` del conflicto no incluye el valor.
- `dry_run=true` funciona aunque las escrituras estén deshabilitadas.
- Con `dry_run=false` se requiere `P40LA_MCP_ALLOW_WRITES=true` (y `P40LA_MCP_REMOTE_WRITES=true` en modo HTTP); si falta, devuelve `writes_disabled` sin llamar al endpoint.
- **Privacidad**: el resultado no incluye PDFs, rutas ni `invoice_file`/`receipt_file`. `payment_reference` y `expected_reference` pueden contener una **referencia bancaria**: no las loguees, no las pegues en issues ni las reproduzcas en capturas. La auditoría MCP registra tool y resultado, no argumentos.
- La ejecución hace como máximo 2 requests HTTP (lectura de cuotas + edición de la referencia).

### Flujo recomendado

1. `debt_bills_list` para obtener `debt_id`, `bill_id`, el estado y la referencia actual de la cuota.
2. `debt_bills_payment_reference_update` con `dry_run=true` y mostrar al usuario `previous_reference`, `payment_reference`, deuda, cuota, vencimiento y monto.
3. Esperar la confirmación explícita del usuario.
4. Repetir con `dry_run=false` (y la compuerta activa) y reportar el resultado.

### Errores

| Código | Cuándo |
|---|---|
| `invalid_request` | `debt_id` o `bill_id` ausentes, `0` o negativos; `payment_reference` ausente |
| `invalid_reference` | Vacía tras el recorte, más de 255 caracteres, UTF-8 inválido, con caracteres de control o de formato bidireccional |
| `invalid_bill` | `bill_id` no pertenece a `debt_id` |
| `bill_not_paid` | La cuota no está pagada; el `hint` remite a `debt_bills_pay` |
| `reference_in_use` | Otra cuota no eliminada ya tiene esa referencia |
| `reference_conflict` | `expected_reference` no coincide con la referencia actual |
| `writes_disabled` | `dry_run=false` con la compuerta de escritura apagada |
| `not_found` | La cuota ya no existe al ejecutar la edición |
| `auth_failed` | API key inválida, revocada o rotada |
| `upstream_error` | Error de red, timeout o respuesta no interpretable |
| `internal_error` | No se pudo serializar el resultado |

## `debt_bills_payment_date_update`

Corrige **solo** la fecha de pago (`paid_at`) de **una** cuota de deuda (`debt_bills`) **ya pagada**, identificada por `bill_id` y, opcionalmente, `debt_id`. Es una tool de **escritura** con `dry_run=true` por defecto y depende de la compuerta de escritura (SPEC-185).

**No registra pagos**: no cambia `status`, `amount`, `due_date` ni `payment_reference`, no acepta montos, referencias ni archivos, y no revierte el pago. Tampoco edita la referencia: para eso está `debt_bills_payment_reference_update`. Para registrar el pago de una cuota pendiente usá `debt_bills_pay`; para facturas de servicios (`bills`) usá `bills_pay`.

`debt_id` es **opcional**:

- **Con `debt_id`**: la tool consulta `GET /api/debts/{debt_id}/bills` antes de cualquier escritura y valida pertenencia (`invalid_bill`), estado (`bill_not_paid`) y, si se envía `expected_paid_at`, que coincida con la fecha actual (`paid_at_conflict`). La vista previa muestra la cuota y la fecha anterior.
- **Sin `debt_id`**: no hay lectura previa; la vista previa no muestra el contexto de la cuota y el endpoint valida pertenencia, estado y conflicto al ejecutar. Es útil cuando el usuario ya conoce el `bill_id`.

> **Cuota de deuda vs factura de servicio**: opera cuotas de `debts`/`debt_bills`. Para facturas de servicios (`bills`) usá `bills_pay`.

### Anotaciones MCP

| Anotación | Valor |
|---|---|
| `readOnlyHint` | `false` |
| `destructiveHint` | `true` (sobrescribe la fecha de pago anterior, que no se conserva) |
| `idempotentHint` | `true` (repetir la misma fecha devuelve `unchanged` sin escribir) |
| `openWorldHint` | `false` |

### Entrada

| Campo | Tipo | Obligatorio | Default | Regla |
|---|---|---|---|---|
| `debt_id` | integer | No | — | Si se envía, mayor que `0` y valida la pertenencia de la cuota |
| `bill_id` | integer | Sí | — | Mayor que `0` |
| `paid_at` | string | Sí | — | `YYYY-MM-DD`; fecha real de la transacción; no puede ser futura |
| `expected_paid_at` | string | No | ausente | `YYYY-MM-DD`; si se envía, la fecha actual debe coincidir (concurrencia optimista) |
| `dry_run` | boolean | No | `true` | `false` exige `P40LA_MCP_ALLOW_WRITES=true`; en HTTP también `P40LA_MCP_REMOTE_WRITES=true` |

```json
{
  "debt_id": 4,
  "bill_id": 10,
  "paid_at": "2026-01-15",
  "expected_paid_at": "2026-03-01",
  "dry_run": true
}
```

### Resultado

| Campo | Qué informa |
|---|---|
| `dry_run` | Si la llamada fue vista previa (`true`) o ejecución (`false`) |
| `updated` | `true` solo cuando la fecha se escribió |
| `unchanged` | `true` cuando la fecha nueva es igual a la actual y no se escribió |
| `status` | Estado de la cuota: `paid` cuando la tool pudo leerla; vacío en la vista previa sin `debt_id` |
| `debt_id`, `bill_id` | Identificadores de la deuda y de la cuota corregida |
| `debt_description`, `institution_name`, `currency_code` | Contexto de la deuda, cuando se pudo leer |
| `installment_number`, `due_date`, `amount` | Contexto de la cuota |
| `previous_paid_at` | Fecha de pago anterior, cuando la tool pudo leerla (con `debt_id` o `expected_paid_at`) |
| `paid_at` | Fecha de pago resultante (`YYYY-MM-DD`) |
| `days_vs_due` | Diferencia de días de calendario entre `paid_at` y `due_date`; positivo = pagó después del vencimiento, negativo = antes, `0` = el mismo día. Se omite si no se pudo calcular |
| `had_paid_at` | `true` cuando la tool leyó una fecha de pago previa; `false` si no hubo lectura o la cuota no tenía fecha |
| `message` | Texto en español listo para mostrar al usuario |

### Ejemplo: vista previa

Con `dry_run=true` la tool no escribe: devuelve `updated: false` y la comparación entre la fecha actual y la propuesta.

```json
{
  "dry_run": true,
  "updated": false,
  "unchanged": false,
  "status": "paid",
  "debt_id": 4,
  "bill_id": 10,
  "debt_description": "Deuda Demo",
  "institution_name": "Banco Demo",
  "currency_code": "NIO",
  "installment_number": 1,
  "due_date": "2026-01-15",
  "amount": 1000.00,
  "previous_paid_at": "2026-03-01",
  "paid_at": "2026-01-15",
  "days_vs_due": 0,
  "had_paid_at": true,
  "message": "Vista previa: la fecha de pago de la cuota 1 de Deuda Demo cambiaría de 2026-03-01 a 2026-01-15."
}
```

Sin `debt_id`, la vista previa no puede leer la cuota y solo confirma la fecha propuesta:

```json
{
  "dry_run": true,
  "updated": false,
  "unchanged": false,
  "status": "",
  "debt_id": 0,
  "bill_id": 10,
  "paid_at": "2026-01-15",
  "had_paid_at": false,
  "message": "Vista previa: se corregiría la fecha de pago al 2026-01-15. Enviá debt_id para ver la cuota y la fecha actual."
}
```

### Ejemplo: ejecución

Con `dry_run=false` y la compuerta activa, la tool llama `PUT /api/debt-bills/{bill_id}/paid-at` con `{"paid_at":"YYYY-MM-DD","expected_paid_at":"..."}` y el header `X-P40LA-Source: mcp`, y devuelve `updated: true`. La cuota sigue `paid` con el mismo monto, vencimiento y referencia.

```json
{
  "dry_run": false,
  "updated": true,
  "unchanged": false,
  "status": "paid",
  "debt_id": 4,
  "bill_id": 10,
  "installment_number": 1,
  "due_date": "2026-01-15",
  "amount": 1000.00,
  "previous_paid_at": "2026-03-01",
  "paid_at": "2026-01-15",
  "days_vs_due": 0,
  "had_paid_at": true,
  "message": "Fecha de pago de la cuota 1 de Deuda Demo corregida al 2026-01-15."
}
```

### Ejemplo: sin cambios

Si la fecha nueva es igual a la actual, la tool devuelve `updated: false` con `unchanged: true` y **no** llama al endpoint. No es un error.

```json
{
  "dry_run": false,
  "updated": false,
  "unchanged": true,
  "status": "paid",
  "debt_id": 4,
  "bill_id": 10,
  "installment_number": 1,
  "due_date": "2026-01-15",
  "amount": 1000.00,
  "previous_paid_at": "2026-01-15",
  "paid_at": "2026-01-15",
  "days_vs_due": 0,
  "had_paid_at": true,
  "message": "La cuota 1 de Deuda Demo ya tenía esa fecha de pago."
}
```

### Reglas

- **Una cuota y un campo por llamada**: no hay corrección masiva ni por rango, y el único campo que cambia es `paid_at`.
- **Solo cuotas pagadas**: una cuota `pending` devuelve `bill_not_paid`; para registrar el pago existe `debt_bills_pay`.
- **Sin cambios**: si la fecha nueva coincide con la actual, devuelve `unchanged` y no escribe.
- **`expected_paid_at` es opcional**: si se envía y no coincide con la fecha actual, devuelve `paid_at_conflict` sin escribir (también durante la vista previa cuando hay `debt_id`); en la ejecución el backend hace además un `UPDATE` condicional que compara la porción de fecha, porque en la base conviven filas legacy con hora. Sin el campo, la operación es *last-write-wins*; el `hint` del conflicto no incluye el valor.
- **Fecha de calendario**: `paid_at` es un día, no un instante, y la tool lo devuelve como `YYYY-MM-DD`. En la UI, una fecha sin hora o a medianoche UTC (`2026-01-15T00:00:00Z`) se muestra como fecha de calendario; solo un timestamp legacy con hora real se convierte a la zona del sistema (SPEC-185).
- `dry_run=true` funciona aunque las escrituras estén deshabilitadas.
- Con `dry_run=false` se requiere `P40LA_MCP_ALLOW_WRITES=true` (y `P40LA_MCP_REMOTE_WRITES=true` en modo HTTP); si falta, devuelve `writes_disabled` sin llamar al endpoint.
- **Privacidad**: el resultado no incluye PDFs, rutas ni `invoice_file`/`receipt_file`. Las fechas de pago son datos financieros: no las uses en ejemplos con datos reales ni las pegues en issues (`SEC-NO-PII`). La auditoría MCP registra tool y resultado, no argumentos.
- La ejecución hace como máximo 2 requests HTTP (lectura de cuotas con `debt_id` + corrección de la fecha).

### Regla de negocio: `paid_at` es la fecha de la transacción

`paid_at` es la **fecha real de la transacción bancaria**, no la fecha en que se cargó el dato. Una carga masiva puede dejar muchas cuotas de la misma deuda con la misma fecha de pago (el día de la carga). Como el badge de puntualidad se calcula como `paid_at − due_date`, esas cuotas muestran días de atraso falsos: la más antigua aparece con cientos o miles de días y las siguientes cada vez menos.

Sin comprobante no se inventa la fecha: la cuota se deja igual y se reporta. La corrección se hace cuota por cuota con esta tool, usando la fecha del comprobante como evidencia.

### Auditoría

`scripts/sql/audit-debt-paid-at.sql` es un script SQL de **solo lectura** para detectar cargas masivas. Se ejecuta siempre sobre una **copia de producción** en `/tmp` (`DATA-PRODCOPY`), nunca contra la DB local ni contra producción:

```bash
sudo sqlite3 /app/data/app.db ".backup '/tmp/paidat-audit.db'"
sqlite3 /tmp/paidat-audit.db ".read scripts/sql/audit-debt-paid-at.sql"
```

El script devuelve tres cortes:

1. **Grupos sospechosos**: cuotas pagadas que comparten la misma fecha de pago (al menos 3) con vencimientos que abarcan más de 60 días, ordenados por cantidad de cuotas.
2. **Formatos de `paid_at`**: cuántas cuotas tienen fecha sola (`YYYY-MM-DD`) y cuántas conservan formatos legacy (`DATETIME` o el `String()` de Go con ` +0000 UTC`); el objetivo es que todas sean `YYYY-MM-DD`.
3. **Fechas ilegibles**: cuotas pagadas cuyo `paid_at` no puede interpretar `date()` de SQLite.

Los resultados se reportan con **conteos y nombres de columnas**, no con fechas, montos ni deudas reales (`SEC-NO-PII`, `SEC-LOGS`).

### Flujo recomendado

1. `debt_bills_list` para obtener `debt_id`, `bill_id`, el estado, `paid_at` y `due_date` de la cuota.
2. `debt_bills_payment_date_update` con `dry_run=true`, `debt_id` y la fecha del comprobante, y mostrar al usuario la fecha anterior, la propuesta y `days_vs_due`.
3. Esperar la confirmación explícita del usuario.
4. Repetir con `dry_run=false` (y la compuerta activa) y reportar el resultado.
5. Verificar con `debt_bills_list` que la cuota sigue `paid` y muestra la fecha corregida.

### Errores

| Código | Cuándo |
|---|---|
| `invalid_request` | `bill_id` ausente, `0` o negativo; `debt_id` enviado como `0` o negativo; `paid_at` ausente |
| `invalid_paid_at` | `paid_at` o `expected_paid_at` sin formato `YYYY-MM-DD`, o `paid_at` futura |
| `invalid_bill` | Con `debt_id`: la cuota no pertenece a la deuda |
| `bill_not_paid` | La cuota no está pagada; el `hint` remite a `debt_bills_pay` |
| `paid_at_conflict` | `expected_paid_at` no coincide con la fecha actual |
| `writes_disabled` | `dry_run=false` con la compuerta de escritura apagada |
| `not_found` | La cuota ya no existe al ejecutar la corrección |
| `auth_failed` | API key inválida, revocada o rotada |
| `upstream_error` | Error de red, timeout o respuesta no interpretable |

Sin `debt_id` no hay lectura previa: `invalid_bill` y `bill_not_paid` solo pueden aparecer al ejecutar, cuando el endpoint valida la cuota. La vista previa sin `debt_id` no detecta esos casos.

## Privacidad y datos ocultos

Las **cuatro tools** eliminan `invoice_file` y `receipt_file` si aparecen en la respuesta (`SEC-NO-PII`); la API informa la existencia de los PDFs con `has_invoice` y `has_receipt`, sin rutas ni nombres de archivo.

`payment_reference` se devuelve tal como está registrada. Puede contener una referencia bancaria: no la reproduzcas en logs ni en capturas. Las fechas de pago (`paid_at`, `previous_paid_at`, `expected_paid_at`) son datos financieros: no las uses en ejemplos reales ni las pegues en issues.

## Flujo recomendado para un agente

1. Pedir al usuario el `debt_id` y la cuota (o el mes) que quiere revisar; esta ola no incluye un listado de deudas.
2. Llamar `debt_bills_list` con **uno** de los dos modos.
3. Reportar la cantidad de cuotas, los estados y los vencimientos. No sumar montos de monedas distintas (`currency_code` puede variar entre deudas).
4. Si el usuario quiere pagar una cuota, llamar `debt_bills_pay` con `debt_id` y `bill_id` y `dry_run=true`, y mostrarle la vista previa: deuda, cuota, vencimiento, monto, moneda, fecha de pago propuesta y referencia.
5. Esperar la confirmación explícita del usuario.
6. Repetir la llamada con `dry_run=false` (y la compuerta activa) y reportar el resultado. Si devuelve `already_paid`, informar la fecha existente sin tratarlo como error.
7. Verificar con `debt_bills_list` que la cuota quedó en `paid`.
8. Si el usuario quiere **corregir la referencia** de una cuota ya pagada, llamar `debt_bills_payment_reference_update` con `dry_run=true`, mostrar `previous_reference` y la referencia propuesta, esperar la confirmación y repetir con `dry_run=false`. No usar `debt_bills_pay` para eso: no edita la referencia de un pago registrado.
9. Si el usuario quiere **corregir la fecha de pago** de una cuota ya pagada, llamar `debt_bills_payment_date_update` con `debt_id`, `bill_id`, la fecha del comprobante, `expected_paid_at` cuando se conozca la fecha actual y `dry_run=true`; mostrar la fecha anterior, la propuesta y `days_vs_due`, esperar la confirmación y repetir con `dry_run=false`. No usar `debt_bills_pay` ni `debt_bills_payment_reference_update` para eso: ninguna de las dos cambia `paid_at`.
