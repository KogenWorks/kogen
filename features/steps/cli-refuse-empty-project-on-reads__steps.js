'use strict';
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { spawnSync } = require('node:child_process');
const { Given, When, Then, AfterAll } = require('@cucumber/cucumber');

const ROOT = path.resolve(__dirname, '../..');
const P = 'cli-refuse-empty-project-on-reads';
const NO_TIMEOUT = { timeout: -1 };
const temporary = [];
const scratch = prefix => { const d = fs.realpathSync(fs.mkdtempSync(path.join(os.tmpdir(), `${prefix}-`))); temporary.push(d); return d; };
AfterAll(NO_TIMEOUT, () => { for (const d of temporary) fs.rmSync(d, { recursive: true, force: true }); });

let built;
const binary = () => {
  if (!built) {
    built = path.join(scratch('kogen-empty-project-bin'), 'kogen');
    const env = { ...process.env, GOFLAGS: '-buildvcs=false', GOPROXY: 'off', GOTOOLCHAIN: 'local', GOWORK: 'off' };
    const r = spawnSync('go', ['build', '-o', built, '.'], { cwd: path.join(ROOT, 'cli'), env, encoding: 'utf8' });
    assert.equal(r.status, 0, `go build of the kogen CLI failed (${r.status}): ${r.stdout}${r.stderr}${r.error || ''}`);
  }
  return built;
};
const fill = (w, s) => { let t = s; for (const [k, v] of Object.entries(w.dirs)) t = t.replaceAll(`<${k}>`, v); return t; };
const words = line => line.split(' ').map(x => (x === "''" ? '' : x));

Given(`${P}: the kogen CLI built from the current sources`, NO_TIMEOUT, function () {
  const base = scratch('kogen-empty-project-base');
  const home = path.join(base, 'home');
  fs.mkdirSync(home);
  fs.writeFileSync(path.join(home, '.gitconfig'), '');
  const work = path.join(base, 'work');
  fs.mkdirSync(work);
  this.k = { bin: binary(), base: work, dirs: {}, results: [], env: { PATH: process.env.PATH, HOME: home, GIT_CONFIG_GLOBAL: path.join(home, '.gitconfig'), GIT_CONFIG_NOSYSTEM: '1', GIT_CEILING_DIRECTORIES: work } };
});
Given(`${P}: a Kogen project folder {string}`, NO_TIMEOUT, function (name) {
  const d = path.join(this.k.base, name);
  fs.mkdirSync(path.join(d, '.kogen'), { recursive: true });
  fs.writeFileSync(path.join(d, '.kogen/project.yaml'), 'fixture\n');
  assert.equal(spawnSync('git', ['init', '-q', d], { env: this.k.env }).status, 0, 'git init failed');
  this.k.dirs[name] = d;
});
Given(`${P}: no folder {string}`, NO_TIMEOUT, function (name) {
  const d = path.join(this.k.base, name);
  assert.ok(!fs.existsSync(d), `${d} exists`);
  this.k.dirs[name] = d;
});
When(`${P}: I run each of these kogen commands from the folder {string}`, NO_TIMEOUT, function (name, table) {
  const w = this.k;
  w.results = table.raw().map(([line]) => {
    const r = spawnSync(w.bin, words(fill(w, line)), { cwd: w.dirs[name], env: w.env, encoding: 'utf8' });
    return { line, code: r.status, stdout: r.stdout, stderr: r.stderr };
  });
});
const eachRun = (w, check) => {
  assert.ok(w.results.length > 0, 'no command ran');
  const problems = [];
  for (const r of w.results) {
    try { check(r); } catch (e) { problems.push(`kogen ${r.line}: ${e.message}; exit ${r.code}; stdout ${JSON.stringify(r.stdout)}; stderr ${JSON.stringify(r.stderr)}`); }
  }
  assert.equal(problems.length, 0, `${problems.length} of ${w.results.length} commands failed:\n${problems.join('\n')}`);
};
Then(`${P}: every run exits 2 with the invalid_argument error that names {string} and carries no checkout or project data`, NO_TIMEOUT, function (option) {
  const w = this.k;
  eachRun(w, r => {
    assert.equal(r.code, 2, 'exit code');
    assert.ok(r.stdout.endsWith('\n') && r.stdout.indexOf('\n') === r.stdout.length - 1, 'not exactly one JSON line');
    const doc = JSON.parse(r.stdout);
    assert.equal(doc.checkout, null, 'checkout');
    assert.equal(doc.data, null, 'data');
    assert.equal(doc.error.reason, 'invalid_argument', 'reason');
    assert.ok(doc.error.detail.includes(option), `detail does not name ${option}`);
    for (const d of Object.values(w.dirs)) assert.ok(!r.stdout.includes(d), `output names ${d}`);
  });
});
Then(`${P}: every run selects the folder {string} and not the folder {string}`, NO_TIMEOUT, function (chosen, other) {
  const w = this.k;
  eachRun(w, r => {
    assert.notEqual(r.code, 2, 'exit code');
    assert.ok(r.stdout.includes(w.dirs[chosen]), `output does not name ${w.dirs[chosen]}`);
    assert.ok(!r.stdout.includes(w.dirs[other]), `output names ${w.dirs[other]}`);
  });
});
Then(`${P}: every run exits 3 with the project_unavailable error and no checkout`, NO_TIMEOUT, function () {
  eachRun(this.k, r => {
    assert.equal(r.code, 3, 'exit code');
    const doc = JSON.parse(r.stdout);
    assert.equal(doc.checkout, null, 'checkout');
    assert.equal(doc.error.reason, 'project_unavailable', 'reason');
  });
});
