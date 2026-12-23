---
title: "Actualización automática de imágenes Docker en el iHost vía Chrome/CDP"
id: "SPEC-190"
status: "released"
author: "opencode"
created: "2026-12-11"
updated: "2026-12-23"
release: "v0.5.45 — 2026-12-11 — merge d6a7f2ad"
github_issue: 193
---

# Actualización automática de imágenes Docker en el iHost vía Chrome/CDP

**ID**: SPEC-190  
**Estado**: released  
**Release**: código en `main` desde el merge `d6a7f2ad` (incluido en app `v0.5.45`; `scripts/` no forma parte del contenido de la imagen, por lo que no generó bump ni tag propio) — 2026-12-11  
**Autor**: opencode  
**Creado**: 2026-12-11  
**Actualizado**: 2026-12-23

---

## 1. Resumen Ejecutivo

Hoy el deploy al iHost es manual: después de que `scripts/release.sh` publica las imágenes, el usuario entra a la UI de eWeLink/iHost y actualiza los contenedores a mano. Además, al final del release el script abre Chrome con `open_url` para mostrar el run de GitHub Actions; en el entorno de Paperclip/QA se ejecuta con un `HOME` temporal, así que Chrome arranca con un perfil nuevo, pide configuración inicial y queda colgado sin mostrar nada. El release no falla, pero deja un navegador inútil y retiene el lock si hereda el descriptor `flock`.

Esta spec agrega un flujo **determinista** —sin IA, sin LLM, sin credenciales guardadas— que reutiliza la sesión del navegador del iHost para llamar a su propia API: un perfil de Chrome persistente guarda la sesión una sola vez, y `scripts/ihost-update.mjs` arranca Chrome headless, captura el `Authorization` del tráfico de la app por CDP, consulta `/api/v1/rest/docker/containers`, actualiza **solo** los contenedores del proyecto que estén en `UpdatesAvailable` y verifica el resultado. Se dispara en dos caminos: inmediato al terminar el release y como red de seguridad con un timer de systemd de usuario cada 15 minutos y al boot. El release además deja de abrir Chrome cuando corre sin sesión gráfica o dentro de un agente/CI.

El impacto en el iHost es **cero**: no se agrega nada al contenedor, no cambia el binario, no hay migraciones ni dependencias nuevas. Todo el flujo corre en la máquina del operador (la que tiene Chrome, Node y acceso a `http://ihost.local`), por lo que el stack del iHost y `ARCH-STACK` no se alteran. El único artefacto sensible es el perfil de Chrome (cookies de sesión), que vive fuera del repo con permisos `0700` y nunca se commitea.

> **Las reglas no se copian en la spec.** Se citan por ID desde `docs/rules/` y se declaran en la sección 2.

---

## 2. Cumplimiento de reglas

Reglas del proyecto aplicables a esta spec (índice: `docs/rules/00-index.md`).

| Regla | Cómo la cumple la spec | Criterio |
|---|---|---|
| `ARCH-STACK` | N/A justificado: el script corre en la máquina del operador, no en el iHost; no se agrega Node ni ninguna dependencia al runtime del add-on | `CA-ARCH-STACK` |
| `ARCH-FOLDERS` | Todo el código nuevo vive en `scripts/`; la documentación en `docs/deployment/` | `CA-ARCH-FOLDERS` |
| `ARCH-LAYERS` / `ARCH-MODULES` | N/A: no hay código Go, capas ni módulos nuevos | — |
| `ARCH-IHOST` | N/A: no cambia el binario, la imagen, el health check ni el consumo del iHost; el contenedor se reemplaza por la UI/API oficial del iHost | `CA-ARCH-IHOST` |
| `ARCH-GO` | N/A: no hay código Go en el cambio | — |
| `ARCH-MCP-TOOLS-MAP` | N/A: no se registran, renombran ni eliminan tools | `CA-DELIV-MCP-IMPACT` |
| `UI-*` (`UI-SELECT`, `UI-NUMBER-INPUT`, `UI-PHONE-INPUT`, `UI-TOGGLE`, `UI-TABS`, `UI-I18N`, …) | N/A: el cambio no toca `frontend/` ni `public/`; los guardrails de UI no aplican | — |
| `UX-*` (`UX-BACK`, `UX-MODAL`, `UX-DETAIL`, `UX-EMPTY`, …) | N/A: no se agregan pantallas, rutas ni modales en la app | — |
| `DATA-SQLITE` / `DATA-MIGRATIONS` / `DATA-PROTECTED-SCHEMA` | N/A: ninguna migración; el script no abre `data/app.db` | `CA-DATA-NO-TOUCH` |
| `DATA-NO-DROP` | El script no borra ni reemplaza `data/app.db` ni volúmenes del iHost; el update del contenedor reusa el volumen existente | `CA-DATA-NO-TOUCH` |
| `DATA-PRODCOPY` | N/A justificado: no hay consultas ni validaciones contra la DB; la validación end-to-end se hace contra el iHost real, que es el objetivo del flujo | — |
| `SEC-NO-PII` | El perfil de Chrome y el token nunca se commitean; el token vive solo en memoria y se redacta en logs; ejemplos con `demo-token` | `CA-SEC-NO-PII` |
| `SEC-SYNTHETIC` | Ejemplos y tests usan `demo-token`, `demo-container-id`, `demo@example.com` | `CA-SEC-SYNTHETIC` |
| `SEC-PRODCOPY` | N/A: no se copian DBs; la copia de perfil de Chrome es opcional, local y documentada | — |
| `SEC-COMMIT` | `git diff --cached` sin perfil, cookies, tokens ni logs | `CA-SEC-COMMIT` |
| `SEC-INCIDENT` | Si se commitea un perfil o un token: rotar la sesión del iHost, purgar del árbol y de la historia, documentar | `CA-SEC-INCIDENT` |
| `SEC-LOGS` | Logs con `Authorization: Bearer ***`; nunca se imprime el token, la cookie ni el contenido del perfil | `CA-SEC-LOGS` |
| `SEC-HOOKS` | Hooks instalados; sin `--no-verify` | `CA-DELIV-HOOKS` |
| `TEST-LOCAL` | `node --test scripts/test-ihost-update.mjs` y `bash scripts/test-release-detection.sh` pasan antes del commit | `CA-TEST-LOCAL` |
| `TEST-SERVER` | La verificación final consulta `GET http://ihost.local:8088/health` y exige `{"status":"ok"}` | `CA-UPDATE-HEALTH` |
| `TEST-KILLALL` | El script nunca usa `pkill` ni `killall`: termina únicamente el PID hijo de Chrome que él mismo lanzó | `CA-UPDATE-CLEANUP` |
| `TEST-USER-FLOW` | La validación end-to-end (login + update real) la confirma el usuario (🤖) antes de `pending_release` | `CA-TEST-USER-FLOW` |
| `DELIV-WORKTREE` | Todo el trabajo en `/home/paulomcnally/github/p40la-ihost-spec-190`, rama `feature/SPEC-190` | `CA-DELIV-WORKTREE` |
| `DELIV-CONFIRM` | La implementación no hace merge ni push; eso queda para el release con confirmación | `CA-DELIV-CONFIRM` |
| `DELIV-COMMIT` | Commits con prefijo `SPEC-190:` | `CA-DELIV-COMMIT` |
| `DELIV-RELEASE` | El disparo del update se integra en `release.sh` y no altera el orden del release ni el lock | `CA-DELIV-RELEASE` |
| `DELIV-DOCKER` | N/A: no se construyen ni publican imágenes en este cambio | — |
| `DELIV-MCP-DOCS` / `DELIV-MCP-CRUD` | N/A: no se toca superficie MCP ni entidades CRUD | `CA-DELIV-MCP-CRUD` |
| `DELIV-MCP-IMPACT` / `DELIV-MCP-IMPACT-SUBAGENT` | Sección 6 completa con veredicto «ninguna tool afectada» y validación de subagente registrada | `CA-DELIV-MCP-IMPACT` |
| `DELIV-LABELS` | Issue con `spec/draft` y transición a `spec/pending-execution` | `CA-DELIV-LABELS` |

---

## 3. Requerimientos

### 3.1 Requerimientos Funcionales (P0 - Obligatorios)

