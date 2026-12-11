#!/usr/bin/env node
/**
 * Tests de scripts/ihost-update.mjs (SPEC-190).
 *
 * No usan Chrome: el token se inyecta con IHOST_TOKEN y la API se simula con
 * un iHost falso (`node:http`). Todos los datos son sintéticos.
 *
 * Uso: node --test scripts/test-ihost-update.mjs
 */

import test from 'node:test';
import assert from 'node:assert/strict';
import { spawn } from 'node:child_process';
import { createServer } from 'node:http';
import { mkdtemp, mkdir, readFile, utimes, rm, chmod, stat, writeFile } from 'node:fs/promises';
import os from 'node:os';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

import {
  DEFAULT_TARGETS,
  EXIT_CODES,
  UPGRADE_STATE,
  USAGE,
  acquireLock,
  apiFailureExit,
  buildStateSummary,
  chromeArgs,
  classifyUpgradeState,
  defaultLockDir,
  defaultStateFile,
  duplicateTargetNames,
  formatLogLine,
  normalizeTargets,
  parseApiEnvelope,
  parseArgs,
  redactAuthorization,
  redactSecrets,
  releaseLock,
  resolveChromeBinary,
  selectTargets,
  shouldSkipUpgrade,
} from './ihost-update.mjs';

const SCRIPT = path.join(path.dirname(fileURLToPath(import.meta.url)), 'ihost-update.mjs');
const SCRIPT_DIR = path.dirname(fileURLToPath(import.meta.url));
const REPO_ROOT = path.dirname(SCRIPT_DIR);

const DEMO_TOKEN = 'demo-token';
const DEMO_UUID = '00000000-0000-4000-8000-000000000000';

function container(overrides = {}) {
  return {
    container_id: DEMO_UUID,
    container_name: 'paulomcnally/p40la-ihost',
    status: 'running',
    exit_code: 0,
    error_msg: '',
    upgrade_info: { state: 'NoUpdatesAvailable' },
    addon_info: { addon_id: 'demo-addon', addon_version: 'latest' },
    ...overrides,
  };
}

// -----------------------------------------------------------------------------
// Helpers puros
// -----------------------------------------------------------------------------

test('normalizeTargets: recorta, ignora vacíos y deduplica', () => {
  assert.deepEqual(normalizeTargets(' a/b , ,a/b, c/d '), ['a/b', 'c/d']);
  assert.deepEqual(normalizeTargets(['a/b', 'a/b', '']), ['a/b']);
  assert.deepEqual(normalizeTargets(undefined), []);
});

test('selectTargets: coincidencia exacta por container_name', () => {
  const containers = [
    container(),
    container({ container_id: 'demo-mcp', container_name: 'paulomcnally/p40la-mcp' }),
    container({ container_id: 'demo-foreign', container_name: 'tercero/addon' }),
    container({ container_id: 'demo-similar', container_name: 'paulomcnally/p40la-ihost-extra' }),
  ];
  const selected = selectTargets(containers, DEFAULT_TARGETS);
  assert.deepEqual(
    selected.map((item) => item.container_name),
    ['paulomcnally/p40la-ihost', 'paulomcnally/p40la-mcp'],
  );
});

test('selectTargets: un add-on ajeno con UpdatesAvailable no entra', () => {
  const containers = [container({ container_id: 'demo-foreign', container_name: 'tercero/addon' })];
  assert.equal(selectTargets(containers, DEFAULT_TARGETS).length, 0);
});

test('duplicateTargetNames: detecta dos contenedores para la misma imagen', () => {
  const containers = [container(), container({ container_id: 'demo-2' })];
  assert.deepEqual(duplicateTargetNames(containers), ['paulomcnally/p40la-ihost']);
  assert.deepEqual(duplicateTargetNames([container()]), []);
});

