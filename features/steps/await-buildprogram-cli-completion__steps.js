'use strict';
const {Given,When,Then} = require('@cucumber/cucumber');
const assert = require('node:assert/strict');
const cp = require('node:child_process');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const prefix = 'await-buildprogram-cli-completion: ';
const root = path.resolve(__dirname, '../..');
const driverDir = path.join(__dirname, 'await-buildprogram-cli-completion__driver');
const helperPath = 'cli/buildprogram/k_reviewretry_cli_test.go';
const fixtureDeadline = '4*time.Minute';
const controlDeadline = '300*time.Millisecond';

function privateCopy(withControl) {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'await-buildprogram-cli-'));
  fs.cpSync(path.join(root, 'cli'), path.join(dir, 'cli'), {recursive: true});
  const pkg = path.join(dir, 'cli', 'buildprogram');
  const overlays = [path.join(dir, helperPath)];
  fs.copyFileSync(path.join(driverDir, 'completion_test.go'), path.join(pkg, 'await_completion_test.go'));
  if (withControl) {
    fs.copyFileSync(path.join(driverDir, 'control_test.go'), path.join(pkg, 'await_control_test.go'));
    overlays.push(path.join(pkg, 'await_control_test.go'));
  }
  for (const file of overlays) {
    fs.writeFileSync(file, fs.readFileSync(file, 'utf8').replaceAll(fixtureDeadline, controlDeadline));
  }
  return dir;
}

function goTest(dir, name) {
  const args = ['test', '-count=1', '-v', '-run', `^${name}$`, './buildprogram'];
  return new Promise(resolve => {
    cp.execFile('go', args, {cwd: path.join(dir, 'cli'), env: process.env, maxBuffer: 64 * 1024 * 1024}, (err, stdout, stderr) => {
      const code = err ? (typeof err.code === 'number' ? err.code : -1) : 0;
      resolve({name, command: `go ${args.join(' ')}`, code, output: `${stdout}${stderr}`});
    });
  });
}

async function run(world, name) {
  try {
    world.result = await goTest(world.dir, name);
  } finally {
    fs.rmSync(world.dir, {recursive: true, force: true});
  }
}

Given(prefix + 'a private copy of the Go module with the fixture\'s four-minute deadline reduced to 300 milliseconds', function() {
  this.dir = privateCopy(false);
});

When(prefix + 'the shared env.cli runs a controlled child that exits with status 3 after one second', {timeout: -1}, async function() {
  await run(this, 'TestAwaitCLICompletion');
});

Then(prefix + 'the controlled child completed with its own exit status 3 and its exact stdout', function() {
  const r = this.result;
  assert.equal(r.code, 0, `${r.name} (${r.command}) exit ${r.code}\n${r.output}`);
  assert.match(r.output, /--- PASS: TestAwaitCLICompletion /, `${r.name} (${r.command}) did not run and pass\n${r.output}`);
});

Then(prefix + 'no tracked source other than the shared fixture file differs from HEAD', function() {
  const r = cp.spawnSync('git', ['status', '--porcelain', '--', 'cli'], {cwd: root, encoding: 'utf8'});
  assert.equal(r.status, 0, r.stderr);
  const changed = r.stdout.split('\n').filter(Boolean).map(line => line.slice(3)).filter(file => file !== helperPath);
  assert.deepEqual(changed, [], 'only the shared fixture file may change');
});

Given(prefix + 'a private copy of the Go module holding a control that runs the pre-change helper with its four-minute deadline reduced to 300 milliseconds', function() {
  this.dir = privateCopy(true);
});

When(prefix + 'the control runs the same controlled child', {timeout: -1}, async function() {
  await run(this, 'TestAwaitCLIControl');
});

Then(prefix + 'the control fails with exit -1 instead of the child\'s status 3', function() {
  const r = this.result;
  assert.notEqual(r.code, 0, `${r.name} (${r.command}) unexpectedly passed\n${r.output}`);
  assert.match(r.output, /--- FAIL: TestAwaitCLIControl /, `${r.name} (${r.command}) did not run\n${r.output}`);
  assert.match(r.output, /exit -1, want 3/, `${r.name} (${r.command}) failed for another reason\n${r.output}`);
});

When(prefix + 'the shared env.cli launches a program that does not exist', {timeout: -1}, async function() {
  await run(this, 'TestAwaitCLILaunchError');
});

Then(prefix + 'the fixture fails the test with the launch error', function() {
  const r = this.result;
  assert.notEqual(r.code, 0, `${r.name} (${r.command}) unexpectedly passed\n${r.output}`);
  assert.match(r.output, /--- FAIL: TestAwaitCLILaunchError /, `${r.name} (${r.command}) did not run\n${r.output}`);
  assert.match(r.output, /kogen \[intent build slug\]: .*no such file or directory/, `${r.name} (${r.command}) did not report the launch error\n${r.output}`);
});

When(prefix + 'the existing TestKReviewVerdictStrandPinnedResume runs through the shared env.cli', {timeout: -1}, async function() {
  await run(this, 'TestKReviewVerdictStrandPinnedResume');
});

Then(prefix + 'TestKReviewVerdictStrandPinnedResume ran and passed', function() {
  const r = this.result;
  assert.equal(r.code, 0, `${r.name} (${r.command}) exit ${r.code}\n${r.output}`);
  assert.match(r.output, /--- PASS: TestKReviewVerdictStrandPinnedResume /, `${r.name} (${r.command}) did not run and pass\n${r.output}`);
});
