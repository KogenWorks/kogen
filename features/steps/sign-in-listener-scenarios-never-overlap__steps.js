'use strict';
const assert = require('node:assert/strict');
const crypto = require('node:crypto');
const fs = require('node:fs');
const net = require('node:net');
const os = require('node:os');
const path = require('node:path');
const { spawn } = require('node:child_process');
const { When, Then } = require('@cucumber/cucumber');

const REPO = path.resolve(__dirname, '../..');
const ACCEPTANCE_DIR = path.join(REPO, 'test/acceptance');
const CUCUMBER_BIN = path.join(ACCEPTANCE_DIR, 'node_modules/.bin/cucumber-js');
const CHATGPT_FEATURE_SHA256 = '99e9bc03b4f7c6afc80ca7d474c85ea3837a55e851692a98cf0d84554682410b';
const EXISTING_ACCEPTANCE_SCRIPTS = new Set([
  'fixed-wait-regression.cjs',
  'foreground-timeout.test.cjs',
  'large-review-fixture.test.cjs',
  'supervised-cleanup.test.cjs',
]);

function escapeRegExp(text) {
  return text.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
}

function killGroup(child) {
  if (!child || !child.pid || child.exitCode !== null || child.signalCode !== null) return;
  try { process.kill(-child.pid, 'SIGKILL'); } catch {}
  try { child.kill('SIGKILL'); } catch {}
}

function spawnRecorded(executable, args, options = {}) {
  const child = spawn(executable, args, { detached: true, stdio: ['ignore', 'pipe', 'pipe'], ...options });
  let stdout = '';
  let stderr = '';
  child.stdout.setEncoding('utf8');
  child.stderr.setEncoding('utf8');
  child.stdout.on('data', chunk => { stdout += chunk; });
  child.stderr.on('data', chunk => { stderr += chunk; });
  const done = new Promise(resolve => {
    child.once('error', error => resolve({ code: 127, stdout, stderr: `${stderr}${error.message}\n` }));
    child.once('close', (code, signal) => resolve({ code: code === null ? 1 : code, signal, stdout, stderr }));
  });
  return { child, done };
}

function runProcess(executable, args, options = {}) {
  return spawnRecorded(executable, args, options).done;
}

function readEvents(logFile) {
  if (!fs.existsSync(logFile)) return [];
  return fs.readFileSync(logFile, 'utf8').trim().split(/\r?\n/).filter(Boolean);
}

function hasOverlap(events) {
  let active = null;
  for (const event of events) {
    const [kind, id] = event.split(' ');
    if (kind === 'enter') {
      if (active !== null) return true;
      active = id;
    } else if (kind === 'exit') {
      if (active !== id) return true;
      active = null;
    }
  }
  return false;
}

async function runConcurrentScenarios(firstScenario, secondScenario, featureRelPath) {
  const scratch = fs.mkdtempSync(path.join(os.tmpdir(), 'kogen-sign-in-overlap-'));
  const logFile = path.join(scratch, 'events.log');
  const observerFile = path.join(scratch, 'observer.js');
  const cucumberModule = require.resolve('@cucumber/cucumber', { paths: [ACCEPTANCE_DIR] });
  fs.writeFileSync(observerFile, `'use strict';
const fs = require('node:fs');
const path = require('node:path');
const { BeforeAll, Before, After } = require(${JSON.stringify(cucumberModule)});
const scratch = process.env.KOGEN_SIGN_IN_OBSERVER_DIR;
const logFile = process.env.KOGEN_SIGN_IN_OBSERVER_LOG;
const runId = process.env.KOGEN_SIGN_IN_OBSERVER_ID;
BeforeAll(async function () {
  fs.writeFileSync(path.join(scratch, 'ready-' + runId), '1');
  const deadline = Date.now() + 15000;
  while (Date.now() < deadline) {
    if (fs.existsSync(path.join(scratch, 'ready-1')) && fs.existsSync(path.join(scratch, 'ready-2'))) break;
    await new Promise(resolve => setTimeout(resolve, 10));
  }
});
Before(async function () {
  fs.appendFileSync(logFile, 'enter ' + runId + '\\n');
  await new Promise(resolve => setTimeout(resolve, 500));
});
After(async function () {
  fs.appendFileSync(logFile, 'exit ' + runId + '\\n');
});
`);

  const featurePath = path.resolve(REPO, featureRelPath);
  const startOne = (id, scenarioName) => spawnRecorded(CUCUMBER_BIN, [
    '--strict',
    '--require', 'steps/*.js',
    '--require', 'support/*.js',
    '--require', observerFile,
    '--format', 'summary',
    '--name', `^${escapeRegExp(scenarioName)}$`,
    featurePath,
  ], {
    cwd: ACCEPTANCE_DIR,
    env: {
      ...process.env,
      KOGEN_SIGN_IN_OBSERVER_DIR: scratch,
      KOGEN_SIGN_IN_OBSERVER_LOG: logFile,
      KOGEN_SIGN_IN_OBSERVER_ID: String(id),
    },
  });

  const first = startOne(1, firstScenario);
  const second = startOne(2, secondScenario);
  let stoppedOnOverlap = false;
  const watcher = setInterval(() => {
    if (!stoppedOnOverlap && hasOverlap(readEvents(logFile))) {
      stoppedOnOverlap = true;
      killGroup(first.child);
      killGroup(second.child);
    }
  }, 25);
  const guard = setTimeout(() => {
    killGroup(first.child);
    killGroup(second.child);
  }, 30000);

  try {
    const runs = await Promise.all([first.done, second.done]);
    const events = readEvents(logFile);
    return { runs, events, stoppedOnOverlap };
  } finally {
    clearInterval(watcher);
    clearTimeout(guard);
    killGroup(first.child);
    killGroup(second.child);
    fs.rmSync(scratch, { recursive: true, force: true });
  }
}

