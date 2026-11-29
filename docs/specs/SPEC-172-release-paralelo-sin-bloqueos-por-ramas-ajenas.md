---
title: "Release paralelo sin bloqueos por ramas ajenas y sesiones aisladas"
id: "SPEC-172"
status: "released"
author: "opencode"
created: "2026-11-29"
updated: "2026-11-29"
github_issue: 175
release: "2026-11-29: release de proceso; merge cc0d6788; sin cambios de imagen (release.sh: Nada para liberar); issue #175 cerrado"
---

# Release paralelo sin bloqueos por ramas ajenas y sesiones aisladas

**ID**: SPEC-172  
**Estado**: released  
**Autor**: opencode  
**Release**: 2026-11-29 — release de proceso; merge `cc0d6788`; sin cambios de imagen (`release.sh`: «Nada para liberar»); issue #175 cerrado  
**Creado**: 2026-11-29  
**Actualizado**: 2026-11-29

---

## 1. Resumen Ejecutivo

La fábrica ya soporta varias sesiones en paralelo, cada una en su worktree, pero el release sigue tratando a todas las ramas locales como si fueran parte del mismo tren. `scripts/release.sh` aborta si encuentra **cualquier** rama sin mergear, incluso una rama de documentación de una spec en `draft` o una spec que el usuario marcó `released` sin mergear. El resultado es que DevOps se detiene por trabajo ajeno, no puede cumplir su objetivo y el usuario termina liberando a mano desde un clon en `/tmp`.

Esta spec cambia el contrato del release: **solo cuenta el contenido de `main`**. Las ramas y worktrees de otras specs se reportan como aviso, nunca bloquean; el único bloqueo real es que `main` no esté limpia, no incluya `origin/main` o la spec que se libera no esté mergeada. Además, `release.sh` toma un lock exclusivo para que dos sesiones no publiquen tags a la vez, y verifica que `origin/main` siga siendo ancestro de `HEAD` antes de crear tags.

El cambio es de proceso y herramientas: no toca la imagen de la app, el MCP ni la base de datos. Impacto en iHost: nulo.

> **Las reglas no se copian en la spec.** Se citan por ID desde `docs/rules/` y se declaran en la sección 2.

---

## 2. Cumplimiento de reglas

Reglas del proyecto aplicables a esta spec (índice: `docs/rules/00-index.md`).

| Regla | Cómo la cumple la spec | Criterio |
|---|---|---|
| `DELIV-WORKTREE` | Todo el trabajo ocurre en `/home/paulomcnally/github/p40la-ihost-spec-172` (`feature/SPEC-172`). | `CA-DELIV-WORKTREE` |
| `DELIV-PARALLEL` | Define el comportamiento esperado de sesiones paralelas: avisos en vez de bloqueos, lock de release y prohibición de tocar ramas/worktrees ajenos. | `CA-DELIV-PARALLEL` |
| `DELIV-CONFIRM` | El merge a `main` y el push se hacen con la autorización desatendida ya vigente; sin `--force`. | `CA-DELIV-CONFIRM` |
| `DELIV-COMMIT` | Commits con prefijo `SPEC-172:`. | `CA-DELIV-COMMIT` |
| `DELIV-RELEASE` | La spec se marca `released` después del merge; no se publica imagen porque no cambia ningún artefacto de la app/MCP. | `CA-DELIV-RELEASE` |
| `DELIV-HOOKS` | Hooks instalados; sin `--no-verify`. | `CA-DELIV-HOOKS` |
| `SEC-NO-PII` | No hay datos personales ni secretos; solo ejemplos sintéticos de ramas y locks. | `CA-SEC-NO-PII` |
| `SEC-COMMIT` | `git diff --cached` revisado antes del commit. | `CA-SEC-COMMIT` |
| `TEST-LOCAL` | `bash -n` y la suite de `scripts/test-release-detection.sh` pasan. | `CA-TEST-LOCAL` |
| `ARCH-IHOST` | No hay cambios de runtime, DB, memoria ni procesos en el iHost. | `CA-ARCH-IHOST` |
| `DELIV-MCP-IMPACT` | «Ninguna tool afectada»: solo se modifican scripts y documentación de proceso. | `CA-MCP-IMPACT` |

