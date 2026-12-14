'use strict';

const assert = require('node:assert/strict');
const { createHash } = require('node:crypto');
const { execFile } = require('node:child_process');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { promisify } = require('node:util');

const slug = 'kogen-slug-avoid-published-collision';
const cli = path.resolve(__dirname, '../../cli');
const driver = path.join(__dirname, `${slug}__driver/main.go`);
const exec = promisify(execFile);

function candidateFor(raw, attempt) {
  const prefix = raw.slice(0, 15).replace(/-+$/, '');
  const digest = createHash('sha256').update(`${raw}\0${attempt}`).digest('hex').slice(0, 32);
  return `${prefix}-${digest}`;
}

function fixture(raw, attempts, ownership) {
  assert.ok(ownership === 'matching' || ownership === 'different');
  const owner = ownership === 'matching' ? raw : `${raw}-another`;
  return { raw, owner, candidates: attempts.map(attempt => candidateFor(raw, attempt)) };
}

async function observe({ candidates, owner, operation, raw, expectedAttempt }) {
  const temp = fs.mkdtempSync(path.join(os.tmpdir(), `${slug}-`));
  try {
    const project = path.join(temp, 'project');
    const identities = path.join(project, 'features/steps/.kogen-slug-identities');
    fs.mkdirSync(identities, { recursive: true });
    for (const name of candidates) fs.writeFileSync(path.join(identities, name), owner);
    const binary = path.join(temp, 'resolve');
    const overlay = path.join(temp, 'overlay.json');
    const entry = 'zz_acceptance_published_slug.go';
    fs.writeFileSync(overlay, JSON.stringify({ Replace: { [path.join(cli, entry)]: driver } }));
    await exec('go', ['build', '-overlay', overlay, '-o', binary, 'slug.go', entry], {
      cwd: cli,
      env: { ...process.env, GOPROXY: 'off', GOSUMDB: 'off', GOTOOLCHAIN: 'local' },
    });
    const { stdout } = await exec(binary, [operation, project, raw]);
    return { got: stdout, want: `${candidateFor(raw, expectedAttempt)}\n` };
  } finally {
    fs.rmSync(temp, { recursive: true, force: true });
  }
}

function verify(operation, { got, want }) {
  assert.equal(got, want, `${operation}: got ${JSON.stringify(got)}, want ${JSON.stringify(want)}`);
}

async function control(mode) {
  assert.ok(mode === 'good' || mode === 'bad');
  const raw = 'kogen-coordinator-reject-dangling-local-configuration-links';
  const project = fixture(raw, mode === 'good' ? [0, 2] : [1, 2], 'matching');
  for (const operation of ['settleSlug', 'lookupSlug']) {
    const result = await observe({ ...project, operation, expectedAttempt: 0 });
    try {
      verify(operation, result);
      console.log(`${operation}: expected slug observed`);
    } catch (error) {
      if (error.code !== 'ERR_ASSERTION') throw error;
      console.log(`${operation}: wrong slug rejected`);
      process.exitCode = 1;
    }
  }
}

if (require.main === module) {
  control(process.argv[2]).catch(error => {
    console.error(error);
    process.exitCode = 2;
  });
} else {
  const { Given, Then } = require('@cucumber/cucumber');
  Given(`${slug}: a clean checkout publishes {int} initial shortened candidates for {string} with a {word} owner`, function (count, raw, ownership) {
    this.publishedSlugFixture = fixture(raw, Array.from({ length: count }, (_, n) => n), ownership);
  });
  Then(`${slug}: {word} returns the candidate at attempt {int} without error`, { timeout: 120000 }, async function (operation, expectedAttempt) {
    verify(operation, await observe({ ...this.publishedSlugFixture, operation, expectedAttempt }));
  });
}
