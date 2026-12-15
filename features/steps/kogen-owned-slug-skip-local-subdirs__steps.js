'use strict';

const assert = require('node:assert/strict');
const { execFile } = require('node:child_process');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { promisify } = require('node:util');

const slug = 'kogen-owned-slug-skip-local-subdirs';
const cli = path.resolve(__dirname, '../../cli');
const driver = path.join(__dirname, `${slug}__driver/main.go`);
const exec = promisify(execFile);

function readOwner(name) {
  try {
    return fs.readFileSync(name, 'utf8');
  } catch (error) {
    if (error.code !== 'ENOENT') throw error;
    return null;
  }
}

async function observe({ subdir, existing, victim, gate = true, operation, raw, expected: namedIdentity }) {
  const temp = fs.mkdtempSync(path.join(os.tmpdir(), `${slug}-`));
  try {
    const project = path.join(temp, 'project');
    const identities = path.join(project, '.kogen/local/slug-identities');
    fs.mkdirSync(identities, { recursive: true });
    if (subdir) fs.mkdirSync(path.join(identities, subdir));
    if (existing) fs.writeFileSync(path.join(identities, existing.name), existing.raw);
    if (victim) fs.writeFileSync(path.join(identities, victim), raw);
    const overlay = path.join(temp, 'overlay.json');
    const binary = path.join(temp, 'slug');
    const entry = 'zz_acceptance_local_slug.go';
    fs.writeFileSync(overlay, JSON.stringify({ Replace: { [path.join(cli, entry)]: driver } }));
    await exec('go', ['build', '-overlay', overlay, '-o', binary, 'slug.go', entry], {
      cwd: cli,
      env: { ...process.env, GOPROXY: 'off', GOSUMDB: 'off', GOTOOLCHAIN: 'local' },
    });
    const reference = path.join(temp, 'clean-project');
    fs.mkdirSync(reference);
    const expected = namedIdentity ?? (await exec(binary, ['lookupSlug', reference, raw])).stdout.trimEnd();
    const args = [operation, project, raw];
    if (victim && gate) args.push(victim);
    const { stdout } = await exec(binary, args);
    return {
      expected,
      observed: {
        stdout,
        owner: readOwner(path.join(identities, expected)),
        vanished: victim ? !fs.existsSync(path.join(identities, victim)) : null,
      },
    };
  } finally {
    fs.rmSync(temp, { recursive: true, force: true });
  }
}

function verify(input, { expected, observed }) {
  assert.deepEqual(observed, {
    stdout: `${expected}\n`,
    owner: input.state === 'reserved' ? input.raw : null,
    vanished: input.victim ? true : null,
  }, `${input.operation}: returned identity, on-disk owner and removal must match`);
}

async function control(mode) {
  assert.ok(mode === 'good' || mode === 'bad');
  const raw = 'this-is-a-valid-long-slug-exceeding-forty-eight-characters';
  const retained = 'kogen-coordinat-aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa';
  const bad = mode === 'bad';
  const cases = [
    ['lookup', { operation: 'lookupSlug', raw, state: 'unreserved' }, bad ? { existing: { name: retained, raw } } : {}],
    ['reservation', { operation: 'settleSlug', raw, state: 'reserved' }, bad ? { operation: 'lookupSlug' } : {}],
    ['removal', {
      operation: 'ownedSlug', raw, expected: retained, state: 'reserved',
      existing: { name: retained, raw }, victim: '.reservation-observer',
    }, bad ? { gate: false } : {}],
  ];
  for (const [label, input, fixture] of cases) {
    const observed = await observe({ ...input, ...fixture });
    if (bad) assert.throws(() => verify(input, observed), { code: 'ERR_ASSERTION' });
    else verify(input, observed);
    console.log(`${label}: ${bad ? 'bad observation rejected' : 'good observation accepted'}`);
  }
  if (bad) process.exitCode = 1;
}

if (require.main === module) {
  control(process.argv[2]).catch(error => {
    console.error(error);
    process.exitCode = 2;
  });
} else {
  const { Given, Then } = require('@cucumber/cucumber');
  Given(`${slug}: the local identity directory contains a subdirectory named {string}`, function (subdir) {
    this.localSlugSubdir = subdir;
  });
  Given(`${slug}: a regular local identity file named {string} contains {string}`, function (name, raw) {
    this.localSlugExisting = { name, raw };
  });
  Given(`${slug}: an earlier matching entry is removed after listing and before reading`, function () {
    this.localSlugVictim = 'b-vanishing';
  });
  async function checkScenario(world, operation, raw, expected, state) {
    const input = {
      subdir: world.localSlugSubdir, existing: world.localSlugExisting, victim: world.localSlugVictim,
      operation, raw, expected, state,
    };
    verify(input, await observe(input));
  }
  Then(`${slug}: {word} for {string} returns the clean checkout identity with no error and leaves it {word}`,
    { timeout: 120000 }, async function (operation, raw, state) {
      await checkScenario(this, operation, raw, undefined, state);
    });
  Then(`${slug}: {word} for {string} returns {string} with no error and leaves it {word}`,
    { timeout: 120000 }, async function (operation, raw, expected, state) {
      await checkScenario(this, operation, raw, expected, state);
    });
}
