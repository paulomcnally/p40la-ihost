#!/usr/bin/env bash
#
# ihost-update-install.sh — Instala las unidades systemd de usuario para
# actualizar automáticamente las imágenes del iHost (SPEC-190).
#
# Instala:
#   ~/.config/systemd/user/p40la-ihost-update.service  (oneshot)
#   ~/.config/systemd/user/p40la-ihost-update.timer    (cada 15 min + al boot)
#
# Las rutas del repo y de Node se resuelven al instalar. La raíz del repo es
# SIEMPRE el worktree principal (`git worktree list --porcelain`, primera
# entrada): una unidad apuntando a `p40la-ihost-spec-XXX` dejaría de funcionar
# al eliminar ese worktree tras el release.
#
# Uso:
#   ./scripts/ihost-update-install.sh            # instala y habilita el timer
#   ./scripts/ihost-update-install.sh --print    # muestra las unidades sin escribir
#   ./scripts/ihost-update-install.sh --dry-run  # muestra qué haría, sin escribir
#   ./scripts/ihost-update-install.sh --uninstall
#   ./scripts/ihost-update-install.sh --help

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

log() {
  printf '[%s] ihost-update-install: %s\n' "$(date '+%Y-%m-%d %H:%M:%S')" "$*" >&2
}

warn() {
  printf '[%s] ihost-update-install: AVISO: %s\n' "$(date '+%Y-%m-%d %H:%M:%S')" "$*" >&2
}

fail() {
  printf '[%s] ihost-update-install: ERROR: %s\n' "$(date '+%Y-%m-%d %H:%M:%S')" "$*" >&2
  exit 1
}

usage() {
  cat <<'EOF'
Uso:
  ./scripts/ihost-update-install.sh            # instala, habilita e inicia el timer
  ./scripts/ihost-update-install.sh --print    # imprime las unidades sin escribir
  ./scripts/ihost-update-install.sh --dry-run  # muestra los cambios sin escribir
  ./scripts/ihost-update-install.sh --uninstall
  ./scripts/ihost-update-install.sh --help

Instala p40la-ihost-update.service y p40la-ihost-update.timer como unidades de
usuario. Rutas resueltas al worktree principal del repo y al binario de Node.
EOF
}

MODE="install"
case "${1:-}" in
  --help|-h)
    usage
    exit 0
    ;;
  --print)
    MODE="print"
    ;;
  --dry-run)
    MODE="dry-run"
    ;;
  --uninstall)
    MODE="uninstall"
    ;;
  "")
    ;;
  *)
    fail "opción desconocida: $1 (ver --help)"
    ;;
esac

# Raíz del worktree principal: primera entrada de `git worktree list`.
resolve_main_worktree() {
  local repo_root=""
  repo_root="$(git -C "${SCRIPT_DIR}/.." worktree list --porcelain 2>/dev/null \
    | awk '/^worktree /{print $2; exit}')" || true
  if [[ -z "${repo_root}" ]]; then
    repo_root="$(cd "${SCRIPT_DIR}/.." && pwd)"
  fi
  printf '%s' "${repo_root}"
}

REPO_ROOT="$(resolve_main_worktree)"
NODE_BIN="$(command -v node 2>/dev/null || true)"
SERVICE_DIR="${XDG_CONFIG_HOME:-$HOME/.config}/systemd/user"
SERVICE_FILE="${SERVICE_DIR}/p40la-ihost-update.service"
TIMER_FILE="${SERVICE_DIR}/p40la-ihost-update.timer"
UPDATE_SCRIPT="${REPO_ROOT}/scripts/ihost-update.mjs"

service_unit() {
  cat <<EOF
[Unit]
Description=p40la-ihost - actualiza imagenes Docker del iHost
After=network-online.target
Wants=network-online.target

[Service]
Type=oneshot
WorkingDirectory=${REPO_ROOT}
ExecStart=${NODE_BIN} ${UPDATE_SCRIPT}
TimeoutStartSec=900
Nice=10
EOF
}

timer_unit() {
  cat <<'EOF'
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
EOF
}

check_prerequisites() {
  [[ -n "${NODE_BIN}" ]] || fail "node no está en PATH; instalá Node 22+ antes de instalar el timer."
  if [[ ! -f "${UPDATE_SCRIPT}" ]]; then
    if [[ -f "${SCRIPT_DIR}/ihost-update.mjs" ]]; then
      warn "el worktree principal (${REPO_ROOT}) todavía no tiene scripts/ihost-update.mjs."
      warn "la unidad funcionará cuando el release integre la spec en main."
    else
      fail "no se encontró scripts/ihost-update.mjs."
    fi
  fi
}

check_linger() {
  if ! command -v loginctl >/dev/null 2>&1; then
    return 0
  fi
  local linger
  linger="$(loginctl show-user "$(id -un)" --property=Linger 2>/dev/null || true)"
  if [[ "${linger}" == "Linger=no" ]]; then
    warn "Linger=no: el timer de usuario no correrá sin sesión abierta."
    warn "Habilitalo con: sudo loginctl enable-linger $(id -un)"
  fi
}

write_units() {
  mkdir -p "${SERVICE_DIR}"
  service_unit > "${SERVICE_FILE}"
  timer_unit > "${TIMER_FILE}"
  chmod 0644 "${SERVICE_FILE}" "${TIMER_FILE}"
}

systemctl_user() {
  if ! command -v systemctl >/dev/null 2>&1; then
    warn "systemctl no está disponible; las unidades quedaron escritas pero no se habilitaron."
    return 1
  fi
  export XDG_RUNTIME_DIR="${XDG_RUNTIME_DIR:-/run/user/$(id -u)}"
  export DBUS_SESSION_BUS_ADDRESS="${DBUS_SESSION_BUS_ADDRESS:-unix:path=${XDG_RUNTIME_DIR}/bus}"
  systemctl --user "$@"
}

case "${MODE}" in
  print)
    printf '# %s\n' "${SERVICE_FILE}"
    service_unit
    printf '\n# %s\n' "${TIMER_FILE}"
    timer_unit
    ;;
  dry-run)
    check_prerequisites
    printf 'repo principal: %s\n' "${REPO_ROOT}"
    printf 'node: %s\n' "${NODE_BIN}"
    printf 'service: %s\n' "${SERVICE_FILE}"
    printf 'timer:   %s\n' "${TIMER_FILE}"
    printf '(dry-run: no se escribe nada)\n'
    ;;
  install)
    check_prerequisites
    write_units
    log "unidades escritas en ${SERVICE_DIR}"
    if systemctl_user daemon-reload && systemctl_user enable --now p40la-ihost-update.timer; then
      log "timer habilitado: p40la-ihost-update.timer"
    else
      warn "no se pudo habilitar el timer con systemctl --user."
    fi
    check_linger
    ;;
  uninstall)
    if command -v systemctl >/dev/null 2>&1; then
      systemctl_user disable --now p40la-ihost-update.timer >/dev/null 2>&1 || true
    fi
    rm -f "${SERVICE_FILE}" "${TIMER_FILE}"
    log "unidades eliminadas de ${SERVICE_DIR}"
    if command -v systemctl >/dev/null 2>&1; then
      systemctl_user daemon-reload >/dev/null 2>&1 || true
    fi
    ;;
esac
