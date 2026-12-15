const { Given, When, Then, After } = require('@cucumber/cucumber');
const assert = require('node:assert/strict');
const { execFileSync } = require('node:child_process');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');

function setup(world) {
  world.runtimeStatusDir = fs.mkdtempSync(path.join(os.tmpdir(), 'kogen-runtime-status-'));
  world.runtimeStatusHome = path.join(world.runtimeStatusDir, 'home');
  world.runtimeStatusPath = path.join(world.runtimeStatusHome, '.kogen', 'claude-code', '2.1.318', 'claude');
  fs.mkdirSync(path.dirname(world.runtimeStatusPath), { recursive: true });
}

Given('kogen-runtime-status-require-executable: the isolated pinned runtime is a regular file with mode {string}', function (mode) {
  setup(this);
  fs.writeFileSync(this.runtimeStatusPath, 'runtime fixture\n');
  fs.chmodSync(this.runtimeStatusPath, Number.parseInt(mode, 8));
});

Given('kogen-runtime-status-require-executable: the isolated pinned runtime path is missing', function () {
  setup(this);
});

Given('kogen-runtime-status-require-executable: the isolated pinned runtime path is a directory', function () {
  setup(this);
  fs.mkdirSync(this.runtimeStatusPath);
  fs.chmodSync(this.runtimeStatusPath, 0o755);
});

When('kogen-runtime-status-require-executable: I run kogen provider list', function () {
  const binary = path.join(this.runtimeStatusDir, 'kogen');
  execFileSync('go', ['build', '-o', binary, '.'], { cwd: path.resolve(__dirname, '../../cli') });
  this.runtimeStatusOutput = execFileSync(binary, ['provider', 'list'], {
    cwd: this.runtimeStatusDir,
    env: { ...process.env, HOME: this.runtimeStatusHome },
    encoding: 'utf8',
  });
});

Then('kogen-runtime-status-require-executable: the runtime status line is {string}', function (expected) {
  const lines = this.runtimeStatusOutput.split('\n').filter((line) => line.startsWith('claude-code runtime:'));
  assert.deepEqual(lines, [expected.replace('<path>', () => this.runtimeStatusPath)]);
});

After(function () {
  if (this.runtimeStatusDir) fs.rmSync(this.runtimeStatusDir, { recursive: true, force: true });
});