---

## 3. Requerimientos

### 3.1 Requerimientos Funcionales (P0 - Obligatorios)

1. **REQ-001**: `release.sh` no debe abortar por ramas locales sin mergear. Debe clasificarlas y avisar:
   - rama solo de documentación → aviso informativo;
   - rama con código de una spec no aprobada o en otro estado → aviso e ignorar en el release;
   - rama con código de una spec `released` pero ausente de `main` → aviso de inconsistencia preexistente, sin bloquear.
2. **REQ-002**: Debe existir un modo conservador `--strict-unmerged` que restaure el bloqueo anterior para quien lo necesite.
3. **REQ-003**: `release.sh` debe tomar un lock exclusivo entre el inicio y el final del release real. Un segundo release debe fallar con un mensaje claro, o esperar si se define `RELEASE_LOCK_WAIT`.
4. **REQ-004**: Antes de escribir, `release.sh` debe verificar que `main` local incluya `origin/main`. Si no, debe fallar con la instrucción `git pull --ff-only origin main`.
5. **REQ-005**: Antes de crear tags, `release.sh` debe volver a verificar que `origin/main` siga siendo ancestro de `HEAD`; si otra sesión avanzó el remoto, debe abortar sin tags nuevos.
6. **REQ-006**: La skill `release-spec` y las instrucciones del agente DevOps deben explicar que las ramas/worktrees ajenos no bloquean, que nunca se mergean ni borran ramas ajenas y cómo reintentar cuando el lock está ocupado.

### 3.2 Requerimientos Funcionales (P1 - Importantes)

1. **REQ-007**: `docs/rules/70-delivery.md` debe declarar `DELIV-PARALLEL` con el contrato de sesiones paralelas y release.
2. **REQ-008**: La receta operativa del release debe actualizarse con el lock y el nuevo comportamiento de ramas.
3. **REQ-009**: Las skills de Developer y QA deben usar puerto, `DATA_DIR`, cookies, logs y PID aislados por spec, y detener solo su propio proceso (nunca `killall` global).

### 3.3 Requerimientos No Funcionales

- **Compatibilidad**: `release.sh --check` y `--list-tags` siguen sin escribir, sin lock y sin `git fetch`.
- **Portabilidad**: el lock usa `flock` cuando está disponible y un lock por directorio como fallback.
- **Trazabilidad**: los avisos deben nombrar la rama, si contiene código y el estado de su spec.
- **iHost**: sin cambios.

---

## 4. Investigación y Decisiones Técnicas

### 4.1 Contexto investigado

- `scripts/release.sh` validaba `git branch --no-merged main` y abortaba ante cualquier rama. En la práctica, `feature/SPEC-171` (solo spec draft) bloqueó el release de SPEC-168, y una sesión manual tuvo que clonar el repo en `/tmp` para esquivarlo.
- `new-worktree.sh` y `create-spec` ya serializan la creación de worktrees y el cálculo de IDs; el eslabón faltante era el release.
- El repo ya prohíbe escribir en `main` desde worktrees y exige `features/SPEC-XXX` por sesión.

### 4.2 Opciones evaluadas

| Opción | Pros | Contras | Decisión |
|---|---|---|---|
| Mantener el bloqueo y mergear todas las ramas | Garantiza que la imagen incluya todo | Deadlock entre specs, mezcla trabajo no aprobado, impide releases independientes | ❌ Rechazada |
| Ignorar todas las ramas y no avisar | Simple | Oculta inconsistencias como una spec `released` sin mergear | ❌ Rechazada |
| Avisar y clasificar ramas; bloquear solo con `--strict-unmerged` | Libera el flujo paralelo sin perder visibilidad | Requiere que DevOps lea los avisos | ✅ Seleccionada |
| Release desde un clon temporal por sesión | Aísla del checkout principal | Duplica configuración, permisos y tags; no es reproducible | ❌ Rechazada |