test('classifyUpgradeState: cubre los cuatro casos de la spec', () => {
  assert.equal(classifyUpgradeState('UpdatesAvailable'), UPGRADE_STATE.PENDING);
  assert.equal(classifyUpgradeState('NoUpdatesAvailable'), UPGRADE_STATE.DONE);
  assert.equal(classifyUpgradeState('UpgradeCompleted'), UPGRADE_STATE.DONE);
  assert.equal(classifyUpgradeState('Upgrading'), UPGRADE_STATE.TRANSIENT);
  assert.equal(classifyUpgradeState(''), UPGRADE_STATE.TRANSIENT);
  assert.equal(classifyUpgradeState(undefined), UPGRADE_STATE.TRANSIENT);
});

test('parseApiEnvelope: éxito, auth, 404 y cuerpo no JSON', () => {
  assert.deepEqual(parseApiEnvelope('{"error":0,"msg":"","data":[]}'), {
    httpStatus: 200,
    json: true,
    ok: true,
    errorCode: 0,
    msg: '',
    data: [],
  });
  const auth400 = parseApiEnvelope('{"error":400,"msg":"headers.Authorization is invalid"}');
  assert.equal(auth400.ok, false);
  assert.equal(auth400.errorCode, 400);
  const auth401 = parseApiEnvelope('{"error":401,"msg":"invalid access_token"}');
  assert.equal(auth401.errorCode, 401);
  const notFound = parseApiEnvelope('{"error":404,"msg":"container not found"}');
  assert.equal(notFound.errorCode, 404);
  const nonJson = parseApiEnvelope('<html>error</html>');
  assert.equal(nonJson.json, false);
  assert.equal(nonJson.ok, false);
});

test('parseApiEnvelope: sin campo error se considera éxito', () => {
  const envelope = parseApiEnvelope('{"data":{"status":"running"}}');
  assert.equal(envelope.ok, true);
  assert.equal(envelope.errorCode, 0);
});

test('apiFailureExit: 400/401 -> 3, 404 -> 4, no JSON -> 4, éxito -> null', () => {
  assert.equal(apiFailureExit(parseApiEnvelope('{"error":0,"data":[]}')), null);
  assert.equal(apiFailureExit(parseApiEnvelope('{"error":400,"msg":"x"}')), EXIT_CODES.AUTH);
  assert.equal(apiFailureExit(parseApiEnvelope('{"error":401,"msg":"x"}')), EXIT_CODES.AUTH);
  assert.equal(apiFailureExit(parseApiEnvelope('{"error":404,"msg":"x"}')), EXIT_CODES.API);
  assert.equal(apiFailureExit(parseApiEnvelope('not-json')), EXIT_CODES.API);
});

test('shouldSkipUpgrade: dry-run, sin pendientes y sin target', () => {
  assert.deepEqual(shouldSkipUpgrade({ dryRun: true, isTarget: true, state: 'UpdatesAvailable' }), {
    skip: true,
    reason: 'dry_run',
  });
  assert.deepEqual(shouldSkipUpgrade({ isTarget: true, state: 'NoUpdatesAvailable' }), {
    skip: true,
    reason: 'sin_pendientes',
  });
  assert.deepEqual(shouldSkipUpgrade({ isTarget: false, state: 'UpdatesAvailable' }), {
    skip: true,
    reason: 'no_target',
  });
  assert.deepEqual(shouldSkipUpgrade({ isTarget: true, state: 'UpdatesAvailable' }), {
    skip: false,
    reason: 'upgrade',
  });
});

test('redactAuthorization y redactSecrets nunca exponen el token', () => {
  assert.equal(redactAuthorization('Bearer demo-token'), 'Bearer ***');
  assert.equal(redactAuthorization('basic xyz'), '***');
  assert.equal(redactAuthorization(''), '');
  const line = redactSecrets('Authorization: Bearer demo-token y Bearer otro.mas.largo');
  assert.equal(line.includes(DEMO_TOKEN), false);
  assert.equal(line.includes('Bearer ***'), true);
});

test('formatLogLine usa el formato [YYYY-MM-DD HH:MM:SS] ihost-update:', () => {
  const line = formatLogLine(new Date(2026, 11, 11, 18, 30, 0), 'hola');
  assert.equal(line, '[2026-12-11 18:30:00] ihost-update: hola');
});

