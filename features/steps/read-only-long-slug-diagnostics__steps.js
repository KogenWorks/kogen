'use strict';

const assert = require('node:assert/strict');
const { execFile, execFileSync } = require('node:child_process');
const crypto = require('node:crypto');
const fs = require('node:fs');
const http = require('node:http');
const os = require('node:os');
const path = require('node:path');
const { promisify } = require('node:util');
const { Given, When, Then, After } = require('@cucumber/cucumber');

const exec = promisify(execFile);
const prefix = 'read-only-long-slug-diagnostics: ';
const key = Symbol('read-only long slug diagnostics');
const root = path.resolve(__dirname, '../..');
const finding = 'Retained finding for First';
let built;

function write(w, file, text) {
  const dest = path.join(w.repo, file);
  fs.mkdirSync(path.dirname(dest), { recursive: true });
  fs.writeFileSync(dest, text);
}

function git(w, ...args) {
  return execFileSync('git', args, { cwd: w.repo, env: w.env, encoding: 'utf8' }).trim();
}

function tree(dir, base = dir) {
  const out = {};
  for (const entry of fs.readdirSync(dir, { withFileTypes: true })) {
    if (entry.name === '.git') continue;
    const full = path.join(dir, entry.name);
    const rel = path.relative(base, full);
    if (entry.isDirectory()) {
      out[rel + '/'] = null;
      Object.assign(out, tree(full, base));
    } else {
      out[rel] = crypto.createHash('sha256').update(fs.readFileSync(full)).digest('hex');
    }
  }
  return out;
}

function snapshot(w) {
  return {
    files: tree(w.repo),
    head: git(w, 'rev-parse', 'HEAD'),
    index: git(w, 'ls-files', '--stage'),
    status: git(w, 'status', '--porcelain', '--ignored', '--untracked-files=all'),
  };
}

async function invoke(w, args) {
  try {
    const { stdout, stderr } = await exec(w.bin, [...args, '--project', w.repo], { cwd: w.tmp, env: w.env });
    return { code: 0, out: stdout + stderr };
  } catch (e) {
    if (!Number.isInteger(e.code)) throw e;
    return { code: e.code, out: e.stdout + e.stderr };
  }
}

async function start(w) {
  w.tmp = fs.mkdtempSync(path.join(os.tmpdir(), 'kogen-long-slug-'));
  w.repo = path.join(w.tmp, 'repo');
  w.bin = path.join(w.tmp, 'install', 'bin', 'kogen');
  fs.mkdirSync(w.repo);
  fs.mkdirSync(path.dirname(w.bin), { recursive: true });
  if (!built) {
    const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'kogen-long-slug-binary-'));
    process.once('exit', () => fs.rmSync(dir, { recursive: true, force: true }));
    built = path.join(dir, 'kogen');
    execFileSync('go', ['build', '-o', built, '.'], { cwd: path.join(root, 'cli') });
  }
  fs.copyFileSync(built, w.bin);
  fs.chmodSync(w.bin, 0o755);
  const install = path.dirname(path.dirname(w.bin));
  fs.writeFileSync(path.join(install, 'node-path'), `${process.execPath}\n`);
  fs.mkdirSync(path.join(install, 'lib', 'cucumber'), { recursive: true });
  fs.symlinkSync(path.dirname(path.dirname(path.dirname(require.resolve('@cucumber/cucumber/package.json')))),
    path.join(install, 'lib', 'cucumber', 'node_modules'), 'dir');
  w.env = Object.fromEntries(Object.entries(process.env).filter(([k]) => !/^(GIT_|KOGEN_)/.test(k)));
  Object.assign(w.env, { HOME: path.join(w.tmp, 'home'), GIT_CONFIG_GLOBAL: '/dev/null', GIT_CONFIG_NOSYSTEM: '1' });
  fs.mkdirSync(w.env.HOME);
  w.requests = 0;
  w.server = http.createServer((req, res) => { w.requests++; req.resume(); res.writeHead(400).end(); });
  await new Promise(resolve => w.server.listen(0, '127.0.0.1', resolve));
  w.env.KOGEN_PROVIDER_URL = `http://127.0.0.1:${w.server.address().port}`;
  const credentials = path.join(w.env.HOME, '.kogen', 'credentials');
  fs.mkdirSync(credentials, { recursive: true });
  fs.writeFileSync(path.join(credentials, 'chatgpt.json'), JSON.stringify({ client_id: 'oaiapp_fixture', access_token: 'fake-access', refresh_token: 'fake-refresh', expires_at: Math.floor(Date.now() / 1000) + 3600 }), { mode: 0o600 });
  git(w, 'init', '-q');
  git(w, 'config', 'user.name', 'Kogen Test Owner');
  git(w, 'config', 'user.email', 'fixture@example.invalid');
  git(w, 'config', 'commit.gpgsign', 'false');
  write(w, '.gitignore', '.kogen/local/\n');
  write(w, '.kogen/project.yaml', 'version: 1\ncommands:\n  acceptance: {run: sh accept.sh, steps_dir: features/steps}\n');
  write(w, 'accept.sh', `#!/bin/sh
case "$KOGEN_ACCEPTANCE_FEATURES" in */check.feature) : > "$KOGEN_ACCEPTANCE_REPORT"; exit 0;; esac
cp "$(cat answer.txt).ndjson" "$KOGEN_ACCEPTANCE_REPORT"
[ "$(cat answer.txt)" = green ]
`);
}

