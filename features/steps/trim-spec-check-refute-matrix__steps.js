'use strict';

const assert = require('node:assert/strict');
const { execFile } = require('node:child_process');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { After, Then, When } = require('@cucumber/cucumber');

const slug = 'trim-spec-check-refute-matrix';
const repoRoot = path.resolve(__dirname, '../..');
const specDir = path.join(repoRoot, 'spec');
const realNodeModules = path.join(specDir, 'node_modules');
const realQuint = path.join(realNodeModules, '.bin', 'quint');

function createShimNodeModules(tmpDir, logFile) {
  const shimNm = path.join(tmpDir, 'node_modules');
  const shimBin = path.join(shimNm, '.bin');
  fs.mkdirSync(shimBin, { recursive: true });
  for (const entry of fs.readdirSync(realNodeModules)) {
    if (entry === '.bin') continue;
    fs.symlinkSync(path.join(realNodeModules, entry), path.join(shimNm, entry));
  }
  for (const entry of fs.readdirSync(path.join(realNodeModules, '.bin'))) {
    if (entry === 'quint') continue;
    fs.symlinkSync(
      path.join(realNodeModules, '.bin', entry),
      path.join(shimBin, entry)
    );
  }
  const wrapperPath = path.join(shimBin, 'quint');
  const escapedReal = realQuint.replace(/'/g, "'\\''");
  const escapedLog = logFile.replace(/'/g, "'\\''");
  const script = [
    '#!/bin/sh',
    `if [ "$1" = "run" ]; then printf '%s\\n' "$*" >> '${escapedLog}'; fi`,
    `exec '${escapedReal}' "$@"`,
    '',
  ].join('\n');
  fs.writeFileSync(wrapperPath, script, { mode: 0o755 });
  return shimNm;
}

function runSpecCheck(shimNm) {
  return new Promise((resolve) => {
    const start = process.hrtime.bigint();
    execFile(
      'sh',
      [path.join(specDir, 'check.sh')],
      {
        cwd: repoRoot,
        env: { ...process.env, KOGEN_SPEC_NODE_MODULES: shimNm },
        maxBuffer: 16 * 1024 * 1024,
      },
      (error, stdout, stderr) => {
        const elapsedMs = Number(process.hrtime.bigint() - start) / 1e6;
        resolve({
          status: error ? (typeof error.code === 'number' ? error.code : 1) : 0,
          output: `${stdout}${stderr}`,
          elapsedMs,
        });
      }
    );
  });
}

After(function () {
  const state = this && this[slug];
  if (!state || typeof state !== 'object') return;
  if (typeof state.tmpDir === 'string' && state.tmpDir.length > 0) {
    fs.rmSync(state.tmpDir, { recursive: true, force: true });
    state.tmpDir = null;
  }
});

When(`${slug} runs spec\\/check.sh with Quint invocation logging`, async function () {
  const tmpDir = fs.mkdtempSync(path.join(os.tmpdir(), 'kogen-trim-spec-'));
  const logFile = path.join(tmpDir, 'quint-run.log');
  fs.writeFileSync(logFile, '');
  const shimNm = createShimNodeModules(tmpDir, logFile);
  const result = await runSpecCheck(shimNm);
  const runLines = fs
    .readFileSync(logFile, 'utf8')
    .split('\n')
    .filter((line) => line.length > 0);
  this[slug] = { tmpDir, result, runLines };
});

Then(`${slug} exits with status {int}`, function (expected) {
  const state = this[slug];
  assert.ok(state && state.result, 'spec/check.sh was not executed');
  assert.equal(
    state.result.status,
    expected,
    `got exit status ${state.result.status}, want ${expected}\n${state.result.output}`
  );
});

Then(`${slug} invoked quint run once per model \\({int} total\\)`, function (expected) {
  const state = this[slug];
  assert.ok(state && Array.isArray(state.runLines), 'missing quint run log');
  assert.equal(
    state.runLines.length,
    expected,
    `got ${state.runLines.length} quint run invocations, want ${expected}:\n${state.runLines.join('\n')}`
  );
});

Then(`${slug} output confirms Safety and non-vacuity for:`, function (table) {
  const state = this[slug];
  assert.ok(state && state.result, 'spec/check.sh was not executed');
  const output = state.result.output;
  const rows = table.raw();
  const seenModels = new Set();
  for (const [model, expr] of rows) {
    if (!seenModels.has(model)) {
      seenModels.add(model);
      const header = `== quint run ${model} --invariant Safety `;
      assert.ok(output.includes(header), `missing Safety run header for ${model}`);
    }
    const okLine = `== non-vacuity ok: ${model} reaches (${expr})`;
    assert.ok(output.includes(okLine), `missing non-vacuity confirmation: ${okLine}`);
  }
});

Then(
  `${slug} recorded a positive elapsed duration and printed {string}`,
  function (expected) {
    const state = this[slug];
    assert.ok(state && state.result, 'spec/check.sh was not executed');
    assert.ok(state.result.elapsedMs > 0, `got elapsedMs ${state.result.elapsedMs}, want > 0`);
    assert.ok(
      state.result.output.includes(expected),
      `output missing ${JSON.stringify(expected)}\n${state.result.output}`
    );
  }
);
