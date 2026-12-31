const assert = require('node:assert');
const { spawnSync } = require('node:child_process');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { After, Given, Then } = require('@cucumber/cucumber');

const P = 'post-land-kogen-build-7570a5ad: ';
const MODULE = 'github.com/KogenAI/kogen-build';
const SUMS = {
  'v0.0.0-20261230115951-7570a5ad02ff': [
    'h1:Qtu5C+mh2cYSj1mhXNY1DmWM8m58rfJvb9lNKYUYJ9M=',
    'h1:7fKGEWTmr+FShgfOWPJCnbp9gnE696EvVvoOr57X9i0=',
  ],
};

function go(args, env) {
  const run = spawnSync('go', args, { cwd: path.resolve('cli'), env, encoding: 'utf8', timeout: 110000, maxBuffer: 64 * 1024 * 1024 });
  const command = `go ${args.join(' ')}`;
  assert.ifError(run.error);
  return { command, status: run.status, output: `${run.stdout}${run.stderr}` };
}

function pinned(pin) {
  return { ...process.env, GOFLAGS: `-mod=mod -modfile=${pin.modfile}` };
}

Given(P + 'a temporary module file that pins kogen-build to {string}', function (version) {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), '7570a5ad-'));
  const modfile = path.join(dir, 'pin.mod');
  this.kb7570a5ad = { dir, modfile };
  fs.copyFileSync('cli/go.mod', modfile);
  fs.copyFileSync('cli/go.sum', path.join(dir, 'pin.sum'));
  const [zip, mod] = SUMS[version];
  fs.appendFileSync(path.join(dir, 'pin.sum'), `${MODULE} ${version} ${zip}\n${MODULE} ${version}/go.mod ${mod}\n`);
  const edit = go(['mod', 'edit', `-require=${MODULE}@${version}`, modfile], process.env);
  assert.strictEqual(edit.status, 0, `got exit ${edit.status} from \`${edit.command}\`, want 0\n${edit.output}`);
});

Then(P + 'go build and go vet pass with that pin', { timeout: 115000 }, function () {
  for (const verb of ['build', 'vet']) {
    const run = go([verb, './...'], pinned(this.kb7570a5ad));
    assert.strictEqual(run.status, 0, `got exit ${run.status} from \`${run.command}\`, want 0\n${run.output.slice(-4000)}`);
  }
});

Then(P + 'the Go test {string} passes with that pin', { timeout: 115000 }, function (name) {
  const pattern = name.split('/').map((part) => `^${part}$`).join('/');
  const run = go(['test', '-count=1', '-v', '-run', pattern, '.'], pinned(this.kb7570a5ad));
  const passed = run.status === 0 && run.output.includes(`--- PASS: ${name} (`);
  assert.ok(passed, `${name}: got exit ${run.status} from \`${run.command}\`, want the test to run and pass\n${run.output.slice(-4000)}`);
});

After(function () {
  if (this.kb7570a5ad) fs.rmSync(this.kb7570a5ad.dir, { recursive: true, force: true });
});
