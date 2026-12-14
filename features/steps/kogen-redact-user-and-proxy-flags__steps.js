'use strict';

const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { spawnSync } = require('node:child_process');

const slug = 'kogen-redact-user-and-proxy-flags';
const cli = path.resolve(__dirname, '../../cli');
const pkg = './internal/claudecode';
const test = 'TestAcceptanceUserProxySummaries';

function observe(rows) {
  const temp = fs.mkdtempSync(path.join(os.tmpdir(), `${slug}-`));
  try {
    const fixture = path.join(temp, 'commands.json');
    const overlay = path.join(temp, 'overlay.json');
    const binary = path.join(temp, 'summaries.test');
    const virtual = path.join(cli, pkg, 'acceptance_user_proxy_summaries_test.go');
    const driver = path.join(__dirname, `${slug}__driver/observe_test.go`);
    fs.writeFileSync(fixture, JSON.stringify(rows));
    fs.writeFileSync(overlay, JSON.stringify({ Replace: { [virtual]: driver } }));
    const env = { ...process.env, GOTOOLCHAIN: 'local', GOPROXY: 'off', GOSUMDB: 'off', KOGEN_USER_PROXY_SUMMARY_FIXTURE: fixture };
    function run(command, args) {
      const result = spawnSync(command, args, { cwd: cli, env, encoding: 'utf8' });
      const detail = `${test} (${pkg}): ${command} ${args.join(' ')} got exit ${result.status}, signal ${result.signal}\n${result.stdout}${result.stderr}`;
      if (result.error) throw new Error(detail, { cause: result.error });
      return { result, detail };
    }
    const build = run('go', ['test', '-c', '-overlay', overlay, '-o', binary, pkg]);
    if (build.result.status !== 0) throw new Error(`${build.detail}\nWant the test binary to compile.`);
    const { result, detail } = run(binary, ['-test.v', '-test.run', `^${test}$`]);
    const ran = result.stdout.split('\n').includes(`=== RUN   ${test}`);
    if (ran && result.status === 0 && result.stdout.includes(`\n--- PASS: ${test} (`)) return { passed: true, detail };
    if (ran && result.status === 1 && result.stdout.includes(`\n--- FAIL: ${test} (`) && result.stdout.includes(`${test}: summary mismatch`)) return { passed: false, detail };
    throw new Error(`${detail}\nWant ${test} to run to completion with a pass or a summary mismatch, not an absent, skipped, or aborted test.`);
  } finally {
    fs.rmSync(temp, { recursive: true, force: true });
  }
}

if (require.main === module) {
  const mode = process.argv[2];
  if (mode !== 'good' && mode !== 'bad') throw new Error(`${test} (${pkg}): got ${mode}, want good or bad observer control`);
  const observed = observe([
    { input: 'curl -u user:s3cr3t', summary: mode === 'good' ? 'curl -u user:[redacted]' : 'curl -u [redacted]' },
    { input: 'curl --user-agent=client:version', summary: 'curl --user-agent=client:version' },
  ]);
  console.log(observed.passed ? 'Command summaries matched' : 'Command summary mismatch detected');
  process.exitCode = observed.passed ? 0 : 1;
} else {
  const { Then } = require('@cucumber/cucumber');
  Then(`${slug}: Bash tool argument summaries contain exactly the following commands`, { timeout: 120000 }, function (table) {
    const observed = observe(table.hashes());
    if (!observed.passed) throw new Error(observed.detail);
  });
}
