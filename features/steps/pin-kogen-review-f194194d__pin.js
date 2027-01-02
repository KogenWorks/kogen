const assert = require('node:assert');
const fs = require('node:fs');
const path = require('node:path');
const { spawnSync } = require('node:child_process');
const { Given, Then } = require('@cucumber/cucumber');

const prefix = 'pin-kogen-review-f194194d: ';
const stepTimeout = { timeout: 115000 };

function run(cwd, command) {
  const [program, ...args] = command.split(' ');
  const result = spawnSync(program, args, { cwd, encoding: 'utf8', timeout: 110000, maxBuffer: 16 * 1024 * 1024 });
  assert.strictEqual(result.status, 0, `${command}: exit ${result.status} ${result.error || ''}\n${result.stdout}${result.stderr}`);
  return result.stdout;
}

function assertSumLine(state, file, key, sum) {
  const lines = fs.readFileSync(path.join(state.cwd, file), 'utf8').split('\n');
  assert.ok(lines.includes(`${state.module} ${key} ${sum}`), `${file} lacks ${state.module} ${key} ${sum}`);
}

Given(prefix + 'the Go module in {string}', function (directory) {
  this.pinKogenReviewF194194d = { cwd: path.resolve(directory) };
  assert.ok(fs.existsSync(path.join(this.pinKogenReviewF194194d.cwd, 'go.mod')));
});

Then(prefix + 'module {string} is selected at {string}', stepTimeout, function (module, version) {
  const state = this.pinKogenReviewF194194d;
  const selected = JSON.parse(run(state.cwd, `go list -m -json ${module}`));
  assert.strictEqual(selected.Version, version);
  assert.strictEqual(selected.Replace, undefined);
  state.module = module;
  state.version = version;
});

Then(prefix + '{string} records {string} for that module', function (file, sum) {
  const state = this.pinKogenReviewF194194d;
  assertSumLine(state, file, state.version, sum);
});

Then(prefix + '{string} records {string} for the go.mod of that module', function (file, sum) {
  const state = this.pinKogenReviewF194194d;
  assertSumLine(state, file, `${state.version}/go.mod`, sum);
});

Then(prefix + 'the command {string} succeeds', stepTimeout, function (command) {
  run(this.pinKogenReviewF194194d.cwd, command);
});

Then(prefix + '{string} has the line {string}', function (file, line) {
  const lines = fs.readFileSync(file, 'utf8').split('\n').map(text => text.trim());
  assert.ok(lines.includes(line), `${file} lacks: ${line}`);
});
