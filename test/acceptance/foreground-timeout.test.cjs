const { test } = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { execFileSync } = require('node:child_process');
const time = require('@cucumber/cucumber/lib/time').default;
const builder = require('@cucumber/cucumber/lib/support_code_library_builder/index').default;
const runner = require('@cucumber/cucumber/lib/runtime/step_runner').default;

const handlers = require.resolve('./support/handlers');
const steps = require.resolve('./steps/steps');
const worldModule = require.resolve('./support/world');
const repository = path.resolve(__dirname, '../..');
const sleep = ms => new Promise(resolve => setTimeout(resolve, ms));

function liveMembers(group) {
  const output = execFileSync('/bin/ps', ['-axo', 'pid=,pgid=,stat='], { encoding: 'utf8' });
  return output.split('\n').filter(line => {
    const match = line.trim().match(/^(\d+)\s+(\d+)\s+(\S+)/);
    return match && Number(match[2]) === group && !match[3].startsWith('Z');
  });
}

async function flush() {
  for (let i = 0; i < 20; i++) await new Promise(resolve => setImmediate(resolve));
}

test('foreground command awaits beyond 15 minutes and ends at the hang guard limit', async () => {
  const originalSetTimeout = global.setTimeout;
  const originalClearTimeout = global.clearTimeout;
  const originalTimeSet = time.setTimeout;
  const originalTimeClear = time.clearTimeout;
  const originalHandlers = require.cache[handlers];
  const originalSteps = require.cache[steps];
  const originalWorld = require.cache[worldModule];
  let now = 0;
  let next = 0;
  const timers = new Map();
  const set = (callback, delay = 0) => {
    const id = ++next;
    timers.set(id, { callback, due: now + Number(delay) });
    return id;
  };
  const clear = id => timers.delete(id);
  global.setTimeout = time.setTimeout = set;
  global.clearTimeout = time.clearTimeout = clear;
  let resolveCommand;
  let rejectCommand;
  let calls;
  let pending;
  require.cache[handlers] = { id: handlers, filename: handlers, loaded: true, exports: {
    dispatch: (...args) => { calls.push(args); return pending; },
  } };
  delete require.cache[steps];
  delete require.cache[worldModule];
  try {
    builder.reset(repository, () => 'id');
    const { COMMAND_TIMEOUT_MS } = require(worldModule);
    require(steps);
    const library = builder.finalize();
    assert.equal(library.defaultTimeout, 900000);
    assert.equal(COMMAND_TIMEOUT_MS, 4 * 60 * 60 * 1000);
    const stepGuardMs = COMMAND_TIMEOUT_MS + 60 * 1000;
    const command = 'kogen intent build is-even';
    for (const kind of ['control', 'background', 'success', 'rejection', 'hung']) {
      now = 0;
      timers.clear();
      calls = [];
      pending = new Promise((resolve, reject) => { resolveCommand = resolve; rejectCommand = reject; });
      const text = `the caller runs "${command}"${kind === 'background' ? ' in the background' : ''}`;
      const matching = library.stepDefinitions.filter(definition => definition.matchesStepName(text));
      assert.equal(matching.length, 1);
      const definition = matching[0];
      const originalOptions = definition.options;
      if (kind === 'control') definition.options = { ...originalOptions, timeout: undefined };
      const world = {};
      let outcome;
      const running = runner.run({
        defaultTimeout: library.defaultTimeout,
        filterStackTraces: false,
        hookParameter: undefined,
        step: { id: 'step', text, astNodeIds: ['node'] },
        stepDefinition: definition,
        world,
      }).then(result => { outcome = result; });
      await flush();
      const advances = kind === 'hung' ? [900000, COMMAND_TIMEOUT_MS - 900000, 60 * 1000] : [900000, COMMAND_TIMEOUT_MS - 900000];
      for (let i = 0; i < advances.length; i++) {
        now += advances[i];
        for (const [id, timer] of [...timers].sort((a, b) => a[1].due - b[1].due)) {
          if (timer.due <= now) { timers.delete(id); timer.callback(); }
        }
        await flush();
        if (kind === 'control' || kind === 'background') {
          assert.equal(outcome.result.status, 'FAILED');
          assert.match(outcome.result.message, /function timed out, ensure the callback is executed within 900000 milliseconds/);
        } else if (kind === 'hung' && i === advances.length - 1) {
          assert.equal(outcome.result.status, 'FAILED');
          assert.match(outcome.result.message, new RegExp(`function timed out, ensure the callback is executed within ${stepGuardMs} milliseconds`));
        } else {
          assert.equal(outcome, undefined);
        }
      }
      if (kind === 'rejection') rejectCommand(new Error('dispatch exploded'));
      else resolveCommand();
      await running;
      assert.equal(outcome.result.status, kind === 'success' ? 'PASSED' : 'FAILED');
      if (kind === 'rejection') assert.match(outcome.result.message, /dispatch exploded/);
      assert.equal(calls.length, 1);
      assert.equal(calls[0][0], world);
      assert.deepEqual(calls[0][2], [command]);
      assert.equal(calls[0][3], undefined);
      definition.options = originalOptions;
    }
  } finally {
    global.setTimeout = originalSetTimeout;
    global.clearTimeout = originalClearTimeout;
    time.setTimeout = originalTimeSet;
    time.clearTimeout = originalTimeClear;
    if (originalHandlers) require.cache[handlers] = originalHandlers; else delete require.cache[handlers];
    if (originalSteps) require.cache[steps] = originalSteps; else delete require.cache[steps];
    if (originalWorld) require.cache[worldModule] = originalWorld; else delete require.cache[worldModule];
  }
});