1. **REQ-001 — Flujo determinista, sin IA.** `scripts/ihost-update.mjs` es un script Node (módulo ES, sin dependencias externas) que actualiza las imágenes del iHost sin invocar ningún modelo, LLM, agente ni servicio de IA. Prohibido `fetch` a cualquier destino que no sea el iHost configurado.
2. **REQ-002 — Perfil de Chrome persistente.** El script usa un `--user-data-dir` dedicado, por defecto `${XDG_CONFIG_HOME:-$HOME/.config}/p40la/ihost-chrome-profile`, con permisos `0700` (corrige permisos si están flojos). Se niega a correr si el perfil resuelto está dentro del repositorio.
3. **REQ-003 — Chrome headless por CDP.** Lanza Chrome con `--headless`, `--remote-debugging-port=0`, `--no-sandbox`, `--no-first-run`, `--no-default-browser-check`, `--hide-crash-restore-bubble`, `--disable-sync`, `--password-store=basic`, `--disable-gpu`, `--disable-dev-shm-usage` y un `--user-data-dir` dedicado (**obligatorio**: desde Chrome 136 el debugging remoto se ignora con el perfil por defecto). **Prohibido** `--enable-automation` (infobar de automatización y `navigator.webdriver`). Antes del `spawn` elimina el `DevToolsActivePort` previo del perfil y solo acepta el endpoint si `/json/version` responde (la URL autoritativa sale de ahí), con un reintento de la conexión WebSocket; así dos corridas consecutivas sobre el mismo perfil funcionan. Descubre el puerto y el path del WebSocket leyendo las **dos líneas** de `DevToolsActivePort` del perfil (línea 1 = puerto, línea 2 = `/devtools/browser/<uuid>`), con `/json/version` como fuente autoritativa. Si el proceso Chrome muere durante el arranque, falla sin esperar los 10 s completos. El binario sale de `CHROME_BIN` o del primer ejecutable encontrado entre `google-chrome`, `google-chrome-stable`, `chromium`, `chromium-browser`.
4. **REQ-004 — Captura del token de sesión.** Habilita `Network` antes de navegar, escucha `Network.requestWillBeSent` y `Network.requestWillBeSentExtraInfo`, y captura el header `Authorization` de las requests a `/api/v1/rest/`. Espera con timeout (20 s, un reintento con `Page.reload`) y, si no aparece, falla con mensaje que indica `scripts/ihost-login.sh` y código de salida `3`.
5. **REQ-005 — Inventario y filtro de targets.** `GET /api/v1/rest/docker/containers` con el Bearer capturado. Filtra por coincidencia exacta de `container_name` contra los targets (por defecto `paulomcnally/p40la-ihost`, `paulomcnally/p40la-mcp`, `paulomcnally/p40la-mcp-tailscale`; configurable con `--targets` o `IHOST_UPDATE_TARGETS`). Nunca toca contenedores fuera de la lista, aunque tengan `UpdatesAvailable`.
6. **REQ-006 — Upgrade solo si hay actualización.** Ejecuta `POST /api/v1/rest/docker/containers/{container_id}/upgrade` únicamente cuando `upgrade_info.state === "UpdatesAvailable"`. Hace polling de `GET /api/v1/rest/docker/containers/{container_id}` hasta `NoUpdatesAvailable` (o estado equivalente de éxito documentado en §5.4), con timeout configurable (por defecto 600 s) y logs de progreso cada 30 s.
7. **REQ-007 — Verificación posterior.** Cuando hubo upgrades, al terminar todos los targets deben quedar con `status === "running"` y sin `UpdatesAvailable`; el app debe responder `GET http://ihost.local:8088/health` con `{"status":"ok"}` (reintentos hasta 120 s). Si algo falla: código `6`. Si `pendientes=0` no se exige `running` (un target detenido legítimamente no es un fallo de actualización): solo se valida el health.
8. **REQ-008 — Modos de ejecución.** `--dry-run` lista targets, estados y acciones planeadas sin escribir **nada en el iHost** (ningún `POST`); el state file local se escribe igual que en cualquier corrida (REQ-017/CA-UPDATE-014). `--help`; `--json` imprime un resumen JSON por stdout; `--timeout <segundos>`; `--profile <ruta>`; `--verbose`.
9. **REQ-009 — Códigos de salida y logs.** Códigos estables: `0` éxito o nada por hacer, `2` uso/configuración, `3` sesión/autenticación, `4` error de API, `5` timeout de upgrade, `6` verificación posterior fallida, `7` lock ocupado. Logs con timestamp `[YYYY-MM-DD HH:MM:SS]` a stderr; el token siempre como `Bearer ***`.
10. **REQ-010 — Lock sin solapamientos.** Lock por directorio (`mkdir`) en `${XDG_CACHE_HOME:-$HOME/.cache}/p40la/ihost-update.lock.d`; si existe y es reciente (< 30 min) sale con `7`; si es más viejo, lo considera stale, lo reporta y lo reemplaza. Siempre libera el lock y mata el Chrome hijo.
11. **REQ-011 — `scripts/ihost-login.sh`.** Abre Chrome **visible** (sin `--headless`) con el mismo perfil (`--user-data-dir`, `--no-first-run`, `--no-default-browser-check`, `--password-store=basic`) en `http://ihost.local` para que el usuario inicie sesión una vez. Al salir, cierra con `Browser.close`/SIGTERM para que Chrome haga flush de las cookies. Opción `--bootstrap [ruta]` copia el perfil de un Chrome existente (por defecto `~/.config/google-chrome`) al perfil persistente, negándose si hay un Chrome usando esa ruta origen (detectado por `--user-data-dir` visible en `pgrep`/`/proc`, por `SingletonLock` con PID vivo y por el `cmdline` de procesos Chrome, porque el Chrome por defecto no pasa `--user-data-dir`); tras copiar, **verifica** que una corrida headless con `--password-store=basic` obtenga sesión y, si no, indica re-loguear con `ihost-login.sh` (las cookies `v11` de un perfil con keyring no se pueden descifrar con `basic`, ver §4.1). `--check` verifica que el perfil exista y tenga 0700. `IHOST_PASSWORD_STORE` (default `basic`) permite usar otro store solo para diagnóstico.
12. **REQ-012 — `scripts/ihost-update-install.sh`.** Instala `p40la-ihost-update.service` y `p40la-ihost-update.timer` como unidades de **usuario** en `${XDG_CONFIG_HOME:-$HOME/.config}/systemd/user/`, con rutas absolutas del repo y del binario de Node resueltas en la instalación; `daemon-reload`, `enable --now` del timer. Idempotente. Soporta `--uninstall`, `--dry-run` y `--print` (muestra las unidades sin escribir). Advierte (sin fallar) si `Linger=no`. **La raíz del repo se resuelve al worktree principal** (`git worktree list --porcelain`, primera entrada), nunca al worktree de una spec: una unidad apuntando a `p40la-ihost-spec-XXX` dejaría de funcionar al eliminarse ese worktree tras el release.
13. **REQ-013 — `release.sh`: no abrir Chrome en CI/agente.** Nueva variable `P40LA_OPEN_BROWSER` con valores `auto` (por defecto), `1` y `0`. En `auto` solo abre si hay `DISPLAY`/`WAYLAND_DISPLAY`, no está `CI`, no está `PAPERCLIP_RUN_ID`/`PAPERCLIP_TASK_ID` y no está `OPENCODE`. En todos los casos imprime las URLs de los workflows (ya lo hace el resumen). Mantiene `detach_command` con `9>&-`.
14. **REQ-014 — `release.sh`: disparar el update al terminar.** Después de confirmar que los workflows terminaron bien y si se publicó al menos un artefacto, ejecuta `systemctl --user start --no-block p40la-ihost-update.service` si la unidad está instalada. No bloquea el release (`--no-block`), nunca falla el release por esto y se omite con `P40LA_IHOST_UPDATE=0` o si `systemctl` no existe.
15. **REQ-015 — Documentación.** Nuevo runbook `docs/deployment/ihost-auto-update.md` (qué hace, prerequisitos, login, bootstrap, instalación systemd, verificación, troubleshooting, seguridad, límites) y enlace desde `docs/ihost.md`. Actualización del bloque de uso de `release.sh`.
16. **REQ-016 — Tests.** `scripts/test-ihost-update.mjs` con `node:test` y un iHost falso (`node:http`): filtro de targets, clasificación de estados, códigos de salida, lock stale, `--dry-run` sin POST, redacción del token, **dos corridas consecutivas sobre el mismo perfil** (la segunda debe salir `3`, nunca `4` por CDP; con Chrome real se salta si no está instalado) y `pendientes=0` con un target detenido (`0`, no `6`). `scripts/test-ihost-login.sh` cubre el guard de `--bootstrap` (perfil por defecto en uso, `--user-data-dir` explícito, `SingletonLock` stale y procesos ajenos). Extender `scripts/test-release-detection.sh` con los casos de `P40LA_OPEN_BROWSER` y del disparo del update.

### 3.2 Requerimientos Funcionales (P1 - Importantes)

1. **REQ-017 — Estado de la última corrida.** El script escribe `${XDG_STATE_HOME:-$HOME/.local/state}/p40la/ihost-update.json` de forma atómica (tmp + rename) con `started_at`, `finished_at`, `result`, `exit_code`, targets con `before`/`after`/`status`/`action` y `health`. Sirve para que QA verifique sin depender de journald.
2. **REQ-018 — Fallback de sesión (best-effort, no verificado).** Si en 20 s no se captura el header, intenta leer `localStorage`/`sessionStorage` de `http://ihost.local` buscando un valor con forma de token (`/^[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+$/` o clave que contenga `token`/`auth`). La evidencia (§4.1) muestra que un perfil sin sesión no guarda un token evidente, así que este fallback **no es la ruta principal**: si no encuentra nada, el script sigue fallando con `3` y el mensaje de login. Nunca registra la clave ni el valor.
3. **REQ-019 — Diagnóstico de contrato.** `--debug-api` imprime la **forma** de las respuestas (status HTTP y claves, sin valores sensibles) para adaptar el contrato si el iHost cambia.
4. **REQ-019b — Escape hatch para tests.** Si `IHOST_TOKEN` está definida, el script no lanza Chrome y usa ese token directamente. Es solo para tests y diagnóstico manual: el runbook aclara que en producción/servicio el token debe venir de la sesión del perfil, y el script registra `origen=IHOST_TOKEN` en el log.
5. **REQ-020 — Soporte de health configurable.** `IHOST_BASE_URL` (por defecto `http://ihost.local`) y `IHOST_HEALTH_URL` (por defecto `${IHOST_BASE_URL}:8088/health`).
6. **REQ-021 — Rotación mínima de log local.** Con `--log-file <ruta>` escribe además a archivo y trunca a 1 MiB al abrir (sin dependencias).

