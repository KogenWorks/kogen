'use strict';
const { After, Given, When, Then } = require('@cucumber/cucumber');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { spawnSync } = require('node:child_process');

const P = 'live-trial-matches-detected-checks: ';
const KEY = 'live-trial-matches-detected-checks';
const ROOT = path.resolve(__dirname, '../..');
const DRIVER = path.join(__dirname, 'live-trial-matches-detected-checks__driver/main.go');
const COORDINATOR = 'github.com/KogenAI/kogen-coordinator';

function run(command, args, cwd, env = {}) {
  const result = spawnSync(command, args, { cwd, env: { ...process.env, ...env }, encoding: 'utf8', maxBuffer: 1 << 26 });
  if (result.error) throw result.error;
  return { code: result.status, stdout: result.stdout, out: result.stdout + result.stderr };
}
function must(command, args, cwd) {
  const result = run(command, args, cwd);
  assert.equal(result.code, 0, `${command} ${args.join(' ')}: got exit ${result.code}, want 0\n${result.out}`);
  return result.stdout;
}
function tempDir(world) {
  const dir = fs.realpathSync(fs.mkdtempSync(path.join(os.tmpdir(), 'live-trial-')));
  world[KEY].dirs.push(dir);
  return dir;
}
function begin(world) { world[KEY] = { dirs: [] }; return world[KEY]; }
After(function () {
  for (const dir of this[KEY]?.dirs ?? []) fs.rmSync(dir, { recursive: true, force: true });
});

function configure(world, script, input) {
  const cwd = tempDir(world);
  const file = path.join(cwd, '.kogen/project.yaml');
  fs.mkdirSync(path.dirname(file));
  fs.writeFileSync(file, input);
  const result = run('sh', ['-ec', '. "$1"; configure', 'self', path.join(ROOT, script)], cwd, { KOGEN_SELF_REPO: cwd });
  return { ...result, output: fs.readFileSync(file, 'utf8') };
}
function replaced(text, old, value) {
  assert.ok(text.includes(old), `the configuration from project.Detect has no ${old}:\n${text}`);
  return text.replace(old, () => value);
}
// The check's two lines in the configuration.
function entry(text, name) {
  const match = text.match(new RegExp(`    - name: ${name}\\n      run: '(?:[^']|'')*'\\n`));
  assert.ok(match, `project.Detect returned no ${name}:\n${text}`);
  return match[0];
}

