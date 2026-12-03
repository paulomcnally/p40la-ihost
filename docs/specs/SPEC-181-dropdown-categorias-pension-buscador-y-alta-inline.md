---
title: "Buscador y alta rápida de categorías en el dropdown de registros de pensión"
id: "SPEC-181"
status: "released"
author: "opencode"
created: "2026-12-02"
updated: "2026-12-02"
release: "2026-12-02 — merge 3daa5f13 en main; sin tag ni release.sh por instrucción del usuario"
github_issue: 183
---

# Buscador y alta rápida de categorías en el dropdown de registros de pensión

**ID**: SPEC-181<br>
**Estado**: released<br>
**Autor**: opencode<br>
**Creado**: 2026-12-02<br>
**Actualizado**: 2026-12-02<br>
**Release**: 2026-12-02 — merge `3daa5f13` en `main`; sin tag, bump ni `release.sh` por instrucción del usuario (precedente SPEC-171)<br>

---

## 1. Resumen Ejecutivo

En `/pension/registros?year=2026&month=11`, los dropdowns de **categoría** del alta manual y de la edición inline listan todas las categorías sin buscador. Con muchas categorías, encontrar una obliga a recorrer la lista completa; y si la categoría que se necesita no existe, el usuario debe abandonar la página, ir a Pensión → Categorías, crearla y volver a cargar el mes.

Esta spec hace que ambos dropdowns sean **buscables** (filtrado sin distinguir mayúsculas ni acentos, con **autofocus** en el input del buscador al abrirse) e incorpora la opción canónica **«Agregar»** al final de la lista. Elegirla abre un **modal dentro de la misma página** para crear la categoría (nombre, reparto 50/100 y moneda), la crea con el endpoint existente `POST /api/pension-categories`, recarga el catálogo y la deja **seleccionada** en el campo desde el que se abrió, sin navegar.

El cambio es **solo frontend**: no toca backend, esquema, migraciones, permisos ni tools MCP. Reutiliza el componente `Select` (que ya implementa búsqueda y autofocus) y la API HTTP existente; el impacto en el iHost es nulo (sin dependencias nuevas, sin estado persistente y sin requests adicionales más allá de `GET /api/currencies` al abrir el modal).

---

## 2. Cumplimiento de reglas

Reglas del proyecto aplicables (índice: `docs/rules/00-index.md`). Las reglas no se copian: se citan por ID. La spec toca **frontend, UI, UX e i18n**; no toca backend, DB, migraciones ni MCP.

