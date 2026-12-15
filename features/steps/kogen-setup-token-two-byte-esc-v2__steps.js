'use strict';

const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { spawnSync } = require('node:child_process');

const slug = 'kogen-setup-token-two-byte-esc-v2';
const test = 'TestAcceptanceSetupTokenTwoByteESC';
const pkg = './internal/claudecode';
const cli = path.resolve(__dirname, '../../cli');

function observe(cases) {
  const temp = fs.mkdtempSync(path.join(os.tmpdir(), `${slug}-`));
  try {
    const overlay = path.join(temp, 'overlay.json');
    const virtual = path.join(cli, pkg, 'acceptance_setup_token_two_byte_esc_test.go');
    const driver = path.join(__dirname, `${slug}__driver/observe_test.go`);
    fs.writeFileSync(overlay, JSON.stringify({ Replace: { [virtual]: driver } }));
    const args = ['test', '-overlay', overlay, '-count=1', '-v', '-run', `^${test}$`, pkg];
    const run = spawnSync('go', args, {
      cwd: cli,
      env: { ...process.env, GOTOOLCHAIN: 'local', GOPROXY: 'off', GOSUMDB: 'off', KOGEN_SETUP_TOKEN_TWO_BYTE_CASES: JSON.stringify(cases) },
      encoding: 'utf8',
    });
    const detail = `go test ${pkg}, required ${test}: exit ${run.status}, signal ${run.signal}\n${run.stdout}${run.stderr}`;
    if (run.error) throw new Error(detail, { cause: run.error });
    const ran = run.stdout.split('\n').includes(`=== RUN   ${test}`);
    if (ran && run.status === 0 && run.stdout.includes(`\n--- PASS: ${test} (`)) return null;
    if (ran && run.status === 1 && run.stdout.includes(`\n--- FAIL: ${test} (`) && run.stdout.includes('setup-token result mismatch (')) return detail;
    throw new Error(`${detail}\nWant the named test to complete, not be absent, skipped, or aborted.`);
  } finally {
    fs.rmSync(temp, { recursive: true, force: true });
  }
}

if (require.main === module) {
  const mode = process.argv[2];
  if (mode !== 'good' && mode !== 'bad') throw new Error('Want good or bad observer control');
  const mismatch = observe([
    { name: 'wrapped', screen: 'Your OAuth token:\n  fake-\x1b[0m\r\n  token_123\n', want: 'fake-token_123' },
    { name: 'invalid', screen: 'Your OAuth token:\n  fake-token_123!\n', want: mode === 'good' ? '' : 'fake-token_123' },
  ]);
  console.log(mismatch === null ? 'Exact parser results matched' : 'Wrong parser result rejected');
  process.exitCode = mismatch === null ? 0 : 1;
} else {
  const { Then } = require('@cucumber/cucumber');
  Then(`${slug}: the parser returns the exact token for each setup message`, { timeout: 120000 }, function (json) {
    const mismatch = observe(JSON.parse(json));
    if (mismatch !== null) throw new Error(mismatch);
  });
}
