'use strict';

const { When, Then } = require('@cucumber/cucumber');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { spawnSync } = require('node:child_process');

const SLUG = 'shipped-adapter-ignores-startup-events';
const P = `${SLUG}: `;
const CLI = path.resolve(__dirname, '../../cli');
const PKG = './internal/claudecode';
const DRIVER = path.join(__dirname, `${SLUG}__driver/observe_test.go`);
const DRIVER_TEST = 'TestAcceptanceEventsBeforeInit';

// Runs the driver, laid over the package as one more test file, and returns what it observed.
function observe(dir, round) {
  const overlay = path.join(dir, 'overlay.json');
  const output = path.join(dir, 'observed.json');
  fs.writeFileSync(overlay, JSON.stringify({ Replace: { [path.join(CLI, PKG, 'acceptance_events_before_init_test.go')]: DRIVER } }));
  const args = ['test', '-count=1', '-v', '-overlay', overlay, '-run', `^${DRIVER_TEST}$`, PKG];
  const env = { ...process.env, KOGEN_ACCEPTANCE_ROUND: JSON.stringify({ ...round, output }) };
  const result = spawnSync('go', args, { cwd: CLI, env, encoding: 'utf8' });
  if (result.error) throw result.error;
  assert.ok(result.status === 0 && result.stdout.includes(`--- PASS: ${DRIVER_TEST} `),
    `${DRIVER_TEST} in ${PKG}: want it to run and pass, got exit ${result.status}\n${result.stdout}${result.stderr}`);
  return JSON.parse(fs.readFileSync(output, 'utf8'));
}

function inTempDir(use) {
  const dir = fs.realpathSync(fs.mkdtempSync(path.join(os.tmpdir(), 'startup-events-')));
  try { return use(dir); } finally { fs.rmSync(dir, { recursive: true, force: true }); }
}

When(P + 'a round receives these events and the stream ends:', { timeout: 120000 }, function (table) {
  this[SLUG] = inTempDir(root => {
    const session = 'fixture';
    const gate = { apiKeySource: 'none', permissionMode: 'acceptEdits', mcp_servers: [], cwd: root, model: 'fixture-model' };
    const lines = table.raw().map(([cell]) => {
      const event = JSON.parse(cell);
      return JSON.stringify({ ...event, session_id: session, ...(event.subtype === 'init' ? gate : {}) });
    });
    return { sent: lines.length, ...observe(root, { root, session, role: 'shape', lines }) };
  });
});

function counts(table) {
  return Object.fromEntries(table.raw().map(([key, count]) => [key, Number(count)]));
}

Then(P + 'every event is accepted', function () {
  const { sent, Accepted, Refused } = this[SLUG];
  assert.equal(Refused, null, `event ${Accepted + 1} of ${sent} was refused: ${JSON.stringify(Refused)}`);
  assert.equal(Accepted, sent);
});
Then(P + 'the round finishes without an error', function () {
  assert.equal(this[SLUG].Finish, null, `the round failed: ${JSON.stringify(this[SLUG].Finish)}`);
});
Then(P + 'its executor_round_ended event has exactly these ignored_events:', function (table) {
  const ended = this[SLUG].Events.filter(event => event.event === 'executor_round_ended');
  assert.equal(ended.length, 1, `got ${ended.length} executor_round_ended events, want 1`);
  assert.deepEqual(ended[0].ignored_events, counts(table));
});
Then(P + 'no {string} event is emitted', function (name) {
  assert.deepEqual(this[SLUG].Events.filter(event => event.event === name), []);
});
Then(P + 'only the last event is refused, with reason {string} and this detail:', function (reason, detail) {
  const { sent, Accepted, Refused } = this[SLUG];
  assert.deepEqual({ Accepted, Refused }, { Accepted: sent - 1, Refused: { Reason: reason, Detail: detail } });
});
Then(P + 'the round has counted exactly these ignored events:', function (table) {
  assert.deepEqual(this[SLUG].Profile.ignored_events, counts(table));
});
Then(P + 'the round does not succeed', function () {
  assert.notEqual(this[SLUG].Finish, null, 'a stream without init finished as a success');
});