test('parseArgs: defaults, --help, flag inválido y timeout', () => {
  const defaults = parseArgs([]);
  assert.equal(defaults.error, null);
  assert.equal(defaults.timeout, 600);
  assert.equal(defaults.dryRun, false);

  assert.equal(parseArgs(['--help']).help, true);
  assert.match(parseArgs(['--bogus']).error, /opción desconocida/);
  assert.match(parseArgs(['--timeout', 'abc']).error, /timeout/);
  assert.equal(parseArgs(['--timeout', '5']).timeout, 5);
  assert.equal(parseArgs(['--timeout=7']).timeout, 7);
  assert.equal(parseArgs(['--targets', 'a/b']).targets, 'a/b');
});

test('USAGE documenta todos los códigos de salida', () => {
  assert.equal(USAGE, USAGE);
  for (const code of [0, 2, 3, 4, 5, 6, 7]) {
    assert.match(USAGE, new RegExp(`^  ${code} `, 'm'));
  }
});

test('chromeArgs: headless con perfil dedicado y sin automation', () => {
  const args = chromeArgs('/tmp/demo-profile');
  assert.equal(args.includes('--headless'), true);
  assert.equal(args.includes('--headless=new'), false);
  assert.equal(args.includes('--enable-automation'), false);
  assert.equal(args.some((arg) => arg.startsWith('--user-data-dir=')), true);
  assert.equal(args.includes('--remote-debugging-port=0'), true);
  assert.equal(args.includes('--password-store=basic'), true);
});

test('rutas por defecto usan XDG', () => {
  const env = { HOME: '/home/demo', XDG_CONFIG_HOME: '/tmp/demo-config', XDG_CACHE_HOME: '/tmp/demo-cache', XDG_STATE_HOME: '/tmp/demo-state' };
  assert.equal(defaultLockDir(env), '/tmp/demo-cache/p40la/ihost-update.lock.d');
  assert.equal(defaultStateFile(env), '/tmp/demo-state/p40la/ihost-update.json');
});

test('buildStateSummary no incluye token ni cookies', () => {
  const summary = buildStateSummary({
    startedAt: new Date('2026-12-11T18:30:00Z'),
    finishedAt: new Date('2026-12-11T18:31:00Z'),
    result: 'updated',
    exitCode: 0,
    targets: [{ container_name: 'paulomcnally/p40la-ihost', before: { state: 'UpdatesAvailable' }, after: { state: 'NoUpdatesAvailable' } }],
    health: { ok: true },
  });
  assert.equal(summary.started_at, '2026-12-11T18:30:00.000Z');
  assert.equal(summary.result, 'updated');
  assert.equal(summary.exit_code, 0);
  assert.equal(Array.isArray(summary.targets), true);
  const serialized = JSON.stringify(summary);
  assert.equal(/token|cookie|authorization/i.test(serialized), false);
});

// -----------------------------------------------------------------------------
// Lock
// -----------------------------------------------------------------------------

test('lock: crea, detecta ocupado y reemplaza stale', async () => {
  const root = await mkdtemp(path.join(os.tmpdir(), 'ihost-lock-'));
  const lockDir = path.join(root, 'lock.d');
  try {
    const first = await acquireLock(lockDir);
    assert.equal(first.acquired, true);

    const busy = await acquireLock(lockDir);
    assert.equal(busy.acquired, false);
    assert.equal(busy.ageMs >= 0, true);

    await releaseLock(lockDir);
    assert.equal(await readFile(path.join(lockDir, 'info'), 'utf8').catch(() => null), null);

    // Lock stale: mismo directorio con mtime viejo.
    await mkdir(lockDir, { recursive: true, mode: 0o700 });
    const old = new Date(Date.now() - 31 * 60 * 1000);
    await utimes(lockDir, old, old);
    const stale = await acquireLock(lockDir);
    assert.equal(stale.acquired, true);
    assert.equal(stale.stale, true);
  } finally {
    await releaseLock(lockDir);
    await rm(root, { recursive: true, force: true });
  }
});

// -----------------------------------------------------------------------------
// iHost falso + ejecución del script como proceso
// -----------------------------------------------------------------------------

