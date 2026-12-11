---
title: "Clasificación de vehículos y funciones aplicables por tipo"
id: "SPEC-191"
status: "released"
author: "Arquitecto de Specs (Paperclip)"
created: "2026-12-11"
updated: "2026-12-11"
release: "v0.5.45 / mcp-v0.6.19 — 2026-12-11 — commit 624967da"
github_issue: 194
---

# Clasificación de vehículos y funciones aplicables por tipo

**ID**: SPEC-191  
**Estado**: released  
**Release**: app `v0.5.45` (workflow `48884652779`) y MCP `mcp-v0.6.19` (workflow `48884656554`) — 2026-12-11 — commit `624967da`  
**Autor**: Arquitecto de Specs (Paperclip)  
**Creado**: 2026-12-11  
**Actualizado**: 2026-12-11

---

## 1. Resumen Ejecutivo

Hoy la sección **Autos** asume que todo registro es un automotor: el formulario exige **tipo de combustible** y la ficha muestra pestañas de **combustible, seguro, inspecciones y reclamos** para cualquier vehículo. El usuario también tiene (o quiere registrar) **bicicletas** y **patinetas eléctricas**, a las que no les aplican gasolina, seguro de auto, inspección mecánica ni placa. Sin una clasificación, la app obliga a cargar datos falsos o deja módulos vacíos que parecen errores.

Esta spec agrega `vehicle_type` a la entidad `autos` con cinco tipos canónicos (`car`, `motorcycle`, `bicycle`, `e_scooter`, `other`) y una **matriz de capacidades** única: el tipo define qué campos del formulario se muestran, qué pestañas existen, qué altas se permiten (combustible, seguro, inspección, reclamos), qué alertas se disparan y qué tools MCP pueden escribir. La sección visible pasa a llamarse **Vehículos**, manteniendo internamente la tabla, las rutas y las tools `autos_*` para no romper datos, API ni contratos MCP.

El impacto en el iHost es mínimo: una migración `ALTER TABLE ... ADD COLUMN` (metadata-only), sin dependencias nuevas y sin cambios de esquema en las tablas hijas. Los cuatro vehículos actuales se clasifican como `car` por defecto y no se borra ni se invalida ningún dato.

> **Las reglas no se copian en la spec.** Se citan por ID desde `docs/rules/` y se declaran en la sección 2.

---

## 2. Cumplimiento de reglas

| Regla | Cómo la cumple la spec | Criterio |
|---|---|---|
| `ARCH-LAYERS` | Constantes y matriz puras en `internal/models/vehicle_type.go`; validación de capacidades en `internal/services`; SQL solo en `internal/storage`; handlers solo traducen errores a HTTP | `CA-ARCH-LAYERS` |
| `ARCH-MODULES` | `N/A`: no se crea un módulo nuevo; el cambio vive en las carpetas legacy de autos | `N/A` |
| `ARCH-IHOST` | Migración metadata-only; sin dependencias nuevas; sin Node en runtime | `CA-NF-001` |
| `UI-SELECT` | El tipo de vehículo se elige con `components/Select.tsx`; no se agrega ningún `<select>` nativo | `CA-UI-SELECT` |
| `UI-SELECT-ADD` | `N/A`: el selector de tipo no crea entidades | `N/A` |
| `UI-NUMBER-INPUT` | `N/A`: no se agregan campos numéricos nuevos; `pages/AutoFormPage.tsx` figura en `number-input-legacy.txt` y su migración del año queda fuera de alcance | `N/A` |
| `UI-PHONE-INPUT` | `N/A`: no hay teléfonos nuevos | `N/A` |
| `UI-INPUT-TOKENS` | Los controles nuevos reutilizan `bg-card`, `text-text` y `border-border` del formulario existente | `CA-UI-TOKENS` |
| `UI-DARKMODE` | Formulario, subtítulo con tipo y avisos de «no aplica» se verifican en darkmode | `CA-UI-DARKMODE` |
| `UI-TOGGLE` | `N/A`: no hay booleanos nuevos | `N/A` |
| `UI-LIST-PATTERN` | El listado mantiene cards, `CardMenu` y `EmptyCard`; no se agregan formularios inline | `CA-UI-LIST` |
| `UI-CREATE-MENU` | El header de Vehículos usa `CreateMenu`; el estado vacío deja de tener botón directo | `CA-UI-CREATE-MENU` |
| `UI-EDIT-LABEL` | Las acciones de edición siguen usando `app.edit` | `CA-UI-EDIT-LABEL` |
| `UI-TABS` | Las pestañas del detalle siguen en `components/Tabs.tsx`; se filtran por capacidad, no se implementan tabs a mano | `CA-UI-TABS` |
| `UI-I18N` | Claves nuevas en `frontend/public/i18n/{es,en}.json` con paridad; se eliminan strings hardcodeados del listado que esta spec toca | `CA-UI-I18N` |
| `UI-STYLE` | Sin cambios de diseño; se reutilizan cards, tokens y `rounded-ios` | `CA-UI-TOKENS` |
| `UX-BACK` | `N/A`: no se agregan rutas ni páginas de detalle nuevas | `N/A` |
| `UX-MODAL` | `N/A`: no se crean modales nuevos; los existentes no se modifican en su comportamiento de cierre | `N/A` |
| `UX-MODAL-CONFIRM` | `N/A`: no hay confirmación por palabra nueva | `N/A` |
| `UX-DETAIL-ACTIONS` | `N/A`: no se agregan acciones al detalle; Editar sigue en `CardMenu` | `N/A` |
| `UX-DETAIL-READONLY` | `N/A`: el detalle sigue en solo lectura | `N/A` |
| `UX-PREREQ` | El tipo es prerrequisito de los submódulos: backend rechaza altas no aplicables y la UI oculta la acción | `CA-CAP-BACKEND` |
| `UX-EMPTY` | Las pestañas ocultas no dejan espacios en blanco; el estado vacío del listado explica qué falta | `CA-UI-LIST` |
| `UX-LOADING` | `N/A`: no se agregan cargas nuevas; se conserva el spinner existente del listado y formulario | `N/A` |
| `UX-FEEDBACK` | Error inline bajo el selector de tipo y bajo el combustible; los errores de guardado siguen en toast | `CA-UX-FEEDBACK` |
| `UX-FORMS` | Validación bloquea el guardado, marca obligatorios y muestra el error junto al campo | `CA-UX-FEEDBACK` |
| `DATA-MIGRATIONS` | Migración `0078_add_auto_vehicle_type.up.sql` / `.down.sql`, reversible con `DROP COLUMN` | `CA-DATA-MIGRATION` |
| `DATA-NO-DROP` | No se toca la DB local ni producción; no se borran datos existentes | `CA-DATA-COMPAT` |
| `DATA-PRODCOPY` | Validación sobre copia de producción en `/tmp` del iHost, solo lectura, eliminada al terminar | `CA-DATA-PRODCOPY` |
| `SEC-NO-PII` | La spec solo publica conteos y nombres de columnas; sin marcas, placas ni registros reales | `CA-SEC-SYNTHETIC` |
| `SEC-SYNTHETIC` | Ejemplos y tests con `Demo`, `F000000000000001`, `demo@example.com` | `CA-SEC-SYNTHETIC` |
| `SEC-COMMIT` | `git diff --cached` revisado; solo spec y código, sin DB ni exports | `CA-SEC-COMMIT` |
| `TEST-LOCAL` | `go build ./...`, `go test ./...`, `npm test`, `check:ui/i18n/numbers`, `npm run build` | `CA-TEST-LOCAL` |
| `TEST-MCP-CONTRACT` | Golden actualizado solo para las tools que cambian; `TestMCPBackendContract` verde | `CA-MCP-CONTRACT` |
| `TEST-SERVER` | QA valida con server local aislado y `check-server.sh` | `CA-TEST-SERVER` |
| `TEST-KILLALL` | `N/A` en esta fase; implementación/QA usan `kill` por PID propio (R-004) | `N/A` |
| `TEST-TESTUSER` | QA crea usuario de prueba con `scripts/create-test-user.sh` | `CA-TEST-SERVER` |
| `TEST-CHECKLIST` | Checklist de `docs/rules/60-testing.md` completa antes de `pending_release` | `CA-TEST-LOCAL` |
| `DELIV-WORKTREE` | Trabajo en `../p40la-ihost-spec-191`, rama `feature/SPEC-191`; `main` intacto | `CA-DELIV-WORKTREE` |
| `DELIV-COMMIT` | Commits `SPEC-191: ...` | `CA-DELIV-WORKTREE` |
| `DELIV-MCP-IMPACT` | Sección 6 completa con todas las tools que nombra el gate | `CA-MCP-IMPACT` |
| `DELIV-MCP-IMPACT-SUBAGENT` | `Validación subagente:` registrada con agente, sesión y veredicto | `CA-MCP-IMPACT` |
| `DELIV-MCP-CRUD` | `autos` pasa a `crud` y se agrega `autos_delete`; migración declarada en `crud-coverage.json` | `CA-MCP-CRUD` |
| `DELIV-MCP-DOCS` | `docs/mcp/tools/autos.md` actualizado en el mismo commit | `CA-MCP-DOCS` |
| `DELIV-MCP-DOCS-SUBAGENT` | La redacción de `docs/mcp/` se delega a un subagente en la implementación | `CA-MCP-DOCS` |

