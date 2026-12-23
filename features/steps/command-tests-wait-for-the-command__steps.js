// Acceptance of command-tests-wait-for-the-command: the command tests of cli/facts_test.go and
// cli/login_installed_test.go run in one private copy of cli and docs, compiled once with the race
// detector. The private copy holds the faults of __private-copy/fault.go, one selected per run, and
// the two tests as they were before the change (__private-copy/before_test.go).
// `node <this file> --control good|bad` qualifies the observers on a small module of its own.
'use strict';
const assert = require('node:assert/strict');
const { spawn, spawnSync } = require('node:child_process');
const crypto = require('node:crypto');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');

const ROOT = path.resolve(__dirname, '../..');
const PARTS = path.join(__dirname, 'command-tests-wait-for-the-command__private-copy');
const STEP = { timeout: 118000 };
const COMPLETION = 'TestRunCompletionDoesNotOpenPackages';
const LOGIN = 'TestInstalledKeyLoginUnderPipesAndATerminal';

let scratch;
function scratchDir() {
  if (!scratch) {
    scratch = fs.mkdtempSync(path.join(fs.realpathSync(os.tmpdir()), 'ctwc-'));
    process.on('exit', () => {
      stop(processesOf(scratch));
      fs.rmSync(scratch, { recursive: true, force: true });
    });
  }
  return scratch;
}

// processesOf lists the running processes whose command line names dir.
function processesOf(dir) {
  const ps = spawnSync('ps', ['-axww', '-o', 'pid=,args='], { encoding: 'utf8', maxBuffer: 1 << 26 });
  if (ps.status !== 0) throw new Error(`ps failed: ${ps.stderr || ps.error}`);
  return ps.stdout.split('\n').filter(line => line.includes(dir)).map(line => line.trim());
}
function stop(processes) {
  for (const line of processes) try { process.kill(parseInt(line, 10), 'SIGKILL'); } catch {}
}

// -trimpath lets every private copy share the Go build cache.
function environment(extra) {
  const env = { ...process.env, GOFLAGS: '-trimpath', ...extra };
  for (const k of ['NODE_PATH', 'KOGEN_ACCEPTANCE_FEATURES', 'KOGEN_ACCEPTANCE_REPORT', 'KOGEN_LOCAL_ARGS']) delete env[k];
  return env;
}

// command runs one program to its end and resolves its status, output and the processes that
// still name dir at the moment it exits; those are then stopped.
function command(file, args, cwd, env, dir) {
  return new Promise((resolve, reject) => {
    const child = spawn(file, args, { cwd, env, stdio: ['ignore', 'pipe', 'pipe'] });
    let out = '';
    let left = [];
    child.stdout.on('data', d => { out += d; });
    child.stderr.on('data', d => { out += d; });
    child.on('error', reject);
    child.on('exit', () => {
      if (!dir) return;
      left = processesOf(dir);
      stop(left);
    });
    child.on('close', status => resolve({ status, out, left }));
  });
}

async function compile(module, args) {
  const built = await command('go', args, module, environment({}));
  if (built.status !== 0) throw new Error(`the private copy does not compile:\n${built.out}`);
}

// edit replaces the one occurrence of from; a missing anchor is a broken fixture.
function edit(file, from, to) {
  const text = fs.readFileSync(file, 'utf8');
  const n = text.split(from).length - 1;
  if (n !== 1) throw new Error(`broken fixture: ${file} holds ${n} copies of ${JSON.stringify(from)}, want 1`);
  fs.writeFileSync(file, text.replace(from, () => to));
}

let copy;
function privateCopy() {
  if (!copy) copy = makePrivateCopy();
  return copy;
}
async function makePrivateCopy() {
  const dir = scratchDir();
  for (const d of ['cli', 'docs']) fs.cpSync(path.join(ROOT, d), path.join(dir, d), { recursive: true });
  const cli = path.join(dir, 'cli');
  fs.copyFileSync(path.join(PARTS, 'fault.go'), path.join(cli, 'command_tests_fault.go'));
  fs.copyFileSync(path.join(PARTS, 'before_test.go'), path.join(cli, 'command_tests_before_test.go'));
  const facts = path.join(cli, 'facts.go');
  edit(facts, 'func localRead(args []string) (bool, int) {\n', 'func localRead(args []string) (bool, int) {\n\tfaultLocalRead(args)\n');
  edit(facts, 'if kind != "complete" || (', 'if faultLoadsPackages(kind, pos) || kind != "complete" || (');
  edit(facts, '\t\tpackages = packageRows(c)\n', '\t\tpackages = packageRows(c)\n\t\tfaultStaysAfterPackages()\n');
  edit(facts, 'fmt.Printf("%s\\t%s\\n", r["value"], r["description"])', 'fmt.Printf("%s\\t%s\\n", r["value"], faultDescription(r["description"]))');
  edit(path.join(cli, 'main.go'), '\tsys.EnableSupervisor()\n', '\tsys.EnableSupervisor()\n\tfaultLogin(os.Args[1:])\n');
  await compile(cli, ['test', '-race', '-c', '-o', path.join(dir, 'cli.test'), '.']);
  // The login tests build kogen themselves; built once here, their parallel runs only link it.
  await compile(cli, ['build', '-o', path.join(dir, 'kogen'), '.']);
  return { cli, binary: path.join(dir, 'cli.test') };
}