const BASE_CONTAINERS = [
  container(),
  container({ container_id: 'demo-mcp', container_name: 'paulomcnally/p40la-mcp' }),
  container({ container_id: 'demo-tailscale', container_name: 'paulomcnally/p40la-mcp-tailscale' }),
  container({ container_id: 'demo-foreign', container_name: 'tercero/addon', upgrade_info: { state: 'UpdatesAvailable' } }),
];

async function startFakeIhost(options = {}) {
  const state = {
    containers: (options.containers ?? BASE_CONTAINERS).map((item) => structuredClone(item)),
    posts: [],
    detailGets: 0,
    authError: options.authError ?? null,
    upgradeBehavior: options.upgradeBehavior ?? 'complete',
    health: options.health ?? { status: 200, body: { status: 'ok' } },
  };

  const server = createServer((req, res) => {
    const url = new URL(req.url, 'http://127.0.0.1');
    const send = (status, body) => {
      res.writeHead(status, { 'Content-Type': 'application/json' });
      res.end(JSON.stringify(body));
    };

    if (url.pathname === '/health') {
      return send(state.health.status, state.health.body);
    }

    if (state.authError) {
      return send(200, {
        error: state.authError,
        msg: state.authError === 400 ? 'headers.Authorization is invalid' : 'invalid access_token',
      });
    }
    if (req.headers.authorization !== `Bearer ${DEMO_TOKEN}`) {
      return send(200, { error: 401, msg: 'invalid access_token' });
    }

    if (url.pathname === '/api/v1/rest/docker/containers' && req.method === 'GET') {
      return send(200, { error: 0, msg: '', data: state.containers });
    }

    const match = url.pathname.match(/^\/api\/v1\/rest\/docker\/containers\/([^/]+)(\/upgrade)?$/);
    if (!match) return send(200, { error: 404, msg: 'not found' });

    const id = decodeURIComponent(match[1]);
    const current = state.containers.find((item) => item.container_id === id);
    if (!current) return send(200, { error: 404, msg: 'container not found' });

    if (match[2]) {
      if (req.method !== 'POST') return send(405, { error: 405, msg: 'method not allowed' });
      state.posts.push(id);
      if (state.upgradeBehavior === 'reject') return send(200, { error: 400, msg: 'upgrade rejected' });
      if (state.upgradeBehavior === 'complete' && current.upgrade_info?.state === 'UpdatesAvailable') {
        current.upgrade_info = { state: 'Upgrading' };
        current.status = 'restarting';
        setTimeout(() => {
          current.upgrade_info = { state: 'NoUpdatesAvailable' };
          current.status = 'running';
        }, 50).unref?.();
      } else if (state.upgradeBehavior === 'stuck' && current.upgrade_info?.state === 'UpdatesAvailable') {
        current.upgrade_info = { state: 'Upgrading' };
        current.status = 'restarting';
      }
      return send(200, { error: 0, msg: 'ok' });
    }

    if (req.method === 'GET') {
      state.detailGets += 1;
      return send(200, { error: 0, msg: '', data: current });
    }
    return send(405, { error: 405, msg: 'method not allowed' });
  });

  await new Promise((resolve) => server.listen(0, '127.0.0.1', resolve));
  const port = server.address().port;
  return {
    state,
    baseUrl: `http://127.0.0.1:${port}`,
    healthUrl: `http://127.0.0.1:${port}/health`,
    close: () => new Promise((resolve) => server.close(resolve)),
  };
}

async function makeWorkspace() {
  const root = await mkdtemp(path.join(os.tmpdir(), 'ihost-update-test-'));
  const env = { ...process.env };
  for (const key of [
    'IHOST_TOKEN',
    'IHOST_BASE_URL',
    'IHOST_HEALTH_URL',
    'IHOST_UPDATE_TARGETS',
    'IHOST_HEALTH_TIMEOUT',
    'CHROME_BIN',
  ]) {
    delete env[key];
  }
  env.XDG_CONFIG_HOME = path.join(root, 'config');
  env.XDG_CACHE_HOME = path.join(root, 'cache');
  env.XDG_STATE_HOME = path.join(root, 'state');
  return { root, env, profile: path.join(root, 'profile'), stateFile: path.join(root, 'state', 'p40la', 'ihost-update.json') };
}

