// Acceptance of step-limit-test-uses-short-steps: the two deadline tests of
// cli/approve_deadline_test.go run in one private copy of cli, compiled once with the race detector.
// The copy holds the faults of __private-copy, one selected per run, and the split test as it was
// before the change. All runs start together, because they mostly sleep.
// `node <this file> --control good|bad` qualifies the observers on a small module of its own.
'use strict';
const assert = require('node:assert/strict');
const { spawn, spawnSync } = require('node:child_process');
const crypto = require('node:crypto');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');

const ROOT = path.resolve(__dirname, '../..');
const PARTS = path.join(__dirname, 'step-limit-test-uses-short-steps__private-copy');
const STEP = { timeout: 118000 };
const SPLIT = 'TestApproveDeadlineSplitCLI';
const HUNG = 'TestApproveDeadlineHungCLI';
const BEFORE = 'TestBeforeApproveDeadlineSplitCLI';
const DELAYED = 'a delayed step';
const VERIFICATION = 'github.com/KogenAI/kogen-verification';

let scratch;
function scratchDir() {
  if (!scratch) {
    scratch = fs.mkdtempSync(path.join(fs.realpathSync(os.tmpdir()), 'slt-'));
    process.on('exit', () => {
      stopProcessesOf(scratch);
      fs.rmSync(scratch, { recursive: true, force: true });
    });
  }
  return scratch;
}
// stopProcessesOf stops the running processes whose command line names dir.
function stopProcessesOf(dir) {
  const ps = spawnSync('ps', ['-axww', '-o', 'pid=,args='], { encoding: 'utf8', maxBuffer: 1 << 26 });
  for (const line of (ps.stdout || '').split('\n').filter(l => l.includes(dir))) {
    try { process.kill(parseInt(line, 10), 'SIGKILL'); } catch {}
  }
}

// -trimpath lets every private copy share the Go build cache.
function environment(extra) {
  const env = { ...process.env, GOFLAGS: '-trimpath', ...extra };
  for (const k of ['NODE_PATH', 'KOGEN_ACCEPTANCE_FEATURES', 'KOGEN_ACCEPTANCE_REPORT']) delete env[k];
  return env;
}
function command(file, args, cwd, env) {
  return new Promise((resolve, reject) => {
    const child = spawn(file, args, { cwd, env, stdio: ['ignore', 'pipe', 'pipe'] });
    let out = '';
    child.stdout.on('data', d => { out += d; });
    child.stderr.on('data', d => { out += d; });
    child.on('error', reject);
    child.on('close', status => resolve({ status, out }));
  });
}
async function go(args, cwd) {
  const r = await command('go', args, cwd, environment({}));
  if (r.status !== 0) throw new Error(`go ${args.join(' ')} failed:\n${r.out}`);
  return r.out;
}

// edit replaces the one occurrence of from; a missing anchor is a broken fixture.
function edit(file, from, to) {
  const text = fs.readFileSync(file, 'utf8');
  const n = text.split(from).length - 1;
  if (n !== 1) throw new Error(`broken fixture: ${file} holds ${n} copies of ${JSON.stringify(from)}, want 1`);
  fs.writeFileSync(file, text.replace(from, () => to));
}

// verificationDir is the verification module that cli/go.mod selects.
const verificationDir = async cli => (await go(['list', '-m', '-f', '{{.Dir}}', VERIFICATION], cli)).trim();