| Regla | Cómo la cumple la spec | Criterio |
|---|---|---|
| `ARCH-STACK` | React + Tailwind + Vite existentes; sin dependencias nuevas ni Node en runtime | `CA-ARCH-STACK` |
| `ARCH-FOLDERS` | Componente nuevo en `frontend/src/components/pension/`; página y `Select` en sus rutas actuales | `CA-ARCH-FOLDERS` |
| `ARCH-LAYERS` | Solo frontend: página → `api.pensionCategories.create` → endpoint existente. No se agrega lógica de negocio en el cliente más allá de la selección post-alta | `CA-ARCH-LAYERS` |
| `ARCH-MODULES` | **N/A**: no se crea módulo ni se migra código legacy | — |
| `ARCH-MCP-TOOLS-MAP` | **N/A**: no se agregan ni renombran tools MCP | — |
| `ARCH-GO` | **N/A**: no se escribe Go | — |
| `ARCH-IHOST` | Sin dependencias nuevas, sin caché ni estado persistente; un request extra (`GET /api/currencies`) solo al abrir el modal | `CA-ARCH-IHOST` |
| `ARCH-CONFIG` | **N/A**: no cambia `AGENTS.md`, `opencode.json` ni reglas | — |
| `UI-SELECT` | Ambos dropdowns de categoría usan `frontend/src/components/Select.tsx` con `searchable`; no hay `<select>` nativo | `CA-UI-SELECT` |
| `UI-SELECT-ADD` | La opción se crea con `addOption(t('app.add'))`, muestra el ícono `plus` y va al final de la lista | `CA-UI-SELECT-ADD` |
| `UI-NUMBER-INPUT` | **N/A**: el modal no tiene campos numéricos (el reparto es un `Select` de 50/100) | — |
| `UI-PHONE-INPUT` | **N/A**: no hay teléfonos | — |
| `UI-INPUT-TOKENS` | Nombre y botones usan `bg-card`, `text-text`, `text-text-secondary`, `border-border`; sin colores hardcodeados | `CA-UI-INPUT-TOKENS` |
| `UI-DARKMODE` | Modal y dropdown verificados en light y darkmode antes de `pending_release` | `CA-UI-DARKMODE` |
| `UI-TOGGLE` | **N/A**: el alta rápida fija `auto_generate: false`; no hay booleanos en el formulario | — |
| `UI-LIST-PATTERN` | **N/A**: no se modifica el listado de registros | — |
| `UI-CREATE-MENU` | El alta de categoría vive dentro del dropdown (`app.add`), no es un botón de alta del header; el `CreateMenu` de registros no cambia | `CA-UI-CREATE-MENU` |
| `UI-EDIT-LABEL` | **N/A**: no se agregan acciones de edición; la edición inline ya existe y usa `app.edit` | — |
| `UI-TABS` | **N/A**: no se usan tabs | — |
| `UI-I18N` | **No se agregan claves**: se reutilizan `app.add`, `app.search`, `categorias.new`, `categorias.name`, `categorias.created`, `categorias.save_error`, `pensionImport.share*`, `pensionImport.currency`, `app.*`; se verifica paridad es/en con `check:i18n` | `CA-UI-I18N` |
| `UI-STYLE` | Modal con `rounded-ios`, `shadow-ios-lg`, `min-h-[44px]` en controles | `CA-UI-STYLE` |
| `UI-GUARDRAIL` | `npm run check:ui` verde; no se introducen `<select>` ni checkboxes nativos | `CA-UI-GUARDRAIL` |
| `UX-BACK` | **N/A**: no se agregan rutas ni páginas de detalle | — |
| `UX-MODAL` | El modal no cierra por click fuera; tiene X y Cancelar siempre visibles; overlay bloqueante; `z-[60]` y los `Select` internos `z-[90]` | `CA-UX-MODAL` |
| `UX-MODAL-CONFIRM` | **N/A**: no es un modal de confirmación por palabra | — |
| `UX-DETAIL-ACTIONS` | **N/A**: no hay página de detalle | — |
| `UX-DETAIL-READONLY` | **N/A**: no hay página de detalle | — |
| `UX-PREREQ` | Se mantiene el prerrequisito **hijo** (sin hijos se redirige a Pensión → Hijos). La categoría deja de ser un prerrequisito bloqueante: se puede crear desde el propio dropdown (REQ-008) | `CA-UX-PREREQ` |
| `UX-EMPTY` | Si el buscador no encuentra coincidencias se muestra «Sin resultados» y la opción «Agregar» sigue visible | `CA-UX-EMPTY` |
| `UX-LOADING` | El botón Crear se deshabilita y muestra `app.saving` mientras el POST está en curso; el modal no se cierra | `CA-UX-LOADING` |
| `UX-FEEDBACK` | Toast `categorias.created` al crear, `categorias.save_error` ante error (el modal queda abierto con los datos); el nombre vacío se bloquea junto al campo | `CA-UX-FEEDBACK` |
| `UX-FORMS` | Una acción primaria (Crear) y una secundaria (Cancelar); nombre obligatorio marcado; sin cierre por overlay | `CA-UX-FORMS` |
| `DATA-SQLITE` | **N/A**: no se modifica SQLite | — |
| `DATA-MIGRATIONS` | **N/A**: no hay migraciones | — |
| `DATA-NO-DROP` | **N/A**: no se ejecuta nada sobre `data/app.db` | — |
| `DATA-PRODCOPY` | **N/A**: el resultado no depende del contenido de producción; el dato nuevo es creado por el usuario en su propia DB durante la prueba | `CA-DATA-PRODCOPY` |
| `DATA-PROTECTED-SCHEMA` | **N/A**: no se tocan `debts` ni `debt_bills` | — |
| `DATA-PROD-WRITE` | **N/A**: la spec no ejecuta escrituras directas sobre la DB; la creación usa la UI/API y la decide el usuario | — |
| `DATA-SSH` | **N/A**: no se accede al iHost | — |
| `SEC-NO-PII` | Ejemplos y pruebas con categorías sintéticas (`Categoría Demo`, `demo-category-001`); no se commitean datos reales | `CA-SEC-NO-PII` |
| `SEC-SYNTHETIC` | Categorías de ejemplo `Categoría Demo` / `Demo Category`, montos ficticios | `CA-SEC-SYNTHETIC` |
| `SEC-PRODCOPY` | **N/A**: no se generan copias de producción | — |
| `SEC-COMMIT` | `git diff --cached` revisado: solo `.tsx`/`.ts` y la spec; sin PII, DBs, PDFs ni exports | `CA-SEC-COMMIT` |
| `SEC-HOOKS` | Hooks instalados (`./scripts/install-hooks.sh`); sin `--no-verify` | `CA-SEC-HOOKS` |
| `SEC-INCIDENT` | **N/A**: no se prevé incidente; si ocurre, se aplica el protocolo | — |
| `SEC-LOGS` | No se agregan logs con nombres o montos; los errores se muestran por toast | `CA-SEC-LOGS` |
| `TEST-LOCAL` | `npm run check:ui`, `check:i18n`, `check:numbers`, `npm run build`, `go build ./...` y `go test ./...` antes del commit | `CA-TEST-LOCAL` |
| `TEST-MCP-CONTRACT` | `go test ./internal/mcp/...` y `go test ./internal/api -run TestMCPBackendContract` verdes (los exige el gate aunque no cambie el contrato) | `CA-TEST-MCP-CONTRACT` |
| `TEST-SERVER` | `./scripts/check-server.sh` antes de avisar al usuario | `CA-TEST-SERVER` |
| `TEST-KILLALL` | Solo `killall`, nunca `pkill` | `CA-TEST-KILLALL` |
| `TEST-TESTUSER` | Prueba autenticada con `./scripts/create-test-user.sh` y cookies en `/tmp/cookies.txt` | `CA-TEST-TESTUSER` |
| `TEST-USER-FLOW` | Se pregunta 🤖 antes de correr el server y antes de cerrar la spec | `CA-TEST-USER-FLOW` |
| `TEST-ROBOT` | Preguntas de flujo con 🤖 | `CA-TEST-ROBOT` |
| `TEST-CHECKLIST` | Checklist de `60-testing.md` completa antes de `pending_release` | `CA-TEST-CHECKLIST` |
| `DELIV-WORKTREE` | La spec vive en `../p40la-ihost-spec-180` sobre `feature/SPEC-181`; `./scripts/check-worktree.sh` verde | `CA-DELIV-WORKTREE` |
| `DELIV-PARALLEL` | No se tocan ramas ni worktrees ajenos; el release usa el lock de `release.sh` | `CA-DELIV-PARALLEL` |
| `DELIV-CONFIRM` | Merge y push requieren confirmación explícita; sin `--force` | `CA-DELIV-CONFIRM` |
| `DELIV-COMMIT` | Commits `SPEC-181: ...` | `CA-DELIV-COMMIT` |
| `DELIV-RELEASE` | Merge, push, tracker, label, cierre y limpieza en el mismo ciclo | `CA-DELIV-RELEASE` |
| `DELIV-CHECKRELEASE` | `/spec-check-release` tras el release | `CA-DELIV-CHECKRELEASE` |
| `DELIV-HOOKS` | Hooks instalados e idempotentes; sin `--no-verify` | `CA-DELIV-HOOKS` |
| `DELIV-MCP-DOCS` | **N/A**: no se toca superficie MCP (`cmd/mcp-server/`, `internal/mcp/`, etc.) | — |
| `DELIV-MCP-DOCS-SUBAGENT` | **N/A**: no hay documentación MCP que actualizar | — |
| `DELIV-MCP-IMPACT` | Sección 6 completa; `--files` antes de codificar y `--staged --gate` antes del commit | `CA-DELIV-MCP-IMPACT` |
| `DELIV-MCP-IMPACT-SUBAGENT` | Análisis delegado al subagente `explore` (`ses_dc6082f28ffetQXv9HIxI8abMR`); veredicto citado en 6.6 | `CA-DELIV-MCP-IMPACT-SUBAGENT` |
| `DELIV-MCP-CRUD` | `### Cobertura CRUD` declara «Sin entidades CRUD»; `pension_categories` no se administra por MCP por decisión de SPEC-179 §4.2 F | `CA-DELIV-MCP-CRUD` |
| `DELIV-DOCKER` | **N/A**: no se modifica el Dockerfile ni la imagen | — |
| `DELIV-LABELS` | Issue `spec/draft` → `spec/in-progress` → `spec/pending-release` → `spec/released` | `CA-DELIV-LABELS` |
| `DELIV-DEPLOY` | El deploy al iHost lo autoriza el usuario; verificación con `/health` | `CA-DELIV-DEPLOY` |
| `DELIV-ESCALATION` | **N/A**: la spec no prevé bloqueo mayor a 3 días | — |