---

## 3. Requerimientos

### 3.1 Requerimientos Funcionales (P0 - Obligatorios)

1. **REQ-001 — Tipo de vehículo persistido.** Agregar `autos.vehicle_type` con valores `car`, `motorcycle`, `bicycle`, `e_scooter`, `other`; `NOT NULL DEFAULT 'car'` y `CHECK`. Los registros existentes quedan en `car`.
2. **REQ-002 — Selección de tipo al crear/editar.** El formulario pide el tipo como **obligatorio** al crear (sin valor preseleccionado) y lo muestra preseleccionado al editar. Se usa `Select`, con ícono y etiqueta traducida.
3. **REQ-003 — Matriz de capacidades única.** Una sola definición (Go) determina `fuel_logs`, `insurance` (póliza + reclamos), `inspection` y `plate` por tipo; el frontend consume el mismo `vehicle_type` y replica la matriz en una constante documentada.
4. **REQ-004 — Formulario condicional.** Al crear/editar:
   - `car` y `motorcycle`: muestran y exigen `fuel_type`; muestran motor, chasis, VIN y placa.
   - `bicycle`, `e_scooter`, `other`: ocultan `fuel_type`, motor, chasis y placa; el campo VIN se rotula **«Número de serie»** y sigue siendo opcional.
   - El ícono se propone según el tipo (`vehicle`, `moto`, `bicycle`, `scooter`) y el usuario puede cambiarlo.
5. **REQ-005 — Validación de backend.** `Create` con tipo vacío usa `car`; `Update` con tipo vacío **conserva** el tipo actual; un tipo desconocido devuelve 400. Un `fuel_type` no vacío en un tipo sin capacidad de combustible devuelve 400.
6. **REQ-006 — Altas no aplicables bloqueadas.** Los servicios de backend rechazan (400) con código `capability_not_applicable`:
   - **altas** de cargas de combustible en tipos sin `fuel_logs`;
   - inspecciones (alta e ignorar año) en tipos sin `inspection`;
   - asociación de póliza y alta de reclamo en tipos sin `insurance`.
   Las **ediciones y bajas** de registros históricos siguen permitidas para poder corregirlos o limpiarlos. Mantenimiento y alquiler siguen permitidos para todos los tipos.
7. **REQ-007 — Listado y detalle.** El listado se titula **Vehículos**, muestra el subtítulo con el orden **tipo · año · color · placa** (omitiendo partes vacías) y lo incluye en la búsqueda. El detalle usa el mismo subtítulo y oculta las líneas de combustible/motor/chasis/placa cuando no existen.
8. **REQ-008 — Pestañas por capacidad.** En el detalle se muestran siempre `Finanzas`, `Alquileres` y `Mantenimientos`. `Combustible`, `Inspecciones` y `Seguros` (con sus reclamos) se muestran solo si la capacidad aplica **o** existen registros previos. Si no aplica y hay registros, se muestra un aviso «No aplica para este tipo de vehículo» y se ocultan las acciones de alta. Si el `?tab=` apunta a una pestaña no visible, se cae a `finanzas`.
9. **REQ-009 — Alertas filtradas.** `no_insurance` y `expired` no se generan para tipos sin `insurance` en las alertas de email/Telegram (no existe tool MCP para esas alertas). Las alertas de inspección no se calculan para tipos sin `inspection`.
10. **REQ-010 — Compatibilidad de datos.** Ningún dato existente se borra ni se invalida. Cambiar el tipo no elimina pólizas, inspecciones, cargas, mantenimientos, alquileres ni reclamos: solo cambia qué se muestra y qué altas se permiten.
11. **REQ-011 — MCP completo para `autos`.** Agregar la tool `autos_delete` (con `dry_run` y write gate) y actualizar `autos_create`, `autos_update`, `autos_list` con `vehicle_type`; declarar `autos` como entidad `crud`.
12. **REQ-012 — Borrado con dependencias.** `DELETE /api/autos/{id}` devuelve **409** `auto_has_dependencies` si el vehículo tiene pólizas (`auto_services`) o alquileres (`auto_rentals`) o es destino de un servicio `scope=auto`; nunca un 500 por FK. La tool MCP propaga ese error. Un segundo `DELETE` del mismo ID devuelve **404** (el storage verifica `RowsAffected`).

### 3.2 Requerimientos Funcionales (P1 - Importantes)

1. **REQ-013 — Selectores de póliza filtrados.** `AddPolicyModal` y el formulario de servicios con categoría `insurance` listan solo vehículos con capacidad de seguro; en edición se conserva el vehículo ya asociado.
2. **REQ-014 — Servicios disponibles.** `GET /api/autos/{id}/available-services` devuelve lista vacía para tipos sin `insurance`.
3. **REQ-015 — Aviso de capacidad.** Los tabs visibles por registros previos muestran el aviso de «no aplica» sin bloquear la lectura/edición de esos registros históricos.
4. **REQ-016 — Servicios `scope=auto` solo en vehículos asegurables.** `ServiceService.Create`/`Update` rechazan (400 `capability_not_applicable`) crear o mover un servicio `scope=auto` a un vehículo sin capacidad de seguro; `services_create`/`services_update` del MCP heredan el rechazo. Los servicios existentes se conservan.

### 3.3 Requerimientos Funcionales (P2 - Deseables)

1. **REQ-017 — Registro de carga eléctrica (kWh) para `e_scooter` y bicicletas eléctricas.** Fuera de alcance; documentado como evolución.
2. **REQ-018 — Tipos configurables por el usuario (perfiles en DB).** Fuera de alcance; la matriz en código es la fuente de verdad de esta versión.

### 3.4 Requerimientos No Funcionales

- **Rendimiento**: la migración no reescribe filas; el listado mantiene su consulta y no agrega joins. Sin impacto medible en el iHost (ARM64, RAM limitada).
- **Seguridad**: sin endpoints nuevos ni cambios de autenticación. `autos_delete` queda detrás del write gate MCP y de la aprobación explícita. Sin PII en logs nuevos.
- **Almacenamiento**: una columna TEXT; sin archivos nuevos.
- **Disponibilidad**: sin cambios en `/health` ni en el arranque del server.
- **iHost**: sin dependencias nuevas; el binario Go crece de forma despreciable.

