'use strict';
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { spawnSync } = require('node:child_process');
const { Given, When, Then } = require('@cucumber/cucumber');

const ROOT = path.resolve(__dirname, '../..');
const PTY_SCRIPT = [
  'import os, pty, select, subprocess, sys, time',
  'm, s = pty.openpty()',
  'env = dict(os.environ, HOME=sys.argv[2])',
  'p = subprocess.Popen([sys.argv[1], "provider", "login"], stdin=s, stdout=s, stderr=s, env=env, close_fds=True)',
  'os.close(s)',
  'out = bytearray()',
  'sent = False',
  'deadline = time.monotonic() + 15.0',
  'while time.monotonic() < deadline:',
  '    r, _, _ = select.select([m], [], [], 0.2)',
  '    if r:',
  '        try:',
  '            chunk = os.read(m, 4096)',
  '        except OSError:',
  '            break',
  '        if not chunk:',
  '            break',
  '        out.extend(chunk)',
  '        if not sent and b"Choose a number or a name:" in out:',
  '            os.write(m, b"99\\n")',
  '            sent = True',
  '    elif p.poll() is not None:',
  '        break',
  'try:',
  '    p.wait(timeout=5)',
  'except subprocess.TimeoutExpired:',
  '    p.kill()',
  '    p.wait()',
  'os.close(m)',
  'sys.stdout.write(out.decode("utf-8", "replace"))',
].join('\n');

let builtBinary;
function kogenBinary() {
  if (!builtBinary) {
    const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'kogen-remove-opencode-go-'));
    const out = path.join(dir, 'kogen');
    const r = spawnSync('go', ['build', '-o', out, '.'], {
      cwd: path.join(ROOT, 'cli'),
      encoding: 'utf8',
      timeout: 100000,
    });
    assert.equal(r.status, 0, 'go build in cli/ failed:\n' + (r.stdout || '') + (r.stderr || ''));
    builtBinary = out;
  }
  return builtBinary;
}

function runKogen(home, args, input = '') {
  const r = spawnSync(kogenBinary(), args, {
    cwd: home,
    input,
    encoding: 'utf8',
    timeout: 30000,
    env: { ...process.env, HOME: home },
  });
  return { status: r.status, stdout: r.stdout || '', stderr: r.stderr || '' };
}

Given('remove-opencode-go-cli: a built kogen binary and an empty home', { timeout: 110000 }, function () {
  kogenBinary();
  this.home = fs.realpathSync(fs.mkdtempSync(path.join(os.tmpdir(), 'kogen-home-')));
});

Given('remove-opencode-go-cli: the repository checkout', function () {
  this.root = ROOT;
});

When('remove-opencode-go-cli: I run kogen provider login opencode-go with empty input', { timeout: 30000 }, function () {
  this.result = runKogen(this.home, ['provider', 'login', 'opencode-go'], '');
});

When('remove-opencode-go-cli: I run kogen provider list', { timeout: 30000 }, function () {
  this.result = runKogen(this.home, ['provider', 'list']);
});

When('remove-opencode-go-cli: I inspect provider login help, provider usage, guided sign-in and zsh completion', { timeout: 60000 }, function () {
  this.loginHelp = runKogen(this.home, ['provider', 'login', '--help']);
  this.providerUsage = runKogen(this.home, ['provider']);
  this.completion = runKogen(this.home, ['completion', 'zsh']);
  const ptyRun = spawnSync('python3', ['-I', '-c', PTY_SCRIPT, kogenBinary(), this.home], {
    cwd: this.home,
    encoding: 'utf8',
    timeout: 30000,
  });
  assert.equal(ptyRun.status, 0, 'python3 PTY runner failed:\n' + (ptyRun.stdout || '') + (ptyRun.stderr || ''));
  this.guidedOut = ptyRun.stdout || '';
});

When('remove-opencode-go-cli: I run the kogen-loop consumes tests and TestInstalledKeyLoginUnderPipesAndATerminal', { timeout: 110000 }, function () {
  this.consumesRun = spawnSync('go', ['test', '-v', '-count=1', './consumes/kogen-loop/...'], {
    cwd: path.join(this.root, 'cli'),
    encoding: 'utf8',
    timeout: 100000,
  });
  this.installedRun = spawnSync('go', ['test', '-v', '-count=1', '-run', '^TestInstalledKeyLoginUnderPipesAndATerminal$', '.'], {
    cwd: path.join(this.root, 'cli'),
    encoding: 'utf8',
    timeout: 100000,
  });
});

Then('remove-opencode-go-cli: the command exits with code {int}', function (want) {
  assert.equal(
    this.result.status,
    want,
    `expected exit code ${want}, got ${this.result.status}\nstdout:\n${this.result.stdout}\nstderr:\n${this.result.stderr}`
  );
});

Then('remove-opencode-go-cli: stdout reports unknown provider {string} without naming it in the supported list', function (retired) {
  const firstLine = this.result.stdout.split('\n')[0] || '';
  assert.ok(
    firstLine.includes(`unknown provider '${retired}'`),
    `expected unknown provider '${retired}' on first line, got:\n${this.result.stdout}`
  );
  const match = firstLine.match(/\(supported: ([^)]+)\)/);
  assert.ok(match, `expected supported provider list in first line, got:\n${firstLine}`);
  const supported = match[1].split(',').map(s => s.trim());
  assert.ok(!supported.includes(retired), `supported list still includes ${retired}: ${firstLine}`);
  for (const kept of ['chatgpt', 'supergrok', 'anthropic', 'claude-code', 'openai-compatible']) {
    assert.ok(supported.includes(kept), `supported list missing ${kept}: ${firstLine}`);
  }
  const rest = this.result.stdout.slice(firstLine.length);
  assert.ok(!rest.includes(retired), `usage text after error still mentions ${retired}:\n${rest}`);
});

