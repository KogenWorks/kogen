'use strict';

const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { spawnSync } = require('node:child_process');

const slug = 'kogen-claudecode-redact-empty-secret';
const cli = path.resolve(__dirname, '../../cli');
const pkg = './internal/claudecode';
const test = 'TestAcceptanceRedactWriterOutput';

function observe(fixture) {
  const temp = fs.mkdtempSync(path.join(os.tmpdir(), `${slug}-`));
  try {
    const overlay = path.join(temp, 'overlay.json');
    const binary = path.join(temp, 'claudecode.test');
    const virtual = path.join(cli, pkg, 'acceptance_redact_writer_output_test.go');
    const driver = path.join(__dirname, `${slug}__driver/observe_test.go`);
    fs.writeFileSync(overlay, JSON.stringify({ Replace: { [virtual]: driver } }));
    const env = { ...process.env, GOTOOLCHAIN: 'local', GOPROXY: 'off', GOSUMDB: 'off' };
    function run(command, args, input) {
      const result = spawnSync(command, args, { cwd: cli, env, encoding: 'utf8', input });
      const detail = `${test} (${pkg}): ${command} ${args.join(' ')} got exit ${result.status}, signal ${result.signal}\n${result.stdout ?? ''}${result.stderr ?? ''}`;
      if (result.error) throw new Error(detail, { cause: result.error });
      return { result, detail };
    }
    const build = run('go', ['test', '-c', '-overlay', overlay, '-o', binary, pkg]);
    if (build.result.status !== 0) throw new Error(`${build.detail}\nWant the observer to compile.`);
    const { result, detail } = run(binary, ['-test.v', '-test.run', `^${test}$`], JSON.stringify(fixture));
    const ran = result.stdout.split('\n').includes(`=== RUN   ${test}`);
    if (ran && result.status === 0 && result.stdout.includes(`\n--- PASS: ${test} (`)) return { outcome: 'match', detail };
    if (ran && result.status === 1 && result.stdout.includes(`\n--- FAIL: ${test} (`) && result.stdout.includes(`${test}: output mismatch:`)) return { outcome: 'mismatch', detail };
    if (ran && result.status === 2 && /^panic: /m.test(result.stderr)) return { outcome: 'panic', detail };
    throw new Error(`${detail}\nWant the observer to report a pass, an output mismatch, or a writer panic.`);
  } finally {
    fs.rmSync(temp, { recursive: true, force: true });
  }
}

if (require.main === module) {
  const mode = process.argv[2];
  if (mode !== 'good' && mode !== 'bad') throw new Error(`${test} (${pkg}): got ${mode}, want good or bad observer control`);
  const observed = observe({ secret: 'token', mark: '[redacted]', chunks: ['token beginning token to', 'ken tail'], want: mode === 'good' ? '[redacted] beginning [redacted] [redacted] tail' : '[redacted] beginning [redacted] token tail' });
  if (observed.outcome === 'panic') throw new Error(observed.detail);
  console.log(observed.outcome === 'match' ? 'Redact writer output matched' : 'Redact writer output mismatch detected');
  process.exitCode = observed.outcome === 'match' ? 0 : 1;
} else {
  const { Then } = require('@cucumber/cucumber');
  Then(`${slug}: redacting secret {string} with marker {string} writes {string} after these chunks are written and flushed`, { timeout: 120000 }, function (secret, mark, want, table) {
    const observed = observe({ secret, mark, want, chunks: table.raw().map(([chunk]) => chunk) });
    assert.equal(observed.outcome, 'match', `${observed.detail}\nWant the exact bytes after write and flush without panicking.`);
  });
}