---

## 4. Investigación y Decisiones Técnicas

### 4.1 Contexto investigado

**Código y datos (subagente `explore`, sesión `ses_d99176491ffeMijWdwr81ufJOH`):**

- La entidad raíz es `autos` con 9 tablas hijas: `auto_services` (pólizas), `auto_maintenances` + `auto_maintenance_items`, `auto_inspections`, `auto_attachments`, `auto_rentals`, `auto_fuel_logs`, `auto_claims`, `auto_claim_events`, `auto_claim_event_attachments`.
- No existe ningún mecanismo de aplicabilidad por tipo. El único precedente es `fuel_type='electric'`: el backend rechaza cargas (`ErrFuelLogElectricVehicle`) y la UI muestra un vacío «Vehículo eléctrico».
- `fuel_type` es **obligatorio solo en el formulario** (`AutoFormPage`), no en el backend. Las demás validaciones exigen color, marca, modelo y año.
- El detalle tiene 6 tabs (`finanzas`, `alquileres`, `mantenimientos`, `inspecciones`, `seguros`, `combustible`) y un sub-tab de reclamos dentro de Seguros.
- `autos` está declarado `kind: "support"` sin operaciones en `docs/mcp/tools/crud-coverage.json`; existen `autos_list`, `autos_create`, `autos_update`, pero **no** `autos_get` ni `autos_delete`.
- El sidebar tiene el label `Autos` hardcodeado; el listado también tiene strings hardcodeados («No hay autos», «Crear Auto»).

**Copia de producción (solo lectura, DATA-PRODCOPY):** se accedió al iHost por el add-on SSH (`ihost.local:2222`), se generó `sqlite3 .backup` en `/tmp` del dispositivo, se ejecutaron únicamente consultas de esquema y agregados y la copia se eliminó al terminar. La base desplegada tiene migraciones hasta `0077`, igual que `main`. Resultados **agregados** (sin marcas, placas ni registros):
- 4 vehículos; 3 con placa y 1 sin placa.
- Combustible: 1 gasolina, 1 diésel, 2 eléctricos.
- 0 cargas de combustible, 0 mantenimientos, 0 alquileres.
- 5 inspecciones (1 aprobada, 4 ignoradas) y 2 reclamos.
- Los íconos usados corresponden a vehículos motorizados; no hay evidencia de bicicletas registradas.

**Prueba de la migración sobre la copia**: se aplicó `ALTER TABLE autos ADD COLUMN vehicle_type ...` sobre la copia en `/tmp` del dispositivo: las 4 filas quedaron `car`, `PRAGMA integrity_check` = `ok`; el `DROP COLUMN` devolvió 4 filas e `integrity_check` = `ok`. La copia se eliminó al terminar; no se escribió en `/app/data/app.db`.

**Conclusión del dato**: no hay evidencia de bicicletas registradas: todos los íconos usados corresponden a vehículos motorizados, el registro sin placa es eléctrico y no existen cargas de combustible. No hay que migrar filas especiales: el backfill a `car` es seguro. Las inspecciones «ignoradas» confirman que el usuario ya usa el patrón «no aplica» a nivel de registro, no de tipo.

**Investigación externa (subagente `general`, sesión `ses_d9917647cffeIRawx6FwLS3757`):**

- `schema.org/Vehicle` es automotor-céntrico y no tiene `Bicycle`; OpenStreetMap modela la jerarquía real (`vehicle` ⊃ `motor_vehicle` y `bicycle`) pero para reglas de acceso. Se toman los **nombres** de OSM, no su estructura.
- Apps del rubro usan «vehículo» como genérico (p. ej. Drivvo: «Know what your vehicle costs per km»). «Garaje» es un lugar, no un activo.
- Ley 431 de Nicaragua (texto consolidado): Art. 3.51 define vehículo por tracción animal, **tracción humana** (bicicletas, velocípedos) y **vehículo automotor** (combustión, eléctrico o híbrido). Art. 127: la matrícula aplica a vehículo automotor **y ciclomotor**. Art. 63: seguro de responsabilidad civil obligatorio para vehículos automotores. La patineta eléctrica queda en zona gris: no hay categoría registral ni norma de micromovilidad verificada.
  - La «calcomanía de revisado» (Art. 3.8 ter) se confirmó en mirrors de la reforma Ley 856, **no** en La Gaceta 2024; no se codifican obligaciones legales en la UI.
- Patrones de aplicabilidad: (a) enum + matriz en código, (b) perfiles en DB, (c) campos nullable con UI condicional. Para una app Go+SQLite+React en iHost se recomienda (a), con columnas nullable y la matriz como fuente de verdad.
- SQLite: `ADD COLUMN` es metadata-only; desde 3.37 el `CHECK` de una columna agregada se valida contra las filas existentes (modernc.org/sqlite v1.32 embebe 3.46; el CLI del iHost es 3.37.2). `DROP COLUMN` está disponible desde 3.35; se probó localmente con el `CHECK` de la misma columna y funciona.

### 4.2 Opciones evaluadas

| Opción | Pros | Contras | Decisión |
|---|---|---|---|
| Enum `vehicle_type` + matriz de capacidades en código | Simple, testeable, sin joins ni CRUD extra, contrato MCP determinista | Cambiar la matriz requiere deploy; se replica en Go y TS | ✅ **Seleccionada** |
| Tabla de tipos/perfiles en DB con CRUD | Configurable sin deploy | Otra entidad que declarar en MCP, seeds, validaciones y UI de administración; sobredimensionado | ❌ Rechazada (P2) |
| Solo campos nullable + condicionales dispersos en la UI | Mínimo esfuerzo inicial | Lógica `if type` duplicada, backend sin protección, reportes contaminados | ❌ Rechazada |
| Renombrar tabla/rutas/MCP a `vehicles` | Semántica perfecta | Rompe API, MCP, contratos, rutas y tests; migración de datos masiva | ❌ Rechazada: se cambia solo la etiqueta visible |

### 4.3 Decisiones arquitectónicas (ADRs)

**ADR-001 — Taxonomía plana de cinco tipos.**
- **Contexto**: el usuario mencionó automóvil, bicicleta y patineta eléctrica, y pidió no asumir que la lista es exhaustiva. Ya existe una moto en el dominio (ícono `moto`) y la ley distingue ciclomotor.
- **Decisión**: `car`, `motorcycle`, `bicycle`, `e_scooter`, `other`. La jerarquía «motorizado / no motorizado» se deriva de la matriz, no se persiste.
- **Consecuencias**: `motorcycle` hereda las capacidades de automotor (placa, seguro, inspección, combustible), coherente con el ciclomotor nicaragüense. `other` es un cajón conservador sin capacidades de automotor; si un vehículo necesita otra combinación, se agrega un tipo nuevo con su fila en la matriz.

**ADR-002 — Etiqueta «Vehículos», identificadores `autos`.**
- **Contexto**: «Autos» excluye bicicletas; renombrar DB/API/MCP tiene costo alto y riesgo de regresión.
- **Decisión**: la UI, el sidebar, los títulos y los textos visibles dicen **Vehículos** / **Vehicles**; la tabla, la ruta `/autos`, los archivos y las tools MCP conservan `autos`.
- **Consecuencias**: la spec documenta el alias para evitar confusión. No se renombran 37 tools ni se regeneran 37 contratos.

**ADR-003 — Matriz en código, campos nullable.**
- **Contexto**: se necesita una única fuente de verdad que el backend pueda validar y la UI pueda reflejar.
- **Decisión**: `models.VehicleCapabilitiesFor(type)` devuelve `{FuelLogs, Insurance, Inspection, Plate}`; el frontend replica la misma tabla en `constants/vehicleTypes.ts`. Las columnas siguen existiendo en una sola tabla.
- **Consecuencias**: un test Go y uno de frontend fijan la matriz esperada. Riesgo de drift Go/TS mitigado con comentarios cruzados y tests; no se agrega un endpoint de tipos en esta versión.

