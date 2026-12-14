'use strict';

const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { spawnSync } = require('node:child_process');

const slug = 'kogen-redact-dotted-secret-names';
const test = 'TestAcceptanceDottedCommandSummaries';
const cli = path.resolve(__dirname, '../../cli');
const pkg = './internal/claudecode';

function observe(rows) {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), `${slug}-`));
  try {
    const overlay = path.join(dir, 'overlay.json');
    const binary = path.join(dir, 'summaries.test');
    const virtual = path.join(cli, pkg, 'acceptance_dotted_command_summaries_test.go');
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
    if (ran && result.status === 0 && result.stdout.includes(`\n--- PASS: ${test} (`)) return { matched: true, detail };
    if (ran && result.status === 1 && result.stdout.includes(`\n--- FAIL: ${test} (`) && result.stdout.includes(`${test}: summary mismatch`)) return { matched: false, detail };
    throw new Error(`${detail}\nWant ${test} to run to completion, not be absent, skipped, or aborted.`);
  } finally {
    fs.rmSync(dir, { recursive: true, force: true });
  }
}

if (require.main === module) {
  const mode = process.argv[2];
  if (mode !== 'good' && mode !== 'bad') throw new Error(`${test} (${pkg}): got ${mode}, want good or bad observer control`);
  const observed = observe([
    { input: '--log.level info', summary: mode === 'good' ? '--log.level info' : '--log.level [redacted]' },
    { input: '"app.name": "demo"', summary: mode === 'good' ? '"app.name": "demo"' : '"app.name": "[redacted]"' },
  ]);
  console.log(observed.matched ? 'Command summaries matched' : 'Command summary mismatch detected');
  process.exitCode = observed.matched ? 0 : 1;
} else {
  const { Then } = require('@cucumber/cucumber');
  Then(`${slug}: tool command summaries match exactly`, { timeout: 120000 }, function (table) {
    const observed = observe(table.hashes());
    if (!observed.matched) throw new Error(observed.detail);
  });
}