### 3.3 Requerimientos Funcionales (P2 - Deseables)

1. **REQ-022 — Notificación de fallo.** Integrar el resultado con el canal de Telegram de la fábrica (fuera de alcance de esta spec; si se implementa, con datos sintéticos y sin token del iHost).
2. **REQ-023 — Soporte macOS** para `ihost-login.sh` (`open -a "Google Chrome" --args …`). Solo best-effort; el flujo oficial es Linux.

### 3.4 Requerimientos No Funcionales

- **Determinismo**: sin IA, sin aleatoriedad, sin dependencias de red externas; mismo input → mismo plan de acciones.
- **Rendimiento**: corrida típica < 90 s; peor caso acotado por timeouts (20 s token + 600 s upgrade + 120 s health + 20 s Chrome) y `TimeoutStartSec=900` en la unidad.
- **Seguridad**: token solo en memoria; perfil `0700` fuera del repo; logs redactados; sin credenciales del iHost en el repo; rechazo de perfil dentro del repositorio.
- **Almacenamiento**: perfil de Chrome ~50–150 MB en `~/.config`; lock < 1 KB; state file < 8 KB; log opcional truncado a 1 MiB.
- **Idempotencia**: si no hay `UpdatesAvailable`, no hace POST ni reinicia nada; correr dos veces seguidas es seguro.
- **Disponibilidad**: el release nunca falla por el disparo del update; el timer reintenta cada 15 min.
- **iHost**: cero cambios en el add-on; el update reusa el volumen `/app/data` que gestiona el iHost.
- **Portabilidad**: Linux con `systemd` 249+ y Chrome/Chromium; Node 22+ (el repo usa Node 24).

---

## 4. Investigación y Decisiones Técnicas

### 4.1 Contexto investigado

Verificado contra el iHost real (`http://ihost.local`), el repo y el prototipo de la investigación previa:

| Hallazgo | Evidencia |
|---|---|
| La API del iHost responde **HTTP 200** incluso en errores; el error va en el cuerpo | `GET /api/v1/rest/docker/containers` sin token → `200` con `{"error":400,"msg":"headers.Authorization is invalid"}` |
| Token inválido/expirado se distingue del header ausente | Con `Authorization: Bearer demo-token` → `{"error":401,"msg":"invalid access_token"}` |
| El listado trae el envelope `{error,msg,data}` y `data[]` con `container_id`, `container_name`, `status`, `upgrade_info.state`, `addon_info`, `exit_code`, `error_msg`, `network`, `port_list`, `environments`, `volume_list` | `/tmp/ihost-containers.json` capturado en la investigación previa (11 contenedores) |
| `container_name` es el **nombre de la imagen** (`paulomcnally/p40la-ihost`), no el nombre del contenedor | mismo listado; el contenedor del proyecto aparece como `paulomcnally/p40la-ihost` con `status: running` |
| `upgrade_info.state` toma `UpdatesAvailable` y `NoUpdatesAvailable` | mismo listado; el detalle de `paulomcnally/p40la-ihost` devuelve `NoUpdatesAvailable` |
| Otros add-ons también pueden tener updates (p. ej. un add-on de terceros apareció en `UpdatesAvailable`) | mismo listado → obliga a filtrar por target exacto |
| El endpoint de upgrade existe en la UI y es `POST /api/v1/rest/docker/containers/{container_id}/upgrade` | investigación previa del issue AGE-129 (no se ejecutó contra producción) |
| `open_url` en `release.sh` lanza `google-chrome <url>` desacoplado y hoy no tiene switch de desactivación | `scripts/release.sh:137-162`, llamadas en `1136-1142` |
| El entorno de agente tiene `DISPLAY` y `WAYLAND_DISPLAY`, pero no `CI`; `PAPERCLIP_*` no siempre está exportado | verificado en esta sesión (`DISPLAY=:0`, `WAYLAND_DISPLAY=wayland-0`) |
| Node 24.15 disponible, Chrome 159, systemd 255 con `Linger=yes` | `node --version`, `google-chrome --version`, `systemctl --version`, `loginctl show-user` |
| Un prototipo de 63 líneas ya valida el mecanismo: `DevToolsActivePort` → `/json/version` → WebSocket → `Network.requestWillBeSent` → Bearer → API | `/tmp/ihost-update-prototype.mjs` (investigación previa) |
| **CDP captura el header real**: con Chrome 159 headless y un `fetch` del propio origen con `Authorization: Bearer demo-token`, ambos eventos (`Network.requestWillBeSent` y `Network.requestWillBeSentExtraInfo`) entregan el header y el servidor lo recibe | sonda ejecutada en esta sesión (`/tmp/opencode/cdp-probe2.mjs`): `requestWillBeSent auth values= ['Bearer demo-t…']`, `extraInfo= ['Bearer demo-t…']` |
| `DevToolsActivePort` aparece en ~0,5 s y el WebSocket responde | misma sonda: `port=39447 ms=508`, `browser=Chrome/159.0.8154.58` |
| Sin sesión, la SPA del iHost igual dispara 9 requests a `/api/v1/rest/...` y **no** envía `Authorization` | sonda (`cdp-probe.mjs`): 96 requests, 9 de API (`/intl/language`, `/bridge`, `/recovery/last-operation/state`), `authorization headers captured= 0` |
| El perfil sin sesión no guarda un token evidente en `localStorage` (claves `etc`, `pairing`, `_secure__ls__metadata`, `family`, `setting`) | misma sonda: se listaron solo claves y longitudes, sin valores |
| `DevToolsActivePort` lo escribe Chromium de forma atómica con **dos líneas**: puerto y path del WebSocket del browser | `content/browser/devtools/devtools_http_handler.cc` (`port_target_string`) — https://chromium.googlesource.com/chromium/src/+/main/content/browser/devtools/devtools_http_handler.cc |
| Desde Chrome 136 el debugging remoto se **ignora** con el perfil por defecto → `--user-data-dir` dedicado es obligatorio | https://developer.chrome.com/blog/remote-debugging-port |
| `--headless=new` fue transitorio; desde Chrome 132 el modo vigente es `--headless` | https://developer.chrome.com/docs/chromium/headless |
| `--enable-automation` activa el infobar de automatización y `navigator.webdriver`; no debe usarse | `chrome/browser/ui/startup/infobar_utils.cc` (`IsAutomationEnabled`) |
| Las cookies de Chrome en Linux se cifran con `v10` (clave fija `peanuts`, store `basic`) o `v11` (clave en el keyring); un perfil `v11` no se descifra con `--password-store=basic` | https://chromium.googlesource.com/chromium/src/+/main/docs/linux/password_storage.md |
| `Persistent=true` en un timer **solo aplica a `OnCalendar=`**; con `OnBootSec`/`OnUnitActiveSec` no hace nada | https://www.freedesktop.org/software/systemd/man/latest/systemd.timer.html |
| `systemctl --user` desde un script sin sesión gráfica necesita `XDG_RUNTIME_DIR` y `DBUS_SESSION_BUS_ADDRESS` | https://www.freedesktop.org/software/systemd/man/latest/sd_bus_open.html |
| El Open API oficial de eWeLink CUBE (`/open-api/v2/rest`) **no expone Docker/addons**: la guía completa no menciona `docker`, `container`, `addon` ni `upgrade` | https://cube.ewelink.cc/resources/developer-and-api-guide (revisada completa) |
| `POST /api/v1/rest/docker/containers/{id}/upgrade` **no está documentado** ni aparece en clientes open source; es una API interna de la UI, sujeta a cambios | búsqueda global en código público sin resultados; solo se observó la familia `/api/v1/rest/docker/*` en logs del iHost |

Decisiones derivadas de esta evidencia:

- El **éxito de una llamada no se mide por el status HTTP** (siempre 200) sino por `error === 0` / ausencia de `error`. Un `HTTP 200` con `error: 401` es sesión expirada (código `3`), no error genérico.
- El filtro es por **nombre de imagen** (`container_name`), con coincidencia exacta; comparar por nombre de contenedor o `includes()` actualizaría add-ons ajenos.
- La captura del token debe habilitarse **antes** de navegar y esperar por evento, no con un `sleep` fijo (el prototipo usa 6 s fijos; la spec exige espera por evento con timeout).

### 4.2 Opciones evaluadas

| Opción | Pros | Contras | Decisión |
|---|---|---|---|
| Automatizar login con usuario/password del iHost | No depende de un perfil | El login usa nonce + cifrado en el navegador; obligaría a guardar credenciales; frágil ante cambios | ❌ Rechazada |
| Docker CLI por SSH en el iHost | Comando estándar | El iHost no tiene Docker CLI; el add-on SSH no lo expone | ❌ Rechazada |
| API del iHost con token de sesión reutilizado vía CDP + perfil persistente | Usa la API oficial de la UI; sin credenciales; robusto ante nonce | Depende de Chrome y de que la sesión no expire | ✅ Seleccionada |
| Manejar la UI por clicks (CDP `Runtime.evaluate`) | No requiere conocer la API | Frágil ante cambios de DOM; difícil de testear | ❌ Rechazada como principal (queda como diagnóstico manual) |
| API cloud de eWeLink | Oficial | El Open API oficial (`/open-api/v2/rest`) no expone Docker/addons: no existe endpoint de upgrade documentado; agrega dependencia de red externa | ❌ Rechazada |
| `--remote-debugging-pipe` (fd 3/4) en lugar de `--remote-debugging-port=0` | Sin socket ni `Origin`; muere con el proceso; es lo que usa Puppeteer | Cliente binario con framing `\0`; no permite adjuntarse a una instancia viva ni diagnosticar con `/json`; el issue fija `--remote-debugging-port=0` | ❌ Rechazada por ahora (hardening futuro) |
| Guardar el token en un archivo para reusarlo | Evita lanzar Chrome en cada corrida | Token en disco = secreto persistente, viola `SEC-NO-PII` | ❌ Rechazada |
| `cron` del usuario vs timer de systemd | `cron` es simple | Sin logs estructurados, sin `OnBootSec` confiable, sin control de solapamiento | ✅ systemd de usuario |
| Puerto de debugging fijo (`9222`) vs `--remote-debugging-port=0` | Fijo es más simple de escribir | Colisiona entre sesiones y con el Chrome del usuario | ✅ `0` + `DevToolsActivePort` |
| Reusar el perfil del Chrome del usuario directamente | Cero bootstrap | Bloquea el Chrome del usuario (`SingletonLock`) y mezcla sesiones | ❌ Rechazada (copia/creación de perfil dedicado) |

