---
title: "Editar un servicio conserva su webhook_uuid y su vínculo de automation"
id: "SPEC-170"
status: "released"
author: "opencode"
created: "2026-11-29"
updated: "2026-11-29"
github_issue: 173
release: "2026-11-29: app v0.5.28 (workflow 46239631246), merge 285f3073, bump 8ff79c21, issue #173 cerrado"
---

# Editar un servicio conserva su webhook_uuid y su vínculo de automation

**ID**: SPEC-170  
**Estado**: released  
**Autor**: opencode  
**Creado**: 2026-11-29  
**Actualizado**: 2026-11-29  
**Release**: 2026-11-29 — app `v0.5.28` (workflow `46239631246`); merge `285f3073`; bump `8ff79c21`; issue #173 cerrado

---

## 1. Resumen Ejecutivo

Editar un servicio desde el formulario (`PUT /api/services/{id}`) devuelve `400` con `constraint failed: UNIQUE constraint failed: services.webhook_uuid` en cuanto existe otro servicio con `webhook_uuid = ''`. El payload de edición no incluye ese campo, pero `ServiceStorage.Update` lo escribe igual con la cadena vacía. Como el índice único parcial `idx_services_webhook_uuid` sólo excluye `NULL` y no `''`, la actualización choca contra la fila vacía preexistente. Aunque no hubiera colisión, el mismo UPDATE borraría silenciosamente el webhook del servicio editado.

El fix hace que la edición genérica **nunca escriba** `webhook_uuid`: ese identificador se genera al crear el servicio y sólo cambia por `SetWebhookUUID` / `POST /api/services/{id}/webhook/regenerate`. Además, `ServiceService.UpdateWithPolicy` conserva el UUID persistido y el `automation_account_id` cuando el payload no los envía, para que una edición parcial no rompa integraciones.

Se evaluó eliminar `webhook_uuid` por la unificación del proyecto con automation. La conclusión es **conservarlo**: sigue siendo la ruta de ingesta de facturas por webhook, el fallback de sincronización de automation y la URL que muestra la UI; removerlo rompería servicios activos y el contrato de webhooks. El cambio no requiere migración ni dependencias nuevas y no altera el contrato HTTP ni el de las tools MCP.

Impacto en iHost: nulo. No hay migración, no se agregan procesos, columnas ni índices; sólo cambia el SQL del `UPDATE` y la composición del modelo en memoria.

---

## 2. Cumplimiento de reglas

Reglas del proyecto aplicables a esta spec (índice: `docs/rules/00-index.md`).

