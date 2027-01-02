const { Given, Then, After } = require('@cucumber/cucumber');
const assert = require('node:assert');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { spawnSync } = require('node:child_process');

const cli = path.join(process.cwd(), 'cli');
const prefix = 'post-land-kogen-coordinator-bf9ff0c6: ';
const slow = { timeout: 115000 };
const coordinator = 'github.com/KogenAI/kogen-coordinator';
const version = 'v0.0.0-20270102041946-bf9ff0c6e9b8';
const sums = [
  `${coordinator} ${version} h1:Ea9050Ej+9214Ib2QvXKK0kpOhEeHvH59Z/L3/EZ+VY=`,
  `${coordinator} ${version}/go.mod h1:SR9BBvnCfFrNHnL7J3D9lCicIubivffh21/q/4TXIFk=`,
];

function go(args) {
  const result = spawnSync('go', args, { cwd: cli, encoding: 'utf8', timeout: 110000, maxBuffer: 16 * 1024 * 1024 });
  if (result.error) throw result.error;
  return { status: result.status, output: `${result.stdout}${result.stderr}` };
}

function consumesTestPasses(flags) {
  const args = ['test', '-count=1', '-v', ...flags, '-run', '^TestRoleProviderAndExecutor$', './consumes/kogen-coordinator/'];
  const result = go(args);
  assert.ok(result.status === 0 && result.output.includes('--- PASS: TestRoleProviderAndExecutor'),
    `TestRoleProviderAndExecutor did not pass: go ${args.join(' ')} exited ${result.status}:\n${result.output}`);
}

Given(`${prefix}a temporary module file that requires kogen-coordinator at commit bf9ff0c6e9b8`, slow, function () {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'post-land-coordinator-'));
  this.postLandCoordinator = { dir, modfile: path.join(dir, 'alt.mod') };
  fs.copyFileSync(path.join(cli, 'go.mod'), this.postLandCoordinator.modfile);
  fs.copyFileSync(path.join(cli, 'go.sum'), path.join(dir, 'alt.sum'));
  fs.appendFileSync(path.join(dir, 'alt.sum'), `${sums.join('\n')}\n`);
  const result = go(['mod', 'edit', `-require=${coordinator}@${version}`, this.postLandCoordinator.modfile]);
  assert.strictEqual(result.status, 0, `go mod edit exited ${result.status}:\n${result.output}`);
});

Then(`${prefix}the consumes test TestRoleProviderAndExecutor passes with that module file`, slow, function () {
  consumesTestPasses([`-modfile=${this.postLandCoordinator.modfile}`]);
});

Then(`${prefix}the consumes test TestRoleProviderAndExecutor passes with the pinned module file`, slow, function () {
  consumesTestPasses([]);
});

After(function () {
  const state = this.postLandCoordinator;
  if (state && state.dir) fs.rmSync(state.dir, { recursive: true, force: true });
});
