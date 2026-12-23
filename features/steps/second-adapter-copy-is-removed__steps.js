'use strict';

const { Given, When, Then, After } = require('@cucumber/cucumber');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { spawnSync } = require('node:child_process');

const SLUG = 'second-adapter-copy-is-removed';
const P = `${SLUG}: `;
const ROOT = path.resolve(__dirname, '../..');
const CLI = path.join(ROOT, 'cli');
const BEFORE = path.join(ROOT, `.kogen/intents/${SLUG}/go-tests-before.txt`);

const source = (pkg, type, ...methods) => `package ${pkg}

import (
	"context"

	"github.com/KogenAI/kogen-executor/executor"
)

var _ context.Context

${type}
${methods.join('\n')}`;
const TYPE = 'type madeUp struct{ executor.Executor }\n';
const DESCRIBE = `func (m *madeUp) Describe() executor.Descriptor { return executor.Descriptor{} }
`;
const START = `func (m *madeUp) Start(ctx context.Context, t executor.Task, emit executor.Sink) (executor.Session, error) {
	return m.Executor.Start(ctx, t, emit)
}
`;

// Every addition compiles, so a failing test is not a build failure.
const ADDITIONS = {
  'a new package whose type declares Describe and Start': {
    'internal/madeup/madeup_adapter.go': source('madeup', TYPE, DESCRIBE, START),
  },
  'a file of the main package whose type declares Describe and Start': {
    'madeup_adapter.go': source('main', TYPE, DESCRIBE, START),
  },
  'a new package whose type declares Describe and Start in two files': {
    'internal/madeup/madeup_describe.go': source('madeup', TYPE, DESCRIBE),
    'internal/madeup/madeup_start.go': source('madeup', '', START),
  },
  'a new package whose type wraps an Executor and declares only Start': {
    'internal/madeup/madeup_adapter.go': source('madeup', TYPE, START),
  },
  'a new package where one type declares Describe and another Start': {
    'internal/madeup/madeup_adapter.go': source('madeup', `${TYPE}type other struct{}\n`, START, DESCRIBE.replace('m *madeUp', 'o other')),
  },
  'a test file whose type declares Describe and Start': {
    'internal/madeup/madeup.go': 'package madeup\n',
    'internal/madeup/madeup_adapter_test.go': source('madeup', TYPE, DESCRIBE, START),
  },
  'a package under third_party whose type declares Describe and Start': {
    'third_party/madeup/madeup_adapter.go': source('madeup', TYPE, DESCRIBE, START),
  },
};

// One temporary folder and one copy of cli for all scenarios, so that Go compiles the copy once.
let scratch;
function scratchDir() {
  if (scratch) return scratch;
  scratch = fs.realpathSync(fs.mkdtempSync(path.join(os.tmpdir(), 'adapter-copy-')));
  process.on('exit', () => fs.rmSync(scratch, { recursive: true, force: true }));
  return scratch;
}

// The rest of the repository is linked beside the copy, for tests that read files outside cli.
function copyOfCli(without) {
  const root = path.join(scratchDir(), 'tree');
  const cli = path.join(root, 'cli');
  if (fs.existsSync(root)) return cli;
  fs.mkdirSync(root);
  for (const name of fs.readdirSync(ROOT)) {
    if (name !== 'cli' && name !== '.git') fs.symlinkSync(path.join(ROOT, name), path.join(root, name));
  }
  fs.cpSync(CLI, cli, { recursive: true, filter: from => path.relative(CLI, from) !== path.normalize(without) });
  return cli;
}

After(function () {
  for (const file of this[SLUG]?.added ?? []) fs.rmSync(file, { force: true });
});

function run(command, args, cwd) {
  const r = spawnSync(command, args, { cwd, encoding: 'utf8', timeout: 100000, maxBuffer: 64 * 1024 * 1024 });
  if (r.error) throw r.error;
  return { status: r.status, stdout: r.stdout, text: `${command} ${args.join(' ')} in ${cwd} ended with exit ${r.status}\n${r.stdout}${r.stderr}` };
}

