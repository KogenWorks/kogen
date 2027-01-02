'use strict';
const assert = require('node:assert/strict');
const { spawn } = require('node:child_process');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { Given, When, Then, After } = require('@cucumber/cucumber');

const ROOT = path.resolve(__dirname, '../..');
const P = 'interrupt-test-ends: ';
const KEY = 'interrupt-test-ends-with-its-build';
const STEP = { timeout: 300000 };

function command(file, args, cwd, input) {
  const env = { ...process.env };
  for (const k of ['NODE_PATH', 'KOGEN_ACCEPTANCE_FEATURES', 'KOGEN_ACCEPTANCE_REPORT']) delete env[k];
  return new Promise((resolve, reject) => {
    const child = spawn(file, args, { cwd, env, stdio: ['pipe', 'pipe', 'pipe'] });
    child.stdin.end(input);
    let out = '';
    child.stdout.on('data', d => { out += d; });
    child.stderr.on('data', d => { out += d; });
    child.on('error', reject);
    child.on('close', status => resolve({ status, out }));
  });
}

const eventsOf = text => text.split('\n').filter(line => line.startsWith('{')).map(line => JSON.parse(line));

function privateCopy(world, file, from, to) {
  const dir = fs.mkdtempSync(path.join(fs.realpathSync(os.tmpdir()), 'itewb-'));
  const cli = path.join(dir, 'cli');
  world[KEY] = { dir, cli };
  fs.cpSync(path.join(ROOT, 'cli'), cli, { recursive: true });
  const target = path.join(cli, file);
  const text = fs.readFileSync(target, 'utf8');
  assert.equal(text.split(from).length - 1, 1, `broken fixture: ${file} must hold one copy of ${JSON.stringify(from)}`);
  fs.writeFileSync(target, text.replace(from, () => to));
}

Given(P + 'a private copy of cli whose Build is refused because nobody is signed in', function () {
  privateCopy(this, 'consumes/kogen-build/helper_test.go', '\te.credentials()\n\treturn e\n', '\treturn e\n');
});
Given(P + 'a private copy of cli whose sign-in is to a provider that does not exist', function () {
  privateCopy(this, 'consumes/kogen-loop/provider_login_test.go',
    'done <- c.Login(f.s.Context(), f.s, "chatgpt", func(string) (url.Values, error) {\n\t\t\tclose(waiting)',
    'done <- c.Login(f.s.Context(), f.s, "no-such-provider", func(string) (url.Values, error) {\n\t\t\tclose(waiting)');
});
Given(P + 'a private copy of cli whose command ends with status 3 at once', function () {
  privateCopy(this, 'consumes/kogen-loop/sys_run_test.go', 'f.s.Run("echo up > up; sleep 600"', 'f.s.Run("exit 3"');
});

When(P + 'the tests {string} of {string} run', STEP, async function (tests, pkg) {
  const { dir, cli } = this[KEY];
  const binary = path.join(dir, `${pkg}.test`);
  const built = await command('go', ['test', '-c', '-o', binary, `./consumes/${pkg}`], cli);
  assert.equal(built.status, 0, `the private copy does not compile:\n${built.out}`);
  const began = Date.now();
  const r = await command(binary, [`-test.run=^(${tests})$`, '-test.v=test2json', '-test.timeout=30s'], path.join(cli, 'consumes', pkg));
  const seconds = (Date.now() - began) / 1000;
  const json = await command('go', ['tool', 'test2json'], cli, r.out);
  assert.equal(json.status, 0, json.out);
  this[KEY].result = { ...r, seconds, events: eventsOf(json.out) };
});

Then(P + 'these tests fail within ten seconds and print {string} and {string}:', function (first, second, table) {
  const { status, out, seconds, events } = this[KEY].result;
  assert.ok(seconds < 10, `the run took ${seconds}s, want less than 10s\n${out.slice(-4000)}`);
  assert.notEqual(status, 0, out);
  assert.ok(!out.includes('test timed out'), out.slice(-4000));
  for (const [test] of table.raw().slice(1)) {
    assert.ok(events.some(e => e.Test === test && e.Action === 'fail'), `${test} did not fail\n${out.slice(-4000)}`);
    const report = events.filter(e => e.Test === test && e.Action === 'output').map(e => e.Output).join('');
    for (const text of [first, second]) assert.ok(report.includes(text), `${test}: its report lacks ${JSON.stringify(text)}\n${report}`);
  }
});

When(P + 'all tests of {string} and {string} run in this checkout', STEP, async function (one, two) {
  const r = await command('go', ['test', '-count=1', '-json', `./consumes/${one}`, `./consumes/${two}`], path.join(ROOT, 'cli'));
  this[KEY] = { result: { ...r, events: eventsOf(r.out) } };
});

Then(P + 'no test fails or is skipped and these pass:', function (table) {
  const { status, out, events } = this[KEY].result;
  assert.equal(status, 0, out.slice(-6000));
  assert.deepEqual(events.filter(e => e.Test && ['fail', 'skip'].includes(e.Action)).map(e => e.Test), []);
  const passed = new Set(events.filter(e => e.Action === 'pass').map(e => e.Test));
  for (const [test] of table.raw().slice(1)) assert.ok(passed.has(test), `${test} did not pass`);
});

After(function () {
  if (this[KEY]?.dir) fs.rmSync(this[KEY].dir, { recursive: true, force: true });
});