| Regla | Cómo la cumple la spec | Criterio |
|---|---|---|
| `ARCH-STACK` | Sólo Go + SQLite existentes; sin dependencias nuevas | `CA-ARCH-STACK` |
| `ARCH-LAYERS` | SQL en `storage/`, preservación de campos en `services/`, handler sin cambios | `CA-ARCH-LAYERS` |
| `ARCH-GO` | Cambio acotado, comentarios en español y test de regresión en el paquete dueño | `CA-ARCH-GO` |
| `ARCH-IHOST` | Sin migración ni procesos nuevos; una sentencia UPDATE más corta | `CA-ARCH-IHOST` |
| `ARCH-MCP-TOOLS-MAP` | `services_update` ya está declarada en `impact.json`; no cambia su contrato | `CA-MCP-IMPACT` |
| `UI-SELECT` / `UI-TOKENS` / `UI-I18N` | N/A: no hay cambios de frontend ni de formularios | — |
| `UX-*` | N/A: no se agregan rutas, modales ni pantallas | — |
| `DATA-SQLITE` | Sin cambios de esquema; se respeta el índice único existente | `CA-DATA-SQLITE` |
| `DATA-MIGRATIONS` | N/A: no hay migración; el fix es de código y datos existentes se corrigen con el backfill de arranque | — |
| `DATA-NO-DROP` | No se toca `data/app.db`; pruebas con SQLite en memoria | `CA-DATA-NO-DROP` |
| `DATA-PRODCOPY` | La reproducción y validación se hacen con datos sintéticos y una copia en `/tmp`; no se escribe en producción | `CA-DATA-PRODCOPY` |
| `SEC-NO-PII` | Spec, issue, tests y ejemplos usan datos `demo-*`; no se copian cookies, placas ni nombres reales | `CA-SEC-NO-PII` |
| `SEC-SYNTHETIC` | Servicios, casas, autos e instituciones ficticios | `CA-SEC-SYNTHETIC` |
| `SEC-COMMIT` | `git diff --cached` revisado antes del commit | `CA-SEC-COMMIT` |
| `TEST-LOCAL` | `go build ./...` y `go test ./...` verdes | `CA-TEST-LOCAL` |
| `TEST-MCP-CONTRACT` | `go test ./internal/mcp/...` y `TestMCPBackendContract` sin cambios de contrato | `CA-TEST-MCP-CONTRACT` |
| `TEST-SERVER` | `./scripts/check-server.sh` antes de avisar | `CA-TEST-SERVER` |
| `TEST-USER-FLOW` | Se deja un comando reproducible para validar el caso home→auto | `CA-TEST-USER-FLOW` |
| `DELIV-WORKTREE` | Trabajo exclusivo en `../p40la-ihost-spec-170` (`feature/SPEC-170`) | `CA-DELIV-WORKTREE` |
| `DELIV-CONFIRM` | Sin merge a `main`, sin push y sin deploy; el usuario pidió sólo dejar la spec en `released` | `CA-DELIV-CONFIRM` |
| `DELIV-COMMIT` | Mensajes con prefijo `SPEC-170:` | `CA-DELIV-COMMIT` |
| `DELIV-HOOKS` | Hooks instalados, sin `--no-verify` | `CA-DELIV-HOOKS` |
| `DELIV-MCP-IMPACT` | Sección 6 completa y `check-mcp-impact.sh --gate` verde | `CA-MCP-IMPACT` |
| `DELIV-MCP-IMPACT-SUBAGENT` | Validación delegada a un subagente `explore` y registrada en la sección 6 | `CA-MCP-IMPACT-SUBAGENT` |
| `DELIV-MCP-CRUD` | `services` ya declara create/read/list/update/delete en `crud-coverage.json`; no se agregan entidades ni migraciones | `CA-DELIV-MCP-CRUD` |

---

## 3. Requerimientos

### 3.1 Requerimientos Funcionales (P0 - Obligatorios)

1. **REQ-001**: `PUT /api/services/{id}` no debe escribir `webhook_uuid`; el valor persistido debe sobrevivir a cualquier edición, incluso cuando el payload no incluye el campo.
2. **REQ-002**: La edición debe funcionar aunque otro servicio (vivo o soft-deleted) tenga `webhook_uuid = ''`. No debe devolver `UNIQUE constraint failed`.
3. **REQ-003**: Si el payload no envía `automation_account_id`, la edición debe conservar el vínculo existente en lugar de ponerlo en `NULL`.
4. **REQ-004**: Agregar un test de regresión a nivel handler que reproduzca el payload real (cambio `home` → `auto` con `confirm_scope_change=true`, sin `webhook_uuid`) y verifique el `200`, el UUID y el vínculo de automation.

### 3.2 Requerimientos Funcionales (P1 - Importantes)

1. **REQ-005**: Verificar que el backfill de arranque (`EnsureWebhookUUIDs`) siga asignando UUID a servicios vivos con cadena vacía, de modo que el primer reinicio después del deploy sanee los datos legacy.

### 3.3 Requerimientos Funcionales (P2 - Deseables)

1. **REQ-006**: Documentar la evaluación de remover `webhook_uuid`. Resultado: se conserva porque tiene consumidores activos (ver §4.3).

### 3.4 Requerimientos No Funcionales

- **Rendimiento**: el `UPDATE` deja de escribir una columna; sin impacto medible en el iHost.
- **Seguridad**: `webhook_uuid` no se expone más de lo que ya lo hacía; la UI y el MCP lo siguen tratando como secreto.
- **Almacenamiento**: sin migración, sin columnas nuevas, sin crecimiento de la DB.
- **Disponibilidad**: el fix aplica al reiniciar el binario; no requiere parada adicional ni tarea de mantenimiento.
- **iHost**: consumo de RAM/CPU sin cambios.

