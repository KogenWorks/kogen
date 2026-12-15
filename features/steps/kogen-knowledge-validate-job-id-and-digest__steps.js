'use strict';

const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { spawnSync } = require('node:child_process');

const slug = 'kogen-knowledge-validate-job-id-and-digest';
const cli = path.resolve(__dirname, '../../cli');
const test = 'TestAcceptanceKnowledgeJobAndReceipt';
const driver = path.join(__dirname, `${slug}__driver/observe_test.go`);

function observe(kind, expected, rows) {
  const temp = fs.mkdtempSync(path.join(os.tmpdir(), `${slug}-`));
  try {
    const overlay = path.join(temp, 'overlay.json');
    const virtual = path.join(cli, 'acceptance_knowledge_job_and_receipt_test.go');
    fs.writeFileSync(overlay, JSON.stringify({ Replace: { [virtual]: driver } }));
    const args = ['test', '-overlay', overlay, '-json', '-count=1', '-run', `^${test}$`, '.', '-args', '--', kind, expected, JSON.stringify(rows)];
    const run = spawnSync('go', args, {
      cwd: cli,
      encoding: 'utf8',
      env: { ...process.env, GOTOOLCHAIN: 'local', GOPROXY: 'off', GOSUMDB: 'off' },
    });
    const detail = `go ${args.join(' ')} in cli (${test}): got exit ${run.status}, signal ${run.signal}\n${run.stdout}${run.stderr}`;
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
      event.Test?.startsWith(`${test}/`) && event.Output?.includes('prepareKnowledge result: got '))) {
      return { passed: false, detail };
    }
    throw new Error(`${detail}\n${test}: got ${actions || 'no test events'}, want one completed pass or prepareKnowledge result mismatch`);
  } finally {
    fs.rmSync(temp, { recursive: true, force: true });
  }
}

function verify(kind, expected, rows) {
  const result = observe(kind, expected, rows);
  if (!result.passed) throw new Error(result.detail);
}

if (require.main === module) {
  const mode = process.argv[2];
  if (mode === 'good') {
    verify('id', 'invalid knowledge job or checkout', ['""']);
    verify('receipt', 'knowledge receipt does not match the dispatch', ['a'.repeat(63)]);
    verify('valid', '', ['"job1"', '"run-20261214"']);
    console.log('Observed real job and receipt rejections and successful receipt reuse');
  } else if (mode === 'bad') {
    const result = observe('receipt', '', ['a'.repeat(63)]);
    if (result.passed) throw new Error(result.detail);
    console.log('Rejected the false success expectation for a short digest');
    process.exitCode = 1;
  } else {
    throw new Error(`${test}: got ${mode}, want good or bad observer control`);
  }
} else {
  const { Then } = require('@cucumber/cucumber');
  Then(`${slug}: each new Shape dispatch with the following JSON job IDs returns {string}`,
    { timeout: 120000 }, (expected, table) => verify('id', expected, table.rows().map(([id]) => id)));
  Then(`${slug}: each matching Shape receipt with the following knowledge_sha256 values returns {string}`,
    { timeout: 120000 }, (expected, table) => verify('receipt', expected, table.rows().map(([digest]) => digest)));
  Then(`${slug}: each following JSON job ID succeeds in Shape and its saved lowercase hexadecimal receipt restores the original request on a follow-up Shape`,
    { timeout: 120000 }, table => verify('valid', '', table.rows().map(([id]) => id)));
}
