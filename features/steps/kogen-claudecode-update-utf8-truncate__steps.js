'use strict';

const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { spawnSync } = require('node:child_process');

const slug = 'kogen-claudecode-update-utf8-truncate';
const cli = path.resolve(__dirname, '../../cli');
const pkg = './internal/claudecode';
const test = 'TestAcceptanceLatestResponse';

function observe(cases) {
  const temp = fs.mkdtempSync(path.join(os.tmpdir(), `${slug}-`));
  try {
    const overlay = path.join(temp, 'overlay.json');
    const target = path.join(cli, 'internal/claudecode/acceptance_latest_response_test.go');
    const driver = path.join(__dirname, `${slug}__driver/observe_test.go`);
    fs.writeFileSync(overlay, JSON.stringify({ Replace: { [target]: driver } }));
    const args = ['test', '-json', '-count=1', '-overlay', overlay, '-run', `^${test}$`, pkg];
    const run = spawnSync('go', args, {
      cwd: cli,
      encoding: 'utf8',
      env: { ...process.env, GOPROXY: 'off', GOSUMDB: 'off', GOTOOLCHAIN: 'local', KOGEN_ACCEPTANCE_LATEST_CASES: JSON.stringify(cases) },
    });
    const detail = `go ${args.join(' ')}: ${test}, exit ${run.status}, signal ${run.signal}\n${run.stdout}${run.stderr}`;
    if (run.error) throw new Error(detail, { cause: run.error });
    const events = run.stdout.trim().split('\n').filter(Boolean).map((line) => JSON.parse(line));
    const finished = events.find((event) => event.Test === test && ['pass', 'fail', 'skip'].includes(event.Action));
    if (run.status === 0 && finished?.Action === 'pass') return { passed: true, detail };
    const mismatches = events.filter((event) => event.Test?.startsWith(`${test}/`) && event.Output?.includes('lookupLatest: got ('));
    if (run.status === 1 && finished?.Action === 'fail' && mismatches.length) return { passed: false, detail, mismatches };
    throw new Error(`${detail}\n${test} did not finish with a pass or a lookupLatest outcome mismatch`);
  } finally {
    fs.rmSync(temp, { recursive: true, force: true });
  }
}

if (require.main === module) {
  const mode = process.argv[2];
  assert.ok(mode === 'good' || mode === 'bad', `${test}: expected good or bad control for ${pkg}`);
  const cases = [
    { name: 'malformed', body: 'ééé', snippet: mode === 'good' ? 'ééé' : '\\xc3...' },
    { name: 'version', body: '2.1.319', version: mode === 'good' ? '2.1.319' : '2.1.318' },
  ];
  const result = observe(cases);
  if (mode === 'good') {
    assert.ok(result.passed, result.detail);
    console.log(`${test}: both expected outcomes accepted`);
  } else {
    assert.deepEqual(result.mismatches?.map((event) => event.Test), cases.map(({ name }) => `${test}/${name}`), result.detail);
    console.log(`${test}: both incorrect expectations rejected`);
    process.exitCode = 1;
  }
} else {
  const { Given, Then } = require('@cucumber/cucumber');
  Given(`${slug}: these successful latest endpoint responses`, function (doc) {
    this.latestCases = JSON.parse(doc);
  });
  Then(`${slug}: the lookup returns exactly the specified version or refusal for each response`, { timeout: 120000 }, function () {
    const result = observe(this.latestCases);
    assert.ok(result.passed, result.detail);
  });
}