---

## 4. Investigación y Decisiones Técnicas

### 4.1 Contexto investigado

Reproducción con datos sintéticos contra la API desplegada:

```bash
curl -i -X PUT 'http://ihost.local:8088/api/services/8' \
  -H 'Content-Type: application/json' \
  --data-raw '{
    "scope":"auto","auto_id":1,"name":"Seguro Autos - Vehículo Demo",
    "currency_id":2,"frequency":"monthly","suggested_amount":67.39,
    "active":true,"icon_key":"insurance_car","billing_type":"fixed",
    "billing_day":30,"auto_generate":false,"institution_id":7,
    "institution_analyzer_id":2,"is_recurring":true,
    "start_date":"2025-10-20","end_date":"2026-10-19",
    "policy":{"coverage_type":"daños_a_terceros","policy_number":"",
              "certificate":null,"insurer_number":""},
    "confirm_scope_change":true
  }'
```

Respuesta observada:

```json
HTTP/1.1 400 Bad Request
{"error":"invalid_request","message":"actualizar servicio: constraint failed: UNIQUE constraint failed: services.webhook_uuid (2067)"}
```

Cadena de causa:

1. `serviceRequest` no tiene campo `webhook_uuid`; `toModel` lo deja en `""`.
2. `ServiceStorage.Update` incluye `webhook_uuid = ?` en el `SET`.
3. `idx_services_webhook_uuid` es un índice único parcial `WHERE webhook_uuid IS NOT NULL`; `''` no es `NULL`, por lo que dos filas con `''` colisionan.
4. Servicios creados por imports/versiones anteriores pueden tener `''`; además, cada edición exitosa convertía al servicio editado en otra fila `''`, preparando la siguiente colisión.
5. Aun sin colisión, el UPDATE borraba el UUID y rompía `POST /webhooks/{uuid}` para ese servicio.

### 4.2 Opciones evaluadas

| Opción | Pros | Contras | Decisión |
|---|---|---|---|
| A. Enviar `webhook_uuid` desde el frontend en cada edición | Cambio pequeño en el formulario | Expone un secreto en el payload, depende de que todos los clientes lo envíen y no corrige ediciones por API/MCP | ❌ Rechazada |
| B. Migrar el índice para excluir `''` | Evita el 400 | Legaliza datos corruptos, mantiene webhooks vacíos y no evita el borrado silencioso | ❌ Rechazada |
| C. No escribir `webhook_uuid` en el UPDATE genérico y preservar campos administrados en el servicio | Corrige la causa en el servidor, protege API/MCP/UI y mantiene el contrato | Requiere recordar que el UUID sólo se cambia por el endpoint dedicado | ✅ Seleccionada |

### 4.3 Decisiones arquitectónicas (ADRs)

**ADR-001: conservar `services.webhook_uuid`**
- **Contexto**: con la unificación de automation dentro de p40la-ihost se evaluó si el UUID por servicio seguía siendo necesario.
- **Evidencia de uso**:
  - `POST /webhooks/{uuid}` resuelve el servicio con `FindByWebhookUUID` y carga facturas.
  - `POST /api/services/{id}/webhook/regenerate` rota el UUID.
  - `internal/services/automation_sync.go` usa el UUID del `webhook_url` como fallback para asociar facturas al servicio.
  - `frontend/src/components/WebhookModal.tsx` construye la URL que el usuario configura en automation.
  - `internal/mcp/tools/automation/automation.go` lo enmascara en las respuestas por ser secreto.
- **Decisión**: se conserva. No se elimina ninguna columna ni endpoint.
- **Consecuencias**: los servicios existentes siguen funcionando; el UUID queda bajo control exclusivo de los endpoints dedicados.

**ADR-002: el UPDATE genérico no administra campos de integración**
- **Contexto**: `webhook_uuid` y `automation_account_id` son estado de integración, no campos del formulario.
- **Decisión**: `webhook_uuid` se excluye del `SET`; `automation_account_id` se conserva cuando el payload lo omite.
- **Consecuencias**: una edición parcial nunca rompe webhooks ni desvincula automation. Vincular/desvincular automation sigue siendo responsabilidad de las operaciones dedicadas.

