'use strict';

const { Given, When, Then, After } = require('@cucumber/cucumber');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { spawnSync } = require('node:child_process');

const SLUG = 'copied-adapter-checks-are-retired';
const P = `${SLUG}: `;
const ROOT = path.resolve(__dirname, '../..');
const CLI = path.join(ROOT, 'cli');
const STEPS = path.join(ROOT, 'features/steps');
const DRIVER_PACKAGE = 'acceptance_active_runtime';

// What publishClaudeCodeReceipt does in each broken version. Both still replace the result on success.
const BROKEN = {
  'leaves a partly written result file': `
	st, err := os.Stat(path)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, st.Mode().Perm())`,
  'leaves its temporary file': `
	st, err := os.Stat(path)
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".receipt-*.tmp")
	if err != nil {
		return err
	}
	defer tmp.Close()
	if err := tmp.Chmod(st.Mode().Perm()); err != nil {
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)`,
};

function state(world) {
  world[SLUG] ??= { dir: fs.realpathSync(fs.mkdtempSync(path.join(os.tmpdir(), 'retired-checks-'))) };
  return world[SLUG];
}
After(function () {
  if (this[SLUG]) fs.rmSync(this[SLUG].dir, { recursive: true, force: true });
});

function run(command, args, cwd) {
  const r = spawnSync(command, args, { cwd, encoding: 'utf8', timeout: 110000, maxBuffer: 64 * 1024 * 1024 });
  if (r.error) throw r.error;
  return { status: r.status, stdout: r.stdout, text: `${command} ${args.join(' ')} in ${path.relative(ROOT, cwd) || '.'} ended with exit ${r.status}\n${r.stdout}${r.stderr}` };
}

// A Go build overlay: nothing is written into the checkout.
function overlay(dir, replace) {
  const file = path.join(dir, 'overlay.json');
  fs.writeFileSync(file, JSON.stringify({ Replace: replace }));
  return file;
}

Then(P + 'these Intents have no acceptance.feature, and nothing under features\\/steps begins with their slug and two underscores:', function (table) {
  const steps = fs.readdirSync(STEPS);
  const left = table.raw().flatMap(([slug]) => [
    ...[`.kogen/intents/${slug}/acceptance.feature`].filter(file => fs.existsSync(path.join(ROOT, file))),
    ...steps.filter(name => name.startsWith(`${slug}__`)).map(name => `features/steps/${name}`),
  ]);
  assert.deepEqual(left, [], 'got files of retired acceptance, want none');
});

When(P + '{string} is compiled as a command inside cli', { timeout: 115000 }, function (file) {
  const s = state(this);
  s.overlay = overlay(s.dir, { [path.join(CLI, DRIVER_PACKAGE, 'main.go')]: path.join(ROOT, file) });
  s.command = path.join(s.dir, 'command');
  s.build = run('go', ['build', '-overlay', s.overlay, '-o', s.command, `./${DRIVER_PACKAGE}`], CLI);
});

Then(P + 'the compilation succeeds', function () {
  assert.equal(state(this).build.status, 0, state(this).build.text);
});

Then(P + 'its import list names {string} and not {string}', { timeout: 60000 }, function (wanted, unwanted) {
  const list = run('go', ['list', '-overlay', state(this).overlay, '-f', '{{join .Imports "\\n"}}', `./${DRIVER_PACKAGE}`], CLI);
  assert.equal(list.status, 0, list.text);
  const imports = list.stdout.trim().split('\n');
  assert.deepEqual({ [wanted]: imports.includes(wanted), [unwanted]: imports.includes(unwanted) }, { [wanted]: true, [unwanted]: false },
    `imports: got ${imports.join(', ')}`);
});

When(P + 'it runs for a made-up home whose adopted version is {string} and whose executable has mode {string}', { timeout: 60000 }, function (version, mode) {
  const s = state(this);
  assert.equal(s.build.status, 0, s.build.text);
  const home = path.join(s.dir, 'home');
  const answer = action => {
    const r = run(s.command, [home, action], ROOT);
    assert.equal(r.status, 0, r.text);
    return JSON.parse(r.stdout);
  };
  const [root, compiledVersion, compiledPath, activeFile] = answer('layout');
  const executable = path.join(root, version, 'claude');
  fs.mkdirSync(path.dirname(executable), { recursive: true });
  fs.writeFileSync(path.join(root, activeFile), `${version}\n`);
  fs.writeFileSync(executable, 'never started\n');
  fs.chmodSync(executable, parseInt(mode, 8));
  s.want = { adopted: [version, executable], compiled: [compiledVersion, compiledPath] };
  assert.notEqual(compiledVersion, version, 'the adopted version must differ from the compiled one');
  s.got = answer('active');
});

Then(P + 'it answers the {word} version and its path', function (which) {
  assert.deepEqual(state(this).got, state(this).want[which]);
});

// The tests of cli/receipt_test.go, run with the given body of publishClaudeCodeReceipt or, without one,
// with cli/receipt.go as it is.
function receiptTests(dir, body) {
  const names = [...fs.readFileSync(path.join(CLI, 'receipt_test.go'), 'utf8').matchAll(/^func (Test\w+)\(\w+ \*testing\.T\)/gm)].map(m => m[1]);
  assert.ok(names.length > 0, 'cli/receipt_test.go holds no test');
  const replace = {};
  if (body) {
    const file = path.join(CLI, 'receipt.go');
    const source = fs.readFileSync(file, 'utf8');
    const declaration = /^(func publishClaudeCodeReceipt\(path string, data \[\]byte\) error \{)[^]*?^\}/m;
    assert.match(source, declaration, 'cli/receipt.go: publishClaudeCodeReceipt not found');
    replace[file] = path.join(dir, 'receipt.go');
    fs.writeFileSync(replace[file], source.replace(declaration, (_, head) => `${head}${body}\n}`));
  }
  const binary = path.join(dir, 'receipt.test');
  const build = run('go', ['test', '-c', '-vet=off', '-overlay', overlay(dir, replace), '-o', binary, '.'], CLI);
  assert.equal(build.status, 0, build.text);
  const result = run(binary, [`-test.run=^(${names.join('|')})$`, '-test.count=1', '-test.v', '-test.timeout=60s'], CLI);
  const ended = word => [...result.stdout.matchAll(new RegExp(`^--- ${word}: (Test\\w+) `, 'gm'))].map(m => m[1]);
  return { names, passed: ended('PASS'), failed: ended('FAIL'), text: result.text };
}

Given(P + 'the tests of cli\\/receipt_test.go pass with cli\\/receipt.go as it is', { timeout: 115000 }, function () {
  const { names, passed, text } = receiptTests(state(this).dir);
  assert.deepEqual([...passed].sort(), [...names].sort(), `want ${names.join(', ')} to run and pass: ${text}`);
});

When(P + 'they run with a publishClaudeCodeReceipt that, when the write fails, {}', { timeout: 115000 }, function (damage) {
  assert.ok(BROKEN[damage], `no broken version ${JSON.stringify(damage)}`);
  state(this).receipts = receiptTests(state(this).dir, BROKEN[damage]);
});

Then(P + 'at least one of them fails', function () {
  const { names, failed, text } = state(this).receipts;
  assert.ok(failed.length > 0, `none of ${names.join(', ')} notices the broken write: ${text}`);
});
