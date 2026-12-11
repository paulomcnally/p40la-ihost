# Actualización automática de las imágenes del iHost

> **Spec**: SPEC-190
> **Corre en**: la máquina del operador (la que ejecuta `scripts/release.sh`), no en el iHost.
> **Script principal**: `scripts/ihost-update.mjs`

Este runbook explica cómo actualizar automáticamente las imágenes Docker de
`paulomcnally/p40la-ihost`, `paulomcnally/p40la-mcp` y
`paulomcnally/p40la-mcp-tailscale` en el iHost, sin entrar a la UI de eWeLink y
sin usar IA.

## Qué hace

El iHost no expone Docker por SSH, pero su propia UI llama a una API interna con
un `Authorization: Bearer <token>`. El flujo es determinista:

1. Arranca Chrome **headless** con un perfil dedicado y `--remote-debugging-port=0`.
2. Abre `http://ihost.local` y captura el header `Authorization` del tráfico real
   de la app por CDP (`Network.requestWillBeSent` y `…ExtraInfo`).
3. Consulta `GET /api/v1/rest/docker/containers`.
4. Actualiza **solo** los contenedores cuyo `container_name` coincide exactamente
   con un target y cuyo `upgrade_info.state` es `UpdatesAvailable`.
5. Hace polling hasta `NoUpdatesAvailable`/`UpgradeCompleted`, verifica
   `status === "running"` y `GET http://ihost.local:8088/health`.
6. Guarda un resumen en `~/.local/state/p40la/ihost-update.json`.

No se agrega nada al contenedor del iHost, no cambian el binario ni las
migraciones, y no se guardan credenciales en el repo. El único artefacto
sensible es el perfil de Chrome (cookies de sesión), que vive fuera del
repositorio.

## Prerequisitos

- Linux con `systemd` 249+ (solo para el timer).
- Node 22+ (el repo ya usa Node 24).
- Chrome o Chromium en el `PATH` (`google-chrome`, `google-chrome-stable`,
  `chromium` o `chromium-browser`) o `CHROME_BIN`.
- Acceso de red a `http://ihost.local`.
- El add-on `p40la-ihost` instalado en el iHost.

El deploy manual por la UI sigue siendo posible; este flujo lo reemplaza.

## Uso

```bash
# 1) Una sola vez: crear el perfil y loguearse en el iHost
./scripts/ihost-login.sh

# 2) Ver qué haría, sin escribir nada
node scripts/ihost-update.mjs --dry-run

# 3) Actualizar
node scripts/ihost-update.mjs

# 4) Programar el timer (red de seguridad)
./scripts/ihost-update-install.sh
```

### Flags de `ihost-update.mjs`

| Flag | Efecto |
|---|---|
| `--dry-run` | Lista targets, estados y acciones planeadas; no hace `POST`. |
| `--json` | Imprime un único resumen JSON por stdout. |
| `--timeout <s>` | Timeout del upgrade por contenedor (default `600`). |
| `--profile <ruta>` | Perfil de Chrome alternativo. |
| `--targets <lista>` | Imágenes objetivo separadas por coma. |
| `--verbose` | Log detallado (el token siempre como `Bearer ***`). |
| `--debug-api` | Imprime la forma de las respuestas (status y claves). |
| `--log-file <ruta>` | Escribe además a un archivo, truncado a 1 MiB. |
| `--help` | Ayuda y tabla de códigos de salida. |

### Variables de entorno

| Variable | Default | Uso |
|---|---|---|
| `IHOST_BASE_URL` | `http://ihost.local` | Origen de la API. |
| `IHOST_HEALTH_URL` | `$IHOST_BASE_URL:8088/health` | Health check final. |
| `IHOST_UPDATE_TARGETS` | las 3 imágenes del proyecto | Targets alternativos. |
| `CHROME_BIN` | autodetección | Binario de Chrome/Chromium. |
| `IHOST_HEALTH_TIMEOUT` | `120` | Segundos de reintento del health check. |
| `IHOST_TOKEN` | — | **Solo tests/diagnóstico**: usa el token y no lanza Chrome. |

### Códigos de salida

