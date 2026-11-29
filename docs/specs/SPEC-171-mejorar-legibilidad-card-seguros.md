---
title: "Mejorar legibilidad de la card de seguros en el detalle de vehículo"
id: "SPEC-171"
status: "released"
author: "Arquitecto de Specs (Paperclip)"
created: "2026-11-29"
updated: "2026-11-29"
github_issue: 174
release: "2026-11-29: en main (merge eea80e5b); sin release.sh, bump ni tag por instrucción del usuario; issue #174 cerrado"
---

# SPEC-171 — Mejorar legibilidad de la card de seguros en el detalle de vehículo

**ID**: SPEC-171  
**Estado**: released  
**Autor**: Arquitecto de Specs (Paperclip)  
**Release**: 2026-11-29 — en `main` (merge `eea80e5b`); sin `release.sh`, bump ni tag por instrucción del usuario; issue #174 cerrado  
**Creado**: 2026-11-29  
**Actualizado**: 2026-11-29

---

## 1. Resumen Ejecutivo

La pestaña **Seguros** del detalle de vehículo (`/autos/:id?tab=seguros`) muestra hoy cada póliza en una card de **dos columnas** que compiten por el ancho disponible. En un móvil de 360–400 px el resultado es: título truncado, chip de cobertura partido en dos líneas, fechas cortadas, montos y rango de vigencia sin etiqueta, etiquetas «Póliza:» y «Aseguradora:» sin valor, y un mensaje informativo mezclado con los datos. Además hay dos menús «⋮» (uno de grupo aislado arriba con mucho espacio vacío y otro por card) y un ícono de escudo que consume ancho útil.

La solución es **exclusivamente de presentación**: pasar la card a **una columna apilada**, con jerarquía clara (encabezado → monto → detalles etiqueta→valor → aviso), reutilizando los mismos datos que ya devuelve `GET /api/autos/:id/services` y las mismas acciones. No se agregan campos, endpoints, migraciones ni dependencias.

Resultado esperado: toda la información existente se lee sin cortes ni truncamientos arbitrarios en 360 px, en tema oscuro y claro, con texto mínimo de 14 px y áreas táctiles de 44 px para los menús. Impacto en iHost: nulo (solo cambia JSX/estilos y archivos i18n; el bundle se construye fuera del dispositivo y no suma dependencias).

---

## 2. Cumplimiento de reglas

Reglas del proyecto aplicables a esta spec (índice: `docs/rules/00-index.md`).

| Regla | Cómo la cumple la spec | Criterio |
|---|---|---|
| `ARCH-STACK` | Solo React + Tailwind existentes; sin dependencias nuevas ni Node en runtime | `CA-ARCH-STACK` |
| `ARCH-IHOST` | Cambio estático; no agrega procesos, memoria ni red | `CA-ARCH-IHOST` |
| `UI-TOKENS` / `UI-DARKMODE` | Se reemplazan colores hardcodeados (`bg-gray-100`, `dark:bg-[#2c2c2e]`, `bg-amber-100`, `bg-green-100`, `bg-red-100`) por tokens del tema y se verifica en oscuro y claro | `CA-UI-INSURANCE-TOKENS`, `CA-UI-DARKMODE` |
| `UI-SELECT` | N/A: la spec no agrega ni modifica selectores | — |
| `UI-NUMBER-INPUT` | N/A: no hay campos numéricos editables | — |
| `UI-PHONE-INPUT` | N/A: no hay teléfonos | — |
| `UI-TOGGLE` | N/A: no hay booleanos editables | — |
| `UI-LIST-PATTERN` | La pestaña sigue usando cards con menú de 3 puntos; no se agregan formularios inline | `CA-UI-LIST-PATTERN` |
| `UI-CREATE-MENU` | La única acción de alta sigue siendo un menú de 3 puntos; no aparece botón «Crear» ni «+» suelto. La migración literal de los tabs de autos a `components/CreateMenu.tsx` no se hace acá: sería inconsistente con las otras cuatro pestañas y amplía el alcance (deuda registrada en §10.4) | `CA-UI-CREATE-MENU` |
| `UI-EDIT-LABEL` | Las opciones del menú conservan `app.edit` y `app.delete` | `CA-UI-EDIT-LABEL` |
| `UI-TABS` | No se toca el tab bar (`Tabs`); la pestaña y su contador siguen igual | `CA-UI-TABS` |
| `UI-I18N` | Todo texto visible de la card pasa a claves existentes o nuevas en `frontend/public/i18n/{es,en}.json`, con paridad es/en; se eliminan literales en español hardcodeados | `CA-UI-I18N` |
| `UI-STYLE` | Se mantienen `rounded-ios*`, `shadow-ios`, tokens y patrón visual iOS | `CA-UI-STYLE` |
| `UI-GUARDRAIL` | `npm run check:ui` pasa (no se agregan `<select>` ni checkbox nativos) | `CA-UI-GUARDRAIL` |
| `UX-DETAIL-ACTIONS` | Editar/Eliminar siguen dentro del `CardMenu`; no se agregan íconos sueltos | `CA-UX-DETAIL-ACTIONS` |
| `UX-DETAIL-READONLY` | La card sigue en modo lectura; no se agregan inputs ni formularios | `CA-UX-DETAIL-READONLY` |
| `UX-EMPTY` | El estado vacío conserva su explicación y se traduce; no se agrega acción de alta (regla `UI-CREATE-MENU`) | `CA-UX-EMPTY` |
| `UX-MODAL` / `UX-MODAL-CONFIRM` | N/A: no se crean ni modifican modales; los existentes (`AddInsuranceModal`, `DeleteModal`) no cambian | — |
| `UX-BACK` | N/A: no se agregan rutas; el detalle ya tiene su retorno en el header | — |
| `UX-PREREQ` | N/A: no se agregan dependencias entre entidades | — |
| `DATA-PRODCOPY` / `DATA-NO-DROP` | N/A: no hay cambios de DB, migraciones ni escritura de datos; la validación manual usa datos sintéticos en la DB de prueba | — |
| `SEC-NO-PII` / `SEC-SYNTHETIC` | Ejemplos y capturas con datos `demo-*`; no se pegan montos ni pólizas reales | `CA-SEC-SYNTHETIC` |
| `TEST-LOCAL` | `go build ./...`, `go test ./...`, `npm run check:ui`, `npm run check:i18n` y `npm run build` antes del commit | `CA-TEST-LOCAL` |
| `TEST-SERVER` / `TEST-TESTUSER` | Verificación manual con server local y usuario de prueba para revisar 360 px en oscuro y claro | `CA-TEST-SERVER` |
| `DELIV-WORKTREE` | Todo el trabajo ocurre en `/home/paulomcnally/github/p40la-ihost-spec-171`, rama `feature/SPEC-171` | `CA-DELIV-WORKTREE` |
| `DELIV-COMMIT` | Commit `SPEC-171: ...` solo con la spec (modo draft) | `CA-DELIV-COMMIT` |
| `DELIV-MCP-IMPACT` | Sección 6 completa con veredicto «ninguna tool afectada» y validación de subagente | `CA-DELIV-MCP-IMPACT` |
| `DELIV-MCP-CRUD` | Sin entidades CRUD tocadas; no se modifica `crud-coverage.json` (sección 6.1) | `CA-DELIV-MCP-CRUD` |

---

## 3. Requerimientos

### 3.1 Requerimientos Funcionales (P0 — Obligatorios)