function messages(status, slug) {
  const uri = `.kogen/intents/${slug}/acceptance.feature`;
  return [
    { gherkinDocument: { uri, feature: { children: [{ scenario: { id: 'ast', location: { line: 2 }, steps: [{ id: 'ast-step', location: { line: 3 }, keyword: 'Then ' }], examples: [] } }] } } },
    { pickle: { id: 'p', uri, name: 'First', astNodeIds: ['ast'], steps: [{ id: 'p-step', astNodeIds: ['ast-step'], text: 'the candidate succeeds' }] } },
    { testCase: { id: 'c', pickleId: 'p', testSteps: [{ id: 't', pickleStepId: 'p-step' }] } },
    { testCaseStarted: { id: 's', testCaseId: 'c' } },
    { testStepFinished: { testCaseStartedId: 's', testStepId: 't', testStepResult: { status, ...(status === 'FAILED' ? { message: 'AssertionError: expected a successful candidate' } : {}) } } },
    { testCaseFinished: { testCaseStartedId: 's', willBeRetried: false } },
  ].map(e => JSON.stringify(e)).join('\n') + '\n';
}

async function retainDiagnostic(w, slug) {
  const draft = `.kogen/intents/${slug}`;
  write(w, `${draft}/intent.md`, `# Fixture intent\n\nSlug: ${slug}\nModel: not applicable — nothing to model\nAcceptance:\n- .kogen/intents/${slug}/acceptance.feature\n- features/steps/fixture_steps.js\n\nThe fixture.\n\n## Decisions\n- Fixture decision. (source: request)\n\n## Tests\n- none: fixture\n\n## Feasibility\n- none\n`);
  write(w, `${draft}/acceptance.feature`, 'Feature: Fixture\n  Scenario: First\n    Then the candidate succeeds\n');
  write(w, 'features/steps/fixture_steps.js', '// fixture steps\n');
  write(w, `${draft}/controls.json`, JSON.stringify({ correct: { files: { 'answer.txt': 'green\n' } }, wrong: [] }));
  const card = await invoke(w, ['intent', 'approve', slug]);
  const hash = /^SHA-256: ([0-9a-f]{64})$/m.exec(card.out);
  assert.ok(card.code === 5 && hash, `Could not obtain the fixture's package hash: ${card.code}\n${card.out}`);
  const head = git(w, 'rev-parse', 'HEAD');
  const sha = hash[1];
  const record = `.kogen/local/shaping/${slug}`;
  write(w, `${record}/events.ndjson`, [
    { event: 'static_checks', head, tree: git(w, 'rev-parse', 'HEAD^{tree}'), sha256: sha, outcome: 'passed' },
    { event: 'contract_review', package: sha, result: 'refused', items: [{ scenario: 'First', why: finding, evidenced: true }], environment: [] },
    { event: 'session_end' },
  ].map(e => JSON.stringify(e)).join('\n') + '\n');
}

async function seed(w, kind, original, settled) {
  await start(w);
  write(w, 'answer.txt', 'red\n');
  write(w, 'red.ndjson', messages('FAILED', settled));
  write(w, 'green.ndjson', messages('PASSED', settled));
  if (kind === 'published') write(w, `features/steps/.kogen-slug-identities/${settled}`, original);
  git(w, 'add', '-A');
  git(w, 'commit', '-qm', 'Fixture project');
  if (kind === 'local') write(w, `.kogen/local/slug-identities/${settled}`, original);
  await retainDiagnostic(w, settled);
  w.before = snapshot(w);
}

Given(prefix + 'a disposable project whose {word} record maps {string} to {string} with a retained diagnostic', { timeout: -1 }, async function (kind, original, settled) {
  assert.ok(kind === 'local' || kind === 'published', `unknown record kind ${kind}`);
  await seed(this[key] = { runs: [] }, kind, original, settled);
});

Given(prefix + 'the local record also maps {string} to {string}', { timeout: -1 }, function (original, settled) {
  const w = this[key];
  write(w, `.kogen/local/slug-identities/${settled}`, original);
  w.before = snapshot(w);
});