**ADR-004 — Backfill conservador a `car`.**
- **Contexto**: no hay forma de distinguir autos de motos con certeza; ambos comparten capacidades.
- **Decisión**: todas las filas existentes quedan `car`; el usuario puede cambiarlas desde Editar. Sin heurísticas por ícono.
- **Consecuencias**: si algún registro era moto, queda etiquetado como auto hasta que el usuario lo ajuste; funcionalmente no cambia nada.

**ADR-005 — Pestañas ocultas salvo que haya historia.**
- **Contexto**: ocultar un módulo con datos previos haría inaccesible esa información; mostrarlo vacío para una bici agrega ruido.
- **Decisión**: se muestra si la capacidad aplica **o** hay registros; si no aplica y hay registros, se muestra con aviso y sin altas.
- **Consecuencias**: cambiar el tipo nunca esconde datos; las altas quedan bloqueadas en backend y UI.

---

## 5. Diseño Técnico

### 5.1 Diagrama de arquitectura

```
[Select tipo / formulario condicional]
            |
            v
[AutoFormPage] --POST/PUT /api/autos--> [auto_handlers] --> [AutoService]
                                                              |
                                                              v
                                       [models.VehicleCapabilitiesFor]
                                                              |
                                                              v
                                              [AutoStorage] --> SQLite autos.vehicle_type

[AutoShowPage] --GET /api/autos/{id}--> ... ---> tabs filtradas por capacidad + registros
[AutoFuelLogService | AutoInspectionService | AutoServiceService | AutoClaimService]
            \-- rechazan altas cuando la capacidad no aplica (400)
```

### 5.2 Componentes

#### 5.2.1 `internal/models/vehicle_type.go` (nuevo)
- **Responsabilidad**: constantes del enum, validación y matriz de capacidades pura.
- **Interfaz**:
  ```go
  const (
      VehicleTypeCar        = "car"
      VehicleTypeMotorcycle = "motorcycle"
      VehicleTypeBicycle    = "bicycle"
      VehicleTypeEScooter   = "e_scooter"
      VehicleTypeOther      = "other"
  )
  var VehicleTypes = []string{VehicleTypeCar, VehicleTypeMotorcycle, VehicleTypeBicycle, VehicleTypeEScooter, VehicleTypeOther}

  type VehicleCapabilities struct {
      FuelLogs   bool
      Insurance  bool
      Inspection bool
      Plate      bool
  }

  func IsValidVehicleType(t string) bool
  func VehicleCapabilitiesFor(t string) VehicleCapabilities
  func DefaultVehicleIcon(t string) string
  ```
- **Dependencias**: ninguna (paquete `models`).
- **Ubicación**: `internal/models/vehicle_type.go`.

#### 5.2.2 `internal/services/auto.go`
- **Responsabilidad**: normalizar y validar `vehicle_type`, capacidades y defaults.
- `normalizeAutoVehicleType`: trim/lower; vacío → `car` en create; en update, vacío → conservar el tipo actual (requiere leer el auto).
- Validar que `fuel_type` no venga informado si `!cap.FuelLogs`.
- `icon` vacío → `DefaultVehicleIcon(vehicleType)`.
- `Delete`: pre-check de dependencias (`auto_services`, `auto_rentals`, `services.auto_id`) → `ErrAutoHasDependencies`.

#### 5.2.3 Servicios de registros
- `auto_fuel_log.go`: rechaza el **alta** si `!VehicleCapabilitiesFor(auto.VehicleType).FuelLogs`; update/delete de registros históricos siguen permitidos.
- `auto_inspection.go`: rechaza alta e «ignorar» si `!Inspection`; `Alerts` omite esos tipos.
- `auto_service.go`: rechaza asociar póliza si `!Insurance`; `ListAvailableServices` devuelve vacío.
- `auto_claim.go`: rechaza alta si `!Insurance`.
- `auto_service.go`: además de la validación, `ListAvailableServices` devuelve vacío si `!Insurance`; `AutoServiceService` recibe `*storage.AutoStorage` con `SetAutoStorage` (hoy no lo tiene) y `cmd/server/main.go` lo inyecta.
- `service.go` (`ServiceService.Create/Update`): rechaza `scope=auto` cuando el `auto_id` apunta a un tipo sin `Insurance`; `ServiceService` ya tiene `autos *storage.AutoStorage` inyectado con `SetAutoStores`.
- Mantenimiento y alquiler no cambian.

> Al cambiar la firma de `AutoService.Create/Update` se actualizan todos los call sites: `internal/api/auto_handlers.go` y los tests de `internal/services` / `internal/api`.

#### 5.2.4 API HTTP
- `autoRequest`/`Auto` agregan `vehicle_type` (`json:"vehicle_type"`).
- Errores nuevos: 400 `vehicle_type_invalid`, 400 `capability_not_applicable`, 409 `auto_has_dependencies`.
- No se agregan rutas.

#### 5.2.5 Frontend
- `constants/vehicleTypes.ts` (nuevo): `VEHICLE_TYPES`, `vehicleCapabilities(type)`, `defaultVehicleIcon(type)`.
- `types/index.ts`: `AutoVehicleType` y `Auto.vehicle_type`.
- `AutoFormPage.tsx`: `Select` de tipo, campos condicionales, error inline, ícono por tipo.
- `AutoShowPage.tsx`: subtítulo con tipo; tabs filtradas; aviso «no aplica».
- `AutosPage.tsx`: título «Vehículos», `CreateMenu` siempre visible, empty sin acción, tipo en subtítulo y búsqueda, strings i18n.
- `Sidebar.tsx`: label por `t('menu.autos')`.
- `Icons.tsx`: ícono `scooter` (nuevo) para patineta.
- `AddPolicyModal.tsx` y `ServiceFormPage.tsx`: filtran vehículos por capacidad de seguro cuando la categoría es `insurance`.

### 5.3 Modelo de datos

```sql
-- migrations/0078_add_auto_vehicle_type.up.sql
ALTER TABLE autos ADD COLUMN vehicle_type TEXT NOT NULL DEFAULT 'car'
    CHECK (vehicle_type IN ('car', 'motorcycle', 'bicycle', 'e_scooter', 'other'));
```

- **Tabla**: `autos` (sin cambios en hijas).
- **Backfill**: implícito por `DEFAULT 'car'`.
- **Rollback** (`0078_...down.sql`): `ALTER TABLE autos DROP COLUMN vehicle_type;` (SQLite ≥ 3.35; probado con el `CHECK` en la misma columna). El down pierde la clasificación por diseño y se documenta.
- **Compatibilidad**: columnas existentes intactas; sin `UNIQUE` nuevos; sin rebuild.

**Matriz de capacidades**

| Capacidad | `car` | `motorcycle` | `bicycle` | `e_scooter` | `other` |
|---|---|---|---|---|---|
| `fuel_logs` (cargas) | ✅ | ✅ | — | — | — |
| `insurance` (póliza + reclamos) | ✅ | ✅ | — | — | — |
| `inspection` (inspección mecánica) | ✅ | ✅ | — | — | — |
| `plate` (campo placa) | ✅ | ✅ | — | — | — |
| Mantenimiento, alquiler, finanzas, foto, VIN/serie | ✅ | ✅ | ✅ | ✅ | ✅ |

**Default de ícono**: `car`→`vehicle`, `motorcycle`→`moto`, `bicycle`→`bicycle`, `e_scooter`→`scooter`, `other`→`vehicle`.

### 5.4 APIs / Contratos

#### `POST /api/autos` y `PUT /api/autos/{id}`

**Request** (solo el campo nuevo):
```json
{
  "vehicle_type": "bicycle"
}
```

