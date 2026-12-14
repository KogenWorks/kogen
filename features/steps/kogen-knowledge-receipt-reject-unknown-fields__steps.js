'use strict';

const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { spawnSync } = require('node:child_process');

const slug = 'kogen-knowledge-receipt-reject-unknown-fields';
const cli = path.resolve(__dirname, '../../cli');
const test = 'TestReproKnowledgeReceiptValidation';
const driver = path.join(__dirname, `${slug}__driver/observe_test.go`);

function observe(command, mutation, payload, expected) {
  const temp = fs.mkdtempSync(path.join(os.tmpdir(), `${slug}-`));
  try {
    const overlay = path.join(temp, 'overlay.json');
    const virtual = path.join(cli, 'acceptance_knowledge_receipt_test.go');
    fs.writeFileSync(overlay, JSON.stringify({ Replace: { [virtual]: driver } }));
    const args = ['test', '-overlay', overlay, '-json', '-count=1', '-run', `^${test}$`, '.', '-args', '--', command, mutation, payload, expected];
    const run = spawnSync('go', args, {
      cwd: cli,
      encoding: 'utf8',
      env: {
        ...process.env,
        GOTOOLCHAIN: 'local', GOPROXY: 'off', GOSUMDB: 'off',
      },
    });
    const detail = `go ${args.join(' ')} in cli (${test}, ${command}, ${mutation || 'unmodified'}): got exit ${run.status}, signal ${run.signal}\n${run.stdout}${run.stderr}`;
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
    if (run.status === 1 && actions === 'run,fail' && named.some(event => event.Output?.includes('receipt outcome mismatch: got '))) {
      return { passed: false, detail };
    }
    throw new Error(`${detail}\n${test}: got ${actions || 'no test events'}, want one completed pass or receipt outcome mismatch`);
  } finally {
    fs.rmSync(temp, { recursive: true, force: true });
  }
}

function verify(command, mutation, payload, expected) {
  const result = observe(command, mutation, payload, expected);
  if (!result.passed) throw new Error(result.detail);
}

if (require.main === module) {
  const mode = process.argv[2];
  if (mode === 'good') {
    for (const command of ['approve', 'build', 'resume']) verify(command, '', '', '');
    verify('approve', 'suffix', '{}', 'knowledge receipt does not match the dispatch');
    console.log('Saved receipts and trailing JSON produced the expected outcomes');
  } else if (mode === 'bad') {
    const result = observe('approve', 'suffix', '{}', '');
    if (result.passed) throw new Error(result.detail);
    console.log('Detected that the receipt with trailing JSON did not succeed');
    process.exitCode = 1;
  } else {
    throw new Error(`got ${mode}, want good or bad observer control`);
  }
} else {
  const { Then } = require('@cucumber/cucumber');
  Then(`${slug}: {word} with a saved receipt modified by adding member {string} returns {string}`,
    { timeout: 120000 }, (command, payload, expected) => verify(command, 'member', payload, expected));
  Then(`${slug}: {word} with a saved receipt modified by appending {string} returns {string}`,
    { timeout: 120000 }, (command, payload, expected) => verify(command, 'suffix', payload, expected));
  Then(`${slug}: {word} with an unmodified saved receipt succeeds`,
    { timeout: 120000 }, command => verify(command, '', '', ''));
}