function runScript(workspace, args, extraEnv = {}) {
  return new Promise((resolve, reject) => {
    const child = spawn(
      process.execPath,
      [SCRIPT, '--profile', workspace.profile, ...args],
      { env: { ...workspace.env, ...extraEnv } },
    );
    let stdout = '';
    let stderr = '';
    child.stdout.on('data', (chunk) => {
      stdout += chunk.toString();
    });
    child.stderr.on('data', (chunk) => {
      stderr += chunk.toString();
    });
    child.on('error', reject);
    child.on('close', (code) => resolve({ code, stdout, stderr }));
  });
}

function fakeEnv(fake) {
  return { IHOST_TOKEN: DEMO_TOKEN, IHOST_BASE_URL: fake.baseUrl, IHOST_HEALTH_URL: fake.healthUrl };
}

async function withFake(options, fn) {
  const fake = await startFakeIhost(options);
  const workspace = await makeWorkspace();
  try {
    await fn({ fake, workspace });
  } finally {
    await fake.close();
    await rm(workspace.root, { recursive: true, force: true });
  }
}

// -----------------------------------------------------------------------------
// CLI
// -----------------------------------------------------------------------------

test('CLI --help termina 0 y muestra la tabla de códigos', async () => {
  const workspace = await makeWorkspace();
  try {
    const result = await runScript(workspace, ['--help']);
    assert.equal(result.code, 0);
    assert.match(result.stdout, /Códigos de salida/);
  } finally {
    await rm(workspace.root, { recursive: true, force: true });
  }
});

test('CLI flag inválido termina 2', async () => {
  const workspace = await makeWorkspace();
  try {
    const result = await runScript(workspace, ['--nope']);
    assert.equal(result.code, EXIT_CODES.USAGE);
  } finally {
    await rm(workspace.root, { recursive: true, force: true });
  }
});

test('CLI rechaza un perfil dentro del repositorio con 2', async () => {
  const workspace = await makeWorkspace();
  try {
    const result = await runScript(workspace, ['--profile', path.join(REPO_ROOT, '.tmp-demo-profile')], {
      IHOST_TOKEN: DEMO_TOKEN,
    });
    assert.equal(result.code, EXIT_CODES.USAGE);
    assert.match(result.stderr, /dentro del repositorio/);
  } finally {
    await rm(workspace.root, { recursive: true, force: true });
  }
});

// -----------------------------------------------------------------------------
// Flujos contra el iHost falso
// -----------------------------------------------------------------------------

test('--dry-run lista targets y no hace POST', async () => {
  const containers = BASE_CONTAINERS.map((item) =>
    item.container_name === 'paulomcnally/p40la-ihost'
      ? { ...item, upgrade_info: { state: 'UpdatesAvailable' } }
      : item,
  );
  await withFake({ containers }, async ({ fake, workspace }) => {
    const result = await runScript(workspace, ['--dry-run'], fakeEnv(fake));
    assert.equal(result.code, 0);
    assert.equal(fake.state.posts.length, 0);
    assert.match(result.stdout, /paulomcnally\/p40la-ihost/);
    assert.match(result.stdout, /pendientes=1 dry-run=true/);
    assert.match(result.stderr, /origen=IHOST_TOKEN/);
  });
});

test('sin actualizaciones: 0, sin POST y resultado sin_cambios', async () => {
  await withFake({}, async ({ fake, workspace }) => {
    const result = await runScript(workspace, [], fakeEnv(fake));
    assert.equal(result.code, 0);
    assert.equal(fake.state.posts.length, 0);
    const state = JSON.parse(await readFile(workspace.stateFile, 'utf8'));
    assert.equal(state.result, 'sin_cambios');
    assert.equal(state.exit_code, 0);
    assert.equal(state.health.ok, true);
    assert.equal(JSON.stringify(state).includes(DEMO_TOKEN), false);
  });
});