---

## 5. Diseño Técnico

### 5.1 Diagrama de arquitectura

```
PUT /api/services/{id}
        │
        ▼
ServiceHandlers.UpdateService   (sin cambios: parsea serviceRequest)
        │
        ▼
ServiceService.UpdateWithPolicy
  ├── existing = GetByID(id)
  ├── svc.WebhookUUID = existing.WebhookUUID
  ├── si svc.AutomationAccountID == nil → conserva existing
  ├── valida ámbito / póliza
  └── ServiceStorage.Update
            │
            ▼
        UPDATE services SET ... (sin webhook_uuid)
```

### 5.2 Componentes

#### 5.2.1 `ServiceStorage.Update`
- **Responsabilidad**: persistir los campos editables del servicio.
- **Interfaz**: `Update(ctx, *models.Service) (*models.Service, error)`.
- **Cambio**: se elimina `webhook_uuid = ?` del `SET` y su argumento.
- **Dependencias**: `models.Service`, SQLite.
- **Ubicación**: `internal/storage/service.go`.

#### 5.2.2 `ServiceService.UpdateWithPolicy`
- **Responsabilidad**: orquestar validaciones y preservar estado administrado.
- **Cambio**: copia `existing.WebhookUUID`; si `svc.AutomationAccountID` es `nil`, copia `existing.AutomationAccountID`.
- **Ubicación**: `internal/services/service.go`.

#### 5.2.3 `ServiceHandlers.UpdateService`
- **Responsabilidad**: decodificar el payload y responder.
- **Cambio**: ninguno. El campo `webhook_uuid` sigue fuera del contrato de edición.
- **Ubicación**: `internal/api/service_handlers.go`.

#### 5.2.4 Backfill de arranque
- **Responsabilidad**: asignar UUID a servicios vivos con `webhook_uuid = ''`.
- **Cambio**: ninguno en producción; se amplía `TestServiceWebhookUUIDAssignedAndBackfilled` para vaciar el UUID y verificar que `EnsureWebhookUUIDs` lo rellena.
- **Ubicación**: `cmd/server/main.go` → `ServiceService.EnsureWebhookUUIDs`; test en `internal/services/webhook_test.go`.

### 5.3 Modelo de datos

Sin cambios de esquema.

```
Entidad: services
- webhook_uuid: TEXT NULL (índice único parcial WHERE webhook_uuid IS NOT NULL)
- automation_account_id: INTEGER NULL
```

Regla de integridad: `webhook_uuid` es generado por el servidor, nunca por el payload de edición. `''` se considera dato legacy a sanear.

### 5.4 APIs / Contratos

#### Endpoint: `PUT /api/services/{id}`

**Request** (sin `webhook_uuid`):

```json
{
  "scope": "auto",
  "auto_id": 1,
  "name": "Seguro Autos - Vehículo Demo",
  "currency_id": 2,
  "frequency": "monthly",
  "suggested_amount": 67.39,
  "active": true,
  "icon_key": "insurance_car",
  "billing_type": "fixed",
  "billing_day": 30,
  "auto_generate": false,
  "institution_id": 7,
  "institution_analyzer_id": 2,
  "is_recurring": true,
  "start_date": "2025-10-20",
  "end_date": "2026-10-19",
  "policy": {
    "coverage_type": "daños_a_terceros",
    "policy_number": "POL-DEMO-001",
    "certificate": null,
    "insurer_number": "ASE-DEMO-001"
  },
  "confirm_scope_change": true
}
```

**Response 200**:

```json
{
  "id": 8,
  "scope": "auto",
  "auto_id": 1,
  "name": "Seguro Autos - Vehículo Demo",
  "webhook_uuid": "00000000-0000-4000-8000-000000000000",
  "automation_account_id": 7
}
```

El `webhook_uuid` es el mismo que tenía el servicio antes del PUT. No se documenta como campo de entrada.