**Reglas**:
- Create sin `vehicle_type` → `car`.
- Update sin `vehicle_type` → conserva el actual.
- Valor fuera del enum → `400 {"error":"vehicle_type_invalid"}`.
- `fuel_type` no vacío con tipo sin combustible → `400 {"error":"capability_not_applicable"}`.

**Response 200/201** (recorte):
```json
{
  "id": 1,
  "brand": "Proveedor Demo",
  "model": "Modelo Demo",
  "year": 2024,
  "vehicle_type": "bicycle",
  "fuel_type": "",
  "vin": "DEMO-SERIAL-0001"
}
```

#### `DELETE /api/autos/{id}`

- Con pólizas/alquileres/destino de servicio → `409 {"error":"auto_has_dependencies","message":"..."}`.
- Sin dependencias → `200 {"message":"Vehículo eliminado"}`; si el ID ya no existe → `404 {"error":"not_found"}`.

#### Submódulos no aplicables
Cualquier `POST` de cargas, inspecciones, pólizas o reclamos sobre un tipo sin la capacidad devuelve `400 {"error":"capability_not_applicable"}`.

### 5.5 UI — comportamiento por tipo

| Superficie | `car` / `motorcycle` | `bicycle` / `e_scooter` / `other` |
|---|---|---|
| Formulario: `fuel_type` | Visible y obligatorio | Oculto, se envía `""` |
| Formulario: motor/chasis/placa | Visibles (opcionales) | Ocultos (valores previos se conservan) |
| Formulario: VIN | Etiqueta «VIN» | Etiqueta «Número de serie» |
| Ícono | `vehicle` / `moto` por defecto | `bicycle` / `scooter` / `vehicle` por defecto |
| Tab Combustible | Visible (eléctrico muestra su vacío actual) | Oculto salvo cargas previas |
| Tab Inspecciones | Visible | Oculto salvo inspecciones previas |
| Tab Seguros + Reclamos | Visible | Oculto salvo pólizas/reclamos previos |
| Tabs Finanzas / Alquileres / Mantenimientos | Visible | Visible |
| Alertas de seguro | Sí | No |
| Alertas de inspección | Sí | No |
| Buscador del listado | Incluye tipo | Incluye tipo |

**Conservación de datos al cambiar tipo**: los campos ocultos (motor, chasis, placa, VIN) conservan su valor y se siguen enviando al guardar; solo `fuel_type` se limpia porque el backend lo rechaza para tipos sin combustible. Los registros históricos se muestran si existen.

### 5.6 Claves i18n

Editar **solo** `frontend/public/i18n/{es,en}.json` (`UI-I18N`). Claves nuevas o modificadas:

| Clave | es | en |
|---|---|---|
| `menu.autos` (nueva) | Vehículos | Vehicles |
| `autos.title` | Vehículos | Vehicles |
| `autos.create` | Nuevo vehículo | New vehicle |
| `autos.edit` | Editar vehículo | Edit vehicle |
| `autos.form_title_create` | Crear vehículo | Create vehicle |
| `autos.form_title_edit` | Editar vehículo | Edit vehicle |
| `autos.created` | Vehículo creado | Vehicle created |
| `autos.updated` | Vehículo actualizado | Vehicle updated |
| `autos.empty_title` (nueva) | No hay vehículos | No vehicles |
| `autos.empty_hint` (nueva) | Registrá tu primer vehículo para comenzar. | Register your first vehicle to get started. |
| `autos.type` (nueva) | Tipo de vehículo | Vehicle type |
| `autos.type_placeholder` (nueva) | Seleccioná el tipo de vehículo | Select the vehicle type |
| `autos.type_required` (nueva) | Seleccioná el tipo de vehículo | Select the vehicle type |
| `autos.type_hint` (nueva) | Automóvil incluye autos, camionetas y camiones livianos. | Car includes cars, pickups and light trucks. |
| `autos.types.car` (nueva) | Automóvil | Car |
| `autos.types.motorcycle` (nueva) | Motocicleta | Motorcycle |
| `autos.types.bicycle` (nueva) | Bicicleta | Bicycle |
| `autos.types.e_scooter` (nueva) | Patineta eléctrica | Electric scooter |
| `autos.types.other` (nueva) | Otro | Other |
| `autos.serial` (nueva) | Número de serie | Serial number |
| `autos.serial_placeholder` (nueva) | Ej: SN-DEMO-0001 | E.g. SN-DEMO-0001 |
| `autos.icons.bicycle` (nueva) | Bicicleta | Bicycle |
| `autos.icons.scooter` (nueva) | Patineta | Scooter |
| `autos.not_applicable` (nueva) | No aplica para este tipo de vehículo. | Not applicable for this vehicle type. |
| `autos.not_applicable_history` (nueva) | Se muestran los registros existentes; no se pueden crear nuevos. | Existing records are shown; new ones cannot be created. |
| `autos.delete_title` (nueva) | Eliminar vehículo | Delete vehicle |
| `autos.delete_subtitle` (nueva) | ¿Eliminar «{name}»? | Delete "{name}"? |
| `autos.delete_dependencies` (nueva) | El vehículo tiene pólizas o alquileres asociados. Eliminá esos registros antes de borrarlo. | The vehicle has policies or rentals. Remove them before deleting it. |

Los textos de error de backend siguen en español, como el resto de los handlers existentes.

### 5.7 Dependencias

- **Internas**: `internal/models`, `internal/services`, `internal/storage`, `internal/api`, `internal/mcp`, frontend.
- **Externas**: ninguna nueva.

---

## 6. Impacto en tools MCP

> Obligatorio (`DELIV-MCP-IMPACT`). Analizado con `./scripts/check-mcp-impact.sh --files <archivos previstos>` y validado por subagente (`DELIV-MCP-IMPACT-SUBAGENT`).

### 6.1 Veredicto

**Sí hay impacto MCP.** El cambio toca `internal/models/`, `migrations/` e `internal/mcp/api/`, declarados en `shared.affects_all`, por lo que el analizador marca **todas las tools** del manifiesto. Funcionalmente cambian cuatro tools de `autos` (tres existentes y una nueva), y cambian de comportamiento las tools de submódulos de vehículo que ahora validan capacidades.

### 6.2 Tools con impacto funcional

