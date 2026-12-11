#!/usr/bin/env node
/**
 * ihost-update.mjs — Actualiza las imágenes Docker del iHost (SPEC-190).
 *
 * Flujo determinista, sin IA ni LLM: reutiliza la sesión de un perfil de Chrome
 * dedicado, captura el header `Authorization` del tráfico real de la app por
 * CDP, consulta la API interna del iHost y actualiza solo los contenedores del
 * proyecto que tengan `upgrade_info.state === "UpdatesAvailable"`.
 *
 * Vive en la máquina del operador (la que corre `release.sh`), no en el iHost.
 * Sin dependencias externas: solo módulos de Node 22+ (`fetch` y `WebSocket`
 * son globales desde Node 22).
 *
 * Uso: node scripts/ihost-update.mjs [opciones]
 * Documentación: docs/deployment/ihost-auto-update.md
 */

import { spawn } from 'node:child_process';
import {
  appendFileSync,
  constants as fsConstants,
  existsSync,
  mkdirSync,
  renameSync,
  rmSync,
  statSync,
  truncateSync,
  writeFileSync,
} from 'node:fs';
import fs from 'node:fs/promises';
import os from 'node:os';
import path from 'node:path';
import { fileURLToPath, pathToFileURL } from 'node:url';

const SCRIPT_FILE = fileURLToPath(import.meta.url);
const SCRIPT_DIR = path.dirname(SCRIPT_FILE);

export const DEFAULT_TARGETS = Object.freeze([
  'paulomcnally/p40la-ihost',
  'paulomcnally/p40la-mcp',
  'paulomcnally/p40la-mcp-tailscale',
]);

export const EXIT_CODES = Object.freeze({
  OK: 0,
  USAGE: 2,
  AUTH: 3,
  API: 4,
  UPGRADE_TIMEOUT: 5,
  VERIFY: 6,
  LOCKED: 7,
});

export const LOCK_STALE_MS = 30 * 60 * 1000;
export const MAX_LOG_BYTES = 1024 * 1024;
export const TOKEN_CAPTURE_TIMEOUT_MS = 20000;
export const CHROME_START_TIMEOUT_MS = 10000;
export const UPGRADE_ACCEPTANCE_WINDOW_MS = 30000;
export const HEALTH_TIMEOUT_MS = 120000;
export const POLL_INTERVAL_MS = 2000;

export const UPGRADE_STATE = Object.freeze({
  PENDING: 'pending',
  DONE: 'done',
  TRANSIENT: 'transient',
});

const API_PREFIX = '/api/v1/rest';

// -----------------------------------------------------------------------------
// Helpers puros (testeables sin Chrome ni red)
// -----------------------------------------------------------------------------

export function sleep(ms) {
  return new Promise((resolve) => setTimeout(resolve, ms));
}

export function formatLogLine(date, message) {
  const d = date instanceof Date ? date : new Date(date);
  const pad = (n) => String(n).padStart(2, '0');
  const stamp =
    `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ` +
    `${pad(d.getHours())}:${pad(d.getMinutes())}:${pad(d.getSeconds())}`;
  return `[${stamp}] ihost-update: ${message}`;
}

export function normalizeTargets(value) {
  if (value === undefined || value === null) return [];
  const list = Array.isArray(value) ? value : String(value).split(',');
  const seen = new Set();
  const out = [];
  for (const raw of list) {
    const name = String(raw ?? '').trim();
    if (!name || seen.has(name)) continue;
    if (/\s/.test(name)) continue;
    seen.add(name);
    out.push(name);
  }
  return out;
}

export function selectTargets(containers, targets) {
  const wanted = new Set(normalizeTargets(targets));
  if (!Array.isArray(containers)) return [];
  return containers.filter((container) => container && wanted.has(container.container_name));
}

export function duplicateTargetNames(containers) {
  const counts = new Map();
  for (const container of Array.isArray(containers) ? containers : []) {
    if (!container || !container.container_name) continue;
    counts.set(container.container_name, (counts.get(container.container_name) ?? 0) + 1);
  }
  return [...counts.entries()].filter(([, count]) => count > 1).map(([name]) => name);
}

export function classifyUpgradeState(state) {
  switch (state) {
    case 'UpdatesAvailable':
      return UPGRADE_STATE.PENDING;
    case 'NoUpdatesAvailable':
    case 'UpgradeCompleted':
      return UPGRADE_STATE.DONE;
    default:
      return UPGRADE_STATE.TRANSIENT;
  }
}

/**
 * Interpreta el envelope del iHost: siempre HTTP 200 y el resultado en el
 * cuerpo. `error === 0` (o ausencia de `error`) es éxito.
 */
export function parseApiEnvelope(bodyText, httpStatus = 200) {
  const text = typeof bodyText === 'string' ? bodyText : String(bodyText ?? '');
  let parsed;
  try {
    parsed = JSON.parse(text);
  } catch {
    return {
      httpStatus,
      json: false,
      ok: false,
      errorCode: null,
      msg: 'respuesta no JSON',
      data: null,
    };
  }
  if (!parsed || typeof parsed !== 'object' || Array.isArray(parsed)) {
    return {
      httpStatus,
      json: true,
      ok: false,
      errorCode: null,
      msg: 'envelope inválido',
      data: null,
    };
  }
  const hasError = Object.prototype.hasOwnProperty.call(parsed, 'error') && parsed.error !== null;
  const errorCode = hasError ? Number(parsed.error) : 0;
  const ok = (!hasError || errorCode === 0) && httpStatus < 400;
  return {
    httpStatus,
    json: true,
    ok,
    errorCode: Number.isFinite(errorCode) ? errorCode : null,
    msg: typeof parsed.msg === 'string' ? parsed.msg : '',
    data: parsed.data ?? null,
  };
}