### 4.3 Decisiones arquitectónicas (ADRs)

**ADR-001 — La autenticación es la sesión del navegador, no credenciales.**
- **Contexto**: el login del iHost usa nonce y cifrado del lado del cliente; automatizarlo exigiría guardar usuario/password.
- **Decisión**: un perfil dedicado conserva la cookie de sesión; el script la usa para obtener el Bearer del tráfico real de la app.
- **Consecuencias**: no hay secretos en el repo, pero la sesión caduca y hay que re-loguear con `scripts/ihost-login.sh`. El perfil pasa a ser un artefacto sensible (`0700`, fuera del repo).

**ADR-002 — Doble disparo: release + timer.**
- **Contexto**: el release sabe cuándo se publicó una imagen nueva; el timer cubre corridas manuales, reintentos y fallos transitorios.
- **Decisión**: `release.sh` dispara el servicio con `systemctl --user start --no-block` (camino inmediato) y un timer cada 15 min con `OnBootSec` hace de red de seguridad.
- **Consecuencias**: el update puede correr cuando el release no lo disparó; el script es idempotente y el lock evita solapamientos.

**ADR-003 — El target se identifica por imagen.**
- **Contexto**: la API devuelve `container_name` con el nombre de la imagen; el nombre real del contenedor no aparece en el listado.
- **Decisión**: filtro por igualdad exacta de `container_name` contra la lista de imágenes del proyecto.
- **Consecuencias**: nunca se actualizan add-ons ajenos. Si el usuario corre el add-on con otra imagen, hay que ajustar `--targets`.

**ADR-004 — El flujo corre en la máquina del operador.**
- **Contexto**: `ARCH-STACK` prohíbe Node en el runtime del iHost y el iHost no tiene Docker CLI.
- **Decisión**: Node + Chrome corren en la máquina de desarrollo/servidor del operador, que es la que ya ejecuta `release.sh`.
- **Consecuencias**: el timer vive en esa máquina (systemd de usuario). Si el operador está apagado, el update espera; se documenta como límite.

**ADR-005 — Lock por directorio con detección de stale.**
- **Contexto**: Node no tiene `flock` nativo sin dependencias; el timer, el release y una corrida manual pueden coincidir.
- **Decisión**: lock atómico con `mkdir` y antigüedad máxima de 30 min.
- **Consecuencias**: sin dependencias; un proceso muerto no bloquea para siempre. El código de salida `7` distingue «ya hay otra corrida».

**ADR-006 — La verificación no puede afirmar la versión desplegada.**
- **Contexto**: `/health` no expone versión y `addon_info.addon_version` es `latest` (ya documentado en `docs/rules/70-delivery.md`).
- **Decisión**: verificar `status === running`, ausencia de `UpdatesAvailable` y `/health` OK; no afirmar «versión X desplegada».
- **Consecuencias**: la evidencia de versión queda en el log del iHost y en el tag publicado; la doc lo dice explícitamente.

---

## 5. Diseño Técnico

### 5.1 Diagrama de arquitectura

```
        release.sh (main / operador)
   ┌──────────────┴───────────────┐
   │ publica imágenes (workflows)  │
   │ systemctl --user start        │
   │   --no-block                  │
   └──────────────┬───────────────┘
                  │
        p40la-ihost-update.service (systemd --user, oneshot)
        p40la-ihost-update.timer   (OnBootSec=2min, OnCalendar=*:0/15)
                  │
                  ▼
     node scripts/ihost-update.mjs
        │                 │
        │ spawn           │ fetch (Bearer, en memoria)
        ▼                 ▼
  Chrome headless    http://ihost.local/api/v1/rest
  --user-data-dir=        ├─ GET  /docker/containers
  ~/.config/p40la/        ├─ GET  /docker/containers/{id}
   ihost-chrome-profile   └─ POST /docker/containers/{id}/upgrade
        │
        └─ CDP (WebSocket) → captura header Authorization
```

### 5.2 Componentes

#### 5.2.1 `scripts/ihost-update.mjs`
- **Responsabilidad**: obtener el token de sesión, listar contenedores, actualizar los targets pendientes, verificar el resultado y registrar el estado.
- **Interfaz**: CLI (`--dry-run`, `--json`, `--timeout`, `--profile`, `--targets`, `--verbose`, `--debug-api`, `--log-file`, `--help`) y códigos de salida §3.1 REQ-009. Variables: `IHOST_BASE_URL`, `IHOST_HEALTH_URL`, `IHOST_UPDATE_TARGETS`, `CHROME_BIN`, `IHOST_TOKEN` (solo tests/diagnóstico, REQ-019b), `IHOST_TOKEN_TIMEOUT_MS` (solo tests: acorta la espera de Authorization).
- **Dependencias**: `node:child_process`, `node:fs/promises`, `node:path`, `node:os`, `fetch` global, `WebSocket` global (Node 22+). Sin paquetes externos.
- **Ubicación**: `scripts/ihost-update.mjs`.
- **Estructura**: funciones puras exportadas (`selectTargets`, `classifyUpgradeState`, `parseApiEnvelope`, `shouldSkipUpgrade`, `formatLogLine`, `redactAuthorization`) + `main()` invocado solo cuando se ejecuta como script (`import.meta.url === pathToFileURL(process.argv[1]).href`). Esto permite testear sin Chrome.

#### 5.2.2 `scripts/ihost-login.sh`
- **Responsabilidad**: crear el perfil dedicado (0700), abrir Chrome visible para que el usuario loguee una vez, y ofrecer bootstrap desde otro perfil.
- **Interfaz**: `--bootstrap [ruta]`, `--check`, `--profile <ruta>`, `--help`.
- **Dependencias**: `bash`, `google-chrome`/`chromium`, `cp`/`rsync` (bootstrap), `pgrep` para detectar Chrome activo sobre el origen.
- **Ubicación**: `scripts/ihost-login.sh`.

#### 5.2.3 `scripts/ihost-update-install.sh`
- **Responsabilidad**: generar e instalar las unidades systemd de usuario con rutas absolutas, habilitar el timer y verificar `linger`.
- **Interfaz**: `--uninstall`, `--dry-run`, `--print`, `--help`.
- **Dependencias**: `bash`, `systemd` (`systemctl --user`, `loginctl`), `git` (para resolver la raíz del repo).
- **Ubicación**: `scripts/ihost-update-install.sh`.

#### 5.2.4 `scripts/release.sh` (modificado)
- **Responsabilidad**: no abrir Chrome fuera de una sesión gráfica interactiva y disparar el update tras un release exitoso.
- **Interfaz**: nueva variable `P40LA_OPEN_BROWSER=auto|1|0`, `P40LA_IHOST_UPDATE=0|1`.
- **Ubicación**: `scripts/release.sh`.

#### 5.2.5 `docs/deployment/ihost-auto-update.md` (nuevo)
- **Responsabilidad**: runbook operativo completo. Enlace desde `docs/ihost.md` (§Actualización).

### 5.3 Artefactos y estado en disco

| Ruta | Contenido | Permisos | Vive en |
|---|---|---|---|
| `${XDG_CONFIG_HOME:-$HOME/.config}/p40la/ihost-chrome-profile/` | perfil de Chrome (cookie de sesión del iHost) | `0700` (dir) / `0600` (archivos) | máquina del operador |
| `${XDG_CACHE_HOME:-$HOME/.cache}/p40la/ihost-update.lock.d/` | lock de corrida | `0700` | máquina del operador |
| `${XDG_STATE_HOME:-$HOME/.local/state}/p40la/ihost-update.json` | resumen de la última corrida (sin token) | `0600` | máquina del operador |
| journald (`journalctl --user -u p40la-ihost-update.service`) | logs de cada corrida | — | máquina del operador |
| `--log-file <ruta>` (opcional) | log truncado a 1 MiB | `0600` | máquina del operador |

Ninguno de estos artefactos se commitea. `data/app.db` no se toca.

### 5.4 Contratos de la API del iHost

> Envelope general: **siempre HTTP 200**; el resultado está en el cuerpo. `error === 0` indica éxito. Cualquier `error` distinto de 0 es fallo.

#### `GET /api/v1/rest/docker/containers`

**Request**: `Authorization: Bearer <token>`

**Response 200 (éxito, datos sintéticos)**:
```json
{
  "error": 0,
  "msg": "",
  "data": [
    {
      "container_id": "00000000-0000-4000-8000-000000000000",
      "container_name": "paulomcnally/p40la-ihost",
      "status": "running",
      "exit_code": 0,
      "error_msg": "",
      "upgrade_info": { "state": "UpdatesAvailable" },
      "addon_info": { "addon_id": "demo-addon", "addon_version": "latest" }
    }
  ]
}
```

