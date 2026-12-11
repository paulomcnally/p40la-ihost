#!/usr/bin/env bash
#
# ihost-login.sh — Prepara el perfil de Chrome con la sesión del iHost (SPEC-190).
#
# Abre Chrome VISIBLE con el perfil dedicado para que el usuario inicie sesión
# una sola vez en `http://ihost.local`. El perfil resultante lo reutiliza
# `scripts/ihost-update.mjs` para capturar el header Authorization por CDP.
#
# Uso:
#   ./scripts/ihost-login.sh                    # login manual (Chrome visible)
#   ./scripts/ihost-login.sh --check            # verifica que el perfil exista con 0700
#   ./scripts/ihost-login.sh --bootstrap        # copia ~/.config/google-chrome
#   ./scripts/ihost-login.sh --bootstrap <ruta> # copia un perfil de Chrome específico
#   ./scripts/ihost-login.sh --profile <ruta>   # perfil alternativo
#   ./scripts/ihost-login.sh --help
#
# Requisitos: bash, google-chrome/chromium. El perfil vive fuera del repo.

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "${SCRIPT_DIR}/.." && pwd)"
UPDATE_SCRIPT="${SCRIPT_DIR}/ihost-update.mjs"

PROFILE="${IHOST_CHROME_PROFILE:-${XDG_CONFIG_HOME:-$HOME/.config}/p40la/ihost-chrome-profile}"
PASSWORD_STORE="${IHOST_PASSWORD_STORE:-basic}"
BASE_URL="${IHOST_BASE_URL:-http://ihost.local}"
MODE="login"
BOOTSTRAP_SOURCE=""

log() {
  printf '[%s] ihost-login: %s\n' "$(date '+%Y-%m-%d %H:%M:%S')" "$*" >&2
}

fail() {
  printf '[%s] ihost-login: ERROR: %s\n' "$(date '+%Y-%m-%d %H:%M:%S')" "$*" >&2
  exit 1
}