/** Código de salida para un envelope fallido, o null si es exitoso. */
export function apiFailureExit(envelope) {
  if (!envelope) return EXIT_CODES.API;
  if (envelope.httpStatus === 401 || envelope.httpStatus === 403) return EXIT_CODES.AUTH;
  if (!envelope.json) return EXIT_CODES.API;
  if (envelope.errorCode === 400 || envelope.errorCode === 401) return EXIT_CODES.AUTH;
  if (envelope.errorCode !== null && envelope.errorCode !== 0) return EXIT_CODES.API;
  if (envelope.httpStatus >= 400) return EXIT_CODES.API;
  return null;
}

export function shouldSkipUpgrade({ dryRun = false, isTarget = false, state } = {}) {
  if (!isTarget) return { skip: true, reason: 'no_target' };
  if (dryRun) return { skip: true, reason: 'dry_run' };
  if (classifyUpgradeState(state) !== UPGRADE_STATE.PENDING) {
    return { skip: true, reason: 'sin_pendientes' };
  }
  return { skip: false, reason: 'upgrade' };
}

export function redactAuthorization(value) {
  if (value === undefined || value === null || value === '') return '';
  return /^bearer\s+/i.test(String(value)) ? 'Bearer ***' : '***';
}

export function redactSecrets(text) {
  return String(text ?? '').replace(/(Bearer\s+)[A-Za-z0-9._~+/=-]+/gi, '$1***');
}

export function pickAuthorization(headers) {
  if (!headers || typeof headers !== 'object') return null;
  for (const [key, value] of Object.entries(headers)) {
    if (key.toLowerCase() !== 'authorization') continue;
    if (typeof value !== 'string') continue;
    const match = value.match(/^Bearer\s+(\S+)$/i);
    if (match) return match[1];
  }
  return null;
}

// -----------------------------------------------------------------------------
// Rutas por defecto (XDG)
// -----------------------------------------------------------------------------

export function configHome(env = process.env) {
  return env.XDG_CONFIG_HOME || path.join(env.HOME || os.homedir(), '.config');
}

export function cacheHome(env = process.env) {
  return env.XDG_CACHE_HOME || path.join(env.HOME || os.homedir(), '.cache');
}

export function stateHome(env = process.env) {
  return env.XDG_STATE_HOME || path.join(env.HOME || os.homedir(), '.local', 'state');
}

export function defaultProfilePath(env = process.env) {
  return path.join(configHome(env), 'p40la', 'ihost-chrome-profile');
}

export function defaultLockDir(env = process.env) {
  return path.join(cacheHome(env), 'p40la', 'ihost-update.lock.d');
}

export function defaultStateFile(env = process.env) {
  return path.join(stateHome(env), 'p40la', 'ihost-update.json');
}

export function resolveBaseUrl(env = process.env) {
  return (env.IHOST_BASE_URL || 'http://ihost.local').replace(/\/+$/, '');
}

export function resolveHealthUrl(baseUrl, env = process.env) {
  return env.IHOST_HEALTH_URL || `${baseUrl.replace(/\/+$/, '')}:8088/health`;
}

export function findRepoRoot(startPath) {
  let dir = path.resolve(startPath);
  for (;;) {
    if (existsSync(path.join(dir, '.git'))) return dir;
    const parent = path.dirname(dir);
    if (parent === dir) return null;
    dir = parent;
  }
}

export function isPathInside(child, parent) {
  if (!child || !parent) return false;
  const rel = path.relative(path.resolve(parent), path.resolve(child));
  if (rel === '') return true;
  return !rel.startsWith('..') && !path.isAbsolute(rel);
}

async function realPathLoose(target) {
  let current = path.resolve(target);
  for (;;) {
    try {
      const real = await fs.realpath(current);
      return current === path.resolve(target) ? real : path.join(real, path.relative(current, path.resolve(target)));
    } catch {
      const parent = path.dirname(current);
      if (parent === current) return path.resolve(target);
      current = parent;
    }
  }
}

// -----------------------------------------------------------------------------
// Logger
// -----------------------------------------------------------------------------

export function createLogger({ verbose = false, logFilePath = null } = {}) {
  if (logFilePath) {
    try {
      const dir = path.dirname(logFilePath);
      mkdirSync(dir, { recursive: true });
      if (existsSync(logFilePath) && statSync(logFilePath).size > MAX_LOG_BYTES) {
        truncateSync(logFilePath, 0);
      }
    } catch {
      // Si no se puede preparar el log, se sigue solo por stderr.
    }
  }

  const write = (target, line) => {
    try {
      if (target === 'file') appendFileSync(logFilePath, line + '\n', { mode: 0o600 });
      else process.stderr.write(line + '\n');
    } catch {
      // El logging nunca debe abortar el flujo.
    }
  };

  const emit = (message) => {
    const line = formatLogLine(new Date(), redactSecrets(message));
    write('stderr', line);
    if (logFilePath) write('file', line);
  };

  return {
    log: (message) => emit(message),
    debug: (message) => {
      if (verbose) emit(message);
    },
    error: (message) => emit(`ERROR: ${message}`),
  };
}

// -----------------------------------------------------------------------------
// Lock por directorio con detección de stale
// -----------------------------------------------------------------------------

export async function acquireLock(lockDir, { staleMs = LOCK_STALE_MS, now = Date.now(), logger = null } = {}) {
  await fs.mkdir(path.dirname(lockDir), { recursive: true, mode: 0o700 });
  try {
    await fs.mkdir(lockDir, { mode: 0o700 });
  } catch (err) {
    if (err.code !== 'EEXIST') throw err;
    let stat;
    try {
      stat = await fs.stat(lockDir);
    } catch {
      return acquireLock(lockDir, { staleMs, now, logger });
    }
    const ageMs = now - stat.mtimeMs;
    if (ageMs < staleMs) {
      return { acquired: false, stale: false, ageMs };
    }
    const minutes = Math.max(1, Math.round(ageMs / 60000));
    if (logger) logger(`lock stale de ${minutes} min; se reemplaza`);
    await fs.rm(lockDir, { recursive: true, force: true });
    await fs.mkdir(lockDir, { mode: 0o700 });
    return { acquired: true, stale: true, ageMs };
  }
  try {
    await fs.writeFile(
      path.join(lockDir, 'info'),
      JSON.stringify({ pid: process.pid, started_at: new Date(now).toISOString() }) + '\n',
      { mode: 0o600 },
    );
  } catch {
    // El lock ya está tomado; el archivo informativo es best-effort.
  }
  return { acquired: true, stale: false, ageMs: 0 };
}

