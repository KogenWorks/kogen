const { Given, Then } = require('@cucumber/cucumber');
const assert = require('node:assert');
const fs = require('node:fs');
const path = require('node:path');
const { execFile } = require('node:child_process');

let moduleDir;

function run(program, args) {
  return new Promise(resolve => {
    execFile(program, args, { cwd: moduleDir, maxBuffer: 64 * 1024 * 1024, timeout: 110000 }, (error, stdout, stderr) => {
      resolve({ status: error ? error.code ?? error.signal : 0, stdout, output: `${stdout}${stderr}` });
    });
  });
}

async function succeed(program, args) {
  const result = await run(program, args);
  assert.strictEqual(result.status, 0, `${program} ${args.join(' ')}: got exit ${result.status}, want 0\n${result.output.slice(-4000)}`);
  return result;
}

function loopPin() {
  return JSON.parse(fs.readFileSync(path.join(moduleDir, 'loop-pin.json'), 'utf8'));
}

Given('pin-kogen-loop-abda48dd: the Go module in {string}', function (dir) {
  moduleDir = path.resolve(dir);
  assert.ok(fs.existsSync(path.join(moduleDir, 'go.mod')), `got no go.mod in ${dir}, want one`);
});

Then('pin-kogen-loop-abda48dd: go.mod requires kogen-loop at {string}', { timeout: 115000 }, async function (version) {
  const { stdout } = await succeed('go', ['mod', 'edit', '-json']);
  const versions = JSON.parse(stdout).Require.filter(r => r.Path === 'github.com/KogenAI/kogen-loop').map(r => r.Version);
  assert.deepStrictEqual(versions, [version], `go.mod kogen-loop: got ${versions}, want ${version}`);
});

Then('pin-kogen-loop-abda48dd: the loop pin names source {string} in state {string}', function (head, state) {
  const pin = loopPin();
  assert.deepStrictEqual([pin.source_head, pin.source_state], [head, state]);
});

Then('pin-kogen-loop-abda48dd: the loop pin has {int} files and digest {string}', function (files, digest) {
  const pin = loopPin();
  assert.deepStrictEqual([pin.files, pin.digest], [files, digest]);
});

Then('pin-kogen-loop-abda48dd: the named test {string} passes', { timeout: 115000 }, async function (name) {
  const args = ['test', '-v', '-count=1', '-run', `^${name}$`, '.'];
  const result = await run('go', args);
  const passed = result.output.split('\n').some(line => line.startsWith(`--- PASS: ${name} `));
  assert.ok(result.status === 0 && passed, `${name}: go ${args.join(' ')} got exit ${result.status}, passed ${passed}; want exit 0 and a pass\n${result.output.slice(-4000)}`);
});

Then('pin-kogen-loop-abda48dd: {string} succeeds', { timeout: 115000 }, async function (command) {
  const [program, ...args] = command.split(' ');
  await succeed(program, args);
});