test('hanging foreground command fails at limit, names scenario and command, and stops its processes', async () => {
  const scratch = fs.mkdtempSync(path.join(os.tmpdir(), 'hang-guard-'));
  const pidFile = path.join(scratch, 'supervised.pid');
  const fake = path.join(scratch, 'kogen');
  fs.writeFileSync(fake, `#!${process.execPath}
const fs = require('node:fs');
const { spawn } = require('node:child_process');
const child = spawn(process.execPath, ['-e', 'setInterval(() => {}, 1000)', '__kogen_supervise'], { detached: true, stdio: 'ignore' });
child.unref();
fs.writeFileSync(${JSON.stringify(pidFile)}, String(child.pid));
setInterval(() => {}, 1000);
`, { mode: 0o755 });
  const { AcceptanceWorld } = require(worldModule);
  const world = new AcceptanceWorld({ attach() {}, log() {}, parameters: {} });
  let group;
  let rootPid;
  try {
    await world.setup();
    world.commandOverride = fake;
    world.observeProcessArguments = false;
    world.scenarioName = 'Stuck build scenario';
    world.commandTimeoutMs = 500;
    const command = 'kogen intent build stuck-example';
    let caught = null;
    try {
      await world.invoke(command);
    } catch (error) {
      caught = error;
    }
    assert.ok(caught, 'expected hanging command to throw');
    assert.match(caught.message, /500 ms/);
    assert.match(caught.message, /Stuck build scenario/);
    assert.match(caught.message, /kogen intent build stuck-example/);
    assert.ok(fs.existsSync(pidFile), 'expected supervised child pid file');
    group = Number(fs.readFileSync(pidFile, 'utf8').trim());
    assert.ok(group > 1, `got supervised group ${group}, want > 1`);
    const record = [...world.processes][0];
    rootPid = record.child.pid;
    for (let waited = 0; (liveMembers(group).length || liveMembers(rootPid).length) && waited < 5000; waited += 50) await sleep(50);
    assert.equal(liveMembers(group).length, 0);
    assert.equal(liveMembers(rootPid).length, 0);
  } finally {
    if (world.workspace) await world.cleanup();
    if (group) { try { process.kill(-group, 'SIGKILL'); } catch {} }
    if (rootPid) { try { process.kill(-rootPid, 'SIGKILL'); } catch {} }
    fs.rmSync(scratch, { recursive: true, force: true });
  }
});