| Tool | ¿Afectada? | Motivo / ruta de dependencia | Contrato |
|---|---|---|---|
| `autos_create` | **Sí — cambia** | `internal/mcp/tools/autos/create.go` → `POST /api/autos` → `AutoService.Create` → `AutoStorage.Create` → `autos.vehicle_type` | **Cambia**: input opcional `vehicle_type` (default `car`), descripción; `icon` default por tipo |
| `autos_update` | **Sí — cambia** | `internal/mcp/tools/autos/update.go` → `GET/PUT /api/autos/{id}` → `AutoService.Update` | **Cambia**: input opcional `vehicle_type`; si se omite, conserva el actual |
| `autos_list` | **Sí — cambia la salida** | `internal/mcp/tools/autos/list.go` → `GET /api/autos` → `AutoStorage.List` | **Cambia**: la salida agrega `vehicle_type`; `contracts.json` no captura `output_schema`, así que el golden solo cambia si se toca la descripción; la documentación sí se actualiza |
| `autos_delete` | **Sí — nueva** | `internal/mcp/tools/autos/delete.go` → `GET /api/autos/{id}` (preview) + `DELETE /api/autos/{id}` → `AutoService.Delete` | **Nueva**: `auto_id`, `dry_run` default true; 409 con dependencias |
| `autos_inspection_alerts` | **Sí — comportamiento** | `internal/api/auto_inspection_handlers.go` → `AutoInspectionService.Alerts` | Sin cambio de schema: deja de devolver alertas de tipos sin inspección |
| `autos_inspection_register`, `auto_inspections_ignore` | **Sí — comportamiento** | `AutoInspectionService` valida capacidad | Sin cambio de schema: 400 `capability_not_applicable` |
| `autos_insurance_register` | **Sí — comportamiento** | `AutoServiceService.Create` valida capacidad | Sin cambio de schema: 400 |
| `auto_claims_create` | **Sí — comportamiento** | `AutoClaimService.Create` valida capacidad | Sin cambio de schema: 400 |
| `services_create`, `services_update` | **Sí — comportamiento** | `ServiceService` rechaza `scope=auto` sobre un vehículo sin seguro | Sin cambio de schema: 400 `capability_not_applicable` |
| `auto_fuel_logs_create` | **Sí — comportamiento** | `AutoFuelLogService` valida capacidad en el alta | Sin cambio de schema: 400 (`electric` conserva su error actual) |
| `autos_delete` (preview) | **Sí — comportamiento** | `dry_run=true` devuelve el vehículo y advierte que el borrado arrastra mantenimientos, inspecciones, cargas y reclamos | Sin cambio de schema |
| `autos_maintenance_register`, `auto_rentals_*`, `autos_finance_summary`, `auto_maintenances_*` | No funcional | Mantenimiento, alquiler y finanzas aplican a todos los tipos | Sin cambios |
| `auto_fuel_logs_list/update/delete`, `auto_inspections_list/update/delete`, `auto_claims_update/delete` | No funcional | Solo se bloquean las altas; los registros históricos se pueden leer, editar y borrar | Sin cambios |
| `alerts_list` | No | Lee el catálogo de alertas (`GET /api/alerts`), no las alertas de seguros; el filtro por tipo ocurre en el email/Telegram y no tiene tool | Sin cambios |
| Resto del catálogo | No | Solo aparecen por `shared.affects_all` (`internal/models/`, `internal/mcp/api/`, `migrations/`) | Sin cambios |

### 6.3 Tools nombradas por el gate (todas las del manifiesto)

`alerts_list`, `auto_claim_event_attachment_add`, `auto_claim_event_attachment_delete`, `auto_claim_event_attachment_list`, `auto_claim_events_create`, `auto_claim_events_delete`, `auto_claim_events_get`, `auto_claim_events_list`, `auto_claim_events_update`, `auto_claims_create`, `auto_claims_delete`, `auto_claims_get`, `auto_claims_list`, `auto_claims_update`, `auto_fuel_logs_create`, `auto_fuel_logs_delete`, `auto_fuel_logs_list`, `auto_fuel_logs_update`, `auto_inspections_delete`, `auto_inspections_ignore`, `auto_inspections_list`, `auto_inspections_update`, `auto_maintenances_delete`, `auto_maintenances_get`, `auto_maintenances_list`, `auto_maintenances_update`, `automation_accounts_list`, `automation_runs_list`, `auto_rentals_create`, `auto_rentals_delete`, `auto_rentals_list`, `auto_rentals_update`, `autos_create`, `autos_delete`, `autos_finance_summary`, `autos_inspection_alerts`, `autos_inspection_register`, `autos_insurance_register`, `autos_list`, `autos_maintenance_register`, `autos_update`, `bank_accounts_create`, `bank_accounts_search`, `bank_accounts_update`, `banks_create`, `bills_by_month`, `bills_generate`, `bills_list`, `bills_pay`, `bills_projection`, `bills_summary`, `budget_accounts_list`, `budget_categories_list`, `budget_month_view`, `budget_transactions_create`, `budget_transactions_delete`, `budget_transactions_get`, `budget_transactions_list`, `budget_transactions_update`, `credit_cards_create`, `credit_cards_search`, `credit_card_statements_get`, `credit_card_statements_list`, `credit_cards_update`, `debt_bills_list`, `debt_bills_pay`, `debt_bills_payment_date_update`, `debt_bills_payment_reference_update`, `entities_search`, `home_device_create`, `home_device_delete`, `home_device_get`, `home_device_list`, `home_device_status`, `home_device_type_create`, `home_device_type_list`, `home_device_update`, `home_maintenance_create`, `home_maintenance_get`, `home_maintenance_item_delete`, `home_maintenance_item_move`, `home_maintenance_item_update`, `home_maintenance_labor_register`, `home_maintenance_list`, `home_maintenance_supplies_register`, `home_maintenance_update`, `homes_create`, `homes_delete`, `homes_get`, `homes_update`, `home_work_request_attachment_add`, `home_work_request_attachment_delete`, `home_work_request_attachment_list`, `home_work_request_attachment_upload_link`, `home_work_request_convert`, `home_work_request_create`, `home_work_request_get`, `home_work_request_list`, `home_work_request_status`, `home_work_request_update`, `institutions_create`, `institutions_delete`, `institutions_update`, `pension_catalogs_list`, `pension_finance_summary`, `pension_month_summary`, `pension_records_create`, `pension_records_delete`, `pension_records_get`, `pension_records_list`, `pension_records_pay`, `pension_records_update`, `rental_home_status`, `rental_lease_get`, `rental_leases_list`, `rental_portfolio_summary`, `residential_expenses_create`, `residential_expenses_delete`, `residential_expenses_get`, `residential_expenses_list`, `residential_expenses_update`, `residentials_create`, `residentials_delete`, `residentials_get`, `residentials_list`, `residentials_update`, `services_create`, `services_delete`, `services_get`, `services_update`, `settings_status`.

### 6.4 Cobertura CRUD

`DELIV-MCP-CRUD`: la migración altera `autos`, por lo que la entidad deja de ser `support` y pasa a `crud`. Se agrega `autos_delete`; `autos_list` cubre read y list (acepta `auto_id`).

| Entidad | Create | Read / List | Update | Delete |
|---|---|---|---|---|
| `autos` | `autos_create` | `autos_list` | `autos_update` | `autos_delete` |
| `auto_fuel_logs` | `auto_fuel_logs_create` | `auto_fuel_logs_list` | `auto_fuel_logs_update` | `auto_fuel_logs_delete` |
| `auto_inspections` | `autos_inspection_register` | `auto_inspections_list` | `auto_inspections_update` | `auto_inspections_delete` |
| `auto_maintenances` | `autos_maintenance_register` | `auto_maintenances_list` | `auto_maintenances_update` | `auto_maintenances_delete` |
| `auto_rentals` | `auto_rentals_create` | `auto_rentals_list` | `auto_rentals_update` | `auto_rentals_delete` |
| `auto_claims` | `auto_claims_create` | `auto_claims_get` | `auto_claims_update` | `auto_claims_delete` |

Migración por entidad: `autos` → `0078_add_auto_vehicle_type` (además de las ya declaradas `0067`, `0070`). Las tablas hijas no cambian.

### 6.5 Manifiesto, contrato y documentación

- **Manifest** (`docs/mcp/tools/impact.json`): agregar `autos_delete` (`entrypoint` `internal/mcp/tools/autos/delete.go`, endpoints `GET /api/autos/{id}` y `DELETE /api/autos/{id}`, tests); ampliar `autos_create`, `autos_update`, `autos_list` con `internal/models/vehicle_type.go` y `migrations/0078_...`; ampliar `autos_inspection_alerts`, `auto_fuel_logs_create/update`, `auto_inspections_ignore`, `autos_inspection_register`, `autos_insurance_register`, `auto_claims_create` con las dependencias que validan capacidad.
- **Contrato** (`docs/mcp/tools/contracts.json`): regenerar con `go test ./internal/mcp/tools/all -run TestToolContracts -update-contracts` y revisar el diff de `autos_create`, `autos_update` (input nuevo) y `autos_delete` (nueva). `autos_list` cambia su salida pero el golden no captura `output_schema`, así que no se regenera salvo que se cambie su descripción. Las tools hijas no cambian de schema.
- **Documentación**: `docs/mcp/tools/autos.md` (agregar `autos_delete`; documentar `vehicle_type`, defaults, matriz y errores `capability_not_applicable` / `auto_has_dependencies`), `docs/mcp/README.md` y `docs/mcp/tools/README.md` (contadores 130 → 131 tools y 75 → 76 de escritura, tablas de tools) y `docs/mcp/tools/impact.md` (narrativa y contadores). La redacción se delega a un subagente (`DELIV-MCP-DOCS-SUBAGENT`).
- **`crud-coverage.json`**: `autos` → `kind: "crud"`, operaciones de la tabla 6.4, `specs` incluye `SPEC-191`, `migrations` incluye `0078_...` (`.up` y `.down`).
- **Wiring y fakes**: `AutoServiceService.SetAutoStorage` en `cmd/server/main.go`; `internal/mcp/tools/autos/tools_test.go` (fake de `AutosAPI`) y `internal/api/mcp_backend_contract_test.go` (caso de delete/409).

