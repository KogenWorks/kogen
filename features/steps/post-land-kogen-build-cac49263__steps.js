const assert = require('node:assert');
const { spawnSync } = require('node:child_process');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { After, Given, Then } = require('@cucumber/cucumber');

const P = 'post-land-kogen-build-cac49263: ';
const MODULE = 'github.com/KogenAI/kogen-build';
const SUMS = {
  'v0.0.0-20261230090712-cac49263a8ef': [
    'h1:bbMUgcSNxI+5bA5Y9XFeHcPjqtOEopU8CJltqyFcZf4=',
    'h1:7fKGEWTmr+FShgfOWPJCnbp9gnE696EvVvoOr57X9i0=',
  ],
};

function go(args, env) {
  const run = spawnSync('go', args, { cwd: path.resolve('cli'), env, encoding: 'utf8', timeout: 110000, maxBuffer: 64 * 1024 * 1024 });
  const command = `go ${args.join(' ')}`;
  assert.ifError(run.error);
  return { command, status: run.status, output: `${run.stdout}${run.stderr}` };
}

function namedTestPasses(name, goflags) {
  const env = { ...process.env };
  if (goflags) env.GOFLAGS = goflags;
  const pattern = name.split('/').map((part) => `^${part}$`).join('/');
  const run = go(['test', '-count=1', '-v', '-run', pattern, '.'], env);
  const passed = run.status === 0 && run.output.includes(`--- PASS: ${name} (`);
  assert.ok(passed, `${name}: got exit ${run.status} from \`${run.command}\` (GOFLAGS=${goflags || 'inherited'}), want the test to run and pass\n${run.output.slice(-4000)}`);
}

Given(P + 'a temporary module file that pins kogen-build to {string}', function (version) {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'cac49263-'));
  const modfile = path.join(dir, 'pin.mod');
  fs.copyFileSync('cli/go.mod', modfile);
  fs.copyFileSync('cli/go.sum', path.join(dir, 'pin.sum'));
  const [zip, mod] = SUMS[version];
  fs.appendFileSync(path.join(dir, 'pin.sum'), `${MODULE} ${version} ${zip}\n${MODULE} ${version}/go.mod ${mod}\n`);
  const edit = go(['mod', 'edit', `-require=${MODULE}@${version}`, modfile], process.env);
  assert.strictEqual(edit.status, 0, `got exit ${edit.status} from \`${edit.command}\`, want 0\n${edit.output}`);
  this.cac49263 = { dir, modfile };
});

Then(P + 'the Go test {string} passes with that pin', { timeout: 115000 }, function (name) {
  namedTestPasses(name, `-mod=mod -modfile=${this.cac49263.modfile}`);
});

Then(P + 'the Go test {string} passes with the repository pin', { timeout: 115000 }, function (name) {
  namedTestPasses(name, '');
});

After(function () {
  if (this.cac49263) fs.rmSync(this.cac49263.dir, { recursive: true, force: true });
});
