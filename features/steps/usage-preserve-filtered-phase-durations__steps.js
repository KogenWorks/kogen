'use strict';
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { spawnSync } = require('node:child_process');
const { Given, When, Then, AfterAll } = require('@cucumber/cucumber');

const ROOT = path.resolve(__dirname, '../..');
const P = 'usage-preserve-filtered-phase-durations';
const NO_TIMEOUT = { timeout: -1 };
const temporary = [];
const scratch = prefix => { const d = fs.realpathSync(fs.mkdtempSync(path.join(os.tmpdir(), `${prefix}-`))); temporary.push(d); return d; };
AfterAll(NO_TIMEOUT, () => { for (const d of temporary) fs.rmSync(d, { recursive: true, force: true }); });

let built;
const binary = () => {
  if (!built) {
    built = path.join(scratch('kogen-usage-phase-bin'), 'kogen');
    const env = { ...process.env, GOFLAGS: '-buildvcs=false', GOPROXY: 'off', GOTOOLCHAIN: 'local', GOWORK: 'off' };
    const r = spawnSync('go', ['build', '-o', built, '.'], { cwd: path.join(ROOT, 'cli'), env, encoding: 'utf8' });
    assert.equal(r.status, 0, `go build of the kogen CLI failed (${r.status}): ${r.stdout}${r.stderr}${r.error || ''}`);
  }
  return built;
};
const lines = events => events.map(e => JSON.stringify(e)).join('\n') + '\n';
const runDir = (w, run) => {
  const d = path.join(w.project, '.kogen/local/runs', run);
  fs.mkdirSync(d, { recursive: true });
  return d;
};

Given(`${P}: the kogen CLI built from the current sources`, NO_TIMEOUT, function () {
  const base = scratch('kogen-usage-phase-base');
  const home = path.join(base, 'home');
  fs.mkdirSync(home);
  fs.writeFileSync(path.join(home, '.gitconfig'), '');
  const project = path.join(base, 'project');
  fs.mkdirSync(path.join(project, '.kogen'), { recursive: true });
  fs.writeFileSync(path.join(project, '.kogen/project.yaml'), 'fixture\n');
  const env = { PATH: process.env.PATH, HOME: home, GIT_CONFIG_GLOBAL: path.join(home, '.gitconfig'), GIT_CONFIG_NOSYSTEM: '1', GIT_CEILING_DIRECTORIES: base };
  assert.equal(spawnSync('git', ['init', '-q', project], { env }).status, 0, 'git init failed');
  this.k = { bin: binary(), project: fs.realpathSync(project), env, slugs: {}, durations: {}, requests: {}, answers: {} };
});

Given(`${P}: these measured phase intervals were recorded`, NO_TIMEOUT, function (table) {
  const w = this.k;
  for (const r of table.hashes()) {
    w.slugs[r.run] = r.slug;
    (w.durations[r.run] ||= []).push({ event: 'phase_duration', phase: r.phase, timestamp: '2026-11-20T10:00:00Z', wall_ms: Number(r.wall_ms) });
  }
});

Given(`${P}: these requests were recorded`, NO_TIMEOUT, function (table) {
  const w = this.k;
  for (const r of table.hashes()) {
    const usage = { input: Number(r.input), cached: 0, write: 0, write_30m: 0, write_12h: 0, output: 10, reasoning: 0 };
    (w.requests[r.run] ||= []).push({ event: 'request', at: '2026-11-20T10:00:01Z', phase: r.phase, role: r.role, model: r.model, wall_ms: Number(r.response_wall_ms), usage });
  }
  for (const run of new Set([...Object.keys(w.slugs), ...Object.keys(w.requests)])) {
    const d = runDir(w, run);
    fs.writeFileSync(path.join(d, 'result.json'), JSON.stringify({ slug: w.slugs[run], build: run }));
    fs.writeFileSync(path.join(d, 'log.jsonl'), lines([...(w.durations[run] || []), ...(w.requests[run] || [])]));
  }
});

When(`${P}: I run kogen intent usage with the arguments {string}`, NO_TIMEOUT, function (args) {
  const w = this.k;
  const argv = ['intent', 'usage', '--json', '--project', w.project, ...(args === '' ? [] : args.split(' '))];
  const r = spawnSync(w.bin, argv, { cwd: w.project, env: w.env, encoding: 'utf8' });
  assert.equal(r.status, 0, `kogen ${args} exited ${r.status}: ${r.stdout}${r.stderr}${r.error || ''}`);
  w.answers[args] = JSON.parse(r.stdout).data;
});

const answer = (w, args) => {
  const data = w.answers[args];
  assert.ok(data, `no answer was recorded for the arguments "${args}"`);
  return data;
};
const keyText = key => Object.entries(key).map(([k, v]) => `${k}=${v}`).join(',');
const group = (data, spec) => {
  const found = data.groups.filter(g => keyText(g.key) === spec);
  assert.equal(found.length, 1, `expected exactly one group ${spec}; groups were ${data.groups.map(g => keyText(g.key)).join(' ')}`);
  return found[0];
};
const wall = value => (value === 'null' ? null : Number(value));
const checkAggregate = (what, a, requests, input, phaseWall) => {
  assert.equal(a.requests, requests, `${what}: requests`);
  assert.equal(a.known_input, input, `${what}: known_input`);
  assert.equal(a.phase_wall_ms, wall(phaseWall), `${what}: phase_wall_ms`);
};

Then(`${P}: the answer for {string} has exactly the groups {string}`, NO_TIMEOUT, function (args, specs) {
  const found = answer(this.k, args).groups.map(g => keyText(g.key)).sort();
  assert.deepEqual(found, specs.split(' ').sort(), `groups for "${args}"`);
});
Then(`${P}: the answer for {string} has the group {string} with {int} requests, {int} input tokens and phase_wall_ms {string}`, NO_TIMEOUT, function (args, spec, requests, input, phaseWall) {
  checkAggregate(`"${args}" group ${spec}`, group(answer(this.k, args), spec), requests, input, phaseWall);
});
Then(`${P}: the answer for {string} has totals of {int} requests, {int} input tokens and phase_wall_ms {string}`, NO_TIMEOUT, function (args, requests, input, phaseWall) {
  checkAggregate(`"${args}" totals`, answer(this.k, args).totals, requests, input, phaseWall);
});
Then(`${P}: every group in the answer for {string} has phase_wall_ms null`, NO_TIMEOUT, function (args) {
  const data = answer(this.k, args);
  assert.ok(data.groups.length > 0, `"${args}" has no groups`);
  for (const g of data.groups) assert.equal(g.phase_wall_ms, null, `"${args}" group ${keyText(g.key)}: phase_wall_ms`);
});
Then(`${P}: the answer for {string} has the same response fields as the answer for {string}`, NO_TIMEOUT, function (filtered, unfiltered) {
  const a = answer(this.k, filtered);
  const b = answer(this.k, unfiltered);
  assert.deepEqual(Object.keys(a).sort(), Object.keys(b).sort(), 'data fields');
  assert.deepEqual(Object.keys(a.totals).sort(), Object.keys(b.totals).sort(), 'totals fields');
  assert.ok(a.groups.length > 0 && b.groups.length > 0, 'no groups');
  assert.deepEqual(Object.keys(a.groups[0]).sort(), Object.keys(b.groups[0]).sort(), 'group fields');
});
