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

Given('pin-kogen-coordinator-17d5b454: the Go module in {string}', function (dir) {
  moduleDir = path.resolve(dir);
  assert.ok(fs.existsSync(path.join(moduleDir, 'go.mod')), `got no go.mod in ${dir}, want one`);
});

Then('pin-kogen-coordinator-17d5b454: go.mod requires {string} at {string}', async function (name, version) {
  const { stdout } = await succeed(['mod', 'edit', '-json']);
  const versions = JSON.parse(stdout).Require.filter(r => r.Path === name).map(r => r.Version);
  assert.deepStrictEqual(versions, [version], `go.mod ${name}: got ${versions}, want ${version}`);
});

Then('pin-kogen-coordinator-17d5b454: go.sum has the line {string}', function (line) {
  const lines = fs.readFileSync(path.join(moduleDir, 'go.sum'), 'utf8').split('\n');
  assert.ok(lines.includes(line), `go.sum: got no line ${line}, want it`);
});

Then('pin-kogen-coordinator-17d5b454: {string} succeeds', { timeout: 115000 }, async function (command) {
  const [program, ...args] = command.split(' ');
  assert.strictEqual(program, 'go', `got program ${program}, want go`);
  await succeed(args);
});