> Las reglas no listadas no aplican porque la spec no toca su dominio.

---

## 3. Requerimientos

### 3.1 Requerimientos Funcionales (P0 - Obligatorios)

1. **REQ-001**: En `/pension/registros`, el `Select` de categoría del **alta manual** y el de la **edición inline** deben ser `searchable`, con filtrado por etiqueta sin distinguir mayúsculas ni acentos y `searchPlaceholder={t('app.search')}`.
2. **REQ-002**: Al abrirse cualquiera de esos dos dropdowns, el foco debe quedar en el input del buscador sin interacción adicional (comportamiento ya implementado en `Select`).
3. **REQ-003**: Ambos dropdowns deben incluir al final la opción **«Agregar»** (`addOption(t('app.add'))`), con ícono `plus` y valor centinela `ADD_OPTION_VALUE` (`UI-SELECT-ADD`).
4. **REQ-004**: Elegir «Agregar» abre un **modal en la misma página** (sin navegar) con: **Nombre** obligatorio (autofocus), **Reparto** (`Select` 50 % compartido / 100 % completo) y **Moneda** (`Select` searchable). El modal crea la categoría con `api.pensionCategories.create({ name, description: '', auto_generate: false, share_percent, currency })`.
5. **REQ-005**: Al crear, el modal se cierra, se muestra el toast `categorias.created`, se recarga el catálogo de categorías y la categoría nueva queda **seleccionada** en el campo desde el que se abrió (alta manual o edición inline).
6. **REQ-006**: La opción «Agregar» debe permanecer visible aunque el texto del buscador no coincida con ninguna categoría; en ese caso se muestra «Sin resultados» y la opción «Agregar».
7. **REQ-007**: El modal cumple `UX-MODAL`: no cierra por click fuera, overlay bloqueante, X y Cancelar visibles, `z-[60]` (los `Select` internos `z-[90]`).
8. **REQ-008**: Mientras el POST está en curso, el botón Crear se deshabilita y muestra `app.saving`; ante error se muestra `categorias.save_error` y el modal queda abierto con los datos ingresados.
9. **REQ-009**: El nombre vacío o solo espacios bloquea el submit y muestra el error junto al campo.