1. **REQ-001 — Card en una sola columna.** El cuerpo de cada seguro deja de usar dos columnas y pasa a un flujo vertical apilado, sin que ningún bloque dependa del 55% del ancho.
2. **REQ-002 — Encabezado de card.** Fila superior con: ícono del servicio reducido (`w-8 h-8`, ícono `w-4 h-4`), título `item.service_name` completo con hasta **2 líneas** y truncado por `line-clamp-2` recién en la tercera, y menú «⋮» a la derecha con área táctil de **44×44 px**.
3. **REQ-003 — Chip de cobertura sin envolver.** El chip de `coverage_type` (`Daños a terceros` / `Full cover`) se muestra en **una sola línea** con `whitespace-nowrap` y `flex-shrink-0`, debajo del título.
4. **REQ-004 — Monto destacado.** `suggested_amount` se muestra como monto principal (`text-lg font-semibold tabular-nums whitespace-nowrap`) con la frecuencia (`Mensual` / `Anual`) al lado, en `text-sm text-text-secondary`.
5. **REQ-005 — Detalles como filas etiqueta→valor.** Una lista de descripción (`<dl>`) con filas `etiqueta` a la izquierda y `valor` alineado a la derecha, en este orden: **Póliza**, **Nº aseguradora**, **Certificado** (solo si existe), **Vigencia**, **Costo del año**, **Último pago**. Cada valor queda en la **misma línea** que su etiqueta (con degradación controlada, ver REQ-007).
6. **REQ-006 — Filas sin valor ocultas.** Si `policy_number` o `insurer_number` están vacíos o solo tienen espacios, la fila **no se renderiza**. Nunca se muestran etiquetas sin valor ni se muestra un placeholder vacío.
7. **REQ-007 — Fechas y montos sin saltos internos.** Los valores de fecha y dinero usan `whitespace-nowrap` + `tabular-nums`. La fila puede envolver el valor completo a una segunda línea alineada a la derecha (`flex-wrap` + `ml-auto`), pero el valor nunca se parte dentro de sí mismo.
8. **REQ-008 — Aviso en bloque aparte.** Cuando el seguro es el destino del servicio (`isDestination`), el texto de `autos.insurance_locked_hint` se renderiza **al final de la card**, a ancho completo, en un bloque con fondo sutil, borde e ícono de aviso, separado de los datos por el borde de la lista o por margen.
9. **REQ-009 — Encabezado de grupo sin espacio muerto.** El menú de alta de la pestaña deja de ocupar una fila propia con `mb-4` y pasa a compartir fila con el encabezado del grupo («ASSA (1)») cuando hay **un solo grupo**; con **dos o más grupos** se mantiene una barra compacta arriba (`mb-2`), para no asociar la acción a una institución equivocada. El ícono de edificio, el nombre y el badge de cantidad conservan su posición.
10. **REQ-010 — Acciones intactas.** Se conservan las opciones del `CardMenu` de cada card (`Editar`, `Eliminar`), el `disabled` + `hint` cuando es destino del servicio, y el flujo de alta/edición/borrado existente. No cambia ningún callback ni llamada a la API.
11. **REQ-011 — Sin datos nuevos.** No se agregan campos, cálculos, endpoints ni consultas. Todos los valores salen de `AutoService` y de `serviceCosts` ya cargados en `AutoShowPage.tsx`.
12. **REQ-012 — i18n completo.** Se eliminan los literales hardcodeados de la pestaña (`Daños a terceros`, `Full Cover`, `Póliza:`, `Aseguradora:`, `Certificado:`, `Inactivo`, `Vencido`, `Mensual`, `Anual`, `Sin institución`, `No hay seguros asociados`) y se reemplazan por claves de `t()` existentes o nuevas declaradas en §5.4.

### 3.2 Requerimientos Funcionales (P1 — Importantes)

1. **REQ-013 — Badges de estado.** «Inactivo» y «Vencido» se muestran como badges de una línea junto al chip de cobertura, con tokens (`border-danger/40 bg-danger/10 text-text` y `border-border bg-bg text-text-secondary`), sin usar `opacity` sobre la card.
2. **REQ-014 — Contraste de la card inactiva.** La card de un seguro inactivo deja de aplicar `opacity-60` (reduce el contraste del texto por debajo de AA) y se distingue solo por el badge «Inactivo» y el ícono en color secundario.
3. **REQ-015 — Estado vacío traducido.** «No hay seguros asociados» pasa a `autos.insurance_list_empty`; el resto del estado vacío (ícono + texto centrado) no cambia.
4. **REQ-016 — Semántica accesible.** El contenedor de la card usa `<article>`; el título es un encabezado (`<h3>`); la lista de detalles es `<dl>`/`<dt>`/`<dd>`; los badges son texto, no solo color; el ícono decorativo del encabezado lleva `aria-hidden`.

### 3.3 Requerimientos Funcionales (P2 — Deseables)

1. **REQ-017 — Densidad consistente en desktop.** En `sm` (≥640 px) la card mantiene una columna, con `p-4` y sin estirar las filas a todo el ancho de la pantalla (máximo cómodo de lectura ya definido por el contenedor de la pestaña). No se introduce un layout de dos columnas en desktop.

### 3.4 Requerimientos No Funcionales

- **Rendimiento**: sin dependencias nuevas; el bundle no crece de forma medible (<1 KB gzip). Render de la lista ya existente.
- **Seguridad**: no se tocan permisos, autenticación ni datos. Solo lectura.
- **Almacenamiento**: sin cambios.
- **Disponibilidad / iHost**: sin cambios; todo el trabajo es build-time.
- **Accesibilidad**: texto ≥14 px, contraste AA (4.5:1), áreas táctiles ≥44 px, navegación por teclado del `CardMenu` intacta.

---

## 4. Investigación y Decisiones Técnicas

### 4.1 Contexto investigado

**Código (worktree `SPEC-171`, base `origin/main` @ `7bb170b0`; `main` local está en `9bbfd45e` por el merge de SPEC-168, que no toca esta zona):**