function stateOf(world) {
  if (!world.signInListenerScenariosNeverOverlap) world.signInListenerScenariosNeverOverlap = {};
  return world.signInListenerScenariosNeverOverlap;
}

When('sign-in-listener-scenarios-never-overlap: two processes start {string} in {string} at the same time', { timeout: 60000 }, async function (scenarioName, featureRelPath) {
  stateOf(this).concurrent = await runConcurrentScenarios(scenarioName, scenarioName, featureRelPath);
});

When('sign-in-listener-scenarios-never-overlap: one process starts {string} and another starts {string} in {string} at the same time', { timeout: 60000 }, async function (firstScenario, secondScenario, featureRelPath) {
  stateOf(this).concurrent = await runConcurrentScenarios(firstScenario, secondScenario, featureRelPath);
});

Then('sign-in-listener-scenarios-never-overlap: both concurrent runs pass with zero scenario overlap', function () {
  const result = stateOf(this).concurrent;
  assert.ok(result, 'no concurrent scenario run was recorded');
  let active = null;
  for (const event of result.events) {
    const [kind, id] = event.split(' ');
    if (kind === 'enter') {
      assert.equal(active, null, `scenarios overlapped: run ${id} entered while run ${active} was active (${JSON.stringify(result.events)})`);
      active = id;
    } else if (kind === 'exit') {
      assert.equal(active, id, `unexpected exit order in ${JSON.stringify(result.events)}`);
      active = null;
    }
  }
  assert.equal(result.events.length, 4, `expected 4 enter/exit events from two runs, got ${JSON.stringify(result.events)}`);
  assert.equal(active, null, `unclosed scenario in ${JSON.stringify(result.events)}`);
  for (let i = 0; i < result.runs.length; i++) {
    const run = result.runs[i];
    assert.equal(run.code, 0, `concurrent run ${i + 1} exited ${run.code}\n${run.stdout}${run.stderr}`);
  }
});

Then('sign-in-listener-scenarios-never-overlap: {string} is unchanged', function (featureRelPath) {
  const fullPath = path.resolve(REPO, featureRelPath);
  const digest = crypto.createHash('sha256').update(fs.readFileSync(fullPath)).digest('hex');
  assert.equal(digest, CHATGPT_FEATURE_SHA256, `${featureRelPath} was modified (sha256=${digest})`);
});

When('sign-in-listener-scenarios-never-overlap: {string} in {string} runs while an unrelated listener holds 127.0.0.1:1455', { timeout: 60000 }, async function (scenarioName, featureRelPath) {
  const featurePath = path.resolve(REPO, featureRelPath);
  const server = net.createServer(socket => socket.destroy());
  await new Promise((resolve, reject) => {
    server.once('error', reject);
    server.listen(1455, '127.0.0.1', resolve);
  });
  try {
    stateOf(this).heldPortRun = await runProcess(CUCUMBER_BIN, [
      '--strict',
      '--require', 'steps/*.js',
      '--require', 'support/*.js',
      '--format', 'summary',
      '--name', `^${escapeRegExp(scenarioName)}$`,
      featurePath,
    ], { cwd: ACCEPTANCE_DIR });
  } finally {
    await new Promise(resolve => server.close(() => resolve()));
  }
});

Then('sign-in-listener-scenarios-never-overlap: the run fails at {string} with output containing {string}', function (stepText, expectedOutput) {
  const run = stateOf(this).heldPortRun;
  assert.ok(run, 'no held-port scenario run was recorded');
  const combined = `${run.stdout}${run.stderr}`;
  assert.notEqual(run.code, 0, `expected scenario to fail while 127.0.0.1:1455 was held, but it exited 0\n${combined}`);
  assert.ok(combined.includes(stepText), `failure output did not name step "${stepText}":\n${combined}`);
  assert.ok(combined.includes(expectedOutput), `failure output did not include "${expectedOutput}":\n${combined}`);
});

When('sign-in-listener-scenarios-never-overlap: the new regression script beside {string} runs', { timeout: 60000 }, async function (existingScriptRelPath) {
  const dir = path.dirname(path.resolve(REPO, existingScriptRelPath));
  const candidates = fs.readdirSync(dir)
    .filter(name => /\.(?:cjs|js|mjs)$/.test(name) && !EXISTING_ACCEPTANCE_SCRIPTS.has(name))
    .sort();
  if (candidates.length === 0) {
    stateOf(this).regressionRun = { found: false, candidates };
    return;
  }
  const scriptPath = path.join(dir, candidates[0]);
  const run = await runProcess(process.execPath, [scriptPath], { cwd: REPO });
  stateOf(this).regressionRun = { found: true, scriptPath, ...run };
});

Then('sign-in-listener-scenarios-never-overlap: the regression script exits {int}', function (expectedCode) {
  const run = stateOf(this).regressionRun;
  assert.ok(run, 'no regression script run was recorded');
  assert.equal(run.found, true, 'no new regression script found beside test/acceptance/fixed-wait-regression.cjs');
  assert.equal(run.code, expectedCode, `${run.scriptPath} exited ${run.code}, want ${expectedCode}\n${run.stdout}${run.stderr}`);
});
