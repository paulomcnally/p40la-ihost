---
title: "Tools de autos"
sidebar_position: 5
description: "Referencia de autos_list, autos_inspection_alerts, autos_finance_summary, autos_create, autos_update, autos_delete, la clasificación de vehículos y sus capacidades, el CRUD de mantenimientos y reclamos de seguros, el historial cronológico de reclamos y su evidencia, el registro de inspecciones y seguros, la omisión de años de inspección, los alquileres diarios, las cargas de combustible y el kilometraje con nivel de combustible y comentario opcional (la foto es solo UI/HTTP)"
---

# Tools de autos

Las cuarenta y dos tools —veintiocho de escritura y catorce de lectura— operan sobre el parque vehicular y sus registros asociados. El `auto_id` es el mismo que aparece en la URL de la UI, por ejemplo `/autos/1` → `auto_id: 1`; el `service_id` de un seguro es un servicio de auto (`scope=auto`) cuyo destino (`auto_id`) es ese mismo vehículo. Cada vehículo tiene un **tipo** (`vehicle_type`) que decide qué funciones aplican: `car` y `motorcycle` admiten cargas, seguro e inspección; `bicycle`, `e_scooter` y `other` no. Un año de inspección también se puede marcar como **ignorado** cuando el auto no requiere o no puede cumplir ese ciclo: el registro no tiene fecha, centro, costo ni moneda, y se revierte borrándolo. Una **carga de combustible** registra fecha, cantidad, unidad, monto, moneda y la gasolinera donde se cargó; el `fuel_type` del auto (`gasoline`, `diesel` o `electric`) define si puede cargar combustible y cuál se usa cuando se omite en la carga. Un **registro de kilometraje** (`auto_mileage_logs`) guarda el odómetro entero, la fecha y hora, un **comentario opcional** (`note`, máximo 1000 caracteres) y —cuando el vehículo configura `fuel_bars`— el nivel de combustible en barras (con medias barras) del que se deriva `fuel_percent`. La **foto opcional** de un registro de kilometraje es solo UI/HTTP: el MCP no la sube, no la lee ni la administra.

Cada reclamo de seguro puede registrar además un **historial cronológico** de hechos (`auto_claim_events`) con fecha, título, descripción opcional y **evidencia** adjunta (`auto_claim_event_attachments`): imágenes, PDF y video. El formato es abierto, sin categorías: el título describe el hecho. Los binarios viven en `DATA_DIR/autos/{autoID}/claims/{claimID}/events/{eventID}/` y **nunca** en SQLite; borrar un reclamo elimina en cascada sus eventos y adjuntos y limpia el directorio, y borrar el auto limpia todo el árbol. El MCP lista metadatos y sube archivos pequeños; la descarga se hace por HTTP con `GET /api/autos/{id}/claims/{claim_id}/events/{event_id}/attachments/{attachment_id}`, que soporta `Range` y `?download=1`.