**Response error de autorización**:
```json
{ "error": 401, "msg": "invalid access_token" }
```
`error: 400` con `msg: "headers.Authorization is invalid"` = falta el header. Ambos se clasifican como sesión inválida (código `3`).

#### `GET /api/v1/rest/docker/containers/{container_id}`

Mismo envelope; `data` es un objeto con `status`, `upgrade_info.state`, `exit_code`, `error_msg`, `cpu`, `ram`, `used_memory`, `addon_info`. Se usa para el polling.

#### `POST /api/v1/rest/docker/containers/{container_id}/upgrade`

**Request**:
```
Authorization: Bearer <token>
Content-Type: application/json

{}
```
**Response esperada**: envelope con `error === 0`. El endpoint **no está documentado** (§4.1) y su contrato exacto no se pudo capturar sin ejecutar un update real (§9); por eso la aceptación se valida con **dos señales**:
1. La respuesta no trae `error` distinto de 0 ni un status HTTP de error.
2. En los primeros 30 s, la lectura del contenedor deja de estar en `UpdatesAvailable` o cambia su `status` (reinicio en curso).

Si ninguna señal aparece, el script falla con `4` (no aceptado) o `5` (timeout) y registra la forma de la respuesta con `--debug-api`. El runbook documenta cómo capturar el contrato real desde la propia UI (DevTools → Network → botón de actualizar) y registrarlo **sanitizado** (sin cookies ni tokens) si alguna vez difiere.

#### `GET http://ihost.local:8088/health`

**Response 200**: `{"status":"ok"}`

#### Clasificación de `upgrade_info.state`

| Valor | Significado | Acción |
|---|---|---|
| `UpdatesAvailable` | hay imagen nueva | disparar upgrade |
| `NoUpdatesAvailable` | sin cambios o upgrade terminado | no hacer nada / considerar terminado |
| `UpgradeCompleted` | éxito explícito (si el iHost lo usa) | considerar terminado |
| cualquier otro (`Upgrading`, `Checking`, vacío) | estado transitorio o desconocido | seguir en polling, loguear; al timeout → `5` |

### 5.5 Algoritmo del cliente CDP (determinista)

1. Resolver perfil → `mkdir -p` con modo `0700` → verificar que el path real no esté dentro del repo.
2. Resolver binario de Chrome; si no hay, `2`.
3. Borrar el `DevToolsActivePort` previo del perfil (`fs.rm`, `force: true`) y hacer `spawn(Chrome, flags, { stdio: ['ignore','ignore','pipe'], detached: false })` acumulando el último tramo de stderr para los errores.
4. Esperar `DevToolsActivePort` (100 × 100 ms = 10 s); si el hijo muere, cortar la espera. El archivo trae **dos líneas**: puerto y path del WebSocket del browser, pero solo vale si el puerto responde `GET /json/version` (un archivo de una corrida anterior apunta a un puerto muerto). Si no aparece un endpoint vivo, `2` con el stderr.
5. Abrir el WebSocket de `webSocketDebuggerUrl` devuelto por `/json/version` (timeout 5 s) con un reintento único. El `WebSocket` de Node no envía `Origin`, así que no hace falta `--remote-allow-origins`.
6. `Target.createTarget({url:'about:blank'})` → `Target.attachToTarget({flatten:true})` → `Page.enable`, `Runtime.enable`, `Network.enable` con el `sessionId`.
7. Registrar listeners de `Network.requestWillBeSent` (header en `params.request.headers`) y `Network.requestWillBeSentExtraInfo` (header en `params.headers`); en ambos buscar `authorization`/`Authorization` con prefijo `Bearer `. Los dos eventos entregan el header (verificado, §4.1).
8. `Page.navigate({url: baseUrl + '/'})`; esperar el token hasta 20 s; si no aparece, un `Page.reload` y otros 20 s; luego fallback de storage (REQ-018); si sigue faltando, `3`.
9. Cerrar: `Browser.close` (con timeout 5 s) y, si el proceso no murió en 3 s, `SIGTERM`; `SIGKILL` solo tras otros 3 s. En `finally`, liberar lock y state file.

Todas las llamadas CDP resuelven por `id` con timeout individual (10 s) y rechazo explícito al cerrar el socket.

### 5.6 Flujo operativo

```bash
# 1) una sola vez: sesión
./scripts/ihost-login.sh                 # login manual en Chrome visible
# opcional, sin volver a loguear:
./scripts/ihost-login.sh --bootstrap

# 2) verificar sin escribir
node scripts/ihost-update.mjs --dry-run

# 3) actualizar
node scripts/ihost-update.mjs

# 4) programar
./scripts/ihost-update-install.sh
systemctl --user list-timers p40la-ihost-update.timer
journalctl --user -u p40la-ihost-update.service -n 50
```

Ejemplo de log esperado:
```
[2026-12-11 18:30:00] ihost-update: perfil=/home/demo/.config/p40la/ihost-chrome-profile
[2026-12-11 18:30:04] ihost-update: sesión capturada (Authorization: Bearer ***)
[2026-12-11 18:30:04] ihost-update: targets=3 pendientes=1
[2026-12-11 18:30:05] ihost-update: upgrade paulomcnally/p40la-ihost (demo-container-id) -> aceptado
[2026-12-11 18:30:35] ihost-update: paulomcnally/p40la-ihost state=UpdatesAvailable (30s)
[2026-12-11 18:31:40] ihost-update: paulomcnally/p40la-ihost state=NoUpdatesAvailable status=running (95s)
[2026-12-11 18:31:42] ihost-update: health http://ihost.local:8088/health -> ok
[2026-12-11 18:31:42] ihost-update: resultado=updated exit=0
```

### 5.7 Unidades systemd

`~/.config/systemd/user/p40la-ihost-update.service`:
```ini
[Unit]
Description=p40la-ihost - actualiza imagenes Docker del iHost
After=network-online.target
Wants=network-online.target

[Service]
Type=oneshot
WorkingDirectory=/home/<usuario>/github/p40la-ihost
ExecStart=/usr/bin/node /home/<usuario>/github/p40la-ihost/scripts/ihost-update.mjs
TimeoutStartSec=900
Nice=10
```

`~/.config/systemd/user/p40la-ihost-update.timer`:
```ini
[Unit]
Description=Timer de actualizacion del iHost cada 15 minutos

[Timer]
OnBootSec=2min
OnCalendar=*:0/15
AccuracySec=30s
Persistent=true
Unit=p40la-ihost-update.service

[Install]
WantedBy=timers.target
```

`Persistent=true` **solo tiene efecto con `OnCalendar=`** (así lo documenta `systemd.timer(5)`): por eso el timer usa `OnCalendar=*:0/15` para el catch-up tras un apagado y `OnBootSec=2min` para una corrida temprana al arrancar. `OnUnitActiveSec` a solas habría ignorado `Persistent`.

El instalador resuelve `<usuario>`, la **raíz del worktree principal** (`git worktree list --porcelain | awk '/^worktree /{print $2; exit}'`) y el binario de Node (`command -v node`) en el momento de instalar; nunca hardcodea rutas de otra máquina ni del worktree de una spec.

### 5.8 Integración en `release.sh`

- **Gating del navegador** (`REQ-013`): función `should_open_browser()` con la lógica de `auto`; las tres llamadas actuales a `open_url` pasan a `maybe_open_url`. Se conserva `detach_command` con `9>&-` para no retener el lock (`docs/rules/70-delivery.md`, R-005).
- **Disparo del update** (`REQ-014`), justo después del bloque `if [[ "${WORKFLOW_FAILED}" -eq 1 ]]; then error ...` (hoy `scripts/release.sh:1132-1134`) y antes del bloque de `open_url` (`:1136-1142`). Debe llamarse con `|| warn` porque el script corre con `set -euo pipefail` y ya publicó tags: un fallo del disparo no puede abortar el release.
  ```bash
  trigger_ihost_update() {
    [[ "${P40LA_IHOST_UPDATE:-1}" == "0" ]] && { log "Actualización del iHost: omitida (P40LA_IHOST_UPDATE=0)."; return 0; }
    [[ "${APP_RELEASE}${MCP_RELEASE}${TAILSCALE_RELEASE}" == "000" ]] && { log "Actualización del iHost: sin artefactos publicados."; return 0; }
    local unit="${XDG_CONFIG_HOME:-$HOME/.config}/systemd/user/p40la-ihost-update.service"
    if ! command -v systemctl >/dev/null 2>&1 || [[ ! -f "${unit}" ]]; then
      log "Actualización del iHost: servicio no instalado (ver scripts/ihost-update-install.sh)."
      return 0
    fi
    # `systemctl --user` necesita el bus del usuario aunque no haya sesión gráfica.
    export XDG_RUNTIME_DIR="${XDG_RUNTIME_DIR:-/run/user/$(id -u)}"
    export DBUS_SESSION_BUS_ADDRESS="${DBUS_SESSION_BUS_ADDRESS:-unix:path=${XDG_RUNTIME_DIR}/bus}"
    if systemctl --user start --no-block p40la-ihost-update.service 2>/dev/null; then
      log "Actualización del iHost: disparada (p40la-ihost-update.service)."
    else
      warn "No se pudo disparar la actualización del iHost; el timer la reintentará."
    fi
  }
  trigger_ihost_update || warn "La actualización del iHost no se pudo disparar."
  ```
  `--no-block` es obligatorio: sin él, `systemctl start` de una unidad `oneshot` bloquea el release hasta 15 min. `--no-block` evita además retener el fd 9 del `flock` porque no queda un proceso hijo sincrónico.