test('upgrade: un POST por pendiente, ninguno para add-ons ajenos', async () => {
  const containers = BASE_CONTAINERS.map((item) =>
    item.container_name === 'paulomcnally/p40la-ihost'
      ? { ...item, upgrade_info: { state: 'UpdatesAvailable' } }
      : item,
  );
  await withFake({ containers }, async ({ fake, workspace }) => {
    const result = await runScript(workspace, ['--timeout', '10'], fakeEnv(fake));
    assert.equal(result.code, 0);
    assert.deepEqual(fake.state.posts, [DEMO_UUID]);
    assert.equal(fake.state.posts.includes('demo-foreign'), false);
    const state = JSON.parse(await readFile(workspace.stateFile, 'utf8'));
    assert.equal(state.result, 'updated');
    const record = state.targets.find((item) => item.container_id === DEMO_UUID);
    assert.equal(record.status, 'updated');
    assert.equal(record.action, 'upgrade');
    assert.equal(record.before.state, 'UpdatesAvailable');
    assert.equal(record.after.state, 'NoUpdatesAvailable');
  });
});

test('token inválido (error 401): 3 con instrucción de login', async () => {
  await withFake({ authError: 401 }, async ({ fake, workspace }) => {
    const result = await runScript(workspace, [], fakeEnv(fake));
    assert.equal(result.code, EXIT_CODES.AUTH);
    assert.match(result.stderr, /invalid access_token/);
    assert.match(result.stderr, /ihost-login\.sh/);
  });
});

test('header ausente (error 400): 3 y distingue el mensaje', async () => {
  await withFake({ authError: 400 }, async ({ fake, workspace }) => {
    const result = await runScript(workspace, [], fakeEnv(fake));
    assert.equal(result.code, EXIT_CODES.AUTH);
    assert.match(result.stderr, /headers\.Authorization is invalid/);
  });
});

test('upgrade rechazado por la API: 4', async () => {
  const containers = BASE_CONTAINERS.map((item) =>
    item.container_name === 'paulomcnally/p40la-ihost'
      ? { ...item, upgrade_info: { state: 'UpdatesAvailable' } }
      : item,
  );
  await withFake({ containers, upgradeBehavior: 'reject' }, async ({ fake, workspace }) => {
    const result = await runScript(workspace, ['--timeout', '5'], fakeEnv(fake));
    assert.equal(result.code, EXIT_CODES.API);
    assert.match(result.stderr, /rechazó el upgrade/);
  });
});

test('upgrade que no termina: 5 con el último estado', async () => {
  const containers = BASE_CONTAINERS.map((item) =>
    item.container_name === 'paulomcnally/p40la-ihost'
      ? { ...item, upgrade_info: { state: 'UpdatesAvailable' } }
      : item,
  );
  await withFake({ containers, upgradeBehavior: 'stuck' }, async ({ fake, workspace }) => {
    const result = await runScript(workspace, ['--timeout', '1'], fakeEnv(fake));
    assert.equal(result.code, EXIT_CODES.UPGRADE_TIMEOUT);
    assert.match(result.stderr, /timeout esperando el upgrade/);
    assert.match(result.stderr, /state=Upgrading|state=UpdatesAvailable/);
    const state = JSON.parse(await readFile(workspace.stateFile, 'utf8'));
    assert.equal(state.exit_code, EXIT_CODES.UPGRADE_TIMEOUT);
    assert.equal(state.result, 'error');
  });
});

test('health degradado tras el upgrade: 6', async () => {
  const containers = BASE_CONTAINERS.map((item) =>
    item.container_name === 'paulomcnally/p40la-ihost'
      ? { ...item, upgrade_info: { state: 'UpdatesAvailable' } }
      : item,
  );
  await withFake({ containers, health: { status: 503, body: { status: 'degraded' } } }, async ({ fake, workspace }) => {
    const result = await runScript(workspace, ['--timeout', '5'], { ...fakeEnv(fake), IHOST_HEALTH_TIMEOUT: '1' });
    assert.equal(result.code, EXIT_CODES.VERIFY);
    assert.match(result.stderr, /health/);
  });
});

