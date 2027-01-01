const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { spawnSync } = require('node:child_process');
const { Then } = require('@cucumber/cucumber');

const PREFIX = 'adopt-kogen-coordinator-2bd04234: ';
const LIMIT = { timeout: 115000 };
const CHECK = 'Then no Kogen git invocation used push, fetch, rebase, merge, cherry-pick, reset, stash, switch, checkout or commit --amend';

function suite(args) {
  const cwd = path.resolve('test/acceptance');
  const env = { ...process.env };
  delete env.NODE_PATH;
  const cucumber = path.join(cwd, 'node_modules/@cucumber/cucumber/bin/cucumber.js');
  const result = spawnSync(process.execPath, [cucumber, '--strict', ...args], { cwd, env, encoding: 'utf8', timeout: 110000 });
  return { status: result.status, output: `${result.error || ''}\n${result.stdout || ''}${result.stderr || ''}` };
}

function checkGitLog(line) {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'kogen-git-log-'));
  try {
    const log = path.join(dir, 'git.log');
    const feature = path.join(dir, 'probe.feature');
    const support = path.join(dir, 'support.js');
    const library = path.resolve('test/acceptance/node_modules/@cucumber/cucumber');
    fs.writeFileSync(log, `commit -q -F message\n${line}\n`);
    fs.writeFileSync(feature, `Feature: probe\n  Scenario: probe\n    Given the probe git log\n    ${CHECK}\n`);
    fs.writeFileSync(support, `const { Given } = require(${JSON.stringify(library)});\nGiven('the probe git log', function () { this.gitLog = ${JSON.stringify(log)}; });\n`);
    return suite(['--require', 'steps/steps.js', '--require', support, feature]);
  } finally {
    fs.rmSync(dir, { recursive: true, force: true });
  }
}

Then(PREFIX + 'cli selects the module {string} at version {string}', LIMIT, function (name, version) {
  const result = spawnSync('go', ['list', '-m', '-f', '{{.Version}}', name], { cwd: path.resolve('cli'), encoding: 'utf8', env: { ...process.env, GOWORK: 'off' }, timeout: 110000 });
  assert.equal(result.status, 0, `go list -m ${name}: ${result.error || ''}${result.stderr}`);
  assert.equal(result.stdout.trim(), version, `${name}: got ${result.stdout.trim()}, want ${version}`);
});

Then(PREFIX + 'the history check accepts the Git invocation {string}', LIMIT, function (line) {
  const { status, output } = checkGitLog(line);
  assert.equal(status, 0, `history check on "${line}": got exit ${status}, want 0\n${output}`);
  assert.match(output, /1 scenario \(1 passed\)/);
});

Then(PREFIX + 'the history check rejects the Git invocation {string}', LIMIT, function (line) {
  const { status, output } = checkGitLog(line);
  assert.equal(status, 1, `history check on "${line}": got exit ${status}, want 1\n${output}`);
  assert.match(output, /1 scenario \(1 failed\)/);
  assert.ok(output.includes('AssertionError') && output.includes(line), `history check on "${line}" failed for another reason\n${output}`);
});

Then(PREFIX + 'the suite scenario {string} passes', LIMIT, function (location) {
  const { status, output } = suite(['--require', 'steps/*.js', '--require', 'support/*.js', `../../${location}`]);
  assert.equal(status, 0, `suite scenario ${location}: got exit ${status}, want 0\n${output}`);
  assert.match(output, /1 scenario \(1 passed\)/);
});