**Validación subagente**: `explore` — sesión `ses_d991244ecffelLza1oRSFrz97T` — veredicto: sí hay impacto MCP; `autos_create`, `autos_update` y `autos_list` cambian de contrato y se agrega `autos_delete`; `autos` debe pasar a `crud` porque la migración altera la tabla; las tools de submódulos cambian solo de comportamiento; el borrado debe responder 409 `auto_has_dependencies` (no cascada); `services_create`/`services_update` deben validar la capacidad de seguro para no puentear la regla.

---

## 7. Criterios de Aceptación

### 7.1 Datos y migración

- [ ] **CA-DATA-MIGRATION**: `migrations/0078_add_auto_vehicle_type.{up,down}.sql` aplican y revierten en una DB limpia; `PRAGMA integrity_check` = `ok`; el down elimina la columna.
- [ ] **CA-DATA-COMPAT**: sobre copia de producción, los 4 vehículos existentes quedan con `vehicle_type='car'`, sin cambios en columnas previas ni en tablas hijas; `PRAGMA integrity_check` = `ok`.
- [ ] **CA-DATA-PRODCOPY**: la copia se genera con `.backup` en `/tmp`, es de solo lectura y se elimina al terminar; la spec no incluye valores reales.

### 7.2 Backend y API

- [ ] **CA-API-CREATE-DEFAULT**: `POST /api/autos` sin `vehicle_type` devuelve 201 con `vehicle_type="car"`.
- [ ] **CA-API-CREATE-TYPE**: `POST /api/autos` con `vehicle_type="bicycle"` y sin `fuel_type` devuelve 201.
- [ ] **CA-API-INVALID**: `vehicle_type="plane"` devuelve 400 `vehicle_type_invalid`.
- [ ] **CA-API-FUEL-INVALID**: `vehicle_type="bicycle"` con `fuel_type="gasoline"` devuelve 400 `capability_not_applicable`.
- [ ] **CA-API-UPDATE-PRESERVE**: `PUT` sin `vehicle_type` sobre una bici conserva `bicycle`; con `"motorcycle"` cambia el tipo.
- [ ] **CA-API-TYPE-CHANGE**: cambiar un auto con pólizas/inspecciones/cargas a `bicycle` no borra esos registros y las pestañas siguen mostrándolos con el aviso de «no aplica».
- [ ] **CA-API-LIST**: `GET /api/autos` y `GET /api/autos/{id}` incluyen `vehicle_type`.
- [ ] **CA-API-DELETE**: `DELETE` de una bici sin dependencias devuelve 200; de un auto con póliza o alquiler devuelve 409 `auto_has_dependencies` (nunca 500).
- [ ] **CA-CAP-BACKEND**: **altas** de cargas, inspecciones (alta/ignorar), póliza y reclamo sobre `bicycle`/`e_scooter`/`other` devuelven 400 `capability_not_applicable`; mantenimiento y alquiler devuelven 201; editar/eliminar un registro histórico sigue permitido.
- [ ] **CA-CAP-SERVICE**: `POST/PUT /api/services` con `scope=auto` sobre una bici devuelve 400 `capability_not_applicable`; un servicio existente de una bici se sigue leyendo sin cambios.
- [ ] **CA-ALERT-INSURANCE**: las alertas de email/Telegram no incluyen tipos sin seguro; `ListWithoutInsurance` y `ListWithExpiredInsurance` filtran por tipo. `alerts_list` (catálogo de alertas) no cambia.
- [ ] **CA-ALERT-INSPECTION**: `GET /api/autos/inspection-alerts` no devuelve los tipos sin inspección.

### 7.3 UI

- [ ] **CA-UI-FORM-TYPE**: el alta exige tipo con error inline; la edición lo muestra preseleccionado; usa `Select` (`CA-UI-SELECT`).
- [ ] **CA-UI-FORM-CONDITIONAL**: `car`/`motorcycle` muestran combustible (obligatorio), motor, chasis, VIN y placa; `bicycle`/`e_scooter`/`other` los ocultan y rotulan el VIN como «Número de serie».
- [ ] **CA-UI-FORM-PRESERVE**: al cambiar de tipo y guardar, motor/chasis/placa/VIN previos no se borran; `fuel_type` queda vacío en tipos sin combustible.
- [ ] **CA-UI-LIST**: el listado dice «Vehículos», usa `CreateMenu` en el header, el estado vacío no tiene botón directo, y el subtítulo/buscador incluyen el tipo.
- [ ] **CA-UI-DETAIL-TYPE**: el detalle muestra el tipo en el subtítulo y oculta las líneas de combustible/motor/chasis/placa vacías.
- [ ] **CA-UI-CREATE-MENU**: no queda ningún botón directo «Crear»/«+» en el listado ni en el estado vacío.
- [ ] **CA-UI-TABS**: las tabs respetan la matriz; con registros previos se muestran con aviso y sin altas; un `?tab=` no visible cae a `finanzas`; se usa `components/Tabs.tsx`.
- [ ] **CA-UI-INSURANCE-PICKER**: `AddPolicyModal` y el formulario de servicio de seguro no ofrecen bicis/patinetas; en edición se conserva el vehículo ya asociado.
- [ ] **CA-UI-TOKENS**: los controles nuevos usan tokens del tema, sin colores hardcodeados.
- [ ] **CA-UI-DARKMODE**: formulario, subtítulo con tipo y aviso «no aplica» son legibles en darkmode.
- [ ] **CA-UI-EDIT-LABEL**: las acciones de edición siguen rotuladas con `app.edit`.
- [ ] **CA-UI-I18N**: toda clave nueva existe en `es.json` y `en.json`; no se edita `public/i18n/`; los strings hardcodeados del listado que toca la spec pasan a i18n.
- [ ] **CA-UX-FEEDBACK**: el error de tipo y de combustible se muestra junto al campo, no solo como toast.
- [ ] **CA-ARCH-LAYERS**: la matriz es pura en `models`; SQL solo en `storage`; los handlers solo traducen errores.

### 7.4 MCP

- [ ] **CA-MCP-CREATE**: `autos_create` acepta `vehicle_type` opcional (default `car`), valida el enum y usa el ícono default del tipo.
- [ ] **CA-MCP-UPDATE**: `autos_update` acepta `vehicle_type` opcional; si falta, conserva el actual.
- [ ] **CA-MCP-LIST**: la salida de `autos_list` incluye `vehicle_type`.
- [ ] **CA-MCP-DELETE**: `autos_delete` con `dry_run=true` no escribe y advierte qué historial se arrastra; con `P40LA_MCP_ALLOW_WRITES=false` devuelve `writes_disabled`; con dependencias devuelve el error 409; un segundo delete devuelve `not_found`.
- [ ] **CA-MCP-CONTRACT**: `contracts.json` se regenera **solo** para `autos_create`, `autos_update` y `autos_delete` (o `autos_list` si se toca su descripción); ninguna tool ajena cambia; `TestToolContracts` y `TestMCPBackendContract` verdes.
- [ ] **CA-MCP-DOCS**: `docs/mcp/tools/autos.md` documenta el campo nuevo, la matriz, `autos_delete` y los errores; redactado por subagente.
- [ ] **CA-MCP-CRUD**: `crud-coverage.json` declara `autos` como `crud` con las cinco operaciones y la migración `0078`; `./scripts/check-mcp-crud-coverage.sh --staged` pasa.
- [ ] **CA-MCP-IMPACT**: `./scripts/check-mcp-impact.sh --staged --gate` pasa; esta sección nombra todas las tools del gate y registra la validación subagente.

