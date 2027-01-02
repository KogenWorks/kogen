const assert = require('node:assert/strict');
const { spawn } = require('node:child_process');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { Given, Then, After } = require('@cucumber/cucumber');

const key = 'post-land-kogen-build-32df24e5';
const timeout = 115000;

function childEnv(extra = {}) {
  const env = Object.fromEntries(Object.entries(process.env).filter(([name]) => !name.startsWith('KOGEN_') && name !== 'NODE_PATH'));
  const privateModules = [env.GOPRIVATE, 'github.com/KogenAI/*'].filter(Boolean).join(',');
  return { ...env, GOPRIVATE: privateModules, ...extra };
}

function run(state, command, args, cwd, extra) {
  return new Promise((resolve, reject) => {
    const child = spawn(command, args, { cwd, env: childEnv(extra), detached: true, stdio: ['ignore', 'pipe', 'pipe'] });
    state.groups.add(child.pid);
    let output = '';
    child.stdout.on('data', chunk => { output += chunk; });
    child.stderr.on('data', chunk => { output += chunk; });
    child.once('error', reject);
    child.once('close', status => {
      state.groups.delete(child.pid);
      resolve({ status, output, text: `${command} ${args.join(' ')}\n${output.slice(-6000)}` });
    });
  });
}

Given('post-land-kogen-build-32df24e5: a copy of this checkout pinned to kogen-build {word}', { timeout }, async function (version) {
  const source = process.cwd();
  const root = fs.mkdtempSync(path.join(os.tmpdir(), 'kogen-pin-'));
  const state = { root, groups: new Set() };
  this[key] = state;
  const skipped = new Set(['.git', 'node_modules', 'dist']);
  fs.cpSync(source, root, {
    recursive: true,
    verbatimSymlinks: true,
    filter: from => !skipped.has(path.basename(from)) && path.relative(source, from) !== path.join('.kogen', 'local'),
  });
  fs.symlinkSync(path.join(source, 'test', 'acceptance', 'node_modules'), path.join(root, 'test', 'acceptance', 'node_modules'));
  const cli = path.join(root, 'cli');
  for (const args of [
    ['mod', 'edit', `-require=github.com/KogenAI/kogen-build@${version}`],
    ['mod', 'download', 'github.com/KogenAI/kogen-build'],
  ]) {
    const result = await run(state, 'go', args, cli);
    assert.equal(result.status, 0, result.text);
  }
});

Then('post-land-kogen-build-32df24e5: the Go test {word} passes there', { timeout }, async function (name) {
  const state = this[key];
  const pattern = name.split('/').map(part => `^${part}$`).join('/');
  const result = await run(state, 'go', ['test', '-count=1', '-v', '-run', pattern, '.'], path.join(state.root, 'cli'));
  const passed = result.output.split('\n').some(line => line.trim().startsWith(`--- PASS: ${name} (`));
  assert.ok(result.status === 0 && passed, `${name} did not pass (exit ${result.status}, pass line ${passed ? 'present' : 'absent'}): ${result.text}`);
});

Given('post-land-kogen-build-32df24e5: the release archive is built there', { timeout }, async function () {
  const state = this[key];
  const result = await run(state, 'sh', ['packaging/package.sh'], state.root);
  assert.equal(result.status, 0, result.text);
  state.archive = path.resolve(state.root, result.output.trim().split('\n').at(-1));
  assert.ok(fs.statSync(state.archive).isFile(), result.text);
});

Then('post-land-kogen-build-32df24e5: these specification scenarios pass there:', { timeout }, async function (table) {
  const state = this[key];
  const names = table.raw().map(row => row[0]);
  const filters = names.flatMap(name => ['--name', `^${name.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')}$`]);
  const report = path.join(state.root, 'kogen-pin-report.json');
  const result = await run(state, process.execPath, [
    'node_modules/@cucumber/cucumber/bin/cucumber.js',
    '--parallel', String(os.availableParallelism() <= 2 ? 1 : 8),
    '--strict', '--tags', 'not @live',
    '--require', 'steps/*.js', '--require', 'support/*.js',
    '--format', 'progress', '--format', `json:${report}`,
    ...filters,
    '../../spec/features',
  ], path.join(state.root, 'test', 'acceptance'), { KOGEN_ARCHIVE: state.archive });
  const passed = new Set(JSON.parse(fs.readFileSync(report, 'utf8')).flatMap(feature => feature.elements)
    .filter(element => element.steps.every(step => step.result.status === 'passed'))
    .map(element => element.name));
  const missing = names.filter(name => !passed.has(name));
  assert.ok(result.status === 0 && missing.length === 0, `did not pass: ${missing.join('; ') || 'none of the named scenarios'} (exit ${result.status}): ${result.text}`);
});

After({ timeout }, function () {
  const state = this[key];
  if (!state) return;
  for (const pid of state.groups) {
    try { process.kill(-pid, 'SIGKILL'); } catch (error) {
      if (error.code !== 'ESRCH') throw error;
    }
  }
  fs.rmSync(state.root, { recursive: true, force: true });
});