export async function releaseLock(lockDir) {
  if (!lockDir) return;
  await fs.rm(lockDir, { recursive: true, force: true });
}

export function releaseLockSync(lockDir) {
  if (!lockDir) return;
  try {
    rmSync(lockDir, { recursive: true, force: true });
  } catch {
    // Best-effort en el handler de señales.
  }
}

// -----------------------------------------------------------------------------
// State file
// -----------------------------------------------------------------------------

export function buildStateSummary({
  startedAt,
  finishedAt = new Date(),
  result,
  exitCode,
  targets = [],
  health = null,
  message = null,
  origin = null,
} = {}) {
  return {
    started_at: new Date(startedAt).toISOString(),
    finished_at: new Date(finishedAt).toISOString(),
    result,
    exit_code: exitCode,
    origin,
    message,
    targets,
    health,
  };
}

export async function writeStateFile(filePath, summary) {
  await fs.mkdir(path.dirname(filePath), { recursive: true, mode: 0o700 });
  const tmp = `${filePath}.${process.pid}.tmp`;
  await fs.writeFile(tmp, JSON.stringify(summary, null, 2) + '\n', { mode: 0o600 });
  await fs.rename(tmp, filePath);
  await fs.chmod(filePath, 0o600).catch(() => {});
}

export function writeStateFileSync(filePath, summary) {
  const dir = path.dirname(filePath);
  mkdirSync(dir, { recursive: true, mode: 0o700 });
  const tmp = `${filePath}.${process.pid}.tmp`;
  writeFileSync(tmp, JSON.stringify(summary, null, 2) + '\n', { mode: 0o600 });
  renameSync(tmp, filePath);
}

// -----------------------------------------------------------------------------
// CLI
// -----------------------------------------------------------------------------

export const USAGE = `Uso:
  node scripts/ihost-update.mjs [opciones]

Actualiza las imágenes Docker del iHost (paulomcnally/p40la-*) usando la sesión
de un perfil de Chrome dedicado. Flujo determinista, sin IA.

Opciones:
  --dry-run              Lista targets y acciones planeadas; no escribe nada.
  --json                 Imprime un resumen JSON por stdout.
  --timeout <segundos>   Timeout del upgrade por contenedor (default: 600).
  --profile <ruta>       Perfil de Chrome (default: ~/.config/p40la/ihost-chrome-profile).
  --targets <lista>      Imágenes objetivo separadas por coma.
  --verbose              Log detallado.
  --debug-api            Imprime la forma (status y claves) de las respuestas de la API.
  --log-file <ruta>      Escribe además el log a un archivo (truncado a 1 MiB).
  --help                 Muestra esta ayuda.

Variables de entorno:
  IHOST_BASE_URL         URL del iHost (default: http://ihost.local).
  IHOST_HEALTH_URL       URL de health (default: <IHOST_BASE_URL>:8088/health).
  IHOST_UPDATE_TARGETS   Imágenes objetivo separadas por coma.
  CHROME_BIN             Binario de Chrome/Chromium.
  IHOST_TOKEN            Solo tests/diagnóstico: usa este token y no lanza Chrome.

Códigos de salida:
  0  Éxito (actualizado o nada por hacer)
  2  Uso o configuración inválida
  3  Sesión/autenticación del iHost inválida o ausente
  4  Error de la API del iHost
  5  Timeout esperando el upgrade
  6  Verificación posterior fallida
  7  Otra ejecución en curso (lock ocupado)
`;

export function parseArgs(argv) {
  const opts = {
    help: false,
    dryRun: false,
    json: false,
    verbose: false,
    debugApi: false,
    timeout: 600,
    profile: null,
    targets: null,
    logFile: null,
    error: null,
  };

  for (let i = 0; i < argv.length; i += 1) {
    const arg = argv[i];
    const eq = arg.indexOf('=');
    const name = eq >= 0 ? arg.slice(0, eq) : arg;
    const inline = eq >= 0 ? arg.slice(eq + 1) : null;
    const value = () => {
      if (inline !== null) return inline;
      if (i + 1 >= argv.length) throw new Error(`falta el valor de ${name}`);
      i += 1;
      return argv[i];
    };

    try {
      switch (name) {
        case '--help':
        case '-h':
          opts.help = true;
          break;
        case '--dry-run':
          opts.dryRun = true;
          break;
        case '--json':
          opts.json = true;
          break;
        case '--verbose':
          opts.verbose = true;
          break;
        case '--debug-api':
          opts.debugApi = true;
          break;
        case '--timeout': {
          const seconds = Number(value());
          if (!Number.isFinite(seconds) || seconds <= 0) {
            throw new Error('--timeout debe ser un número positivo de segundos');
          }
          opts.timeout = seconds;
          break;
        }
        case '--profile':
          opts.profile = value();
          break;
        case '--targets':
          opts.targets = value();
          break;
        case '--log-file':
          opts.logFile = value();
          break;
        default:
          throw new Error(`opción desconocida: ${arg}`);
      }
    } catch (err) {
      opts.error = err.message;
      return opts;
    }
  }

  return opts;
}

// -----------------------------------------------------------------------------
// Chrome + CDP
// -----------------------------------------------------------------------------

export function chromeArgs(profileDir, url = 'about:blank') {
  return [
    '--headless',
    '--remote-debugging-port=0',
    '--no-sandbox',
    '--no-first-run',
    '--no-default-browser-check',
    '--hide-crash-restore-bubble',
    '--disable-sync',
    '--password-store=basic',
    '--disable-gpu',
    '--disable-dev-shm-usage',
    `--user-data-dir=${profileDir}`,
    url,
  ];
}