usage() {
  cat <<'EOF'
Uso:
  ./scripts/ihost-login.sh                    # abre Chrome visible para loguearse una vez
  ./scripts/ihost-login.sh --check            # verifica que el perfil exista y tenga 0700
  ./scripts/ihost-login.sh --bootstrap        # copia el perfil de ~/.config/google-chrome
  ./scripts/ihost-login.sh --bootstrap <ruta> # copia el perfil indicado
  ./scripts/ihost-login.sh --profile <ruta>   # usa otro perfil
  ./scripts/ihost-login.sh --help

Variables de entorno:
  IHOST_CHROME_PROFILE  Ruta del perfil (default: ~/.config/p40la/ihost-chrome-profile).
  IHOST_PASSWORD_STORE  Store de contraseñas de Chrome (default: basic).
  IHOST_BASE_URL        URL del iHost (default: http://ihost.local).
  CHROME_BIN            Binario de Chrome/Chromium.
EOF
}

resolve_chrome() {
  if [[ -n "${CHROME_BIN:-}" ]]; then
    printf '%s' "${CHROME_BIN}"
    return 0
  fi
  local candidate
  for candidate in google-chrome google-chrome-stable chromium chromium-browser; do
    if command -v "${candidate}" >/dev/null 2>&1; then
      command -v "${candidate}"
      return 0
    fi
  done
  return 1
}

ensure_profile_dir() {
  mkdir -p "${PROFILE}"
  chmod 0700 "${PROFILE}" 2>/dev/null || true
  local mode
  mode="$(stat -c '%a' "${PROFILE}" 2>/dev/null || printf '?')"
  if [[ "${mode}" != "700" ]]; then
    chmod 0700 "${PROFILE}"
    log "permisos del perfil corregidos a 0700 (estaban en ${mode})."
  fi
}

reject_profile_in_repo() {
  local resolved
  resolved="$(cd "$(dirname "${PROFILE}")" 2>/dev/null && pwd)/$(basename "${PROFILE}")" || resolved="${PROFILE}"
  case "${resolved}" in
    "${REPO_ROOT}"|"${REPO_ROOT}"/*)
      fail "el perfil no puede vivir dentro del repositorio: ${resolved}"
      ;;
  esac
}

show_check() {
  if [[ ! -d "${PROFILE}" ]]; then
    printf 'perfil: %s\n' "${PROFILE}"
    printf 'estado: no existe\n'
    printf 'accion: ./scripts/ihost-login.sh\n'
    return 1
  fi
  local mode
  mode="$(stat -c '%a' "${PROFILE}" 2>/dev/null || printf '?')"
  printf 'perfil: %s\n' "${PROFILE}"
  printf 'modo: %s\n' "${mode}"
  if [[ "${mode}" == "700" ]]; then
    printf 'estado: ok\n'
    return 0
  fi
  printf 'estado: permisos flojos (se corrigen en la próxima corrida)\n'
  return 1
}

# Un SingletonLock de Chrome es un symlink `<hostname>-<pid>` que solo existe
# mientras el navegador usa ese perfil. Un lock stale (PID muerto) no bloquea.
singleton_lock_alive() {
  local lock="$1" target pid
  [[ -e "${lock}" || -L "${lock}" ]] || return 1
  target="$(readlink "${lock}" 2>/dev/null || true)"
  [[ -n "${target}" ]] || return 1
  pid="${target##*-}"
  [[ "${pid}" =~ ^[0-9]+$ ]] || return 1
  kill -0 "${pid}" 2>/dev/null || return 1
  # Reduce falsos positivos por reutilización del PID.
  if [[ -r "/proc/${pid}/cmdline" ]]; then
    tr '\0' ' ' < "/proc/${pid}/cmdline" 2>/dev/null | grep -qi 'chrom' || return 1
  fi
  return 0
}

# El Chrome por defecto no pasa `--user-data-dir`, así que `pgrep` no lo ve:
# se revisa también el SingletonLock y el cmdline de los procesos Chrome.
profile_in_use() {
  local source="$1" entry cmdline

  if command -v pgrep >/dev/null 2>&1 \
    && pgrep -af -- "--user-data-dir=${source}" >/dev/null 2>&1; then
    return 0
  fi

  if [[ -d /proc ]]; then
    for entry in /proc/[0-9]*; do
      [[ -r "${entry}/cmdline" ]] || continue
      cmdline="$(tr '\0' ' ' < "${entry}/cmdline" 2>/dev/null || true)"
      if [[ "${cmdline}" == *chrom* && "${cmdline}" == *"${source}"* ]]; then
        return 0
      fi
    done
  fi

  if singleton_lock_alive "${source}/SingletonLock"; then
    return 0
  fi

  return 1
}

bootstrap_profile() {
  local source="${BOOTSTRAP_SOURCE:-$HOME/.config/google-chrome}"
  if [[ ! -d "${source}" ]]; then
    fail "el perfil de origen no existe: ${source}"
  fi

  if profile_in_use "${source}"; then
    fail "hay un Chrome usando ${source}; cerralo antes de hacer --bootstrap."
  fi

  log "copiando ${source} -> ${PROFILE}"
  rm -rf "${PROFILE}"
  mkdir -p "${PROFILE}"
  chmod 0700 "${PROFILE}"
  cp -a "${source}/." "${PROFILE}/"
  chmod 0700 "${PROFILE}" 2>/dev/null || true
  find "${PROFILE}" -type f -exec chmod 0600 {} + 2>/dev/null || true

  # Las cookies v11 (keyring) no se descifran con --password-store=basic
  # (SPEC-190 §4.1). Verifica la sesión y, si falla, indica re-loguear.
  log "verificando la sesión con Chrome headless (--password-store=${PASSWORD_STORE})..."
  if [[ -x "${UPDATE_SCRIPT}" || -f "${UPDATE_SCRIPT}" ]] && command -v node >/dev/null 2>&1; then
    if node "${UPDATE_SCRIPT}" --dry-run --profile "${PROFILE}" >/dev/null 2>&1; then
      log "sesión verificada: el perfil quedó listo."
      return 0
    fi
  fi

  log "la sesión no pudo verificarse con este perfil copiado."
  log "si el perfil original usa keyring (cookies v11), ejecutá:"
  log "  ./scripts/ihost-login.sh    # y logueate una vez en Chrome"
  return 1
}

login_visible() {
  local chrome
  chrome="$(resolve_chrome)" || fail "Chrome/Chromium no encontrado (definí CHROME_BIN)."

  reject_profile_in_repo
  ensure_profile_dir

  log "perfil=${PROFILE}"
  log "abriendo Chrome visible en ${BASE_URL} (cerrá la ventana al terminar el login)"

  local pid
  "${chrome}" \
    --user-data-dir="${PROFILE}" \
    --no-first-run \
    --no-default-browser-check \
    --password-store="${PASSWORD_STORE}" \
    "${BASE_URL}" \
    >/dev/null 2>&1 &
  pid=$!

  trap 'kill -TERM "${pid}" 2>/dev/null || true' INT TERM
  wait "${pid}" || true

  # Si algo lo dejó vivo, pide un cierre ordenado para que Chrome haga flush
  # de las cookies antes de salir.
  if kill -0 "${pid}" 2>/dev/null; then
    kill -TERM "${pid}" 2>/dev/null || true
    wait "${pid}" 2>/dev/null || true
  fi
  trap - INT TERM

  log "Chrome cerrado; la sesión quedó en ${PROFILE}"
}

while [[ $# -gt 0 ]]; do
  case "$1" in
    --help|-h)
      usage
      exit 0
      ;;
    --check)
      MODE="check"
      shift
      ;;
    --bootstrap)
      MODE="bootstrap"
      shift
      if [[ $# -gt 0 && "$1" != --* ]]; then
        BOOTSTRAP_SOURCE="$1"
        shift
      fi
      ;;
    --profile)
      [[ $# -ge 2 ]] || fail "falta el valor de --profile"
      PROFILE="$2"
      shift 2
      ;;
    *)
      fail "opción desconocida: $1 (ver --help)"
      ;;
  esac
done

case "${MODE}" in
  check)
    show_check
    exit $?
    ;;
  bootstrap)
    reject_profile_in_repo
    ensure_profile_dir
    bootstrap_profile
    exit $?
    ;;
  login)
    login_visible
    ;;
esac