// run executes the selected tests of a compiled test binary. The binary gets a path of its own, so
// that every child of this run is recognised by its command line.
let runs = 0;
async function run(module, binary, select, fault) {
  const dir = path.join(scratchDir(), `run-${++runs}`);
  fs.mkdirSync(path.join(dir, 'tmp'), { recursive: true });
  const own = path.join(dir, 'cli.test');
  fs.linkSync(binary, own);
  const args = [`-test.run=${select}`, '-test.v=test2json', '-test.timeout=105s'];
  const r = await command(own, args, module, environment({ TMPDIR: path.join(dir, 'tmp'), COMMAND_TESTS_FAULT: fault }), dir);
  const json = spawnSync('go', ['tool', 'test2json'], { cwd: module, input: r.out, encoding: 'utf8', maxBuffer: 1 << 28 });
  if (json.status !== 0) throw new Error(`go tool test2json failed: ${json.stderr || json.error}`);
  const events = json.stdout.split('\n').filter(Boolean).map(line => JSON.parse(line));
  return { name: `-test.run=${select} with fault "${fault}"`, events, left: r.left, status: r.status, out: r.out };
}
async function runCopy(select, fault) {
  const { cli, binary } = await privateCopy();
  return run(cli, binary, select, fault);
}

function outcome(r, test) {
  const last = r.events.filter(e => e.Test === test && ['pass', 'fail', 'skip'].includes(e.Action)).pop();
  return last ? last.Action : 'absent';
}
function output(r, test) {
  return r.events.filter(e => e.Test === test && e.Action === 'output').map(e => e.Output).join('');
}
function expectOutcome(r, test, want) {
  const got = outcome(r, test);
  assert.equal(got, want, `${test}: got ${got}, want ${want} (${r.name}, exit ${r.status})\n${r.out.slice(-6000)}`);
}
function expectOutput(r, test, text) {
  assert.ok(output(r, test).includes(text), `${test}: its output lacks ${JSON.stringify(text)} (${r.name})\n${r.out.slice(-6000)}`);
}
function expectNothingLeft(r) {
  assert.deepEqual(r.left, [], `${r.name} left processes running`);
}

// The control module: one test that passes, one that fails with a text, one that leaves a child.
const CONTROL = `package control

import (
	"os"
	"os/exec"
	"testing"
	"time"
)

func TestPasses(t *testing.T) {}
func TestFails(t *testing.T)  { t.Fatal("resume: a package file was opened") }
func TestSleeps(t *testing.T) {
	if os.Getenv("CONTROL_CHILD") != "" {
		time.Sleep(time.Minute)
	}
}
func TestLeavesAChild(t *testing.T) {
	cmd := exec.Command(os.Args[0], "-test.run=^TestSleeps$")
	cmd.Env = append(os.Environ(), "CONTROL_CHILD=1")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
}
`;
async function control(mode) {
  const module = path.join(scratchDir(), 'control');
  fs.mkdirSync(module);
  fs.writeFileSync(path.join(module, 'go.mod'), 'module control\n\ngo 1.27\n');
  fs.writeFileSync(path.join(module, 'control_test.go'), CONTROL);
  const binary = path.join(scratchDir(), 'control.test');
  await compile(module, ['test', '-race', '-c', '-o', binary, '.']);
  if (mode === 'good') {
    const r = await run(module, binary, '^(TestPasses|TestFails)$', '');
    expectOutcome(r, 'TestPasses', 'pass');
    expectOutcome(r, 'TestFails', 'fail');
    expectOutput(r, 'TestFails', 'a package file was opened');
    expectNothingLeft(r);
    console.log('accepted the known-good runs');
    return 0;
  }
  const r = await run(module, binary, '^(TestPasses|TestFails|TestLeavesAChild)$', '');
  assert.throws(() => expectOutcome(r, 'TestPasses', 'fail'), assert.AssertionError);
  assert.throws(() => expectOutcome(r, 'TestFails', 'pass'), assert.AssertionError);
  assert.throws(() => expectOutcome(r, 'TestMissing', 'pass'), assert.AssertionError);
  assert.throws(() => expectOutput(r, 'TestPasses', 'a package file was opened'), assert.AssertionError);
  assert.throws(() => expectNothingLeft(r), assert.AssertionError);
  console.log('rejected the known-bad runs');
  return 1;
}

