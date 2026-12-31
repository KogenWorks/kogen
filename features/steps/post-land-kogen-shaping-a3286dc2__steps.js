const { Given, Then } = require('@cucumber/cucumber');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const { spawnSync } = require('node:child_process');

const root = () => process.cwd();

function run(command, args, cwd, extra = {}) {
  const env = Object.fromEntries(Object.entries(process.env)
    .filter(([name]) => name !== 'NODE_PATH' && name !== 'NODE_OPTIONS' && !name.startsWith('KOGEN_')));
  const result = spawnSync(command, args, {
    cwd, env: { ...env, ...extra }, encoding: 'utf8', timeout: 115000, maxBuffer: 64 * 1024 * 1024,
  });
  const output = `${result.stdout || ''}${result.stderr || ''}${result.error ? result.error.message : ''}`;
  return { status: result.status, output, shown: `${command} ${args.join(' ')} exited ${result.status}\n${output.slice(-6000)}` };
}

function selected(module) {
  const result = run('go', ['list', '-m', '-f', '{{.Version}}', module], path.join(root(), 'cli'));
  assert.equal(result.status, 0, result.shown);
  return result.output.trim().split('\n').pop();
}

Given('post-land-kogen-shaping-a3286dc2: the command module requires {string}', function (module) {
  assert.ok(fs.readFileSync(path.join(root(), 'cli/go.mod'), 'utf8').includes(`${module} `), `cli/go.mod does not require ${module}`);
});

Then('post-land-kogen-shaping-a3286dc2: the selected version of {string} is {string}', function (module, version) {
  assert.equal(selected(module), version);
});

Then('post-land-kogen-shaping-a3286dc2: {string} succeeds in the command module', { timeout: 120000 }, function (command) {
  const [executable, ...args] = command.split(' ');
  const result = run(executable, args, path.join(root(), 'cli'));
  assert.equal(result.status, 0, result.shown);
});

Then('post-land-kogen-shaping-a3286dc2: these command tests run and pass:', { timeout: 120000 }, function (table) {
  const names = table.raw().map(row => row[0]);
  const tops = [...new Set(names.map(name => name.split('/')[0]))];
  const result = run('go', ['test', '-count=1', '-v', '-run', `^(${tops.join('|')})$`, '.'], path.join(root(), 'cli'));
  const missing = names.filter(name => !new RegExp(`--- PASS: ${name} \\(`).test(result.output));
  assert.equal(result.status, 0, `required ${names.join(', ')}; not passed: ${missing.join(', ')}\n${result.shown}`);
  assert.deepEqual(missing, [], `required tests did not pass: ${missing.join(', ')}\n${result.shown}`);
});

Then('post-land-kogen-shaping-a3286dc2: {int} installed-command scenarios pass for:', { timeout: 120000 }, function (count, table) {
  const packaged = run('sh', ['packaging/package.sh'], root());
  assert.equal(packaged.status, 0, packaged.shown);
  const archive = path.resolve(root(), packaged.output.split('\n').filter(line => line.endsWith('.tar.gz')).pop().trim());
  const names = table.raw().flatMap(row => ['--name', `^${row[0]}$`]);
  const cucumber = path.join(root(), 'test/acceptance/node_modules/@cucumber/cucumber/bin/cucumber.js');
  const result = run(process.execPath, [cucumber, '--parallel', '4', '--strict', '--require', 'steps/*.js',
    '--require', 'support/*.js', '--format', 'summary', ...names, '../../spec/features'],
    path.join(root(), 'test/acceptance'), { KOGEN_ARCHIVE: archive });
  assert.equal(result.status, 0, result.shown);
  assert.match(result.output, new RegExp(`^${count} scenarios \\(${count} passed\\)`, 'm'), result.shown);
});
