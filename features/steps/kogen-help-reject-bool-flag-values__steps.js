const assert = require('node:assert/strict');
const { spawnSync } = require('node:child_process');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { Given, Then, AfterAll } = require('@cucumber/cucumber');
const observe = require('./kogen-help-reject-bool-flag-values__observer/result.cjs');

const prefix = 'kogen-help-reject-bool-flag-values: ';
const noDeadline = { timeout: -1 };
let sandbox;
let executable;
let work;

Given(prefix + "the checkout's kogen CLI in an isolated directory without an installed runtime", noDeadline, function () {
  if (executable) return;
  sandbox = fs.mkdtempSync(path.join(os.tmpdir(), 'kogen-bool-help-'));
  work = fs.mkdtempSync(path.join(sandbox, 'work-'));
  fs.mkdirSync(path.join(sandbox, 'bin'));
  const bin = path.join(sandbox, 'bin', 'kogen');
  const build = spawnSync('go', ['build', '-o', bin, '.'], {
    cwd: path.resolve(__dirname, '../../cli'),
    env: { ...process.env, GOFLAGS: '-buildvcs=false', GOPROXY: 'off', GOTOOLCHAIN: 'local', GOWORK: 'off' },
    encoding: 'utf8',
  });
  assert.equal(build.status, 0, `Cannot build checkout CLI: ${build.error || ''}${build.stdout}${build.stderr}`);
  executable = bin;
});

Then(prefix + 'these invocations produce the specified results', noDeadline, function (table) {
  const mismatches = table.hashes().flatMap(row => {
    const result = spawnSync(executable, row.arguments.split(' '), {
      cwd: work,
      env: { HOME: work, XDG_CONFIG_HOME: work, PATH: work },
      encoding: 'utf8',
    });
    return observe(row, result);
  });
  assert.deepEqual(mismatches, []);
});

AfterAll(noDeadline, function () {
  if (sandbox) fs.rmSync(sandbox, { recursive: true, force: true });
});
