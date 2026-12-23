'use strict';

const { Given, When, Then } = require('@cucumber/cucumber');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { spawnSync } = require('node:child_process');

const SLUG = 'every-stage-runs-one-adapter';
const P = `${SLUG}: `;
const ROOT = path.resolve(__dirname, '../..');
const CLI = path.join(ROOT, 'cli');
const FAKE = path.join(ROOT, 'test/acceptance/fixtures/claude/fake-claude.js');
const DRIVER = path.join(__dirname, `${SLUG}__driver/observe_test.go`);
const DRIVER_TEST = 'TestObserveStageAdapter';
const NODE = process.execPath;

const tempDir = () => fs.realpathSync(fs.mkdtempSync(path.join(os.tmpdir(), 'one-adapter-')));
function inTempDir(use) {
  const dir = tempDir();
  try { return use(dir); } finally { fs.rmSync(dir, { recursive: true, force: true }); }
}
function run(command, args, options) {
  const r = spawnSync(command, args, { encoding: 'utf8', ...options });
  if (r.error) throw r.error;
  return r;
}

// The program's own package compiled with the driver laid over it, once per run.
let binary;
function compiled() {
  if (binary) return binary;
  const dir = tempDir();
  process.on('exit', () => fs.rmSync(dir, { recursive: true, force: true }));
  const overlay = path.join(dir, 'overlay.json');
  fs.writeFileSync(overlay, JSON.stringify({ Replace: { [path.join(CLI, 'acceptance_stage_adapter_test.go')]: DRIVER } }));
  const out = path.join(dir, 'stage.test');
  const build = run('go', ['test', '-c', '-vet=off', '-overlay', overlay, '-o', out, '.'], { cwd: CLI });
  assert.equal(build.status, 0, `go test -c . in cli with ${DRIVER_TEST} failed:\n${build.stdout}${build.stderr}`);
  binary = out;
  return binary;
}

// The adapter runs this test binary as its hook command, so the Build round reads a file: a Bash or
// write call would start the binary as a hook.
function observe(request) {
  return inTempDir(dir => {
    const output = path.join(dir, 'observed.json');
    const script = path.join(dir, 'script.json');
    fs.writeFileSync(script, JSON.stringify({ roles: {
      shape: { rounds: [{ structured: { files: [] } }] },
      build: { rounds: [{ actions: [{ read: 'fixture.txt' }] }] },
      review: { rounds: [{ structured: { verdict: 'approve', findings: [] } }] },
    } }));
    const env = { ...process.env, KOGEN_STAGE_REQUEST: JSON.stringify({ ...request, Script: script, Fake: FAKE, Node: NODE, Output: output }) };
    const r = run(compiled(), [`-test.run=^${DRIVER_TEST}$`, '-test.count=1', '-test.v', '-test.timeout=50s'], { cwd: CLI, env });
    assert.ok(r.status === 0 && r.stdout.includes(`--- PASS: ${DRIVER_TEST} `),
      `${DRIVER_TEST} in cli: want it to run and pass, got exit ${r.status}\n${r.stdout}${r.stderr}`);
    return JSON.parse(fs.readFileSync(output, 'utf8'));
  });
}

Given(P + 'the program is compiled with the driver', { timeout: 120000 }, function () { compiled(); });

When(P + 'the executors for claude-code are described', { timeout: 60000 }, function () {
  this[SLUG] = observe({ Observe: 'executors' });
});
Then(P + 'the executor that externalExecutor returns is declared in the package {string}', function (name) {
  assert.equal(this[SLUG].package, name);
});
Then(P + 'each route reports Images true in Capabilities and through For in each role:', function (table) {
  const want = Object.fromEntries(table.hashes().map(({ route, ...cells }) =>
    [route, Object.fromEntries(Object.entries(cells).map(([where, value]) => [where, value === 'true']))]));
  assert.deepEqual(this[SLUG].images, want);
});

Then(P + 'the claudecode packages that go list -deps names for the program are exactly:', { timeout: 60000 }, function (table) {
  const r = run('go', ['list', '-deps', '.'], { cwd: CLI });
  assert.equal(r.status, 0, `go list -deps . in cli failed:\n${r.stderr}`);
  assert.deepEqual(r.stdout.split('\n').filter(line => /(^|\/)claudecode$/.test(line)), table.raw().map(([name]) => name));
});