export async function resolveChromeBinary(env = process.env) {
  if (env.CHROME_BIN) return env.CHROME_BIN;
  const names = ['google-chrome', 'google-chrome-stable', 'chromium', 'chromium-browser'];
  const dirs = (env.PATH || '').split(path.delimiter).filter(Boolean);
  for (const name of names) {
    for (const dir of dirs) {
      const candidate = path.join(dir, name);
      try {
        const stat = await fs.stat(candidate);
        if (stat.isFile()) {
          await fs.access(candidate, fsConstants.X_OK);
          return candidate;
        }
      } catch {
        // Siguiente candidato.
      }
    }
  }
  return null;
}

const DEVTOOLS_PORT_FILE = 'DevToolsActivePort';

/**
 * Chrome no borra `DevToolsActivePort` al terminar: una corrida anterior sobre el
 * mismo perfil deja el puerto muerto y la siguiente leería ese archivo antes de
 * que el Chrome nuevo lo reescriba (FAIL-1 de QA SPEC-190). Siempre se limpia
 * antes del spawn y el endpoint se valida contra `/json/version`.
 */
async function clearDevToolsActivePort(profileDir) {
  await fs.rm(path.join(profileDir, DEVTOOLS_PORT_FILE), { force: true }).catch(() => {});
}

async function probeDevToolsEndpoint(port) {
  try {
    const res = await fetch(`http://127.0.0.1:${port}/json/version`, {
      signal: AbortSignal.timeout(1500),
    });
    if (!res.ok) return null;
    const info = await res.json();
    return info && typeof info.webSocketDebuggerUrl === 'string' ? info.webSocketDebuggerUrl : null;
  } catch {
    return null;
  }
}

async function waitForDevToolsEndpoint(profileDir, timeoutMs = CHROME_START_TIMEOUT_MS, child = null) {
  const portFile = path.join(profileDir, DEVTOOLS_PORT_FILE);
  const deadline = Date.now() + timeoutMs;
  while (Date.now() < deadline) {
    // Si Chrome murió (perfil bloqueado, binario roto), no tiene sentido esperar.
    if (child && (child.exitCode !== null || child.signalCode !== null)) return null;
    if (existsSync(portFile)) {
      const content = await fs.readFile(portFile, 'utf8').catch(() => '');
      const lines = content.split('\n').map((line) => line.trim());
      const port = lines[0];
      if (/^\d+$/.test(port)) {
        // El archivo puede ser de una corrida anterior: solo vale si el puerto
        // responde. `/json/version` devuelve además la URL autoritativa.
        const liveUrl = await probeDevToolsEndpoint(port);
        if (liveUrl) {
          return { port: Number(port), webSocketDebuggerUrl: liveUrl };
        }
      }
    }
    await sleep(100);
  }
  return null;
}

async function waitForExit(child, timeoutMs) {
  if (!child || child.exitCode !== null || child.signalCode !== null) return true;
  return new Promise((resolve) => {
    let done = false;
    const finish = (value) => {
      if (done) return;
      done = true;
      clearTimeout(timer);
      resolve(value);
    };
    const timer = setTimeout(() => finish(false), timeoutMs);
    child.once('exit', () => finish(true));
  });
}

async function terminateChild(child) {
  if (!child || child.exitCode !== null || child.signalCode !== null) return;
  try {
    child.kill('SIGTERM');
  } catch {
    return;
  }
  if (await waitForExit(child, 3000)) return;
  try {
    child.kill('SIGKILL');
  } catch {
    // Ya murió.
  }
  await waitForExit(child, 3000);
}

async function connectCdp(wsUrl, logger) {
  try {
    return await CdpConnection.connect(wsUrl, 5000);
  } catch (err) {
    // Reintento único: Chrome puede tardar un instante en aceptar el WebSocket.
    logger.debug(`sesión: reintento de conexión CDP (${err.message})`);
    await sleep(500);
    return CdpConnection.connect(wsUrl, 5000);
  }
}

class CdpConnection {
  constructor(ws) {
    this.ws = ws;
    this.nextId = 1;
    this.pending = new Map();
    this.eventHandlers = new Map();
    ws.addEventListener('message', (event) => this.handleMessage(event.data));
    ws.addEventListener('close', () => this.rejectAll(new Error('CDP: conexión cerrada')));
  }

  static async connect(wsUrl, timeoutMs) {
    const ws = new WebSocket(wsUrl);
    await new Promise((resolve, reject) => {
      const timer = setTimeout(() => {
        cleanup();
        try {
          ws.close();
        } catch {
          // Ya cerrado.
        }
        reject(new Error('CDP: timeout abriendo el WebSocket'));
      }, timeoutMs);
      const onOpen = () => {
        cleanup();
        resolve();
      };
      const onError = () => {
        cleanup();
        reject(new Error('CDP: error abriendo el WebSocket'));
      };
      const cleanup = () => {
        clearTimeout(timer);
        ws.removeEventListener('open', onOpen);
        ws.removeEventListener('error', onError);
      };
      ws.addEventListener('open', onOpen);
      ws.addEventListener('error', onError);
    });
    return new CdpConnection(ws);
  }

  handleMessage(raw) {
    let message;
    try {
      message = JSON.parse(raw);
    } catch {
      return;
    }
    if (message.id && this.pending.has(message.id)) {
      const { resolve, reject, timer } = this.pending.get(message.id);
      this.pending.delete(message.id);
      clearTimeout(timer);
      if (message.error) reject(new Error(`CDP: ${JSON.stringify(message.error)}`));
      else resolve(message.result ?? {});
      return;
    }
    if (!message.method) return;
    const handlers = this.eventHandlers.get(message.method) || [];
    for (const handler of handlers) {
      try {
        handler(message.params ?? {}, message.sessionId);
      } catch {
        // Un listener no debe romper la conexión.
      }
    }
  }

  on(method, handler) {
    if (!this.eventHandlers.has(method)) this.eventHandlers.set(method, []);
    this.eventHandlers.get(method).push(handler);
  }

