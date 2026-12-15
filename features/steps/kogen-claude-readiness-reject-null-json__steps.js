'use strict';
const { execFileSync } = require('node:child_process');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { AfterAll, Given, When, Then } = require('@cucumber/cucumber');
const observe = require('./kogen-claude-readiness-reject-null-json__driver/observe.cjs');
const prefix = 'kogen-claude-readiness-reject-null-json: ';
const cli = path.resolve(__dirname, '../../cli');
const driver = path.join(__dirname, 'kogen-claude-readiness-reject-null-json__driver/main.go');
let buildDir;
let binary;

Given(prefix + 'a pinned managed Claude Code without a stored token returns successful auth status:', function (body) {
  this.authStatus = body + '\n';
});

When(prefix + 'the readiness report is rendered', { timeout: 120000 }, function () {
  if (!binary) {
    buildDir = fs.mkdtempSync(path.join(os.tmpdir(), 'claude-readiness-'));
    const executable = path.join(buildDir, 'report');
    execFileSync('go', ['build', '-o', executable, driver], { cwd: cli, stdio: 'pipe' });
    binary = executable;
  }
  this.modelsReport = execFileSync(binary, { encoding: 'utf8', input: this.authStatus });
});

Then(prefix + 'the complete models report is:', function (expected) {
  observe(this.modelsReport, expected + '\n');
});

AfterAll(function () {
  if (buildDir) fs.rmSync(buildDir, { recursive: true, force: true });
});