- El bloque de `open_url` se reemplaza por `maybe_open_url`, que primero consulta `should_open_browser()`:
  ```bash
  should_open_browser() {
    case "${P40LA_OPEN_BROWSER:-auto}" in
      0|no|false) return 1 ;;
      1|yes|true) return 0 ;;
    esac
    [[ -n "${CI:-}" || -n "${PAPERCLIP_RUN_ID:-}" || -n "${PAPERCLIP_TASK_ID:-}" || -n "${OPENCODE:-}" ]] && return 1
    [[ -n "${DISPLAY:-}" || -n "${WAYLAND_DISPLAY:-}" ]] || return 1
    return 0
  }
  ```
  `maybe_open_url` registra en el log si omite la apertura y por qué, y siempre deja las URLs impresas en el resumen (`:1096-1128`), que es la fuente de verdad para el usuario.
- Se actualiza el bloque de uso del encabezado y el `usage()` con `P40LA_OPEN_BROWSER` y `P40LA_IHOST_UPDATE`.

### 5.9 Dependencias

- **Internas**: `scripts/release.sh`, `scripts/test-release-detection.sh`, `docs/ihost.md`.
- **Externas**: Chrome/Chromium (ya presente en la máquina del operador), Node 22+ (el repo ya usa Node 24), systemd (Linux). **Sin paquetes npm nuevos.**

---

## 6. Impacto en tools MCP

> Obligatorio (`DELIV-MCP-IMPACT`). Análisis ejecutado con `./scripts/check-mcp-impact.sh --files scripts/ihost-update.mjs scripts/ihost-login.sh scripts/ihost-update-install.sh scripts/release.sh docs/deployment/ihost-auto-update.md` → salida literal `[mcp-impact] sin tools afectadas` (`EXIT=0`), y validado por un subagente (`DELIV-MCP-IMPACT-SUBAGENT`).

| Tool | ¿Afectada? | Motivo / ruta de dependencia | Contrato |
|---|---|---|---|
| Catálogo completo (122 tools de `docs/mcp/tools/impact.json`) | No | Los archivos previstos viven en `scripts/` y `docs/deployment/`; `shared.affects_all` incluye `cmd/`, `internal/`, `migrations/`, `Dockerfile.mcp`, `deploy/mcp/` y el archivo exacto `scripts/create-api-key.sh`, pero **no** el directorio `scripts/` ni `docs/` | Sin cambios |

No se agregan, renombran ni eliminan tools; no cambia `docs/mcp/tools/contracts.json`; no hay cambios en `internal/mcp/`, `cmd/mcp-server/` ni en los servicios que declara `DELIV-MCP-DOCS`. El cambio **no** toca el servidor MCP ni su API: `scripts/release.sh` ya existía y no está en el manifiesto.

### 6.1 Cobertura CRUD

**Sin entidades CRUD.** La spec no crea ni modifica entidades, tablas, columnas ni migraciones; no hay operaciones create/read/list/update/delete de dominio. `docs/mcp/tools/crud-coverage.json` no cambia y `./scripts/check-mcp-crud-coverage.sh --staged` no encuentra nada que validar.

