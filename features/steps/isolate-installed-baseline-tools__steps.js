'use strict';

const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { spawn } = require('node:child_process');

const slug = 'isolate-installed-baseline-tools';
const root = path.resolve(__dirname, '../..');
const cli = path.join(root, 'cli');
const fixturePath = path.join(cli, 'buildprogram/baseline_installed_test.go');
const driverPath = path.join(cli, 'buildprogram/isolate_installed_baseline_tools_driver_test.go');
const originalPath = path.join(__dirname, `${slug}__driver/original_baseline_installed_test.go.txt`);
const sharedHelpers = ['cli/buildprogram/helper_test.go', 'cli/buildprogram/k_reviewretry_cli_test.go'];
const driverSource = `package buildprogram

import (
	"os"
	"testing"
)

func TestIsolateInstalledBaselineToolsDriver(t *testing.T) {
	before := os.Getenv("PATH")
	baselineInstalledFrom(t, os.Getenv("ISOLATE_INSTALLED_BASELINE_ARCHIVE"))
	if after := os.Getenv("PATH"); after != before {
		t.Fatalf("the process PATH changed from %q to %q", before, after)
	}
}
`;
const scratch = [];

process.on('exit', () => {
  for (const dir of scratch) fs.rmSync(dir, { recursive: true, force: true });
});

function run(file, args, { cwd, env }) {
  return new Promise((resolve, reject) => {
    const child = spawn(file, args, { cwd, env });
    let out = '';
    child.stdout.on('data', chunk => { out += chunk; });
    child.stderr.on('data', chunk => { out += chunk; });
    child.on('error', reject);
    child.on('close', code => resolve({ code, out }));
  });
}

function findOnPath(name) {
  for (const dir of process.env.PATH.split(path.delimiter)) {
    const candidate = path.join(dir, name);
    if (dir && fs.existsSync(candidate) && fs.statSync(candidate).isFile()) return candidate;
  }
  throw new Error(`${name} is not on PATH`);
}

function archive() {
  if (process.env.KOGEN_ARCHIVE) return path.resolve(process.env.KOGEN_ARCHIVE);
  const dist = path.join(root, 'dist');
  const found = (fs.existsSync(dist) ? fs.readdirSync(dist) : []).filter(name => /^kogen-.+\.tar\.gz$/.test(name))
    .map(name => path.join(dist, name)).sort((a, b) => fs.statSync(b).mtimeMs - fs.statSync(a).mtimeMs);
  assert.ok(found.length, `no release archive in ${dist}; the configured setup packages one with sh packaging/package.sh`);
  return found[0];
}

function makeProbe() {
  const work = fs.realpathSync(fs.mkdtempSync(path.join(os.tmpdir(), `${slug}-`)));
  scratch.push(work);
  const dir = path.join(work, 'probe');
  fs.mkdirSync(dir);
  const log = path.join(work, 'calls.log');
  fs.writeFileSync(log, '');
  const git = findOnPath('git');
  const script = `#!/bin/sh\necho called >> '${log}'\nif [ "$('${git}' symbolic-ref --short HEAD 2>/dev/null)" = trial-two ]; then echo "Mix 2"; else echo "Mix 1"; fi\n`;
  fs.writeFileSync(path.join(dir, 'mix'), script);
  fs.chmodSync(path.join(dir, 'mix'), 0o755);
  return { work, dir, log };
}

async function runFixture(probe, body) {
  const driver = path.join(probe.work, 'driver_test.go');
  fs.writeFileSync(driver, driverSource);
  const replace = { [driverPath]: driver };
  if (body !== undefined) {
    const fixture = path.join(probe.work, 'baseline_installed_test.go');
    fs.writeFileSync(fixture, body);
    replace[fixturePath] = fixture;
  }
  const manifest = path.join(probe.work, 'overlay.json');
  fs.writeFileSync(manifest, JSON.stringify({ Replace: replace }));
  const env = { ...process.env, PATH: `${probe.dir}${path.delimiter}${process.env.PATH}`, ISOLATE_INSTALLED_BASELINE_ARCHIVE: archive() };
  const result = await run('go', ['test', '-count=1', '-overlay', manifest, '-run', '^TestIsolateInstalledBaselineToolsDriver$', './buildprogram'], { cwd: cli, env });
  const calls = fs.readFileSync(probe.log, 'utf8').split('\n').filter(Boolean).length;
  return { ...result, calls, passed: result.code === 0 && /^ok\s+kogen\/buildprogram\s/m.test(result.out) };
}

