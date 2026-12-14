'use strict';

const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { spawnSync } = require('node:child_process');

const slug = 'kogen-setup-token-ansi-escapes';
const cli = path.resolve(__dirname, '../../cli');
const driver = path.join(__dirname, `${slug}__driver/observe_test.go`);
const test = 'TestAcceptanceSetupTokenANSI';

function observe(mode, { inputs, expected }) {
  const temp = fs.mkdtempSync(path.join(os.tmpdir(), `${slug}-`));
  try {
    const fixture = path.join(temp, 'input.json');
    const overlay = path.join(temp, 'overlay.json');
    const virtual = path.join(cli, 'internal/claudecode/acceptance_setup_token_ansi_test.go');
    fs.writeFileSync(fixture, JSON.stringify({ mode, inputs, expected }));
    fs.writeFileSync(overlay, JSON.stringify({ Replace: { [virtual]: driver } }));
    const args = ['test', '-overlay', overlay, '-run', `^${test}$`, '-count=1', '-v', './internal/claudecode'];
    const run = spawnSync('go', args, {
      cwd: cli,
      env: { ...process.env, KOGEN_SETUP_TOKEN_ANSI_FIXTURE: fixture, GOPROXY: 'off', GOSUMDB: 'off', GOTOOLCHAIN: 'local' },
      encoding: 'utf8',
    });
    const context = `go test ./internal/claudecode: ${test} (${mode}); exit ${run.status}, signal ${run.signal}\n${run.stdout}${run.stderr}`;
    if (run.error) throw new Error(context, { cause: run.error });
    const ran = new RegExp(`^=== RUN +${test}$`, 'm').test(run.stdout);
    const pass = new RegExp(`^--- PASS: ${test} \\(`, 'm').test(run.stdout);
    const fail = new RegExp(`^--- FAIL: ${test} \\(`, 'm').test(run.stdout);
    if (ran && pass && run.status === 0) return { passed: true, context };
    const mismatch = new RegExp(`${mode} case [0-9]+: got .+, want .+`, 'm').test(run.stdout);
    if (ran && fail && mismatch && run.status === 1) return { passed: false, context };
    throw new Error(`${context}\n${test} did not complete with a pass or an output mismatch (absent, skipped, or runner error)`);
  } finally {
    fs.rmSync(temp, { recursive: true, force: true });
  }
}

function verify(mode, fixture) {
  const result = observe(mode, fixture);
  assert.ok(result.passed, result.context);
}

if (require.main === module) {
  const control = process.argv[2];
  assert.ok(control === 'good' || control === 'bad');
  const good = control === 'good';
  const fixtures = {
    screen: {
      inputs: [[good ? 'Prompt\nYour OAuth' : 'Prompt\nUnexpected visible line\nYour OAuth', ' token:\n  fake-control\n']],
      expected: ['Prompt\n'],
    },
    parser: {
      inputs: [[good ? 'Your OAuth token:\n  fake-control \n' : 'Your OAuth token:\n  fake-controlX \n']],
      expected: ['fake-control'],
    },
  };
  let mismatches = 0;
  for (const [mode, fixture] of Object.entries(fixtures)) {
    const result = observe(mode, fixture);
    console.log(`${mode}: ${result.passed ? 'expected output observed' : 'wrong output rejected'}`);
    if (!result.passed) mismatches++;
  }
  process.exitCode = mismatches ? 1 : 0;
} else {
  const { Then } = require('@cucumber/cucumber');
  Then(`${slug}: the token screen forwards exactly the expected output for each sequence of writes`, { timeout: 120000 }, function (json) {
    verify('screen', JSON.parse(json));
  });
  Then(`${slug}: the parser returns exactly the expected token for each setup message`, { timeout: 120000 }, function (json) {
    verify('parser', JSON.parse(json));
  });
}
