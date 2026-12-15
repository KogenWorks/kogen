'use strict';

const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { spawnSync } = require('node:child_process');

const slug = 'kogen-receipt-reject-nonlocal-run-id-v2';
const cli = path.resolve(__dirname, '../../cli');
const test = 'TestAcceptanceClaudeCodeReceiptRunIDs';
const observer = path.join(__dirname, `${slug}__driver/observe_test.go`);

function observe(valid, version, source, ids, replacement) {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), `${slug}-`));
  try {
    const existing = path.join(cli, 'receipt.go');
    const files = { [path.join(cli, 'acceptance_receipt_run_ids_test.go')]: observer };
    let receipt = existing;
    if (replacement !== undefined) {
      receipt = path.join(dir, 'receipt.go');
      fs.writeFileSync(receipt, replacement);
      files[existing] = receipt;
    }
    const overlay = path.join(dir, 'overlay.json');
    fs.writeFileSync(overlay, JSON.stringify({ Replace: files }));
    const args = ['test', '-overlay', overlay, '-json', '-count=1', '-run', `^${test}$`, 'receipt.go', 'acceptance_receipt_run_ids_test.go', '-args', '--', receipt, valid, version, source, JSON.stringify(ids)];
    const run = spawnSync('go', args, {
      cwd: cli,
      encoding: 'utf8',
      env: { ...process.env, GOTOOLCHAIN: 'local', GOPROXY: 'off', GOSUMDB: 'off' },
    });
    const detail = `go ${args.join(' ')} in cli: ${test}, got exit ${run.status}, signal ${run.signal}\n${run.stdout}${run.stderr}`;
    if (run.error) throw new Error(detail, { cause: run.error });
    let events;
    try {
      events = run.stdout.trim().split('\n').filter(Boolean).map(line => JSON.parse(line));
    } catch (error) {
      throw new Error(detail, { cause: error });
    }
    const named = events.filter(event => event.Package === 'command-line-arguments' && event.Test === test);
    const actions = named.filter(event => event.Action !== 'output').map(event => event.Action).join(',');
    const subpasses = events.filter(event => event.Test?.startsWith(`${test}/`) && event.Action === 'pass');
    if (run.status === 0 && actions === 'run,pass' && subpasses.length === ids.length) return { passed: true, detail };
    if (run.status === 1 && actions === 'run,fail') {
      const failures = events.filter(event => (event.Test === test || event.Test?.startsWith(`${test}/`)) &&
        /receipt guard absent:|stamp error: got |protected result .*: got |valid result fields: got /.test(event.Output));
      if (failures.length > 0) {
        return { passed: false, detail: `${test} (go test receipt.go with its observer, exit 1): ${failures[0].Output.trim()}\n${detail}` };
      }
    }
    throw new Error(`${detail}\n${test}: incomplete or absent run, got actions ${actions || 'none'} and ${subpasses.length} passing cases; want one completed result for the named test`);
  } finally {
    fs.rmSync(dir, { recursive: true, force: true });
  }
}

if (require.main === module) {
  const mode = process.argv[2];
  const controls = JSON.parse(fs.readFileSync(path.resolve(__dirname, `../../.kogen/intents/${slug}/controls.json`), 'utf8'));
  const cases = ['', '.', '..', '../outside', '/abs', 'nested/run'];
  if (mode === 'good') {
    const result = observe('run-1', '2.1.318', 'pinned', cases, controls.correct.files['cli/receipt.go']);
    if (!result.passed) throw new Error(result.detail);
    console.log('Accepted the guard and both receipt fields');
  } else if (mode === 'bad') {
    const markers = ['stamp error: got ', 'valid result fields: got '];
    for (const [i, marker] of markers.entries()) {
      const result = observe('run-1', '2.1.318', 'pinned', cases, controls.wrong[i].files['cli/receipt.go']);
      if (result.passed || !result.detail.includes(marker)) throw new Error(result.detail);
    }
    console.log('Rejected an error on ignored IDs and a missing receipt field');
    process.exitCode = 1;
  } else {
    throw new Error(`${test}: expected good or bad observer control`);
  }
} else {
  const { Then } = require('@cucumber/cucumber');
  Then(`${slug}: stamping the following ignored IDs leaves out-of-scope receipts unchanged and stamps {string} with claude_code_version {string} and claude_code_source {string}`,
    { timeout: 120000 }, (valid, version, source, table) => {
      const result = observe(valid, version, source, table.rows().map(([id]) => JSON.parse(id)));
      assert.ok(result.passed, result.detail);
    });
}
