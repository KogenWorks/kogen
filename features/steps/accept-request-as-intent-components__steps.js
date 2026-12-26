const assert = require('node:assert');
const fs = require('node:fs');
const http = require('node:http');
const os = require('node:os');
const path = require('node:path');
const { spawn, execFile } = require('node:child_process');
const { promisify } = require('node:util');
const { Given, When, Then, After } = require('@cucumber/cucumber');

const run = promisify(execFile);
const SLOW = { timeout: 110 * 1000 };
const KEY = 'accept-request-as-intent-components';
const VAR = 'KOGEN_SHAPE_REQUEST_INTENT';
const SLUG = 'goose-labels';

let built;

function state(world) {
  if (!world[KEY]) world[KEY] = { dirs: [] };
  return world[KEY];
}

function temp(world) {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'rqi-'));
  state(world).dirs.push(dir);
  return dir;
}

// The kogen command of this checkout, built once per run inside the install layout it expects.
async function kogenBinary() {
  if (built) return built;
  const prefix = fs.mkdtempSync(path.join(os.tmpdir(), 'rqi-install-'));
  process.on('exit', () => fs.rmSync(prefix, { recursive: true, force: true }));
  const install = path.join(prefix, 'lib', 'kogen');
  const bin = path.join(install, 'bin', 'kogen');
  fs.mkdirSync(path.dirname(bin), { recursive: true });
  await run('go', ['build', '-o', bin, '.'], { cwd: path.join(process.cwd(), 'cli') });
  const node = path.join(install, 'node');
  fs.writeFileSync(node, '#!/bin/sh\nexit 0\n', { mode: 0o755 });
  fs.writeFileSync(path.join(install, 'node-path'), node + '\n');
  fs.mkdirSync(path.join(install, 'lib', 'cucumber', 'node_modules', '@cucumber', 'cucumber'), { recursive: true });
  fs.writeFileSync(path.join(install, 'lib', 'VERSION'), '0.0.0\n');
  built = bin;
  return built;
}

function cleanEnv(extra) {
  const env = {};
  for (const [name, value] of Object.entries(process.env)) {
    if (!name.startsWith('GIT_') && !name.startsWith('KOGEN_') && name !== 'NODE_PATH') env[name] = value;
  }
  return Object.assign(env, { GIT_CONFIG_GLOBAL: '/dev/null', GIT_CONFIG_NOSYSTEM: '1', GIT_TERMINAL_PROMPT: '0' }, extra);
}

function kogen(bin, args, cwd, env) {
  return new Promise((resolve, reject) => {
    const child = spawn(bin, args, { cwd, env, stdio: ['ignore', 'pipe', 'pipe'] });
    let output = '';
    child.stdout.on('data', (d) => { output += d; });
    child.stderr.on('data', (d) => { output += d; });
    child.on('error', reject);
    child.on('close', (status) => resolve({ status, output }));
  });
}

async function fixture(world) {
  const root = temp(world);
  const home = temp(world);
  const aux = temp(world);
  const env = cleanEnv({ HOME: home, [VAR]: '1' });
  const write = (rel, content) => {
    fs.mkdirSync(path.dirname(path.join(root, rel)), { recursive: true });
    fs.writeFileSync(path.join(root, rel), content);
  };
  const cucumberDir = path.dirname(require.resolve('@cucumber/cucumber/package.json'));
  const modules = path.dirname(path.dirname(cucumberDir));
  write('.gitignore', '.kogen/local/\n');
  write('README.md', '# Goose labels\n');
  write('.kogen/project.yaml', 'version: 1\ncommands:\n  setup:\n    - sh setup.sh\n  acceptance:\n    run: sh accept.sh\n    steps_dir: features/steps\n');
  write('setup.sh', `echo "setup:[$${VAR}]" >> '${aux}/seen'\n`);
  write('accept.sh', `echo "accept:[$${VAR}]" >> '${aux}/seen'\n` +
    `NODE_PATH='${modules}' exec '${process.execPath}' '${path.join(cucumberDir, 'bin', 'cucumber.js')}' ` +
    '--require \'features/steps/*.js\' --format "message:$KOGEN_ACCEPTANCE_REPORT" "$KOGEN_ACCEPTANCE_FEATURES"\n');
  write(`.kogen/intents/${SLUG}/intent.md`, `# Print goose labels\n\nSlug: ${SLUG}\nModel: not applicable — nothing to model\nAcceptance:\n` +
    `- .kogen/intents/${SLUG}/acceptance.feature\n- features/steps/${SLUG}__steps.js\n\nLabels.\n\n` +
    '## Decisions\n- Labels decision. (source: request)\n\n## Tests\n- none: fixture\n\n## Feasibility\n- none\n');
  write(`.kogen/intents/${SLUG}/acceptance.feature`, `Feature: Goose labels\n  Scenario: Labels are printed\n    Then ${SLUG}: the labels are printed\n`);
  write(`features/steps/${SLUG}__steps.js`, `const { Then } = require('@cucumber/cucumber');\nThen('${SLUG}: the labels are printed', () => {});\n`);
  for (const args of [['init', '-q'], ['config', 'user.name', 'Fixture'], ['config', 'user.email', 'fixture@example.invalid'],
    ['config', 'commit.gpgsign', 'false'], ['config', 'core.hooksPath', temp(world)], ['add', '-A'], ['commit', '-qm', 'fixture']]) {
    await run('git', args, { cwd: root, env });
  }
  const seen = () => {
    const file = path.join(aux, 'seen');
    const lines = fs.existsSync(file) ? fs.readFileSync(file, 'utf8').split('\n').filter(Boolean) : [];
    fs.rmSync(file, { force: true });
    return lines;
  };
  return { root, home, aux, env, seen };
}