### 3.2 Requerimientos Funcionales (P1 - Importantes)

1. **REQ-010**: Con **cero categorías**, el alta de registros ya no redirige a `/pension/categorias`: abre el formulario y el dropdown permite crear la primera categoría desde «Agregar». El prerrequisito **hijo** se mantiene.
2. **REQ-011**: La moneda del modal se ofrece a partir de `GET /api/currencies` (código + nombre), con fallback a `NIO` y `USD` si la lista viene vacía o falla; siempre incluye la moneda de las categorías existentes.
3. **REQ-012**: El modal se puede cerrar con **Escape** además de X y Cancelar, sin crear nada.

### 3.3 Requerimientos Funcionales (P2 - Deseables)

1. **REQ-013**: Si el buscador tiene texto al elegir «Agregar», precargar ese texto como nombre de la categoría. Requiere extender la API de `Select`; queda fuera de esta spec.
2. **REQ-014**: Advertir (sin bloquear) cuando ya existe una categoría con el mismo nombre, porque el backend no impone unicidad.

### 3.4 Requerimientos No Funcionales

- **Rendimiento**: sin dependencias nuevas; una sola request extra (`GET /api/currencies`) al abrir el modal; el filtrado es local sobre el array ya cargado.
- **Seguridad**: se usan las rutas autenticadas existentes; no se agregan permisos ni endpoints. No se registran datos sensibles en consola.
- **Almacenamiento**: ninguno nuevo; la categoría se crea en la DB existente vía API.
- **Disponibilidad**: idéntica al resto de la app; sin procesos auxiliares.
- **iHost**: impacto nulo en RAM/CPU del dispositivo; el build sigue siendo estático.

---

## 4. Investigación y Decisiones Técnicas

### 4.1 Contexto investigado

- `frontend/src/pages/RegistrosPage.tsx` define `categoryOptions = categories.map(...)` y lo usa en dos `Select` (alta manual, línea ~505; edición inline, línea ~575), ambos sin `searchable` ni opción de alta.
- `frontend/src/components/Select.tsx` ya implementa `searchable`, el filtrado `normalizeText` (sin acentos/mayúsculas) y el autofocus del input al abrir (`useEffect` sobre `open`). También exporta `addOption` y `ADD_OPTION_VALUE` (`UI-SELECT-ADD`).
- `frontend/src/pages/PensionImportPage.tsx` ya tiene un modal de alta de categoría con Nombre, Reparto y Moneda que llama a `api.pensionCategories.create` y recarga el catálogo: es el precedente directo a reutilizar.
- `frontend/src/pages/CategoryFormPage.tsx` carga `GET /api/currencies` para el selector de moneda y confirma los campos del alta (`name`, `description`, `auto_generate`, `share_percent`, `currency`).
- Backend: `PensionCategoryService.CreateFull` exige `share_percent` ∈ {50, 100} y moneda de 3 letras (default `NIO`); el nombre vacío se rechaza. No hay unicidad por nombre.
- `SPEC-179` (§4.2, opción F) decidió **no** exponer el CRUD de `pension_categories` por MCP; `pension_catalogs_list` solo lee.
- Verificación de impacto: `./scripts/check-mcp-impact.sh --check-map` → 91 tools válidas; `--files` con los archivos previstos → «sin tools afectadas».

### 4.2 Opciones evaluadas

| Opción | Pros | Contras | Decisión |
|---|---|---|---|
| A. Hacer `searchable` los dos `Select` y agregar `addOption` + modal inline que usa `POST /api/pension-categories` | Cumple el pedido completo sin backend; reutiliza `Select` y el patrón de `PensionImportPage` | Un componente nuevo y un cambio mínimo en `Select` | ✅ Seleccionada |
| B. Navegar a `/pension/categorias` desde «Agregar» | Cero código nuevo | Incumple «sin movernos de página»; pierde el contexto del mes | ❌ Rechazada |
| C. Crear un endpoint nuevo para alta rápida | API explícita | Duplica un CRUD HTTP existente; toca backend y dispara superficie MCP | ❌ Rechazada |
| D. Autocompletar con un tercer componente (combobox nuevo) | Control total | Duplica `Select`, viola `UI-SELECT` y multiplica el mantenimiento | ❌ Rechazada |
| E. Filtrar la opción «Agregar» como una opción más (sin cambio en `Select`) | Cero cambios en el componente compartido | Con texto sin coincidencias desaparece «Agregar», que es justo el caso de uso | ❌ Rechazada |
| F. Exponer el CRUD de `pension_categories` por MCP en esta spec | Cobertura MCP formal | El usuario no lo pidió; SPEC-179 ya lo rechazó; agranda el radio de daño y el alcance | ❌ Rechazada |

