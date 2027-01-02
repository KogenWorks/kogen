const assert = require('node:assert/strict');
const crypto = require('node:crypto');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { spawn } = require('node:child_process');
const { Given, When, Then, After } = require('@cucumber/cucumber');

const repository = path.resolve(__dirname, '../..');
const key = 'review-scenarios-fit-both-kogen-builds';
const prefix = `${key}: `;
const limit = { timeout: 180000 };

function environment(extra) {
  const env = { ...process.env, ...extra };
  for (const name of ['NODE_PATH', 'KOGEN_ACCEPTANCE_FEATURES', 'KOGEN_ACCEPTANCE_REPORT', 'KOGEN_CUCUMBER', 'KOGEN_NODE', 'KOGEN_QUINT']) delete env[name];
  env.PATH = [path.dirname(process.execPath), env.PATH].join(path.delimiter);
  return env;
}

function run(file, args, cwd, extra = {}) {
  return new Promise((resolve, reject) => {
    const child = spawn(file, args, { cwd, env: environment(extra), stdio: ['ignore', 'pipe', 'pipe'] });
    let stdout = '';
    let output = '';
    child.stdout.on('data', chunk => { stdout += chunk; output += chunk; });
    child.stderr.on('data', chunk => { output += chunk; });
    child.once('error', reject);
    child.once('close', status => resolve({ status, stdout, output }));
  });
}

// Stack frames of the inner run would read as the place where this step's own assertion failed.
function tail(output) {
  return output.split('\n').filter(line => !/^\s*at /.test(line)).join('\n').replace(/ # \S+:\d+$/gm, '').slice(-6000);
}

async function succeed(file, args, cwd, extra) {
  const result = await run(file, args, cwd, extra);
  assert.equal(result.status, 0, `${file} ${args.join(' ')} in ${cwd}:\n${tail(result.output)}`);
  return result;
}

Given(`${prefix}a scratch copy of Kogen with its component versions`, limit, function () {
  const base = fs.realpathSync(fs.mkdtempSync(path.join(os.tmpdir(), 'review-fit-')));
  const project = path.join(base, 'kogen');
  this[key] = { base, project };
  const skipped = new Set(['.git', '.kogen', 'dist', 'node_modules']);
  fs.cpSync(repository, project, { recursive: true, filter: source => !skipped.has(path.basename(source)) });
  const modules = path.join(repository, 'test/acceptance/node_modules');
  assert.ok(fs.existsSync(modules), `the acceptance dependencies are not installed: ${modules}`);
  fs.symlinkSync(modules, path.join(project, 'test/acceptance/node_modules'));
});

Given(`${prefix}the scratch copy takes kogen-build {string}`, limit, async function (revision) {
  const cli = path.join(this[key].project, 'cli');
  const go = { GOPRIVATE: 'github.com/KogenAI/*', GOFLAGS: '-mod=mod' };
  const found = await succeed('go', ['mod', 'download', '-json', `github.com/KogenAI/kogen-build@${revision}`], cli, go);
  const { Version } = JSON.parse(found.stdout);
  await succeed('go', ['get', `github.com/KogenAI/kogen-build@${Version}`], cli, go);
  assert.ok(fs.readFileSync(path.join(cli, 'go.mod'), 'utf8').includes(`github.com/KogenAI/kogen-build ${Version}`), `the scratch copy did not take kogen-build ${Version}`);
});

When(`${prefix}the scratch copy is packaged`, limit, async function () {
  const result = await succeed('sh', ['packaging/package.sh'], this[key].project);
  this[key].archive = result.stdout.trim().split('\n').at(-1);
});

Then(`${prefix}these scenarios pass in the scratch copy:`, limit, async function (table) {
  const rows = table.hashes();
  const names = rows.map(row => row.scenario);
  const features = [...new Set(rows.map(row => `../../${row.feature}`))];
  const escaped = names.map(name => name.replace(/[.*+?^${}()|[\]\\]/g, '\\$&'));
  const result = await run(process.execPath, [
    'node_modules/@cucumber/cucumber/bin/cucumber.js', '--strict', '--parallel', String(names.length),
    '--require', 'steps/*.js', '--require', 'support/*.js', '--format', 'summary',
    '--name', `^(${escaped.join('|')})$`, ...features,
  ], path.join(this[key].project, 'test/acceptance'), { KOGEN_ARCHIVE: this[key].archive });
  const detail = `${names.join('; ')}\n${tail(result.output)}`;
  assert.equal(result.status, 0, detail);
  assert.match(result.output, new RegExp(`^${names.length} scenarios \\(${names.length} passed\\)$`, 'm'), detail);
});

Then(`${prefix}the configured check {string} runs {string}`, function (name, command) {
  const lines = fs.readFileSync(path.join(repository, '.kogen/project.yaml'), 'utf8').split('\n').map(line => line.trim());
  const at = lines.indexOf(`- name: ${name}`);
  assert.ok(at >= 0, `.kogen/project.yaml configures no check ${name}`);
  assert.equal(lines[at + 1], `run: '${command}'`, `the configured check ${name} does not run ${command}`);
});

Then(`${prefix}the file {string} has SHA-256 {string}`, function (file, digest) {
  assert.equal(crypto.createHash('sha256').update(fs.readFileSync(path.join(repository, file))).digest('hex'), digest, `${file} changed`);
});

After(function () {
  if (this[key]?.base) fs.rmSync(this[key].base, { recursive: true, force: true });
});
