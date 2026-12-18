'use strict';

const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { spawnSync } = require('node:child_process');
const { Given, When, Then, AfterAll } = require('@cucumber/cucumber');

const ROOT = path.resolve(__dirname, '../..');
const P = 'kogen-result-skip-short-invalid-slug: ';
const STAGES = ['approve', 'build', 'shape'];
const STEP_TIMEOUT = { timeout: 60000 };

const temporary = [];
function scratch(prefix) {
  const dir = fs.realpathSync(fs.mkdtempSync(path.join(os.tmpdir(), `${prefix}-`)));
  temporary.push(dir);
  return dir;
}

AfterAll(STEP_TIMEOUT, () => {
  for (const dir of temporary) {
    fs.rmSync(dir, { recursive: true, force: true });
  }
});

let builtBinary;
function kogenBinary() {
  if (!builtBinary) {
    const dir = scratch('kogen-result-short-slug-bin');
    builtBinary = path.join(dir, 'kogen');
    const env = {
      ...process.env,
      GOFLAGS: '-buildvcs=false',
      GOPROXY: 'off',
      GOSUMDB: 'off',
      GOTOOLCHAIN: 'local',
      GOWORK: 'off',
    };
    const r = spawnSync('go', ['build', '-o', builtBinary, '.'], {
      cwd: path.join(ROOT, 'cli'),
      env,
      encoding: 'utf8',
    });
    assert.equal(
      r.status,
      0,
      `go build of cli failed (${r.status}): ${r.stdout}${r.stderr}${r.error || ''}`
    );
  }
  return builtBinary;
}

function runCLI(bin, args, cwd, env) {
  const r = spawnSync(bin, args, { cwd, env, encoding: 'utf8' });
  assert.equal(r.error, undefined, `failed to run kogen ${args.join(' ')}: ${r.error}`);
  return { args, exit: r.status, stdout: r.stdout, stderr: r.stderr };
}

function runInvalidStages(ctx, slug) {
  return [
    runCLI(ctx.bin, ['intent', 'approve', slug, '--project', ctx.project], ctx.base, ctx.env),
    runCLI(ctx.bin, ['intent', 'build', slug, '--project', ctx.project], ctx.base, ctx.env),
    runCLI(ctx.bin, ['intent', 'shape', slug, ctx.reqFile, '--project', ctx.project], ctx.base, ctx.env),
  ];
}

function runValidStages(ctx, slug) {
  return [
    runCLI(ctx.bin, ['intent', 'approve', slug, '--project', ctx.project], ctx.base, ctx.env),
    runCLI(ctx.bin, ['intent', 'build', slug, '--context', ctx.absentFile, '--project', ctx.project], ctx.base, ctx.env),
    runCLI(ctx.bin, ['intent', 'shape', slug, ctx.absentFile, '--project', ctx.project], ctx.base, ctx.env),
  ];
}

function assertNoResultForSlug(project, slug) {
  const dir = path.join(project, '.kogen', 'local', 'results', slug);
  const entries = fs.existsSync(dir) ? fs.readdirSync(dir) : [];
  assert.equal(
    fs.existsSync(dir),
    false,
    `expected no result directory for invalid slug ${JSON.stringify(slug)}, but found ${dir} with entries ${JSON.stringify(entries)}`
  );
  for (const stage of STAGES) {
    const file = path.join(dir, `${stage}.json`);
    assert.equal(
      fs.existsSync(file),
      false,
      `expected no result file ${file} for invalid slug ${JSON.stringify(slug)}`
    );
  }
}

function assertResultsExistForSlug(project, slug) {
  for (const stage of STAGES) {
    const file = path.join(project, '.kogen', 'local', 'results', slug, `${stage}.json`);
    assert.equal(
      fs.existsSync(file),
      true,
      `expected stage result file ${file} for valid slug ${JSON.stringify(slug)}`
    );
    const parsed = JSON.parse(fs.readFileSync(file, 'utf8'));
    assert.equal(parsed.schema, 1, `${file}: schema got ${parsed.schema}, want 1`);
    assert.equal(parsed.stage, stage, `${file}: stage got ${parsed.stage}, want ${stage}`);
    assert.equal(parsed.slug, slug, `${file}: slug got ${parsed.slug}, want ${slug}`);
  }
}

Given(`${P}the kogen CLI built from the current sources and a temporary project folder`, STEP_TIMEOUT, function () {
  const base = scratch('kogen-result-short-slug-work');
  const project = path.join(base, 'proj');
  const home = path.join(base, 'home');
  fs.mkdirSync(project, { recursive: true });
  fs.mkdirSync(home, { recursive: true });
  const reqFile = path.join(base, 'request.md');
  fs.writeFileSync(reqFile, 'Sample request\n', 'utf8');
  const absentFile = path.join(base, 'absent.md');
  this.ctx = {
    bin: kogenBinary(),
    base,
    project,
    reqFile,
    absentFile,
    env: {
      PATH: process.env.PATH,
      HOME: home,
      GIT_CEILING_DIRECTORIES: base,
    },
    runs: [],
  };
});

When(`${P}I run approve, build, and shape for invalid slug {string}`, STEP_TIMEOUT, function (slug) {
  this.ctx.runs = runInvalidStages(this.ctx, slug);
});

When(
  `${P}I run approve, build, and shape for valid slugs {string} and {string} and invalid slugs {string} and {string}`,
  STEP_TIMEOUT,
  function (valid1, valid2, invalid1, invalid2) {
    this.ctx.runs = [
      ...runValidStages(this.ctx, valid1),
      ...runValidStages(this.ctx, valid2),
      ...runInvalidStages(this.ctx, invalid1),
      ...runInvalidStages(this.ctx, invalid2),
    ];
  }
);

Then(`${P}every run exits {int} with stdout {string}`, STEP_TIMEOUT, function (wantExit, wantLine) {
  assert.ok(this.ctx.runs.length > 0, 'no CLI runs recorded');
  for (const run of this.ctx.runs) {
    assert.equal(
      run.exit,
      wantExit,
      `kogen ${run.args.join(' ')}: exit got ${run.exit}, want ${wantExit}; stdout=${JSON.stringify(run.stdout)} stderr=${JSON.stringify(run.stderr)}`
    );
    assert.equal(
      run.stdout,
      `${wantLine}\n`,
      `kogen ${run.args.join(' ')}: stdout got ${JSON.stringify(run.stdout)}, want ${JSON.stringify(wantLine + '\n')}`
    );
  }
});

Then(`${P}no result directory or file exists for slug {string}`, STEP_TIMEOUT, function (slug) {
  assertNoResultForSlug(this.ctx.project, slug);
});

Then(`${P}stage result files exist for valid slugs {string} and {string}`, STEP_TIMEOUT, function (valid1, valid2) {
  assertResultsExistForSlug(this.ctx.project, valid1);
  assertResultsExistForSlug(this.ctx.project, valid2);
});

Then(`${P}no result directory or file exists for invalid slugs {string} and {string}`, STEP_TIMEOUT, function (invalid1, invalid2) {
  assertNoResultForSlug(this.ctx.project, invalid1);
  assertNoResultForSlug(this.ctx.project, invalid2);
});