### 4.3 Decisiones arquitectónicas (ADRs)

**ADR-001: Reutilizar `Select` en lugar de un combobox nuevo**
- **Contexto**: `UI-SELECT` obliga a usar el componente único; ya soporta búsqueda y autofocus.
- **Decisión**: solo se pasa `searchable` y `searchPlaceholder`; el cambio en el componente se limita a no filtrar la opción centinela «Agregar».
- **Consecuencias**: cero deuda visual; el cambio en `Select` beneficia a todos los dropdowns con alta.

**ADR-002: Alta inline con el endpoint existente**
- **Contexto**: el CRUD HTTP de categorías ya existe y lo usa la UI y la importación.
- **Decisión**: el modal llama a `api.pensionCategories.create` con `description: ''` y `auto_generate: false`; no se agrega ni modifica backend.
- **Consecuencias**: sin migraciones, sin cambios de contrato MCP ni de permisos; el modal queda como un atajo de la misma operación.

**ADR-003: La opción «Agregar» no se filtra**
- **Contexto**: el usuario busca una categoría, no la encuentra y necesita crearla sin borrar el texto.
- **Decisión**: `Select` mantiene visible toda opción con `value === ADD_OPTION_VALUE` aunque no coincida con `search`.
- **Consecuencias**: todos los dropdowns con alta ganan el acceso permanente; el resto del filtrado no cambia.

**ADR-004: `pension_categories` sigue sin CRUD MCP**
- **Contexto**: `DELIV-MCP-CRUD` exige cobertura MCP para entidades CRUD que una spec crea o modifica.
- **Decisión**: esta spec no crea ni modifica el CRUD (no toca endpoints, esquema ni tools); reutiliza el alta HTTP existente. Se declara «Sin entidades CRUD» y se cita la decisión de SPEC-179 §4.2 F.
- **Consecuencias**: si en el futuro se quiere administrar categorías por MCP, será una spec propia con sus tools, contrato y documentación.

---

## 5. Diseño Técnico

### 5.1 Diagrama de arquitectura

```
RegistrosPage (/pension/registros)
   │  Select(searchable) + addOption
   ├── onClick "Agregar" ──► AddPensionCategoryModal (z-[60])
   │                             │ GET /api/currencies (opciones)
   │                             └─ POST /api/pension-categories
   │                                     │
   │                                     ▼
   │                              SQLite (pension_categories)  [sin cambios de esquema]
   └── loadData() ◄── GET /api/pension-categories  ──┘
```

### 5.2 Componentes

#### 5.2.1 `Select` (modificación mínima)
- **Responsabilidad**: mantener visible la opción centinela «Agregar» al filtrar.
- **Interfaz**: sin cambios de props.
- **Cambio**: `const visible = searchable ? options.filter(o => o.value === ADD_OPTION_VALUE || normalizeText(o.label).includes(...)) : options`; usar `visible` para el render y el estado vacío.
- **Ubicación**: `frontend/src/components/Select.tsx`.

#### 5.2.2 `AddPensionCategoryModal` (nuevo)
- **Responsabilidad**: crear una categoría de pensión sin salir de la página.
- **Props**: `{ open, onClose, onCreated: (category: PensionCategory) => void }`.
- **Estado**: `name`, `sharePercent` (50|100), `currency` (`NIO`), `currencies`, `creating`, `error`.
- **Comportamiento**: carga `api.currencies.list()` al abrir (fallback `NIO`/`USD` + monedas de categorías existentes); valida nombre; `POST`; toast; `onCreated`.
- **Ubicación**: `frontend/src/components/pension/AddPensionCategoryModal.tsx`.

#### 5.2.3 `RegistrosPage`
- **Responsabilidad**: orquestar el dropdown y la selección posterior al alta.
- **Cambios**:
  - `categoryOptions = [...categories.map(...), addOption(t('app.add'))]`.
  - Ambos `Select` de categoría con `searchable` y `searchPlaceholder={t('app.search')}`.
  - `handleCategoryChange(value, target)`: si `value === ADD_OPTION_VALUE` abre el modal y guarda `target` (`'create' | 'edit'`); si no, setea el estado correspondiente.
  - `handleCategoryCreated(category)`: setea `newCategoryId` o `editCategoryId` según `target`, `loadData()` y cierra el modal.
  - `openCreateForm`: deja de redirigir cuando no hay categorías (REQ-010); mantiene el redirect cuando no hay hijos.