| Código | Significado | Acción sugerida |
|---|---|---|
| `0` | Éxito o nada por hacer | — |
| `2` | Uso/configuración (Chrome ausente, perfil dentro del repo) | Revisá `--help` y el perfil. |
| `3` | Sesión/autenticación inválida o ausente | `./scripts/ihost-login.sh` |
| `4` | Error de la API o upgrade rechazado | Revisá `--debug-api` y la UI del iHost. |
| `5` | Timeout esperando el upgrade | Subí `--timeout` o revisá la descarga en el iHost. |
| `6` | Verificación posterior fallida | Revisá el contenedor y `/health`. |
| `7` | Otra ejecución en curso (lock) | Esperá o revisá el lock stale. |

## Login del perfil

`scripts/ihost-login.sh` crea el perfil en
`${XDG_CONFIG_HOME:-$HOME/.config}/p40la/ihost-chrome-profile` con permisos
`0700` y abre Chrome **visible** en `http://ihost.local` para que inicies sesión
una vez. Al cerrar la ventana, Chrome hace flush de las cookies.

```bash
./scripts/ihost-login.sh            # login manual
./scripts/ihost-login.sh --check    # ¿existe el perfil y tiene 0700?
./scripts/ihost-login.sh --help
```

### Bootstrap desde otro perfil (opcional)

```bash
./scripts/ihost-login.sh --bootstrap
./scripts/ihost-login.sh --bootstrap ~/.config/google-chrome
```

Copia un perfil existente y verifica la sesión en headless. Se niega (exit 1)
si hay un Chrome usando ese perfil de origen: lo detecta por `--user-data-dir`
visible en el `cmdline`, por el `SingletonLock` del perfil con PID vivo y por
procesos Chrome que lo mencionan, así que también cubre al Chrome por defecto
(`~/.config/google-chrome`), que no pasa `--user-data-dir`. **Importante**: las cookies `v11` de un
perfil con keyring no se descifran con `--password-store=basic`; si la
verificación falla, el camino correcto es `./scripts/ihost-login.sh` sin
`--bootstrap` y loguearse una vez.

## Instalación del timer (systemd de usuario)

```bash
./scripts/ihost-update-install.sh            # instala, habilita e inicia el timer
./scripts/ihost-update-install.sh --print    # muestra las unidades
./scripts/ihost-update-install.sh --dry-run  # muestra qué haría
./scripts/ihost-update-install.sh --uninstall
```

- Unidades: `~/.config/systemd/user/p40la-ihost-update.{service,timer}`.
- Timer: `OnBootSec=2min` + `OnCalendar=*:0/15` + `Persistent=true` (catch-up
  real tras un apagado; `Persistent` solo aplica a `OnCalendar`).
- `WorkingDirectory` y `ExecStart` apuntan al **worktree principal** del repo
  (`p40la-ihost`), nunca al worktree de una spec.
- Si `Linger=no`, el instalador avisa (no falla):
  `sudo loginctl enable-linger $(id -un)`.

Verificación:

```bash
systemctl --user list-timers p40la-ihost-update.timer
systemctl --user start p40la-ihost-update.service
journalctl --user -u p40la-ihost-update.service -n 50
```

## Integración con `release.sh`

- `P40LA_OPEN_BROWSER=auto|1|0` (default `auto`): `auto` abre el navegador solo
  con sesión gráfica y sin `CI`, `PAPERCLIP_RUN_ID`, `PAPERCLIP_TASK_ID` ni
  `OPENCODE`. Las URLs de los workflows siempre quedan en el resumen.
- `P40LA_IHOST_UPDATE=0` desactiva el disparo automático.
- Tras confirmar los workflows y si se publicó al menos un artefacto, el release
  ejecuta `systemctl --user start --no-block p40la-ihost-update.service`. No
  bloquea el release y un fallo solo deja un aviso.

## Verificación

```bash
# Estado de la última corrida (sin token)
cat ~/.local/state/p40la/ihost-update.json

# Log del servicio
journalctl --user -u p40la-ihost-update.service -n 100

# Health del app
curl -s http://ihost.local:8088/health   # {"status":"ok"}
```

El state file contiene `started_at`, `finished_at`, `result`, `exit_code`,
`targets[]` (con `before`/`after`/`status`/`action`) y `health`.

> **Límite (ADR-006)**: `/health` no expone versión y `addon_info.addon_version`
> es `latest`. El flujo verifica que el contenedor esté `running`, sin
> `UpdatesAvailable` y con health OK; **no** afirma «versión X desplegada». La
> evidencia de versión es el tag publicado y el log del iHost.

