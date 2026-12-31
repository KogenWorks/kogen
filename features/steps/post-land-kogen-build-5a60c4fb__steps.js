const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { execFile } = require('node:child_process');
const { Given, Then, After } = require('@cucumber/cucumber');

const KEY = 'postLandKogenBuild5a60c4fb';
const STEP = { timeout: 119000 };
const SERVER_START_SECONDS = 25;

function childEnv(extra = {}) {
  const env = { ...process.env };
  for (const name of Object.keys(env)) {
    if (name.startsWith('KOGEN_') || name === 'NODE_PATH' || name === 'NODE_OPTIONS') delete env[name];
  }
  return { ...env, ...extra };
}

function run(command, args, cwd, extra) {
  return new Promise(resolve => {
    execFile(command, args, { cwd, env: childEnv(extra), maxBuffer: 16 * 1024 * 1024, timeout: 115000 }, (error, stdout, stderr) => {
      resolve({ status: error ? error.code ?? error.signal : 0, stdout, output: `${stdout}${stderr}` });
    });
  });
}

async function succeed(command, args, cwd, extra) {
  const result = await run(command, args, cwd, extra);
  assert.equal(result.status, 0, `${command} ${args.join(' ')}: got exit ${result.status}, want 0\n${result.output.slice(-6000)}`);
  return result;
}

Given('post-land-kogen-build-5a60c4fb: a copy of the checkout uses kogen-build {string}', STEP, async function (version) {
  const root = process.cwd();
  const work = fs.realpathSync(fs.mkdtempSync(path.join(os.tmpdir(), 'kogen-5a60c4fb-')));
  const copy = path.join(work, 'copy');
  this[KEY] = { work, copy };
  const listed = await succeed('git', ['ls-files', '-co', '--exclude-standard', '-z'], root);
  for (const file of listed.stdout.split('\0').filter(Boolean)) {
    if (file.startsWith('.kogen/') || !fs.existsSync(path.join(root, file))) continue;
    fs.mkdirSync(path.dirname(path.join(copy, file)), { recursive: true });
    fs.cpSync(path.join(root, file), path.join(copy, file), { recursive: true, verbatimSymlinks: true });
  }
  const modules = path.join('test', 'acceptance', 'node_modules');
  fs.cpSync(path.join(root, modules), path.join(copy, modules), { recursive: true, verbatimSymlinks: true });
  await succeed('go', ['get', `github.com/KogenAI/kogen-build@${version}`], path.join(copy, 'cli'));
});

Given('post-land-kogen-build-5a60c4fb: a release is packaged from that copy', STEP, async function () {
  const result = await succeed('sh', ['packaging/package.sh'], this[KEY].copy);
  this[KEY].archive = result.stdout.trim().split('\n').at(-1);
});

Then('post-land-kogen-build-5a60c4fb: {string} passes in that copy', STEP, async function (command) {
  await succeed('sh', ['-c', command], path.join(this[KEY].copy, 'cli'));
});

Then('post-land-kogen-build-5a60c4fb: the product scenario {string} passes with that release and a slow-starting dev server', STEP, async function (name) {
  const found = await succeed('python3', ['-c', 'import sys; print(sys.executable)'], this[KEY].copy);
  const python = path.join(this[KEY].work, 'slow', 'python3');
  fs.mkdirSync(path.dirname(python), { recursive: true });
  fs.writeFileSync(python, `#!/bin/sh\ncase "$*" in\n  *http.server*) /bin/sleep ${SERVER_START_SECONDS} ;;\nesac\nexec '${found.stdout.trim()}' "$@"\n`, { mode: 0o755 });
  const cwd = path.join(this[KEY].copy, 'test', 'acceptance');
  const cucumber = path.join(cwd, 'node_modules', '@cucumber', 'cucumber', 'bin', 'cucumber.js');
  const escaped = name.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
  const result = await succeed(process.execPath, [cucumber, '--strict', '--require', 'steps/*.js', '--require', 'support/*.js', '--name', `^${escaped}$`, '--format', 'summary', '../../spec/features'], cwd, { KOGEN_ARCHIVE: this[KEY].archive, KOGEN_TEST_PYTHON_BIN: python });
  assert.match(result.output, /\b1 scenario \(1 passed\)/, `product scenario "${name}": got ${result.output.slice(-3000)}, want 1 scenario (1 passed)`);
});

After(function () {
  const state = this[KEY];
  if (state) fs.rmSync(state.work, { recursive: true, force: true });
});
