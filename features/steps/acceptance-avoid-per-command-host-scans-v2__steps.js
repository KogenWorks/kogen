'use strict';
const assert = require('node:assert/strict');
const path = require('node:path');
const { execFile } = require('node:child_process');
const { When, Then } = require('@cucumber/cucumber');

const repository = path.resolve(__dirname, '../..');
const driver = path.join(__dirname, 'acceptance-avoid-per-command-host-scans-v2__driver/main.cjs');

function drive(spec) {
  return new Promise(resolve => {
    execFile(process.execPath, [driver, repository, JSON.stringify(spec)], { maxBuffer: 4 * 1024 * 1024 }, (error, stdout, stderr) => {
      resolve({ code: error ? error.code : 0, stdout, stderr });
    });
  });
}

function recorded(world) {
  assert.ok(world.avoidHostScansReport, 'no fake Kogen command run was recorded');
  return world.avoidHostScansReport;
}

When('acceptance-avoid-per-command-host-scans-v2: a Kogen command with a supervised descendant group runs for {int} milliseconds with process argument observation {word} and is then torn down', { timeout: -1 }, async function (activeMs, state) {
  assert.ok(state === 'on' || state === 'off', `observation state must be on or off, got ${state}`);
  const result = await drive({ observe: state === 'on', activeMs });
  assert.equal(result.code, 0, `acceptance-avoid-per-command-host-scans-v2 driver exited ${result.code}\n${result.stdout}${result.stderr}`);
  this.avoidHostScansReport = JSON.parse(result.stdout);
});

Then('acceptance-avoid-per-command-host-scans-v2: at most {int} host process listing by ps ran while the command was active', { timeout: -1 }, async function (limit) {
  const report = recorded(this);
  assert.ok(report.listings.length <= limit, `${report.listings.length} ps host listings ran while the command was active, expected at most ${limit}: ${JSON.stringify(report.listings)}`);
});

Then('acceptance-avoid-per-command-host-scans-v2: the supervised descendant group was running before teardown', { timeout: -1 }, async function () {
  const report = recorded(this);
  assert.equal(report.aliveBeforeTeardown, true, `the supervised descendant group ${report.supervisedGroup} was not running before teardown`);
});

Then('acceptance-avoid-per-command-host-scans-v2: no process of the supervised descendant group is running after teardown', { timeout: -1 }, async function () {
  const report = recorded(this);
  assert.equal(report.aliveAfterTeardown, false, `a process of the supervised descendant group ${report.supervisedGroup} is still running after teardown`);
});

Then('acceptance-avoid-per-command-host-scans-v2: the observed process arguments include {string}', { timeout: -1 }, async function (text) {
  const report = recorded(this);
  assert.ok(report.argumentsSeen.some(value => value.includes(text)), `no observed process argument line includes "${text}": ${JSON.stringify(report.argumentsSeen)}`);
});
