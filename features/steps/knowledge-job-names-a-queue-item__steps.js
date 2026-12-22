'use strict';

const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { spawnSync } = require('node:child_process');

const slug = 'knowledge-job-names-a-queue-item';
const repoRoot = path.resolve(__dirname, '../..');
const cli = path.join(repoRoot, 'cli');
const test = 'TestAcceptanceKnowledgeQueueItem';
const driver = path.join(__dirname, `${slug}__driver/observe_test.go`);

function observe(mode, extraArgs) {
  const temp = fs.mkdtempSync(path.join(os.tmpdir(), `${slug}-`));
  try {
    const overlay = path.join(temp, 'overlay.json');
    const virtual = path.join(cli, 'acceptance_knowledge_queue_item_test.go');
    fs.writeFileSync(overlay, JSON.stringify({ Replace: { [virtual]: driver } }));
    const args = ['test', '-overlay', overlay, '-json', '-count=1', '-run', `^${test}$`, '.', '-args', '--', mode, ...extraArgs];
    const run = spawnSync('go', args, {
      cwd: cli,
      encoding: 'utf8',
      env: { ...process.env, GOTOOLCHAIN: 'local', GOPROXY: 'off', GOSUMDB: 'off' },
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
      (event.Test === test || event.Test?.startsWith(`${test}/`)) && event.Output?.includes('queue_item observation mismatch:'))) {
      return { passed: false, detail };
    }
    throw new Error(`${detail}\n${test}: got ${actions || 'no test events'}, want one completed pass or queue_item observation mismatch`);
  } finally {
    fs.rmSync(temp, { recursive: true, force: true });
  }
}

function verify(mode, extraArgs) {
  const result = observe(mode, extraArgs);
  if (!result.passed) throw new Error(result.detail);
}

function verifyDocField(relPath, field) {
  const full = path.join(repoRoot, relPath);
  const content = fs.readFileSync(full, 'utf8');
  const heading = '## Dispatcher-provided product knowledge';
  const start = content.indexOf(heading);
  if (start < 0) {
    throw new Error(`${relPath}: missing section ${heading}`);
  }
  const rest = content.slice(start + heading.length);
  const next = rest.search(/\n## /);
  const section = next >= 0 ? rest.slice(0, next) : rest;
  if (!section.includes(`\`${field}\``)) {
    throw new Error(`${relPath}: section "${heading}" does not list \`${field}\``);
  }
}

if (require.main === module) {
  const mode = process.argv[2];
  if (mode === 'good') {
    verify('without-queue-item', ['unexpected_field', 'invalid knowledge job or checkout']);
    verify('invalid-queue-item', ['invalid knowledge job or checkout', JSON.stringify(['"a/b"'])]);
    verify('no-product', ['item-7']);
    console.log('Observed baseline knowledge job acceptance, unknown-field refusal, and invalid-input refusals');
  } else if (mode === 'bad') {
    const result = observe('without-queue-item', ['unexpected_field', '']);
    if (result.passed) throw new Error(result.detail);
    console.log('Rejected false success expectation for an unknown job field');
    process.exitCode = 1;
  } else {
    throw new Error(`${test}: got ${mode}, want good or bad observer control`);
  }
} else {
  const { Then } = require('@cucumber/cucumber');
  Then(`${slug}: prepareKnowledge for shape with queue_item {string} against a local httptest stand-in server succeeds and writes {string} with the stand-in bytes`,
    { timeout: 120000 }, (queueItem, relPath) => verify('shape-queue-item', [queueItem, relPath]));
  Then(`${slug}: prepareKnowledge for shape with the following invalid JSON queue_item values returns {string} and writes no knowledge files`,
    { timeout: 120000 }, (expected, table) => verify('invalid-queue-item', [expected, JSON.stringify(table.rows().map(([v]) => v))]));
  Then(`${slug}: prepareKnowledge for shape with queue_item {string} and no product is refused and writes no knowledge files`,
    { timeout: 120000 }, queueItem => verify('no-product', [queueItem]));
  Then(`${slug}: after approval prepareKnowledge for build with queue_item {string} succeeds with unchanged {string} and refuses when the stand-in serves different picture bytes`,
    { timeout: 120000 }, (queueItem, relPath) => verify('build-queue-item', [queueItem, relPath]));
  Then(`${slug}: prepareKnowledge accepts a job without queue_item and rejects a job with an unknown field {string}`,
    { timeout: 120000 }, unknownField => verify('without-queue-item', [unknownField, 'invalid knowledge job or checkout']));
  Then(`${slug}: {string} documents {string} in the dispatcher knowledge job description`,
    (relPath, field) => verifyDocField(relPath, field));
}
