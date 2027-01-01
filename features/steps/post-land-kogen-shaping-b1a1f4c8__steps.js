const assert = require('node:assert');
const { execFile } = require('node:child_process');
const fs = require('node:fs');
const path = require('node:path');
const { Given, Then } = require('@cucumber/cucumber');

const prefix = 'post-land-kogen-shaping-b1a1f4c8:';
const limit = { timeout: 120000 };

function run(executable, args, cwd, extra = {}) {
  const env = { ...process.env, ...extra };
  delete env.NODE_PATH;
  delete env.KOGEN_ACCEPTANCE_FEATURES;
  delete env.KOGEN_ACCEPTANCE_REPORT;
  return new Promise((resolve) => {
    execFile(executable, args, { cwd, env, maxBuffer: 32 * 1024 * 1024 }, (error, stdout, stderr) => {
      resolve({ ok: !error, output: `${stdout}${stderr}` });
    });
  });
}

function requireSuccess(result, what) {
  assert.ok(result.ok, `${what} failed:\n${result.output.slice(-6000)}`);
  return result.output;
}

Given(`${prefix} the command module requires {string}`, function (module) {
  const manifest = fs.readFileSync(path.join('cli', 'go.mod'), 'utf8');
  assert.ok(manifest.includes(`${module} `), `cli/go.mod does not require ${module}`);
});

Then(`${prefix} the selected version of {string} ends with {string}`, limit, async function (module, commit) {
  const result = await run('go', ['list', '-m', '-f', '{{.Version}}', module], 'cli');
  const version = requireSuccess(result, `go list -m ${module}`).trim().split('\n').pop();
  assert.ok(version.endsWith(`-${commit}`), `selected ${module} is ${version}, want commit ${commit}`);
});

Then(`${prefix} {string} succeeds in the command module`, limit, async function (command) {
  const [executable, ...args] = command.split(' ');
  requireSuccess(await run(executable, args, 'cli'), command);
});

Then(`${prefix} these command tests run and pass:`, limit, async function (table) {
  const names = table.raw().map(([name]) => name);
  const top = [...new Set(names.map((name) => name.split('/')[0]))];
  const args = ['test', '-count=1', '-v', '-run', `^(${top.join('|')})$`, '.'];
  const result = await run('go', args, 'cli');
  const passed = [...result.output.matchAll(/^\s*--- PASS: (\S+)/gm)].map((match) => match[1]);
  for (const name of names) {
    assert.ok(passed.includes(name), `${name} did not pass in go ${args.join(' ')}:\n${result.output.slice(-6000)}`);
  }
  requireSuccess(result, `go ${args.join(' ')} for ${names.join(', ')}`);
});

Given(`${prefix} the release archive is packaged`, limit, async function () {
  const output = requireSuccess(await run('sh', ['packaging/package.sh'], '.'), 'sh packaging/package.sh');
  this.postLandKogenShapingB1a1f4c8Archive = output.trim().split('\n').filter((line) => line.endsWith('.tar.gz')).pop();
  requireSuccess(await run('npm', ['ci', '--silent', '--no-audit', '--no-fund', '--prefer-offline'], 'test/acceptance'), 'npm ci in test/acceptance');
});

Then(`${prefix} these installed-command scenarios run and pass:`, limit, async function (table) {
  const names = table.raw().map(([, name]) => name);
  const features = [...new Set(table.raw().map(([feature]) => `../../${feature}`))];
  const escape = (text) => text.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
  const args = [
    path.join('node_modules', '@cucumber', 'cucumber', 'bin', 'cucumber.js'),
    '--strict', '--require', 'steps/*.js', '--require', 'support/*.js', '--format', 'summary',
    ...names.flatMap((name) => ['--name', `^${escape(name)}$`]),
    ...features,
  ];
  const result = await run(process.execPath, args, path.join('test', 'acceptance'), {
    KOGEN_ARCHIVE: this.postLandKogenShapingB1a1f4c8Archive,
  });
  const output = requireSuccess(result, `installed scenarios ${names.join('; ')}`);
  assert.match(output, new RegExp(`^${names.length} scenarios \\(${names.length} passed\\)`, 'm'), `want ${names.length} passed scenarios: ${names.join('; ')}\n${output.slice(-6000)}`);
});
