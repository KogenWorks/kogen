'use strict';
const path = require('node:path');
const { createRequire } = require('node:module');

const repository = process.argv[2];
const spec = JSON.parse(process.argv[3]);
const stepsFile = path.join(repository, 'test/acceptance/steps/steps.js');
const handlersFile = path.join(repository, 'test/acceptance/support/handlers.js');
const harness = createRequire(stepsFile);

const time = harness('@cucumber/cucumber/lib/time').default;
let now = 0;
let nextTimer = 1;
const timers = new Map();
const fakeSetTimeout = (callback, delay = 0) => {
  const id = nextTimer++;
  timers.set(id, { id, callback, due: now + Number(delay) });
  return id;
};
const fakeClearTimeout = id => { timers.delete(id); };
time.setTimeout = fakeSetTimeout;
time.clearTimeout = fakeClearTimeout;
global.setTimeout = fakeSetTimeout;
global.clearTimeout = fakeClearTimeout;

async function flush() {
  for (let round = 0; round < 20; round++) await new Promise(resolve => setImmediate(resolve));
}

const dispatchCalls = [];
let command;
const commandPending = new Promise((resolve, reject) => { command = { resolve, reject }; });
require.cache[handlersFile] = {
  id: handlersFile,
  filename: handlersFile,
  loaded: true,
  exports: { dispatch: (...call) => { dispatchCalls.push(call); return commandPending; } },
};

const builder = harness('@cucumber/cucumber/lib/support_code_library_builder/index').default;
builder.reset(repository, () => 'id');
harness('../support/world.js');
harness(stepsFile);
const library = builder.finalize();

async function main() {
  const text = spec.kind === 'background'
    ? `the caller runs "${spec.command}" in the background`
    : `the caller runs "${spec.command}"`;
  const matching = library.stepDefinitions.filter(definition => definition.matchesStepName(text));
  const report = { matches: matching.length, defaultTimeout: library.defaultTimeout, states: [] };
  const definition = matching[0];
  if (spec.kind === 'control') definition.options = { ...definition.options, timeout: undefined };
  const world = {};
  let settled = null;
  harness('@cucumber/cucumber/lib/runtime/step_runner').default.run({
    defaultTimeout: library.defaultTimeout,
    filterStackTraces: false,
    hookParameter: undefined,
    step: { id: 'step', text, astNodeIds: ['node'] },
    stepDefinition: definition,
    world,
  }).then(outcome => { settled = outcome; });
  await flush();
  for (const advance of spec.advances) {
    now += advance;
    const due = [...timers.values()].filter(timer => timer.due <= now).sort((a, b) => a.due - b.due);
    for (const timer of due) {
      timers.delete(timer.id);
      timer.callback();
    }
    await flush();
    report.states.push({ clock: now, settled: settled !== null });
  }
  if (spec.settle === 'succeed') command.resolve();
  else command.reject(new Error(spec.message));
  await flush();
  report.settled = settled !== null;
  report.status = settled ? settled.result.status : null;
  report.message = settled ? String(settled.result.message || '').split('\n')[0] : '';
  report.dispatchCalls = dispatchCalls.map(call => ({
    worldIsStepWorld: call[0] === world,
    args: call[2],
    attachment: call[3] === undefined ? null : call[3],
  }));
  process.stdout.write(`${JSON.stringify(report)}\n`);
}

main().catch(error => {
  process.stderr.write(`${error.stack}\n`);
  process.exitCode = 1;
});
