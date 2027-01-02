const assert = require('node:assert');
const { execFileSync, spawnSync } = require('node:child_process');
const fs = require('node:fs');
const { Then } = require('@cucumber/cucumber');

Then('pin-kogen-review-51ab6074: {string} requires {string} at {string}', function (manifest, module, version) {
  const mod = JSON.parse(execFileSync('go', ['mod', 'edit', '-json', manifest], { encoding: 'utf8' }));
  const found = mod.Require.find(entry => entry.Path === module);
  assert.strictEqual(found && found.Version, version);
});

Then('pin-kogen-review-51ab6074: {string} has the line {string}', function (file, line) {
  assert.ok(fs.readFileSync(file, 'utf8').split('\n').includes(line), `${file} lacks: ${line}`);
});

Then('pin-kogen-review-51ab6074: {string} succeeds in {string}', { timeout: 115000 }, function (command, dir) {
  const [program, ...args] = command.split(' ');
  const result = spawnSync(program, args, { cwd: dir, encoding: 'utf8', timeout: 110000 });
  assert.strictEqual(result.status, 0, `${command}: ${result.error || ''}\n${result.stdout}${result.stderr}`);
});
