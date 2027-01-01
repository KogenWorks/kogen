'use strict';
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { spawnSync } = require('node:child_process');
const { Given, When, Then, After } = require('@cucumber/cucumber');

const repository = process.cwd();

function write(file, text, mode) {
  fs.mkdirSync(path.dirname(file), { recursive: true });
  fs.writeFileSync(file, text, { mode: mode || 0o644 });
}

function run(command, args, options) {
  const result = spawnSync(command, args, { encoding: 'utf8', ...options });
  assert.equal(result.status, 0, `${command} ${args.join(' ')}: ${result.stderr}`);
  return result.stdout;
}

function gitEnv() {
  return { ...process.env, GIT_CONFIG_GLOBAL: '/dev/null', GIT_CONFIG_NOSYSTEM: '1' };
}

Given('split-suite: a committed scratch repository with the maintained suite', function () {
  const base = fs.realpathSync(fs.mkdtempSync(path.join(os.tmpdir(), 'split-suite-')));
  const project = path.join(base, 'project');
  const bin = path.join(base, 'bin');
  const record = path.join(base, 'record.txt');
  const recordLayer = name => `echo ${name} >> "${record}"\n`;
  write(path.join(project, 'test/suite.sh'), fs.readFileSync(path.join(repository, 'test/suite.sh'), 'utf8'), 0o755);
  write(path.join(project, '.gitignore'), 'node_modules/\n/archive.tar.gz\n');
  write(path.join(project, 'archive.tar.gz'), 'archive\n');
  write(path.join(project, 'cli/go.mod'), 'module kogen\n\ngo 1.22\n');
  write(path.join(project, 'cli/main.go'), 'package main\n\nimport _ "kogen/readiness"\n\nfunc main() {}\n');
  write(path.join(project, 'cli/readiness/readiness.go'), 'package readiness\n');
  write(path.join(project, 'cli/buildprogram/build_test.go'), 'package buildprogram\n');
  write(path.join(project, 'cli/lone/lone.go'), 'package lone\n');
  write(path.join(project, 'spec/README.md'), 'spec\n');
  write(path.join(project, 'spec/check.sh'), recordLayer('spec'));
  write(path.join(project, 'test/live/check-verify.sh'), recordLayer('live-verify'));
  write(path.join(project, 'test/live/check-journey.sh'), recordLayer('live-journey'));
  for (const [directory, tool] of [['spec', 'quint'], ['test/acceptance', 'cucumber-js']]) {
    const at = path.join(project, directory);
    write(path.join(at, 'package.json'), '{}\n');
    write(path.join(at, 'package-lock.json'), '{}\n');
    write(path.join(at, 'node_modules/.bin', tool), '#!/bin/sh\nexit 0\n', 0o755);
    write(path.join(at, 'node_modules/.kogen-suite-manifests'), run('shasum', ['-a', '256', 'package.json', 'package-lock.json'], { cwd: at }));
  }
  const go = run('/bin/sh', ['-c', 'command -v go']).trim();
  write(path.join(bin, 'go'), `#!/bin/sh\n[ "$1" = test ] || exec "${go}" "$@"\necho "go $*" >> "${record}"\nexit "\${SPLIT_SUITE_GO_STATUS:-0}"\n`, 0o755);
  write(path.join(bin, 'npm'), `#!/bin/sh\n[ "$1" != test ] || echo acceptance >> "${record}"\n`, 0o755);
  const git = args => run('git', ['-c', 'user.name=t', '-c', 'user.email=t@example.invalid', '-c', 'commit.gpgsign=false', '-c', 'core.hooksPath=/dev/null', ...args], { cwd: project, env: gitEnv() });
  git(['init', '-q']);
  git(['add', '-A']);
  git(['commit', '-q', '-m', 'base']);
  this.splitSuite = { base, project, bin, record, env: {} };
});

After(function () {
  if (this.splitSuite) fs.rmSync(this.splitSuite.base, { recursive: true, force: true });
});

Given('split-suite: the file {string} is changed', function (file) {
  const target = path.join(this.splitSuite.project, file);
  fs.mkdirSync(path.dirname(target), { recursive: true });
  fs.appendFileSync(target, '\n');
});

Given('split-suite: Go tests fail', function () {
  this.splitSuite.env.SPLIT_SUITE_GO_STATUS = '1';
});

Given('split-suite: the requested suite scope is {string}', function (scope) {
  this.splitSuite.env.KOGEN_SUITE_SCOPE = scope;
});

When('split-suite: the suite is run', { timeout: 120000 }, function () {
  const { project, bin, record, env } = this.splitSuite;
  const inherited = gitEnv();
  delete inherited.KOGEN_SUITE_SCOPE;
  const result = spawnSync('/bin/sh', [path.join(project, 'test/suite.sh')], {
    encoding: 'utf8', timeout: 110000,
    env: {
      ...inherited,
      ...env,
      KOGEN_ARCHIVE: path.join(project, 'archive.tar.gz'),
      PATH: [bin, path.dirname(process.execPath), process.env.PATH].join(path.delimiter),
    },
  });
  this.splitSuite.status = result.status;
  this.splitSuite.output = `${result.stdout}${result.stderr}`;
  this.splitSuite.calls = fs.existsSync(record) ? fs.readFileSync(record, 'utf8').split('\n').filter(Boolean) : [];
});

Then('split-suite: the suite exits with status {int}', function (status) {
  assert.equal(this.splitSuite.status, status, this.splitSuite.output);
});

Then('split-suite: Go tests ran for {string}', function (packages) {
  const calls = this.splitSuite.calls.filter(call => call.startsWith('go '));
  assert.deepEqual(calls, [`go test -race -count=1 -timeout=40m ${packages}`], this.splitSuite.output);
});

Then('split-suite: the other layers that ran are {string}', function (layers) {
  const others = this.splitSuite.calls.filter(call => !call.startsWith('go ')).sort();
  assert.deepEqual(others, layers.split(' ').filter(Boolean), this.splitSuite.output);
});
