const { Given, Then } = require('@cucumber/cucumber');
const assert = require('node:assert');
const fs = require('node:fs');
const path = require('node:path');
const { execFile } = require('node:child_process');

let moduleDir;

function go(args) {
  return new Promise(resolve => {
    execFile('go', args, { cwd: moduleDir, maxBuffer: 64 * 1024 * 1024, timeout: 110000 }, (error, stdout, stderr) => {
      resolve({ status: error ? error.code ?? error.signal : 0, stdout, output: `${stdout}${stderr}` });
    });
  });
}

async function succeed(args) {
  const result = await go(args);
  assert.strictEqual(result.status, 0, `go ${args.join(' ')}: got exit ${result.status}, want 0\n${result.output.slice(-4000)}`);
  return result;
}

Given('pin-kogen-build-b0140136: the Go module in {string}', function (dir) {
  moduleDir = path.resolve(dir);
  assert.ok(fs.existsSync(path.join(moduleDir, 'go.mod')), `got no go.mod in ${dir}, want one`);
});

Then('pin-kogen-build-b0140136: its go.mod requires {string} at {string} without a replacement', { timeout: 115000 }, async function (name, version) {
  const { stdout } = await succeed(['mod', 'edit', '-json']);
  const mod = JSON.parse(stdout);
  const versions = mod.Require.filter(r => r.Path === name).map(r => r.Version);
  assert.deepStrictEqual(versions, [version], `go.mod ${name}: got ${versions}, want ${version}`);
  const replaced = (mod.Replace || []).filter(r => r.Old.Path === name);
  assert.deepStrictEqual(replaced, [], `go.mod ${name}: got a replacement, want none`);
});

Then('pin-kogen-build-b0140136: its go.sum records {string} at {string} and go mod tidy leaves no diff', { timeout: 115000 }, async function (name, version) {
  const lines = fs.readFileSync(path.join(moduleDir, 'go.sum'), 'utf8').split('\n');
  for (const prefix of [`${name} ${version} h1:`, `${name} ${version}/go.mod h1:`]) {
    assert.ok(lines.some(line => line.startsWith(prefix)), `go.sum: got no line starting ${prefix}, want one`);
  }
  await succeed(['mod', 'tidy', '-diff']);
});

Then('pin-kogen-build-b0140136: go {string} passes for {string}', { timeout: 115000 }, async function (command, pattern) {
  await succeed([command, pattern]);
});
