---
title: "Tools de deudas"
sidebar_position: 8
description: "Referencia de debt_bills_list y debt_bills_pay"
---

# Tools de deudas

El toolset de deudas tiene **dos tools**: `debt_bills_list` consulta las **cuotas** de las deudas registradas en el módulo de Deudas y `debt_bills_pay` registra el pago de **una** cuota. Desde SPEC-177 el toolset ya no es de solo lectura: el pago depende de la compuerta `P40LA_MCP_ALLOW_WRITES` y se previsualiza con `dry_run`.

`debt_bills_pay` **no** paga facturas de servicios (`bills`): para eso existe `bills_pay`. La descripción de ambas tools remite a la correcta para evitar confundir una cuota de deuda con una factura de servicio.

> Esta ola **no** expone un listado de deudas (`debts_list` quedó diferida). El `debt_id` se obtiene de la UI (`/deudas`), del modo por mes de `debt_bills_list`, que devuelve `debt_id` en cada cuota, o del `bill_id` que el usuario ya conoce. El `period` se consulta en la UI (`/deudas/calendario`).

## Resumen

| Tool | Tipo | Llamadas HTTP | Qué hace |
|---|---|---|---|
| `debt_bills_list` | Lectura | 1 | Lista cuotas por deuda o por mes, con estado, vencimiento y monto |
| `debt_bills_pay` | Escritura | 1 o 2 | Registra el pago de **una** cuota por el monto completo; `dry_run=true` por defecto |

`debt_bills_pay` hace una lectura previa de las cuotas de la deuda (`GET /api/debts/{debt_id}/bills`). Con `dry_run=true` termina ahí; con `dry_run=false` agrega el pago (`PUT /api/debt-bills/{bill_id}/pay`).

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
| `paid_at` | string | No | Hoy en `P40LA_TIMEZONE` | `YYYY-MM-DD`; no puede ser futura |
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
- `paid_at` debe tener formato `YYYY-MM-DD` y no puede ser futuro respecto del reloj del servidor MCP; el default es hoy en `P40LA_TIMEZONE`. Una fecha inválida o futura devuelve `invalid_paid_at` con la fecha de hoy en el `hint` y no escribe.
- `dry_run=true` funciona aunque las escrituras estén deshabilitadas.
- Con `dry_run=false` se requiere `P40LA_MCP_ALLOW_WRITES=true` (y `P40LA_MCP_REMOTE_WRITES=true` en modo HTTP); si falta, devuelve `writes_disabled` sin llamar al endpoint de pago.
- Estados de resultado: `pending` (vista previa), `paid` (ejecución) y `already_paid` (no es error).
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

## Privacidad y datos ocultos

Las dos tools eliminan `invoice_file` y `receipt_file` si aparecen en la respuesta (`SEC-NO-PII`); la API informa la existencia de los PDFs con `has_invoice` y `has_receipt`, sin rutas ni nombres de archivo.

`payment_reference` se devuelve tal como está registrada. Puede contener una referencia bancaria: no la reproduzcas en logs ni en capturas.

## Flujo recomendado para un agente

1. Pedir al usuario el `debt_id` y la cuota (o el mes) que quiere revisar; esta ola no incluye un listado de deudas.
2. Llamar `debt_bills_list` con **uno** de los dos modos.
3. Reportar la cantidad de cuotas, los estados y los vencimientos. No sumar montos de monedas distintas (`currency_code` puede variar entre deudas).
4. Si el usuario quiere pagar una cuota, llamar `debt_bills_pay` con `debt_id` y `bill_id` y `dry_run=true`, y mostrarle la vista previa: deuda, cuota, vencimiento, monto, moneda, fecha de pago propuesta y referencia.
5. Esperar la confirmación explícita del usuario.
6. Repetir la llamada con `dry_run=false` (y la compuerta activa) y reportar el resultado. Si devuelve `already_paid`, informar la fecha existente sin tratarlo como error.
7. Verificar con `debt_bills_list` que la cuota quedó en `paid`.
