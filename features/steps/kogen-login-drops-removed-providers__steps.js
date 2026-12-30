'use strict';
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { spawnSync } = require('node:child_process');
const { Given, When, Then, After } = require('@cucumber/cucumber');

const ROOT = path.resolve(__dirname, '../..');
const WORLD_KEY = 'kogen-login-drops-removed-providers';
const QUESTION = 'Which account do you want to use?';
const EXPECTED_CHOICES = ['ChatGPT', 'Claude subscription', 'Anthropic API key'];
const EXPECTED_REFUSAL_SUFFIX = '(supported: chatgpt, anthropic, claude-code)';
const REMOVED_PROVIDER_LIST = ['supergrok', 'openai-compatible', 'messages-compatible', 'test <provider>'];

const EXPECTED_PROVIDER_HELP = [
  'Usage: kogen provider <command>',
  '',
  'Commands:',
  '  login              On an interactive terminal, ask which account to use and guide the sign-in',
  '  login chatgpt      Sign in with a ChatGPT account',
  '  login anthropic    Save your Anthropic API key privately from stdin',
  '  login claude-code  Sign in with Kogen\'s Claude Code on an interactive terminal; piped input is token storage only',
  '  list [--json]      Show local logins and official compatibility',
  '',
  'Logins belong to this machine, never to a repo.',
  '',
].join('\n');

let builtBinary;
function kogenBinary() {
  if (!builtBinary) {
    const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'kldrp-bin-'));
    const out = path.join(dir, 'kogen');
    const r = spawnSync('go', ['build', '-o', out, '.'], {
      cwd: path.join(ROOT, 'cli'),
      encoding: 'utf8',
      timeout: 100000,
    });
    assert.equal(r.status, 0, 'go build of cli failed: ' + (r.stdout || '') + (r.stderr || ''));
    builtBinary = out;
  }
  return builtBinary;
}

function state(world) {
  if (!world[WORLD_KEY]) world[WORLD_KEY] = {};
  return world[WORLD_KEY];
}

After(function () {
  const s = this[WORLD_KEY];
  if (s && s.home && fs.existsSync(s.home)) {
    fs.rmSync(s.home, { recursive: true, force: true });
  }
});

function extractHandlersConst(js, name) {
  const open = 'const ' + name + ' = `';
  const idx = js.indexOf(open);
  assert.ok(idx >= 0, 'handlers.js missing constant ' + name);
  const rest = js.slice(idx + open.length);
  const end = rest.indexOf('`');
  assert.ok(end >= 0, 'handlers.js constant ' + name + ' has no closing backtick');
  return rest.slice(0, end).replace(/\\n/g, '\n');
}

function extractChapterBlock(md, label) {
  const open = '\n' + label + '\n```\n';
  const text = '\n' + md;
  const idx = text.indexOf(open);
  assert.ok(idx >= 0, 'spec chapter 09 missing block ' + label);
  const rest = text.slice(idx + open.length);
  const end = rest.indexOf('```');
  assert.ok(end >= 0, 'spec chapter 09 block ' + label + ' has no closing fence');
  return rest.slice(0, end);
}

Given('kogen-login-drops-removed-providers: a built kogen binary and an empty home', { timeout: 110000 }, function () {
  const s = state(this);
  s.bin = kogenBinary();
  s.home = fs.realpathSync(fs.mkdtempSync(path.join(os.tmpdir(), 'kldrp-home-')));
});

Given('kogen-login-drops-removed-providers: the handlers helper and spec chapter 09 are readable', function () {
  const s = state(this);
  s.handlers = fs.readFileSync(path.join(ROOT, 'test', 'acceptance', 'support', 'handlers.js'), 'utf8');
  s.chapter = fs.readFileSync(path.join(ROOT, 'spec', 'prose', '09-cli-and-process.md'), 'utf8');
});

When('kogen-login-drops-removed-providers: I run kogen provider login for {string} with piped input', { timeout: 30000 }, function (provider) {
  const s = state(this);
  const r = spawnSync(s.bin, ['provider', 'login', provider], {
    input: 'https://example.com/v1\nsk-fake-key\n',
    encoding: 'utf8',
    timeout: 20000,
    env: { ...process.env, HOME: s.home },
  });
  s.exit = r.status;
  s.out = (r.stdout || '') + (r.stderr || '');
});

When('kogen-login-drops-removed-providers: I run kogen provider test', { timeout: 30000 }, function () {
  const s = state(this);
  const r = spawnSync(s.bin, ['provider', 'test'], {
    encoding: 'utf8',
    timeout: 20000,
    env: { ...process.env, HOME: s.home },
  });
  s.exit = r.status;
  s.out = (r.stdout || '') + (r.stderr || '');
});

