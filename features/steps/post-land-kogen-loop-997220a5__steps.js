const { Given, Then } = require('@cucumber/cucumber');
const assert = require('node:assert');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { execFile } = require('node:child_process');

let moduleDir;

function run(program, args, options) {
  return new Promise(resolve => {
    execFile(program, args, { maxBuffer: 64 * 1024 * 1024, timeout: 110000, ...options }, (error, stdout, stderr) => {
      resolve({ status: error ? error.code ?? error.signal : 0, stdout, output: `${stdout}${stderr}` });
    });
  });
}

async function succeed(program, args, options = { cwd: moduleDir }) {
  const result = await run(program, args, options);
  assert.strictEqual(result.status, 0, `${program} ${args.join(' ')}: got exit ${result.status}, want 0\n${result.output.slice(-4000)}`);
  return result;
}

function loopPin() {
  return JSON.parse(fs.readFileSync(path.join(moduleDir, 'loop-pin.json'), 'utf8'));
}

Given('post-land-kogen-loop-997220a5: the Go module in {string}', function (dir) {
  moduleDir = path.resolve(dir);
  assert.ok(fs.existsSync(path.join(moduleDir, 'go.mod')), `got no go.mod in ${dir}, want one`);
});

Then('post-land-kogen-loop-997220a5: go.mod requires kogen-loop at {string}', { timeout: 115000 }, async function (version) {
  const { stdout } = await succeed('go', ['mod', 'edit', '-json']);
  const versions = JSON.parse(stdout).Require.filter(r => r.Path === 'github.com/KogenAI/kogen-loop').map(r => r.Version);
  assert.deepStrictEqual(versions, [version], `go.mod kogen-loop: got ${versions}, want ${version}`);
});

Then('post-land-kogen-loop-997220a5: the loop pin names source {string} in state {string}', function (head, state) {
  const pin = loopPin();
  assert.deepStrictEqual([pin.source_head, pin.source_state], [head, state]);
});

Then('post-land-kogen-loop-997220a5: the loop pin has {int} files and digest {string}', function (files, digest) {
  const pin = loopPin();
  assert.deepStrictEqual([pin.files, pin.digest], [files, digest]);
});

Then('post-land-kogen-loop-997220a5: the named test {string} passes', { timeout: 115000 }, async function (name) {
  const args = ['test', '-v', '-count=1', '-run', `^${name}$`, '.'];
  const result = await run('go', args, { cwd: moduleDir });
  const passed = result.output.split('\n').some(line => line.startsWith(`--- PASS: ${name} `));
  assert.ok(result.status === 0 && passed, `${name}: go ${args.join(' ')} got exit ${result.status}, passed ${passed}; want exit 0 and a pass\n${result.output.slice(-4000)}`);
});

Then('post-land-kogen-loop-997220a5: {string} succeeds', { timeout: 115000 }, async function (command) {
  const [program, ...args] = command.split(' ');
  await succeed(program, args);
});

Then('post-land-kogen-loop-997220a5: {string} shows {string} and names no {string} model', { timeout: 115000 }, async function (command, shown, absent) {
  const [program, ...args] = command.split(' ');
  assert.strictEqual(program, 'kogen', `got program ${program}, want kogen`);
  const scratch = fs.mkdtempSync(path.join(os.tmpdir(), 'post-land-kogen-loop-'));
  try {
    const binary = path.join(scratch, 'kogen');
    await succeed('go', ['build', '-o', binary, '.']);
    const options = { cwd: scratch, env: { ...process.env, HOME: scratch } };
    for (const argv of [args, [...args, '--json']]) {
      const { stdout } = await succeed(binary, argv, options);
      assert.ok(stdout.includes(shown.replace(/:$/, '')), `${command}: got no ${shown} in\n${stdout}`);
      assert.ok(!stdout.toLowerCase().includes(absent), `${command}: got ${absent} in\n${stdout}`);
    }
  } finally {
    fs.rmSync(scratch, { recursive: true, force: true });
  }
});