When(P + 'the {string} role runs one round with the scripted agent program', { timeout: 60000 }, function (role) {
  this[SLUG] = observe({ Observe: 'round', Role: role, HoursOld: 1 });
});
Then(P + 'the round succeeds', function () {
  const { error, ending } = this[SLUG];
  assert.deepEqual({ error, ending }, { error: '', ending: 'finish' });
});
Then(P + 'its recorded arguments hold {string} followed by {string}', function (flag, value) {
  const args = this[SLUG].arguments;
  assert.ok(args.includes(flag), `no ${flag} in ${JSON.stringify(args)}`);
  assert.equal(args[args.indexOf(flag) + 1], value);
});
Then(P + 'its one executor_tool event has a whole number in {string}', function (field) {
  const tools = this[SLUG].events.filter(event => event.event === 'executor_tool');
  assert.equal(tools.length, 1, `got ${tools.length} executor_tool events, want 1`);
  assert.ok(Number.isInteger(tools[0][field]), `${field}: got ${JSON.stringify(tools[0][field])}, want a whole number`);
});

When(P + 'the {string} role starts with a harness.json that is {int} hours old', { timeout: 60000 }, function (role, hours) {
  this[SLUG] = observe({ Observe: 'start', Role: role, HoursOld: hours });
});
Then(P + 'the loopback origin has received exactly {int} request(s), each {string}', function (count, request) {
  assert.deepEqual(this[SLUG].requests, Array(count).fill(request));
});

When(P + 'a Build starts with this executor_started event and its result is stamped:', { timeout: 60000 }, function (text) {
  this[SLUG] = observe({ Observe: 'stamp', Event: JSON.parse(text) });
});
Then(P + 'the result says claude_code_version {string} and claude_code_source {string}', function (version, source) {
  assert.deepEqual(this[SLUG], { status: 'landed', claude_code_version: version, claude_code_source: source });
});

// The answers the scripted program gives: a round with a write, and Shape's two kinds of check.
const SCHEMAS = {
  'a Build round': { blocker: {} },
  'a contract check': { findings: {} },
  'a decision check': { items: { items: { properties: { statement: {}, verdict: {} } } } },
};
When(P + 'the scripted agent program runs with --permission-mode {string}', { timeout: 60000 }, function (mode) {
  this[SLUG] = inTempDir(dir => {
    const inputs = path.join(dir, 'hook-inputs.jsonl');
    const script = path.join(dir, 'script.json');
    const settings = path.join(dir, 'settings.json');
    fs.writeFileSync(script, JSON.stringify({ rounds: [{ actions: [{ write: { path: 'new.txt', content: 'x' } }] }] }));
    const hook = { type: 'command', command: '/bin/sh', args: ['-c', 'cat >> "$0"; echo >> "$0"', inputs] };
    fs.writeFileSync(settings, JSON.stringify({ hooks: { PreToolUse: [{ matcher: 'Write', hooks: [hook] }] } }));
    const reported = {};
    for (const [kind, properties] of Object.entries(SCHEMAS)) {
      const r = run(NODE, [FAKE, '-p', '--session-id', 'fixture', '--permission-mode', mode, '--settings', settings,
        '--json-schema', JSON.stringify({ type: 'object', properties })], {
        cwd: dir, input: 'fixture', env: { ...process.env, KOGEN_FAKE_CLAUDE_SCRIPT: script, KOGEN_FAKE_CLAUDE_STATE: path.join(dir, 'state') },
      });
      assert.equal(r.status, 0, `${kind}: exit ${r.status}\n${r.stdout}${r.stderr}`);
      const init = r.stdout.split('\n').filter(Boolean).map(line => JSON.parse(line)).filter(event => event.subtype === 'init');
      reported[`init of ${kind}`] = init.map(event => event.permissionMode);
    }
    reported['hook input'] = fs.readFileSync(inputs, 'utf8').split('\n').filter(Boolean).map(line => JSON.parse(line).permission_mode);
    return reported;
  });
});
Then(P + 'it reports {string} in its init event and in its hook input', function (mode) {
  assert.deepEqual(this[SLUG], {
    'init of a Build round': [mode], 'init of a contract check': [mode], 'init of a decision check': [mode], 'hook input': [mode],
  });
});

// The one line of a specification file that starts with the given text.
function line(file, start) {
  const found = fs.readFileSync(path.join(ROOT, file), 'utf8').split('\n').filter(text => text.startsWith(start));
  assert.equal(found.length, 1, `${file}: got ${found.length} lines that start with ${JSON.stringify(start)}, want 1`);
  return found[0];
}
Then(P + 'the line of {string} that starts with {string} contains:', function (file, start, table) {
  const text = line(file, start);
  const missing = table.raw().map(([words]) => words).filter(words => !text.includes(words));
  assert.deepEqual(missing, [], `missing from the line of ${file} that starts with ${JSON.stringify(start)}`);
});