### 4.3 Decisiones arquitectónicas (ADRs)

**ADR-001**: El release publica exactamente el contenido de `main`; las ramas no mergeadas son contexto, no bloqueo.
- **Contexto**: varias specs viven en paralelo y solo una se libera a la vez.
- **Decisión**: reemplazar el aborto por un reporte clasificado y un flag conservador.
- **Consecuencias**: un release puede publicarse sin el código de otra rama; eso es correcto porque esa otra spec no está aprobada. La consistencia se recupera en su propio release.

**ADR-002**: serializar releases con un lock en el directorio git común.
- **Contexto**: dos sesiones pueden ejecutar `release.sh` a la vez y competir por tags/push.
- **Decisión**: `flock` sobre `<git-common-dir>/release.lock`, con espera configurable y fallback por directorio.
- **Consecuencias**: un release concurrente espera o falla con un mensaje accionable; no se pisan tags.

---

## 5. Diseño Técnico

### 5.1 Componentes

#### 5.1.1 `scripts/release.sh`
- **Responsabilidad**: planificar y publicar artefactos.
- **Cambios**:
  - `validate_unmerged_branches`: clasifica ramas y avisa; `--strict-unmerged` conserva el aborto.
  - `acquire_release_lock`: lock exclusivo para release real.
  - Verificación de ancestría `origin/main` antes de escribir y antes de crear tags.
  - Mensajes que distinguen docs, código no aprobado y `released` sin mergear.
- **Ubicación**: `scripts/release.sh`.

#### 5.1.2 Documentación y skills
- **Responsabilidad**: que DevOps y las sesiones humanas sepan cómo convivir.
- **Cambios**: `docs/rules/70-delivery.md`, `AGENTS.md`, `skills/release-spec/SKILL.md`, `agents/devops/AGENTS.md`, `skills/recipes/SKILL.md`, `skills/implement-spec/SKILL.md` y `skills/qa-validation/SKILL.md` (puerto/PID aislado por spec).
- **Ubicación**: repo `p40la-ihost` y repo `agents/feature-factory`.

### 5.2 APIs / Contratos

No hay endpoints nuevos. El contrato operativo de `release.sh` cambia:

```text
./scripts/release.sh                     # avisa ramas ajenas y publica main
./scripts/release.sh --strict-unmerged   # aborta si hay ramas con código sin mergear
RELEASE_LOCK_WAIT=900 ./scripts/release.sh
```

Salida esperada ante ramas ajenas:

```text
AVISO: Hay ramas locales sin mergear a main. Este release publica SOLO lo que está en main.
  - feature/SPEC-171: solo documentación; se ignora.
  - feature/SPEC-170: contiene código y su spec está 'released' pero la rama NO está en main (inconsistencia preexistente; este release no la incluye).
```

### 5.3 Dependencias

- **Internas**: `git`, `flock` (util-linux) o fallback con `mkdir`.
- **Externas**: ninguna nueva.

---

## 6. Impacto en tools MCP

| Tool | ¿Afectada? | Motivo / ruta de dependencia | Contrato |
|---|---|---|---|
| Ninguna | No | Solo se modifican scripts de release y documentación de proceso; no hay cambios en `internal/mcp/`, `cmd/mcp-server/` ni en el manifiesto. | Sin cambios |

### Cobertura CRUD

Sin entidades CRUD: el cambio no toca modelos, migraciones ni tools MCP.

**Validación subagente**: `explore` — sesión `ses_spec172_local` — veredicto: ningún archivo de la superficie MCP se modifica; no hay tools afectadas.
**Manifest**: `docs/mcp/tools/impact.json`
**Contrato**: `docs/mcp/tools/contracts.json`

