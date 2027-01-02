const assert = require('node:assert');
const fs = require('node:fs');
const path = require('node:path');
const { spawnSync } = require('node:child_process');
const { Given, Then } = require('@cucumber/cucumber');

const prefix = 'pin-kogen-verification-4159bfa4: ';
const stepTimeout = { timeout: 115000 };

function run(cwd, command) {
  const [program, ...args] = command.split(' ');
  const result = spawnSync(program, args, { cwd, encoding: 'utf8', maxBuffer: 16 * 1024 * 1024 });
  assert.strictEqual(result.status, 0, `${command}: exit ${result.status} ${result.error || ''}\n${result.stdout}${result.stderr}`);
  return result.stdout;
}

Given(prefix + 'the Go module in {string}', function (directory) {
  this.pinKogenVerification4159bfa4 = { cwd: path.resolve(directory) };
  assert.ok(fs.existsSync(path.join(this.pinKogenVerification4159bfa4.cwd, 'go.mod')));
});

Then(prefix + 'module {string} is selected at {string}', stepTimeout, function (module, version) {
  const state = this.pinKogenVerification4159bfa4;
  const selected = JSON.parse(run(state.cwd, `go list -m -json ${module}`));
  assert.strictEqual(selected.Version, version);
  assert.strictEqual(selected.Replace, undefined);
  state.module = module;
  state.version = version;
});

Then(prefix + '{string} records {string} for that module', function (file, sum) {
  const state = this.pinKogenVerification4159bfa4;
  const lines = fs.readFileSync(path.join(state.cwd, file), 'utf8').split('\n');
  assert.ok(lines.includes(`${state.module} ${state.version} ${sum}`), `${file} lacks ${sum}`);
});

Then(prefix + 'the command {string} succeeds', stepTimeout, function (command) {
  run(this.pinKogenVerification4159bfa4.cwd, command);
});