Given('accept-request-as-intent-components: a project whose setup and acceptance commands record KOGEN_SHAPE_REQUEST_INTENT', SLOW, async function () {
  state(this).project = await fixture(this);
});

When('accept-request-as-intent-components: kogen intent approve runs with KOGEN_SHAPE_REQUEST_INTENT set to {string}', SLOW, async function (value) {
  const project = state(this).project;
  const result = await kogen(await kogenBinary(), ['intent', 'approve', SLUG, '--project', project.root], project.root, { ...project.env, [VAR]: value });
  state(this).approve = { ...result, seen: project.seen() };
});

When('accept-request-as-intent-components: kogen intent shape runs with KOGEN_SHAPE_REQUEST_INTENT set to {string}', SLOW, async function (value) {
  const project = state(this).project;
  // The provider refuses every request: shaping runs the project setup before its first one.
  const provider = http.createServer((request, response) => {
    request.resume();
    response.writeHead(400, { 'Content-Type': 'application/json' });
    response.end('{"error":{"message":"refused by the fixture"}}');
  });
  await new Promise((resolve) => provider.listen(0, '127.0.0.1', resolve));
  try {
    const url = `http://127.0.0.1:${provider.address().port}`;
    const credentials = path.join(project.home, '.kogen', 'credentials');
    fs.mkdirSync(credentials, { recursive: true, mode: 0o700 });
    fs.writeFileSync(path.join(credentials, 'chatgpt.json'), JSON.stringify({
      client_id: 'oaiapp_fixture', access_token: 'fixture-access', refresh_token: 'fixture-refresh',
      expires_at: Math.floor(Date.now() / 1000) + 3600,
    }), { mode: 0o600 });
    const request = path.join(project.aux, 'request.md');
    fs.writeFileSync(request, 'Print a second goose label.\n');
    const result = await kogen(await kogenBinary(), ['intent', 'shape', 'second-label', request, '--project', project.root], project.root,
      { ...project.env, [VAR]: value, KOGEN_PROVIDER_URL: url, KOGEN_AUTH_URL: url });
    state(this).shape = { ...result, seen: project.seen() };
  } finally {
    provider.closeAllConnections();
    await new Promise((resolve) => provider.close(resolve));
  }
});

Then('accept-request-as-intent-components: the setup and acceptance commands of approve saw {string}', function (value) {
  const { seen, output, status } = state(this).approve;
  for (const name of ['setup', 'accept']) {
    const lines = seen.filter((line) => line.startsWith(`${name}:`));
    assert.ok(lines.length > 0, `got no ${name} command run, want at least one (approve exit ${status}):\n${output}`);
    for (const line of lines) assert.strictEqual(line, `${name}:[${value}]`, `approve: got ${line}, want ${name}:[${value}]`);
  }
});

Then('accept-request-as-intent-components: the setup command of shape saw {string}', function (value) {
  const { seen, output, status } = state(this).shape;
  const lines = seen.filter((line) => line.startsWith('setup:'));
  assert.ok(lines.length > 0, `got no setup command run, want one (shape exit ${status}):\n${output}`);
  assert.strictEqual(lines[0], `setup:[${value}]`, `shape: got ${lines[0]}, want setup:[${value}]`);
});

When('accept-request-as-intent-components: the built kogen prints the help of intent shape', SLOW, async function () {
  state(this).help = await kogen(await kogenBinary(), ['intent', 'shape', '--help'], process.cwd(), cleanEnv({ HOME: temp(this) }));
});

Then('accept-request-as-intent-components: the help states {string}', function (text) {
  const { status, output } = state(this).help;
  assert.strictEqual(status, 0, `got exit ${status}, want 0:\n${output}`);
  assert.ok(output.includes(text), `got help without ${JSON.stringify(text)}, want it stated:\n${output}`);
});

Then('accept-request-as-intent-components: the command {string} exits 0', async function (command) {
  await run('/bin/sh', ['-c', command], { cwd: process.cwd() }).catch((error) => {
    assert.fail(`got exit ${error.code}, want 0 from: ${command}`);
  });
});

After(function () {
  for (const dir of (this[KEY] && this[KEY].dirs) || []) fs.rmSync(dir, { recursive: true, force: true });
});