- **Ubicación**: `frontend/src/pages/RegistrosPage.tsx`.

### 5.3 Modelo de datos

```
Entidad existente: pension_categories (sin cambios)
- id: INTEGER (PK)
- name: TEXT (requerido)
- description: TEXT ('' en el alta rápida)
- auto_generate: BOOLEAN (false en el alta rápida)
- share_percent: INTEGER (50 | 100)
- currency: TEXT (3 letras, default NIO)
```

No hay migraciones ni cambios de esquema.

### 5.4 APIs / Contratos

#### Endpoint existente: `POST /api/pension-categories`

**Request**:
```json
{
  "name": "Categoría Demo",
  "description": "",
  "auto_generate": false,
  "share_percent": 50,
  "currency": "NIO"
}
```

**Response 201/200**:
```json
{
  "id": 1,
  "name": "Categoría Demo",
  "description": "",
  "auto_generate": false,
  "share_percent": 50,
  "currency": "NIO"
}
```

**Response Error**:
```json
{ "error": "validation_error", "message": "el nombre es requerido" }
```

#### Endpoint existente: `GET /api/currencies`

Se usa solo para poblar el `Select` de moneda. Si falla, el modal cae a `NIO` y `USD`.

> **Sin cambios de contrato**: ningún endpoint se crea ni se modifica.

### 5.5 Dependencias

- **Internas**: `Select.tsx`, `api.pensionCategories.create`, `api.currencies.list`, `Toast`, `Icon`, `useI18nStore`.
- **Externas**: ninguna nueva.

### 5.6 Archivos previstos

| Archivo | Acción |
|---|---|
| `frontend/src/components/Select.tsx` | Modificar (no filtrar `ADD_OPTION_VALUE`) |
| `frontend/src/components/pension/AddPensionCategoryModal.tsx` | Crear |
| `frontend/src/pages/RegistrosPage.tsx` | Modificar (searchable, addOption, modal, REQ-010) |
| `frontend/public/i18n/es.json` / `en.json` | **Sin cambios** (claves existentes); se valida con `check:i18n` |
| `public/` | Salida del build de Vite (`npm run build`): `index.html` y el bundle con hash cambian |
| `frontend/tsconfig.tsbuildinfo` | Artefacto de `tsc -b` (se regenera con el build) |
| `docs/specs/SPEC-181-*.md` | Crear |

---

## 6. Impacto en tools MCP

> Obligatorio (`DELIV-MCP-IMPACT`). El cambio es 100 % frontend; no toca `cmd/mcp-server/`, `internal/mcp/`, `internal/api/`, `internal/services/`, `internal/storage/`, `internal/models/`, `migrations/` ni `docs/mcp/`.

### 6.1 Tools nuevas

Ninguna.

### 6.2 Tools existentes modificadas

Ninguna. `pension_catalogs_list` sigue leyendo `GET /api/pension-categories`; el alta desde la UI no altera su contrato (`readOnlyHint: true`).

### 6.3 Ruta de dependencia (tool → cliente → endpoint → handler → servicio → storage → tabla)

N/A: ninguna tool MCP participa en este flujo. La ruta de la feature es UI → `api.pensionCategories.create` → `POST /api/pension-categories` → `pension_category_handlers.go` → `PensionCategoryService.CreateFull` → `PensionCategoryStorage.Create` → `pension_categories`.

### 6.4 Tools existentes afectadas por rutas compartidas

Ninguna: los archivos previstos no figuran en `shared.affects_all` ni en `dependencies`/`entrypoints` del manifiesto.

```text
$ ./scripts/check-mcp-impact.sh --check-map
[mcp-impact] ✓ manifiesto válido: 91 tools registradas y todas sus rutas existen

$ ./scripts/check-mcp-impact.sh --files frontend/src/pages/RegistrosPage.tsx \
    frontend/src/components/Select.tsx \
    frontend/src/components/pension/AddPensionCategoryModal.tsx \
    frontend/public/i18n/es.json frontend/public/i18n/en.json \
    docs/specs/SPEC-181-dropdown-categorias-pension-buscador-y-alta-inline.md
[mcp-impact] sin tools afectadas
```

### 6.5 Contrato y tests

- `docs/mcp/tools/contracts.json`: **sin cambios**.
- `docs/mcp/tools/impact.json`: **sin cambios**.
- `docs/mcp/`: **sin cambios**.
- Se corren igual (los exige el hook): `go test ./internal/mcp/...`, `go test ./internal/api -run TestMCPBackendContract`, `./scripts/check-mcp-impact.sh --staged --gate` y `./scripts/check-mcp-crud-coverage.sh --staged`.

### 6.6 Cobertura CRUD