  send(method, params = {}, sessionId, timeoutMs = 10000) {
    return new Promise((resolve, reject) => {
      const id = this.nextId;
      this.nextId += 1;
      const timer = setTimeout(() => {
        this.pending.delete(id);
        reject(new Error(`CDP: timeout en ${method}`));
      }, timeoutMs);
      this.pending.set(id, { resolve, reject, timer });
      const payload = { id, method, params };
      if (sessionId) payload.sessionId = sessionId;
      try {
        this.ws.send(JSON.stringify(payload));
      } catch (err) {
        clearTimeout(timer);
        this.pending.delete(id);
        reject(err);
      }
    });
  }

  rejectAll(error) {
    for (const { reject, timer } of this.pending.values()) {
      clearTimeout(timer);
      reject(error);
    }
    this.pending.clear();
  }

  close() {
    try {
      this.ws.close();
    } catch {
      // Ya cerrado.
    }
  }
}

function withTimeout(promise, timeoutMs, message) {
  return Promise.race([
    promise,
    sleep(timeoutMs).then(() => {
      throw new Error(message);
    }),
  ]);
}

const STORAGE_SCAN_EXPRESSION = `(() => {
  const out = [];
  const jwt = /^[A-Za-z0-9_-]+\\.[A-Za-z0-9_-]+\\.[A-Za-z0-9_-]+$/;
  for (const store of [window.localStorage, window.sessionStorage]) {
    if (!store) continue;
    for (let i = 0; i < store.length; i += 1) {
      const key = store.key(i);
      const value = store.getItem(key);
      if (!key || !value) continue;
      const hint = /token|auth/i.test(key);
      if (jwt.test(value)) out.push(value);
      else if (hint && value.length <= 4096 && /^[A-Za-z0-9._-]+$/.test(value)) out.push(value);
    }
  }
  return out;
})()`;

function tokenCaptureTimeoutMs() {
  const raw = Number(process.env.IHOST_TOKEN_TIMEOUT_MS || 0);
  return Number.isFinite(raw) && raw > 0 ? raw : TOKEN_CAPTURE_TIMEOUT_MS;
}

async function captureSessionToken({ baseUrl, profileDir, logger, onChild }) {
  const chromeBin = await resolveChromeBinary();
  if (!chromeBin) {
    throw new CliError(
      EXIT_CODES.USAGE,
      'Chrome/Chromium no encontrado (definí CHROME_BIN o instalá google-chrome).',
    );
  }

  // FAIL-1 (QA SPEC-190): un `DevToolsActivePort` de una corrida anterior
  // apuntaría a un puerto muerto y solo la primera corrida funcionaría.
  await clearDevToolsActivePort(profileDir);

  const child = spawn(chromeBin, chromeArgs(profileDir), {
    stdio: ['ignore', 'ignore', 'pipe'],
    detached: false,
  });
  if (onChild) onChild(child);

  let stderrTail = '';
  child.stderr?.on('data', (chunk) => {
    stderrTail = (stderrTail + chunk.toString()).slice(-4000);
  });

  let connection = null;
  try {
    const endpoint = await waitForDevToolsEndpoint(profileDir, CHROME_START_TIMEOUT_MS, child);
    if (!endpoint) {
      throw new CliError(
        EXIT_CODES.USAGE,
        `Chrome no expuso un endpoint CDP válido en 10 s: ${stderrTail.slice(-500) || 'sin stderr'}`,
      );
    }

    connection = await connectCdp(endpoint.webSocketDebuggerUrl, logger);
    const { targetId } = await connection.send('Target.createTarget', { url: 'about:blank' });
    const { sessionId } = await connection.send('Target.attachToTarget', { targetId, flatten: true });
    await connection.send('Page.enable', {}, sessionId);
    await connection.send('Runtime.enable', {}, sessionId);
    await connection.send('Network.enable', {}, sessionId);

    let resolveToken;
    const tokenPromise = new Promise((resolve) => {
      resolveToken = resolve;
    });
    const apiRequestIds = new Set();
    let captured = null;

    const deliver = (value) => {
      if (!value) return;
      captured = value;
      resolveToken(value);
    };

    // Ambos eventos entregan el header (verificado en SPEC-190 §4.1).
    connection.on('Network.requestWillBeSent', (params) => {
      const url = params?.request?.url || '';
      if (!url.includes(`${API_PREFIX}/`)) return;
      apiRequestIds.add(params.requestId);
      deliver(pickAuthorization(params.request?.headers));
    });
    connection.on('Network.requestWillBeSentExtraInfo', (params) => {
      if (!apiRequestIds.has(params.requestId)) return;
      deliver(pickAuthorization(params.headers));
    });

    await connection.send('Page.navigate', { url: `${baseUrl}/` }, sessionId);

    try {
      return await withTimeout(
        tokenPromise,
        tokenCaptureTimeoutMs(),
        `sin Authorization en ${Math.round(tokenCaptureTimeoutMs() / 1000)} s`,
      );
    } catch {
      // Un reintento con reload antes del fallback de storage.
    }

    logger.debug('sesión: sin Authorization tras la primera espera; recargando');
    await connection.send('Page.reload', {}, sessionId);
    try {
      return await withTimeout(
        tokenPromise,
        tokenCaptureTimeoutMs(),
        'sin Authorization tras recargar',
      );
    } catch {
      // Sigue el fallback de storage.
    }

    try {
      const result = await connection.send(
        'Runtime.evaluate',
        { expression: STORAGE_SCAN_EXPRESSION, returnByValue: true, awaitPromise: false },
        sessionId,
      );
      const candidates = result?.result?.value;
      if (Array.isArray(candidates) && candidates.length > 0) {
        logger.log(`sesión: fallback de storage con ${candidates.length} candidato(s)`);
        return candidates[0];
      }
    } catch {
      // El fallback es best-effort.
    }

    throw new CliError(
      EXIT_CODES.AUTH,
      'sesión del iHost no disponible: ejecutá scripts/ihost-login.sh y logueate una vez.',
    );
  } finally {
    if (connection) {
      await connection.send('Browser.close', {}, undefined, 5000).catch(() => {});
      connection.close();
    }
    await terminateChild(child);
  }
}

// -----------------------------------------------------------------------------
// API del iHost
// -----------------------------------------------------------------------------