test('lock ocupado: 7 con mensaje de otra ejecución', async () => {
  await withFake({}, async ({ fake, workspace }) => {
    const lockDir = workspace.env.XDG_CACHE_HOME + '/p40la/ihost-update.lock.d';
    await mkdir(lockDir, { recursive: true, mode: 0o700 });
    const result = await runScript(workspace, [], fakeEnv(fake));
    assert.equal(result.code, EXIT_CODES.LOCKED);
    assert.match(result.stderr, /otra ejecución en curso/);
  });
});

test('lock stale (>30 min) se reporta y se reemplaza', async () => {
  await withFake({}, async ({ fake, workspace }) => {
    const lockDir = workspace.env.XDG_CACHE_HOME + '/p40la/ihost-update.lock.d';
    await mkdir(lockDir, { recursive: true, mode: 0o700 });
    const old = new Date(Date.now() - 31 * 60 * 1000);
    await utimes(lockDir, old, old);
    const result = await runScript(workspace, [], fakeEnv(fake));
    assert.equal(result.code, 0);
    assert.match(result.stderr, /lock stale/);
  });
});

test('--json imprime un único objeto con result, exit_code, targets y health', async () => {
  await withFake({}, async ({ fake, workspace }) => {
    const result = await runScript(workspace, ['--json'], fakeEnv(fake));
    assert.equal(result.code, 0);
    const lines = result.stdout.trim().split('\n');
    assert.equal(lines.length, 1);
    const payload = JSON.parse(lines[0]);
    assert.equal(payload.result, 'sin_cambios');
    assert.equal(payload.exit_code, 0);
    assert.equal(Array.isArray(payload.targets), true);
    assert.equal(payload.health.ok, true);
    assert.equal(JSON.stringify(payload).includes(DEMO_TOKEN), false);
  });
});

test('--verbose y --debug-api redactan el token', async () => {
  await withFake({}, async ({ fake, workspace }) => {
    const result = await runScript(workspace, ['--verbose', '--debug-api'], fakeEnv(fake));
    assert.equal(result.code, 0);
    assert.equal(result.stdout.includes(DEMO_TOKEN), false);
    assert.equal(result.stderr.includes(DEMO_TOKEN), false);
    assert.match(result.stderr, /api GET \/api\/v1\/rest\/docker\/containers -> HTTP 200 json=true/);
  });
});

test('--log-file escribe el log sin token', async () => {
  await withFake({}, async ({ fake, workspace }) => {
    const logFile = path.join(workspace.root, 'ihost-update.log');
    const result = await runScript(workspace, ['--log-file', logFile], fakeEnv(fake));
    assert.equal(result.code, 0);
    const content = await readFile(logFile, 'utf8');
    assert.equal(content.includes(DEMO_TOKEN), false);
    assert.match(content, /resultado=sin_cambios/);
  });
});

test('el state file se escribe también cuando falla la autenticación', async () => {
  await withFake({ authError: 401 }, async ({ fake, workspace }) => {
    const result = await runScript(workspace, [], fakeEnv(fake));
    assert.equal(result.code, EXIT_CODES.AUTH);
    const state = JSON.parse(await readFile(workspace.stateFile, 'utf8'));
    assert.equal(state.exit_code, EXIT_CODES.AUTH);
    assert.equal(state.result, 'error');
    assert.equal(JSON.stringify(state).includes(DEMO_TOKEN), false);
  });
});

test('un perfil con permisos flojos se corrige a 0700 con aviso', async () => {
  await withFake({}, async ({ fake, workspace }) => {
    await mkdir(workspace.profile, { recursive: true, mode: 0o755 });
    await chmod(workspace.profile, 0o755);

    const result = await runScript(workspace, [], fakeEnv(fake));
    assert.equal(result.code, 0);
    const mode = (await stat(workspace.profile)).mode & 0o777;
    assert.equal(mode, 0o700);
    assert.match(result.stderr, /permisos flojos corregido a 0700/);
  });
});

test('el script no contiene referencias a IA ni LLM (flujo determinista)', async () => {
  const source = await readFile(SCRIPT, 'utf8');
  assert.equal(/openai|anthropic|claude|llm|opencode/.test(source), false);
});

// -----------------------------------------------------------------------------
// FAIL-1 de QA (SPEC-190): DevToolsActivePort stale entre corridas
// -----------------------------------------------------------------------------