**Sin entidades CRUD.** `pension_categories` es un catálogo existente: esta spec no crea ni modifica su CRUD (endpoints, esquema y tools MCP intactos); solo agrega un atajo de UI que reutiliza `POST /api/pension-categories`. Su lectura MCP (`pension_catalogs_list`) no cambia y su escritura por MCP quedó fuera de alcance por decisión de SPEC-179 §4.2, opción F. `support_records` no se toca.

### 6.7 Validación del subagente

Validación subagente: `explore` — sesión `ses_dc6082f28ffetQXv9HIxI8abMR` — veredicto: **ninguna tool afectada**.

Fundamento: ningún archivo previsto aparece en `shared.affects_all` ni en `entrypoints`/`dependencies` de `docs/mcp/tools/impact.json`; no se toca backend, esquema, migraciones ni `contracts.json`. El subagente confirmó además que `pension_categories` no figura en `crud-coverage.json` y que la decisión de SPEC-179 §4.2 F sigue vigente; corresponde declarar `### Cobertura CRUD` → «Sin entidades CRUD». El gate de `pre-commit` ejecutará igualmente los tests MCP, que deben estar verdes.

**Manifest**: `docs/mcp/tools/impact.json`<br>
**Contrato**: `docs/mcp/tools/contracts.json`

---

## 7. Criterios de Aceptación

### 7.1 Funcionales

- [x] `CA-UI-SELECT-SEARCH`: En `/pension/registros?year=2026&month=11`, los dropdowns de categoría del alta manual y de la edición inline muestran un buscador; escribir «demo» filtra sin distinguir mayúsculas ni acentos.
- [x] `CA-UI-SELECT-AUTOFOCUS`: Al abrir cualquiera de esos dropdowns, el cursor queda en el input del buscador y se puede escribir sin un clic adicional.
- [x] `CA-UI-SELECT-ADD`: La última opción de ambos dropdowns se rotula «Agregar» con ícono `plus` (clave `app.add`), y en inglés «Add».
- [x] `CA-UI-SELECT-ADD-VISIBLE`: Con un texto que no coincide con ninguna categoría se ve «Sin resultados» y la opción «Agregar» sigue visible y clickeable.
- [x] `CA-UI-SELECT-ADD-TARGET`: Al crear desde el alta manual, la categoría queda seleccionada en el campo de categoría del formulario; al crear desde la edición inline, queda seleccionada en esa fila, sin recargar ni navegar.
- [x] `CA-UI-SELECT-ADD-CREATE`: Elegir «Agregar» abre el modal en la misma página (la URL no cambia) con Nombre, Reparto y Moneda; al guardar, la categoría aparece en los dropdowns sin recargar la página.
- [x] `CA-UI-SELECT-ADD-VALIDATION`: Con nombre vacío o solo espacios, el submit está bloqueado y se muestra el error junto al campo; con error del backend, el modal queda abierto con los datos y se muestra `categorias.save_error`.
- [x] `CA-UX-MODAL`: El click fuera no cierra el modal; X y Cancelar están visibles en todos los estados; el overlay bloquea el fondo; Escape cierra sin crear; el modal base usa `z-[60]` y los `Select` internos `z-[90]`.
- [x] `CA-UX-PREREQ`: Sin hijos, el alta de registros sigue redirigiendo a Pensión → Hijos; sin categorías, el alta de registros se abre y permite crear la primera desde el dropdown.
- [x] `CA-UX-FEEDBACK`: Crear muestra el toast «Categoría creada» y la lista se actualiza.
- [x] `CA-UI-I18N`: No se agregan claves; todas las usadas existen como string en `es.json` y `en.json` y `npm run check:i18n` pasa.
- [x] `CA-UI-DARKMODE`: Modal, buscador, opción «Agregar» y estados vacíos son legibles en light y darkmode.
- [x] `CA-UI-INPUT-TOKENS`: El modal no usa `bg-white`, `text-black` ni colores hardcodeados.
- [x] `CA-UI-GUARDRAIL`: `npm run check:ui` y `npm run check:numbers` pasan; no hay `<select>` nativo ni `input[type=number]` nuevos.
- [x] `CA-UI-CREATE-MENU`: El `CreateMenu` y los estados vacíos de registros no agregan botones «Crear»/«+».

### 7.2 No funcionales

- [x] `CA-ARCH-IHOST`: Sin dependencias nuevas; el bundle no incorpora librerías; el modal hace como máximo un request extra (`GET /api/currencies`) por apertura.
- [x] `CA-TEST-LOCAL`: `cd frontend && npm run check:ui && npm run check:i18n && npm run check:numbers && npm run build`; `go build ./...` y `go test ./...` verdes.
- [x] `CA-SEC-SYNTHETIC`: Las pruebas usan `Categoría Demo` / `Demo Category`; no se pegan datos reales.
- [x] `CA-SEC-COMMIT`: `git diff --cached` solo contiene `.tsx`/`.ts` y la spec.

### 7.3 Testing

