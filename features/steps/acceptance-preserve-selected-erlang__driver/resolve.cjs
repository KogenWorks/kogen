const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { createRequire } = require('node:module');
const { spawnSync } = require('node:child_process');

const layout = process.argv[2];
const control = process.argv[3];
const root = fs.mkdtempSync(path.join(os.tmpdir(), 'kogen-erlang-'));
const systemDir = path.join(root, 'system');
const selectedDir = path.join(root, 'selected');
const overrideDir = path.join(root, 'override');
const wrapperDir = path.join(root, 'wrappers');
const nodeDir = path.join(root, 'node');

function install(dir, name, body) {
  fs.mkdirSync(dir, { recursive: true });
  fs.writeFileSync(path.join(dir, name), '#!/bin/sh\n' + body + '\n', { mode: 0o755 });
}
function installRuntime(dir, otp, prefix) {
  install(dir, 'erl', `echo ${otp}`);
  install(dir, 'mix', `echo "${prefix} $(erl)"`);
}
function observe(searchPath) {
  const lines = ['erl', 'mix', 'python3', 'kogen-util'].map(name => `if command -v ${name} >/dev/null; then ${name}; else echo missing; fi`);
  const result = spawnSync('/bin/sh', ['-c', lines.join('\n')], { cwd: root, env: { PATH: searchPath }, encoding: 'utf8' });
  if (result.error) throw result.error;
  if (result.status !== 0) throw new Error(result.stderr);
  const names = ['erl', 'mix', 'python3', 'kogen-util'];
  return result.stdout.trimEnd().split('\n').map((line, index) => `${names[index]}=${line}`);
}

try {
  install(systemDir, 'python3', 'echo system-python');
  install(systemDir, 'kogen-util', 'echo system-util');
  installRuntime(systemDir, 'otp-27', 'system-mix');
  install(wrapperDir, 'python3', 'echo wrapper-python');
  install(nodeDir, 'node', 'exit 0');
  const separate = layout !== 'shared';
  if (separate) installRuntime(selectedDir, 'otp-29', 'selected-mix');
  if (layout === 'override') install(overrideDir, 'erl', 'echo override-erl');
  if (control) {
    const order = control === 'good' ? [wrapperDir, selectedDir, systemDir] : [wrapperDir, systemDir, selectedDir];
    process.stdout.write(observe(order.join(path.delimiter)).map(line => `world ${line}`).join('\n') + '\n');
    return;
  }
  process.execPath = path.join(nodeDir, 'node');
  process.env.PATH = (separate ? [selectedDir, systemDir] : [systemDir]).join(path.delimiter);
  process.env.KOGEN_TEST_PYTHON_BIN = path.join(systemDir, 'python3');
  const load = createRequire(path.resolve('test/acceptance/support/world.js'));
  const id = load.resolve('@cucumber/cucumber');
  require.cache[id] = { id, loaded: true, exports: { World: class {}, setWorldConstructor() {}, setDefaultTimeout() {} } };
  const { AcceptanceWorld } = load('./world.js');
  const world = new AcceptanceWorld({});
  Object.assign(world, { workspace: root, tempDir: root, home: root, prefix: root, wrapperDir, projectFixture: layout === 'plain' ? 'plain-app' : 'ex-app' });
  if (layout === 'override') world.toolPath = overrideDir;
  if (layout === 'hidden') world.hiddenPrograms.add('mix');
  const output = observe(world.env().PATH).map(line => `world ${line}`);
  if (layout === 'selected') output.push(...observe([wrapperDir, systemDir, selectedDir].join(path.delimiter)).map(line => `control ${line}`));
  process.stdout.write(output.join('\n') + '\n');
} finally {
  fs.rmSync(root, { force: true, recursive: true });
}
