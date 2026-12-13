const { test } = require('node:test');
const assert = require('node:assert/strict');
const path = require('node:path');
const time = require('@cucumber/cucumber/lib/time').default;
const builder = require('@cucumber/cucumber/lib/support_code_library_builder/index').default;
const runner = require('@cucumber/cucumber/lib/runtime/step_runner').default;

const handlers = require.resolve('./support/handlers');
const steps = require.resolve('./steps/steps');
const worldModule = require.resolve('./support/world');
const repository = path.resolve(__dirname, '../..');

async function flush() {
  for (let i = 0; i < 20; i++) await new Promise(resolve => setImmediate(resolve));
}

test('foreground command awaits its outcome beyond the inherited deadline', async () => {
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
    require(worldModule);
    require(steps);
    const library = builder.finalize();
    assert.equal(library.defaultTimeout, 900000);
    const command = 'kogen intent build is-even';
    for (const kind of ['control', 'background', 'success', 'rejection']) {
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
      for (const advance of [900000, 2147483647]) {
        now += advance;
        for (const [id, timer] of [...timers].sort((a, b) => a[1].due - b[1].due)) {
          if (timer.due <= now) { timers.delete(id); timer.callback(); }
        }
        await flush();
        if (kind === 'control' || kind === 'background') {
          assert.equal(outcome.result.status, 'FAILED');
          assert.match(outcome.result.message, /function timed out, ensure the callback is executed within 900000 milliseconds/);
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