- La pestaña vive en `frontend/src/pages/AutoShowPage.tsx:248-367`. El bloque se compone de: contenedor `bg-card rounded-ios shadow-ios p-4 sm:p-6`, una fila suelta con `CardMenu inline` (`:250-257`), agrupación por institución (`:185-190`), encabezado de grupo (`:270-274`) y card de dos columnas (`:280-358`).
- Columna izquierda: ícono `w-9 h-9`, título `truncate` (`:293`), chip de cobertura con colores hardcodeados (`:295-299`), literales `Póliza:`/`Aseguradora:`/`Certificado:` (`:300-304`), badges `Inactivo`/`Vencido` (`:305-314`) y el hint de destino (`:316-320`).
- Columna derecha: monto y frecuencia (`:322-324`), costo del año y último pago (`:325-337`) y rango de vigencia sin etiqueta (`:338-342`).
- El menú de cada card es `CardMenu` no inline (absoluto, `w-8 h-8` = 32 px) al final del flex (`:344-356`), lo que además obliga a un `pr-8` en la columna de montos (`:322`).
- El estado vacío tiene el literal «No hay seguros asociados» (`:259-265`).
- `AutoService` (`frontend/src/types/index.ts:129-149`): `policy_number: string` y `insurer_number: string` son **no opcionales pero pueden venir vacíos**; `certificate?: string`; `start_date?`/`end_date?: string`; `frequency: string` con valores `monthly` | `yearly` (formulario en `ServiceFormPage.tsx:555-559`); `coverage_type: 'daños_a_terceros' | 'full_cover'`; `institution_name: string` puede ser vacío.
- `serviceCosts` se calcula en `loadInsurance()` (`AutoShowPage.tsx:84-108`) a partir de `api.bills.list(service_id)`: `yearTotal` (año actual) y último pago (`amount` + `paid_at`). Se crea una entrada para **todos** los seguros, por lo que «Costo del año» se muestra incluso en `$0`, y `lastPaymentDate` queda `undefined` cuando la factura pagada no tiene `paid_at` (se muestra solo el monto).
- Casos borde verificados en backend: `policy_number` e `insurer_number` son `TEXT NOT NULL DEFAULT ''` (`migrations/0012_...up.sql:6-8`), así que llegan como cadena vacía; `institution_name` es `COALESCE(inst.name, '')` (`internal/storage/auto_service.go:24-30`); `certificate`, `start_date` y `end_date` se omiten del JSON si son `NULL`; `end_date` puede existir **sin** `start_date` (hoy la vigencia se oculta en ese caso, `:338-341`), aunque `isExpired` sí usa `end_date` (`:277`).
- Tokens disponibles (`frontend/tailwind.config.js` + `frontend/src/index.css`): `primary`, `danger`, `success`, `warning`, `accent`, `bg`, `card`, `border`, `text`, `text-secondary`; radios `rounded-ios` (12 px) y `rounded-ios-sm` (8 px). En oscuro: `bg` negro, `card` `28 28 30`, `border` `44 44 46`, `text` `242 242 247`, `text-secondary` `142 142 147`.
- `CardMenu` (`frontend/src/components/CardMenu.tsx`): el botón inline mide `w-10 h-10` (40 px) y el no inline `w-8 h-8` (32 px); ninguno alcanza los 44 px pedidos. Es el único punto de acciones y ya expone `disabled` y `hint`.
- i18n: la fuente de verdad es `frontend/public/i18n/`; el build copia a `frontend/src/i18n/` con `scripts/sync-i18n.cjs` (verificado: ambos árboles son idénticos). Ya existen `services.policy_number`, `services.insurer_number` («Nº aseguradora»), `services.certificate`, `services.coverage`, `services.coverage_third_party`, `services.coverage_full`, `services.inactive`, `services.expired`, `frequency.monthly` y `frequency.yearly`.

**Investigación externa:** ver §4.4 (fuentes citadas).

**Especificación previa relacionada:** `docs/specs/SPEC-167-servicios-asociados-casas-o-vehiculos.md` (origen del modelo `AutoService` y del patrón de asociación), `docs/specs/SPEC-168-fix-recorte-fotos-casas-autos.md` (precedente de fix visual acotado en el mismo detalle de vehículo).

### 4.2 Opciones evaluadas

| Opción | Pros | Contras | Decisión |
|---|---|---|---|
| A. Una columna apilada con filas `dl` | Elimina la competencia por ancho; jerarquía clara; accesible; cero datos nuevos | Card más alta (scroll vertical mayor) | ✅ Seleccionada |
| B. Dos columnas con `grid-cols-[1fr,auto]` y `minmax(0,1fr)` | Mantiene la card compacta | El ancho útil en 360 px (~150 px por columna) sigue cortando fechas y montos; el problema es estructural, no de ajuste | ❌ Rechazada |
| C. Card colapsable / acordeón por póliza | Reduce altura con varias pólizas | Agrega interacción y estado no pedidos; oculta datos que hoy están visibles | ❌ Rechazada |
| D. Tabla con scroll horizontal | Alinea columnas | Peor en móvil; rompe el patrón de cards (`UI-LIST-PATTERN`) | ❌ Rechazada |

### 4.3 Decisiones arquitectónicas (ADRs)

**ADR-001 — Extraer la card a `frontend/src/components/auto/AutoInsuranceCard.tsx`.**
- **Contexto**: el workspace está en uso concurrente por la spec de inspecciones (AGE-48/SPEC-169), que modifica el mismo `AutoShowPage.tsx` en la pestaña «Inspecciones» y en el bloque de imports.
- **Decisión**: el cuerpo de la card se implementa como componente propio en `frontend/src/components/auto/` (carpeta que ya contiene `AutoFinancesTab.tsx`). `AutoShowPage.tsx` solo cambia el bloque `tab === 'seguros'` y una línea de import.
- **Consecuencias**: diff mínimo y localizado, menos superficie de conflicto al rebasar sobre `main` después del merge de SPEC-169; componente reutilizable y testeable. Costo: un archivo nuevo y props explícitas (`item`, `autoId`, `cost`, `money`, callbacks de menú).

**ADR-002 — Menú de alta en la fila del encabezado de grupo (un solo grupo) o en barra compacta (varios).**
- **Contexto**: el menú de alta hoy ocupa una fila propia (`flex justify-end mb-4`) y produce el espacio vacío reportado. Con varias instituciones, asociarlo a una sola sería engañoso.
- **Decisión**: con exactamente un grupo, la fila es `flex items-center justify-between`: encabezado a la izquierda, `CardMenu inline` a la derecha. Con dos o más grupos, se renderiza una barra `flex justify-end mb-2` y los encabezados van debajo sin menú.
- **Consecuencias**: se cumple el pedido en el caso real más frecuente sin introducir acciones ambiguas. Regla determinista y verificable.

**ADR-003 — Ocultar filas sin valor en lugar de mostrar «—».**
- **Contexto**: el pedido admite ambas opciones. Hoy se muestran etiquetas sin valor, que es exactamente el defecto reportado.
- **Decisión**: si `policy_number` o `insurer_number` están vacíos tras `trim()`, la fila no se renderiza.
- **Consecuencias**: card más limpia y sin ruido; no se pierde información (no había valor). Supuesto documentado en §10.

**ADR-004 — Chips con texto del token `text` sobre tinte de color.**
- **Contexto**: `text-warning` sobre `bg-warning/10` funciona en oscuro (≈8:1) pero en claro el ámbar del token (`255 149 0`) sobre blanco da ≈2.2:1, por debajo del mínimo AA (4.5:1). Lo mismo aplica a `success`.
- **Decisión**: el texto del chip y de los badges usa `text-text`; el color se comunica con `bg-<token>/10` y `border-<token>/40`. El rojo de «Vencido» queda en el borde y el fondo, no en el texto (en claro, `text-danger` sobre su tinte ronda 3.9:1 y no alcanza AA para texto normal).
- **Consecuencias**: contraste AA en ambos temas sin introducir tokens nuevos. Se pierde intensidad cromática; se compensa con borde, fondo tintado y la palabra visible.

**ADR-005 — `CardMenu` con prop opcional `size`.**
- **Contexto**: el botón mide 32 px (no inline) y 40 px (inline); el requisito pide ≥44 px. Cambiar el tamaño por defecto afectaría a toda la app.
- **Decisión**: agregar `size?: 'sm' | 'lg'` con default `'sm'` (comportamiento actual intacto). `lg` aplica `w-11 h-11` (44 px) en ambas variantes. La card de seguros usa `size="lg"`.
- **Consecuencias**: cumple el área táctil sin regresiones globales. Alternativa descartada: pasar `w-11 h-11` por `buttonClassName`, porque el orden de clases en el atributo no garantiza precedencia en Tailwind.

