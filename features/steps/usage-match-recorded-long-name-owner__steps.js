'use strict';
const assert = require('node:assert/strict');
const crypto = require('node:crypto');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { spawnSync } = require('node:child_process');
const { Given, When, Then, AfterAll } = require('@cucumber/cucumber');

const ROOT = path.resolve(__dirname, '../..');
const P = 'usage-match-recorded-long-name-owner';
const NO_TIMEOUT = { timeout: -1 };
const temporary = [];
const scratch = prefix => { const d = fs.realpathSync(fs.mkdtempSync(path.join(os.tmpdir(), `${prefix}-`))); temporary.push(d); return d; };
AfterAll(NO_TIMEOUT, () => { for (const d of temporary) fs.rmSync(d, { recursive: true, force: true }); });

let built;
const binary = () => {
  if (!built) {
    built = path.join(scratch('kogen-usage-owner-bin'), 'kogen');
    const env = { ...process.env, GOFLAGS: '-buildvcs=false', GOPROXY: 'off', GOTOOLCHAIN: 'local', GOWORK: 'off' };
    const r = spawnSync('go', ['build', '-o', built, '.'], { cwd: path.join(ROOT, 'cli'), env, encoding: 'utf8' });
    assert.equal(r.status, 0, `go build of the kogen CLI failed (${r.status}): ${r.stdout}${r.stderr}${r.error || ''}`);
  }
  return built;
};

const tree = (dir, base = dir) => {
  const out = {};
  for (const entry of fs.readdirSync(dir, { withFileTypes: true })) {
    if (entry.name === '.git') continue;
    const full = path.join(dir, entry.name);
    const rel = path.relative(base, full);
    if (entry.isDirectory()) {
      out[`${rel}/`] = null;
      Object.assign(out, tree(full, base));
    } else {
      out[rel] = crypto.createHash('sha256').update(fs.readFileSync(full)).digest('hex');
    }
  }
  return out;
};
const identityDirectory = { published: 'features/steps/.kogen-slug-identities', local: '.kogen/local/slug-identities' };
const query = (w, number) => {
  const q = w.queries[number - 1];
  assert.ok(q, `query ${number} was not run; ${w.queries.length} queries ran`);
  return q;
};

Given(`${P}: a disposable Kogen project`, NO_TIMEOUT, function () {
  const base = scratch('kogen-usage-owner');
  const home = path.join(base, 'home');
  fs.mkdirSync(home);
  fs.writeFileSync(path.join(home, '.gitconfig'), '');
  const project = path.join(base, 'project');
  fs.mkdirSync(path.join(project, '.kogen'), { recursive: true });
  fs.writeFileSync(path.join(project, '.kogen/project.yaml'), 'fixture\n');
  const elsewhere = path.join(base, 'elsewhere');
  fs.mkdirSync(elsewhere);
  const env = { PATH: process.env.PATH, HOME: home, GIT_CONFIG_GLOBAL: path.join(home, '.gitconfig'), GIT_CONFIG_NOSYSTEM: '1', GIT_CEILING_DIRECTORIES: base };
  assert.equal(spawnSync('git', ['init', '-q', project], { env }).status, 0, 'git init failed');
  this.k = { bin: binary(), project: fs.realpathSync(project), elsewhere: fs.realpathSync(elsewhere), env, queries: [], recorded: null };
});

Given(`${P}: run {string} recorded under the slug {string} has a completed Build provider_call with {int} input tokens`, NO_TIMEOUT, function (run, slug, input) {
  const dir = path.join(this.k.project, '.kogen/local/runs', run);
  fs.mkdirSync(dir, { recursive: true });
  fs.writeFileSync(path.join(dir, 'result.json'), JSON.stringify({ slug }));
  const call = { event: 'provider_call', role: 'build', phase: 'build', status: 'completed', at: '2026-11-20T10:00:01Z', model: 'fixture-model', wall_ms: 5, usage: { input, cached: 0, output: 2 } };
  fs.writeFileSync(path.join(dir, 'log.jsonl'), `${JSON.stringify(call)}\n`);
});

Given(`${P}: a {word} identity file named {string} contains the original spelling {string}`, NO_TIMEOUT, function (kind, settled, original) {
  assert.ok(identityDirectory[kind], `unknown identity kind ${kind}`);
  const dir = path.join(this.k.project, identityDirectory[kind]);
  fs.mkdirSync(dir, { recursive: true });
  fs.writeFileSync(path.join(dir, settled), original);
});

When(`${P}: the project files are recorded`, NO_TIMEOUT, function () {
  this.k.recorded = tree(this.k.project);
});

When(`${P}: I add a local identity file named {string} containing the original spelling {string}`, NO_TIMEOUT, function (settled, original) {
  const dir = path.join(this.k.project, identityDirectory.local);
  fs.mkdirSync(dir, { recursive: true });
  fs.writeFileSync(path.join(dir, settled), original);
});

When(`${P}: I query usage for the slug {string} with --project from an unrelated directory`, NO_TIMEOUT, function (slug) {
  const w = this.k;
  const r = spawnSync(w.bin, ['intent', 'usage', '--json', '--project', w.project, '--slug', slug], { cwd: w.elsewhere, env: w.env, encoding: 'utf8' });
  assert.equal(r.status, 0, `usage for slug ${slug} exited ${r.status}: ${r.stdout}${r.stderr}${r.error || ''}`);
  w.queries.push({ slug, data: JSON.parse(r.stdout).data });
});

Then(`${P}: query {int} selected {int} request with {int} input tokens`, NO_TIMEOUT, function (number, requests, input) {
  const { slug, data } = query(this.k, number);
  assert.equal(data.requests.length, requests, `query ${number} (${slug}): selected rows`);
  assert.equal(data.totals.requests, requests, `query ${number} (${slug}): totals.requests`);
  assert.equal(data.totals.known_input, input, `query ${number} (${slug}): totals.known_input`);
});

Then(`${P}: query {int} selected no requests`, NO_TIMEOUT, function (number) {
  const { slug, data } = query(this.k, number);
  assert.equal(data.requests.length, 0, `query ${number} (${slug}): selected rows`);
  assert.equal(data.totals.requests, 0, `query ${number} (${slug}): totals.requests`);
  assert.deepEqual(data.groups, [], `query ${number} (${slug}): groups`);
});

Then(`${P}: queries {int} and {int} selected identical records, totals and groups`, NO_TIMEOUT, function (a, b) {
  const first = query(this.k, a);
  const second = query(this.k, b);
  assert.ok(first.data.requests.length > 0, `query ${a} (${first.slug}) selected no records`);
  assert.deepEqual(first.data.requests, second.data.requests, `records of queries ${a} and ${b}`);
  assert.deepEqual(first.data.totals, second.data.totals, `totals of queries ${a} and ${b}`);
  assert.deepEqual(first.data.groups, second.data.groups, `groups of queries ${a} and ${b}`);
});

Then(`${P}: the scope of query {int} filters on the slug {string}`, NO_TIMEOUT, function (number, slug) {
  const q = query(this.k, number);
  assert.equal(q.data.scope.filters.slug, slug, `query ${number} (${q.slug}): scope.filters.slug`);
});

Then(`${P}: the project files are unchanged since they were recorded`, NO_TIMEOUT, function () {
  const w = this.k;
  assert.ok(w.recorded, 'the project files were never recorded');
  assert.deepEqual(tree(w.project), w.recorded, 'usage changed the project files');
});
