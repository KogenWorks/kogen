'use strict';

const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { spawnSync } = require('node:child_process');

const slug = 'run-record-is-specified-and-linked';
const repoRoot = path.resolve(__dirname, '../..');
const cli = path.join(repoRoot, 'cli');
const test = 'TestAcceptanceRunRecord';
const driver = path.join(__dirname, `${slug}__driver/observe_test.go`);

function observe(mode, extraArgs = []) {
  const temp = fs.mkdtempSync(path.join(os.tmpdir(), `${slug}-`));
  try {
    const overlay = path.join(temp, 'overlay.json');
    const virtual = path.join(cli, 'zz_acceptance_run_record_test.go');
    fs.writeFileSync(overlay, JSON.stringify({ Replace: { [virtual]: driver } }));
    const args = ['test', '-overlay', overlay, '-json', '-count=1', '-run', `^${test}$`, '.', '-args', '--', mode, ...extraArgs];
    const run = spawnSync('go', args, {
      cwd: cli,
      encoding: 'utf8',
      env: { ...process.env, GOFLAGS: '-buildvcs=false', GOTOOLCHAIN: 'local', GOPROXY: 'off', GOSUMDB: 'off' },
    });
    const detail = `go ${args.join(' ')} in cli (${test}, ${mode}): got exit ${run.status}, signal ${run.signal}\n${run.stdout}${run.stderr}`;
    if (run.error) throw new Error(detail, { cause: run.error });
    let events;
    try {
      events = run.stdout.trim().split('\n').filter(Boolean).map(line => JSON.parse(line));
    } catch (error) {
      throw new Error(detail, { cause: error });
    }
    const named = events.filter(event => event.Package === 'kogen' && event.Test === test);
    const actions = named.filter(event => event.Action !== 'output').map(event => event.Action).join(',');
    if (run.status === 0 && actions === 'run,pass') return { passed: true, detail };
    if (run.status === 1 && actions === 'run,fail' && events.some(event =>
      (event.Test === test || event.Test?.startsWith(`${test}/`)) && event.Output?.includes('run-record observation mismatch:'))) {
      return { passed: false, detail };
    }
    throw new Error(`${detail}\n${test}: got ${actions || 'no test events'}, want one completed pass or run-record observation mismatch`);
  } finally {
    fs.rmSync(temp, { recursive: true, force: true });
  }
}

function verify(mode, extraArgs = []) {
  const result = observe(mode, extraArgs);
  if (!result.passed) throw new Error(result.detail);
}

if (require.main === module) {
  const mode = process.argv[2];
  if (mode === 'good') {
    verify('refused-build');
    verify('spec-control-good');
    console.log('Observed baseline refusal without run and accepted complete run-record specification');
  } else if (mode === 'bad') {
    const result = observe('spec-control-bad');
    if (result.passed) throw new Error(result.detail);
    console.log('Rejected run-record specification missing a standard event field');
    process.exitCode = 1;
  } else {
    throw new Error(`${test}: got ${mode}, want good or bad observer control`);
  }
} else {
  const { Then } = require('@cucumber/cucumber');

  Then(`${slug}: after a scripted Build lands {string} its build stage result has run equal to build_id and the run_start kogen_version matches kogen version`,
    { timeout: 120000 }, intentSlug => verify('build-land', [intentSlug]));

  Then(`${slug}: after a scripted Shape for {string} its shape stage result has run naming a record whose run_start has command {string} and intent {string}`,
    { timeout: 120000 }, (intentSlug, command, expectedIntent) => verify('shape-run', [intentSlug, command, expectedIntent]));

  Then(`${slug}: an unapproved Build refusal for {string} writes a build stage result without run`,
    { timeout: 120000 }, intentSlug => verify('refused-build', [intentSlug]));

  Then(`${slug}: {string} exists, contains the owner no-telemetry sentence, and names every standard event and field emitted by a scripted Build and Shape`,
    { timeout: 120000 }, docPath => verify('spec-coverage', [docPath]));

  Then(`${slug}: LOOP-10 and REV-7 both contain {string}`,
    { timeout: 120000 }, expectedPath => verify('spec-prose-links', [expectedPath]));
}