**ADR-006 — Se conserva el Certificado como fila opcional.**
- **Contexto**: `certificate` es un dato existente que hoy se muestra y no figura en la lista de filas del pedido.
- **Decisión**: se mantiene como fila entre «Nº aseguradora» y «Vigencia», visible solo si tiene valor.
- **Consecuencias**: no se pierde información existente; no se agregan datos nuevos (el campo ya viene de la API).

**ADR-007 — Etiqueta de aseguradora: se reutiliza `services.insurer_number`.**
- **Contexto**: el pedido menciona «Aseguradora»; el valor real es un número de aseguradora y la clave canónica ya existe con ese texto («Nº aseguradora» / «Insurer number»), usada por el formulario de servicios.
- **Decisión**: reutilizar la clave existente en lugar de crear una segunda etiqueta para el mismo campo.
- **Consecuencias**: consistencia entre formulario y detalle, una sola fuente. Supuesto documentado en §10 (cambio de una clave si el Jefe prefiere «Aseguradora»).

### 4.4 Buenas prácticas aplicadas (evidencia externa)

Consultado el 2026-11-29. `NORMATIVO` = criterio de conformidad WCAG 2.2; `PLATAFORMA` = guía oficial; `DS` = design system de referencia.

| Tema | Hallazgo | Decisión en esta spec | Fuente |
|---|---|---|---|
| **Área táctil** | Apple HIG: control por defecto 44×44 pt; Material 3: los icon buttons pequeños necesitan ≥48×48 dp; WCAG 2.2 SC 2.5.8 exige 24×24 CSS px (AA) y SC 2.5.5 pide 44×44 (AAA). `NORMATIVO` + `PLATAFORMA` | 44×44 px como piso para el «⋮»; el ícono queda en 20 px y crece la caja (ADR-005) | [Apple HIG](https://developer.apple.com/design/human-interface-guidelines/accessibility), [Material 3](https://m3.material.io/components/buttons/specs), [WCAG 2.5.8](https://www.w3.org/TR/WCAG22/#target-size-minimum), [WCAG 2.5.5](https://www.w3.org/TR/WCAG22/#target-size-enhanced) |
| **Contraste** | Texto normal 4.5:1; componentes no textuales 3:1; el color no puede ser el único portador de información. `NORMATIVO` | Chips con texto `text-text` sobre tinte; badges con palabra visible («Inactivo», «Vencido»), no solo color | [WCAG 1.4.3](https://www.w3.org/TR/WCAG22/#contrast-minimum), [1.4.11](https://www.w3.org/TR/WCAG22/#non-text-contrast), [1.4.1](https://www.w3.org/TR/WCAG22/#use-of-color) |
| **Opacidad para “apagar”** | `opacity` compone contra el fondo y hace el contraste no verificable; el gris medio típico (`gray-500` sobre `gray-900`) queda en 3.67:1 y falla AA. `NORMATIVO` | Se elimina `opacity-60` de la card inactiva (REQ-014) | Cálculo WCAG sRGB + [WebAIM](https://webaim.org/resources/contrastchecker/) |
| **Filas etiqueta→valor** | GOV.UK usa `dl > div > dt + dd` y en móvil **apila** etiqueta arriba; dos columnas recién desde ~641 px. La columna `auto` solo conviene con etiquetas ≤14 caracteres. `DS` + `NORMATIVO 1.3.1` | Etiquetas cortas (≤13 caracteres) a la izquierda y valor a la derecha, como pide el usuario; la fila hace `flex-wrap` y el valor cae a una segunda línea alineada a la derecha si no entra | [GOV.UK Summary list](https://design-system.service.gov.uk/components/summary-list/), [MDN `<dl>`](https://developer.mozilla.org/en-US/docs/Web/HTML/Reference/Elements/dl), [WCAG 1.3.1](https://www.w3.org/TR/WCAG22/#info-and-relationships) |
| **Números y fechas** | `tabular-nums` alinea cifras; `text-overflow` es un parche, no layout; a 320 px no debe haber scroll horizontal (SC 1.4.10). | `tabular-nums` solo en montos/fechas; `whitespace-nowrap` en el átomo y nunca en el contenedor de la fila | [MDN `font-variant-numeric`](https://developer.mozilla.org/en-US/docs/Web/CSS/font-variant-numeric), [WCAG 1.4.10](https://www.w3.org/TR/WCAG22/#reflow) |
| **Rango de fechas** | GOV.UK desaconseja guiones y flechas en rangos; recomienda “to” o dos campos. `DS` | Se conserva `2026-05-23 → 2027-05-22` porque el usuario lo pidió explícitamente, con `whitespace-nowrap` y fila que envuelve el valor completo | [GOV.UK Style guide · Dates](https://www.gov.uk/guidance/style-guide/a-to-z-of-gov-uk-style#dates) |
| **Truncado de título** | `line-clamp` estándar aún no es Baseline; Tailwind emite el camino `-webkit-box` interoperable. 2 líneas preservan la identificación; 1 línea solo para listas densas homogéneas. `DS` | `line-clamp-2` + `text-pretty` (Tailwind 3.4.17) y `break-words` | [MDN `line-clamp`](https://developer.mozilla.org/en-US/docs/Web/CSS/line-clamp), [Tailwind line-clamp](https://tailwindcss.com/docs/line-clamp), [MDN `text-wrap`](https://developer.mozilla.org/en-US/docs/Web/CSS/text-wrap) |
| **Bloque de aviso** | Carbon lo llama *callout*: información importante, contextual y no descartable; Atlassian exige ícono; `role="note"` es el rol ARIA para contenido ancilar y **no** es live region. `DS` + `NORMATIVO 4.1.3` | Bloque propio al final, con ícono, borde y fondo tenue; `role="note"`; sin `aria-live` | [Carbon Notification](https://carbondesignsystem.com/components/notification/usage/), [Atlassian Section message](https://atlassian.design/components/section-message/), [MDN `note`](https://developer.mozilla.org/en-US/docs/Web/Accessibility/ARIA/Reference/Roles/note_role) |
| **Chips sin envolver** | `white-space: nowrap` en el chip evita el corte interno; `flex-wrap` en la fila evita el desborde; sin `min-w-0` el ítem flex no se encoge y desborda. `NORMATIVO 1.4.10` | `whitespace-nowrap shrink-0` en cada chip, `flex flex-wrap min-w-0` en la fila y máximo 3 chips | [MDN `white-space`](https://developer.mozilla.org/en-US/docs/Web/CSS/white-space), [Tailwind whitespace](https://tailwindcss.com/docs/whitespace), [WCAG 1.4.10](https://www.w3.org/TR/WCAG22/#reflow) |

> **Divergencias conscientes**: (a) el usuario pidió etiqueta y valor en la misma línea, mientras GOV.UK apila en móvil; se respeta el pedido porque las etiquetas son cortas y los valores numéricos, y se mitiga con `flex-wrap`. (b) El rango con flecha se conserva por pedido explícito. (c) Se adopta 44 px y no los 48 dp de Material, porque es el criterio del usuario y cumple AAA.

---

## 5. Diseño Técnico

### 5.1 Diagrama de composición

```
AutoShowPage (tab === 'seguros')
├── toolbar / group header row
│     ├── [1 grupo]  Icon(building) + «ASSA» + badge(1) + CardMenu inline size="lg"
│     └── [>1 grupo] CardMenu inline size="lg" (barra) + N encabezados de grupo
└── <AutoInsuranceCard item cost … />        ← nuevo componente (ADR-001)
      ├── header:  Icon(service) 32px + <h3 line-clamp-2> + CardMenu size="lg"
      ├── chips:   cobertura (nowrap) + Inactivo/Vencido
      ├── monto:   $54.63 + Mensual
      ├── <dl>:    Póliza / Nº aseguradora / Certificado / Vigencia / Costo del año / Último pago
      └── aviso:   bloque warning a ancho completo (solo si isDestination)
```

### 5.2 Componentes

#### 5.2.1 `AutoInsuranceCard` (nuevo)
- **Responsabilidad**: renderizar una póliza con el layout de una columna, sin lógica de negocio ni fetching.
- **Ubicación**: `frontend/src/components/auto/AutoInsuranceCard.tsx`.
- **Props**:
  ```ts
  type Props = {
    autoId: number
    item: AutoService
    cost?: { yearTotal: number; lastPayment?: number; lastPaymentDate?: string }
    money: (amount: number, currencyId: number) => string
    onEdit: (item: AutoService) => void
    onDelete: (item: AutoService) => void
  }
  ```
- **Dependencias**: `Icon`, `CardMenu`, `useI18nStore`, `AutoService`.
- **No hace**: llamadas a `api`, cálculo de costos, apertura de modales (los callbacks los provee la página).

#### 5.2.2 `CardMenu` (modificado, retrocompatible)
- **Cambio**: prop opcional `size?: 'sm' | 'lg'` (default `'sm'`).
- **Mapeo**: `sm` → actual (`w-8 h-8` / inline `w-10 h-10`); `lg` → `w-11 h-11` (44 px) en ambas variantes, conservando `rounded-full` y el ícono `w-5 h-5`.
- **Riesgo controlado**: ningún call site existente cambia de tamaño.

#### 5.2.3 `AutoShowPage` (modificado, mínimo)
- Reemplaza el bloque `:250-366` por: cálculo de grupos, fila de encabezado según ADR-002, `map` a `AutoInsuranceCard` y estado vacío.
- Conserva `groupedByInstitution`, `loadInsurance`, `handleAddInsurance`, `handleRemoveInsurance`, `editInsurance`, `deleteTarget`, `showAddModal`.

### 5.3 Modelo de datos

Sin cambios. Se consumen los campos existentes de `AutoService` (`frontend/src/types/index.ts:129-149`) y `ServiceCost` (`AutoShowPage.tsx:34-38`).

### 5.4 Especificación visual y de contenido

#### Wireframe de referencia (360 px)

```text
┌────────────────────────────────────────────────┐
│ [🏢] ASSA  (1)                          [ ⋮ ]  │  ← encabezado de grupo (1 grupo)
│                                                │
│ ┌────────────────────────────────────────────┐ │
│ │ [🛡] Seguro Autos — Cobertura amplia   [⋮] │ │  ← título hasta 2 líneas
│ │      (Daños a terceros)  (Inactivo)        │ │  ← chips en una línea
│ │                                            │ │
│ │ $54.63  Mensual                            │ │
│ │ ────────────────────────────────────────── │ │
│ │ Póliza                    POL-DEMO-0001    │ │
│ │ Nº aseguradora                  000000000  │ │
│ │ Certificado                 CERT-DEMO-001  │ │
│ │ Vigencia        2026-05-23 → 2027-05-22    │ │
│ │ Costo del año                      $382.31 │ │
│ │ Último pago       $54.58 · 2026-11-08      │ │
│ │ ────────────────────────────────────────── │ │
│ │ ⚠ Este vehículo es el destino del servicio…│ │  ← aviso (solo si aplica)
│ └────────────────────────────────────────────┘ │
└────────────────────────────────────────────────┘
```

#### Card (contenedor)
```tsx
<article className="rounded-ios-sm border border-border bg-bg p-3 sm:p-4">
```
- Inactiva: mismo fondo; sin `opacity` (ADR/REQ-014).

#### Encabezado
```tsx
<div className="flex items-start gap-3">
  <div aria-hidden className="w-8 h-8 rounded-ios bg-primary/10 text-primary flex items-center justify-center flex-shrink-0">
    <Icon name={item.icon_key || 'other'} className="w-4 h-4" />
  </div>
  <div className="flex-1 min-w-0">
    <h3 className="text-sm font-semibold leading-snug text-pretty break-words line-clamp-2">{item.service_name}</h3>
    <div className="mt-1 flex flex-wrap items-center gap-1.5">…chips…</div>
  </div>
  <CardMenu size="lg" options={…} />
</div>
```

#### Chips (una línea)
```tsx
<span className="inline-flex items-center gap-1.5 rounded-full border px-2 py-0.5 text-sm whitespace-nowrap">
```
- Cobertura terceros: `border-warning/40 bg-warning/10`, texto `text-text` (`services.coverage_third_party`).
- Full cover: `border-success/40 bg-success/10`, texto `text-text` (`services.coverage_full`).
- Inactivo: `border-border bg-bg text-text-secondary` (`services.inactive`).
- Vencido: `border-danger/40 bg-danger/10 text-text` (`services.expired`).

#### Monto
```tsx
<p className="mt-3 flex items-baseline gap-1.5">
  <span className="text-lg font-semibold tabular-nums whitespace-nowrap">{money(item.suggested_amount, item.currency_id)}</span>
  <span className="text-sm text-text-secondary whitespace-nowrap">{t(item.frequency === 'monthly' ? 'frequency.monthly' : 'frequency.yearly')}</span>
</p>
```

#### Filas de detalle
```tsx
<dl className="mt-2 space-y-1.5 border-t border-border pt-2">
  <div className="flex flex-wrap items-baseline justify-between gap-x-3 gap-y-0.5">
    <dt className="text-sm text-text-secondary">{t('services.policy_number')}</dt>
    <dd className="ml-auto text-right text-sm font-medium break-all tabular-nums">{value}</dd>
  </div>
</dl>
```

| Fila | Clave i18n | Valor | Visible si |
|---|---|---|---|
| Póliza | `services.policy_number` (existe) | `item.policy_number` | `trim() !== ''` |
| Nº aseguradora | `services.insurer_number` (existe) | `item.insurer_number` | `trim() !== ''` |
| Certificado | `services.certificate` (existe) | `item.certificate` | `trim() !== ''` |
| Vigencia | `autos.insurance_validity` (**nueva**) | `start_date` + (` → ` + `end_date` si existe); si solo hay `end_date`, se muestra esa fecha | `item.start_date` o `item.end_date` |
| Costo del año | `autos.insurance_year_cost` (existe) | `money(cost.yearTotal, item.currency_id)` | `cost` definido |
| Último pago | `autos.insurance_last_payment` (existe) | `money(cost.lastPayment)` + ` · ` + `lastPaymentDate.slice(0,10)` | `cost.lastPayment !== undefined` |

- Valores de dinero y fecha: `whitespace-nowrap tabular-nums`.
- Identificadores: `break-all` para evitar overflow, sin `truncate` (no se oculta información).

#### Aviso (`isDestination`)
```tsx
<div role="note" className="mt-3 flex gap-2 rounded-ios-sm border border-warning/40 bg-warning/5 p-3">
  <Icon name="warning" className="mt-0.5 h-4 w-4 flex-shrink-0 text-warning" aria-hidden />
  <p className="text-sm text-text">{t('autos.insurance_locked_hint')}</p>
</div>
```
- `role="note"` porque es información contextual estática, no un mensaje de estado: **no** lleva `aria-live` ni `role="status"`.

#### Encabezado de grupo
```tsx
<div className="flex items-center gap-2 min-w-0">
  <Icon name="building" className="h-4 w-4 flex-shrink-0 text-text-secondary" />
  <span className="truncate text-sm font-semibold text-text-secondary">{instName}</span>
  <span className="flex-shrink-0 rounded-full bg-bg px-2 py-0.5 text-sm text-text-secondary ring-1 ring-border">{items.length}</span>
</div>
```
- Se elimina `bg-gray-100 text-gray-600 dark:bg-[#2c2c2e] dark:text-gray-400` (hardcodeado) por tokens.
- La agrupación usa `item.institution_name.trim()` como clave (sin literal hardcodeado) y la etiqueta se resuelve al renderizar: `instName || t('autos.insurance_no_institution')`. El `key` del grupo usa `instName || '__none__'`.

#### Claves i18n nuevas (`frontend/public/i18n/es.json` y `en.json`, paridad)

| Clave | es | en |
|---|---|---|
| `autos.insurance_validity` | `Vigencia` | `Validity` |
| `autos.insurance_no_institution` | `Sin institución` | `No institution` |
| `autos.insurance_list_empty` | `No hay seguros asociados` | `No insurance policies linked` |
| `autos.insurance_delete_title` | `Eliminar seguro` | `Delete insurance` |
| `autos.insurance_delete_subtitle` | `¿Eliminar «{name}» de este auto?` | `Remove «{name}» from this car?` |

> No se crean claves duplicadas: cobertura, póliza, aseguradora, certificado, frecuencia, inactivo y vencido ya existen en `services.*` y `frequency.*`.

### 5.5 Archivos afectados

| Archivo | Cambio |
|---|---|
| `frontend/src/components/auto/AutoInsuranceCard.tsx` | **Nuevo**: card apilada de una columna |
| `frontend/src/components/CardMenu.tsx` | Prop opcional `size?: 'sm' \| 'lg'` (44 px) |
| `frontend/src/pages/AutoShowPage.tsx` | Bloque `seguros`: encabezado de grupo, toolbar y `map` al nuevo componente |
| `frontend/public/i18n/es.json` | 5 claves nuevas |
| `frontend/public/i18n/en.json` | 5 claves nuevas |
| `frontend/src/i18n/*.json` | **No editar**: lo regenera `scripts/sync-i18n.cjs` en el build |

Sin cambios en Go, `migrations/`, `docs/mcp/` ni `docs/rules/`.

### 5.6 Dependencias

- **Internas**: `components/Icons`, `components/CardMenu`, `stores/i18nStore`, `types` (`AutoService`), `utils/currency` (ya usado por la página).
- **Externas**: ninguna nueva.

---

## 6. Impacto en tools MCP

| Tool | ¿Afectada? | Motivo / ruta de dependencia | Contrato |
|---|---|---|---|
| `autos_insurance_register` | No | La spec solo cambia el render en `frontend/src/pages/AutoShowPage.tsx` y un componente de `frontend/src/components/auto/`. La cadena `autos/insurance.go` → `internal/mcp/api/autos.go` → `POST /api/autos/{id}/services` → `auto_service_handlers.go` → `services/auto_service.go` → `storage/auto_service.go` → `auto_services` no se toca | Sin cambios |
| `autos_list`, `autos_create`, `autos_update` | No | No se modifica `auto_handlers.go`, `services/auto.go` ni `storage/auto.go`; la card solo consume `GET /api/autos/{id}` y `GET /api/autos/{id}/services` | Sin cambios |
| `autos_maintenance_register`, `autos_inspection_register`, `auto_inspections_list/update/delete` | No | Pestañas y archivos distintos; SPEC-169 los trabaja en otra rama | Sin cambios |
| `bills_list`, `bills_generate`, `bills_pay`, `bills_by_month`, `bills_summary`, `bills_projection` | No | La card sigue leyendo `api.bills.list(service_id)` sin cambios de contrato; solo cambia cómo se formatea el resultado | Sin cambios |
| `services_create`, `services_update`, `services_get`, `services_delete`, `entities_search` | No | Los campos `suggested_amount`, `start_date`, `end_date`, `policy_number`, `insurer_number` conservan su semántica; solo cambia su presentación | Sin cambios |

**Ruta de dependencia del cambio**: `AutoShowPage`/`AutoInsuranceCard` (frontend) ← `GET /api/autos/{id}/services` y `GET /api/services/{id}/bills` (consumo de solo lectura). Ningún archivo del frontend figura en `docs/mcp/tools/impact.json` ni en `shared.affects_all` (`scripts/mcp-impact/main.go:500-521`), por lo que el análisis no detecta tools afectadas.

**Evidencia de guardrail**:
```text
$ ./scripts/check-mcp-impact.sh --files frontend/src/pages/AutoShowPage.tsx frontend/public/i18n/es.json frontend/public/i18n/en.json
[mcp-impact] sin tools afectadas
EXIT=0
```

**Validación subagente**: `explore` — sesión `ses_dd9d7a9e4ffdkxi0VOBO0vtcA0` — veredicto: **ninguna tool MCP afectada**; el cambio queda por encima de la capa de tools y no altera `contracts.json` ni `docs/mcp/tools/impact.json`.

**Manifest**: `docs/mcp/tools/impact.json`  
**Contrato**: `docs/mcp/tools/contracts.json`  
**Docs MCP**: `docs/mcp/tools/autos.md` (sin cambios: `autos_insurance_register` sigue documentada igual)

### 6.1 Cobertura CRUD

**Sin entidades CRUD.** La spec no crea ni modifica entidades, campos ni migraciones; `auto_services` no cambia y por lo tanto no se modifica `docs/mcp/tools/crud-coverage.json`. `./scripts/check-mcp-crud-coverage.sh --check-map` permanece verde (7 entidades cubiertas).

---

## 7. Criterios de Aceptación

> IDs canónicos por dominio, auditables con `grep`. Todos se verifican a **360 px** y **390 px**, en tema **oscuro** y **claro**, con datos sintéticos.

### 7.1 Funcionales

- [x] **CA-UI-INSURANCE-SINGLE-COLUMN**: La card de cada seguro ocupa una sola columna; no existe un contenedor flexible de dos columnas con `max-w-[45%]` ni `pr-8` dentro de la pestaña.
- [x] **CA-UI-INSURANCE-HEADER**: El encabezado muestra ícono de 32 px, título con hasta 2 líneas (`line-clamp-2`) y el menú «⋮» a la derecha; con el título `Seguro Autos — Cobertura amplia` en 360 px no se trunca antes de la segunda línea.
- [x] **CA-UI-INSURANCE-CHIP**: El chip `Daños a terceros` se renderiza en una sola línea (`getClientRects().length === 1` / sin wrap visual) y no empuja al menú fuera de la card.
- [x] **CA-UI-INSURANCE-AMOUNT**: `$54.63` aparece destacado y `Mensual` visible en la misma fila o inmediatamente debajo, sin partirse.
- [x] **CA-UI-INSURANCE-ROWS**: Existen filas etiqueta→valor para Póliza, Nº aseguradora, Vigencia, Costo del año y Último pago; el valor queda en la misma línea que la etiqueta o, si no cabe, en una segunda línea alineada a la derecha (nunca partido internamente).
- [x] **CA-UI-INSURANCE-NO-EMPTY-LABELS**: Con `policy_number = ""` y `insurer_number = ""`, esas filas no aparecen; no queda ningún texto «Póliza:» o «Aseguradora:» sin valor. Con ambos con valor, se muestran en la misma línea que la etiqueta.
- [x] **CA-UI-INSURANCE-NOWRAP**: `2026-05-23 → 2027-05-22` y `$54.58 · 2026-11-08` se muestran completos, sin corte de la fecha ni salto de línea interno.
- [x] **CA-UI-INSURANCE-CALLOUT**: Con un seguro que es destino del servicio, el mensaje aparece al final, a ancho completo, en un bloque `role="note"` con ícono (`aria-hidden`) y fondo sutil separado de los datos; sin ese caso, el bloque no existe y no hay `aria-live` espurio.
- [x] **CA-UI-INSURANCE-VIGENCIA**: Con `start_date` y `end_date` se muestra `2026-05-23 → 2027-05-22`; con solo `end_date`, se muestra esa fecha; sin ninguna, la fila no aparece.
- [x] **CA-UI-INSURANCE-SEMANTICS**: La card es `<article>`, el título `<h3>`, los detalles `<dl>`/`<dt>`/`<dd>`, y los chips y badges incluyen texto (no solo color).
- [x] **CA-UI-INSURANCE-GROUP-HEADER**: No hay una fila vacía con solo el menú arriba del primer grupo: con un grupo, el menú comparte fila con «ASSA (1)»; con dos grupos, la barra del menú queda a `mb-2` y ningún encabezado de grupo queda desalineado.
- [x] **CA-UI-INSURANCE-TOUCH44**: Los botones «⋮» (grupo y card) tienen caja de 44×44 px (`getBoundingClientRect()` ≥ 44 en ambos ejes) y su menú abre y cierra igual que antes.
- [x] **CA-UI-INSURANCE-FONT14**: Ningún texto visible de la card usa `text-xs`; el mínimo computado es 14 px.
- [x] **CA-UI-INSURANCE-TOKENS**: La pestaña no contiene `bg-gray-100`, `dark:bg-[#2c2c2e]`, `bg-amber-100`, `bg-green-100`, `bg-red-100`, `text-gray-*` ni colores hex; todo usa tokens (`border-border`, `bg-bg`, `bg-card`, `text-text`, `text-text-secondary`, `bg-warning/10`, `border-warning/40`, `bg-danger/10`, `bg-success/10`).
- [x] **CA-UI-DARKMODE**: En oscuro, texto principal y secundario, chips y aviso son legibles (contraste ≥4.5:1 medido o verificado con DevTools) y no hay fondos blancos ni grises claros.
- [x] **CA-UI-I18N**: Toda cadena visible de la pestaña pasa por `t()`; `npm run check:i18n` pasa; `autos.insurance_validity`, `autos.insurance_no_institution` y `autos.insurance_list_empty` existen en `es.json` y `en.json`; con idioma `en` no aparece texto en español.
- [x] **CA-UI-LIST-PATTERN**: La pestaña sigue siendo una lista de cards con menú de 3 puntos; no hay formularios inline.
- [x] **CA-UI-CREATE-MENU**: La única acción de alta es el `CardMenu` de 3 puntos; no hay botón «Crear» ni «+» suelto en el header ni en el estado vacío.
- [x] **CA-UI-EDIT-LABEL**: Las opciones del menú usan `app.edit` («Editar») y `app.delete` («Eliminar»).
- [x] **CA-UI-TABS**: El tab bar y el contador de seguros no cambian.
- [x] **CA-UI-STYLE**: La card usa `rounded-ios-sm`, `border-border`, `shadow` del contenedor y mantiene el patrón iOS.
- [x] **CA-UI-GUARDRAIL**: `npm run check:ui` pasa sin nuevos `<select>` ni checkbox nativos.
- [x] **CA-UX-DETAIL-ACTIONS**: Editar y Eliminar siguen exclusivamente dentro del `CardMenu`; Eliminar sigue deshabilitado con `hint` cuando el seguro es destino del servicio.
- [x] **CA-UX-DETAIL-READONLY**: La card no contiene inputs, selects, textareas ni botones Guardar/Cancelar.
- [x] **CA-UX-EMPTY**: Sin seguros, se muestra el estado vacío con su texto traducido; no queda un espacio en blanco sin explicación.
- [x] **CA-ARCH-STACK**: No se agregan dependencias a `frontend/package.json` ni a `go.mod`.
- [x] **CA-ARCH-IHOST**: No se agregan procesos, endpoints ni requerimientos de red.
- [x] **CA-SEC-SYNTHETIC**: Los ejemplos de la spec y las capturas usan datos `demo-*` (`ASSA`, `POL-DEMO-0001`, montos `$54.63`/`$382.31`).
- [x] **CA-DELIV-WORKTREE**: Los cambios se commitean en `feature/SPEC-171` desde `/home/paulomcnally/github/p40la-ihost-spec-171`.
- [x] **CA-DELIV-COMMIT**: El commit de la spec respeta `SPEC-171: descripción` y no incluye código.
- [x] **CA-DELIV-MCP-IMPACT**: La sección 6 declara cada tool candidata y contiene `Validación subagente:` con sesión y veredicto.
- [x] **CA-DELIV-MCP-CRUD**: La sección 6.1 declara «Sin entidades CRUD» y `crud-coverage.json` no cambia.

### 7.2 No funcionales

- [x] **CA-NF-BUILD**: `npm run build` (que corre `check:ui`, `check:i18n`, `check:numbers`, `sync-i18n`, `tsc -b` y `vite build`) termina sin errores.
- [x] **CA-NF-GO**: `go build ./...` y `go test ./...` pasan (no se esperan cambios, pero el gate es obligatorio).
- [x] **CA-NF-NO-REGRESSION**: Las otras pestañas del detalle (Finanzas, Alquileres, Mantenimientos, Inspecciones) se renderizan sin cambios visibles y sin errores de consola.
- [x] **CA-NF-PERF**: El tamaño del bundle JS no crece más de 1 KB gzip respecto de `main`.

### 7.3 Testing

- **Unit tests**: no hay runner de componentes React. Sí existen tests de utilidades con `node:test` en `frontend/tests/*.test.ts` (se ejecutan con `node --test frontend/tests/*.test.ts`). Si el Developer extrae un helper puro (por ejemplo, formatear la vigencia o resolver la etiqueta de frecuencia), puede cubrirlo ahí; no es obligatorio para esta spec.
- **Integration tests**: `npm run build` + `scripts/check-server.sh` + login con `scripts/create-test-user.sh`.
- **E2E / manual**: crear un auto sintético con dos seguros (uno activo «Daños a terceros», uno inactivo «Full cover»), uno con póliza/aseguradora vacías y uno con `isDestination`; revisar en 360 px y 390 px, oscuro y claro, con el idioma en `es` y `en`.
- **Carga/Performance**: no aplica; el volumen esperado es de pocas pólizas por vehículo.

---

## 8. Plan de Implementación

### 8.1 Fases

| Fase | Descripción | Estimación | Dependencias |
|---|---|---|---|
| 0 | Rebasar `feature/SPEC-171` sobre `main` (incluye SPEC-168 y, si ya está, SPEC-169) y confirmar que `AutoShowPage.tsx` compila | 0.1 día | Merge de SPEC-169 (coordinado; no bloquea empezar por el componente) |
| 1 | `CardMenu`: prop `size` opcional con `lg` = 44 px; verificar que ningún call site cambie | 0.25 día | Ninguna |
| 2 | `AutoInsuranceCard.tsx`: layout de una columna, chips, monto, `dl`, aviso; i18n | 1 día | Fase 1 |
| 3 | `AutoShowPage.tsx`: encabezado de grupo/toolbar (ADR-002), `map` al componente, estado vacío, eliminar literales | 0.5 día | Fase 2 |
| 4 | Claves i18n en `es.json`/`en.json` y build (`sync-i18n`) | 0.25 día | Fase 2 |
| 5 | Verificación manual 360/390 px, oscuro/claro, es/en; guardrails y commit | 0.5 día | Fases 1-4 |

### 8.2 Milestones

1. **MVP**: card en una columna con encabezado, monto, filas y aviso; sin literales hardcodeados.
2. **V1.0**: además, 44 px de área táctil, encabezado de grupo alineado y verificación completa en ambos temas e idiomas.

---

## 9. Riesgos y Mitigaciones

| Riesgo | Probabilidad | Impacto | Mitigación |
|---|---|---|---|
| Conflicto de merge con SPEC-169 (mismo `AutoShowPage.tsx`) | Media | Medio | Los hunks son disjuntos (SPEC-169 toca imports/estado y la pestaña «Inspecciones»; esta spec, «Seguros»), pero SPEC-169 tiene cambios **sin commitear**. ADR-001 reduce el diff a un import + el bloque `seguros`. Rebasar sobre `main` después del merge de SPEC-169 y re-ejecutar el build |
| Inconsistencia con el tab «Pólizas» de `BillsPage.tsx:216-229`, que duplica el patrón viejo | Alta | Bajo | Fuera de alcance (§10.4). El componente `AutoInsuranceCard` queda preparado para reutilizarse en una spec de seguimiento |
| `whitespace-nowrap` provoca overflow con montos o pólizas largas | Media | Medio | Filas con `flex-wrap` + `ml-auto` en el valor; identificadores con `break-all`; probar con `$1,234,567.89` y póliza de 40 caracteres |
| Cambio en `CardMenu` afecta otras pantallas | Baja | Alto | Prop opcional con default igual al comportamiento actual; `grep -rn "<CardMenu"` y revisión de las pantallas principales |
| Contraste insuficiente de chips en tema claro | Media | Medio | ADR-004: texto `text-text` sobre tinte; verificar con DevTools en claro y oscuro |
| i18n editado en `frontend/src/i18n` (generado) | Media | Bajo | Editar solo `frontend/public/i18n/`; el build sincroniza y `check:i18n` valida paridad |
| QA con datos reales | Baja | Alto | `SEC-SYNTHETIC`: usar solo datos `demo-*`; capturas sin PII |
| El menú de alta en la fila del grupo confunde con varias instituciones | Baja | Bajo | ADR-002: con ≥2 grupos el menú vuelve a una barra propia |

---

## 10. Notas y Referencias

### 10.1 Supuestos y validaciones

| # | Supuesto / decisión | Estado |
|---|---|---|
| S1 | Filas sin valor se **ocultan** (no se muestra «—») | Asumido; ADR-003 |
| S2 | «Aseguradora» se rotula con `services.insurer_number` («Nº aseguradora») | Asumido; ADR-007 |
| S3 | El Certificado se conserva como fila opcional | Asumido; ADR-006 |
| S4 | El menú de alta se fusiona con el encabezado de grupo solo con un grupo | Asumido; ADR-002 |
| S5 | La card inactiva no usa `opacity` | Asumido; REQ-014 (contraste) |
| S6 | No se agrega runner de tests de frontend | Asumido; no existe en el repo y excede el alcance |

> Ningún supuesto bloquea la implementación: todos tienen una opción conservadora y reversible con un cambio localizado.

### 10.2 Validación con subagentes

| Subagente | Sesión | Alcance | Resultado |
|---|---|---|---|
| `explore` | `ses_dd9d7a9e5ffeWuNvYBx3gkJTGp` | Mapa del código, tipos, tokens, i18n, patrones y conflicto con SPEC-169 | Ver §4.1 |
| `general` | `ses_dd9d7a9e4ffeW0eodtMPeJsN10` | Buenas prácticas externas (HIG, Material, WCAG, MDN) | Ver §4.4 |
| `explore` | `ses_dd9d7a9e4ffdkxi0VOBO0vtcA0` | Impacto en tools MCP | Ninguna tool afectada (§6) |

### 10.3 Referencias

- Reglas: `docs/rules/00-index.md`, `20-ui.md`, `30-ux.md`, `50-security.md`, `60-testing.md`, `70-delivery.md`.
- Spec previa: `docs/specs/SPEC-167-servicios-asociados-casas-o-vehiculos.md`.
- Componentes: `frontend/src/components/CardMenu.tsx`, `frontend/src/components/auto/AutoFinancesTab.tsx`, `frontend/src/components/Icons.tsx`.
- i18n: `frontend/public/i18n/{es,en}.json`, `frontend/scripts/sync-i18n.cjs`, `frontend/scripts/check-i18n-keys.cjs`.
- Issue raíz: AGE-48 (`f105e550-668c-4a9e-823f-089f59c3ea87`).
- Worktree: `/home/paulomcnally/github/p40la-ihost-spec-171` (`feature/SPEC-171`).

### 10.4 Fuera de alcance y deuda detectada

| Ítem | Motivo para no incluirlo |
|---|---|
| Tab «Pólizas» de `BillsPage.tsx:216-229` (mismo bloque de cobertura/póliza/aseguradora con colores y literales viejos) | El pedido es solo el detalle de vehículo. Se resuelve reutilizando `AutoInsuranceCard` en una spec de seguimiento |
| Migrar el menú de alta de los tabs de autos a `components/CreateMenu.tsx` (`UI-CREATE-MENU` literal) | Afecta las cinco pestañas del detalle y cambiaría el tamaño táctil actual; excede un cambio de legibilidad |
| Unificar `AddInsuranceModal` y `AddPolicyModal` (formularios duplicados) | No interviene en la card ni en este bug |
| Fallback de fecha cuando la factura pagada no tiene `paid_at` (hoy se muestra solo el monto) | Requiere decidir formato (`YYYY-MM` vs `YYYY-MM-DD`); no es un dato nuevo pero sí una regla de negocio |
| Refresco de `serviceCosts` al volver de otra pestaña | Comportamiento preexistente, no reportado |

---

## 11. Historial de Cambios

| Fecha | Autor | Descripción |
|-------|-------|-------------|
| 2026-11-29 | Arquitecto de Specs (Paperclip) | Creación inicial de la especificación (modo solo spec draft) |
| 2026-11-29 | Arquitecto de Specs (Paperclip) | Issue de GitHub [#174](https://github.com/paulomcnally/p40la-ihost/issues/174); spec lista para revisión, sin tarea de Developer |
| 2026-11-29 | opencode | Implementación (`97ecc48d`), merge a `main` (`eea80e5b`) y release sin `release.sh`: build, go test y verificación visual 360/390 px en oscuro/claro y es/en; se agregan 2 claves i18n para el modal de borrado; sin bump ni tag por instrucción del usuario |