- **Unit tests**: no hay harness de componentes en `frontend/`; la lógica de filtrado vive en `Select` y se valida con el guardrail de UI y prueba manual.
- **Integration tests**: `npm run build` (incluye `check:ui` y `check:i18n`) y `go test ./...` (sin cambios de backend).
- **E2E manual** (usuario): abrir `/pension/registros?year=2026&month=11`, abrir el dropdown de categoría, verificar autofocus y búsqueda; buscar un texto inexistente, elegir «Agregar», crear `Categoría Demo` con 50 %/NIO y confirmar que queda seleccionada; repetir desde la edición inline de un registro pendiente; verificar en darkmode y en inglés.
- **Regresión**: dropdowns con `addOption` de `MaintenanceModal`, `InspectionModal`, `FuelLogModal`, `ServiceFormPage`, `LeaseFormPage`, `HomeDeviceFormPage`, `HomeMaintenanceItemModal` y `PensionImportPage` siguen funcionando; el resto de los `Select` no cambia su filtrado (solo se preserva la opción centinela).

**Validación local (2026-12-02)**: `npm run check:ui`, `check:i18n`, `check:numbers` y `npm run build` verdes; `go build ./...` y `go test ./...` verdes; smoke con DB temporal en `/tmp` sobre `POST /api/pension-categories` (`Categoría Demo SPEC-181`, 50 %, NIO) y `GET /pension/registros` → 200. Falta la confirmación manual del usuario (🤖, `TEST-USER-FLOW`).

---

## 8. Plan de Implementación

### 8.1 Fases

| Fase | Descripción | Estimación | Dependencias |
|---|---|---|---|
| 1 | `Select`: no filtrar `ADD_OPTION_VALUE`; verificar autofocus | 15 min | Ninguna |
| 2 | `AddPensionCategoryModal` con nombre, reparto, moneda, validación y POST | 45 min | Fase 1 |
| 3 | `RegistrosPage`: `searchable`, `addOption`, `handleCategoryChange`, selección post-alta y REQ-010 | 30 min | Fase 2 |
| 4 | Guardrails (`check:ui`, `check:i18n`, `check:numbers`, build, go test) y prueba manual | 30 min | Fase 3 |

### 8.2 Milestones

1. **MVP**: dropdowns buscables con autofocus y opción «Agregar» que crea y selecciona la categoría.
2. **V1.0**: MVP + REQ-010/011/012 (cero categorías, monedas desde API, cierre con Escape) + verificación darkmode/i18n.

---

## 9. Riesgos y Mitigaciones

| Riesgo | Probabilidad | Impacto | Mitigación |
|---|---|---|---|
| El cambio en `Select` altera el filtrado de otros dropdowns | Baja | Medio | Solo se exceptúa la opción centinela; se revisan todos los usos de `addOption` y se corre `check:ui` |
| Categoría creada con moneda o reparto equivocados | Media | Bajo | Defaults 50 %/NIO visibles y editables desde Pensión → Categorías |
| Nombres duplicados (el backend no impone unicidad) | Media | Bajo | Se permite crear; REQ-014 (aviso) queda como P2 |
| El alta de categoría en un mes cerrado confunde al usuario | Baja | Bajo | La categoría es global; el alta de registros sigue bloqueada en meses cerrados |
| El usuario espera que el texto buscado se use como nombre | Media | Bajo | REQ-013 (prefill) queda como P2 y documentado |
| `GET /api/currencies` falla | Baja | Bajo | Fallback a `NIO`/`USD` y a las monedas ya usadas por las categorías |

---

## 10. Notas y Referencias

- Reglas: `docs/rules/20-ui.md` (`UI-SELECT`, `UI-SELECT-ADD`, `UI-I18N`, `UI-DARKMODE`, `UI-INPUT-TOKENS`), `docs/rules/30-ux.md` (`UX-MODAL`, `UX-FEEDBACK`, `UX-FORMS`, `UX-PREREQ`), `docs/rules/70-delivery.md`.
- Precedentes: `PensionImportPage.tsx` (modal de alta de categoría), `CategoryFormPage.tsx` (monedas desde API), SPEC-140 (`addOption`), SPEC-118 (búsqueda sin acentos), SPEC-179 (§4.2 F).
- Página afectada: `/pension/registros?year=2026&month=11`.

---

## 11. Historial de Cambios

| Fecha | Autor | Descripción |
|-------|-------|-------------|
| 2026-12-02 | opencode | Creación inicial de la especificación |
| 2026-12-02 | opencode | Renumerada de SPEC-180 a SPEC-181 por colisión con la sesión paralela de gastos comunes de residencial (#184); implementación completada y validada localmente |
| 2026-12-02 | usuario | Pruebas manuales aprobadas («aprobada»); spec pasa a `pending_release` |
| 2026-12-02 | opencode | Released: merge `3daa5f13` en `main`; sin tag, bump ni `release.sh` por instrucción del usuario; issue #183 cerrado |