### 7.5 Testing y proceso

- [ ] **CA-TEST-LOCAL**: `go build ./...`, `go test ./...`, `cd frontend && npm test && npm run check:ui && npm run check:i18n && npm run check:numbers && npm run build` pasan.
- [ ] **CA-TEST-SERVER**: QA levanta el server en puerto aislado, autentica con `scripts/create-test-user.sh` y valida con datos sintéticos.
- [ ] **CA-SEC-SYNTHETIC**: tests y ejemplos usan datos `demo-*`; sin PII ni valores reales.
- [ ] **CA-SEC-COMMIT**: `git diff --cached` sin PII, secretos, DBs ni exports.
- [ ] **CA-DELIV-WORKTREE**: commits `SPEC-191: ...` en `feature/SPEC-191`; `main` intacto.
- [ ] **CA-NF-001**: sin dependencias nuevas ni cambios de memoria/tiempo medibles en el iHost.

---

## 8. Plan de Implementación

### 8.1 Fases

| Fase | Descripción | Estimación | Dependencias |
|---|---|---|---|
| 1 | Migración, `vehicle_type.go`, modelo/storage, validaciones de `AutoService` y capacidades en servicios de registros, alertas | 1.5 días | Ninguna |
| 2 | API HTTP (campo, errores 400/409), tests de handlers | 0.5 días | Fase 1 |
| 3 | MCP: `autos_create/update/list/delete`, DTO, manifiesto, contrato, `crud-coverage`, docs (subagente) | 1 día | Fase 2 |
| 4 | Frontend: constantes, formulario, listado, detalle, selectores de póliza, i18n, ícono `scooter`, tests | 1.5 días | Fase 2 |
| 5 | Validación contra copia de producción, QA manual, checklist y handoff a QA | 0.5 días | Fases 3-4 |

### 8.2 Milestones

1. **MVP**: tipo persistido, formulario condicional, tabs filtradas, validaciones de backend y MCP actualizado.
2. **V1.0**: alertas filtradas, selectores de póliza, `autos_delete` con 409, docs MCP completas y tests de contrato.

### 8.3 Archivos de prueba a extender

- Go: `internal/services/auto_test.go`, `auto_fuel_log_test.go`, `auto_records_test.go`, `auto_claim_test.go`, `auto_rental_test.go`, `alert_scheduler_test.go`, `telegram_alerts_test.go`; `internal/api/auto_handlers_test.go`, `auto_records_test.go`, `auto_claim_handlers_test.go`, `auto_fuel_log_handlers_test.go`, `auto_service_handlers_test.go`, `mcp_backend_contract_test.go`; `internal/mcp/tools/autos/tools_test.go`, `fuel_test.go`, `claims_test.go`, `maintenance_crud_test.go`, `internal/mcp/tools/all/contract_test.go`.
- Frontend: nuevo `frontend/tests/vehicleTypes.test.ts` (matriz y subtítulo) y ajustes en `frontend/tests/auto.test.ts` si cambia `autoSubtitle`.

---

## 9. Riesgos y Mitigaciones

| Riesgo | Probabilidad | Impacto | Mitigación |
|---|---|---|---|
| Clasificar como `car` un registro que era moto | Media | Bajo | ADR-004: capacidades idénticas; el usuario lo corrige en Editar; documentado en el release |
| Drift entre la matriz Go y la réplica TS | Media | Medio | Tests en ambos lados con la misma tabla esperada; comentario cruzado en los archivos |
| Ocultar datos históricos al cambiar el tipo | Baja | Alto | REQ-008/REQ-010: tabs con registros siguen visibles; nunca se borran datos |
| `autos_delete` falla por FKs sin cascada | Media | Medio | REQ-012: pre-check y 409 `auto_has_dependencies`; test dedicado |
| El gate MCP marca todas las tools por rutas compartidas | Alta | Bajo | Sección 6.3 nombra todas las tools; contrato se regenera solo para las cuatro de `autos` |
| Clientes MCP viejos crean autos sin tipo | Baja | Bajo | Default `car`; el update sin campo conserva el tipo |
| Regenerar el golden sin justificar | Baja | Medio | Diff revisado; solo cuatro tools; declarado en `## Impacto` |
| i18n desincronizado | Baja | Bajo | `check:i18n` en build y hook; paridad es/en |
| Confusión «Autos» vs «Vehículos» | Media | Bajo | Alias documentado en ADR-002 y en la doc MCP |

---

## 10. Notas y Referencias

- Reglas: `docs/rules/00-index.md`, `10-architecture.md`, `20-ui.md`, `30-ux.md`, `40-data.md`, `50-security.md`, `60-testing.md`, `70-delivery.md`.
- Precedentes: SPEC-118 (colores canónicos), SPEC-124/SPEC-169 (inspecciones e «ignorar»), SPEC-167 (pólizas y servicios), SPEC-175 (`fuel_type` y cargas), SPEC-180 (`homes` pasa de `support` a `crud` al modificar la tabla), SPEC-187 (reclamos).
- Fuentes externas: [schema.org/Vehicle](https://schema.org/Vehicle), [OpenStreetMap vehicle=*](https://wiki.openstreetmap.org/wiki/Key:vehicle), [Drivvo](https://www.drivvo.com/en/), [Ley 431 — Art. 3](https://leyesdenicaragua.com/codigos/transito/articulo-3), [Art. 63](https://leyesdenicaragua.com/codigos/transito/articulo-63), [Art. 127](https://leyesdenicaragua.com/codigos/transito/articulo-127), [SQLite ALTER TABLE](https://sqlite.org/lang_altertable.html).
- Documentación MCP: `docs/mcp/tools/autos.md`, `docs/mcp/tools/impact.json`, `docs/mcp/tools/contracts.json`, `docs/mcp/tools/crud-coverage.json`.
- Relacionadas: AGE-138 (esta spec), AGE-93 (pipeline padre).

---

## 11. Historial de Cambios

| Fecha | Autor | Descripción |
|-------|-------|-------------|
| 2026-12-11 | Arquitecto de Specs (Paperclip) | Creación inicial: investigación de código, copia de producción, taxonomía, matriz y diseño técnico |
| 2026-12-11 | Arquitecto de Specs (Paperclip) | Spec completa con validación MCP de subagente; estado `pending_execution` |
| 2026-12-11 | Developer (Paperclip) | Implementación completa en `feature/SPEC-191`: migración 0078, matriz de capacidades, validaciones backend, UI condicional, `autos_delete` y docs MCP; estado `in_progress` |
| 2026-12-11 | QA (Paperclip) | QA PASS 41/41 criterios verificados; recomendado continuar a Security |
| 2026-12-11 | Security (Paperclip) | Auditoría APROBADA sin hallazgos bloqueantes (H-1 a H-5 observaciones bajas/informativas) |
| 2026-12-11 | DevOps (Paperclip) | Spec preparada para release; estado `pending_release` |
| 2026-12-11 | DevOps (Paperclip) | Merge `10739f30` a `main`; app `v0.5.45` (workflow `48884652779`) y MCP `mcp-v0.6.19` (workflow `48884656554`) multi-arch; bump `624967da`; estado `released` |