## Troubleshooting

| Síntoma | Causa probable | Solución |
|---|---|---|
| Salida `3`, «sesión del iHost no disponible» | El perfil no tiene sesión o caducó | `./scripts/ihost-login.sh` |
| Salida `3`, `{"error":401}` | Token expirado | Re-loguear con `ihost-login.sh`. |
| Salida `3`, `{"error":400}` | Falta el header `Authorization` | Verificá que la SPA cargue y haya sesión. |
| Salida `2` | Chrome ausente o perfil dentro del repo | Instalá Chrome / mové el perfil fuera del repo. |
| Salida `5` | El iHost tarda en descargar la imagen | Subí `--timeout` (default 600 s). |
| Salida `6` | El contenedor no volvió `running` o `/health` falla | Revisá la UI del iHost y el volumen `/app/data`; recuperá manualmente si hace falta. |
| Salida `7` | Otra corrida en curso | Esperá al timer o revisá el lock. |
| El timer no corre | `Linger=no` o unidad no instalada | `loginctl enable-linger` y `ihost-update-install.sh`. |
| `systemctl --user` falla sin sesión | Falta el bus del usuario | El release exporta `XDG_RUNTIME_DIR`/`DBUS_SESSION_BUS_ADDRESS`; el timer requiere linger. |
| `--bootstrap` no conserva la sesión | Perfil `v11` (keyring) | Re-loguear con `ihost-login.sh`. |
| `--bootstrap` dice que hay un Chrome usando el perfil | Chrome abierto con ese perfil (aunque sea el de por defecto) | Cerralo y repetí. Un `SingletonLock` de un Chrome que crasheó no bloquea. |
| Dos corridas seguidas fallan con `4` por CDP | `DevToolsActivePort` viejo en el perfil | Actualizá el script: borra el archivo antes del `spawn` y valida `/json/version`. |
| La API cambió | `POST /upgrade` es una API interna no documentada | Capturá el contrato real desde DevTools (Network) y ajustá `requestUpgrade()`; usá `--debug-api`. |

### Lock

El lock vive en `${XDG_CACHE_HOME:-$HOME/.cache}/p40la/ihost-update.lock.d`.
Si existe y tiene menos de 30 minutos, sale con `7`; si es más viejo, lo reporta
y lo reemplaza. No lo borres a mano mientras haya una corrida activa.

### Procesos de Chrome

El script termina únicamente el Chrome que él mismo lanzó (`Browser.close`, luego
`SIGTERM` y `SIGKILL`). No usa utilidades que maten todos los procesos del
sistema. Si ves Chrome huérfanos, revisá `pgrep -af -- "--user-data-dir=<perfil>"`.

## Seguridad

- El token vive **solo en memoria**; nunca se escribe en disco ni se imprime
  (en logs y `--debug-api` aparece como `Bearer ***`).
- El perfil de Chrome contiene cookies de sesión: `0700`, fuera del repo. El
  script se niega a usar un perfil dentro del repositorio.
- No se guardan credenciales del iHost en el repositorio ni en variables del
  sistema.
- **Incidente** (`SEC-INCIDENT`): si el perfil o un token se commitea o se
  expone, borrá el perfil, re-logueate con `ihost-login.sh`, purgá el dato del
  árbol y de la historia, documentá el incidente y avisá al usuario. Rotar la
  sesión del iHost cerrando sesión en el dispositivo.

## Límites conocidos

- El flujo corre en la máquina del operador; si está apagada, el update espera.
- El timer necesita `systemd` de usuario (Linux). En macOS solo hay soporte
  best-effort de login, no del timer.
- La API de upgrade es interna y no está documentada: puede cambiar con una
  actualización del firmware del iHost.
- Actualizar el contenedor MCP reinicia el proceso; los clientes MCP reconectan
  en una ventana corta.
- El contenedor actualizado conserva el volumen `/app/data` que gestiona el
  iHost; este flujo nunca toca `data/app.db`.

## Referencias

- `docs/ihost.md` — instalación y actualización en el iHost.
- `docs/rules/50-security.md` — PII, secretos e incidentes.
- `docs/rules/70-delivery.md` — release, Docker multi-arch y deploy.
- CDP: <https://chromedevtools.github.io/devtools-protocol/>
