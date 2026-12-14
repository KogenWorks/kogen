'use strict';

const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { spawnSync } = require('node:child_process');

const slug = 'kogen-hook-dangling-link-real-parent';
const cli = path.resolve(__dirname, '../../cli');
const pkg = './internal/claudecode';
const test = 'TestAcceptanceResolveRealPath';
const driver = path.join(__dirname, `${slug}__driver/observe_test.go`);

function observe(input, target, expected) {
  const temp = fs.mkdtempSync(path.join(os.tmpdir(), `${slug}-`));
  try {
    const root = fs.realpathSync(temp);
    fs.mkdirSync(path.join(root, 'sub/dir'), { recursive: true });
    fs.mkdirSync(path.join(root, 'sub/protected'));
    fs.writeFileSync(path.join(root, 'sub/existing.txt'), '');
    fs.symlinkSync('sub/dir', path.join(root, 'alias'));
    const requested = path.join(root, input);
    if (target !== null) {
      const payload = target.startsWith('$ROOT/') ? path.join(root, target.slice(6)) : target;
      fs.symlinkSync(payload, requested);
    }
    const overlay = path.join(root, 'overlay.json');
    const virtual = path.join(cli, 'internal/claudecode/acceptance_resolve_real_path_test.go');
    fs.writeFileSync(overlay, JSON.stringify({ Replace: { [virtual]: driver } }));
    const args = ['test', '-overlay', overlay, '-run', `^${test}$`, '-count=1', '-json', pkg];
    const run = spawnSync('go', args, {
      cwd: cli,
      env: { ...process.env, KOGEN_ACCEPTANCE_RESOLVE_REAL_INPUT: requested, KOGEN_ACCEPTANCE_RESOLVE_REAL_WANT: path.join(root, expected), GOPROXY: 'off', GOSUMDB: 'off', GOTOOLCHAIN: 'local' },
      encoding: 'utf8',
    });
    const context = `go ${args.join(' ')} (${test}, input ${input}): exit ${run.status}, signal ${run.signal}\n${run.stdout}${run.stderr}`;
    if (run.error) throw new Error(context, { cause: run.error });
    const events = run.stdout.trim().split('\n').filter(Boolean).map(line => JSON.parse(line));
    const named = events.filter(event => event.Test === test);
    if (named.filter(event => event.Action === 'run').length === 1) {
      if (run.status === 0 && named.filter(event => event.Action === 'pass').length === 1) {
        return { passed: true, context };
      }
      if (run.status === 1 && named.filter(event => event.Action === 'fail').length === 1) {
        const mismatch = named.find(event => event.Action === 'output' && event.Output.includes('resolveReal path mismatch: got '));
        if (mismatch) return { passed: false, context: `${context}\n${mismatch.Output.trim()}` };
      }
    }
    throw new Error(`${context}\n${test}: got an absent, skipped, or incomplete run, want exactly one pass or path mismatch`);
  } finally {
    fs.rmSync(temp, { recursive: true, force: true });
  }
}

function verify(input, target, expected) {
  const result = observe(input, target, expected);
  if (!result.passed) throw new Error(result.context);
}

if (require.main === module) {
  const control = process.argv[2];
  if (control !== 'good' && control !== 'bad') throw new Error('Expected good or bad observer control');
  const cases = [
    ['outside', 'sub/dir/link', '../missing.txt', 'sub/missing.txt'],
    ['inside', 'sub/dir/link', '../protected/missing.txt', 'sub/protected/missing.txt'],
    ['absolute', 'alias/link', '$ROOT/sub/missing.txt', 'sub/missing.txt'],
    ['non-dangling', 'alias/link', '../existing.txt', 'sub/existing.txt'],
    ['missing', 'sub/dir/rest/missing.txt', null, 'sub/dir/rest/missing.txt'],
  ];
  let rejected = 0;
  for (const [label, input, target, expected] of cases) {
    const result = observe(input, target, control === 'good' ? expected : `${expected}.wrong`);
    if (result.passed !== (control === 'good')) throw new Error(result.context);
    console.log(`${label}: ${result.passed ? 'path accepted' : 'wrong path rejected'}`);
    if (!result.passed) rejected++;
  }
  process.exitCode = rejected ? 1 : 0;
} else {
  const { Then } = require('@cucumber/cucumber');
  Then(`${slug}: resolving {string} with link target {string} returns {string} under the real fixture root`,
    { timeout: 120000 }, verify);
  Then(`${slug}: resolving {string} without a final symlink returns {string} under the real fixture root`,
    { timeout: 120000 }, (input, expected) => verify(input, null, expected));
}
