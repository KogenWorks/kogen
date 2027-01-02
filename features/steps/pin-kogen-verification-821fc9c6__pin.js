const { Given, Then } = require('@cucumber/cucumber');
const assert = require('node:assert');
const path = require('node:path');
const { spawnSync } = require('node:child_process');

function go(dir, args) {
  const result = spawnSync('go', args, { cwd: path.resolve(dir), encoding: 'utf8', maxBuffer: 16 * 1024 * 1024 });
  assert.strictEqual(result.status, 0, `go ${args.join(' ')} in ${dir}: ${result.error || ''}${result.stdout}${result.stderr}`);
  return result.stdout;
}

Given('pin-kogen-verification-821fc9c6: the Go module in {string} requires {string}', { timeout: 110000 }, function (dir, name) {
  this.pinKogenVerification821 = JSON.parse(go(dir, ['list', '-m', '-json', name]));
  assert.ok(this.pinKogenVerification821.Version, `${name} has no required version`);
});

Then('pin-kogen-verification-821fc9c6: that requirement is at revision {string} without a replacement', function (revision) {
  const module = this.pinKogenVerification821;
  assert.strictEqual(module.Replace, undefined, `${module.Path} is replaced: ${JSON.stringify(module.Replace)}`);
  assert.strictEqual(module.Version.split('-').pop(), revision, `${module.Path} is at ${module.Version}`);
});

Then('pin-kogen-verification-821fc9c6: {string} succeeds in {string}', { timeout: 110000 }, function (command, dir) {
  const [program, ...args] = command.split(' ');
  assert.strictEqual(program, 'go');
  go(dir, args);
});