Then('remove-opencode-go-cli: stdout lists the offered providers and no line for {string}', function (retired) {
  const lines = this.result.stdout.split('\n');
  for (const expected of [
    'chatgpt: not signed in',
    'supergrok: not signed in',
    'anthropic: not signed in',
    'claude-code: not signed in',
    'states chatgpt: none',
    'states supergrok: none',
    'states anthropic: none',
    'states claude-code: none',
  ]) {
    assert.ok(lines.includes(expected), `expected line ${JSON.stringify(expected)} in stdout:\n${this.result.stdout}`);
  }
  const retiredLines = lines.filter(line => line.includes(retired));
  assert.deepEqual(retiredLines, [], `unexpected lines for ${retired} in stdout:\n${retiredLines.join('\n')}`);
});

Then('remove-opencode-go-cli: provider login help and provider usage omit {string} and {string}', function (slug, label) {
  assert.equal(this.loginHelp.status, 0, `kogen provider login --help failed:\n${this.loginHelp.stdout}\n${this.loginHelp.stderr}`);
  assert.equal(this.providerUsage.status, 0, `kogen provider failed:\n${this.providerUsage.stdout}\n${this.providerUsage.stderr}`);
  for (const [cmd, text] of [['kogen provider login --help', this.loginHelp.stdout], ['kogen provider', this.providerUsage.stdout]]) {
    assert.ok(!text.includes(slug), `${cmd} still mentions ${slug}:\n${text}`);
    assert.ok(!text.includes(label), `${cmd} still mentions ${label}:\n${text}`);
  }
});

Then('remove-opencode-go-cli: guided sign-in lists the five remaining account choices without {string}', function (label) {
  assert.ok(this.guidedOut.includes('Which account do you want to use?'), `guided prompt missing:\n${this.guidedOut}`);
  assert.ok(!this.guidedOut.includes(label), `guided sign-in still offers ${label}:\n${this.guidedOut}`);
  let cursor = this.guidedOut.indexOf('Which account do you want to use?');
  for (const choice of ['ChatGPT', 'Claude subscription', 'Anthropic API key', 'SuperGrok', 'Advanced setup']) {
    const next = this.guidedOut.indexOf(choice, cursor);
    assert.ok(next >= 0, `guided sign-in missing ${choice} in order:\n${this.guidedOut}`);
    cursor = next + choice.length;
  }
});

Then('remove-opencode-go-cli: zsh completion omits {string} and keeps the offered login providers', function (retired) {
  assert.equal(this.completion.status, 0, `kogen completion zsh failed:\n${this.completion.stdout}\n${this.completion.stderr}`);
  assert.ok(!this.completion.stdout.includes(retired), `zsh completion still mentions ${retired}:\n${this.completion.stdout}`);
  for (const kept of ['chatgpt', 'supergrok', 'anthropic', 'claude-code', 'openai-compatible']) {
    assert.ok(this.completion.stdout.includes(kept), `zsh completion missing ${kept}:\n${this.completion.stdout}`);
  }
});

Then('remove-opencode-go-cli: both Go test runs pass', function () {
  const consumesOut = (this.consumesRun.stdout || '') + (this.consumesRun.stderr || '');
  assert.equal(
    this.consumesRun.status,
    0,
    `go test -v -count=1 ./consumes/kogen-loop/... failed (exit ${this.consumesRun.status}):\n${consumesOut}`
  );
  assert.ok(
    consumesOut.includes('PASS') && !consumesOut.includes('[no tests to run]'),
    `go test -v -count=1 ./consumes/kogen-loop/... ran no passing tests:\n${consumesOut}`
  );
  const installedOut = (this.installedRun.stdout || '') + (this.installedRun.stderr || '');
  assert.equal(
    this.installedRun.status,
    0,
    `go test -v -count=1 -run ^TestInstalledKeyLoginUnderPipesAndATerminal$ . failed (exit ${this.installedRun.status}):\n${installedOut}`
  );
  assert.ok(
    installedOut.includes('--- PASS: TestInstalledKeyLoginUnderPipesAndATerminal ('),
    `TestInstalledKeyLoginUnderPipesAndATerminal did not pass (absent, skipped or ran zero times) in package cli/:\n${installedOut}`
  );
});

Then('remove-opencode-go-cli: no test file under {string} contains {string} or {string}', function (relDir, name1, name2) {
  const dir = path.join(this.root, relDir);
  const files = fs.readdirSync(dir).filter(f => f.endsWith('_test.go')).sort();
  assert.ok(files.length > 0, `no *_test.go files found in ${relDir}`);
  const hits = [];
  for (const file of files) {
    const text = fs.readFileSync(path.join(dir, file), 'utf8');
    if (text.includes(name1) || text.includes(name2)) {
      hits.push(path.join(relDir, file));
    }
  }
  assert.deepEqual(hits, [], `test files still mention ${name1} or ${name2}: ${hits.join(', ')}`);
});