When('kogen-login-drops-removed-providers: I run bare kogen provider login on a simulated terminal', { timeout: 30000 }, function () {
  const s = state(this);
  const py = [
    'import os, pty, select, subprocess, sys, time',
    'bin_path, home = sys.argv[1], sys.argv[2]',
    'master, slave = pty.openpty()',
    'env = dict(os.environ, HOME=home)',
    'p = subprocess.Popen([bin_path, "provider", "login"], stdin=slave, stdout=slave, stderr=slave, env=env)',
    'os.close(slave)',
    'buf = b""',
    'deadline = time.time() + 15',
    'while time.time() < deadline:',
    '    r, _, _ = select.select([master], [], [], 0.2)',
    '    if r:',
    '        try:',
    '            chunk = os.read(master, 4096)',
    '        except OSError:',
    '            break',
    '        if not chunk:',
    '            break',
    '        buf += chunk',
    '        if b"Choose a number or a name:" in buf:',
    '            break',
    '    elif p.poll() is not None:',
    '        break',
    'try:',
    '    os.write(master, b"\\n")',
    'except OSError:',
    '    pass',
    'try:',
    '    p.wait(timeout=3)',
    'except subprocess.TimeoutExpired:',
    '    p.kill()',
    '    p.wait(timeout=3)',
    'os.close(master)',
    'sys.stdout.write(buf.decode("utf-8", errors="replace"))',
  ].join('\n');
  const r = spawnSync('python3', ['-I', '-c', py, s.bin, s.home], {
    encoding: 'utf8',
    timeout: 25000,
  });
  assert.equal(r.status, 0, 'pty helper failed: ' + (r.stdout || '') + (r.stderr || ''));
  s.out = r.stdout || '';
});

Then('kogen-login-drops-removed-providers: the command exits 2 with the unknown-provider refusal for {string} and writes no credential file', function (provider) {
  const s = state(this);
  assert.equal(s.exit, 2, 'got exit ' + s.exit + ', want 2; output: ' + s.out);
  const want = "kogen provider login: unknown provider '" + provider + "' " + EXPECTED_REFUSAL_SUFFIX;
  assert.ok(s.out.includes(want), 'got output ' + JSON.stringify(s.out) + ', want substring ' + JSON.stringify(want));
  const credDir = path.join(s.home, '.kogen', 'credentials');
  if (fs.existsSync(credDir)) {
    assert.deepEqual(fs.readdirSync(credDir), [], 'unexpected credential files written in ' + credDir);
  }
});

Then('kogen-login-drops-removed-providers: the command exits 2 with unknown command {string}', function (sub) {
  const s = state(this);
  assert.equal(s.exit, 2, 'got exit ' + s.exit + ', want 2; output: ' + s.out);
  const want = "kogen provider: unknown command '" + sub + "'";
  assert.ok(s.out.includes(want), 'got output ' + JSON.stringify(s.out) + ', want substring ' + JSON.stringify(want));
});

Then('kogen-login-drops-removed-providers: the guided login menu offers exactly ChatGPT, Claude subscription and Anthropic API key', function () {
  const s = state(this);
  const out = s.out.replace(/\r\n/g, '\n');
  const qIdx = out.indexOf(QUESTION);
  assert.ok(qIdx >= 0, 'question missing in: ' + out);
  const menuLines = out.slice(qIdx).split('\n').filter(l => /^\d+\) /.test(l.trim())).map(l => l.trim());
  const wantLines = EXPECTED_CHOICES.map((c, i) => (i + 1) + ') ' + c);
  assert.deepEqual(menuLines, wantLines, 'guided menu lines mismatch; got ' + JSON.stringify(menuLines) + ', want ' + JSON.stringify(wantLines));
  for (const bad of ['SuperGrok', 'Advanced setup', 'openai-compatible', 'messages-compatible']) {
    assert.ok(!out.includes(bad), 'removed choice appeared in guided menu: ' + bad + '\n' + out);
  }
});

Then('kogen-login-drops-removed-providers: topHelp and providerHelp match the remaining commands and spec chapter 09 matches them byte for byte', function () {
  const s = state(this);
  const topHelp = extractHandlersConst(s.handlers, 'topHelp');
  const providerHelp = extractHandlersConst(s.handlers, 'providerHelp');
  const specTop = extractChapterBlock(s.chapter, '`kogen`, `kogen help`:');
  const specProvider = extractChapterBlock(s.chapter, '`kogen provider`:');

  assert.ok(!topHelp.includes('kogen provider test'), 'topHelp still lists kogen provider test');
  for (const bad of REMOVED_PROVIDER_LIST) {
    assert.ok(!providerHelp.includes(bad), 'providerHelp still contains ' + bad);
  }
  assert.equal(providerHelp, EXPECTED_PROVIDER_HELP, 'providerHelp bytes mismatch');
  assert.equal(specTop, topHelp, 'spec chapter 09 top help differs from handlers.js topHelp');
  assert.equal(specProvider, providerHelp, 'spec chapter 09 provider help differs from handlers.js providerHelp');
});