Given(prefix + 'a disposable project with no slug records and no draft', { timeout: -1 }, async function () {
  const w = this[key] = { runs: [] };
  await start(w);
  git(w, 'add', '-A');
  git(w, 'commit', '-qm', 'Fixture project');
  w.before = snapshot(w);
});

When(prefix + 'I run {string} with the name {string}', { timeout: -1 }, async function (command, name) {
  const w = this[key];
  const args = command.split(' ').map(a => (a === '<slug>' ? name : a));
  w.runs.push({ args, name, ...(await invoke(w, args)) });
});

function run(w, n) {
  const r = w.runs[n - 1];
  assert.ok(r, `run ${n} was not made`);
  return r;
}

function described(r) {
  return `kogen ${r.args.join(' ')} exited ${r.code}:\n${r.out}`;
}

// The announcement of a settled name is the only difference between the spellings.
function normalized(r) {
  const text = r.out.split('\n').filter(l => !l.startsWith('slug ')).join('\n');
  return text.trimStart().startsWith('{') ? JSON.parse(text) : text;
}

Then(prefix + 'runs {int} and {int} are equivalent and exit with {int}', { timeout: -1 }, function (a, b, code) {
  const w = this[key];
  assert.equal(run(w, a).code, code, described(run(w, a)));
  assert.equal(run(w, b).code, code, described(run(w, b)));
  assert.deepEqual(normalized(run(w, a)), normalized(run(w, b)), `${described(run(w, a))}\n${described(run(w, b))}`);
});

Then(prefix + 'run {int} is a blocked preflight result for the slug {string}', { timeout: -1 }, function (n, slug) {
  const r = run(this[key], n);
  assert.equal(r.code, 1, described(r));
  const result = JSON.parse(r.out);
  assert.equal(result.kind, 'preflight', described(r));
  assert.equal(result.error, null, described(r));
  assert.equal(result.data.slug, slug, described(r));
  assert.equal(result.data.ready, false, described(r));
});

Then(prefix + 'run {int} is a blocked preflight result for a valid slug other than {string}', { timeout: -1 }, function (n, original) {
  const r = run(this[key], n);
  assert.equal(r.code, 1, described(r));
  const result = JSON.parse(r.out);
  assert.equal(result.error, null, described(r));
  assert.ok(result.data.blockers.some(b => b.reason === 'invalid_package'), described(r));
  assert.ok(result.data.slug.length <= 48 && /^[a-z0-9]+(-[a-z0-9]+)*$/.test(result.data.slug), described(r));
  assert.notEqual(result.data.slug, original, described(r));
});

Then(prefix + 'run {int} reports the retained finding', { timeout: -1 }, function (n) {
  const r = run(this[key], n);
  assert.equal(r.code, 3, described(r));
  assert.ok(r.out.includes('intent/recheck_unavailable:'), described(r));
  assert.ok(r.out.includes(`evidence: ${finding}`), described(r));
});

Then(prefix + 'run {int} reports no retained finding because no diagnostic is retained for that name', { timeout: -1 }, function (n) {
  const r = run(this[key], n);
  assert.equal(r.code, 3, described(r));
  assert.ok(r.out.includes('intent/recheck_unavailable:'), described(r));
  assert.ok(!r.out.includes(finding), described(r));
});

Then(prefix + 'run {int} is refused as a malformed preflight name with exit 2', { timeout: -1 }, function (n) {
  const r = run(this[key], n);
  assert.equal(r.code, 2, described(r));
  const result = JSON.parse(r.out);
  assert.equal(result.error.reason, 'invalid_argument', described(r));
  assert.equal(result.data, null, described(r));
});

Then(prefix + 'run {int} is refused as an invalid slug with exit 2', { timeout: -1 }, function (n) {
  const r = run(this[key], n);
  assert.equal(r.code, 2, described(r));
  assert.ok(r.out.startsWith('intent/invalid_slug: Invalid slug:'), described(r));
});

Then(prefix + 'the project files, Git state and local records are unchanged and no provider was asked', { timeout: -1 }, function () {
  const w = this[key];
  assert.deepEqual(snapshot(w), w.before, 'the project changed during the diagnostics');
  assert.equal(fs.existsSync(path.join(w.repo, '.kogen', 'local', 'slug-identities')), w.before.files['.kogen/local/slug-identities/'] === null, 'slug-identities presence changed');
  assert.equal(w.requests, 0, 'a provider was asked');
});

After({ tags: '@read-only-long-slug-diagnostics', timeout: -1 }, async function () {
  const w = this[key];
  if (!w) return;
  if (w.server?.listening) await new Promise((resolve, reject) => w.server.close(e => e ? reject(e) : resolve()));
  if (w.tmp) fs.rmSync(w.tmp, { recursive: true, force: true });
});