class CliError extends Error {
  constructor(exitCode, message) {
    super(message);
    this.name = 'CliError';
    this.exitCode = exitCode;
  }
}

function describeEnvelopeShape(envelope) {
  if (!envelope.json) return 'json=false';
  const data = envelope.data;
  let shape;
  if (Array.isArray(data)) shape = `data[](${data.length})`;
  else if (data && typeof data === 'object') shape = `data{${Object.keys(data).sort().join(',')}}`;
  else shape = `data=${data === null ? 'null' : typeof data}`;
  return `json=true error=${envelope.errorCode ?? 'null'} ${shape}`;
}

async function requestEnvelope({ baseUrl, pathname, token, method = 'GET', body, logger, debugApi }) {
  const headers = { Authorization: `Bearer ${token}`, Accept: 'application/json' };
  let payload;
  if (body !== undefined) {
    headers['Content-Type'] = 'application/json';
    payload = JSON.stringify(body);
  }

  let res;
  try {
    res = await fetch(`${baseUrl}${pathname}`, { method, headers, body: payload });
  } catch (err) {
    throw new CliError(EXIT_CODES.API, `no se pudo conectar con el iHost (${method} ${pathname}): ${err.message}`);
  }
  const text = await res.text();
  const envelope = parseApiEnvelope(text, res.status);
  if (debugApi) {
    logger.log(`api ${method} ${pathname} -> HTTP ${res.status} ${describeEnvelopeShape(envelope)}`);
  }
  return envelope;
}

function authHint(message) {
  return `${message} (renová la sesión con scripts/ihost-login.sh)`;
}

async function listContainers(ctx) {
  const envelope = await requestEnvelope({ ...ctx, pathname: `${API_PREFIX}/docker/containers` });
  const failure = apiFailureExit(envelope);
  if (failure === EXIT_CODES.AUTH) {
    throw new CliError(EXIT_CODES.AUTH, authHint(`sesión del iHost inválida (error ${envelope.errorCode ?? envelope.httpStatus}: ${envelope.msg})`));
  }
  if (failure) {
    throw new CliError(EXIT_CODES.API, `error de la API al listar contenedores (error ${envelope.errorCode ?? envelope.httpStatus}: ${envelope.msg})`);
  }
  if (!Array.isArray(envelope.data)) {
    throw new CliError(EXIT_CODES.API, 'respuesta inesperada de /docker/containers: falta data[]');
  }
  return envelope.data;
}

async function getContainer(ctx, containerId) {
  const envelope = await requestEnvelope({
    ...ctx,
    pathname: `${API_PREFIX}/docker/containers/${encodeURIComponent(containerId)}`,
  });
  const failure = apiFailureExit(envelope);
  if (failure === EXIT_CODES.AUTH) {
    throw new CliError(EXIT_CODES.AUTH, authHint(`sesión del iHost inválida (error ${envelope.errorCode ?? envelope.httpStatus}: ${envelope.msg})`));
  }
  if (failure) {
    throw new CliError(EXIT_CODES.API, `error de la API al leer el contenedor (error ${envelope.errorCode ?? envelope.httpStatus}: ${envelope.msg})`);
  }
  if (!envelope.data || typeof envelope.data !== 'object' || Array.isArray(envelope.data)) {
    throw new CliError(EXIT_CODES.API, 'respuesta inesperada del detalle del contenedor: falta data{}');
  }
  return envelope.data;
}

async function requestUpgrade(ctx, containerId) {
  return requestEnvelope({
    ...ctx,
    method: 'POST',
    pathname: `${API_PREFIX}/docker/containers/${encodeURIComponent(containerId)}/upgrade`,
    body: {},
  });
}

export function stateOf(container) {
  return container?.upgrade_info?.state ?? null;
}

function snapshot(container) {
  if (!container) return { state: null, status: null };
  return { state: stateOf(container), status: container.status ?? null };
}

function makeRecord(container, { action = 'none', status = 'sin_cambios', before = null, after = null } = {}) {
  return {
    container_name: container?.container_name ?? null,
    container_id: container?.container_id ?? null,
    action,
    status,
    before: before ?? snapshot(container),
    after: after ?? snapshot(container),
  };
}

/** Envelope HTTP de /health: cualquier cosa que no sea {"status":"ok"} es fallo. */
export async function checkHealth(healthUrl) {
  try {
    const res = await fetch(healthUrl, { headers: { Accept: 'application/json' } });
    const text = await res.text();
    let body = null;
    try {
      body = JSON.parse(text);
    } catch {
      body = null;
    }
    return {
      ok: res.ok && body?.status === 'ok',
      url: healthUrl,
      http_status: res.status,
      status: body?.status ?? null,
    };
  } catch (err) {
    return { ok: false, url: healthUrl, http_status: null, status: null, error: err.message };
  }
}

async function waitForHealth(healthUrl, timeoutMs, logger) {
  const started = Date.now();
  let last = null;
  for (;;) {
    last = await checkHealth(healthUrl);
    if (last.ok) return { ...last, elapsed_ms: Date.now() - started };
    if (Date.now() - started >= timeoutMs) {
      logger.log(`health ${healthUrl} sin respuesta ok tras ${Math.round(timeoutMs / 1000)} s (último: ${JSON.stringify(last)})`);
      return { ...last, ok: false, elapsed_ms: Date.now() - started };
    }
    await sleep(POLL_INTERVAL_MS);
  }
}

async function waitForUpgradeAcceptance(ctx, containerId, before, windowMs = UPGRADE_ACCEPTANCE_WINDOW_MS) {
  const started = Date.now();
  for (;;) {
    const detail = await getContainer(ctx, containerId);
    if (stateOf(detail) !== 'UpdatesAvailable' || detail.status !== before.status) {
      return detail;
    }
    if (Date.now() - started >= windowMs) return null;
    await sleep(POLL_INTERVAL_MS);
  }
}