**Response Error**: se mantienen los `400/404/409` existentes (`scope_change_requires_confirmation`, `service_has_multiple_autos`, `auto_mismatch`, etc.).

### 5.5 Dependencias

- **Internas**: `internal/api/service_handlers.go`, `internal/services/service.go`, `internal/storage/service.go`, `internal/models/service.go`.
- **Externas**: ninguna nueva.

---

## 6. Impacto en tools MCP

| Tool | ¿Afectada? | Motivo / ruta de dependencia | Contrato |
|---|---|---|---|
| `services_update` | Sí (comportamiento) | Llama `PUT /api/services/{id}`; ya documenta merge parcial y “lo omitido conserva su valor actual” | Sin cambios: mismos campos de entrada/salida; deja de perder `webhook_uuid`/`automation_account_id` |
| `services_create` | No | Comparte `internal/services/service.go` y `internal/storage/service.go`, pero el alta ya genera el UUID | Sin cambios |
| `services_get` | No | Sólo lectura; el catálogo MCP omite `webhook_uuid` de la respuesta (secreto). Se corrige la nota de `entities.md` que decía lo contrario | Sin cambios |
| `services_delete` | No | Soft-delete; no toca el UUID | Sin cambios |
| `entities_search` | No | Lee servicios; no cambia el contrato | Sin cambios |
| Tools de automation | No | Enmascaran `webhook_uuid`; no se modifica esa ruta | Sin cambios |

El resto de tools que comparten `internal/services/service.go` o `internal/storage/service.go` aparece en el reporte de `check-mcp-impact.sh` por dependencia de archivo, pero ninguna cambia su contrato de entrada/salida ni su documentación. `./scripts/check-mcp-impact.sh --files internal/services/service.go internal/storage/service.go internal/api/service_scope_handlers_test.go --gate` devuelve `exit 0`.

Tools con dependencia de archivo compartido, sin cambio de contrato: `alerts_list`, `auto_inspections_delete`, `auto_inspections_list`, `auto_inspections_update`, `auto_rentals_create`, `auto_rentals_delete`, `auto_rentals_list`, `auto_rentals_update`, `automation_accounts_list`, `automation_runs_list`, `autos_create`, `autos_finance_summary`, `autos_inspection_alerts`, `autos_inspection_register`, `autos_insurance_register`, `autos_list`, `autos_maintenance_register`, `autos_update`, `bank_accounts_create`, `bank_accounts_search`, `bank_accounts_update`, `banks_create`, `bills_by_month`, `bills_generate`, `bills_list`, `bills_pay`, `bills_projection`, `bills_summary`, `budget_accounts_list`, `budget_categories_list`, `budget_month_view`, `budget_transactions_create`, `budget_transactions_list`, `credit_card_statements_get`, `credit_card_statements_list`, `credit_cards_create`, `credit_cards_search`, `credit_cards_update`, `debt_bills_list`, `entities_search`, `home_maintenance_create`, `home_maintenance_get`, `home_maintenance_item_delete`, `home_maintenance_item_move`, `home_maintenance_item_update`, `home_maintenance_labor_register`, `home_maintenance_list`, `home_maintenance_supplies_register`, `home_maintenance_update`, `home_work_request_attachment_add`, `home_work_request_attachment_delete`, `home_work_request_attachment_list`, `home_work_request_attachment_upload_link`, `home_work_request_convert`, `home_work_request_create`, `home_work_request_get`, `home_work_request_list`, `home_work_request_status`, `home_work_request_update`, `homes_create`, `homes_update`, `institutions_create`, `institutions_delete`, `institutions_update`, `pension_catalogs_list`, `pension_month_summary`, `rental_home_status`, `rental_lease_get`, `rental_leases_list`, `rental_portfolio_summary`, `services_create`, `services_delete`, `services_get`, `services_update`, `settings_status`.