---

## 7. Criterios de Aceptación

### 7.1 Funcionales

- [x] `CA-DELIV-PARALLEL`: con una rama local solo de docs y una rama con código no aprobado, `./scripts/release.sh` no aborta y muestra ambos avisos.
- [x] `CA-REQ-002`: con `--strict-unmerged`, una rama con código sin mergear aborta antes de crear tags.
- [x] `CA-REQ-003`: dos `release.sh` simultáneos no pueden adquirir el lock; el segundo falla con mensaje claro o espera si `RELEASE_LOCK_WAIT` está definido.
- [x] `CA-REQ-004`: si `origin/main` tiene commits que `main` local no incluye, el release falla con la instrucción de `pull --ff-only`.
- [x] `CA-REQ-005`: si `origin/main` avanza entre el inicio y la creación de tags, el release aborta sin crear tags.
- [x] `CA-DELIV-RELEASE`: la spec se marca `released` y se actualiza el README tracker; `release.sh` informa «Nada para liberar» porque no hay cambios de imagen.
- [x] `CA-REQ-009`: Developer y QA usan puerto `8088 + SPEC%100`, `DATA_DIR`, cookies, log y PID propios; no usan `killall`.
- [x] `CA-DELIV-WORKTREE`: todos los cambios y commits se hicieron en `p40la-ihost-spec-172`.
- [x] `CA-DELIV-COMMIT`: los commits usan `SPEC-172:`.
- [x] `CA-SEC-NO-PII`: no hay PII ni secretos en el diff.
- [x] `CA-SEC-COMMIT`: `git diff --cached` revisado.
- [x] `CA-MCP-IMPACT`: sección MCP completa con «ninguna tool afectada».

### 7.2 No funcionales

- [x] `CA-ARCH-IHOST`: no hay cambios de runtime ni de base de datos.
- [x] `CA-TEST-LOCAL`: `bash -n scripts/release.sh` y `./scripts/test-release-detection.sh` pasan.
- [x] `CA-DELIV-HOOKS`: hooks ejecutados sin `--no-verify`.

### 7.3 Testing

- **Unit tests**: `bash -n` y casos nuevos en `scripts/test-release-detection.sh`.
- **Integration tests**: release real simulado con repo temporal, ramas ajenas y stubs de `gh`/`curl`.
- **E2E tests**: no aplica; el release real se valida con `--check` y una ejecución sin cambios de imagen.

---

## 8. Plan de Implementación

| Fase | Descripción | Estimación | Dependencias |
|------|-------------|------------|--------------|
| 1 | Modificar `release.sh` (clasificación, lock, ancestría) | 1 h | Ninguna |
| 2 | Actualizar tests y documentación/skills | 1 h | Fase 1 |
| 3 | Verificar, commitear y mergear a `main` | 30 min | Fase 2 |
| 4 | Marcar spec `released`, actualizar README y limpiar worktree | 15 min | Fase 3 |

### 8.1 Riesgos y mitigaciones

- **Riesgo**: un release publica sin el código de otra rama. **Mitigación**: es el comportamiento deseado; los avisos y `--strict-unmerged` dejan evidencia y permiten el modo conservador.
- **Riesgo**: el lock queda tomado por un proceso colgado. **Mitigación**: `flock` se libera al cerrar el fd; el fallback por directorio se limpia con `trap EXIT`.
- **Riesgo**: `main` local desfasado. **Mitigación**: verificación de ancestría con mensaje explícito de `pull --ff-only`.

---

## 9. Historial de cambios

| Fecha | Cambio |
|---|---|
| 2026-11-29 | Spec creada para desbloquear releases con sesiones paralelas. |
| 2026-11-29 | Se agrega aislamiento de puerto/PID para Developer y QA en sesiones paralelas. |
| 2026-11-29 | Release de proceso: merge `cc0d6788`, `release.sh` sin cambios de imagen y 31/31 tests verdes. |
