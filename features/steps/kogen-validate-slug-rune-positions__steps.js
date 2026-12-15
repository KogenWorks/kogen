'use strict';

const assert = require('node:assert/strict');
const { execFileSync, spawnSync } = require('node:child_process');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { AfterAll, When, Then } = require('@cucumber/cucumber');

const prefix = 'kogen-validate-slug-rune-positions: ';
const result = Symbol(prefix);
let scratch;

When(prefix + 'I shape the slug {string} with empty stdin', { timeout: 120000 }, function (slug) {
  if (!scratch) {
    scratch = fs.mkdtempSync(path.join(os.tmpdir(), 'kogen-validate-slug-'));
    fs.mkdirSync(path.join(scratch, 'bin'));
    execFileSync('go', ['build', '-o', path.join(scratch, 'bin', 'kogen'), '.'], {
      cwd: path.resolve(__dirname, '../../cli'), stdio: ['ignore', 'pipe', 'pipe'],
    });
  }
  const cwd = fs.mkdtempSync(path.join(scratch, 'project-'));
  const { status, signal, stdout, stderr, error } = spawnSync(path.join(scratch, 'bin', 'kogen'),
    ['intent', 'shape', '--', slug, '-'], {
      cwd, env: { ...process.env, HOME: cwd }, input: '', encoding: 'utf8',
    });
  if (error) throw error;
  this[result] = { status, signal, stdout, stderr };
});

Then(prefix + 'the command exits with {int} and its only output is:', function (status, line) {
  const want = { status, signal: null, stdout: line + '\n', stderr: '' };
  assert.deepStrictEqual(this[result], want, `got ${JSON.stringify(this[result])}; want ${JSON.stringify(want)}`);
});

AfterAll(function () {
  if (scratch) fs.rmSync(scratch, { recursive: true, force: true });
});