async function makePrivateCopy() {
  const cli = path.join(scratchDir(), 'cli');
  fs.cpSync(path.join(ROOT, 'cli'), cli, { recursive: true });
  // The module cache is read-only; the copy is written file by file with ordinary modes.
  const from = await verificationDir(cli);
  const module = path.join(scratchDir(), 'verification');
  for (const e of fs.readdirSync(from, { recursive: true, withFileTypes: true })) {
    if (!e.isFile()) continue;
    const file = path.join(e.parentPath, e.name);
    const to = path.join(module, path.relative(from, file));
    fs.mkdirSync(path.dirname(to), { recursive: true });
    fs.writeFileSync(to, fs.readFileSync(file));
  }
  fs.copyFileSync(path.join(PARTS, 'step_fault.go'), path.join(module, 'verify/step_fault.go'));
  edit(path.join(module, 'verify/attempt.go'), 's.RunContext(ctx, script, dir, sys.Options{Env: env, KillGroupOnExit: true, Timeout: a.timeout,',
    's.RunContext(ctx, faultScript(label.name, script), dir, sys.Options{Env: env, KillGroupOnExit: true, Timeout: faultTimeout(a, label.name),');

  fs.copyFileSync(path.join(PARTS, 'cli_fault.go'), path.join(cli, 'step_limit_fault.go'));
  fs.copyFileSync(path.join(PARTS, 'before_test.go'), path.join(cli, 'step_limit_before_test.go'));
  edit(path.join(cli, 'main.go'), '\tsys.EnableSupervisor()\n', '\tsys.EnableSupervisor()\n\tfaultApprove(os.Args[1:])\n');
  edit(path.join(cli, 'approve_deadline_test.go'), 'time.Since(began)', 'faultElapsed(time.Since(began))');
  // testmain_test.go shortens the limit in a copy of this module instead of the one in the cache.
  edit(path.join(cli, 'testmain_test.go'), 'modDir := strings.TrimSpace(string(out))', `_, modDir := out, ${JSON.stringify(module)}`);
  edit(path.join(cli, 'testmain_test.go'), 'func shortBoundCLI(t *testing.T) string {\n\tt.Helper()\n',
    'func shortBoundCLI(t *testing.T) string {\n\tt.Helper()\n\tif bin := os.Getenv("STEP_LIMIT_KOGEN"); bin != "" {\n\t\treturn bin\n\t}\n');
  const binary = path.join(scratchDir(), 'cli.test');
  await go(['test', '-race', '-c', '-o', binary, '.'], cli);
  // testmain_test.go builds the kogen binary with the short limit once; every run then uses it.
  const kogen = path.join(scratchDir(), 'kogen-short');
  const built = await command(binary, ['-test.run=^TestKeepShortBoundCLI$'], cli, environment({ STEP_LIMIT_KEEP: kogen }));
  if (!fs.existsSync(kogen)) throw new Error(`the kogen binary with the short limit was not built:\n${built.out}`);
  return { cli, binary, kogen };
}

// run executes the selected tests of a compiled test binary and resolves its events. With traced, a
// recording `sleep` is first on the PATH of every step and the trace of the steps is resolved too; a
// step that runs again is then not made to wait again, because only the run counts matter.
let runs = 0;
async function run({ cli: module, binary, kogen }, tests, fault, traced) {
  const dir = path.join(scratchDir(), `run-${++runs}`);
  const trace = path.join(dir, 'trace');
  fs.mkdirSync(path.join(dir, 'tmp'), { recursive: true });
  fs.mkdirSync(trace);
  fs.writeFileSync(path.join(trace, 'sleep'),
    '#!/bin/sh\ntrace=$(dirname "$0")/trace\nif grep -q "^wait $STEP_LIMIT_STEP " "$trace"; then exit 0; fi\n' +
    'echo "wait $STEP_LIMIT_STEP $*" >> "$trace"\nexec /bin/sleep "$@"\n', { mode: 0o755 });
  const args = [`-test.run=^(${tests.join('|')})$`, '-test.v=test2json', '-test.timeout=110s'];
  const r = await command(binary, args, module, environment({
    TMPDIR: path.join(dir, 'tmp'), STEP_LIMIT_FAULT: fault, STEP_LIMIT_TRACE: traced ? trace : '', STEP_LIMIT_KOGEN: kogen,
  }));
  const json = spawnSync('go', ['tool', 'test2json'], { cwd: module, input: r.out, encoding: 'utf8', maxBuffer: 1 << 28 });
  if (json.status !== 0) throw new Error(`go tool test2json failed: ${json.stderr || json.error}`);
  const file = path.join(trace, 'trace');
  return {
    name: `${args[0]} with fault "${fault}"`, status: r.status, out: r.out,
    events: json.stdout.split('\n').filter(Boolean).map(line => JSON.parse(line)),
    trace: fs.existsSync(file) ? fs.readFileSync(file, 'utf8').split('\n').filter(Boolean) : [],
  };
}