Given(P + 'a configuration of exactly what project.Detect returns for a tracked {string} plus the bundled acceptance runner', function (manifest) {
  begin(this).input = must('go', ['run', DRIVER, manifest], path.join(ROOT, 'cli'));
});
When(P + 'configure from {string} runs on it', function (script) {
  const state = this[KEY];
  state.script = script;
  state.result = configure(this, script, state.input);
});
Then(P + 'configure exits zero', function () {
  const { input, result } = this[KEY];
  assert.equal(result.code, 0, `configure: got exit ${result.code}, want 0\n${result.out}\non:\n${input}`);
});
Then(P + 'the detected checks stay and {string} and {string} are added', function (race, spec) {
  const { input, result } = this[KEY];
  const names = text => [...text.matchAll(/^ {4}- \{?name: ([^\s,]+)/gm)].map(match => match[1]);
  assert.deepEqual(names(result.output), [...names(input), race, spec]);
  for (const name of names(input)) assert.equal(entry(result.output, name), entry(input, name));
});
Then(P + 'configure fails naming the check when one of these is missing or does not run in cli:', function (table) {
  const { input, script } = this[KEY];
  for (const [name] of table.raw()) {
    const check = entry(input, name);
    const defects = { missing: '', 'not run in cli': replaced(check, "'(cd cli && ", "'(") };
    for (const [defect, value] of Object.entries(defects)) {
      const text = replaced(input, check, value);
      const result = configure(this, script, text);
      assert.notEqual(result.code, 0, `${name} ${defect}: got exit 0, want a failure`);
      assert.ok(result.out.includes(name), `${name} ${defect}: the failure does not name the check:\n${result.out}`);
      assert.equal(result.output, text, `${name} ${defect}: the configuration was changed`);
    }
  }
});
Then(P + 'configure fails without writing when the configuration has:', function (table) {
  const { input, script } = this[KEY];
  const glob = "--require ''features/steps/*.js''";
  const defects = {
    'no Go module setup': ["    - '(cd cli && go mod download)'\n", ''],
    'no bundled runner': ['$KOGEN_CUCUMBER/@cucumber/cucumber/bin/cucumber.js', 'cucumber.js'],
    'no matching require argument': [glob, "--require ''other/*.js''"],
    'a second matching require argument': [glob, `${glob} ${glob}`],
  };
  for (const [defect] of table.raw()) {
    assert.ok(defects[defect], `unknown defect ${defect}`);
    const text = replaced(input, ...defects[defect]);
    const result = configure(this, script, text);
    assert.notEqual(result.code, 0, `${defect}: got exit 0, want a failure`);
    assert.equal(result.output, text, `${defect}: the configuration was changed`);
  }
});

// The Go test is found by what it uses, not by its name: its file calls project.Detect and names the script.
function findTests(cli, script) {
  const found = { dirs: new Set(), names: [] };
  for (const rel of fs.readdirSync(cli, { recursive: true })) {
    if (!rel.endsWith('_test.go') || rel.startsWith('third_party' + path.sep)) continue;
    const text = fs.readFileSync(path.join(cli, rel), 'utf8');
    if (!text.includes(script) || !text.includes('project.Detect(')) continue;
    found.dirs.add('./' + path.dirname(rel));
    for (const match of text.matchAll(/^func (Test\w*)\(\w+ \*testing\.T\)/gm)) found.names.push(match[1]);
  }
  return found;
}
// -trimpath lets every disposable copy share the Go build cache.
function goTest(state) {
  const { dirs, names } = state.tests;
  const args = ['test', '-trimpath', '-vet=off', '-count=1', '-v', '-run', `^(${names.join('|')})$`, ...dirs];
  const result = run('go', args, path.join(state.copy, 'cli'));
  return { ...result, label: `go ${args.join(' ')}: got exit ${result.code}\n${result.out}` };
}
function assertFails(state) {
  const result = goTest(state);
  assert.ok(result.code !== 0 && state.tests.names.some(name => result.out.includes(`--- FAIL: ${name} `)),
    `want a failure of ${state.tests.names.join(', ')}; ${result.label}`);
}

Given(P + 'a disposable copy of {string} and {string}', function (cli, live) {
  const state = begin(this);
  state.copy = tempDir(this);
  for (const rel of [cli, live]) fs.cpSync(path.join(ROOT, rel), path.join(state.copy, rel), { recursive: true });
});
Then(P + 'a Go test in cli that runs {string} on the checks from project.Detect passes', function (script) {
  const state = this[KEY];
  state.tests = findTests(path.join(state.copy, 'cli'), script);
  assert.ok(state.tests.names.length > 0, `no Go test file under cli/ calls project.Detect and names ${script}`);
  const result = goTest(state);
  assert.equal(result.code, 0, `want exit 0; ${result.label}`);
  for (const name of state.tests.names) assert.ok(result.out.includes(`--- PASS: ${name} `), `${name} did not run and pass; ${result.label}`);
});
Then(P + 'that Go test fails when the script also requires the check {string}', function (check) {
  const state = this[KEY];
  const file = path.join(state.copy, 'test/live/projects/kogen.sh');
  const original = fs.readFileSync(file, 'utf8');
  assert.equal(original.split(/^configure\(\) \{$/m).length, 2, 'kogen.sh does not define configure() once');
  fs.writeFileSync(file, original.replace(/^configure\(\) \{$/m, 'configure_as_shipped() {') + `
configure() {
  grep -q '^    - name: ${check}$' .kogen/project.yaml || { echo "init did not select ${check}" >&2; return 1; }
  configure_as_shipped
}
`);
  try { assertFails(state); } finally { fs.writeFileSync(file, original); }
});
Then(P + 'that Go test fails when project.Detect stops returning {string}', function (check) {
  const state = this[KEY];
  const cli = path.join(state.copy, 'cli');
  const module = path.join(state.copy, 'coordinator');
  fs.mkdirSync(module);
  // The module cache is read-only; cp and chmod make a writable copy.
  must('cp', ['-R', must('go', ['list', '-m', '-f', '{{.Dir}}', COORDINATOR], cli).trim() + '/.', module], cli);
  must('chmod', ['-R', 'u+w', module], cli);
  const file = path.join(module, 'project/detect.go');
  const original = fs.readFileSync(file, 'utf8');
  const signature = 'func Detect(files map[string]string, tracked []string) Detected {';
  assert.ok(original.includes(signature), 'project.Detect has another signature');
  fs.writeFileSync(file, original.replace(signature, signature.replace('Detect(', 'detectAsPinned(')) + `
${signature}
	d := detectAsPinned(files, tracked)
	var kept []Check
	for _, c := range d.Checks {
		if c.Name != "${check}" {
			kept = append(kept, c)
		}
	}
	d.Checks = kept
	return d
}
`);
  must('go', ['mod', 'edit', `-replace=${COORDINATOR}=${module}`], cli);
  assertFails(state);
});

function goBullet() {
  const text = fs.readFileSync(path.join(ROOT, 'spec/prose/01-project-setup.md'), 'utf8');
  const section = text.split(/^(?=\*\*SET-\d+ )/m).find(part => part.startsWith('**SET-10 '));
  assert.ok(section, 'the specification has no SET-10');
  const bullets = section.split('\n').filter(line => line.startsWith('- ') && line.includes('`cli/go.mod`'));
  assert.equal(bullets.length, 1, `got ${bullets.length} Go bullets in SET-10, want 1`);
  return bullets[0];
}
Then(P + 'the Go bullet of SET-10 names these checks and commands:', function (table) {
  const bullet = goBullet();
  for (const [name, command] of table.raw()) {
    assert.ok(bullet.includes('`' + name + '`'), `the Go bullet does not name ${name}: ${bullet}`);
    assert.ok(bullet.includes('`' + command + '`'), `the Go bullet does not name ${command}: ${bullet}`);
  }
});
Then(P + 'the Go bullet of SET-10 names no {string} check', function (name) {
  const bullet = goBullet();
  assert.ok(!bullet.includes(name), `the Go bullet still names ${name}: ${bullet}`);
});
