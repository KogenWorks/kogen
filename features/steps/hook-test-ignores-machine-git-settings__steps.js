'use strict';
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const {spawnSync} = require('node:child_process');
const {Given, When, Then, After} = require('@cucumber/cucumber');

const prefix = 'hook-settings: ';
const rejectingHook = '#!/bin/sh\necho "the machine hook ran" >&2\nexit 1\n';
const cli = path.resolve(__dirname, '../../cli');

function createState(world) {
  const root = fs.mkdtempSync(path.join(os.tmpdir(), 'hook-settings-'));
  const hooks = path.join(root, 'common-hooks');
  fs.mkdirSync(hooks);
  const env = Object.fromEntries(Object.entries(process.env).filter(([name]) => !/^(KOGEN_|GIT_|NODE_PATH$)/.test(name)));
  world.hookTestMachineSettings = {root, hooks, env};
  return world.hookTestMachineSettings;
}

function writeHooksConfig(state, name) {
  const file = path.join(state.root, name);
  fs.writeFileSync(file, `[core]\n\thooksPath = ${state.hooks}\n`);
  return file;
}

function succeed(command, args, options) {
  const result = spawnSync(command, args, {encoding: 'utf8', ...options});
  assert.equal(result.status, 0, `${command} ${args.join(' ')}: got status ${result.status}, want 0\n${result.error || ''}${result.stdout}${result.stderr}`);
  return result;
}

Given(prefix + 'user and system Git configurations that set a common hooks folder with a rejecting hook', function () {
  const state = createState(this);
  fs.writeFileSync(path.join(state.hooks, 'pre-commit'), rejectingHook, {mode: 0o755});
  state.env.GIT_CONFIG_GLOBAL = writeHooksConfig(state, 'user.gitconfig');
  state.env.GIT_CONFIG_SYSTEM = writeHooksConfig(state, 'system.gitconfig');
});

Given(prefix + 'no user or system Git configuration', function () {
  const state = createState(this);
  state.env.GIT_CONFIG_GLOBAL = '/dev/null';
  state.env.GIT_CONFIG_NOSYSTEM = '1';
});

When(prefix + 'the developer runs every test in cli', {timeout: 900000}, function () {
  const state = this.hookTestMachineSettings;
  state.tests = spawnSync('go', ['test', '-count=1', '-timeout=12m', './...'], {cwd: cli, env: state.env, encoding: 'utf8', maxBuffer: 64 * 1024 * 1024, timeout: 840000});
});

Then(prefix + 'every test passes', function () {
  const {tests} = this.hookTestMachineSettings;
  const output = `${tests.stdout}${tests.stderr}`;
  assert.equal(tests.status, 0, `go test ./...: got status ${tests.status}, want 0\n${tests.error || ''}${output.slice(-20000)}`);
  assert.match(tests.stdout, /^ok\s+kogen\s/m, output.slice(-20000));
});

Then(prefix + 'the common hooks folder holds only the rejecting hook', function () {
  const {hooks} = this.hookTestMachineSettings;
  assert.deepEqual(fs.readdirSync(hooks), ['pre-commit']);
  assert.equal(fs.readFileSync(path.join(hooks, 'pre-commit'), 'utf8'), rejectingHook);
});

Given(prefix + 'a repository whose user has an empty common hooks folder', function () {
  const state = createState(this);
  state.repo = path.join(state.root, 'repo');
  fs.mkdirSync(state.repo);
  state.programEnv = {PATH: process.env.PATH, HOME: state.root, GIT_CONFIG_GLOBAL: writeHooksConfig(state, 'user.gitconfig'), GIT_CONFIG_NOSYSTEM: '1'};
  succeed('git', ['init', '-q', '--initial-branch=main'], {cwd: state.repo, env: state.programEnv});
  succeed('git', ['config', 'user.name', 'Fixture'], {cwd: state.repo, env: state.programEnv});
  succeed('git', ['config', 'user.email', 'fixture@example.invalid'], {cwd: state.repo, env: state.programEnv});
});

When(prefix + 'the user runs kogen init', {timeout: 300000}, function () {
  const state = this.hookTestMachineSettings;
  const program = path.join(state.root, 'install', 'bin', 'kogen');
  succeed('go', ['build', '-o', program, '.'], {cwd: cli, env: state.env, timeout: 240000});
  fs.writeFileSync(path.join(state.root, 'install', 'node-path'), process.execPath + '\n');
  fs.mkdirSync(path.join(state.root, 'install', 'lib', 'cucumber'), {recursive: true});
  fs.symlinkSync(process.env.KOGEN_CUCUMBER || path.resolve(cli, '../test/acceptance/node_modules'), path.join(state.root, 'install', 'lib', 'cucumber', 'node_modules'));
  state.init = spawnSync(program, ['init'], {cwd: state.repo, env: state.programEnv, encoding: 'utf8', timeout: 240000});
});

Then(prefix + 'the warning names the common hooks folder', function () {
  const {init, hooks} = this.hookTestMachineSettings;
  assert.ok(init.stderr.includes(`kogen: core.hooksPath is set to ${hooks}, so no hook was added`), `got ${JSON.stringify(init.stdout + init.stderr)}, want a warning naming ${hooks}`);
});

Then(prefix + 'no file is added to the common hooks folder or the repository hooks', function () {
  const {hooks, repo} = this.hookTestMachineSettings;
  assert.deepEqual(fs.readdirSync(hooks), []);
  assert.equal(fs.existsSync(path.join(repo, '.git', 'hooks', 'pre-commit')), false);
});

After(function () {
  const state = this.hookTestMachineSettings;
  if (state) fs.rmSync(state.root, {recursive: true, force: true});
});
