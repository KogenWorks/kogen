'use strict';

const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const { Then } = require('@cucumber/cucumber');

const pkg = path.resolve(__dirname, '../../cli/internal/claudecode');
const read = file => fs.readFileSync(path.join(pkg, file), 'utf8');
const body = (source, name) => source.match(new RegExp(`^func (?:\\([^\\n]*\\) )?${name}\\([^]*?\\n}`, 'm'))?.[0] ?? '';

Then('simplify-kogen: the Claude Code adapter has no unused download or sync overrides', function () {
  const adapter = read('claudecode.go').match(/^type adapter struct \{[^]*?\n}/m)?.[0];
  assert.ok(adapter, 'claudecode.go: adapter struct not found');
  const remaining = adapter.match(/^\s*(downloadIdle|downloadHeader|downloadRetryDelay|sync)\b/gm) ?? [];
  for (const file of fs.readdirSync(pkg).filter(name => name.endsWith('.go'))) {
    const names = read(file).match(/\b(setDownloadRetryDelayForTest|setDownloadIdleTimeoutForTest|setDownloadHeaderTimeoutForTest|setSyncForTest)\b|\.\s*(downloadIdle|downloadHeader|downloadRetryDelay)\b/g) ?? [];
    remaining.push(...names.map(name => `${file}: ${name}`));
  }
  assert.deepEqual(remaining.map(name => name.trim()), [], 'got remaining override names, want none');
});

Then('simplify-kogen: the header and idle timeouts are {int} seconds and the base retry delay is {int} milliseconds across at most {int} attempts', function (seconds, milliseconds, attempts) {
  const runtime = read('runtime.go');
  const compact = text => text.replace(/\s/g, '');
  const failures = [
    ['header timeout', runtime, new RegExp(`^const downloadHeaderTimeout = ${seconds} \\* time\\.Second$`, 'm')],
    ['idle timeout', runtime, new RegExp(`^const downloadIdleTimeout = ${seconds} \\* time\\.Second$`, 'm')],
    ['retry delay', runtime, new RegExp(`^const downloadRetryDelay = ${milliseconds} \\* time\\.Millisecond$`, 'm')],
    ['attempt count', runtime, new RegExp(`^const downloadAttempts = ${attempts}$`, 'm')],
    ['header timer uses the constant directly', compact(body(runtime, 'doBounded')), /time\.AfterFunc\(downloadHeaderTimeout,cancel\)/],
    ['idle reader uses the constant directly', compact(body(runtime, 'downloadBinary')), /newIdleReader\(resp\.Body,downloadIdleTimeout,cancel\)/],
    ['retry pause scales the constant by attempt', compact(body(runtime, 'installLocked')), /time\.NewTimer\((?:time\.Duration\(attempt\)\*downloadRetryDelay|downloadRetryDelay\*time\.Duration\(attempt\))\)/],
  ].filter(([, text, expected]) => !expected.test(text)).map(([label]) => label);
  assert.deepEqual(failures, [], 'runtime.go: got mismatches in fixed download policy, want none');
});

Then('simplify-kogen: installation flushes use native file sync without dispatch', function () {
  const runtime = read('runtime.go');
  const flush = body(runtime, 'flushFile');
  const sync = body(runtime, 'syncFile');
  const direct = /\berr\s*=\s*\w+\.Sync\(\)/.test(flush);
  const delegated = /\berr\s*=\s*(?:\w+\.)?syncFile\(\w+\)/.test(flush) && /\{\s*return\s+\w+\.Sync\(\)\s*}$/.test(sync);
  assert.ok((direct || delegated) && !/\.\s*sync\b/.test(runtime), 'runtime.go: want the flush to call File.Sync directly or through an unconditional syncFile, with no sync override');
});