async function pollUntilUpgraded(ctx, containerId, timeoutMs, logger) {
  const started = Date.now();
  let lastLog = 0;
  let lastDetail = null;
  for (;;) {
    const detail = await getContainer(ctx, containerId);
    lastDetail = detail;
    if (classifyUpgradeState(stateOf(detail)) === UPGRADE_STATE.DONE && detail.status === 'running') {
      return { ok: true, detail, elapsedMs: Date.now() - started };
    }
    const elapsed = Date.now() - started;
    if (elapsed - lastLog >= 30000) {
      logger.log(
        `${detail.container_name} state=${stateOf(detail)} status=${detail.status} (${Math.round(elapsed / 1000)}s)`,
      );
      lastLog = elapsed;
    }
    if (elapsed >= timeoutMs) {
      return { ok: false, detail: lastDetail, elapsedMs: elapsed };
    }
    await sleep(POLL_INTERVAL_MS);
  }
}

// -----------------------------------------------------------------------------
// main
// -----------------------------------------------------------------------------

function printDryRunTable(containers, pendingCount) {
  const lines = [];
  for (const container of containers) {
    lines.push(
      `${container.container_name}\t${container.container_id}\t${stateOf(container)}\t${container.status}`,
    );
  }
  lines.push(`targets=${containers.length} pendientes=${pendingCount} dry-run=true`);
  process.stdout.write(lines.join('\n') + '\n');
}

export async function main(argv = process.argv.slice(2)) {
  const startedAt = new Date();
  const opts = parseArgs(argv);

  if (opts.error) {
    process.stderr.write(`ihost-update: ${opts.error}\n\n${USAGE}`);
    return EXIT_CODES.USAGE;
  }
  if (opts.help) {
    process.stdout.write(USAGE);
    return EXIT_CODES.OK;
  }

  const logger = createLogger({ verbose: opts.verbose, logFilePath: opts.logFile });
  const stateFile = defaultStateFile();
  const state = {
    startedAt,
    result: 'error',
    exitCode: EXIT_CODES.API,
    targets: [],
    health: null,
    message: null,
    origin: null,
  };

  let lockDir = null;
  let activeChrome = null;

  const onSignal = () => {
    try {
      if (activeChrome) activeChrome.kill('SIGKILL');
    } catch {
      // Best-effort.
    }
    releaseLockSync(lockDir);
    lockDir = null;
    try {
      writeStateFileSync(
        stateFile,
        buildStateSummary({
          ...state,
          result: 'interrupted',
          exitCode: 130,
          message: 'ejecución interrumpida por señal',
        }),
      );
    } catch {
      // Best-effort.
    }
    process.exit(130);
  };
  process.once('SIGINT', onSignal);
  process.once('SIGTERM', onSignal);

  try {
    const profileDir = path.resolve(opts.profile || defaultProfilePath());
    const repoRoot = findRepoRoot(SCRIPT_DIR);
    const realProfile = await realPathLoose(profileDir);
    if (repoRoot && isPathInside(realProfile, repoRoot)) {
      throw new CliError(
        EXIT_CODES.USAGE,
        `el perfil de Chrome no puede vivir dentro del repositorio: ${realProfile}`,
      );
    }

    await fs.mkdir(profileDir, { recursive: true, mode: 0o700 });
    const profileStat = await fs.stat(profileDir);
    if ((profileStat.mode & 0o777) !== 0o700) {
      await fs.chmod(profileDir, 0o700);
      logger.log(`perfil con permisos flojos corregido a 0700: ${profileDir}`);
    }
    logger.log(`perfil=${profileDir}`);

    const lockInfo = await acquireLock(defaultLockDir(), { logger: (message) => logger.log(message) });
    if (!lockInfo.acquired) {
      const seconds = Math.round((lockInfo.ageMs ?? 0) / 1000);
      throw new CliError(EXIT_CODES.LOCKED, `otra ejecución en curso (lock: ${defaultLockDir()}, ${seconds}s)`);
    }
    lockDir = defaultLockDir();

    const baseUrl = resolveBaseUrl();
    const healthUrl = resolveHealthUrl(baseUrl);
    const targets = normalizeTargets(opts.targets ?? process.env.IHOST_UPDATE_TARGETS ?? DEFAULT_TARGETS);
    const timeoutMs = opts.timeout * 1000;

    let token;
    if (process.env.IHOST_TOKEN) {
      token = process.env.IHOST_TOKEN.trim();
      state.origin = 'IHOST_TOKEN';
      logger.log('sesión: origen=IHOST_TOKEN');
    } else {
      logger.log('sesión: capturando Authorization desde Chrome headless');
      token = await captureSessionToken({
        baseUrl,
        profileDir,
        logger,
        onChild: (child) => {
          activeChrome = child;
        },
      });
      state.origin = 'CDP';
      logger.log('sesión capturada (Authorization: Bearer ***)');
    }

    const ctx = { baseUrl, token, logger, debugApi: opts.debugApi };
    const containers = await listContainers(ctx);
    const selected = selectTargets(containers, targets);
    const duplicates = duplicateTargetNames(selected);
    if (duplicates.length > 0) {
      throw new CliError(
        EXIT_CODES.API,
        `más de un contenedor para el mismo target: ${duplicates.join(', ')}; ajustá --targets`,
      );
    }

    const pending = selected.filter((container) => classifyUpgradeState(stateOf(container)) === UPGRADE_STATE.PENDING);
    logger.log(`targets=${selected.length} pendientes=${pending.length}`);

    const missing = targets.filter((target) => !selected.some((container) => container.container_name === target));
    if (missing.length > 0) {
      logger.log(`targets sin contenedor en el iHost: ${missing.join(', ')}`);
    }

    state.targets = selected.map((container) => makeRecord(container));

    if (opts.dryRun) {
      if (!opts.json) printDryRunTable(selected, pending.length);
      for (const record of state.targets) {
        const container = selected.find((item) => item.container_id === record.container_id);
        const decision = shouldSkipUpgrade({
          dryRun: true,
          isTarget: true,
          state: stateOf(container),
        });
        record.action = decision.skip ? 'none' : 'upgrade';
      }
      state.result = 'dry_run';
      state.exitCode = EXIT_CODES.OK;
      logger.log('resultado=dry_run exit=0');
      return finish();
    }

    if (pending.length === 0) {
      logger.log('sin actualizaciones pendientes');
      // Nada se actualizó: un target detenido legítimamente no es un fallo de
      // verificación (QA SPEC-190, observación 2). Sí se valida el health.
      const verification = await verifyAfter(ctx, selected, state.targets, healthUrl, logger, {
        requireRunning: false,
      });
      state.health = verification.health;
      state.result = 'sin_cambios';
      state.exitCode = EXIT_CODES.OK;
      logger.log('resultado=sin_cambios exit=0');
      return finish();
    }

    for (const container of pending) {
      const record = state.targets.find((item) => item.container_id === container.container_id);
      const before = snapshot(container);
      logger.log(`upgrade ${container.container_name} (${container.container_id})`);
      const envelope = await requestUpgrade(ctx, container.container_id);
      const failure = apiFailureExit(envelope);
      if (failure) {
        if (record) record.status = 'error';
        throw new CliError(
          EXIT_CODES.API,
          `el iHost rechazó el upgrade de ${container.container_name} (error ${envelope.errorCode ?? envelope.httpStatus}: ${envelope.msg}); probá --debug-api`,
        );
      }
      logger.log(`upgrade ${container.container_name} -> aceptado`);

      const accepted = await waitForUpgradeAcceptance(ctx, container.container_id, before);
      if (!accepted) {
        if (record) record.status = 'error';
        throw new CliError(
          EXIT_CODES.API,
          `el iHost no confirmó el upgrade de ${container.container_name} en 30 s; revisá con --debug-api`,
        );
      }

      const polled = await pollUntilUpgraded(ctx, container.container_id, timeoutMs, logger);
      if (!polled.ok) {
        if (record) {
          record.status = 'timeout';
          record.after = snapshot(polled.detail);
        }
        throw new CliError(
          EXIT_CODES.UPGRADE_TIMEOUT,
          `timeout esperando el upgrade de ${container.container_name} (último state=${stateOf(polled.detail)} status=${polled.detail?.status ?? 'desconocido'})`,
        );
      }
      if (record) {
        record.action = 'upgrade';
        record.status = 'updated';
        record.after = snapshot(polled.detail);
      }
      logger.log(
        `${container.container_name} state=${stateOf(polled.detail)} status=${polled.detail.status} (${Math.round(polled.elapsedMs / 1000)}s)`,
      );
    }

    const verification = await verifyAfter(ctx, selected, state.targets, healthUrl, logger);
    state.health = verification.health;
    state.result = 'updated';
    state.exitCode = EXIT_CODES.OK;
    logger.log('resultado=updated exit=0');
    return finish();
  } catch (err) {
    const exitCode = err instanceof CliError ? err.exitCode : EXIT_CODES.API;
    state.result = 'error';
    state.exitCode = exitCode;
    state.message = err.message;
    logger.error(`${err.message} (exit ${exitCode})`);
    if (opts.json) {
      process.stdout.write(
        JSON.stringify({
          result: 'error',
          exit_code: exitCode,
          targets: state.targets,
          health: state.health,
          message: err.message,
        }) + '\n',
      );
    }
    return exitCode;
  } finally {
    process.removeListener('SIGINT', onSignal);
    process.removeListener('SIGTERM', onSignal);
    if (activeChrome) await terminateChild(activeChrome);
    await releaseLock(lockDir);
    try {
      await writeStateFile(
        stateFile,
        buildStateSummary({ ...state, finishedAt: new Date() }),
      );
    } catch (err) {
      process.stderr.write(`ihost-update: no se pudo escribir el state file: ${err.message}\n`);
    }
  }

  function finish() {
    if (opts.json) {
      process.stdout.write(
        JSON.stringify({
          result: state.result,
          exit_code: state.exitCode,
          targets: state.targets,
          health: state.health,
        }) + '\n',
      );
    }
    return state.exitCode;
  }
}