// The test functions of cli, by package folder, that it did not have before this change, whatever their
// names, files and way to read the source are. third_party has its own tests.
function addedTests(cli) {
  const before = new Set(fs.readFileSync(BEFORE, 'utf8').trim().split('\n'));
  const found = new Map();
  const visit = dir => {
    for (const entry of fs.readdirSync(path.join(cli, dir), { withFileTypes: true })) {
      const name = path.join(dir, entry.name);
      if (entry.isDirectory()) {
        if (name !== 'third_party') visit(name);
      } else if (entry.name.endsWith('_test.go')) {
        const text = fs.readFileSync(path.join(cli, name), 'utf8');
        const names = [...text.matchAll(/^func (Test\w+)\(\w+ \*testing\.T\)/gm)].map(m => m[1]).filter(test => !before.has(test));
        if (names.length > 0) found.set(dir, [...(found.get(dir) ?? []), ...names]);
      }
    }
  };
  visit('.');
  return found;
}

function runAddedTests(cli) {
  const all = { names: [], passed: [], failed: [], text: '' };
  for (const [dir, names] of addedTests(cli)) {
    const cwd = path.join(cli, dir);
    const binary = path.join(scratchDir(), 'added.test');
    const build = run('go', ['test', '-c', '-vet=off', '-o', binary, '.'], cwd);
    assert.equal(build.status, 0, build.text);
    const result = run(binary, [`-test.run=^(${names.join('|')})$`, '-test.count=1', '-test.v', '-test.timeout=60s'], cwd);
    const ended = word => [...result.stdout.matchAll(new RegExp(`^--- ${word}: (Test\\w+) `, 'gm'))].map(m => m[1]);
    all.names.push(...names);
    all.passed.push(...ended('PASS'));
    all.failed.push(...ended('FAIL'));
    all.text += result.text;
  }
  return all;
}

function requireTests({ names }) {
  assert.ok(names.length > 0, 'got no Go test in cli beyond those it had before this change, want the check for adapter types');
}

Then(P + 'the folder {string} does not exist', function (folder) {
  assert.equal(fs.existsSync(path.join(ROOT, folder)), false, `got the folder ${folder}, want it gone`);
});

Then(P + 'go list .\\/... in cli names {string} and no package whose path ends in {string}', { timeout: 60000 }, function (kept, gone) {
  const list = run('go', ['list', './...'], CLI);
  assert.equal(list.status, 0, list.text);
  const packages = list.stdout.trim().split('\n');
  assert.ok(packages.includes(kept), `got ${packages.join(', ')}, want ${kept} among them`);
  assert.deepEqual(packages.filter(name => name.endsWith(gone)), []);
});

Given(P + 'a copy of cli without {string} and with {}', function (without, addition) {
  assert.ok(ADDITIONS[addition], `no addition ${JSON.stringify(addition)}`);
  const cli = copyOfCli(without);
  this[SLUG] = { cli, added: [] };
  for (const [name, text] of Object.entries(ADDITIONS[addition])) {
    const file = path.join(cli, name);
    this[SLUG].added.push(file);
    fs.mkdirSync(path.dirname(file), { recursive: true });
    fs.writeFileSync(file, text);
  }
});

When(P + 'the Go tests that this change adds to cli run in the checkout', { timeout: 115000 }, function () {
  this[SLUG] = { result: runAddedTests(CLI) };
});

When(P + 'the Go tests that this change adds to cli run in the copy', { timeout: 115000 }, function () {
  this[SLUG].result = runAddedTests(this[SLUG].cli);
});

Then(P + 'there is at least one and all of them pass', function () {
  const { result } = this[SLUG];
  requireTests(result);
  assert.deepEqual([...result.passed].sort(), [...result.names].sort(), `want ${result.names.join(', ')} to run and pass: ${result.text}`);
});

Then(P + 'at least one of them fails and names {string}', function (file) {
  const { result } = this[SLUG];
  requireTests(result);
  assert.ok(result.failed.length > 0, `none of ${result.names.join(', ')} fails: ${result.text}`);
  assert.ok(result.text.includes(file), `the failure does not name ${file}: ${result.text}`);
});
