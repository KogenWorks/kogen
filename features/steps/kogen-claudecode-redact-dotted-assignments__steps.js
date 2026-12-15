'use strict';

const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { spawnSync } = require('node:child_process');

const slug = 'kogen-claudecode-redact-dotted-assignments';
const test = 'TestAcceptanceDottedAssignmentSummaries';
const cli = path.resolve(__dirname, '../../cli');
const pkg = './internal/claudecode';

function observe(rows) {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), `${slug}-`));
  try {
    const overlay = path.join(dir, 'overlay.json');
    const binary = path.join(dir, 'summaries.test');
    const virtual = path.join(cli, pkg, 'acceptance_dotted_assignment_summaries_test.go');
    const driver = path.join(__dirname, `${slug}__driver/observe_test.go`);
    fs.writeFileSync(overlay, JSON.stringify({ Replace: { [virtual]: driver } }));
    const env = { ...process.env, GOTOOLCHAIN: 'local', GOPROXY: 'off', GOSUMDB: 'off' };
    function run(command, args, input) {
      const result = spawnSync(command, args, { cwd: cli, env, input, encoding: 'utf8' });
      const detail = `${test} (${pkg}): ${command} ${args.join(' ')} got exit ${result.status}, signal ${result.signal}\n${result.stdout}${result.stderr}`;
      if (result.error) throw new Error(detail, { cause: result.error });
      return { result, detail };
    }
    const build = run('go', ['test', '-c', '-overlay', overlay, '-o', binary, pkg]);
    if (build.result.status !== 0) throw new Error(`${build.detail}\nWant the test binary to compile.`);
    const { result, detail } = run(binary, ['-test.v', '-test.run', `^${test}$`], JSON.stringify(rows));
    const ran = result.stdout.split('\n').includes(`=== RUN   ${test}`);
    if (ran && result.status === 0 && result.stdout.includes(`\n--- PASS: ${test} (`)) return null;
    if (ran && result.status === 1 && result.stdout.includes(`\n--- FAIL: ${test} (`) && result.stdout.includes(`${test}: summary mismatch`)) return detail;
    throw new Error(`${detail}\nWant ${test} to run to completion, not be absent, skipped, or aborted.`);
  } finally {
    fs.rmSync(dir, { recursive: true, force: true });
  }
}

if (require.main === module) {
  const mismatch = observe(JSON.parse(fs.readFileSync(0, 'utf8')));
  console.log(mismatch === null ? 'Command summaries matched' : 'Command summary mismatch detected');
  process.exitCode = mismatch === null ? 0 : 1;
} else {
  const { Then } = require('@cucumber/cucumber');
  Then(`${slug}: assignment command summaries match exactly`, { timeout: 120000 }, function (table) {
    const mismatch = observe(table.hashes());
    if (mismatch !== null) throw new Error(mismatch);
  });
}
