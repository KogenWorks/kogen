'use strict';
const assert = require('node:assert/strict');
const path = require('node:path');
const { execFile } = require('node:child_process');
const { When, Then } = require('@cucumber/cucumber');

const repository = path.resolve(__dirname, '../..');
const driver = path.join(__dirname, 'await-foreground-acceptance-command__driver/main.cjs');

function drive(spec) {
  return new Promise(resolve => {
    execFile(process.execPath, [driver, repository, JSON.stringify(spec)], { maxBuffer: 4 * 1024 * 1024 }, (error, stdout, stderr) => {
      resolve({ code: error ? error.code : 0, stdout, stderr });
    });
  });
}

async function run(world, kind, command, advances, outcome) {
  const result = await drive({ kind, command, advances, ...outcome });
  assert.equal(result.code, 0, `await-foreground-acceptance-command driver exited ${result.code}\n${result.stdout}${result.stderr}`);
  const report = JSON.parse(result.stdout);
  assert.equal(report.matches, 1, `exactly one registered step matches the ${kind} command "${command}", found ${report.matches}`);
  world.awaitRuns = world.awaitRuns || {};
  world.awaitRuns[kind] = report;
}

function recorded(world, kind) {
  const report = world.awaitRuns && world.awaitRuns[kind];
  assert.ok(report, `no ${kind} step run was recorded`);
  return report;
}

When('await-foreground-acceptance-command: the {word} step for command {string} runs with its command pending while the clock advances {int} then {int} milliseconds and the command then succeeds', { timeout: -1 }, async function (kind, command, first, second) {
  await run(this, kind, command, [first, second], { settle: 'succeed' });
});

When('await-foreground-acceptance-command: the {word} step for command {string} runs with its command pending while the clock advances {int} then {int} milliseconds and the command then fails with {string}', { timeout: -1 }, async function (kind, command, first, second, message) {
  await run(this, kind, command, [first, second], { settle: 'fail', message });
});

Then('await-foreground-acceptance-command: the {word} step was pending after every clock advance', { timeout: -1 }, async function (kind) {
  const report = recorded(this, kind);
  for (const state of report.states) {
    assert.equal(state.settled, false, `the ${kind} step had already settled when the clock reached ${state.clock} ms (status ${report.status}: ${report.message})`);
  }
});

Then('await-foreground-acceptance-command: the {word} step passed', { timeout: -1 }, async function (kind) {
  const report = recorded(this, kind);
  assert.equal(report.status, 'PASSED', `the ${kind} step ended ${report.status}: ${report.message}`);
});

Then('await-foreground-acceptance-command: the {word} step failed with {string}', { timeout: -1 }, async function (kind, expected) {
  const report = recorded(this, kind);
  assert.equal(report.status, 'FAILED', `the ${kind} step ended ${report.status}, expected FAILED with "${expected}"`);
  assert.ok(report.message.includes(expected), `the ${kind} step failed with "${report.message}", expected "${expected}"`);
});

Then('await-foreground-acceptance-command: the {word} step failed when the clock reached {int} milliseconds with {string}', { timeout: -1 }, async function (kind, clock, expected) {
  const report = recorded(this, kind);
  const first = report.states.find(state => state.settled);
  assert.ok(first, `the ${kind} step never settled while the clock advanced (status ${report.status}: ${report.message})`);
  assert.equal(first.clock, clock, `the ${kind} step settled when the clock reached ${first.clock} ms, expected ${clock} ms`);
  assert.equal(report.status, 'FAILED', `the ${kind} step ended ${report.status}`);
  assert.ok(report.message.includes(expected), `the ${kind} step failed with "${report.message}", expected "${expected}"`);
});

Then('await-foreground-acceptance-command: the {word} step dispatched once with the argument {string} and no attachment', { timeout: -1 }, async function (kind, command) {
  const report = recorded(this, kind);
  assert.equal(report.dispatchCalls.length, 1, `the ${kind} step dispatched ${report.dispatchCalls.length} times`);
  const call = report.dispatchCalls[0];
  assert.equal(call.worldIsStepWorld, true, `the ${kind} step dispatched with a different world`);
  assert.deepEqual(call.args, [command]);
  assert.equal(call.attachment, null);
});