**Validación subagente**: `explore` — sesión `ses_dd9e43967ffeqEja0JktZVFq6r` — veredicto: conservar `webhook_uuid` (endpoint público, rotación, UI y fallback de automation); `services_update` no cambia contrato de entrada/salida; `impact.json` y `contracts.json` no requieren cambios. Detectó además que `entities.md` decía que `services_get` devolvía `webhook_uuid` cuando el catálogo lo omite; se corrigió esa nota en esta spec.
**Manifest**: `docs/mcp/tools/impact.json` (sin cambios; `services_update` ya declarada)
**Contrato**: `docs/mcp/tools/contracts.json` (sin cambios)

---

## 7. Criterios de Aceptación

### 7.1 Funcionales

- [x] **CA-001**: Dado un servicio con `webhook_uuid` no vacío y otro servicio con `webhook_uuid = ''`, cuando se hace `PUT /api/services/{id}` sin el campo, entonces responde `200` y el UUID del servicio editado no cambia.
- [x] **CA-002**: Dado el mismo escenario, la base no devuelve `UNIQUE constraint failed: services.webhook_uuid`.
- [x] **CA-003**: Dado un servicio con `automation_account_id`, cuando se edita sin ese campo, entonces el vínculo se conserva; si el payload lo envía, se actualiza.
- [x] **CA-004**: Dado un servicio `home` con facturas, cuando se cambia a `auto` con `confirm_scope_change=true`, entonces el cambio de ámbito sigue funcionando.
- [x] **CA-005**: Después de editar, `FindByWebhookUUID` sigue resolviendo el servicio con el UUID original y `POST /webhooks/{uuid}` puede cargar facturas.
- [x] **CA-006**: Al arrancar el server, `EnsureWebhookUUIDs` asigna UUID a servicios vivos con `webhook_uuid = ''`.
- [x] **CA-ARCH-STACK**: No se agregan dependencias al `go.mod`.
- [x] **CA-ARCH-LAYERS**: El SQL sigue en `storage/`; el handler no conoce el UUID.
- [x] **CA-ARCH-GO**: El test de regresión vive en `internal/api` y usa SQLite en memoria con migraciones reales.
- [x] **CA-ARCH-IHOST**: No hay migración ni proceso nuevo.
- [x] **CA-DATA-SQLITE**: `journal_mode=WAL` y el índice único existente no se modifican.
- [x] **CA-DATA-NO-DROP**: No se toca `data/app.db`.
- [x] **CA-DATA-PRODCOPY**: La validación se hace con datos sintéticos o copia en `/tmp`.
- [x] **CA-SEC-NO-PII**: Spec, issue y test usan `demo-*`; no hay cookies, placas ni nombres reales.
- [x] **CA-SEC-SYNTHETIC**: Los ejemplos usan `Vehículo Demo`, `Proveedor Demo`, `POL-DEMO-001`.
- [x] **CA-SEC-COMMIT**: `git diff --cached` sin secretos, PII ni DBs.
- [x] **CA-TEST-LOCAL**: `go build ./...` y `go test ./...` verdes.
- [x] **CA-TEST-MCP-CONTRACT**: `go test ./internal/mcp/...` y `go test ./internal/api -run TestMCPBackendContract` verdes.
- [x] **CA-TEST-SERVER**: `./scripts/check-server.sh` verde.
- [x] **CA-TEST-USER-FLOW**: Se entrega el comando `curl` sintético para reproducir el caso.
- [x] **CA-DELIV-WORKTREE**: Todo el trabajo ocurre en `feature/SPEC-170`.
- [x] **CA-DELIV-CONFIRM**: No se hace merge, push ni deploy.
- [x] **CA-DELIV-COMMIT**: Commits con prefijo `SPEC-170:`.
- [x] **CA-DELIV-HOOKS**: Hooks activos y sin `--no-verify`.
- [x] **CA-MCP-IMPACT**: Sección 6 completa y gate verde.
- [x] **CA-MCP-IMPACT-SUBAGENT**: Veredicto del subagente registrado.
- [x] **CA-DELIV-MCP-CRUD**: `services` sigue cubierta por `crud-coverage.json`; no hay entidad nueva.

### 7.2 No funcionales

- [x] **CA-NF-001**: El cambio no introduce allocaciones ni consultas adicionales por request (sólo usa el `existing` que ya se leía).
- [x] **CA-NF-002**: No se agregan logs con `webhook_uuid`.

