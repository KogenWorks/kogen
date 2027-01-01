const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const { execFile } = require('node:child_process');
const { promisify } = require('node:util');
const { When, Then } = require('@cucumber/cucumber');

const execFileAsync = promisify(execFile);
const root = path.resolve(__dirname, '..', '..');

function stateOf(world) {
  if (!world.removeDuplicateSpecProse) {
    world.removeDuplicateSpecProse = {};
  }
  return world.removeDuplicateSpecProse;
}

When('I inspect the kogen spec directory layout for remove-duplicate-spec-prose', function () {
  const s = stateOf(this);
  s.proseExists = fs.existsSync(path.join(root, 'spec', 'prose'));
  s.featuresExists = fs.existsSync(path.join(root, 'spec', 'features'));
  s.quintExists = fs.existsSync(path.join(root, 'spec', 'quint'));
  s.readmeExists = fs.existsSync(path.join(root, 'spec', 'README.md'));
});

Then('the spec\\/prose directory does not exist for remove-duplicate-spec-prose', function () {
  assert.equal(stateOf(this).proseExists, false, 'expected spec/prose to be removed');
});

Then('spec\\/features, spec\\/quint, and spec\\/README.md remain present for remove-duplicate-spec-prose', function () {
  const s = stateOf(this);
  assert.equal(s.featuresExists, true, 'expected spec/features to exist');
  assert.equal(s.quintExists, true, 'expected spec/quint to exist');
  assert.equal(s.readmeExists, true, 'expected spec/README.md to exist');
});

When('I run the offline spec checker script for remove-duplicate-spec-prose', async function () {
  const s = stateOf(this);
  try {
    const res = await execFileAsync(process.execPath, [path.join('spec', 'tools', 'check.mjs')], { cwd: root });
    s.checkMjsExit = 0;
    s.checkMjsOutput = res.stdout + res.stderr;
  } catch (err) {
    s.checkMjsExit = typeof err.code === 'number' ? err.code : 1;
    s.checkMjsOutput = `${err.stdout || ''}${err.stderr || ''}`;
  }
  s.readme = fs.readFileSync(path.join(root, 'spec', 'README.md'), 'utf8');
  s.checkMjs = fs.readFileSync(path.join(root, 'spec', 'tools', 'check.mjs'), 'utf8');
});

Then('the offline spec checker exits with status 0 for remove-duplicate-spec-prose', function () {
  const s = stateOf(this);
  assert.equal(s.checkMjsExit, 0, s.checkMjsOutput);
});

Then('spec\\/README.md and spec\\/tools\\/check.mjs contain no prose path references for remove-duplicate-spec-prose', function () {
  const s = stateOf(this);
  assert.equal(/prose\//.test(s.readme), false, 'spec/README.md still references prose/');
  assert.equal(/prose\//.test(s.checkMjs), false, 'spec/tools/check.mjs still references prose/');
  assert.equal(/'prose'/.test(s.checkMjs), false, 'spec/tools/check.mjs still references prose directory');
});

When('I run spec\\/check.sh for remove-duplicate-spec-prose', { timeout: 300000 }, async function () {
  const s = stateOf(this);
  try {
    const res = await execFileAsync('sh', [path.join('spec', 'check.sh')], { cwd: root });
    s.checkShExit = 0;
    s.checkShOutput = res.stdout + res.stderr;
  } catch (err) {
    s.checkShExit = typeof err.code === 'number' ? err.code : 1;
    s.checkShOutput = `${err.stdout || ''}${err.stderr || ''}`;
  }
  s.readme = fs.readFileSync(path.join(root, 'spec', 'README.md'), 'utf8');
  s.stepsMd = fs.readFileSync(path.join(root, 'spec', 'features', 'STEPS.md'), 'utf8');
});

Then('spec\\/check.sh exits with status 0 for remove-duplicate-spec-prose', function () {
  const s = stateOf(this);
  assert.equal(s.checkShExit, 0, s.checkShOutput);
});

Then('spec\\/README.md is at most 150 lines for remove-duplicate-spec-prose', function () {
  const lines = stateOf(this).readme.trimEnd().split('\n').length;
  assert.ok(lines <= 150, `expected spec/README.md <= 150 lines, got ${lines}`);
});

Then('spec\\/features\\/STEPS.md contains no broken prose link for remove-duplicate-spec-prose', function () {
  assert.equal(/\.\.\/prose\//.test(stateOf(this).stepsMd), false, 'spec/features/STEPS.md still links to ../prose/');
});
