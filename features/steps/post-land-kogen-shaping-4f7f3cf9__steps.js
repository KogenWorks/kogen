const assert = require('node:assert');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { execFile } = require('node:child_process');
const { Given, Then } = require('@cucumber/cucumber');

const root = process.cwd();
const cli = path.join(root, 'cli');
const limit = { timeout: 115000 };
let archive;

function run(executable, args, cwd, extra = {}) {
  const env = { ...process.env };
  for (const name of ['NODE_PATH', 'KOGEN_ARCHIVE', 'KOGEN_ACCEPTANCE_FEATURES', 'KOGEN_ACCEPTANCE_REPORT']) delete env[name];
  Object.assign(env, extra);
  return new Promise(resolve => {
    execFile(executable, args, { cwd, env, maxBuffer: 64 * 1024 * 1024 }, (error, stdout, stderr) => {
      resolve({ status: error ? error.code ?? error.signal : 0, stdout, stderr });
    });
  });
}

const tail = result => `${result.stdout}\n${result.stderr}`.slice(-6000);

Given('post-land-kogen-shaping-4f7f3cf9: the command module requires {string}', function (module) {
  assert.ok(fs.readFileSync(path.join(cli, 'go.mod'), 'utf8').includes(module), `cli/go.mod: want a requirement of ${module}, got none`);
});

Then('post-land-kogen-shaping-4f7f3cf9: the selected version of {string} is {string}', limit, async function (module, version) {
  const result = await run('go', ['list', '-m', '-f', '{{.Version}}', module], cli);
  assert.strictEqual(result.status, 0, tail(result));
  assert.strictEqual(result.stdout.trim(), version, `${module}: got ${result.stdout.trim()}, want ${version}`);
});

Then('post-land-kogen-shaping-4f7f3cf9: {string} succeeds in the command module', limit, async function (command) {
  const [executable, ...args] = command.split(' ');
  const result = await run(executable, args, cli);
  assert.strictEqual(result.status, 0, `${command}: got status ${result.status}, want 0\n${tail(result)}`);
});

Then('post-land-kogen-shaping-4f7f3cf9: these command tests run and pass:', limit, async function (table) {
  const names = table.raw().map(row => row[0]);
  const top = [...new Set(names.map(name => name.split('/')[0]))];
  const args = ['test', '-count=1', '-json', '-run', `^(${top.join('|')})$`, '.'];
  const result = await run('go', args, cli);
  const events = result.stdout.split('\n').filter(line => line.startsWith('{')).map(line => JSON.parse(line));
  const passed = new Set(events.filter(event => event.Action === 'pass' && event.Test).map(event => event.Test));
  const output = events.map(event => event.Output || '').join('').slice(-6000);
  for (const name of names) {
    assert.ok(passed.has(name), `go ${args.join(' ')}: want ${name} to pass, got no pass (status ${result.status})\n${output}\n${result.stderr}`);
  }
  assert.strictEqual(result.status, 0, `go ${args.join(' ')}: got status ${result.status}, want 0\n${output}`);
});

Given('post-land-kogen-shaping-4f7f3cf9: the release archive is packaged', limit, async function () {
  const result = await run('sh', ['packaging/package.sh'], root);
  assert.strictEqual(result.status, 0, `sh packaging/package.sh: got status ${result.status}, want 0\n${tail(result)}`);
  archive = result.stdout.trim().split('\n').pop();
});

Then('post-land-kogen-shaping-4f7f3cf9: these installed-command scenarios run and pass:', limit, async function (table) {
  const names = table.raw().map(row => row[0]);
  const suite = path.join(root, 'test/acceptance');
  const scratch = fs.mkdtempSync(path.join(os.tmpdir(), 'kogen-4f7f3cf9-'));
  try {
    const report = path.join(scratch, 'report.json');
    const args = [
      path.join(suite, 'node_modules/@cucumber/cucumber/bin/cucumber.js'),
      '--parallel', '8', '--strict',
      '--require', 'steps/*.js', '--require', 'support/*.js',
      '--format', `json:${report}`,
    ];
    for (const name of names) args.push('--name', `^${name.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')}$`);
    args.push('../../spec/features/01-project-setup.feature', '../../spec/features/02-shaping.feature');
    const result = await run(process.execPath, args, suite, { KOGEN_ARCHIVE: archive });
    assert.ok(fs.existsSync(report), `installed-command scenarios: want a report, got status ${result.status}\n${tail(result)}`);
    const scenarios = JSON.parse(fs.readFileSync(report, 'utf8')).flatMap(feature => feature.elements);
    for (const name of names) {
      const found = scenarios.filter(scenario => scenario.name === name);
      assert.ok(found.length > 0, `scenario ${name}: want it to run, got zero runs\n${tail(result)}`);
      const failed = found.flatMap(scenario => scenario.steps).filter(step => step.result.status !== 'passed');
      assert.strictEqual(failed.length, 0, `scenario ${name}: want every step passed, got ${JSON.stringify(failed.map(step => step.result))}`);
    }
    assert.strictEqual(result.status, 0, `installed-command scenarios: got status ${result.status}, want 0\n${tail(result)}`);
  } finally {
    fs.rmSync(scratch, { recursive: true, force: true });
  }
});