const FAKE_CHROME_SOURCE = `#!/usr/bin/env node
import { existsSync, writeFileSync } from 'node:fs';
import path from 'node:path';
const arg = process.argv.find((item) => item.startsWith('--user-data-dir='));
const dir = arg ? arg.slice('--user-data-dir='.length) : '.';
const marker = process.env.FAKE_CHROME_MARKER;
const stale = existsSync(path.join(dir, 'DevToolsActivePort'));
if (marker) writeFileSync(marker, stale ? 'stale' : 'clean');
writeFileSync(path.join(dir, 'DevToolsActivePort'), '1\\n/devtools/browser/demo\\n');
process.exit(1);
`;

test('FAIL-1: el DevToolsActivePort previo se borra antes de lanzar Chrome', async () => {
  await withFake({}, async ({ fake, workspace }) => {
    const stub = path.join(workspace.root, 'fake-chrome.mjs');
    await writeFile(stub, FAKE_CHROME_SOURCE, { mode: 0o755 });
    const marker = path.join(workspace.root, 'chrome-marker.txt');
    await mkdir(workspace.profile, { recursive: true });
    await writeFile(path.join(workspace.profile, 'DevToolsActivePort'), '1\n/devtools/browser/stale\n');

    const env = {
      IHOST_BASE_URL: fake.baseUrl,
      IHOST_HEALTH_URL: fake.healthUrl,
      CHROME_BIN: stub,
      FAKE_CHROME_MARKER: marker,
    };

    const first = await runScript(workspace, ['--dry-run'], env);
    assert.equal(first.code, EXIT_CODES.USAGE);
    assert.equal((await readFile(marker, 'utf8')).trim(), 'clean');

    // El stub deja un DevToolsActivePort como Chrome real: la segunda corrida
    // tampoco debe verlo.
    const second = await runScript(workspace, ['--dry-run'], env);
    assert.equal(second.code, EXIT_CODES.USAGE);
    assert.equal((await readFile(marker, 'utf8')).trim(), 'clean');
    assert.doesNotMatch(second.stderr, /error abriendo el WebSocket/);
  });
});

const REAL_CHROME = await resolveChromeBinary();

test(
  'FAIL-1 (regresión): dos corridas reales seguidas sobre el mismo perfil salen 3, no 4',
  { skip: REAL_CHROME ? false : 'Chrome no instalado' },
  async () => {
    await withFake({}, async ({ fake, workspace }) => {
      const env = {
        IHOST_BASE_URL: fake.baseUrl,
        IHOST_HEALTH_URL: fake.healthUrl,
        CHROME_BIN: REAL_CHROME,
        // Acorta la espera de Authorization: el caso solo comprueba CDP.
        IHOST_TOKEN_TIMEOUT_MS: '1500',
      };

      const first = await runScript(workspace, ['--dry-run'], env);
      assert.equal(first.code, EXIT_CODES.AUTH, `primera corrida: ${first.stderr}`);
      assert.match(first.stderr, /ihost-login\.sh/);

      const second = await runScript(workspace, ['--dry-run'], env);
      assert.equal(second.code, EXIT_CODES.AUTH, `segunda corrida: ${second.stderr}`);
      assert.doesNotMatch(second.stderr, /CDP:/);
    });
  },
);

// -----------------------------------------------------------------------------
// Observación 2 de QA (SPEC-190): sin pendientes, un target detenido no es fallo
// -----------------------------------------------------------------------------

test('sin pendientes y un target detenido: 0 y sin_cambios (no 6)', async () => {
  const containers = BASE_CONTAINERS.map((item) =>
    item.container_name === 'paulomcnally/p40la-ihost' ? { ...item, status: 'stopped' } : item,
  );
  await withFake({ containers }, async ({ fake, workspace }) => {
    const result = await runScript(workspace, [], fakeEnv(fake));
    assert.equal(result.code, 0);
    const state = JSON.parse(await readFile(workspace.stateFile, 'utf8'));
    assert.equal(state.result, 'sin_cambios');
    assert.equal(state.exit_code, 0);
  });
});