### 7.3 Testing

- **Unit tests**: `TestUpdateServicePreservesWebhookUUIDAndAutomationLink` en `internal/api/service_scope_handlers_test.go`; `TestServiceWebhookUUIDAssignedAndBackfilled` en `internal/services/webhook_test.go` (ampliado para el backfill de `''`).
- **Integration tests**: `go test ./...` con SQLite en memoria y migraciones reales.
- **E2E tests**: no aplica automatización E2E; se valida con `curl` sintético contra un server local.
- **Carga/Performance**: no aplica; el cambio reduce el trabajo del UPDATE.

**Validación local (2026-11-29)**: server aislado en `PORT=8099`, `DATA_DIR=/tmp/spec170-live`, datos sintéticos. Se crearon dos servicios `home`, se forzó `webhook_uuid = ''` en el segundo y se ejecutó el PUT del §4.1 sobre el primero. Resultado: `200`, `scope=auto`, `auto_id=1` y `webhook_uuid` idéntico al original. El server se detuvo al terminar.

---

## 8. Plan de Implementación

### 8.1 Fases

| Fase | Descripción | Estimación | Dependencias |
|------|-------------|------------|--------------|
| 1 | Spec + issue | 0.5 h | Ninguna |
| 2 | Fix en storage y servicio | 0.5 h | Fase 1 |
| 3 | Test de regresión y verificación local | 1 h | Fase 2 |
| 4 | Cierre de spec (estado `released`, sin deploy) | 0.5 h | Fase 3 |

### 8.2 Milestones

1. **MVP**: `PUT /api/services/{id}` responde `200` y conserva `webhook_uuid`.
2. **V1.0**: además conserva `automation_account_id` y queda cubierto por test de regresión.

---

## 9. Riesgos y Mitigaciones

| Riesgo | Probabilidad | Impacto | Mitigación |
|--------|--------------|---------|------------|
| Servicios legacy con `webhook_uuid = ''` siguen sin webhook hasta reiniciar | Media | Medio | `EnsureWebhookUUIDs` corre en cada arranque y los sanea; verificar con consulta de conteo |
| Un cliente esperaba “limpiar” el webhook editando el servicio | Baja | Bajo | Limpiar/rotar el webhook es explícito vía `POST /api/services/{id}/webhook/regenerate`; editar ya no debe alterar integraciones |
| Filas soft-deleted con `''` | Baja | Bajo | Al no escribirse más `''`, no pueden producir nuevas colisiones; no se tocan datos históricos |
| Tests existentes que asumían el borrado del UUID | Baja | Bajo | Se corre la suite completa; no se encontró ninguno |

---

## 10. Notas y Referencias

- Reglas aplicadas: `docs/rules/00-index.md`, `10-architecture.md`, `40-data.md`, `50-security.md`, `60-testing.md`, `70-delivery.md`.
- Spec relacionada: `docs/specs/SPEC-167-servicios-asociados-casas-o-vehiculos.md`.
- Código: `internal/storage/service.go`, `internal/services/service.go`, `internal/api/service_handlers.go`.
- Webhook: `internal/api/webhook_handlers.go`, `internal/services/webhook.go`, `frontend/src/components/WebhookModal.tsx`.
- MCP: `docs/mcp/tools/entities.md`, `docs/mcp/tools/impact.json`.

---

## 11. Historial de Cambios

| Fecha | Autor | Descripción |
|-------|-------|-------------|
| 2026-11-29 | opencode | Creación inicial de la especificación |
| 2026-11-29 | opencode | Spec aprobada para implementación; fix y test de regresión agregados |
| 2026-11-29 | opencode | Spec marcada `released` por instrucción del usuario, sin ejecutar release/deploy |
| 2026-11-29 | DevOps | Se detecta que la rama nunca se había mergeado a `main`. Merge `285f3073`, `go build ./...` y `go test ./...` verdes, release real app `v0.5.28` (workflow `46239631246`), bump `8ff79c21`; issue #173 actualizado y worktree limpiado. |