async function verifyAfter(ctx, selected, records, healthUrl, logger, options = {}) {
  const requireRunning = options.requireRunning !== false;
  const list = await listContainers(ctx).catch((err) => {
    throw new CliError(EXIT_CODES.VERIFY, `no se pudo releer los contenedores: ${err.message}`);
  });

  const problems = [];
  for (const container of selected) {
    const current =
      list.find((item) => item.container_id === container.container_id) ??
      list.find((item) => item.container_name === container.container_name);
    const record = records.find((item) => item.container_id === container.container_id);
    if (!current) {
      problems.push(`${container.container_name}: no aparece en el listado tras la actualización`);
      continue;
    }
    if (record) record.after = snapshot(current);
    if (requireRunning && current.status !== 'running') {
      problems.push(`${container.container_name}: status=${current.status ?? 'desconocido'}`);
    }
    if (classifyUpgradeState(stateOf(current)) === UPGRADE_STATE.PENDING) {
      problems.push(`${container.container_name}: sigue en UpdatesAvailable`);
    }
  }

  if (problems.length > 0) {
    throw new CliError(EXIT_CODES.VERIFY, `verificación posterior fallida: ${problems.join('; ')}`);
  }

  const healthTimeout = Number(process.env.IHOST_HEALTH_TIMEOUT || 0);
  const health = await waitForHealth(
    healthUrl,
    Number.isFinite(healthTimeout) && healthTimeout > 0 ? healthTimeout * 1000 : HEALTH_TIMEOUT_MS,
    logger,
  );
  if (!health.ok) {
    throw new CliError(EXIT_CODES.VERIFY, `health ${healthUrl} no respondió {"status":"ok"}`);
  }
  logger.log(`health ${healthUrl} -> ok`);
  return { health, list };
}

// -----------------------------------------------------------------------------
// Entrypoint
// -----------------------------------------------------------------------------

const invokedDirectly =
  process.argv[1] && import.meta.url === pathToFileURL(path.resolve(process.argv[1])).href;

if (invokedDirectly) {
  const code = await main();
  process.exitCode = code;
}
