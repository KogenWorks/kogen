'use strict';
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const {spawnSync} = require('node:child_process');
const {Given, When, Then, After} = require('@cucumber/cucumber');

const prefix = 'exclude-intents: ';
const intentFile = '.kogen/intents/greeting/intent.md';
const sourceFile = 'app.txt';
let builtProgram;

function run(state, command, args, cwd = state.repo) {
  const result = spawnSync(command, args, {cwd, env: state.env, encoding: 'utf8', timeout: 200000});
  assert.equal(result.status, 0, `${command} ${args.join(' ')}\n${result.stdout}${result.stderr}`);
  return result.stdout;
}

function program() {
  if (!builtProgram) {
    const folder = fs.mkdtempSync(path.join(os.tmpdir(), 'exclude-intents-bin-'));
    const binary = path.join(folder, 'bin', 'kogen');
    const result = spawnSync('go', ['build', '-o', binary, '.'], {cwd: path.resolve('cli'), encoding: 'utf8'});
    assert.equal(result.status, 0, result.stderr);
    fs.writeFileSync(path.join(folder, 'node-path'), process.execPath + '\n');
    fs.mkdirSync(path.join(folder, 'lib', 'cucumber'), {recursive: true});
    fs.symlinkSync(process.env.KOGEN_CUCUMBER || path.resolve('test/acceptance/node_modules'), path.join(folder, 'lib', 'cucumber', 'node_modules'));
    builtProgram = binary;
  }
  return builtProgram;
}

function createRepository(world) {
  const root = fs.mkdtempSync(path.join(os.tmpdir(), 'exclude-intents-'));
  const home = path.join(root, 'home');
  const repo = path.join(root, 'repo');
  fs.mkdirSync(home);
  fs.mkdirSync(repo);
  const env = {PATH: process.env.PATH, HOME: home, GIT_CONFIG_GLOBAL: path.join(home, '.gitconfig'), GIT_CONFIG_NOSYSTEM: '1'};
  const state = {root, repo, env};
  world.excludeKogenIntents = state;
  run(state, 'git', ['init', '-q', '--initial-branch=main']);
  run(state, 'git', ['config', 'user.name', 'Fixture']);
  run(state, 'git', ['config', 'user.email', 'fixture@example.invalid']);
  run(state, 'git', ['config', 'commit.gpgsign', 'false']);
  return state;
}

function write(state, file, content) {
  const target = path.join(state.repo, file);
  fs.mkdirSync(path.dirname(target), {recursive: true});
  fs.writeFileSync(target, content);
}

Given(prefix + 'an empty Git repository', function () {
  createRepository(this);
});

Given(prefix + 'a Git repository already configured for Kogen', function () {
  const state = createRepository(this);
  write(state, '.kogen/project.yaml', 'version: 1\ncommands:\n  checks:\n    - {name: test, run: "true"}\n  acceptance:\n    run: "true"\n    steps_dir: features/steps\nprotect: []\n');
  write(state, '.kogen/models.yaml', 'models:\n  shape: {provider: chatgpt, model: gpt-6.1-sol, effort: high}\n  build: {provider: chatgpt, model: gpt-6.1-sol, effort: medium}\n  review: {provider: chatgpt, model: gpt-6.1-sol, effort: high}\n');
  write(state, '.gitignore', '.kogen/local/\n');
  write(state, sourceFile, 'first\n');
  run(state, 'git', ['add', '-A']);
  run(state, 'git', ['commit', '-qm', 'baseline']);
});

When(prefix + 'the user runs kogen init', {timeout: 300000}, function () {
  const state = this.excludeKogenIntents;
  const result = spawnSync(program(), ['init'], {cwd: state.repo, env: state.env, encoding: 'utf8', timeout: 240000});
  assert.match(result.stdout, /^(Initialized Kogen in|Kogen is already initialized in) /m, result.stdout + result.stderr);
});

When(prefix + 'the user writes an Intent and a source file and commits everything', function () {
  const state = this.excludeKogenIntents;
  write(state, intentFile, '# Greeting\n');
  write(state, sourceFile, 'second\n');
  run(state, 'git', ['add', '-A']);
  run(state, 'git', ['commit', '-qm', 'code']);
});

When(prefix + 'the user stages an Intent and commits a changed source file with "git commit -a"', function () {
  const state = this.excludeKogenIntents;
  write(state, intentFile, '# Greeting\n');
  write(state, sourceFile, 'second\n');
  run(state, 'git', ['add', '--', intentFile]);
  run(state, 'git', ['commit', '-qam', 'code']);
});

Then(prefix + 'the new commit holds only the source file', function () {
  const state = this.excludeKogenIntents;
  assert.equal(run(state, 'git', ['show', '--name-only', '--format=%s', 'HEAD']), 'code\n\n' + sourceFile + '\n');
});

Then(prefix + 'the Intent file is still in the checkout and uncommitted', function () {
  const state = this.excludeKogenIntents;
  assert.equal(run(state, 'git', ['status', '--porcelain', '--untracked-files=all', '--', '.kogen/intents']), '?? ' + intentFile + '\n');
});

After(function () {
  const state = this.excludeKogenIntents;
  if (state && state.root) fs.rmSync(state.root, {recursive: true, force: true});
});