El MCP no accede a SQLite: cada tool llama a la API HTTP existente (`/api/autos`, `/api/autos/{id}`, `/api/autos/inspection-alerts`, `/api/autos/{id}/maintenances`, `/api/autos/{id}/inspections`, `/api/autos/{id}/inspections/ignored`, `/api/autos/{id}/services`, `/api/autos/{id}/fuel-logs`, `/api/autos/{id}/mileage-logs`, `/api/autos/{id}/mileage-logs/{log_id}`, `/api/autos/{id}/rentals`, `/api/autos/{id}/claims`, `/api/autos/{id}/claims/{claim_id}/events` y `/api/autos/finance/summary`). Las tools validan la **forma** de la entrada; las **reglas de dominio** las valida el backend. Ver [Validaciones de dominio](#validaciones-de-dominio).

## Clasificación de vehículos y capacidades (SPEC-191)

Cada fila de `autos` tiene un `vehicle_type` (columna nueva de la migración `0078_add_auto_vehicle_type`) que clasifica el vehículo y decide qué módulos aplican. En la UI la entidad se llama **Vehículos**/**Vehicles**, pero la tabla (`autos`), las rutas `/api/autos` y las tools `autos_*` conservan «autos» por compatibilidad (ADR-002): `autos_list`, `autos_create`, `autos_update` y `autos_delete` operan sobre vehículos de cualquier tipo.

| `vehicle_type` | Etiqueta UI | Ícono por defecto | Cargas de combustible | Seguro y reclamos | Inspección | Placa |
|---|---|---|---|---|---|---|
| `car` | Automóvil | `vehicle` | Sí | Sí | Sí | Sí |
| `motorcycle` | Motocicleta | `moto` | Sí | Sí | Sí | Sí |
| `bicycle` | Bicicleta | `bicycle` | No | No | No | No |
| `e_scooter` | Patineta eléctrica | `scooter` | No | No | No | No |
| `other` | Otro | `vehicle` | No | No | No | No |

Mantenimiento, alquiler diario, finanzas, foto y VIN o número de serie aplican a **todos** los tipos. Las altas de cargas, inspecciones (alta e ignorar), póliza y reclamo sobre un tipo sin esa capacidad devuelven `capability_not_applicable` (400); las ediciones y bajas de registros históricos siguen permitidas, igual que un mantenimiento o un alquiler. Un `fuel_type` no vacío en un tipo sin combustible devuelve `capability_not_applicable`; un `vehicle_type` fuera del enum devuelve `vehicle_type_invalid` (400). `POST /api/autos` sin `vehicle_type` usa `car` y `PUT` sin `vehicle_type` conserva el actual.

## Kilometraje y nivel de combustible (SPEC-192 / SPEC-193)

La migración `0079_auto_mileage_logs` agrega la columna nullable `autos.fuel_bars` y crea la tabla `auto_mileage_logs` (índice `idx_auto_mileage_logs_auto_recorded` por `auto_id, recorded_at DESC, id DESC`, FK `auto_id → autos(id)` con `ON DELETE CASCADE`). Un vehículo **puede** configurar `fuel_bars`: la cantidad de barras o líneas del indicador de combustible, entero entre `2` y `20`; `NULL` significa no configurado. Solo aplica a `car` y `motorcycle` con `fuel_type` distinto de `electric`; en el resto (o con `fuel_type=electric`) un `fuel_bars` no nulo devuelve `capability_not_applicable`.

La migración `0080_auto_mileage_log_note` agrega a `auto_mileage_logs` dos columnas nullable: `note` (comentario opcional, máximo 1000 caracteres) y `photo_updated_at` (marca de versión de la foto). Ambas son aditivas y reversibles: los registros existentes quedan con `note = NULL` y `photo_updated_at = NULL`. El MCP **solo** expone `note` (en create, update y list); `photo_updated_at` y la foto no forman parte de las tools ni de `contracts.json`.

Cada registro de `auto_mileage_logs` guarda `mileage` (entero positivo, kilómetros), `recorded_at` (fecha y hora local en formato canónico `YYYY-MM-DDTHH:MM`, compatible con `datetime-local`, sin zona horaria), `note` opcional y, solo si el vehículo tiene `fuel_bars`, `fuel_level`:

| Campo | Tipo | Regla |
|---|---|---|
| `mileage` | integer | Estrictamente mayor que `0`; decimales, cero, negativos y texto devuelven `invalid_request` |
| `recorded_at` | string `YYYY-MM-DDTHH:MM` | Fecha y hora local válidas; el orden cronológico es lexicográfico |
| `note` | string nullable | Comentario opcional de hasta 1000 caracteres (runas); se recorta; vacío o solo espacios se guarda como `NULL`. En edición, omitirlo conserva el valor actual y `""` lo limpia a `NULL` |
| `fuel_level` | number (REAL) | Nivel en barras, de `1` a `fuel_bars`, múltiplo de `0.5` (medias barras, por ejemplo `4.5`); obligatorio en el alta si el vehículo tiene `fuel_bars` (`fuel_level_required`) y prohibido si `fuel_bars` es `NULL` (`fuel_bars_required`) |
| `fuel_percent` | number (derivado) | `round(fuel_level / fuel_bars * 100, 2)`; por ejemplo `4.5` con `fuel_bars = 8` → `56.25`; no se persiste y es `null` si falta `fuel_level` o `fuel_bars` |

- **Orden no decreciente**: para cada auto, la secuencia ordenada por `(recorded_at ASC, id ASC)` debe tener `mileage` no decreciente. Un alta o edición que quede por debajo de un registro anterior o por encima de uno posterior devuelve `mileage_out_of_order`.
- **Comentario (`note`)**: texto libre opcional; se recorta y se valida en la tool y sobre el valor recortado que no supere 1000 caracteres (`invalid_request`). En el alta, ausente, `null`, vacío o solo espacios se guarda como `NULL`. En la edición con merge parcial, omitirlo conserva el valor actual y `""` (o solo espacios) lo limpia a `NULL`; `note` cuenta como campo válido para la regla de «al menos uno» junto con `mileage`, `recorded_at` y `fuel_level`.
- **Medias barras**: `fuel_level` no finito, menor que `1` o que no sea múltiplo de `0.5` (por ejemplo `4.25`) devuelve `invalid_request`; fuera de `1..fuel_bars` (por ejemplo `0`, `8.5` o `9` con `fuel_bars = 8`) devuelve `fuel_level_out_of_range`. El valor mínimo es `1`, nunca `0`.
- **Cambiar `fuel_bars`**: bajarlo por debajo del máximo `fuel_level` ya registrado devuelve `400 fuel_bars_below_recorded_level`; limpiarlo (`NULL`/`clear_fuel_bars=true`) con registros que tienen `fuel_level` devuelve `409 fuel_bars_in_use`; subirlo se permite y los porcentajes históricos se recalculan con el `fuel_bars` vigente (no hay snapshot por registro).
- **Cascada y foto**: borrar el auto elimina sus registros de kilometraje por `ON DELETE CASCADE` y limpia las fotos de esos registros en disco; `autos_delete` los incluye en la descripción y en los `warnings` del `dry_run`. Borrar un registro de kilometraje elimina también su foto del disco.
- **Foto opcional (solo UI/HTTP, fuera del MCP)**: un registro puede tener una foto JPEG en `DATA_DIR/photos/auto_mileage_logs/{log_id}.jpg`, gestionada únicamente por endpoints HTTP y por la UI (`POST`/`GET`/`DELETE /api/autos/{id}/mileage-logs/{log_id}/photo`). El MCP **no** sube, lee, elimina ni administra la foto, y **no** expone `photo_updated_at` en sus entradas, salidas ni esquemas. El comentario y la foto son independientes: guardar el registro no falla si la foto no se sube.
- **Endpoints MCP**: `GET`/`POST /api/autos/{id}/mileage-logs` y `PUT`/`DELETE /api/autos/{id}/mileage-logs/{log_id}`; el detalle de códigos está en [Errores](#errores) y las reglas por tool en [`auto_mileage_logs_list`](#auto_mileage_logs_list), [`auto_mileage_logs_create`](#auto_mileage_logs_create), [`auto_mileage_logs_update`](#auto_mileage_logs_update) y [`auto_mileage_logs_delete`](#auto_mileage_logs_delete).

## Resumen

| Tool | Tipo | Qué hace | Idempotente |
|---|---|---|---|
| `autos_list` | Lectura | Lista y filtra autos; permite pedir uno por ID | — |
| `autos_inspection_alerts` | Lectura | Estado de inspección de toda la flota en una llamada | — |
| `auto_rentals_list` | Lectura | Lista los alquileres diarios de un auto | — |
| `autos_finance_summary` | Lectura | Resumen mensual de ingresos, gastos y pendientes por auto | — |
| `auto_fuel_logs_list` | Lectura | Lista las cargas de combustible de un auto | — |
| `auto_mileage_logs_list` | Lectura | Lista los registros de kilometraje de un auto con `note`, `fuel_level` y `fuel_percent` | — |
| `autos_create` | Escritura | Crea un auto | No |
| `autos_update` | Escritura | Reemplaza los datos de un auto | Sí |
| `autos_delete` | Escritura | Elimina un vehículo y su historial | No (repetir devuelve `not_found`) |
| `auto_fuel_logs_create` | Escritura | Registra una carga de combustible | No |
| `auto_fuel_logs_update` | Escritura | Edita una carga de combustible con merge parcial | Sí |
| `auto_fuel_logs_delete` | Escritura | Elimina una carga de combustible | No (repetir devuelve `not_found`) |
| `auto_mileage_logs_create` | Escritura | Registra el kilometraje, el comentario opcional `note` y el nivel de combustible en barras | No |
| `auto_mileage_logs_update` | Escritura | Edita un registro de kilometraje con merge parcial (incluido `note`; `""` lo limpia) | Sí |
| `auto_mileage_logs_delete` | Escritura | Elimina un registro de kilometraje y su foto asociada | No (repetir devuelve `not_found`) |
| `auto_rentals_create` | Escritura | Crea un alquiler diario | No |
| `auto_rentals_update` | Escritura | Edita un alquiler diario con merge parcial | Sí |
| `auto_rentals_delete` | Escritura | Elimina un alquiler diario | No (repetir devuelve `not_found`) |
| `autos_maintenance_register` | Escritura | Registra un mantenimiento y sus líneas de mano de obra e insumos | No |
| `auto_inspections_list` | Lectura | Lista las inspecciones de un auto con su cronograma | — |
| `autos_inspection_register` | Escritura | Registra una inspección mecánica y devuelve el cronograma | No |
| `auto_inspections_ignore` | Escritura | Marca un año como atendido/ignorado y devuelve el cronograma | No (repetir devuelve `inspection_year_conflict`) |
| `auto_inspections_update` | Escritura | Edita una inspección con merge parcial | Sí |
| `auto_inspections_delete` | Escritura | Elimina una inspección y sus adjuntos | No (repetir devuelve `not_found`) |
| `autos_insurance_register` | Escritura | Asocia un servicio de seguro al auto | No (repetir devuelve `already_exists`) |
| `auto_maintenances_list` | Lectura | Lista las reparaciones de un auto con costos y reclamo vinculado | — |
| `auto_maintenances_get` | Lectura | Devuelve una reparación con sus líneas y su reclamo | — |
| `auto_maintenances_update` | Escritura | Edita una reparación con merge parcial, incluido `claim_id` | Sí |
| `auto_maintenances_delete` | Escritura | Elimina una reparación y sus líneas | No (repetir devuelve `not_found`) |
| `auto_claims_list` | Lectura | Lista los reclamos de seguro del auto | — |
| `auto_claims_get` | Lectura | Devuelve un reclamo con sus reparaciones y totales por moneda | — |
| `auto_claim_events_list` | Lectura | Lista el historial cronológico del reclamo con la evidencia de cada evento | — |
| `auto_claim_events_get` | Lectura | Devuelve un evento del historial con su evidencia | — |
| `auto_claim_event_attachment_list` | Lectura | Lista la evidencia de un evento del historial | — |
| `auto_claims_create` | Escritura | Presenta un reclamo contra una póliza del auto | No |
| `auto_claims_update` | Escritura | Edita un reclamo con merge parcial y estados | Sí |
| `auto_claims_delete` | Escritura | Elimina un reclamo sin reparaciones | No (repetir devuelve `not_found`) |
| `auto_claim_events_create` | Escritura | Registra un hecho en el historial del reclamo | No |
| `auto_claim_events_update` | Escritura | Edita un evento con merge parcial | Sí |
| `auto_claim_events_delete` | Escritura | Elimina un evento, su evidencia y sus archivos | No (repetir devuelve `not_found`) |
| `auto_claim_event_attachment_add` | Escritura | Adjunta evidencia inline al evento | Sí (deduplica por `sha256`) |
| `auto_claim_event_attachment_delete` | Escritura | Elimina una evidencia y su archivo | No (repetir devuelve `attachment_not_found`) |

## `autos_list`

Lista los autos registrados, ordenados por marca, modelo e ID. Solo lectura.

### Entrada

| Campo | Tipo | Obligatorio | Descripción |
|---|---|---|---|
| `query` | string | No | Filtra por marca, modelo, placa, VIN o tipo de vehículo; ignora mayúsculas y acentos |
| `auto_id` | integer | No | Devuelve solo ese auto; se puede combinar con `query` |

### Ejemplo

```json
{
  "query": "demo"
}
```

### Salida

```json
{
  "query": "demo",
  "count": 1,
  "autos": [
    {
      "id": 1,
      "year": 2024,
      "brand": "Marca Demo",
      "model": "Modelo Demo",
      "color": "white",
      "icon": "vehicle",
      "vin": "VIN0000000000000001",
      "placa": "DEMO-001",
      "fuel_type": "diesel",
      "fuel_bars": 8,
      "vehicle_type": "car"
    }
  ]
}
```

### Reglas

- `query` se compara contra marca, modelo, placa, VIN y `vehicle_type`; `sedan` encuentra `Sedán` y `bicycle` encuentra las bicicletas.
- Si se envían `query` y `auto_id`, se aplican ambos filtros.
- `query` aparece en la salida solo cuando tiene texto.
- `motor`, `chasis`, `vin`, `placa` y `fuel_type` aparecen solo cuando tienen valor.
- `fuel_bars` aparece solo cuando el vehículo lo tiene configurado (entero 2..20); es la cantidad de barras del indicador de combustible (SPEC-192).
- `vehicle_type` es `car`, `motorcycle`, `bicycle`, `e_scooter` u `other`; los autos anteriores a SPEC-191 quedan en `car` por el default de la migración.
- `fuel_type` es `gasoline`, `diesel`, `electric` o vacío en autos legacy creados antes de SPEC-175. En tipos sin carga de combustible el backend no admite un `fuel_type` nuevo.
- `count` es la cantidad de autos devueltos, no el total del sistema.
- No modifica datos.

## `autos_create`

Crea un auto. No es idempotente: repetir la llamada con los mismos datos crea otro auto.

### Entrada

| Campo | Tipo | Obligatorio | Descripción |
|---|---|---|---|
| `year` | integer | Sí | Año del auto, entre 1900 y 2100 |
| `brand` | string | Sí | Marca |
| `model` | string | Sí | Modelo |
| `color` | string | Sí | Código canónico de la paleta |
| `vehicle_type` | string | No | `car` (default), `motorcycle`, `bicycle`, `e_scooter` u `other` |
| `fuel_type` | string | No | `gasoline`, `diesel` o `electric`; vacío lo deja sin tipo. Solo aplica a `car` y `motorcycle` |
| `fuel_bars` | integer | No | Barras del indicador de combustible, entero 2 a 20; solo aplica a `car` y `motorcycle` con `fuel_type` distinto de `electric` |
| `icon` | string | No | Ícono; el default depende de `vehicle_type` |
| `motor` | string | No | Número de motor |
| `chasis` | string | No | Número de chasis |
| `vin` | string | No | VIN |
| `placa` | string | No | Placa |
| `dry_run` | boolean | No | `true` por defecto: previsualiza sin escribir |

La paleta canónica de `color` es: `white`, `black`, `gray`, `silver`, `red`, `blue`, `green`, `yellow`, `orange`, `brown`, `beige`, `gold`, `burgundy`, `light_blue`, `pink`, `purple`.

### Ejemplo

```json
{
  "year": 2024,
  "brand": "Marca Demo",
  "model": "Modelo Demo",
  "color": "white",
  "vehicle_type": "motorcycle",
  "fuel_type": "diesel",
  "fuel_bars": 8,
  "vin": "VIN0000000000000001",
  "placa": "DEMO-001",
  "dry_run": true
}
```

### Salida con `dry_run`

```json
{
  "status": "planned",
  "dry_run": true,
  "planned": {
    "id": 0,
    "year": 2024,
    "brand": "Marca Demo",
    "model": "Modelo Demo",
    "color": "white",
    "icon": "moto",
    "vin": "VIN0000000000000001",
    "placa": "DEMO-001",
    "fuel_type": "diesel",
    "fuel_bars": 8,
    "vehicle_type": "motorcycle"
  }
}
```

`id: 0` es un marcador: el auto todavía no existe. La salida refleja los valores normalizados (espacios recortados, `color` en minúsculas e `icon` con el default de su tipo).

### Salida con escritura

```json
{
  "status": "created",
  "dry_run": false,
  "auto": {
    "id": 1,
    "year": 2024,
    "brand": "Marca Demo",
    "model": "Modelo Demo",
    "color": "white",
    "icon": "moto",
    "vin": "VIN0000000000000001",
    "placa": "DEMO-001",
    "fuel_type": "diesel",
    "fuel_bars": 8,
    "vehicle_type": "motorcycle"
  }
}
```

### Reglas

- `dry_run=true` (default) no llama a `POST /api/autos`.
- Con `dry_run=false` y la compuerta activa crea el auto y devuelve `status: created`.
- **No es idempotente**: no deduplica por placa ni VIN. Antes de crear, usá `autos_list` para verificar que no exista.
- `vehicle_type` es opcional: si se omite, el vehículo se crea como `car`. Un valor fuera de `car`, `motorcycle`, `bicycle`, `e_scooter` u `other` devuelve `invalid_request`.
- `icon` por defecto depende del tipo: `car` y `other` → `vehicle`, `motorcycle` → `moto`, `bicycle` → `bicycle`, `e_scooter` → `scooter`.
- `fuel_type` acepta `gasoline`, `diesel` o `electric`; un valor distinto devuelve `invalid_request`. Vacío crea el auto sin tipo (útil para autos legacy). En un tipo sin carga de combustible (`bicycle`, `e_scooter`, `other`), un `fuel_type` no vacío devuelve `capability_not_applicable`.
- `fuel_bars` es opcional (entero 2 a 20, default `NULL`) y solo aplica a `car` y `motorcycle` con `fuel_type` distinto de `electric`; en otro tipo o en un auto eléctrico devuelve `capability_not_applicable` (la tool lo detecta antes con `invalid_request`). Un valor fuera de 2..20 devuelve `invalid_request` en la tool o `fuel_bars_invalid` en el backend.
- Un `year` fuera de rango, marca/modelo/color vacíos o un color fuera de la paleta devuelven `invalid_request`.
- El preflight de `dry_run` valida forma, rango de año, `vehicle_type`, `fuel_type` y `fuel_bars`, pero **no** la paleta de color: eso lo hace el backend al escribir.

## `autos_update`

Actualiza un auto existente. El endpoint es un `PUT`: reemplaza el registro completo.

### Entrada

| Campo | Tipo | Obligatorio | Descripción |
|---|---|---|---|
| `auto_id` | integer | Sí | ID del auto a actualizar |
| `year` | integer | Sí | Año del auto, entre 1900 y 2100 |
| `brand` | string | Sí | Marca |
| `model` | string | Sí | Modelo |
| `color` | string | Sí | Código canónico de la paleta |
| `vehicle_type` | string | No | `car`, `motorcycle`, `bicycle`, `e_scooter` u `other`; si se omite conserva el actual |
| `fuel_type` | string | No | `gasoline`, `diesel` o `electric`; vacío lo limpia. Solo aplica a `car` y `motorcycle` |
| `fuel_bars` | integer | No | Barras del indicador de combustible, entero 2 a 20; si se omite conserva la actual y `clear_fuel_bars` la limpia |
| `clear_fuel_bars` | boolean | No | Si es `true` borra `fuel_bars` (`null`); no se puede combinar con `fuel_bars` |
| `icon` | string | No | Ícono; si se omite conserva el actual |
| `motor` | string | No | Número de motor; vacío lo limpia |
| `chasis` | string | No | Número de chasis; vacío lo limpia |
| `vin` | string | No | VIN; vacío lo limpia |
| `placa` | string | No | Placa; vacía la limpia |
| `dry_run` | boolean | No | `true` por defecto: previsualiza sin escribir |

### Ejemplo

```json
{
  "auto_id": 1,
  "year": 2024,
  "brand": "Marca Demo",
  "model": "Modelo Demo Actualizado",
  "color": "black",
  "vehicle_type": "car",
  "fuel_type": "gasoline",
  "fuel_bars": 8,
  "icon": "vehicle",
  "vin": "VIN0000000000000001",
  "placa": "DEMO-001",
  "dry_run": true
}
```

### Salida con `dry_run`

```json
{
  "status": "planned",
  "dry_run": true,
  "planned": {
    "id": 1,
    "year": 2024,
    "brand": "Marca Demo",
    "model": "Modelo Demo Actualizado",
    "color": "black",
    "icon": "vehicle",
    "vin": "VIN0000000000000001",
    "placa": "DEMO-001",
    "fuel_type": "gasoline",
    "fuel_bars": 8,
    "vehicle_type": "car"
  }
}
```

### Salida con escritura

```json
{
  "status": "updated",
  "dry_run": false,
  "auto": {
    "id": 1,
    "year": 2024,
    "brand": "Marca Demo",
    "model": "Modelo Demo Actualizado",
    "color": "black",
    "icon": "vehicle",
    "vin": "VIN0000000000000001",
    "placa": "DEMO-001",
    "fuel_type": "gasoline",
    "fuel_bars": 8,
    "vehicle_type": "car"
  }
}
```

### Reglas

- Enviá siempre `year`, `brand`, `model` y `color`: el `PUT` reemplaza el registro.
- Si omitís `vehicle_type`, la tool envía el campo vacío y el backend **conserva el tipo actual**.
- Si omitís `icon`, la tool consulta el vehículo y **conserva el ícono actual** (aunque cambie `vehicle_type`).
- Si omitís `fuel_bars`, la tool consulta el vehículo y **conserva la cantidad actual**; `clear_fuel_bars=true` la limpia (`null`). Enviar `fuel_bars` y `clear_fuel_bars=true` a la vez devuelve `invalid_request`.
- Si omitís `motor`, `chasis`, `vin`, `placa` o `fuel_type`, se envían vacíos y **se limpian**. Para conservar un valor, reenvialo tal como está.
- `vehicle_type` solo acepta `car`, `motorcycle`, `bicycle`, `e_scooter` u `other`; un valor distinto devuelve `invalid_request`.
- `fuel_type` acepta `gasoline`, `diesel` o `electric`; un valor distinto devuelve `invalid_request`. Un auto con cargas registradas puede cambiar de tipo, pero cada carga conserva su propio `fuel_type`.
- Si el tipo resultante no admite combustible (`bicycle`, `e_scooter`, `other`) y `fuel_type` no está vacío, devuelve `capability_not_applicable`: para dejarlo sin combustible, enviá `fuel_type` vacío en la misma edición.
- `fuel_bars` solo aplica a `car` y `motorcycle` con `fuel_type` distinto de `electric`: en otro tipo o en un eléctrico, un `fuel_bars` resultante no nulo devuelve `capability_not_applicable`; al cambiar a otro tipo o a eléctrico, enviá `clear_fuel_bars=true` si había `fuel_bars`.
- Un `fuel_bars` fuera de 2..20 devuelve `invalid_request` en la tool o `fuel_bars_invalid` en el backend.
- Bajar `fuel_bars` por debajo del máximo `fuel_level` ya registrado en el historial de kilometraje devuelve `400 fuel_bars_below_recorded_level`; limpiarlo (`clear_fuel_bars=true` o `fuel_bars: null` en HTTP) con registros que tienen `fuel_level` devuelve `409 fuel_bars_in_use`.
- En `dry_run`, la tool consulta el auto: un `auto_id` inexistente devuelve `not_found` sin escribir.
- Es idempotente: repetir el mismo `PUT` deja el auto en el mismo estado.

## `autos_delete`

Elimina un vehículo y **arrastra** su historial: mantenimientos, inspecciones mecánicas, cargas de combustible, registros de kilometraje (con sus fotos) y reclamos de seguro (con sus eventos y evidencia). Tiene `dry_run=true` por defecto.

### Entrada

| Campo | Tipo | Obligatorio | Descripción |
|---|---|---|---|
| `auto_id` | integer | Sí | ID del vehículo a eliminar; debe ser mayor que `0` |
| `dry_run` | boolean | No | `true` por defecto: previsualiza sin escribir |

### Ejemplo

```json
{
  "auto_id": 1
}
```

### Salida con `dry_run`

La vista previa consulta el vehículo y advierte qué historial se arrastra; no escribe.

```json
{
  "status": "planned",
  "dry_run": true,
  "auto": {
    "id": 1,
    "year": 2024,
    "brand": "Marca Demo",
    "model": "Modelo Demo",
    "color": "white",
    "icon": "vehicle",
    "vin": "VIN0000000000000001",
    "placa": "DEMO-001",
    "fuel_type": "diesel",
    "vehicle_type": "car"
  },
  "warnings": [
    "El borrado elimina también los mantenimientos, inspecciones, cargas de combustible, registros de kilometraje y reclamos del vehículo.",
    "Si el vehículo tiene pólizas o alquileres, la API rechaza el borrado con auto_has_dependencies."
  ]
}
```

### Salida con escritura

```json
{
  "status": "deleted",
  "dry_run": false,
  "auto_id": 1
}
```

### Reglas

- `dry_run=true` (default) consulta `GET /api/autos/{id}` y devuelve el vehículo y las advertencias; un `auto_id` inexistente devuelve `not_found`.
- El preflight de `dry_run` **no** verifica dependencias: las detecta el `DELETE` al escribir.
- Con `dry_run=false` y la compuerta activa llama a `DELETE /api/autos/{id}` y devuelve `status: deleted`.
- Si el vehículo tiene pólizas (`auto_services`), alquileres (`auto_rentals`) o es destino de un servicio `scope=auto`, la API responde `409 auto_has_dependencies` y no borra: eliminá o desasociá esos registros primero.
- El borrado arrastra mantenimientos, inspecciones, cargas, registros de kilometraje (`auto_mileage_logs` por `ON DELETE CASCADE`) y reclamos; limpia las fotos de los registros de kilometraje en `DATA_DIR/photos/auto_mileage_logs/{log_id}.jpg`; los reclamos eliminan en cascada sus eventos y su evidencia, y se limpia el directorio del vehículo en el volumen de datos.
- Con `P40LA_MCP_ALLOW_WRITES=false` y `dry_run=false` devuelve `writes_disabled` sin llamar a la API.
- **No es idempotente**: un segundo `DELETE` del mismo `auto_id` devuelve `not_found`.

## `auto_fuel_logs_list`

Lista las cargas de combustible de un auto, de la más reciente a la más antigua. Solo lectura.

### Entrada

| Campo | Tipo | Obligatorio | Descripción |
|---|---|---|---|
| `auto_id` | integer | Sí | ID del auto; debe ser mayor que `0` |
| `log_id` | integer | No | Si se indica, devuelve solo esa carga |

### Ejemplo

```json
{
  "auto_id": 1
}
```

### Salida

```json
{
  "auto_id": 1,
  "count": 2,
  "items": [
    {
      "id": 31,
      "auto_id": 1,
      "filled_on": "2026-11-15",
      "fuel_type": "diesel",
      "quantity": 40,
      "unit": "liters",
      "amount": 50.00,
      "currency_id": 1,
      "institution_id": 7,
      "institution_name": "Gasolinera Demo",
      "created_at": "2026-11-15T10:00:00Z",
      "updated_at": "2026-11-15T10:00:00Z"
    },
    {
      "id": 28,
      "auto_id": 1,
      "filled_on": "2026-10-02",
      "fuel_type": "gasoline",
      "quantity": 12.5,
      "unit": "gallons",
      "amount": 45.00,
      "currency_id": 1,
      "institution_id": 7,
      "institution_name": "Gasolinera Demo",
      "created_at": "2026-10-02T09:30:00Z",
      "updated_at": "2026-10-02T09:30:00Z"
    }
  ]
}
```

### Reglas

- Ordena por `filled_on` descendente y desempata por `id` descendente.
- `institution_id` e `institution_name` identifican la gasolinera; el nombre se resuelve desde `institutions`.
- `count` es la cantidad de cargas devueltas, no el total del sistema.
- Sin cargas devuelve `count: 0` e `items: []`.
- `log_id` se filtra sobre las cargas del auto: un ID de otro vehículo devuelve `count: 0`, no un error.
- Un `auto_id` inexistente devuelve `not_found`.
- No modifica datos y no depende de la compuerta de escritura.

## `auto_fuel_logs_create`

Registra una carga de combustible. No es idempotente: repetir la llamada con los mismos datos crea otra carga.

### Entrada

| Campo | Tipo | Obligatorio | Descripción |
|---|---|---|---|
| `auto_id` | integer | Sí | ID del auto; debe ser mayor que `0` |
| `filled_on` | string `YYYY-MM-DD` | Sí | Fecha de la carga |
| `quantity` | number | Sí | Cantidad cargada; mayor que `0` |
| `unit` | string | Sí | `liters` o `gallons` |
| `amount` | number | Sí | Monto pagado; mayor que `0` |
| `currency_id` | integer | Sí | ID de una moneda existente; mayor que `0` |
| `institution_id` | integer | Sí | ID de una institución con categoría `gas_station` y ámbito `auto` o `both` |
| `fuel_type` | string | No | `gasoline` o `diesel`; si se omite usa el `fuel_type` del auto |
| `dry_run` | boolean | No | `true` por defecto: previsualiza sin escribir |

`unit` y `fuel_type` se normalizan a minúsculas. `quantity` y `amount` se envían como números decimales, sin redondeo.

### Ejemplo

```json
{
  "auto_id": 1,
  "filled_on": "2026-11-15",
  "quantity": 40,
  "unit": "liters",
  "amount": 50.00,
  "currency_id": 1,
  "institution_id": 7,
  "fuel_type": "diesel",
  "dry_run": true
}
```

### Salida con `dry_run`

```json
{
  "status": "planned",
  "dry_run": true,
  "planned": {
    "filled_on": "2026-11-15",
    "fuel_type": "diesel",
    "quantity": 40,
    "unit": "liters",
    "amount": 50.00,
    "currency_id": 1,
    "institution_id": 7
  }
}
```

El plan muestra el cuerpo normalizado que se enviaría al `POST`; todavía no existen `id`, `institution_name`, `created_at` ni `updated_at`.

### Salida con escritura

```json
{
  "status": "created",
  "dry_run": false,
  "fuel_log": {
    "id": 31,
    "auto_id": 1,
    "filled_on": "2026-11-15",
    "fuel_type": "diesel",
    "quantity": 40,
    "unit": "liters",
    "amount": 50.00,
    "currency_id": 1,
    "institution_id": 7,
    "institution_name": "Gasolinera Demo",
    "created_at": "2026-11-15T10:00:00Z",
    "updated_at": "2026-11-15T10:00:00Z"
  }
}
```

### Reglas

- `filled_on` no puede quedar vacío y debe tener formato `YYYY-MM-DD`; un formato inválido devuelve `invalid_request`.
- `quantity` y `amount` mayores que `0`; `unit` solo acepta `liters` o `gallons`.
- `fuel_type` es opcional: si se omite, se usa el del auto. Si el auto no tiene tipo, el backend devuelve `invalid_request`; en ese caso enviá `fuel_type` explícito.
- Un auto con `fuel_type=electric` no registra combustible: devuelve `invalid_request`.
- Un vehículo cuyo `vehicle_type` no admite combustible (`bicycle`, `e_scooter`, `other`) devuelve `capability_not_applicable`: la capacidad solo existe para `car` y `motorcycle`.
- `institution_id` debe apuntar a una institución con categoría `gas_station` y ámbito `auto` o `both`; cualquier otra devuelve `invalid_request`. Para obtener el ID, usá `entities_search` con `entity: "institution"` y `scope: "auto"`.
- `currency_id` debe existir; una moneda inexistente devuelve `invalid_request`.
- `dry_run=true` (default) no llama al `POST`; con `false` y la compuerta activa crea la carga.
- **No es idempotente**: repetir el alta crea otra carga.

## `auto_fuel_logs_update`

Edita una carga de combustible existente con **merge parcial**: lo omitido conserva su valor actual.

### Entrada

| Campo | Tipo | Obligatorio | Descripción |
|---|---|---|---|
| `auto_id` | integer | Sí | ID del auto |
| `log_id` | integer | Sí | ID de la carga |
| `filled_on` | string `YYYY-MM-DD` | No | Nueva fecha |
| `quantity` | number | No | Nueva cantidad; mayor que `0` |
| `unit` | string | No | `liters` o `gallons` |
| `amount` | number | No | Nuevo monto; mayor que `0` |
| `currency_id` | integer | No | Nueva moneda |
| `institution_id` | integer | No | Nueva gasolinera |
| `fuel_type` | string | No | `gasoline` o `diesel` |
| `dry_run` | boolean | No | `true` por defecto: previsualiza sin escribir |

### Ejemplo

```json
{
  "auto_id": 1,
  "log_id": 31,
  "amount": 52.50,
  "dry_run": false
}
```

### Salida con escritura

```json
{
  "status": "updated",
  "dry_run": false,
  "fuel_log": {
    "id": 31,
    "auto_id": 1,
    "filled_on": "2026-11-15",
    "fuel_type": "diesel",
    "quantity": 40,
    "unit": "liters",
    "amount": 52.50,
    "currency_id": 1,
    "institution_id": 7,
    "institution_name": "Gasolinera Demo",
    "created_at": "2026-11-15T10:00:00Z",
    "updated_at": "2026-11-16T08:15:00Z"
  }
}
```

### Reglas

- La tool exige `auto_id` y `log_id` mayores que `0`; si se envían, `filled_on` no puede estar vacío y `quantity`/`amount` deben ser mayores que `0`.
- El backend completa los campos omitidos con la carga actual y revalida el conjunto: fecha, tipo, unidad, cantidad, monto, moneda e institución.
- `institution_id` solo se revalida como gasolinera cuando cambia; una carga histórica sigue siendo editable si la institución dejó de tener la categoría.
- `fuel_type` solo acepta `gasoline` o `diesel`; un auto `electric` no admite cargas.
- `dry_run=true` (default) devuelve `status: "planned"` con **solo los campos del cuerpo que se enviarían**, sin consultar la carga actual; el backend hace el merge al escribir.
- Con `dry_run=false`, un `log_id` que no pertenece al auto devuelve `not_found` sin escribir.
- Es idempotente: repetir la misma edición deja la carga en el mismo estado.

## `auto_fuel_logs_delete`

Elimina una carga de combustible. Tiene `dry_run=true` por defecto.

### Entrada

| Campo | Tipo | Obligatorio | Descripción |
|---|---|---|---|
| `auto_id` | integer | Sí | ID del auto |
| `log_id` | integer | Sí | ID de la carga |
| `dry_run` | boolean | No | `true` por defecto: previsualiza sin escribir |

### Ejemplo

```json
{
  "auto_id": 1,
  "log_id": 31
}
```

### Salida con `dry_run`

```json
{
  "status": "planned",
  "dry_run": true,
  "planned": {
    "auto_id": 1,
    "log_id": 31
  }
}
```

`dry_run` no consulta la API: no verifica que la carga exista. La baja real confirma la existencia.

### Salida con escritura

```json
{
  "status": "deleted",
  "dry_run": false,
  "auto_id": 1,
  "log_id": 31
}
```

### Reglas

- `dry_run=true` (default) no llama al `DELETE` y devuelve exactamente `auto_id` y `log_id`.
- Con `dry_run=false` y la compuerta activa elimina la carga y devuelve `status: "deleted"`.
- Un `auto_id` o un `log_id` inexistente, o una carga de otro auto, devuelve `not_found` sin escribir.
- **No es idempotente**: repetir el borrado devuelve `not_found`.

## `auto_mileage_logs_list`

Lista los registros de kilometraje de un auto, del más reciente al más antiguo (`recorded_at DESC, id DESC`), con el comentario opcional, el nivel de combustible en barras y el porcentaje derivado. Solo lectura.

### Entrada

| Campo | Tipo | Obligatorio | Descripción |
|---|---|---|---|
| `auto_id` | integer | Sí | ID del auto; debe ser mayor que `0` |
| `log_id` | integer | No | Si se indica, devuelve solo ese registro de kilometraje |

### Ejemplo

```json
{
  "auto_id": 1
}
```

### Salida

```json
{
  "auto_id": 1,
  "count": 1,
  "items": [
    {
      "id": 1,
      "auto_id": 1,
      "mileage": 15200,
      "recorded_at": "2026-12-20T09:30",
      "note": "Demo: cambio de aceite",
      "fuel_level": 4.5,
      "fuel_percent": 56.25,
      "created_at": "2026-12-20T09:31:00Z",
      "updated_at": "2026-12-20T09:31:00Z"
    }
  ]
}
```

`fuel_percent` es derivado: `round(fuel_level / fuel_bars * 100, 2)`; con el vehículo de ejemplo (`fuel_bars: 8`) y `fuel_level: 4.5` da `56.25`. `note` es `null` cuando el registro no tiene comentario.

### Reglas

- Ordena por `recorded_at` descendente y desempata por `id` descendente; `count` es la cantidad de registros devueltos, no el total del sistema.
- Cada registro incluye `note` (string o `null`), `fuel_level` (barras, medias barras) y `fuel_percent` derivado; `fuel_level` y `fuel_percent` son `null` si el vehículo no tiene `fuel_bars` o el registro no tiene nivel.
- La salida **no** incluye `photo_updated_at` ni datos de la foto: el MCP no administra imágenes de kilometraje.
- `fuel_percent` no se persiste: se calcula con el `fuel_bars` vigente del vehículo; si se cambia `fuel_bars`, los porcentajes históricos se recalculan.
- Sin registros devuelve `count: 0` e `items: []`.
- `log_id` se filtra sobre los registros del auto: un ID de otro vehículo devuelve `count: 0`, no un error.
- Un `auto_id` inexistente devuelve `not_found`.
- No modifica datos y no depende de la compuerta de escritura.

## `auto_mileage_logs_create`

Registra el kilometraje de un vehículo, un comentario opcional (`note`) y, si el vehículo tiene `fuel_bars` configurado, el nivel de combustible en barras. Es la tool de registro de kilometraje; la foto opcional se sube solo desde la UI/HTTP. **No es idempotente**: repetir la llamada con los mismos datos crea otro registro.

### Entrada

| Campo | Tipo | Obligatorio | Descripción |
|---|---|---|---|
| `auto_id` | integer | Sí | ID del auto; debe ser mayor que `0` |
| `mileage` | integer | Sí | Kilometraje en kilómetros; entero estrictamente mayor que `0` |
| `recorded_at` | string `YYYY-MM-DDTHH:MM` | Sí | Fecha y hora local (compatible con `datetime-local`); no puede quedar vacía |
| `note` | string | No | Comentario opcional del registro; texto de hasta 1000 caracteres, se recorta y vacío o solo espacios se guarda como `NULL` |
| `fuel_level` | number | Condicional | Nivel de combustible en barras, de `1` a `fuel_bars` y múltiplo de `0.5` (por ejemplo `4.5`); obligatorio si el auto tiene `fuel_bars` |
| `dry_run` | boolean | No | `true` por defecto: previsualiza sin escribir |

### Ejemplo

```json
{
  "auto_id": 1,
  "mileage": 15200,
  "recorded_at": "2026-12-20T09:30",
  "note": "Demo: cambio de aceite",
  "fuel_level": 4.5,
  "dry_run": true
}
```

### Salida con `dry_run`

```json
{
  "status": "planned",
  "dry_run": true,
  "planned": {
    "mileage": 15200,
    "recorded_at": "2026-12-20T09:30",
    "note": "Demo: cambio de aceite",
    "fuel_level": 4.5
  }
}
```

### Salida con escritura

```json
{
  "status": "created",
  "dry_run": false,
  "mileage_log": {
    "id": 1,
    "auto_id": 1,
    "mileage": 15200,
    "recorded_at": "2026-12-20T09:30",
    "note": "Demo: cambio de aceite",
    "fuel_level": 4.5,
    "fuel_percent": 56.25,
    "created_at": "2026-12-20T09:31:00Z",
    "updated_at": "2026-12-20T09:31:00Z"
  }
}
```

### Reglas

- `auto_id` debe ser mayor que `0`; `mileage` entero mayor que `0` (cero, negativos, decimales y texto devuelven `invalid_request`); `recorded_at` no vacía y con formato `YYYY-MM-DDTHH:MM` válido (inválida o vacía devuelve `invalid_request`).
- `note` es opcional: si se envía, se recorta; vacío o solo espacios (o `null`) se persiste como `NULL` y el alta no falla. Si el texto recortado supera los 1000 caracteres, la tool devuelve `invalid_request` antes de llamar al backend.
- **Orden no decreciente**: el nuevo `mileage` no puede ser inferior al de un registro anterior (`recorded_at` menor, desempatado por `id`) ni superior al de un registro posterior; la violación devuelve `mileage_out_of_order`. Valores iguales se aceptan.
- Si el vehículo tiene `fuel_bars`, `fuel_level` es **obligatorio** (`fuel_level_required`), debe estar entre `1` y `fuel_bars` (`fuel_level_out_of_range`; el mínimo es `1`, nunca `0`) y ser múltiplo de `0.5` (`invalid_request` si no lo es o no es finito). El backend devuelve `fuel_percent` derivado.
- Si el vehículo **no** tiene `fuel_bars` y se envía `fuel_level`, devuelve `fuel_bars_required`. En vehículos sin capacidad de combustible o eléctricos, `fuel_level` se omite y un valor no nulo devuelve `capability_not_applicable`.
- `fuel_level` se valida en la tool con `fuel_level >= 1` y múltiplo de `0.5` (por ejemplo `4.5`); el resto de las reglas las valida el backend.
- `dry_run=true` (default) no llama al `POST` y devuelve el cuerpo planificado; con `dry_run=false` y la compuerta activa (`P40LA_MCP_ALLOW_WRITES=true`) crea el registro.
- La tool no recibe ni devuelve fotos: la foto opcional se sube después desde la UI mediante `POST /api/autos/{id}/mileage-logs/{log_id}/photo`.
- Un `auto_id` inexistente devuelve `not_found`.
- **No es idempotente**: repetir el alta crea otro registro; verificá con `auto_mileage_logs_list` antes de reintentar.

## `auto_mileage_logs_update`

Edita un registro de kilometraje existente con **merge parcial**: lo omitido conserva su valor actual. Requiere `auto_id` y `log_id`.

### Entrada

| Campo | Tipo | Obligatorio | Descripción |
|---|---|---|---|
| `auto_id` | integer | Sí | ID del auto; debe ser mayor que `0` |
| `log_id` | integer | Sí | ID del registro de kilometraje; debe ser mayor que `0` |
| `mileage` | integer | No | Nuevo kilometraje; entero mayor que `0` |
| `recorded_at` | string `YYYY-MM-DDTHH:MM` | No | Nueva fecha y hora local; no puede quedar vacía |
| `note` | string | No | Nuevo comentario (máximo 1000 caracteres, se recorta); si se omite conserva el actual y `""` lo limpia a `NULL` |
| `fuel_level` | number | No | Nuevo nivel en barras, de `1` a `fuel_bars` en medias barras; si se omite conserva el actual |
| `dry_run` | boolean | No | `true` por defecto: previsualiza sin escribir |

Al menos uno de `mileage`, `recorded_at`, `fuel_level` o `note` debe enviarse. `fuel_level` no se puede limpiar con `null`: si se omite conserva el valor actual. `note` sí se limpia enviando `""`: omitido conserva el valor actual (también si se envía `null`).

### Ejemplo

```json
{
  "auto_id": 1,
  "log_id": 1,
  "mileage": 15400,
  "note": "Demo: cambio de aceite y filtro",
  "fuel_level": 5,
  "dry_run": false
}
```

### Salida con `dry_run`

```json
{
  "status": "planned",
  "dry_run": true,
  "planned": {
    "mileage": 15400,
    "note": "Demo: cambio de aceite y filtro",
    "fuel_level": 5
  }
}
```

`dry_run` devuelve solo los campos del cuerpo que se enviarían, sin consultar el registro actual; el backend hace el merge al escribir. Si se envía `note: ""`, el `planned` la incluye vacía para indicar que se limpiará el comentario.

### Salida con escritura

```json
{
  "status": "updated",
  "dry_run": false,
  "mileage_log": {
    "id": 1,
    "auto_id": 1,
    "mileage": 15400,
    "recorded_at": "2026-12-20T09:30",
    "note": "Demo: cambio de aceite y filtro",
    "fuel_level": 5,
    "fuel_percent": 62.5,
    "created_at": "2026-12-20T09:31:00Z",
    "updated_at": "2026-12-21T08:15:00Z"
  }
}
```

### Reglas

- La tool exige `auto_id` y `log_id` mayores que `0` y al menos un campo editable (`mileage`, `recorded_at`, `fuel_level` o `note`); `mileage` debe ser mayor que `0`, `recorded_at` no puede quedar vacío, `fuel_level` debe ser `>= 1` y múltiplo de `0.5`, y `note` recortado no puede superar los 1000 caracteres (`invalid_request`).
- `note: ""` (o solo espacios) limpia el comentario y lo guarda como `NULL`; omitir `note` o enviar `null` conserva el comentario actual. Un registro existente con `note = NULL` se puede editar normalmente para agregar un comentario.
- El backend completa los campos omitidos con el registro actual y revalida el conjunto: formato de fecha, orden no decreciente (`mileage_out_of_order`, excluyendo el propio registro), rango y aplicabilidad de `fuel_level` (`fuel_level_out_of_range`, `fuel_bars_required`, `capability_not_applicable`) y múltiplo de `0.5` (`invalid_request`).
- El `fuel_percent` devuelto se recalcula con el `fuel_bars` vigente del vehículo.
- Con `dry_run=false`, un `auto_id` o `log_id` inexistente, o un registro de otro auto, devuelve `not_found` sin escribir.
- La tool no toca la foto del registro: su gestión es solo UI/HTTP.
- Es idempotente: repetir la misma edición deja el registro en el mismo estado.

## `auto_mileage_logs_delete`

Elimina un registro de kilometraje. Tiene `dry_run=true` por defecto.

### Entrada

| Campo | Tipo | Obligatorio | Descripción |
|---|---|---|---|
| `auto_id` | integer | Sí | ID del auto; debe ser mayor que `0` |
| `log_id` | integer | Sí | ID del registro de kilometraje; debe ser mayor que `0` |
| `dry_run` | boolean | No | `true` por defecto: previsualiza sin escribir |

### Ejemplo

```json
{
  "auto_id": 1,
  "log_id": 1
}
```

### Salida con `dry_run`

```json
{
  "status": "planned",
  "dry_run": true,
  "planned": {
    "auto_id": 1,
    "log_id": 1
  }
}
```

`dry_run` no consulta la API: no verifica que el registro exista. La baja real confirma la existencia.

### Salida con escritura

```json
{
  "status": "deleted",
  "dry_run": false,
  "auto_id": 1,
  "log_id": 1
}
```

### Reglas

- `dry_run=true` (default) no llama al `DELETE` y devuelve exactamente `auto_id` y `log_id`.
- Con `dry_run=false` y la compuerta activa (`P40LA_MCP_ALLOW_WRITES=true`) elimina el registro y devuelve `status: "deleted"`. El backend borra también la foto del registro en disco (`DATA_DIR/photos/auto_mileage_logs/{log_id}.jpg`) y limpia `photo_updated_at`.
- Un `auto_id` o un `log_id` inexistente, o un registro de otro auto, devuelve `not_found` sin escribir.
- **No es idempotente**: repetir el borrado devuelve `not_found`. El contrato de la tool no cambia por la limpieza de la foto.

## `auto_rentals_list`

Lista los alquileres diarios de un auto. Solo lectura.

### Entrada

| Campo | Tipo | Obligatorio | Descripción |
|---|---|---|---|
| `auto_id` | integer | Sí | ID del auto; debe ser mayor que `0` |

### Ejemplo

```json
{
  "auto_id": 1
}
```

### Salida

```json
{
  "auto_id": 1,
  "count": 1,
  "items": [
    {
      "id": 3,
      "auto_id": 1,
      "start_date": "2026-01-30",
      "end_date": "2026-02-02",
      "daily_amount": 100.00,
      "currency_id": 1,
      "status": "paid",
      "tenant": "Cliente Demo",
      "notes": "Alquiler demo",
      "days": 4,
      "total": 400.00
    }
  ]
}
```

### Reglas

- El rango es **inclusivo**: `2026-01-30` a `2026-02-02` son 4 días.
- `days` y `total` los calcula el backend; `total = daily_amount × days`.
- Ordena por fecha de inicio descendente y luego por `id` descendente.
- Devuelve todos los alquileres del auto, sin paginación ni filtro de fechas.
- No modifica datos.

## `auto_rentals_create`

Crea un alquiler diario. No es idempotente: repetir la llamada con los mismos datos crea otro alquiler.

### Entrada

| Campo | Tipo | Obligatorio | Descripción |
|---|---|---|---|
| `auto_id` | integer | Sí | ID del auto |
| `start_date` | string `YYYY-MM-DD` | Sí | Fecha de inicio |
| `end_date` | string `YYYY-MM-DD` | Sí | Fecha de fin, inclusiva; no puede ser anterior a `start_date` |
| `daily_amount` | number | Sí | Monto por día; no puede ser negativo |
| `currency_id` | integer | Sí | ID de una moneda existente |
| `status` | string | No | `pending` (default) o `paid` |
| `tenant` | string | No | Nombre del cliente |
| `notes` | string | No | Notas |
| `dry_run` | boolean | No | `true` por defecto: previsualiza sin escribir |

### Ejemplo

```json
{
  "auto_id": 1,
  "start_date": "2026-01-30",
  "end_date": "2026-02-02",
  "daily_amount": 100.00,
  "currency_id": 1,
  "status": "paid",
  "tenant": "Cliente Demo",
  "notes": "Alquiler demo",
  "dry_run": true
}
```

### Salida con `dry_run`

El plan muestra el cuerpo normalizado, sin `id`, `days` ni `total` porque todavía no existe el registro.

```json
{
  "status": "planned",
  "dry_run": true,
  "rental": {
    "start_date": "2026-01-30",
    "end_date": "2026-02-02",
    "daily_amount": 100.00,
    "currency_id": 1,
    "status": "paid",
    "tenant": "Cliente Demo",
    "notes": "Alquiler demo"
  }
}
```

### Salida con escritura

```json
{
  "status": "created",
  "dry_run": false,
  "rental": {
    "id": 3,
    "auto_id": 1,
    "start_date": "2026-01-30",
    "end_date": "2026-02-02",
    "daily_amount": 100.00,
    "currency_id": 1,
    "status": "paid",
    "tenant": "Cliente Demo",
    "notes": "Alquiler demo",
    "days": 4,
    "total": 400.00
  }
}
```

El rango del ejemplo ocupa 4 días: el 30 y 31 de enero y el 1 y 2 de febrero. El total es `100 × 4 = 400`; para el resumen mensual se prorratea como **200 en enero** y **200 en febrero**.

### Reglas

- Las fechas deben tener formato `YYYY-MM-DD` y `end_date` no puede ser anterior a `start_date`; si no, devuelve `invalid_date`.
- `daily_amount` negativo devuelve `invalid_value`; `currency_id` menor o igual a `0` devuelve `invalid_request`.
- `status` se normaliza a minúsculas; vacío usa `pending` y un valor fuera de `pending`/`paid` devuelve `invalid_value`.
- `tenant` y `notes` se recortan; pueden quedar vacíos.
- `dry_run=true` (default) no llama al `POST`; con `false` y la compuerta activa crea el alquiler.
- Un auto o una moneda inexistente los rechaza la API con `invalid_request`.
- **No es idempotente**: repetir el alta crea otro alquiler.

## `auto_rentals_update`

Edita un alquiler diario existente con **merge parcial**: lo omitido conserva su valor actual.

### Entrada

| Campo | Tipo | Obligatorio | Descripción |
|---|---|---|---|
| `auto_id` | integer | Sí | ID del auto |
| `rental_id` | integer | Sí | ID del alquiler |
| `start_date` | string `YYYY-MM-DD` | No | Nueva fecha de inicio |
| `end_date` | string `YYYY-MM-DD` | No | Nueva fecha de fin, inclusiva |
| `daily_amount` | number | No | Nuevo monto por día; no puede ser negativo |
| `currency_id` | integer | No | Nueva moneda |
| `status` | string | No | `pending` o `paid` |
| `tenant` | string | No | Nombre del cliente; vacío lo limpia |
| `notes` | string | No | Notas; vacío las limpia |
| `dry_run` | boolean | No | `true` por defecto: previsualiza sin escribir |

### Ejemplo

```json
{
  "auto_id": 1,
  "rental_id": 3,
  "status": "paid",
  "notes": "Pagado en efectivo",
  "dry_run": false
}
```

### Salida con escritura

```json
{
  "status": "updated",
  "dry_run": false,
  "rental": {
    "id": 3,
    "auto_id": 1,
    "start_date": "2026-01-30",
    "end_date": "2026-02-02",
    "daily_amount": 100.00,
    "currency_id": 1,
    "status": "paid",
    "tenant": "Cliente Demo",
    "notes": "Pagado en efectivo",
    "days": 4,
    "total": 400.00
  }
}
```

### Reglas

- La tool lee el alquiler actual y completa con esos valores los campos omitidos; el rango resultante se vuelve a validar.
- `daily_amount` negativo devuelve `invalid_value`; `currency_id` menor o igual a `0` devuelve `invalid_request`.
- `status` solo acepta `pending` o `paid`; un valor distinto devuelve `invalid_value`.
- `tenant` y `notes` vacíos limpian el campo.
- `dry_run=true` (default) devuelve `status: "planned"` con el cuerpo que se enviaría.
- Si `rental_id` no pertenece al auto, devuelve `not_found` sin escribir.
- Es idempotente: repetir la misma edición deja el alquiler en el mismo estado.

## `auto_rentals_delete`

Elimina un alquiler diario. Tiene `dry_run=true` por defecto.

### Entrada

| Campo | Tipo | Obligatorio | Descripción |
|---|---|---|---|
| `auto_id` | integer | Sí | ID del auto |
| `rental_id` | integer | Sí | ID del alquiler |
| `dry_run` | boolean | No | `true` por defecto: previsualiza sin escribir |

### Ejemplo

```json
{
  "auto_id": 1,
  "rental_id": 3
}
```

### Salida con `dry_run`

```json
{
  "status": "planned",
  "dry_run": true,
  "rental": {
    "id": 3,
    "auto_id": 1,
    "start_date": "2026-01-30",
    "end_date": "2026-02-02",
    "daily_amount": 100.00,
    "currency_id": 1,
    "status": "paid",
    "tenant": "Cliente Demo",
    "notes": "Alquiler demo",
    "days": 4,
    "total": 400.00
  }
}
```

### Salida con escritura

```json
{
  "status": "deleted",
  "dry_run": false,
  "rental_id": 3
}
```

### Reglas

- `dry_run=true` (default) no llama al `DELETE`: devuelve el alquiler y `status: "planned"`.
- Con `dry_run=false` y la compuerta activa elimina el alquiler y devuelve `status: "deleted"`.
- Si `rental_id` no pertenece al auto, devuelve `not_found` sin escribir.
- **No es idempotente**: repetir el borrado devuelve `not_found`.

## `autos_finance_summary`

Resume por auto los ingresos de alquileres diarios, los gastos de servicios `scope=auto` y de mantenimientos, el neto y los pendientes del mes. Es la misma vista que muestra el panel de resumen de `/autos`. Solo lectura.

### Entrada

| Campo | Tipo | Obligatorio | Descripción |
|---|---|---|---|
| `year` | integer | No | Año, `2000..2100`; default el actual |
| `month` | integer | No | Mes, `1..12`; default el actual |

Si se omite uno de los dos, se usa el valor actual de ese componente.

### Ejemplo

```json
{
  "year": 2026,
  "month": 1
}
```

### Salida

```json
{
  "year": 2026,
  "month": 1,
  "autos": [
    {
      "auto_id": 1,
      "name": "Toyota Demo Hilux Demo (DEMO-001)",
      "income": [
        {
          "currency": "NIO",
          "amount": 200.00
        }
      ],
      "expenses": [],
      "net": [
        {
          "currency": "NIO",
          "amount": 200.00
        }
      ],
      "pending_income": [],
      "pending_expenses": []
    }
  ],
  "totals": {
    "income": [
      {
        "currency": "NIO",
        "amount": 200.00
      }
    ],
    "expenses": [],
    "net": [
      {
        "currency": "NIO",
        "amount": 200.00
      }
    ],
    "pending_income": [],
    "pending_expenses": []
  }
}
```

El ingreso de enero es 200 porque el alquiler de `2026-01-30` a `2026-02-02` se prorratea por día: 2 días en enero y 2 en febrero, sobre un total de 400.

### Reglas

- `income` suma los alquileres **pagados** prorrateados por los días que caen dentro del mes; `pending_income` hace lo mismo con los alquileres `pending`.
- `expenses` suma las facturas del mes de servicios `scope=auto` y los mantenimientos realizados en el mes; `pending_expenses` suma solo las facturas pendientes.
- `net = income - expenses` por moneda. `pending_income` no se suma a `net`; `pending_expenses` ya está incluido en `expenses`.
- Los importes se agrupan por **código de moneda** (`NIO`, etc.); si no hay movimientos, el array correspondiente queda vacío.
- `totals` repite los cinco importes agregados de todos los autos, por moneda.
- Incluye todos los autos, aunque no tengan alquileres ni gastos en el mes.
- `year` o `month` fuera de rango devuelve `invalid_period` sin llamar a la API.
- No escribe: no crea alquileres ni facturas.

## `autos_maintenance_register`

Registra un mantenimiento de un auto y, opcionalmente, sus líneas de mano de obra e insumos.

### Entrada

| Campo | Tipo | Obligatorio | Descripción |
|---|---|---|---|
| `auto_id` | integer | Sí | ID del auto |
| `performed_at` | string `YYYY-MM-DD` | Sí | Fecha del mantenimiento; no puede ser futura |
| `mileage` | integer | Sí | Kilometraje; debe ser mayor o igual a `0` |
| `institution_id` | integer | Sí | ID de un taller mecánico |
| `currency_id` | integer | Sí | ID de una moneda existente |
| `description` | string | No | Descripción del mantenimiento |
| `items` | array | No | Hasta 20 líneas de mano de obra o insumos |
| `items[].item_type` | string | Sí | `labor` (mano de obra) o `supplies` (insumos) |
| `items[].description` | string | Sí | Descripción de la línea |
| `items[].amount` | number | Sí | Monto de la línea; no puede ser negativo |
| `dry_run` | boolean | No | `true` por defecto: previsualiza sin escribir |

### Ejemplo

```json
{
  "auto_id": 1,
  "performed_at": "2026-11-20",
  "mileage": 45000,
  "institution_id": 7,
  "currency_id": 1,
  "description": "Cambio de aceite y filtros",
  "items": [
    {
      "item_type": "labor",
      "description": "Mano de obra demo",
      "amount": 500.00
    },
    {
      "item_type": "supplies",
      "description": "Insumos demo",
      "amount": 1200.00
    }
  ],
  "dry_run": true
}
```

### Salida con `dry_run`

```json
{
  "status": "planned",
  "dry_run": true,
  "planned": {
    "auto_id": 1,
    "maintenance": {
      "performed_at": "2026-11-20",
      "mileage": 45000,
      "institution_id": 7,
      "description": "Cambio de aceite y filtros",
      "currency_id": 1
    },
    "items": [
      {
        "item_type": "labor",
        "description": "Mano de obra demo",
        "amount": 500.00
      },
      {
        "item_type": "supplies",
        "description": "Insumos demo",
        "amount": 1200.00
      }
    ]
  }
}
```

### Salida con escritura

```json
{
  "status": "created",
  "dry_run": false,
  "maintenance": {
    "id": 7,
    "auto_id": 1,
    "performed_at": "2026-11-20",
    "mileage": 45000,
    "institution_id": 7,
    "institution_name": "Taller Demo",
    "description": "Cambio de aceite y filtros",
    "currency_id": 1,
    "currency_code": "NIO",
    "labor_cost": 500.00,
    "supplies_cost": 1200.00,
    "total_cost": 1700.00,
    "items": [
      {
        "id": 101,
        "maintenance_id": 7,
        "item_type": "labor",
        "description": "Mano de obra demo",
        "amount": 500.00
      },
      {
        "id": 102,
        "maintenance_id": 7,
        "item_type": "supplies",
        "description": "Insumos demo",
        "amount": 1200.00
      }
    ]
  },
  "items": [
    {
      "id": 101,
      "maintenance_id": 7,
      "item_type": "labor",
      "description": "Mano de obra demo",
      "amount": 500.00
    },
    {
      "id": 102,
      "maintenance_id": 7,
      "item_type": "supplies",
      "description": "Insumos demo",
      "amount": 1200.00
    }
  ]
}
```

Si una línea falla, el mantenimiento y las líneas anteriores quedan creados. La tool corta en la primera línea fallida y responde con un resumen como este:

```json
{
  "status": "created_partial",
  "dry_run": false,
  "partial": true,
  "maintenance": {
    "id": 7,
    "total_cost": 500.00
  },
  "items": [
    {
      "id": 101,
      "maintenance_id": 7,
      "item_type": "labor",
      "description": "Mano de obra demo",
      "amount": 500.00
    }
  ],
  "warnings": [
    "la línea 2 no se pudo crear: error demo de la API"
  ]
}
```

El `maintenance` de la respuesta real es el detalle recalculado por la API, con `labor_cost`, `supplies_cost`, `total_cost` y sus `items`. El `items` de nivel superior son las líneas creadas en esta llamada; `maintenance.items` es el detalle persistido.

### Reglas

- `dry_run=true` (default) verifica que el auto exista y devuelve `planned`; no crea nada.
- La fecha se valida contra `P40LA_TIMEZONE`: no puede ser futura.
- El preflight de `dry_run` **no** valida la categoría del taller ni la moneda; esas reglas las aplica el backend al escribir.
- Si `items` está presente, se crea primero el mantenimiento y después cada línea, en orden y en peticiones secuenciales (máximo 20).
- Cada línea debe tener `item_type` `labor` o `supplies`, descripción no vacía y `amount >= 0`.
- **No es idempotente**: repetir la llamada crea otro mantenimiento. Si hubo `created_partial`, revisá el detalle antes de reintentar.

## `autos_inspection_register`

Registra una inspección mecánica de un auto y devuelve el cronograma actualizado.

### Entrada

| Campo | Tipo | Obligatorio | Descripción |
|---|---|---|---|
| `auto_id` | integer | Sí | ID del auto |
| `performed_at` | string `YYYY-MM-DD` | Sí | Fecha de la inspección; no puede ser futura |
| `inspection_year` | integer | Sí | Año del ciclo que cumple la inspección |
| `institution_id` | integer | Sí | ID de un centro de inspección mecánica |
| `result` | string | Sí | `approved` o `rejected` |
| `notes` | string | No | Notas de la inspección |
| `amount` | number | No | Costo de la inspección; default `0`. Se prorratea como gasto del auto en el mes de `performed_at` |
| `currency_id` | integer | Sí si `amount > 0` | ID de la moneda del costo |
| `dry_run` | boolean | No | `true` por defecto: previsualiza sin escribir |

### Ejemplo

```json
{
  "auto_id": 1,
  "performed_at": "2026-11-20",
  "inspection_year": 2026,
  "institution_id": 9,
  "result": "approved",
  "notes": "Inspección demo aprobada",
  "amount": 450,
  "currency_id": 1,
  "dry_run": true
}
```

### Salida con `dry_run`

```json
{
  "status": "planned",
  "dry_run": true,
  "planned": {
    "performed_at": "2026-11-20",
    "inspection_year": 2026,
    "institution_id": 9,
    "result": "approved",
    "notes": "Inspección demo aprobada",
    "amount": 450,
    "currency_id": 1
  }
}
```

### Salida con escritura

```json
{
  "status": "created",
  "dry_run": false,
  "inspection": {
    "id": 11,
    "auto_id": 1,
    "performed_at": "2026-11-20",
    "inspection_year": 2026,
    "institution_id": 9,
    "institution_name": "Centro Demo",
    "result": "approved",
    "notes": "Inspección demo aprobada",
    "amount": 450,
    "currency_id": 1,
    "currency_code": "NIO"
  },
  "schedule": {
    "first_due_year": 2026,
    "next_due_year": 2027,
    "next_due_date": "2027-01-01",
    "status": "due_soon",
    "days_until_due": 38,
    "approved_years": [
      2026
    ],
    "rejected_years": [],
    "ignored_years": []
  }
}
```

El ejemplo usa un auto año 2024 y la fecha de referencia 2026-11-24. El cronograma real depende de las inspecciones aprobadas e ignoradas y de la fecha actual. `status` puede ser `ok`, `due_soon` (vence en 60 días o menos) u `overdue`; `next_due_date` es el 1 de enero del primer año sin inspección aprobada ni ignorada.

### Reglas

- `dry_run=true` (default) verifica que el auto exista y devuelve `planned`; no crea nada.
- Un vehículo cuyo `vehicle_type` no admite inspección (`bicycle`, `e_scooter`, `other`) devuelve `capability_not_applicable`; solo `car` y `motorcycle` inspeccionan.
- La fecha no puede ser futura según `P40LA_TIMEZONE`.
- El backend exige que `inspection_year` esté entre `auto.year + 2` y `performed_at.year + 1`; un año fuera de ese rango devuelve `invalid_request`.
- El centro debe pertenecer a la categoría de inspección mecánica; si no, devuelve `institution_category`.
- `amount` no puede ser negativo. Si es mayor que cero, `currency_id` es obligatorio y debe existir; si es cero, la moneda se descarta.
- El costo se contabiliza como gasto del auto en el resumen mensual (`autos_finance_summary`) del mes de `performed_at`.
- Después de crear, la tool vuelve a leer las inspecciones para devolver `schedule`. Si esa lectura falla, la inspección queda creada y la respuesta incluye `warnings` sin `schedule`.
- Solo acepta `approved` o `rejected`: para marcar un año como atendido sin una inspección formal usá `auto_inspections_ignore`. Las inspecciones rechazadas no completan el ciclo y se pueden ignorar después.
- **No es idempotente**: repetir la llamada crea otra inspección para el mismo auto y año.

## `auto_inspections_ignore`

Marca un año de inspección como **atendido/ignorado**, sin registrar una inspección formal. El año deja de figurar como pendiente, el cronograma se recalcula y la fila queda visible en `auto_inspections_list` con `result: "ignored"`. Es una tool de escritura: `dry_run` viene activado por defecto y requiere `P40LA_MCP_ALLOW_WRITES=true` para escribir.

### Entrada

| Campo | Tipo | Obligatorio | Descripción |
|---|---|---|---|
| `auto_id` | integer | Sí | ID del auto; debe ser mayor que `0` |
| `inspection_year` | integer | Sí | Año del ciclo a ignorar |
| `reason` | string | No | Motivo por el que se ignora el año; se guarda trimmeado en `notes` |
| `dry_run` | boolean | No | `true` por defecto: previsualiza sin escribir |

### Ejemplo

```json
{
  "auto_id": 1,
  "inspection_year": 2026,
  "reason": "demo: el auto no circuló ese año",
  "dry_run": true
}
```

### Salida con `dry_run`

```json
{
  "status": "planned",
  "dry_run": true,
  "planned": {
    "inspection_year": 2026,
    "reason": "demo: el auto no circuló ese año"
  }
}
```

### Salida con escritura

```json
{
  "status": "created",
  "dry_run": false,
  "inspection": {
    "id": 12,
    "auto_id": 1,
    "performed_at": "",
    "inspection_year": 2026,
    "institution_id": 0,
    "institution_name": "",
    "result": "ignored",
    "notes": "demo: el auto no circuló ese año",
    "amount": 0
  },
  "schedule": {
    "first_due_year": 2026,
    "next_due_year": 2027,
    "next_due_date": "2027-01-01",
    "status": "due_soon",
    "days_until_due": 38,
    "approved_years": [],
    "rejected_years": [],
    "ignored_years": [
      2026
    ]
  }
}
```

El ejemplo usa el auto `DEMO-001` (año 2024) y la fecha de referencia 2026-11-24. La fila ignorada no tiene `currency_id` ni `currency_code`; `performed_at` viene vacío, `institution_id` es `0`, `institution_name` es `""` y `amount` es `0`.

### Reglas

- `dry_run=true` (default) verifica que el auto exista y devuelve `planned`; no escribe.
- Un vehículo cuyo `vehicle_type` no admite inspección (`bicycle`, `e_scooter`, `other`) devuelve `capability_not_applicable`; el año no se marca.
- El preflight de `dry_run` **no** valida el rango del año ni los conflictos: esas reglas las aplica el backend al escribir.
- `inspection_year` debe ser mayor o igual que `auto.year + 2` y menor o igual que el año actual del servidor. Un año fuera de ese rango devuelve `invalid_request`.
- Si el año ya tiene una inspección `approved` o un registro `ignored`, devuelve `inspection_year_conflict` y no crea otra fila. Un año con una inspección `rejected` sí se puede ignorar.
- Si el auto no existe, devuelve `not_found`.
- El registro ignorado no tiene fecha, centro, costo, moneda ni adjuntos. El motivo se guarda en `notes`; el detalle es de **solo lectura**.
- Para revertir la omisión, borrá el registro con `auto_inspections_delete`; el año vuelve a quedar pendiente.
- Después de crear, la tool vuelve a leer las inspecciones para devolver `schedule`. Si esa lectura falla, el año queda ignorado y la respuesta incluye `warnings` sin `schedule`.
- **No es idempotente**: repetir la llamada con el mismo año devuelve `inspection_year_conflict`; no duplica el registro.

### Errores

| Código | Cuándo |
|---|---|
| `invalid_request` | `auto_id` o `inspection_year` menores o iguales a `0`, o año fuera del rango `auto.year + 2 .. año actual` |
| `inspection_year_conflict` | El año ya tiene una inspección aprobada o un registro ignorado |
| `not_found` | El `auto_id` no existe |
| `writes_disabled` | `dry_run=false` sin la compuerta de escritura |
| `auth_failed` | API key inválida, revocada o rotada |
| `upstream_error` | La API no responde o hay un error de red |

### Notas

- El registro ignorado no suma gasto en `autos_finance_summary` ni tiene adjuntos que borrar.
- En `auto_inspections_list` aparece como una fila más: `count` la incluye y `schedule.ignored_years` lista el año.
- Los años ignorados completan el ciclo igual que los aprobados en `autos_inspection_alerts`.
- No se puede editar con `auto_inspections_update`: esa tool devuelve `invalid_request` con un hint para borrar y recrear.

## `auto_inspections_list`

Lista las inspecciones mecánicas de un auto y devuelve su cronograma. Solo lectura.

### Entrada

| Campo | Tipo | Obligatorio | Descripción |
|---|---|---|---|
| `auto_id` | integer | Sí | ID del auto |

### Ejemplo

```json
{
  "auto_id": 1
}
```

### Salida

```json
{
  "auto_id": 1,
  "count": 1,
  "items": [
    {
      "id": 11,
      "auto_id": 1,
      "performed_at": "2026-11-20",
      "inspection_year": 2026,
      "institution_id": 9,
      "institution_name": "Centro Demo",
      "result": "approved",
      "notes": "Inspección demo aprobada",
      "amount": 450,
      "currency_id": 1,
      "currency_code": "NIO"
    }
  ],
  "schedule": {
    "first_due_year": 2026,
    "next_due_year": 2027,
    "next_due_date": "2027-01-01",
    "status": "due_soon",
    "days_until_due": 38,
    "approved_years": [
      2026
    ],
    "rejected_years": [],
    "ignored_years": []
  }
}
```

### Salida con un año ignorado

Si el auto no tiene una inspección aprobada para un año y ese año se marcó como ignorado, `items` incluye una fila sin fecha, centro, costo ni moneda, y `count` la cuenta. Con el auto `DEMO-001` (año 2024) y la fecha de referencia 2026-11-24:

```json
{
  "auto_id": 1,
  "count": 1,
  "items": [
    {
      "id": 12,
      "auto_id": 1,
      "performed_at": "",
      "inspection_year": 2026,
      "institution_id": 0,
      "institution_name": "",
      "result": "ignored",
      "notes": "demo: el auto no circuló ese año",
      "amount": 0
    }
  ],
  "schedule": {
    "first_due_year": 2026,
    "next_due_year": 2027,
    "next_due_date": "2027-01-01",
    "status": "due_soon",
    "days_until_due": 38,
    "approved_years": [],
    "rejected_years": [],
    "ignored_years": [
      2026
    ]
  }
}
```

### Reglas

- Ordena por año de inspección, fecha e ID, de más reciente a más antiguo.
- Los registros ignorados aparecen en `items` con `result: "ignored"`, `performed_at: ""`, `institution_id: 0`, `institution_name: ""` y `amount: 0`; no incluyen `currency_id` ni `currency_code`.
- `count` es la cantidad de filas devueltas e **incluye** los años ignorados.
- `schedule.ignored_years` lista los años ignorados; junto con `approved_years` determina el próximo año pendiente.
- Los adjuntos no se incluyen en el listado; se consultan desde la API de la inspección. Un registro ignorado no tiene adjuntos.
- No modifica datos.

## `auto_inspections_update`

Edita una inspección existente con merge parcial: solo cambia los campos enviados.

### Entrada

| Campo | Tipo | Obligatorio | Descripción |
|---|---|---|---|
| `auto_id` | integer | Sí | ID del auto |
| `inspection_id` | integer | Sí | ID de la inspección |
| `performed_at` | string `YYYY-MM-DD` | No | Nueva fecha; no puede ser futura |
| `inspection_year` | integer | No | Año del ciclo |
| `institution_id` | integer | No | ID de un centro de inspección mecánica |
| `result` | string | No | `approved` o `rejected` |
| `notes` | string | No | Notas de la inspección |
| `amount` | number | No | Costo de la inspección |
| `currency_id` | integer | Sí si el costo resultante es mayor que cero | Moneda del costo |
| `dry_run` | boolean | No | `true` por defecto: previsualiza sin escribir |

### Ejemplo

```json
{
  "auto_id": 1,
  "inspection_id": 11,
  "amount": 500,
  "currency_id": 1,
  "dry_run": false
}
```

### Salida con escritura

```json
{
  "status": "updated",
  "dry_run": false,
  "inspection": {
    "id": 11,
    "auto_id": 1,
    "performed_at": "2026-11-20",
    "inspection_year": 2026,
    "institution_id": 9,
    "institution_name": "Centro Demo",
    "result": "approved",
    "notes": "Inspección demo aprobada",
    "amount": 500,
    "currency_id": 1,
    "currency_code": "NIO"
  }
}
```

### Reglas

- La tool lee la inspección actual y aplica el merge; si no existe para ese auto, devuelve `not_found`.
- Si el registro es `ignored`, devuelve `invalid_request` con un hint para borrarlo y recrearlo, incluso con `dry_run=true`; los años ignorados no se editan. La API responde `inspection_ignored_read_only` (409), que la tool traduce a ese error.
- Si el costo resultante es mayor que cero, `currency_id` es obligatorio; si es cero, la moneda se descarta.
- El backend repite las validaciones de fecha, año y categoría del centro.
- Es idempotente: repetir la misma edición deja el mismo estado.

## `auto_inspections_delete`

Elimina una inspección y sus adjuntos. También elimina un registro ignorado; en ese caso el año vuelve a quedar pendiente.

### Entrada

| Campo | Tipo | Obligatorio | Descripción |
|---|---|---|---|
| `auto_id` | integer | Sí | ID del auto |
| `inspection_id` | integer | Sí | ID de la inspección |
| `dry_run` | boolean | No | `true` por defecto: previsualiza sin escribir |

### Ejemplo

```json
{
  "auto_id": 1,
  "inspection_id": 11,
  "dry_run": false
}
```

### Salida con escritura

```json
{
  "status": "deleted",
  "dry_run": false,
  "inspection_id": 11
}
```

### Reglas

- Verifica que la inspección exista para el auto antes de borrar; si no, devuelve `not_found`.
- El borrado elimina también los adjuntos de la inspección normal.
- Si el registro es `ignored`, lo borra y el año vuelve a figurar como pendiente en el cronograma; no tiene adjuntos.
- Repetir la llamada devuelve `not_found`.

## `autos_insurance_register`

Asocia un servicio de seguro a un auto.

### Entrada

| Campo | Tipo | Obligatorio | Descripción |
|---|---|---|---|
| `auto_id` | integer | Sí | ID del auto |
| `service_id` | integer | Sí | ID del servicio de seguro a asociar |
| `coverage_type` | string | Sí | `daños_a_terceros` o `full_cover` |
| `policy_number` | string | Sí | Número de póliza |
| `insurer_number` | string | Sí | Número de aseguradora |
| `certificate` | string | No | Número de certificado |
| `dry_run` | boolean | No | `true` por defecto: previsualiza sin escribir |

### Ejemplo

```json
{
  "auto_id": 1,
  "service_id": 12,
  "coverage_type": "full_cover",
  "policy_number": "POL-DEMO-001",
  "insurer_number": "ASE-DEMO-001",
  "certificate": "CERT-DEMO-001",
  "dry_run": true
}
```

### Salida con `dry_run`

```json
{
  "status": "planned",
  "dry_run": true,
  "planned": {
    "auto_id": 1,
    "insurance": {
      "service_id": 12,
      "coverage_type": "full_cover",
      "policy_number": "POL-DEMO-001",
      "certificate": "CERT-DEMO-001",
      "insurer_number": "ASE-DEMO-001"
    },
    "service": "Seguro Demo",
    "coverage": "full_cover"
  }
}
```

### Salida con escritura

```json
{
  "status": "created",
  "dry_run": false,
  "insurance": {
    "id": 21,
    "auto_id": 1,
    "service_id": 12,
    "coverage_type": "full_cover",
    "policy_number": "POL-DEMO-001",
    "certificate": "CERT-DEMO-001",
    "insurer_number": "ASE-DEMO-001"
  }
}
```

### Reglas

- Antes de escribir, la tool consulta `GET /api/autos/{id}/available-services`. Ese endpoint solo devuelve servicios `scope=auto` de instituciones visibles para autos (`scope=auto` o `both`), de categoría `insurance`, cuyo destino (`auto_id`) es ese mismo vehículo y que todavía no están asociados. Si el `service_id` no está en esa lista, devuelve `prerequisite_missing`.
- Un vehículo sin capacidad de seguro (`bicycle`, `e_scooter`, `other`) no ofrece servicios: `GET /api/autos/{id}/available-services` devuelve una lista vacía y la tool responde `prerequisite_missing`. La API rechaza además el alta directa de un servicio `scope=auto` sobre ese vehículo con `capability_not_applicable`.
- Si el auto ya tiene asociado ese `service_id`, devuelve `already_exists` y el `hint` incluye el ID y la póliza del seguro existente. No se crea un duplicado.
- Si el servicio se creó con `policy` desde `services_create`, la póliza ya está asociada al vehículo y esta tool devuelve `already_exists`; no hace falta registrarla de nuevo.
- `coverage_type` se normaliza a minúsculas; solo se aceptan `daños_a_terceros` y `full_cover`.
- `policy_number` e `insurer_number` son obligatorios; `certificate` es opcional.
- El `dry_run` también ejecuta las verificaciones de disponibilidad y duplicado, por lo que puede devolver `prerequisite_missing` o `already_exists` sin escribir.
- Repetir el alta con el mismo `service_id` no duplica el seguro: devuelve `already_exists`.

### Servicios disponibles y estado vacío

`GET /api/autos/{id}/available-services` aplica el mismo filtro que la tool: no ofrece servicios de casa, de una institución no visible para autos ni de otro vehículo. Si el vehículo no admite seguro (`bicycle`, `e_scooter`, `other`), la lista siempre queda vacía. Si la lista queda vacía, la UI de pólizas muestra un estado vacío con el enlace **Crear servicio de auto** a `/services/new?scope=auto&auto=<id>`, que preselecciona el tipo `Auto` y el vehículo. Para crearlo desde MCP, usá `services_create` con `scope=auto` y `auto`/`auto_id`; si la institución es aseguradora, agregá `policy`. El schema de `autos_insurance_register` no cambia: el filtro es del endpoint y de la UI.


## `auto_maintenances_list`

Lista las reparaciones (`auto_maintenances`) de un auto con fecha, kilometraje, taller, moneda, mano de obra, insumos, total y el reclamo vinculado (`claim_id`, `claim_number`, `claim_status`). Solo lectura.

### Entrada

| Campo | Tipo | Obligatorio | Descripción |
|---|---|---|---|
| `auto_id` | integer | Sí | ID del auto |

### Salida

```json
{
  "auto_id": 1,
  "count": 1,
  "items": [
    {
      "id": 7,
      "performed_at": "2026-12-01",
      "mileage": 45000,
      "institution_name": "Taller Demo",
      "labor_cost": 600,
      "supplies_cost": 300,
      "total_cost": 900,
      "claim_id": 3,
      "claim_number": "SIN-DEMO-001",
      "claim_status": "approved"
    }
  ],
  "latest_mileage": 45000,
  "totals_by_currency": [{"currency_id": 1, "currency_code": "NIO", "total": 900}]
}
```

## `auto_maintenances_get`

Devuelve una reparación con sus líneas de mano de obra e insumos, los costos calculados y el reclamo vinculado. Requiere `auto_id` y `maintenance_id`. Solo lectura.

## `auto_maintenances_update`

Edita una reparación con merge parcial: `performed_at`, `mileage`, `institution_id`, `description`, `currency_id` y `claim_id`. Enviar `claim_id: 0` o `null` la desasocia. El backend exige que el reclamo exista, pertenezca al auto y esté aprobado; si no, responde `claim_not_approved` o `not_found`. Declara `dry_run` (`true` por defecto) y `idempotentHint=true`.

## `auto_maintenances_delete`

Elimina una reparación y sus líneas. Requiere `auto_id` y `maintenance_id`; con `dry_run=false` exige `P40LA_MCP_ALLOW_WRITES=true`. Repetir devuelve `not_found`.

## `auto_claims_list`

Lista los reclamos de seguro de un auto ordenados por fecha del hecho descendente, con estado, cobertura, póliza y aseguradora, número de siniestro, fechas, montos, moneda y `repair_count`. Solo lectura.

## `auto_claims_get`

Devuelve un reclamo con sus reparaciones asociadas y `totals_by_currency` (mano de obra, insumos y total por moneda, sin sumar monedas distintas). Requiere `auto_id` y `claim_id`. Solo lectura.

## `auto_claims_create`

Presenta un reclamo contra una póliza asociada al auto. Requiere `auto_id`, `service_id`, `occurred_on`, `submitted_on` y `description`. La cobertura (`coverage_type`) la copia el backend desde la póliza y no se envía; `claim_number`, `claimed_amount`, `currency_id` y `notes` son opcionales. El estado inicial es `in_progress` (En progreso) y no se puede elegir en el alta. En un vehículo sin capacidad de seguro (`bicycle`, `e_scooter`, `other`) la API responde `capability_not_applicable`. Declara `dry_run` (`true` por defecto).

## `auto_claims_update`

Edita un reclamo con merge parcial: número, fechas, descripción, estado (`in_progress`, `cancelled` o `approved`), montos, moneda, fecha de resolución y notas. Al aprobar o cancelar exige `resolved_on` (enviada o ya presente en el reclamo); al volver a `in_progress` limpia `resolved_on` y `approved_amount`. `approved_amount` solo se acepta con `approved`; en otro estado se fuerza a `0`. Si el reclamo aprobado tiene reparaciones, no se puede volver a `in_progress` ni cancelar (`claim_has_repairs`). Declara `dry_run` e `idempotentHint=true`.

## `auto_claims_delete`

Elimina un reclamo sin reparaciones asociadas. Con reparaciones responde `409 claim_has_repairs`. Requiere `auto_id` y `claim_id`; con `dry_run=false` exige `P40LA_MCP_ALLOW_WRITES=true`.

## Historial cronológico y evidencia del reclamo (SPEC-189)

Cada reclamo de seguro puede registrar **hechos cronológicos** con fecha, título, descripción opcional y evidencia. El formato es abierto: no hay tipo ni categoría de evento, el título describe el hecho. La evidencia admite imágenes (JPEG, PNG, WebP, HEIC/HEIF), documentos PDF y video (MP4, QuickTime, WebM). Los metadatos viven en las tablas `auto_claim_events` y `auto_claim_event_attachments` (migración `0077_auto_claim_events`); los binarios se guardan en `DATA_DIR/autos/{autoID}/claims/{claimID}/events/{eventID}/` y **nunca** en SQLite. Borrar un reclamo elimina en cascada sus eventos y adjuntos y limpia el directorio; borrar el auto limpia todo el árbol.

El MCP consulta metadatos y sube archivos pequeños. La descarga se hace por HTTP con `GET /api/autos/{id}/claims/{claim_id}/events/{event_id}/attachments/{attachment_id}`: soporta `Range` y `?download=1`, y responde con `nosniff`. Los endpoints de escritura son `POST /api/autos/{id}/claims/{claim_id}/events`, `PUT`/`DELETE /api/autos/{id}/claims/{claim_id}/events/{event_id}`, `POST /api/autos/{id}/claims/{claim_id}/events/{event_id}/attachments` (multipart) y `DELETE /api/autos/{id}/claims/{claim_id}/events/{event_id}/attachments/{attachment_id}`.

## `auto_claim_events_list`

Lista el historial cronológico de un reclamo, del hecho más reciente al más antiguo, con la evidencia de cada evento. Solo lectura.

### Entrada

| Campo | Tipo | Obligatorio | Descripción |
|---|---|---|---|
| `auto_id` | integer | Sí | ID del auto; debe ser mayor que `0` |
| `claim_id` | integer | Sí | ID del reclamo; debe ser mayor que `0` |

### Ejemplo

```json
{
  "auto_id": 1,
  "claim_id": 3
}
```

### Salida

```json
{
  "auto_id": 1,
  "claim_id": 3,
  "count": 2,
  "items": [
    {
      "id": 21,
      "claim_id": 3,
      "event_on": "2026-12-03",
      "title": "Ingreso al taller demo",
      "description": "El auto ingresó al Taller Demo A para reparación.",
      "created_at": "2026-12-03T09:00:00Z",
      "updated_at": "2026-12-03T09:00:00Z",
      "attachments": []
    },
    {
      "id": 18,
      "claim_id": 3,
      "event_on": "2026-12-01",
      "title": "Choque en estacionamiento demo",
      "description": "Daño en la puerta delantera derecha.",
      "created_at": "2026-12-01T18:30:00Z",
      "updated_at": "2026-12-01T18:30:00Z",
      "attachments": [
        {
          "id": 41,
          "event_id": 18,
          "media_type": "image",
          "file_name": "foto-demo-01.jpg",
          "mime_type": "image/jpeg",
          "size_bytes": 204800,
          "sha256": "0000000000000000000000000000000000000000000000000000000000000000",
          "created_at": "2026-12-01T18:31:00Z"
        }
      ]
    }
  ]
}
```

### Reglas

- Ordena por `event_on` descendente y desempata por `id` descendente.
- `count` es la cantidad de eventos devueltos, no el total del sistema.
- `attachments[]` trae **solo metadatos**: `media_type` (`image`, `document` o `video`), `file_name`, `mime_type`, `size_bytes`, `sha256` y `created_at`. No incluye el binario ni una URL de descarga.
- Un `auto_id` o `claim_id` inexistente devuelve `not_found`. Un reclamo sin eventos devuelve `count: 0` e `items: []`.
- No modifica datos ni depende de la compuerta de escritura.

## `auto_claim_events_get`

Devuelve un evento del historial con su evidencia. Requiere `auto_id`, `claim_id` y `event_id`; los tres deben ser mayores que `0`. Solo lectura.

### Entrada

| Campo | Tipo | Obligatorio | Descripción |
|---|---|---|---|
| `auto_id` | integer | Sí | ID del auto; debe ser mayor que `0` |
| `claim_id` | integer | Sí | ID del reclamo; debe ser mayor que `0` |
| `event_id` | integer | Sí | ID del evento; debe ser mayor que `0` |

### Salida

```json
{
  "auto_id": 1,
  "claim_id": 3,
  "event": {
    "id": 18,
    "claim_id": 3,
    "event_on": "2026-12-01",
    "title": "Choque en estacionamiento demo",
    "description": "Daño en la puerta delantera derecha.",
    "created_at": "2026-12-01T18:30:00Z",
    "updated_at": "2026-12-01T18:30:00Z",
    "attachments": [
      {
        "id": 41,
        "event_id": 18,
        "media_type": "image",
        "file_name": "foto-demo-01.jpg",
        "mime_type": "image/jpeg",
        "size_bytes": 204800,
        "sha256": "0000000000000000000000000000000000000000000000000000000000000000",
        "created_at": "2026-12-01T18:31:00Z"
      }
    ]
  }
}
```

Un `event_id` que no pertenece al reclamo devuelve `not_found`.

## `auto_claim_events_create`

Registra un hecho en el historial del reclamo. No es idempotente: repetir la llamada crea otro evento.

### Entrada

| Campo | Tipo | Obligatorio | Descripción |
|---|---|---|---|
| `auto_id` | integer | Sí | ID del auto; debe ser mayor que `0` |
| `claim_id` | integer | Sí | ID del reclamo; debe ser mayor que `0` |
| `event_on` | string `YYYY-MM-DD` | Sí | Fecha del hecho; no puede ser futura ni anterior al hecho del reclamo |
| `title` | string | Sí | Título del hecho, máximo 120 caracteres |
| `description` | string | No | Descripción, máximo 2000 caracteres |
| `dry_run` | boolean | No | `true` por defecto: previsualiza sin escribir |

### Ejemplo

```json
{
  "auto_id": 1,
  "claim_id": 3,
  "event_on": "2026-12-05",
  "title": "Entrega de documentación al seguro",
  "description": "Se entregó presupuesto-demo.pdf en la aseguradora demo.",
  "dry_run": true
}
```

### Salida con `dry_run`

```json
{
  "status": "planned",
  "dry_run": true,
  "auto_id": 1,
  "claim_id": 3,
  "event": {
    "event_on": "2026-12-05",
    "title": "Entrega de documentación al seguro",
    "description": "Se entregó presupuesto-demo.pdf en la aseguradora demo."
  }
}
```

### Salida con escritura

```json
{
  "status": "created",
  "dry_run": false,
  "event": {
    "id": 22,
    "claim_id": 3,
    "event_on": "2026-12-05",
    "title": "Entrega de documentación al seguro",
    "description": "Se entregó presupuesto-demo.pdf en la aseguradora demo.",
    "created_at": "2026-12-05T10:00:00Z",
    "updated_at": "2026-12-05T10:00:00Z",
    "attachments": []
  }
}
```

### Reglas

- `dry_run=true` (default) valida fecha y título, verifica que el reclamo exista y devuelve `planned`; no crea nada.
- La fecha se valida contra `P40LA_TIMEZONE` y no puede ser futura; tampoco puede ser anterior al hecho del reclamo (`occurred_on`), regla que aplica el backend al escribir.
- `title` y `description` se recortan; el título vacío devuelve `invalid_request` y el título o la descripción que superan el máximo también.
- **No es idempotente**: repetir el alta crea otro evento. Antes de reintentar, verificá con `auto_claim_events_list`.

## `auto_claim_events_update`

Edita un evento con **merge parcial**: lo omitido conserva su valor actual.

### Entrada

| Campo | Tipo | Obligatorio | Descripción |
|---|---|---|---|
| `auto_id` | integer | Sí | ID del auto |
| `claim_id` | integer | Sí | ID del reclamo |
| `event_id` | integer | Sí | ID del evento |
| `event_on` | string `YYYY-MM-DD` | No | Nueva fecha; no futura ni anterior al hecho del reclamo |
| `title` | string | No | Nuevo título; no puede quedar vacío |
| `description` | string | No | Nueva descripción; vacía la limpia |
| `dry_run` | boolean | No | `true` por defecto: previsualiza sin escribir |

### Ejemplo

```json
{
  "auto_id": 1,
  "claim_id": 3,
  "event_id": 18,
  "description": "Daño en la puerta delantera derecha y en el espejo demo.",
  "dry_run": false
}
```

### Salida con `dry_run`

```json
{
  "status": "planned",
  "dry_run": true,
  "auto_id": 1,
  "claim_id": 3,
  "event_id": 18,
  "event": {
    "event_on": "2026-12-01",
    "title": "Choque en estacionamiento demo",
    "description": "Daño en la puerta delantera derecha y en el espejo demo."
  }
}
```

### Salida con escritura

```json
{
  "status": "updated",
  "dry_run": false,
  "event": {
    "id": 18,
    "claim_id": 3,
    "event_on": "2026-12-01",
    "title": "Choque en estacionamiento demo",
    "description": "Daño en la puerta delantera derecha y en el espejo demo.",
    "created_at": "2026-12-01T18:30:00Z",
    "updated_at": "2026-12-06T08:15:00Z",
    "attachments": [
      {
        "id": 41,
        "event_id": 18,
        "media_type": "image",
        "file_name": "foto-demo-01.jpg",
        "mime_type": "image/jpeg",
        "size_bytes": 204800,
        "sha256": "0000000000000000000000000000000000000000000000000000000000000000",
        "created_at": "2026-12-01T18:31:00Z"
      }
    ]
  }
}
```

### Reglas

- La tool lee el evento actual y completa con esos valores los campos omitidos; el evento resultante se revalida completo.
- `description: ""` limpia la descripción; `title` vacío devuelve `invalid_request`.
- `dry_run=true` (default) devuelve `status: "planned"` con `auto_id`, `claim_id`, `event_id` y el `event` resultante del merge; la lectura previa ya devuelve `not_found` si el evento no pertenece al reclamo.
- Es idempotente: repetir la misma edición deja el evento en el mismo estado.

## `auto_claim_events_delete`

Elimina un evento del historial, su evidencia y sus archivos. Tiene `dry_run=true` por defecto.

### Entrada

| Campo | Tipo | Obligatorio | Descripción |
|---|---|---|---|
| `auto_id` | integer | Sí | ID del auto |
| `claim_id` | integer | Sí | ID del reclamo |
| `event_id` | integer | Sí | ID del evento |
| `dry_run` | boolean | No | `true` por defecto: previsualiza sin escribir |

### Ejemplo

```json
{
  "auto_id": 1,
  "claim_id": 3,
  "event_id": 21
}
```

### Salida con `dry_run`

```json
{
  "status": "planned",
  "dry_run": true,
  "auto_id": 1,
  "claim_id": 3,
  "event_id": 21
}
```

### Salida con escritura

```json
{
  "status": "deleted",
  "dry_run": false,
  "auto_id": 1,
  "claim_id": 3,
  "event_id": 21
}
```

### Reglas

- Verifica que el evento exista para el reclamo **también** con `dry_run=true`; si no, devuelve `not_found` sin escribir.
- El borrado elimina las filas de evidencia por cascada y el directorio `events/{event_id}` con sus archivos.
- Borrar el reclamo elimina en cascada todos sus eventos y adjuntos y limpia el directorio del reclamo; borrar el auto limpia todo el árbol de evidencia.
- Repetir la llamada devuelve `not_found`.

## `auto_claim_event_attachment_list`

Lista la evidencia de un evento: tipo, nombre, MIME, tamaño y `sha256`. Solo lectura.

### Entrada

| Campo | Tipo | Obligatorio | Descripción |
|---|---|---|---|
| `auto_id` | integer | Sí | ID del auto |
| `claim_id` | integer | Sí | ID del reclamo |
| `event_id` | integer | Sí | ID del evento |

### Salida

```json
{
  "auto_id": 1,
  "claim_id": 3,
  "event_id": 18,
  "count": 2,
  "items": [
    {
      "id": 41,
      "event_id": 18,
      "media_type": "image",
      "file_name": "foto-demo-01.jpg",
      "mime_type": "image/jpeg",
      "size_bytes": 204800,
      "sha256": "0000000000000000000000000000000000000000000000000000000000000000",
      "created_at": "2026-12-01T18:31:00Z"
    },
    {
      "id": 42,
      "event_id": 18,
      "media_type": "document",
      "file_name": "presupuesto-demo.pdf",
      "mime_type": "application/pdf",
      "size_bytes": 102400,
      "sha256": "1111111111111111111111111111111111111111111111111111111111111111",
      "created_at": "2026-12-01T18:32:00Z"
    }
  ]
}
```

### Reglas

- Devuelve solo metadatos, nunca el contenido ni una URL de descarga. La descarga se hace por HTTP con `Range` y `?download=1`.
- `count` es la cantidad de adjuntos del evento (máximo 20).
- Un evento o reclamo inexistente devuelve `not_found`.
- No modifica datos ni depende de la compuerta de escritura.

## `auto_claim_event_attachment_add`

Adjunta a un evento una foto, un PDF o un video pequeño. El contenido viaja en base64 con un máximo de **512 KiB decodificados**; el backend valida la firma real y deduplica por `sha256`.

### Entrada

| Campo | Tipo | Obligatorio | Descripción |
|---|---|---|---|
| `auto_id` | integer | Sí | ID del auto |
| `claim_id` | integer | Sí | ID del reclamo |
| `event_id` | integer | Sí | ID del evento |
| `file_name` | string | Sí | Nombre con extensión, por ejemplo `foto-demo-01.jpg` |
| `mime_type` | string | No | MIME declarado; si se envía, debe coincidir con la firma real |
| `data_base64` | string | Sí | Contenido real del archivo en base64; máximo 512 KiB decodificados |
| `dry_run` | boolean | No | `true` por defecto: previsualiza sin escribir |

### Ejemplo

```json
{
  "auto_id": 1,
  "claim_id": 3,
  "event_id": 18,
  "file_name": "presupuesto-demo.pdf",
  "data_base64": "JVBERi0xLjQKJcOkw7zDtsOfCjEgMCBvYmoKPDwvVHlwZSAvQ2F0YWxvZz4+CmVuZG9iagp0cmFpbGVyCjw8L1Jvb3QgMSAwIFI+PgolJUVPRgo=",
  "dry_run": true
}
```

### Salida con `dry_run`

```json
{
  "status": "planned",
  "dry_run": true,
  "auto_id": 1,
  "claim_id": 3,
  "event_id": 18,
  "file_name": "presupuesto-demo.pdf",
  "media_type": "document",
  "mime_type": "application/pdf",
  "size_bytes": 102400,
  "sha256": "1111111111111111111111111111111111111111111111111111111111111111",
  "attachment_count": 1
}
```

### Salida con escritura

```json
{
  "status": "added",
  "dry_run": false,
  "attachment": {
    "id": 42,
    "event_id": 18,
    "media_type": "document",
    "file_name": "presupuesto-demo.pdf",
    "mime_type": "application/pdf",
    "size_bytes": 102400,
    "sha256": "1111111111111111111111111111111111111111111111111111111111111111",
    "created_at": "2026-12-01T18:32:00Z"
  },
  "attachment_count": 2
}
```

### Salida cuando el `sha256` ya existe

```json
{
  "status": "duplicate",
  "dry_run": true,
  "attachment": {
    "id": 42,
    "event_id": 18,
    "media_type": "document",
    "file_name": "presupuesto-demo.pdf",
    "mime_type": "application/pdf",
    "size_bytes": 102400,
    "sha256": "1111111111111111111111111111111111111111111111111111111111111111",
    "created_at": "2026-12-01T18:32:00Z"
  },
  "attachment_count": 1
}
```

### Reglas

- `data_base64` se decodifica antes de llamar a la API; si no es base64 válido o supera 512 KiB decodificados, devuelve `invalid_request` con un hint para subir el archivo desde la UI.
- La firma real debe ser JPEG, PNG, WebP, HEIC/HEIF, PDF, MP4, QuickTime o WebM. Un contenido distinto devuelve `attachment_invalid`; si `mime_type` no coincide con la firma, también.
- Deduplica por `sha256` dentro del evento: un contenido idéntico devuelve `status: "duplicate"` con el adjunto existente, sin error ni escritura, aunque `dry_run` sea `true`.
- Máximo **20 adjuntos por evento** (`attachment_limit`). Para liberar cupo, borrá evidencia con `auto_claim_event_attachment_delete`.
- El límite de 512 KiB es de la vía inline del MCP; la API acepta hasta 25 MB por archivo. Los **videos y archivos grandes se suben desde la UI**.
- `dry_run=true` (default) valida firma, cupo y duplicado, y verifica que el evento exista, antes de devolver el plan.
- Es idempotente solo por contenido: repetir el mismo archivo devuelve `duplicate`; dos archivos distintos crean dos adjuntos.

## `auto_claim_event_attachment_delete`

Elimina una evidencia de un evento y su archivo. Tiene `dry_run=true` por defecto.

### Entrada

| Campo | Tipo | Obligatorio | Descripción |
|---|---|---|---|
| `auto_id` | integer | Sí | ID del auto |
| `claim_id` | integer | Sí | ID del reclamo |
| `event_id` | integer | Sí | ID del evento |
| `attachment_id` | integer | Sí | ID del adjunto |
| `dry_run` | boolean | No | `true` por defecto: previsualiza sin escribir |

### Ejemplo

```json
{
  "auto_id": 1,
  "claim_id": 3,
  "event_id": 18,
  "attachment_id": 42,
  "dry_run": false
}
```

### Salida con `dry_run`

```json
{
  "status": "planned",
  "dry_run": true,
  "auto_id": 1,
  "claim_id": 3,
  "event_id": 18,
  "attachment_id": 42
}
```

### Salida con escritura

```json
{
  "status": "deleted",
  "dry_run": false,
  "auto_id": 1,
  "claim_id": 3,
  "event_id": 18,
  "attachment_id": 42
}
```

### Reglas

- Verifica que el adjunto pertenezca al evento **también** con `dry_run=true`; si no, devuelve `attachment_not_found` sin escribir.
- Borra la fila y el archivo del volumen de datos.
- Repetir la llamada devuelve `attachment_not_found`.

## Compuerta de escritura

Las veintiocho tools de escritura comparten la misma compuerta. `dry_run` viene activado por defecto y no requiere permisos de escritura.

| Transporte | Lectura y `dry_run=true` | `dry_run=false` |
|---|---|---|
| stdio | Siempre disponible | Requiere `P40LA_MCP_ALLOW_WRITES=true` |
| HTTP | Siempre disponible | Requiere `P40LA_MCP_ALLOW_WRITES=true` **y** `P40LA_MCP_REMOTE_WRITES=true` |

Si falta la compuerta, la tool responde sin llamar a la API:

```json
{
  "error": "writes_disabled",
  "message": "Las escrituras están deshabilitadas en este servidor MCP.",
  "hint": "Definí P40LA_MCP_ALLOW_WRITES=true y P40LA_MCP_REMOTE_WRITES=true, o repetí con dry_run=true para previsualizar."
}
```

En stdio el `hint` solo menciona `P40LA_MCP_ALLOW_WRITES`. Ver [configuration.md](../configuration.md) y [security.md](../security.md).

## Errores

Los errores de negocio devuelven `isError=true` y un objeto `{error, message, hint}`. Códigos estables de este dominio:

| Código | Cuándo |
|---|---|
| `invalid_request` | Campos faltantes o fuera de rango: `year` fuera de 1900–2100, color fuera de la paleta, `mileage` negativo, más de 20 líneas, `item_type` inválido, cobertura inválida, póliza o aseguradora vacías, `auto_id`/`rental_id`/`currency_id`/`log_id`/`institution_id`/`event_id`/`attachment_id` menores o iguales a `0`, `inspection_year` fuera del rango permitido, o un auto/moneda/institución inexistente que rechaza la API. En cargas de combustible también cubre `filled_on` mal formada, `quantity`/`amount` no positivos, `unit` fuera de `liters`/`gallons`, `fuel_type` fuera de `gasoline`/`diesel`, auto eléctrico y `institution_id` que no es una gasolinera. En kilometraje cubre `mileage` no entero positivo, `recorded_at` vacía o con formato inválido, `note` de más de 1000 caracteres, `fuel_level` no finito, menor que `1` o no múltiplo de `0.5`, `fuel_bars` fuera de 2..20, y `fuel_bars` combinado con `clear_fuel_bars=true`. En eventos de reclamo cubre título vacío o de más de 120 caracteres, descripción de más de 2000, `data_base64` inválido o de más de 512 KiB decodificados |
| `invalid_date` | `performed_at` no tiene formato `YYYY-MM-DD` o es futura; en alquileres, `start_date`/`end_date` mal formadas o `end_date` anterior a `start_date`; en eventos de reclamo, `event_on` mal formada, futura o anterior al hecho del reclamo |
| `invalid_value` | `daily_amount` negativo o `status` de alquiler fuera de `pending`/`paid` |
| `invalid_period` | `year` fuera de `2000..2100` o `month` fuera de `1..12` en `autos_finance_summary` |
| `not_found` | El `auto_id` no existe o el registro referenciado no se encuentra; en alquileres, `rental_id` no pertenece al auto; en cargas de combustible o kilometraje, `log_id` no pertenece al auto; en eventos de reclamo, `event_id` no pertenece al reclamo; en `autos_delete`, el vehículo ya se borró |
| `prerequisite_missing` | El `service_id` no está disponible para asociar al auto: no es un servicio `scope=auto` del mismo vehículo con institución visible para autos, o ya no está en la lista de disponibles |
| `already_exists` | El auto ya tiene ese `service_id` como seguro |
| `inspection_year_conflict` | El año de inspección ya tiene una inspección aprobada o un registro ignorado |
| `inspection_ignored_read_only` | La API rechaza editar un registro ignorado; la tool `auto_inspections_update` lo traduce a `invalid_request` con hint |
| `attachment_invalid` | La evidencia no es JPEG, PNG, WebP, HEIC/HEIF, PDF, MP4, QuickTime ni WebM, o el `mime_type` declarado no coincide con la firma real |
| `attachment_limit` | El evento ya tiene el máximo de 20 adjuntos |
| `attachment_not_found` | El adjunto no existe o no pertenece al evento |
| `writes_disabled` | `dry_run=false` sin la compuerta de escritura |
| `auth_failed` | API key inválida, revocada o rotada |
| `upstream_error` | La API no responde o hay un error de red |
| `institution_category` | La institución no es un taller (mantenimiento) ni un centro de inspección mecánica (inspección) |
| `capability_not_applicable` | La función no aplica al `vehicle_type`: cargas, póliza, reclamo o inspección en `bicycle`, `e_scooter` u `other`; o `fuel_type` no vacío en un tipo sin combustible; o `fuel_bars`/`fuel_level` en un tipo sin `fuelLogs` o en un `fuel_type=electric`. También lo devuelve `services_create`/`services_update` al mover un servicio `scope=auto` a un vehículo sin seguro |
| `vehicle_type_invalid` | La API rechaza un `vehicle_type` fuera de `car`, `motorcycle`, `bicycle`, `e_scooter` y `other`. La tool lo detecta antes con `invalid_request` |
| `fuel_bars_invalid` | `fuel_bars` fuera de 2..20 o no entero |
| `fuel_bars_in_use` | `autos_update` intenta limpiar `fuel_bars` (409) cuando el vehículo tiene registros de kilometraje con `fuel_level` |
| `fuel_bars_below_recorded_level` | `autos_update` intenta bajar `fuel_bars` por debajo del máximo `fuel_level` ya registrado en el historial |
| `fuel_level_required` | `auto_mileage_logs_create` omite `fuel_level` en un vehículo con `fuel_bars` configurado |
| `fuel_bars_required` | Se envía `fuel_level` en un vehículo sin `fuel_bars` configurado |
| `fuel_level_out_of_range` | `fuel_level` está fuera de `1..fuel_bars` (el mínimo es `1`, nunca `0`) |
| `mileage_out_of_order` | El kilometraje nuevo o editado rompe la secuencia no decreciente por `(recorded_at, id)` |
| `auto_has_dependencies` | `autos_delete` no borra el vehículo porque tiene pólizas, alquileres o es destino de un servicio `scope=auto` (409) |

## Validaciones de dominio

Las tools son adaptadores delgados: validan forma y hacen el preflight de `dry_run`, pero **la fuente de verdad es el backend**. Un cambio en estas reglas se refleja en el MCP sin modificar las tools.

- **Auto**: marca, modelo y color obligatorios; color de la paleta canónica; año entre 1900 y 2100; `fuel_type` opcional (`gasoline`, `diesel`, `electric` o vacío) y `vehicle_type` (`car` por defecto, `motorcycle`, `bicycle`, `e_scooter` u `other`). La matriz de capacidades limita cargas, seguro y inspección a `car` y `motorcycle`; las altas o movimientos no aplicables devuelven `capability_not_applicable`, mientras que las ediciones y bajas del historial siguen permitidas. `POST` sin `vehicle_type` usa `car`, `PUT` sin `vehicle_type` conserva el actual y `PUT` sin `icon` conserva el ícono actual. Un valor fuera del enum devuelve `vehicle_type_invalid`.
- **`fuel_bars` del vehículo**: entero 2..20 o `NULL`; solo aplica a `car` y `motorcycle` con `fuel_type` distinto de `electric` (`capability_not_applicable` en el resto). `POST` sin el campo lo deja `NULL`. En el MCP, `autos_update` conserva el valor si se omite y lo limpia con `clear_fuel_bars=true`; combinar `fuel_bars` y `clear_fuel_bars=true` devuelve `invalid_request`. Bajar `fuel_bars` por debajo del máximo `fuel_level` registrado devuelve `fuel_bars_below_recorded_level`; limpiarlo con registros con `fuel_level` devuelve `fuel_bars_in_use` (409). Subirlo se permite y los porcentajes históricos se recalculan con el `fuel_bars` vigente.
- **Borrado de auto**: arrastra mantenimientos, inspecciones, cargas, registros de kilometraje (con sus fotos en disco) y reclamos; se rechaza con `auto_has_dependencies` si tiene pólizas (`auto_services`), alquileres (`auto_rentals`) o es destino de un servicio `scope=auto`, y repetir el `DELETE` devuelve `not_found`.
- **Kilometraje y nivel de combustible**: `mileage` entero mayor que `0`; `recorded_at` en formato canónico `YYYY-MM-DDTHH:MM` (hora local, sin zona horaria); `note` opcional, recortado, máximo 1000 caracteres, vacío se guarda como `NULL` (y en edición `""` lo limpia); secuencia de `mileage` no decreciente al ordenar por `(recorded_at ASC, id ASC)` — un alta o edición fuera de orden devuelve `mileage_out_of_order`. Con `fuel_bars` configurado, el alta exige `fuel_level` (`fuel_level_required`) entre `1` y `fuel_bars` (`fuel_level_out_of_range`) y múltiplo de `0.5` (`invalid_request`); sin `fuel_bars`, enviar `fuel_level` devuelve `fuel_bars_required` y en tipos sin combustible o eléctricos `capability_not_applicable`. `fuel_percent = round(fuel_level / fuel_bars * 100, 2)` es derivado y no se persiste. En la edición (`PUT`) el omitido conserva el valor actual y `fuel_level` no se puede limpiar con `null`; `note` omitido conserva y `""` limpia. La foto es solo UI/HTTP (`/photo`): borrar el registro o el auto limpia el archivo del disco y el MCP nunca expone `photo_updated_at`. Repetir un `DELETE` devuelve `not_found`.
- **Carga de combustible**: fecha `YYYY-MM-DD`, `quantity` y `amount` mayores que `0`, `unit` `liters`/`gallons`, `fuel_type` `gasoline`/`diesel` (si se omite se toma el del auto), moneda existente y gasolinera con categoría `gas_station` y ámbito `auto`/`both`. Solo aplica a `car` y `motorcycle` (`capability_not_applicable` en el resto). Un auto `electric` no registra cargas; una carga histórica sigue siendo editable aunque la institución cambie de categoría, porque la categoría solo se revalida cuando cambia `institution_id`.
- **Mantenimiento**: fecha no futura, kilometraje no negativo, moneda existente e institución de categoría taller.
- **Inspección**: fecha no futura, resultado `approved`/`rejected`, año entre `auto.year + 2` y `performed_at.year + 1`, institución de categoría inspección mecánica. Solo aplica a `car` y `motorcycle` (`capability_not_applicable` en el resto). Un año se puede **ignorar** entre `auto.year + 2` y el año actual, siempre que no tenga una aprobada ni otro ignorado; una rechazada sí se puede ignorar. El registro ignorado no tiene fecha, centro, costo, moneda ni adjuntos, y su motivo se guarda en `notes`.
- **Seguro**: cobertura `daños_a_terceros`/`full_cover`, póliza y número de aseguradora obligatorios, y servicio `scope=auto` del mismo vehículo con institución visible para autos (`auto`/`both`). Solo aplica a `car` y `motorcycle`; en el resto la lista de servicios disponibles queda vacía y las altas de póliza, reclamo o servicio `scope=auto` se rechazan con `capability_not_applicable`.
- **Alquiler**: rango inclusivo con `end_date >= start_date`, `daily_amount >= 0`, moneda existente y estado `pending`/`paid`; `total = daily_amount × days`.
- **Evento de reclamo**: `event_on` con formato `YYYY-MM-DD`, no futura y no anterior a `occurred_on` del reclamo; título obligatorio de hasta 120 caracteres y descripción opcional de hasta 2000. El formato es abierto: no hay tipo ni categoría de evento.
- **Evidencia de reclamo**: archivo no vacío y de hasta 25 MB por archivo en la API, máximo 20 adjuntos por evento, tipo detectado por firma real (JPEG, PNG, WebP, HEIC/HEIF, PDF, MP4, QuickTime o WebM) y deduplicación por `sha256` dentro del evento. La vía inline del MCP acepta hasta 512 KiB decodificados; los videos y archivos grandes se suben desde la UI. El binario vive en el volumen de datos, nunca en SQLite.
- **Resumen financiero**: ingresos de alquileres pagados prorrateados por día, gastos de facturas de servicios auto y mantenimientos, neto y pendientes por moneda; `year`/`month` válidos.

## `autos_inspection_alerts`

Devuelve el estado de inspección de **toda la flota** en una sola llamada: autos al día, por vencer y vencidos. Solo lectura, sin parámetros y sin compuerta de escritura.

### Entrada

La tool no recibe campos: se llama con un objeto vacío.

### Ejemplo

```json
{}
```

### Salida

La respuesta es un **array** con un elemento por auto; no viene envuelta en un objeto.

```json
[
  {
    "auto_id": 1,
    "next_due_year": 2027,
    "next_due_date": "2027-01-01",
    "status": "due_soon",
    "days_until_due": 38
  },
  {
    "auto_id": 2,
    "next_due_year": 2026,
    "next_due_date": "2026-01-01",
    "status": "overdue",
    "days_until_due": -327
  }
]
```

### Reglas

- `status` es `ok`, `due_soon` (vence en **60 días o menos**) u `overdue`.
- Solo incluye vehículos cuyo `vehicle_type` admite inspección (`car` y `motorcycle`); los tipos sin esa capacidad (`bicycle`, `e_scooter`, `other`) no aparecen.
- `next_due_year` y `next_due_date` corresponden al primer año sin inspección aprobada ni ignorada; `days_until_due` puede ser negativo si está vencida.
- Los años ignorados completan el ciclo igual que los aprobados: dejan de contar como pendientes y pueden cambiar `status`, `next_due_year` y `days_until_due`. El shape de la alerta no cambia.
- La tool **no** devuelve marca, modelo, placa ni VIN: para identificar el auto, cruzar `auto_id` con `autos_list`.
- No registra inspecciones: para eso existe `autos_inspection_register`; para marcar un año como atendido sin inspección, `auto_inspections_ignore`.

### Errores

| Código | Cuándo |
|---|---|
| `auth_failed` | API key inválida, revocada o rotada |
| `upstream_error` | La API no responde o hay un error de red |

Es la forma más rápida de responder «¿qué autos tienen inspección pendiente?» sin recorrer auto por auto.

## Flujo recomendado para un agente

1. `autos_list` para ubicar el `auto_id` y su `vehicle_type`; `auto_rentals_list` para ver sus alquileres, `auto_inspections_list` para revisar los años de inspección, `auto_fuel_logs_list` para las cargas de combustible, `auto_mileage_logs_list` para el kilometraje y el nivel de combustible y `autos_finance_summary` para el resumen del mes. Las cargas, el seguro y la inspección solo existen para `car` y `motorcycle`; `fuel_bars` solo aplica a `car` y `motorcycle` no eléctricos.
2. Para el historial de un reclamo, ubicarlo con `auto_claims_list` y leerlo con `auto_claim_events_list`; creá el hecho con `auto_claim_events_create` y adjuntá evidencia pequeña con `auto_claim_event_attachment_add`. Los videos se suben desde la UI.
3. Para una carga de combustible, verificar el `fuel_type` del auto con `autos_list` y resolver la gasolinera con `entities_search` (`entity: "institution"`, `scope: "auto"`).
4. Para registrar kilometraje, verificar `fuel_bars` con `autos_list`; si el vehículo lo tiene, enviar `fuel_level` en barras (medias barras, por ejemplo `4.5`) y respetar el orden no decreciente del odómetro. El comentario es opcional (`note`, máximo 1000 caracteres); para editarlo o limpiarlo usá `auto_mileage_logs_update` (`""` lo borra). La foto solo se gestiona desde la UI.
5. Llamar la tool de escritura con `dry_run` (default) y mostrar el plan al usuario.
6. Pedir confirmación explícita.
7. Repetir con `dry_run=false` y la compuerta activa.
8. En mantenimientos, revisar `partial` y `warnings` si alguna línea falló.
9. Verificar el resultado con `autos_list`, `auto_rentals_list`, `auto_inspections_list`, `auto_fuel_logs_list`, `auto_mileage_logs_list`, `auto_claim_events_list` o volviendo a consultar en la UI.
10. Para borrar un vehículo, previsualizar con `autos_delete` (`auto` y `warnings`), confirmar y repetir con `dry_run=false`; si tiene pólizas o alquileres, resolver primero `auto_has_dependencies`.

`autos_create`, `autos_maintenance_register`, `autos_inspection_register`, `auto_inspections_ignore`, `auto_rentals_create`, `auto_rentals_delete`, `auto_fuel_logs_create`, `auto_mileage_logs_create`, `auto_claim_events_create` y `autos_delete` no son idempotentes: no repitas a ciegas una escritura que no sabés si llegó a completarse. Repetir `auto_inspections_ignore` devuelve `inspection_year_conflict` y no duplica el año; repetir `autos_delete`, `auto_rentals_delete`, `auto_fuel_logs_delete`, `auto_mileage_logs_delete` o `auto_claim_events_delete` devuelve `not_found`; repetir `auto_claim_event_attachment_delete` devuelve `attachment_not_found`. `autos_update`, `auto_rentals_update`, `auto_fuel_logs_update`, `auto_mileage_logs_update` y `auto_claim_events_update` sí son idempotentes; `auto_claim_event_attachment_add` deduplica por `sha256` y devuelve `duplicate`.
