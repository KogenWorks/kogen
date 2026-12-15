'use strict';

const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { spawnSync } = require('node:child_process');

const slug = 'kogen-claudecode-redact-attached-headers';
const test = 'TestAcceptanceAttachedHeaderSummary';
const pkg = './internal/claudecode';
const cwd = path.resolve(__dirname, '../../cli');

function observe(input, want) {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), `${slug}-`));
  try {
    const overlay = path.join(dir, 'overlay.json');
    const binary = path.join(dir, 'summary.test');
    const target = path.join(cwd, pkg, 'acceptance_attached_header_summary_test.go');
    const driver = path.join(__dirname, `${slug}__driver/observe_test.go`);
    fs.writeFileSync(overlay, JSON.stringify({ Replace: { [target]: driver } }));
    const env = { ...process.env, GOTOOLCHAIN: 'local', GOPROXY: 'off', GOSUMDB: 'off' };
    function run(command, args, stdin) {
      const result = spawnSync(command, args, { cwd, env, input: stdin, encoding: 'utf8' });
      const detail = `${test} (${pkg}): ${command} ${args.join(' ')} got exit ${result.status}, signal ${result.signal}\n${result.stdout}${result.stderr}`;
      if (result.error) throw new Error(`${detail}\nWant the process to run.`, { cause: result.error });
      return { result, detail };
    }
    const build = run('go', ['test', '-c', '-overlay', overlay, '-o', binary, pkg]);
    if (build.result.status !== 0) throw new Error(`${build.detail}\nWant the test binary to compile.`);
    const { result, detail } = run(binary, ['-test.v', '-test.run', `^${test}$`], JSON.stringify({ input, want }));
    const ran = result.stdout.split('\n').includes(`=== RUN   ${test}`);
    if (ran && result.status === 0 && result.stdout.includes(`\n--- PASS: ${test} (`)) return null;
    if (ran && result.status === 1 && result.stdout.includes(`\n--- FAIL: ${test} (`) && result.stdout.includes(`${test}: summary mismatch`)) return detail;
    throw new Error(`${detail}\nWant ${test} to run to completion, not be absent, skipped, or aborted.`);
  } finally {
    fs.rmSync(dir, { recursive: true, force: true });
  }
}

if (require.main === module) {
  const { input, want } = JSON.parse(fs.readFileSync(0, 'utf8'));
  const mismatch = observe(input, want);
  console.log(mismatch === null ? 'Command summary matched' : 'Command summary mismatch detected');
  process.exitCode = mismatch === null ? 0 : 1;
} else {
  const { Given, Then } = require('@cucumber/cucumber');
  Given(`${slug}: a tool command`, function (command) {
    this.attachedHeaderCommand = command;
  });
  Then(`${slug}: the logged command equals`, { timeout: 120000 }, function (want) {
    const mismatch = observe(this.attachedHeaderCommand, want);
    if (mismatch !== null) throw new Error(mismatch);
  });
}