// Every run of the acceptance by name: the tests it selects, its fault and whether it is traced.
const RUNS = {
  plain: [[SPLIT, HUNG], '', false],
  traced: [[SPLIT], '', true],
  delayed: [[SPLIT], DELAYED, false],
  before: [[BEFORE], DELAYED, false],
  'one limit is shared by all steps': [[SPLIT], 'one limit is shared by all steps', false],
  'the steps run again': [[SPLIT], 'the steps run again', true],
  'the card stays within the limit': [[SPLIT], 'the card stays within the limit', false],
};
let started;
function start() {
  if (!started) {
    started = makePrivateCopy().then(copy => {
      const all = {};
      for (const [name, [tests, fault, traced]] of Object.entries(RUNS)) {
        all[name] = run(copy, tests, fault, traced);
        all[name].catch(() => {}); // reported by the step that awaits it
      }
      return all;
    });
  }
  return started;
}

const seen = (r, test, action) => r.events.filter(e => e.Test === test && e.Action === action).length;
function expectOutcome(r, test, want) {
  const got = ['pass', 'fail', 'skip'].filter(a => seen(r, test, a)).join() || 'absent';
  assert.ok(got === want && seen(r, test, 'run') === 1,
    `${test}: got ${got} in ${seen(r, test, 'run')} runs, want ${want} in 1 (${r.name}, exit ${r.status})\n${r.out.slice(-6000)}`);
}
function expectOutput(r, test, text) {
  const out = r.events.filter(e => e.Test === test && e.Action === 'output').map(e => e.Output).join('');
  assert.ok(out.includes(text), `${test}: its output lacks ${JSON.stringify(text)} (${r.name})\n${r.out.slice(-6000)}`);
}

// steps reads a trace: the limit in seconds and the total wait of each step that ran.
function steps(r) {
  const all = new Map();
  for (const line of r.trace) {
    const [kind, step, ...values] = line.split(' ');
    if (kind === 'limit') all.set(step, { limit: Number(values[0]), wait: 0 });
    else for (const v of values) all.get(step).wait += Number(v.replace(/s$/, ''));
  }
  assert.ok(all.size > 0, `no step was traced (${r.name})\n${r.out.slice(-6000)}`);
  return all;
}
function expectShortWaits(r) {
  const long = [...steps(r)].filter(([, s]) => !(s.wait <= s.limit / 10));
  assert.deepEqual(long, [], `steps that wait longer than one tenth of their limit (${r.name}): ${r.trace.join('; ')}`);
}
function expectWaitsBeyondLimit(r) {
  const all = [...steps(r).values()];
  const total = all.reduce((sum, s) => sum + s.wait, 0);
  assert.ok(total > all[0].limit, `the waits add up to ${total}s, want more than the limit of ${all[0].limit}s (${r.name}): ${r.trace.join('; ')}`);
}