if (require.main === module) {
  control(process.argv[3]).then(code => process.exit(code), e => { console.log(e.stack); process.exit(70); });
} else {
  const { Given, When, Then } = require('@cucumber/cucumber');
  const P = 'command-tests-wait-for-the-command: ';
  const KEY = 'command-tests-wait-for-the-command';
  const rows = table => table.raw().slice(1);

  Given(P + 'a private copy of cli and docs is compiled with the race detector', STEP, async function () {
    await privateCopy();
    this[KEY] = {};
  });

  When(P + 'the completion test and its version before this change run while each child pauses for six seconds', STEP, async function () {
    const [now, before] = await Promise.all([
      runCopy(`^${COMPLETION}$`, 'slow completion'),
      runCopy('^TestBeforeRunCompletionDoesNotOpenPackages$', 'slow completion'),
    ]);
    Object.assign(this[KEY], { now: [now], before: [before] });
  });
  When(P + 'the completion test runs while completion loads the package rows for:', STEP, async function (table) {
    this[KEY].now = await Promise.all(rows(table).map(([ops]) => runCopy(`^${COMPLETION}$`, `packages:${ops.replace(' and ', ',')}`)));
  });
  When(P + 'the completion test runs while completion prints a different candidate line', STEP, async function () {
    this[KEY].now = [await runCopy(`^${COMPLETION}$`, 'different line')];
  });
  When(P + 'the login tests and their version before this change run while the first login with each HOME pauses for 16 seconds', STEP, async function () {
    const [anthropic, compatible, before] = await Promise.all([
      runCopy(`^${LOGIN}$/^anthropic_`, 'slow login'),
      runCopy(`^${LOGIN}$/^openai-compatible_`, 'slow login'),
      runCopy('^TestBeforeInstalledKeyLoginUnderPipesAndATerminal$/^openai-compatible_', 'slow login'),
    ]);
    Object.assign(this[KEY], { now: [anthropic, compatible], before: [before] });
  });
  When(P + 'the login tests run while kogen provider login writes a marker line to stderr and exits at once', STEP, async function () {
    this[KEY].now = [await runCopy(`^${LOGIN}$`, 'login exits')];
  });
  When(P + 'the tests of both files run without a fault', STEP, async function () {
    const names = [...fs.readFileSync(path.join(ROOT, 'cli/facts_test.go'), 'utf8').matchAll(/^func (Test\w+)\(/gm)].map(m => m[1]);
    this[KEY].now = [await runCopy(`^(${[...names, LOGIN].join('|')})$`, '')];
  });

  // A test may run in one of several runs: the run that holds it is judged.
  const holding = (runs, test) => runs.find(r => outcome(r, test) !== 'absent') || runs[0];

  Then(P + 'these tests pass:', function (table) {
    for (const [test] of rows(table)) expectOutcome(holding(this[KEY].now, test), test, 'pass');
  });
  Then(P + 'before this change these tests fail with:', function (table) {
    for (const [test, text] of rows(table)) {
      const name = test.replace(/^Test/, 'TestBefore');
      const r = holding(this[KEY].before, name);
      expectOutcome(r, name, 'fail');
      expectOutput(r, name, text);
    }
  });
  Then(P + 'every run of the completion test fails and says {string}', function (text) {
    for (const r of this[KEY].now) {
      expectOutcome(r, COMPLETION, 'fail');
      expectOutput(r, COMPLETION, text);
    }
  });
  Then(P + 'no run left a child process running', function () {
    for (const r of this[KEY].now) expectNothingLeft(r);
  });
  Then(P + 'these tests fail and each says {string} and shows {string}:', function (text, marker, table) {
    for (const [test] of rows(table)) {
      const r = holding(this[KEY].now, test);
      expectOutcome(r, test, 'fail');
      expectOutput(r, test, text);
      expectOutput(r, test, marker);
    }
  });
  Then(P + 'these files have their approved SHA-256:', function (table) {
    for (const [file, want] of rows(table)) {
      const got = crypto.createHash('sha256').update(fs.readFileSync(path.join(ROOT, file))).digest('hex');
      assert.equal(got, want, `${file}: got ${got}, want ${want}`);
    }
  });
}
