#!/usr/bin/env bash
#
# Tests de scripts/ihost-login.sh (SPEC-190, FAIL-2 de QA).
#
# Cubre el guard de `--bootstrap`: debe negarse (exit 1) si el perfil de origen
# está en uso por un Chrome, incluso cuando es el perfil por defecto (que no
# pasa `--user-data-dir`), y no debe bloquearse por procesos ajenos ni por un
# SingletonLock stale.
#
# Usa perfiles sintéticos en un directorio temporal; no toca el perfil real del
# operador. Uso: ./scripts/test-ihost-login.sh

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "${SCRIPT_DIR}/.." && pwd)"
LOGIN="${REPO_ROOT}/scripts/ihost-login.sh"

WORK_ROOT="$(mktemp -d "${TMPDIR:-/tmp}/ihost-login-test.XXXXXX")"
CHILDREN=()

cleanup() {
  local pid
  for pid in "${CHILDREN[@]:-}"; do
    [[ -n "${pid}" ]] && kill "${pid}" 2>/dev/null || true
  done
  rm -rf "${WORK_ROOT}"
}
trap cleanup EXIT

PASSED=0
FAILED=0

pass() {
  PASSED=$((PASSED + 1))
  printf 'ok   %s\n' "$1"
}

fail() {
  FAILED=$((FAILED + 1))
  printf 'FAIL %s\n' "$1"
  if [[ -n "${2:-}" && -f "${2:-}" ]]; then
    printf '     --- salida ---\n'
    sed 's/^/     /' "$2" | tail -20
    printf '     --------------\n'
  fi
}

# Chrome falso: argv[0] contiene "chrome" y no pasa --user-data-dir.
FAKE_PID=""
start_fake_chrome() {
  bash -c 'exec -a chrome sleep 120' >/dev/null 2>&1 &
  FAKE_PID=$!
  CHILDREN+=("${FAKE_PID}")
}

# Stub de node para saltar la verificación headless del bootstrap.
mkdir -p "${WORK_ROOT}/bin"
cat > "${WORK_ROOT}/bin/node" <<'EOF'
#!/usr/bin/env bash
exit 0
EOF
chmod +x "${WORK_ROOT}/bin/node"

# -----------------------------------------------------------------------------
# 1. Perfil por defecto (~/.config/google-chrome) usado por un Chrome normal.
# -----------------------------------------------------------------------------
fx_home="${WORK_ROOT}/home"
default_src="${fx_home}/.config/google-chrome"
mkdir -p "${default_src}"
printf 'demo-cookie\n' > "${default_src}/Cookies"

out="${WORK_ROOT}/default-live.out"
start_fake_chrome
pid="${FAKE_PID}"
ln -s "$(hostname)-${pid}" "${default_src}/SingletonLock"

if HOME="${fx_home}" PATH="${WORK_ROOT}/bin:${PATH}" \
  "${LOGIN}" --bootstrap >"${out}" 2>&1; then
  fail "--bootstrap se niega con el perfil por defecto en uso (SingletonLock)" "${out}"
else
  rc=$?
  if [[ ${rc} -eq 1 ]] && grep -q 'hay un Chrome usando' "${out}"; then
    pass "--bootstrap se niega con el perfil por defecto en uso (SingletonLock)"
  else
    fail "--bootstrap se niega con el perfil por defecto en uso (rc=${rc})" "${out}"
  fi
fi
kill "${pid}" 2>/dev/null || true

# -----------------------------------------------------------------------------
# 2. Proceso con --user-data-dir explícito (guard original por pgrep).
# -----------------------------------------------------------------------------
src_pgrep="${WORK_ROOT}/src-pgrep"
mkdir -p "${src_pgrep}"
printf 'demo-cookie\n' > "${src_pgrep}/Cookies"
out="${WORK_ROOT}/pgrep.out"

python3 -c 'import time; time.sleep(120)' --user-data-dir="${src_pgrep}" &
pid=$!
CHILDREN+=("${pid}")

if IHOST_CHROME_PROFILE="${WORK_ROOT}/dest-pgrep" PATH="${WORK_ROOT}/bin:${PATH}" \
  "${LOGIN}" --bootstrap "${src_pgrep}" >"${out}" 2>&1; then
  fail "--bootstrap se niega con --user-data-dir explícito" "${out}"
else
  if grep -q 'hay un Chrome usando' "${out}"; then
    pass "--bootstrap se niega con --user-data-dir explícito"
  else
    fail "--bootstrap se niega con --user-data-dir explícito" "${out}"
  fi
fi
kill "${pid}" 2>/dev/null || true

# -----------------------------------------------------------------------------
# 3. SingletonLock stale (PID muerto) no bloquea.
# -----------------------------------------------------------------------------
src_stale="${WORK_ROOT}/src-stale"
mkdir -p "${src_stale}"
printf 'demo-cookie\n' > "${src_stale}/Cookies"
ln -s "demo-host-999999" "${src_stale}/SingletonLock"
out="${WORK_ROOT}/stale.out"

if IHOST_CHROME_PROFILE="${WORK_ROOT}/dest-stale" PATH="${WORK_ROOT}/bin:${PATH}" \
  "${LOGIN}" --bootstrap "${src_stale}" >"${out}" 2>&1; then
  if grep -q 'copiando' "${out}" && [[ -f "${WORK_ROOT}/dest-stale/Cookies" ]]; then
    pass "un SingletonLock stale no bloquea el --bootstrap"
  else
    fail "un SingletonLock stale no bloquea el --bootstrap" "${out}"
  fi
else
  fail "un SingletonLock stale no bloquea el --bootstrap (exit != 0)" "${out}"
fi

# -----------------------------------------------------------------------------
# 4. Un proceso ajeno que menciona la ruta no bloquea (sin falso positivo).
# -----------------------------------------------------------------------------
src_foreign="${WORK_ROOT}/src-foreign"
mkdir -p "${src_foreign}"
printf 'demo-cookie\n' > "${src_foreign}/Cookies"
out="${WORK_ROOT}/foreign.out"

bash -c 'sleep 120' _ "${src_foreign}" &
pid=$!
CHILDREN+=("${pid}")

if IHOST_CHROME_PROFILE="${WORK_ROOT}/dest-foreign" PATH="${WORK_ROOT}/bin:${PATH}" \
  "${LOGIN}" --bootstrap "${src_foreign}" >"${out}" 2>&1; then
  if grep -q 'copiando' "${out}"; then
    pass "un proceso ajeno con la ruta en su cmdline no bloquea"
  else
    fail "un proceso ajeno con la ruta en su cmdline no bloquea" "${out}"
  fi
else
  fail "un proceso ajeno con la ruta en su cmdline no bloquea (exit != 0)" "${out}"
fi
kill "${pid}" 2>/dev/null || true

printf '\n%d pasado(s), %d fallo(s)\n' "${PASSED}" "${FAILED}"
[[ ${FAILED} -eq 0 ]]