// The control module: one test that passes and one that fails with a text; both write a trace.
const CONTROL = `package control

import (
	"os"
	"path/filepath"
	"testing"
)

func trace(t *testing.T, text string) {
	if err := os.WriteFile(filepath.Join(os.Getenv("STEP_LIMIT_TRACE"), "trace"), []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestShort(t *testing.T) {
	trace(t, "limit setup-1 2\\nwait setup-1 0.2\\nlimit setup-2 2\\nwait setup-2 0.2\\nlimit acceptance 0.3\\nwait acceptance 0.01\\nlimit setup-3 20\\nwait setup-3 1.9\\n")
}
func TestLong(t *testing.T) {
	trace(t, "limit setup-1 10\\nwait setup-1 6\\n")
	t.Fatal("environment/step_timeout")
}
`;
async function control(mode) {
  const module = path.join(scratchDir(), 'control');
  fs.mkdirSync(module);
  fs.writeFileSync(path.join(module, 'go.mod'), 'module control\n\ngo 1.27\n');
  fs.writeFileSync(path.join(module, 'control_test.go'), CONTROL);
  const binary = path.join(scratchDir(), 'control.test');
  await go(['test', '-race', '-c', '-o', binary, '.'], module);
  const copy = { cli: module, binary, kogen: '' };
  const [short, long] = await Promise.all([run(copy, ['TestShort'], '', true), run(copy, ['TestLong'], '', true)]);
  if (mode === 'good') {
    expectOutcome(short, 'TestShort', 'pass');
    expectShortWaits(short);
    expectWaitsBeyondLimit(short);
    expectOutcome(long, 'TestLong', 'fail');
    expectOutput(long, 'TestLong', 'step_timeout');
    console.log('accepted the known-good runs');
    return 0;
  }
  for (const wrong of [
    () => expectOutcome(short, 'TestShort', 'fail'),
    () => expectOutcome(long, 'TestLong', 'pass'),
    () => expectOutcome(short, 'TestMissing', 'pass'),
    () => expectOutput(long, 'TestLong', 'want once each'),
    () => expectShortWaits(long),
    () => expectWaitsBeyondLimit(long),
    () => expectShortWaits({ ...short, trace: [] }),
  ]) assert.throws(wrong, assert.AssertionError);
  console.log('rejected the known-bad runs');
  return 1;
}

if (require.main === module) {
  control(process.argv[3]).then(code => process.exit(code), e => { console.log(e.stack); process.exit(70); });
} else {
  const { Given, When, Then } = require('@cucumber/cucumber');
  const P = 'step-limit-test-uses-short-steps: ';
  const KEY = 'step-limit-test-uses-short-steps';

  Given(P + 'the deadline tests run in a private copy of cli compiled with the race detector', STEP, async function () {
    const all = await start();
    this[KEY] = { result: name => all[name] };
  });

  When(P + 'setup-1 gets five extra seconds before its work', STEP, async function () {
    this[KEY].now = await this[KEY].result('delayed');
    this[KEY].before = await this[KEY].result('before');
  });
  When(P + 'no fault is added', STEP, async function () {
    this[KEY].now = await this[KEY].result('plain');
  });
  When(P + 'the limit and the waits of each step are recorded', STEP, async function () {
    this[KEY].now = await this[KEY].result('traced');
  });

  Then(P + '{word} runs exactly once and passes', function (test) {
    expectOutcome(this[KEY].now, test, 'pass');
  });
  Then(P + 'the version of the test before this change fails with {string}', function (text) {
    expectOutcome(this[KEY].before, BEFORE, 'fail');
    expectOutput(this[KEY].before, BEFORE, text);
  });
  Then(P + 'each step itself waits at most one tenth of its limit', function () {
    expectShortWaits(this[KEY].now);
  });
  Then(P + 'the waits of all steps add up to more than one limit', function () {
    expectWaitsBeyondLimit(this[KEY].now);
  });
  Then(P + '{word} fails for its own reason under each fault:', STEP, async function (test, table) {
    const problems = [];
    for (const [fault, text] of table.raw().slice(1)) {
      const r = await this[KEY].result(fault);
      try {
        expectOutcome(r, test, 'fail');
        expectOutput(r, test, text);
      } catch (e) { problems.push(e.message); }
    }
    assert.ok(problems.length === 0, problems.join('\n\n'));
  });
  Then(P + 'the step limit is {int} seconds in the product and {int} seconds in the test binary', STEP, async function (product, short) {
    const source = fs.readFileSync(path.join(await verificationDir(path.join(ROOT, 'cli')), 'verify/attempt.go'), 'utf8');
    assert.match(source, new RegExp(`^const StepTimeout = ${product} \\* time\\.Second$`, 'm'));
    assert.deepEqual([...new Set([...steps(this[KEY].now).values()].map(s => s.limit))], [short]);
  });
  Then(P + '{word} has its approved SHA-256 {word}', function (file, want) {
    const got = crypto.createHash('sha256').update(fs.readFileSync(path.join(ROOT, file))).digest('hex');
    assert.equal(got, want, `${file}: got ${got}, want ${want}`);
  });
}
