'use strict';

const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { spawnSync } = require('node:child_process');

const slug = 'kogen-stage-result-strip-crlf';
const prefix = `${slug}: `;
const cli = path.resolve(__dirname, '../../cli');
const test = 'TestAcceptanceStageResultLineEndings';

function observe(fixture) {
  const tmp = fs.mkdtempSync(path.join(os.tmpdir(), `${slug}-`));
  try {
    const overlay = path.join(tmp, 'overlay.json');
    const output = path.join(tmp, 'results.json');
    const args = ['test', '-overlay', overlay, '-count=1', '-run', `^${test}$`, '.'];
    fs.writeFileSync(overlay, JSON.stringify({ Replace: {
      [path.join(cli, 'zz_acceptance_stage_result_line_endings_test.go')]:
        path.join(__dirname, `${slug}__driver/observe_test.go`),
    } }));
    const run = spawnSync('go', args, {
      cwd: cli,
      encoding: 'utf8',
      env: { ...process.env, KOGEN_CRLF_FIXTURE: JSON.stringify(fixture), KOGEN_CRLF_RESULTS: output },
    });
    const context = `cli: go ${args.join(' ')} (${test}), exit ${run.status}:\n${run.stdout}${run.stderr}`;
    if (run.error || run.status !== 0 || !fs.existsSync(output)) {
      throw new Error(`${context}\n${test}: wanted a completed run with a results file`, { cause: run.error });
    }
    return JSON.parse(fs.readFileSync(output, 'utf8'));
  } finally {
    fs.rmSync(tmp, { force: true, recursive: true });
  }
}

function mismatches(results, rows, endings) {
  const errors = [];
  for (const ending of endings) {
    for (const { name, ...fields } of rows) {
      const key = `${name}/${ending}`;
      for (const [field, value] of Object.entries(fields)) {
        const got = results[key]?.[field];
        const want = value === '' ? undefined : value;
        if (got !== want) errors.push(`cli: ${test} completed; ${key} ${field}: got ${JSON.stringify(got)}, want ${JSON.stringify(want)}`);
      }
    }
  }
  return errors;
}

if (require.main === module) {
  const mode = process.argv[2];
  if (mode !== 'good' && mode !== 'bad') throw new Error('want good or bad');
  const fixture = {
    Next: 'Next: kogen intent build goose-labels-go',
    Card: '0123456789abcdef'.repeat(4),
    Endings: ['LF'],
    Cases: [
      { Name: 'landed', Terminal: 'landed goose-labels-go 7a7a7a7a (Build 1a2b3c4d)', Commit: '7a'.repeat(20), Exit: 0 },
      { Name: 'failed', Terminal: 'failed goose-labels-go: no_progress (Build 1a2b3c4d)', Exit: 1 },
    ],
  };
  const rows = [
    { name: 'landed', outcome: 'ok', build_id: '1a2b3c4d', commit: '7a'.repeat(20), card_sha256: fixture.Card, next: fixture.Next, line: '' },
    { name: 'failed', outcome: 'failed', build_id: '1a2b3c4d', commit: '', card_sha256: fixture.Card, next: fixture.Next, line: fixture.Cases[1].Terminal },
  ];
  const results = observe(fixture);
  const baseline = mismatches(results, rows, fixture.Endings);
  if (baseline.length) throw new Error(baseline.join('\n'));
  if (mode === 'good') {
    console.log('accepted known-good stage results');
  } else {
    for (const row of rows) {
      const key = `${row.name}/LF`;
      for (const field of Object.keys(row).filter(field => field !== 'name')) {
        const broken = structuredClone(results);
        broken[key][field] = (broken[key][field] ?? '') + '\r';
        const errors = mismatches(broken, rows, fixture.Endings);
        if (errors.length !== 1 || !errors[0].startsWith(`cli: ${test} completed; ${key} ${field}:`)) {
          throw new Error(`wanted rejection of ${key} ${field}, got ${JSON.stringify(errors)}`);
        }
      }
    }
    console.log('rejected a corrupt value for each observed field');
    process.exitCode = 1;
  }
} else {
  const { Given, When, Then } = require('@cucumber/cucumber');

  Given(prefix + 'Build goose-labels-go prints Next: and SHA-256: with these values:', function (table) {
    const [row] = table.hashes();
    this.stageFixture = { Next: row.next, Card: row.card_sha256 };
  });
  Given(prefix + 'the Build fixtures have these terminal lines and run commits:', function (table) {
    this.stageFixture.Cases = table.hashes().map(row => ({
      Name: row.name, Terminal: row.terminal, Exit: Number(row.exit), Commit: row.commit, Later: row['later output'],
    }));
  });
  When(prefix + 'each Build records its result with CRLF, LF, and no final newline', { timeout: 120000 }, function () {
    this.stageFixture.Endings = ['CRLF', 'LF', 'unterminated'];
    this.stageResults = observe(this.stageFixture);
  });
  Then(prefix + 'every ending produces these exact JSON fields:', function (table) {
    const errors = mismatches(this.stageResults, table.hashes(), this.stageFixture.Endings);
    assert.equal(errors.length, 0, errors.join('\n'));
  });
}