if (require.main === module) {
  const mode = process.argv[2];
  assert.ok(mode === 'good' || mode === 'bad', 'expected observer control mode good or bad');
  const controls = require(path.join(root, '.kogen/intents', slug, 'controls.json'));
  const body = (mode === 'good' ? controls.correct : controls.wrong[0]).files['cli/buildprogram/baseline_installed_test.go'];
  assert.equal(typeof body, 'string');
  runFixture(makeProbe(), body).then(result => {
    console.log(result.passed ? 'The shimmed fixture passed.' : 'The shimmed fixture failed at the second-run reuse assertion.');
    process.exitCode = result.passed ? 0 : 1;
  });
} else {
  const { Given, When, Then } = require('@cucumber/cucumber');

  Given(`${slug}: a Mix probe printing Mix 2 on branch trial-two and Mix 1 elsewhere is first on PATH`, { timeout: -1 }, function () {
    this.probe = makeProbe();
  });

  When(`${slug}: the installed baseline fixture runs from the repository tests`, { timeout: -1 }, async function () {
    this.result = await runFixture(this.probe);
  });

  When(`${slug}: the original installed baseline fixture runs from its recorded copy`, { timeout: -1 }, async function () {
    this.result = await runFixture(this.probe, fs.readFileSync(originalPath, 'utf8'));
  });

  Then(`${slug}: the fixture passes and the Mix probe was never called`, { timeout: -1 }, function () {
    assert.ok(this.result.passed, `the installed baseline fixture failed (go test exit ${this.result.code}):\n${this.result.out}`);
    assert.equal(this.result.calls, 0, `the Mix probe was called ${this.result.calls} time(s) by the installed baseline fixture`);
  });

  Then(`${slug}: the fixture fails at its second-run reuse assertion and the Mix probe was called`, { timeout: -1 }, function () {
    assert.ok(!this.result.passed, `the original fixture passed under the changing Mix probe:\n${this.result.out}`);
    assert.match(this.result.out, /baseline_installed_test\.go:97: second events:/, `the original fixture did not fail at its second-run assertion:\n${this.result.out}`);
    assert.ok(this.result.calls > 0, 'the Mix probe was never called by the original fixture');
  });

  When(`${slug}: the tests of the buildprogram package are listed`, { timeout: -1 }, async function () {
    this.result = await run('go', ['test', '-list', '^TestBaseline(PackagingIsolation|PerBaseInstalled)$', './buildprogram'], { cwd: cli, env: process.env });
  });

  Then(`${slug}: TestBaselinePackagingIsolation and TestBaselinePerBaseInstalled are both listed`, { timeout: -1 }, function () {
    assert.equal(this.result.code, 0, `go test -list failed:\n${this.result.out}`);
    const names = this.result.out.split('\n').filter(line => line.startsWith('Test')).sort();
    assert.deepEqual(names, ['TestBaselinePackagingIsolation', 'TestBaselinePerBaseInstalled'], this.result.out);
  });

  Then(`${slug}: the candidate fixture keeps every original assertion line`, { timeout: -1 }, function () {
    const original = fs.readFileSync(originalPath, 'utf8');
    const region = original.slice(original.indexOf('func baselineInstalledFrom'), original.indexOf('func fmtBranch'));
    const wanted = region.split('\n').map(line => line.trim())
      .filter(line => /Fatal|baselineCommands|eventsNamed|hits|firstLog|code != |hash ==/.test(line) && !line.includes('e.cli('));
    assert.ok(wanted.length > 10, 'the recorded original has too few assertion lines');
    const candidate = new Set(fs.readFileSync(fixturePath, 'utf8').split('\n').map(line => line.trim()));
    const missing = wanted.filter(line => !candidate.has(line));
    assert.deepEqual(missing, [], `assertion lines of the original fixture are missing from ${fixturePath}`);
  });

  Then(`${slug}: only test files of the buildprogram package outside its shared helpers differ from HEAD`, { timeout: -1 }, async function () {
    const git = (...args) => run('git', args, { cwd: root, env: process.env });
    const changed = await git('diff', '--name-only', 'HEAD');
    const added = await git('ls-files', '--others', '--exclude-standard');
    assert.equal(changed.code, 0, changed.out);
    assert.equal(added.code, 0, added.out);
    const paths = `${changed.out}\n${added.out}`.split('\n').filter(Boolean);
    const allowed = file => file.startsWith('.kogen/') || file.startsWith(`features/steps/${slug}__`)
      || (/^cli\/buildprogram\/[^/]+_test\.go$/.test(file) && !sharedHelpers.includes(file));
    assert.deepEqual(paths.filter(file => !allowed(file)), [], 'files outside the allowed test-only scope differ from HEAD');
  });
}