**Validación subagente**: `explore` — sesión `ses_d99b1f8e7ffeQeG9mAKcfkIAAS` — veredicto: **ninguna tool afectada**; `check-mcp-impact.sh --files` devolvió `sin tools afectadas` y ninguno de los archivos previstos aparece en las dependencias de una tool. Re-ejecutado por el Developer con los archivos reales del fix QA (`scripts/ihost-update.mjs`, `scripts/ihost-login.sh`, ambos tests y el runbook`) → `[mcp-impact] sin tools afectadas`.

**Manifest**: `docs/mcp/tools/impact.json`  
**Contrato**: `docs/mcp/tools/contracts.json`  
**Guardrails**: `./scripts/check-mcp-impact.sh --staged --gate` (valida la sección y la firma del subagente) y `./scripts/check-mcp-docs.sh --staged` (sin superficie MCP en el diff).

---

## 7. Criterios de Aceptación

### 7.1 Funcionales

- [ ] **CA-UPDATE-001**: `node scripts/ihost-update.mjs --help` imprime el uso, los flags y la tabla de códigos de salida; termina con `0`.
- [ ] **CA-UPDATE-002**: `node scripts/ihost-update.mjs --dry-run` con el perfil logueado lista los 3 targets con `container_id` y `upgrade_info.state`, informa `pendientes=N` y **no** emite ningún `POST`.
- [ ] **CA-UPDATE-003**: Con `pendientes=0` (todos `NoUpdatesAvailable`, aunque algún target esté detenido), el script termina `0`, registra `resultado=sin_cambios` y no reinicia ni hace `POST`.
- [ ] **CA-UPDATE-004**: Con un target en `UpdatesAvailable`, el script hace exactamente un `POST /upgrade` por contenedor pendiente, hace polling y termina `0` cuando el estado pasa a `NoUpdatesAvailable`/`UpgradeCompleted` y `status=running`.
- [ ] **CA-UPDATE-005**: Un contenedor con `UpdatesAvailable` que **no** está en `--targets` nunca recibe `POST` (verificado con el iHost falso del test y contra el iHost real sin ejecutar upgrade).
- [ ] **CA-UPDATE-006**: Si el header `Authorization` no aparece en 20 s (perfil sin sesión), el script sale `3` e imprime una instrucción que nombra `scripts/ihost-login.sh`; no intenta credenciales ni reintenta en bucle.
- [ ] **CA-UPDATE-007**: Con un token inválido (`{"error":401,"msg":"invalid access_token"}`), el script sale `3` y distingue el caso de header ausente (`error:400`).
- [ ] **CA-UPDATE-008**: Si el upgrade no termina dentro de `--timeout`, sale `5`, deja el contenedor como estaba y registra el último estado observado.
- [ ] **CA-UPDATE-009**: Si tras el upgrade un target no está `running` o `/health` no responde `{"status":"ok"}`, sale `6` con el detalle por target.
- [ ] **CA-UPDATE-010**: Dos corridas simultáneas: la segunda sale `7` con mensaje «otra ejecución en curso»; el lock stale (> 30 min) se reporta y se reemplaza.
- [ ] **CA-UPDATE-011**: El script nunca imprime el token: en `--verbose` y en `--debug-api` todo aparece como `Bearer ***` y las claves de storage no se registran.
- [ ] **CA-UPDATE-012**: El perfil se crea con `0700`; si el path resuelto está dentro del repo, sale `2` sin crear nada. Un `--profile` fuera del repo con permisos flojos se corrige a `0700` y se avisa en el log.
- [ ] **CA-UPDATE-013**: `--json` imprime un único objeto JSON válido con `result`, `exit_code`, `targets[]` y `health`; no incluye token.
- [ ] **CA-UPDATE-014**: El state file se escribe en cada corrida (éxito o error) de forma atómica y contiene `started_at`, `finished_at`, `result`, `exit_code`, `targets` y `health`.
- [ ] **CA-UPDATE-015**: En todos los caminos (éxito, error, `SIGINT`) no queda ningún proceso Chrome hijo vivo (`pgrep -f -- "--user-data-dir=<perfil>"` vacío) ni el lock tomado.
- [ ] **CA-UPDATE-016**: `scripts/ihost-update.mjs` no invoca LLM, IA, `opencode`, `claude` ni servicios externos; `grep -E "openai|anthropic|claude|llm|opencode" scripts/ihost-update.mjs` no devuelve nada y no hay dependencias nuevas en ningún `package.json`.
- [ ] **CA-UPDATE-017**: `scripts/ihost-login.sh` abre Chrome visible con el perfil dedicado; `--check` informa si el perfil existe y su modo; `--bootstrap [ruta]` se niega si hay un Chrome usando esa ruta (incluido el Chrome por defecto, que no pasa `--user-data-dir`, detectado por `SingletonLock`/`cmdline`) y copia el perfil cuando no lo hay.
- [ ] **CA-UPDATE-018**: `scripts/ihost-update-install.sh` instala las dos unidades con rutas absolutas, habilita el timer (`systemctl --user is-enabled p40la-ihost-update.timer` → `enabled`) y es idempotente; `--uninstall` deshabilita y elimina; `--dry-run`/`--print` no escriben.
- [ ] **CA-UPDATE-019**: `systemctl --user start p40la-ihost-update.service` ejecuta el script y su salida queda en `journalctl --user -u p40la-ihost-update.service` con el resultado.
- [ ] **CA-UPDATE-020**: `./scripts/release.sh --check` sigue funcionando sin cambios de comportamiento y no abre Chrome ni dispara el update en modo plan.
- [ ] **CA-UPDATE-021**: Con `IHOST_TOKEN` definida, el script no lanza Chrome, registra `origen=IHOST_TOKEN` y usa ese token; sin la variable, siempre intenta la captura por CDP.
- [ ] **CA-UPDATE-022**: `scripts/ihost-update-install.sh` genera `ExecStart` y `WorkingDirectory` apuntando al **worktree principal** del repo, no al worktree de la spec; si se corre desde `p40la-ihost-spec-XXX`, la unidad apunta a `p40la-ihost`.
- [ ] **CA-UPDATE-023**: El timer usa `OnCalendar=*:0/15` + `OnBootSec` + `Persistent=true` (catch-up real tras apagado) y `AccuracySec=30s`; `systemd-analyze --user verify` sobre las dos unidades no reporta errores.
- [ ] **CA-UPDATE-025**: Dos corridas consecutivas de `--dry-run` sobre el mismo perfil sin sesión terminan ambas con `3` (sesión ausente): la segunda no puede fallar con `4` por un `DevToolsActivePort` stale. `node --test --test-name-pattern "FAIL-1"` lo cubre.
- [ ] **CA-UPDATE-026**: `./scripts/test-ihost-login.sh` pasa: `--bootstrap` sin argumento se niega con el perfil por defecto en uso (`SingletonLock` con PID vivo), un lock stale no bloquea y un proceso ajeno que solo menciona la ruta tampoco.
- [ ] **CA-UPDATE-024**: El lanzamiento de Chrome usa `--headless`, un `--user-data-dir` dedicado, `--password-store=basic` y **no** incluye `--enable-automation`, `--headless=new` ni el perfil por defecto; `grep` sobre el script lo confirma.
- [ ] **CA-DOCS-001**: `docs/deployment/ihost-auto-update.md` cubre prerequisitos, login, bootstrap, instalación/desinstalación del timer, verificación (`--dry-run`, `state.json`, `journalctl --user -u p40la-ihost-update.service`), troubleshooting (sesión `3`, lock `7`, timeout `5`, health `6`, Chrome ausente `2`) y límites (ADR-006); `docs/ihost.md` enlaza el runbook desde su sección «Actualización».
- [ ] **CA-RELEASE-BROWSER-001**: Con `P40LA_OPEN_BROWSER=0`, un release termina sin lanzar Chrome e imprime las URLs de los workflows.
- [ ] **CA-RELEASE-BROWSER-002**: Con `P40LA_OPEN_BROWSER=auto` y `PAPERCLIP_RUN_ID` o `CI` o `OPENCODE` presente (o sin `DISPLAY`/`WAYLAND_DISPLAY`), no abre Chrome y deja constancia en el log.
- [ ] **CA-RELEASE-BROWSER-003**: Con `P40LA_OPEN_BROWSER=1` y sesión gráfica, abre el navegador con la URL del workflow y no retiene el lock (`9>&-`).
- [ ] **CA-RELEASE-UPDATE-001**: Tras un release con al menos un artefacto publicado y la unidad instalada, `release.sh` registra «Actualización del iHost: disparada» y **no** espera a que el servicio termine (el log del release sigue en < 2 s después del disparo).
- [ ] **CA-RELEASE-UPDATE-002**: Si `systemctl --user` no está disponible o la unidad no existe, el release termina `0` con un aviso; nunca falla por este motivo.
- [ ] **CA-RELEASE-UPDATE-003**: Con `P40LA_IHOST_UPDATE=0` no se dispara el servicio.
- [ ] **CA-DATA-NO-TOUCH**: El cambio no abre `data/app.db` ni ningún volumen del iHost; el contenedor actualizado conserva `/app/data` (el iHost gestiona el volumen).
- [ ] **CA-ARCH-STACK**: No se agrega Node, Chrome ni dependencias al contenedor ni al Dockerfile del iHost.
- [ ] **CA-ARCH-FOLDERS**: Solo se agregan/modifican archivos en `scripts/`, `docs/deployment/`, `docs/ihost.md` y `docs/specs/`.
- [ ] **CA-ARCH-IHOST**: El tamaño y consumo del contenedor no cambian (no se publica imagen nueva por esta spec, salvo el bump normal del release).
- [ ] **CA-SEC-NO-PII**: `git diff --cached` no incluye perfil, cookies, tokens, logs ni rutas con datos personales; el perfil vive fuera del repo.
- [ ] **CA-SEC-SYNTHETIC**: Spec, docs y tests usan `demo-*` y `paulomcnally/p40la-*` (nombres públicos de imágenes).
- [ ] **CA-SEC-LOGS**: Los logs de spec/docs/test muestran `Bearer ***`; no hay cookies ni payloads del perfil.
- [ ] **CA-SEC-COMMIT**: Sin DBs, PDFs, backups ni exports en el diff; revisión manual de `git diff --cached`.
- [ ] **CA-SEC-INCIDENT**: El runbook documenta el protocolo si se filtra el perfil (borrar perfil, re-loguear, revisar commits).
- [ ] **CA-DELIV-MCP-IMPACT**: Sección 6 presente con `Validación subagente:` válida y `check-mcp-impact.sh --staged --gate` verde.
- [ ] **CA-DELIV-MCP-CRUD**: «Sin entidades CRUD» declarado; `check-mcp-crud-coverage.sh --staged` verde.
- [ ] **CA-DELIV-MCP-DOCS**: `check-mcp-docs.sh --staged` verde (no hay superficie MCP en el diff).
- [ ] **CA-DELIV-WORKTREE**: Todo el trabajo en `/home/paulomcnally/github/p40la-ihost-spec-190`, rama `feature/SPEC-190`.
- [ ] **CA-DELIV-CONFIRM**: No hay merge ni push en la fase de implementación; sin `--force`.
- [ ] **CA-DELIV-COMMIT**: Commits con prefijo `SPEC-190:`.
- [ ] **CA-DELIV-HOOKS**: Hooks instalados (`core.hooksPath=.githooks`) y sin `--no-verify`.
- [ ] **CA-DELIV-LABELS**: Issue creado con `spec/draft`, transicionado a `spec/pending-execution`.
- [ ] **CA-TEST-LOCAL**: `node --test scripts/test-ihost-update.mjs` y `bash scripts/test-release-detection.sh` pasan; `node --check` sobre los `.mjs`.
- [ ] **CA-TEST-USER-FLOW**: El usuario confirma (🤖) el login real, un `--dry-run` contra el iHost y una actualización real.
- [ ] **CA-UPDATE-HEALTH**: `scripts/ihost-update.mjs` y el runbook verifican `/health` y no afirman una versión desplegada.

> **Criterio de verificación aprobado por el usuario**: mínimo obligatorio antes de `pending_release` — `--dry-run` contra el iHost real, `node --test` verde, `release.sh --check` sin abrir Chrome (`P40LA_OPEN_BROWSER=0`) y una actualización real de `paulomcnally/p40la-ihost` con la imagen publicada por el release de esta spec.

### 7.2 No funcionales

- [ ] **CA-NF-001**: Corrida típica (sin updates) < 30 s; con un upgrade, < 5 min en condiciones normales de red del iHost.
- [ ] **CA-NF-002**: Sin dependencias nuevas: `git diff --stat` no toca `package.json`/`package-lock.json` ni `go.mod`.
- [ ] **CA-NF-003**: Memoria del proceso Node < 80 MB y Chrome headless cerrado al terminar.
- [ ] **CA-NF-004**: El script es reentrante e idempotente: dos corridas seguidas no producen efectos distintos.
- [ ] **CA-NF-005**: Toda la salida es determinista (mismas condiciones → mismo plan) y no depende de IA.

### 7.3 Testing

- **Unit tests (Node, `node:test`)**: `scripts/test-ihost-update.mjs` (sin dependencias; `node --test scripts/test-ihost-update.mjs`)
  - `selectTargets`: coincidencia exacta, ignora add-ons ajenos con `UpdatesAvailable`, targets duplicados o inválidos.
  - `classifyUpgradeState`: los cuatro casos de §5.4 incluido estado desconocido/vacío.
  - `parseApiEnvelope` y clasificación de errores: `error:0`, `error:400`, `error:401`, `error:404`, cuerpo no JSON.
  - `shouldSkipUpgrade`: `--dry-run`, sin pendientes, sin target.
  - Lock: creación, ocupado (< 30 min) → `7`, stale → reemplazo.
  - State file: estructura, atomicidad y ausencia de token.
  - `redactAuthorization`: `Bearer xyz` → `Bearer ***`.
  - CLI: `--help` con `0`, flag inválido con `2`.
  - Interacción con la API: los tests lanzan el script como proceso con `IHOST_TOKEN`, `IHOST_BASE_URL` apuntando a un iHost falso y `--timeout` corto, para validar los códigos `0`/`4`/`5`/`6` sin Chrome.
- **Integración sin Chrome**: iHost falso con `node:http` que sirve `/api/v1/rest/docker/containers`, `/api/v1/rest/docker/containers/{id}` y `.../upgrade`, con estados programables (`UpdatesAvailable` → `NoUpdatesAvailable`) y conteo de `POST`. El token se inyecta con `IHOST_TOKEN` (REQ-019b) para que el test sea determinista y no dependa de Chrome.
- **Bash**: `scripts/test-release-detection.sh` (mismo estilo que hoy: `pass`/`fail`, fixtures en `/tmp`, stubs en `PATH`) con casos de `should_open_browser` (`auto` sin `DISPLAY`, `auto` con `CI`/`PAPERCLIP_RUN_ID`/`OPENCODE`, `1`, `0`) y del disparo con un `systemctl` falso que registra `--no-block` y el nombre de la unidad.
- **Integración con Chrome (manual/QA)**: `--dry-run` y upgrade real contra `ihost.local`.
- **Bash**: `scripts/test-release-detection.sh` con casos de `should_open_browser` (`auto` sin DISPLAY, `auto` con CI, `1`, `0`) y del disparo `--no-block` (usando un `systemctl` falso en `PATH`).
- **E2E (QA)**: login con `ihost-login.sh`, `--dry-run`, release que publica imagen, disparo automático, verificación de `journalctl`, `state.json` y `/health`.

---

## 8. Plan de Implementación

### 8.1 Fases

| Fase | Descripción | Estimación | Dependencias |
|---|---|---|---|
| 1 | `scripts/ihost-update.mjs`: helpers puros, CDP, API, poll, verificación, lock, state file, logs | 1,5 día | Ninguna |
| 2 | Tests `node:test` con iHost falso y `node --check` | 0,5 día | Fase 1 |
| 3 | `scripts/ihost-login.sh` (perfil 0700, bootstrap, `--check`) | 0,5 día | Fase 1 |
| 4 | `scripts/ihost-update-install.sh` + unidades systemd + `Linger` | 0,5 día | Fase 1 |
| 5 | `scripts/release.sh`: gating de navegador y disparo `--no-block`; extender `test-release-detection.sh` | 0,5 día | Fases 1-4 |
| 6 | `docs/deployment/ihost-auto-update.md` + enlace en `docs/ihost.md` + uso de `release.sh` | 0,5 día | Fases 1-5 |
| 7 | QA end-to-end contra el iHost real, correcciones y confirmación del usuario | 1 día | Fases 1-6 |

### 8.2 Milestones

1. **MVP**: `ihost-update.mjs` en `--dry-run` contra el iHost real, con tests puros verdes.
2. **V1.0**: upgrade real + verificación + login + instalador systemd + `release.sh` integrado + runbook.

---

## 9. Riesgos y Mitigaciones

| Riesgo | Probabilidad | Impacto | Mitigación |
|---|---|---|---|
| El contrato exacto del `POST /upgrade` (cuerpo/respuesta) difiere de lo supuesto, o el endpoint cambia porque es una API interna no documentada | Media | Alto | Doble señal de aceptación (§5.4), `--debug-api` para ver la forma, captura del tráfico real de la UI documentada en el runbook y validación con la imagen publicada por el release de esta spec; si difiere, el ajuste queda aislado en `requestUpgrade()` |
| La sesión del iHost caduca y el timer falla en silencio | Alta | Medio | Código `3` + mensaje que nombra `scripts/ihost-login.sh`; `state.json` y journald lo muestran; el runbook documenta el re-login |
| El perfil de Chrome se filtra (cookies de sesión) | Baja | Alto | `0700`, fuera del repo, rechazo de paths dentro del repo, logs redactados, protocolo de incidente en el runbook (`SEC-INCIDENT`) |
| El bootstrap copia un perfil `v11` (keyring) y la sesión no se descifra con `basic` | Media | Medio | `--bootstrap` verifica la sesión en headless y, si falla, indica re-loguear con `ihost-login.sh`; el runbook documenta el caso |
| Procesos Chrome huérfanos acumulan RAM/CPU | Media | Medio | Kill del PID propio, `Browser.close` con escalada, `CA-UPDATE-015`; nunca `pkill`/`killall` |
| El timer corre mientras la imagen aún se está publicando | Media | Bajo | El release dispara **después** de confirmar los workflows; el timer reintenta a los 15 min |
| `systemctl --user` no disponible en Paperclip/CI | Media | Bajo | Fallo tolerante con aviso; el release nunca se bloquea |
| El upgrade reinicia el contenedor MCP mientras un agente lo usa | Media | Bajo | Ventana corta; el cliente MCP reconecta; se documenta |
| El iHost tarda más que el timeout al descargar la imagen | Media | Medio | `--timeout` configurable, default 600 s, `TimeoutStartSec=900`, logs de progreso |
| Dos contenedores comparten la misma imagen (`container_name` repetido) | Baja | Medio | Si el filtro devuelve más de un `container_id` para el mismo target, el script aborta con `4` y lo explica |
| El update deja el contenedor caído y `/health` no vuelve | Baja | Alto | Salida `6` + instrucción de revisar la UI del iHost; el volumen se conserva; el runbook documenta la recuperación manual |
| El usuario corre el add-on con otra imagen y el target no matchea | Baja | Bajo | `--targets` / `IHOST_UPDATE_TARGETS`; el log informa «targets encontrados=N» |
| Se afirma «versión nueva desplegada» sin evidencia | Media | Medio | ADR-006: se verifica estado + `/health`, nunca versión; el runbook lo repite |

---

## 10. Notas y Referencias

### 10.1 Supuestos y decisiones menores (a validar por el usuario)

1. **Ubicación del perfil**: `~/.config/p40la/ihost-chrome-profile`, coherente con el directorio `~/.config/p40la` que ya usa el proyecto para otros secretos locales.
2. **Cadencia del timer**: `OnCalendar=*:0/15` (cada 15 minutos) y `OnBootSec=2min` al arrancar, tal como pidió el usuario («cada 15 minutos y al boot»).
3. **Targets**: exactamente `paulomcnally/p40la-ihost`, `paulomcnally/p40la-mcp` y `paulomcnally/p40la-mcp-tailscale`; no se actualizan add-ons de terceros.
4. **Máquina del flujo**: la del operador (donde corre `release.sh`), no el iHost.
5. **`P40LA_OPEN_BROWSER` por defecto `auto`** en lugar de `0` fijo: conserva la comodidad del usuario en escritorio y satisface el caso Paperclip/CI/headless.
6. **Health**: solo el app valida `/health`; MCP y Tailscale validan `running` (no exponen health HTTP propio).
7. **Sin notificación por Telegram** en esta spec (P2 REQ-022).
8. **`--password-store=basic`** en ambos scripts: el perfil se crea y se reutiliza con el mismo flag para que las cookies sean `v10` (clave fija, sin keyring) y el perfil sea autocontenido, incluso bajo systemd sin sesión gráfica. **Un perfil copiado de un Chrome con keyring (`v11`) no se descifra con `basic`**: `--bootstrap` es una comodidad y, si la sesión no sobrevive en headless, el camino correcto es `ihost-login.sh` sin `--bootstrap` y loguearse una vez.
9. **`OnCalendar=*:0/15` + `OnBootSec=2min`** en lugar de `OnUnitActiveSec`: es la única forma de que `Persistent=true` haga catch-up tras un apagado.
10. **`--remote-debugging-port=0`** (no `--remote-debugging-pipe`): sigue lo pedido en el issue y permite diagnosticar con `/json/version`; el pipe queda como hardening futuro.

### 10.2 Referencias

- Reglas: `docs/rules/00-index.md`, `50-security.md`, `60-testing.md`, `70-delivery.md`, `10-architecture.md`.
- Recetas: `R-005` (release, `open_url`, fd 9 del lock), `R-013` (sesiones paralelas y lock), `R-014` (QA de UI con Chrome headless/CDP).
- Código: `scripts/release.sh` (`open_url`, `detach_command`, `log`, `acquire_release_lock`), `scripts/check-server.sh`, `scripts/test-release-detection.sh`.
- Documentación: `docs/ihost.md` (§Actualización), `docs/ssh-ihost-access.md`, `docs/deployment/automation-import.md`.
- Externo:
  - Chrome DevTools Protocol: `Network.requestWillBeSent`, `Network.requestWillBeSentExtraInfo`, `Target.attachToTarget`, `Browser.close` — https://chromedevtools.github.io/devtools-protocol/
  - `DevToolsActivePort` (dos líneas, escritura atómica) — https://chromium.googlesource.com/chromium/src/+/main/content/browser/devtools/devtools_http_handler.cc
  - Debugging remoto con perfil por defecto (Chrome ≥136) — https://developer.chrome.com/blog/remote-debugging-port
  - Headless moderno (`--headless`) — https://developer.chrome.com/docs/chromium/headless
  - Almacenamiento de contraseñas/cookies en Linux (`v10`/`v11`) — https://chromium.googlesource.com/chromium/src/+/main/docs/linux/password_storage.md
  - `systemd.timer(5)` (`Persistent` solo con `OnCalendar`) — https://www.freedesktop.org/software/systemd/man/latest/systemd.timer.html
  - `systemctl --user` sin sesión (`XDG_RUNTIME_DIR`) — https://www.freedesktop.org/software/systemd/man/latest/sd_bus_open.html
  - Open API de eWeLink CUBE (sin Docker/addons) — https://cube.ewelink.cc/resources/developer-and-api-guide

---

## 11. Historial de Cambios

| Fecha | Autor | Descripción |
|---|---|---|
| 2026-12-11 | opencode | Creación inicial de la especificación |
| 2026-12-11 | opencode | Issue #193 creado; spec lista para implementar (`pending_execution`) |
| 2026-12-11 | Developer | Implementación completa en `feature/SPEC-190` (`in_progress`): scripts, tests, runbook y `release.sh` |
| 2026-12-11 | Developer | Fix QA: limpieza de `DevToolsActivePort` + validación `/json/version`, guard de `--bootstrap` por `SingletonLock`/`cmdline`, `pendientes=0` sin exigir `running`, `--dry-run` alineado con CA-UPDATE-014 y tests de regresión |
| 2026-12-11 | QA | PASS en criterios verificables (AGE-133); quedan como gate de release `CA-UPDATE-002/004/005/017/019` y `CA-TEST-USER-FLOW` (login y update real) |
| 2026-12-11 | Security | APROBADO sin hallazgos bloqueantes (AGE-136); riesgos residuales R1–R6 documentados |
| 2026-12-11 | DevOps | Preparar release: `pending_release`, merge a `main` y publicación vía `release.sh` |
| 2026-12-23 | DevOps (opencode) | Release documentado: merge `d6a7f2ad` ya incluido en app `v0.5.45`; sin bump ni tag propio (`scripts/` fuera de la allowlist de imagen); issue #193 cerrado |
