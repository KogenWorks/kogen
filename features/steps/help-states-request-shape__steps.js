const { Given, When, Then, After } = require('@cucumber/cucumber');
const assert = require('node:assert/strict');
const { execFile } = require('node:child_process');
const crypto = require('node:crypto');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');

const P = 'help-states-request-shape: ';
const OTHER_PAGES = [
  'kogen help', 'generate', 'init', 'uninstall', 'version', 'context', 'completion', 'completion zsh', 'intent',
  'provider', 'provider login', 'provider test', 'provider update', 'provider list', 'intent check-request',
  'intent recheck', 'intent approve', 'intent build', 'intent resume', 'intent resume-corrected', 'intent recover',
  'intent list', 'intent inspect', 'intent preflight', 'intent usage', 'intent export',
];

function run(command, args, cwd) {
  return new Promise((resolve) => {
    execFile(command, args, { cwd, encoding: 'utf8', maxBuffer: 16 * 1024 * 1024 }, (error, stdout, stderr) => {
      resolve({ status: error ? error.code : 0, stdout, out: stdout + stderr });
    });
  });
}

After(function () {
  if (this.helpStatesRequestShapeDir) fs.rmSync(this.helpStatesRequestShapeDir, { recursive: true, force: true });
});

Given(P + 'the kogen program is built from this checkout', { timeout: 110000 }, async function () {
  this.helpStatesRequestShapeDir = fs.mkdtempSync(path.join(os.tmpdir(), 'help-shape-'));
  this.helpStatesRequestShapeBin = path.join(this.helpStatesRequestShapeDir, 'kogen');
  const built = await run('go', ['build', '-o', this.helpStatesRequestShapeBin, '.'], 'cli');
  assert.equal(built.status, 0, `go build in cli failed:\n${built.out}`);
});

When(P + 'I run {string}', async function (command) {
  const [program, ...args] = command.split(' ');
  assert.equal(program, 'kogen');
  this.helpStatesRequestShapeRun = await run(this.helpStatesRequestShapeBin, args);
});

Then(P + 'it exits with status {int}', function (status) {
  const result = this.helpStatesRequestShapeRun;
  assert.equal(result.status, status, result.out);
});

Then(P + 'the page has this line:', function (line) {
  const page = this.helpStatesRequestShapeRun.stdout;
  assert.ok(page.split('\n').includes(line), `got page:\n${page}\nwant the line:\n${line}`);
});

Then(P + 'the other {int} help pages still have the SHA-256 {string}', { timeout: 60000 }, async function (count, want) {
  assert.equal(OTHER_PAGES.length, count);
  const hash = crypto.createHash('sha256');
  for (const page of OTHER_PAGES) {
    const args = page === 'kogen help' ? ['help'] : [...page.split(' '), '--help'];
    const result = await run(this.helpStatesRequestShapeBin, args);
    assert.equal(result.status, 0, `kogen ${args.join(' ')}:\n${result.out}`);
    hash.update(result.stdout);
  }
  assert.equal(hash.digest('hex'), want, 'a help page other than intent shape changed');
});

Then(P + 'this command exits {int}:', async function (status, command) {
  const result = await run('sh', ['-c', command]);
  assert.equal(result.status, status, `${command}\ngot status ${result.status}, want ${status}\n${result.out}`);
});

// The lines of a Markdown text that are outside fenced code blocks, as [index, line] pairs.
function proseLines(lines) {
  let fenced = false;
  return [...lines.entries()].filter(([, line]) => {
    if (line.startsWith('```')) {
      fenced = !fenced;
      return false;
    }
    return !fenced;
  });
}

Then(P + 'the subsection {string} of {string} is at most {int} bytes', function (title, section, limit) {
  const lines = fs.readFileSync('docs/getting-started.md', 'utf8').split('\n');
  const prose = proseLines(lines);
  const start = prose.find(([, line]) => line === section);
  assert.ok(start, `docs/getting-started.md has no heading ${section}`);
  const next = prose.find(([i, line]) => i > start[0] && /^#{1,2} /.test(line));
  const end = next ? next[0] : lines.length;
  const sub = prose.find(([i, line]) => i > start[0] && i < end && line === title);
  assert.ok(sub, `${section} has no subsection ${title}`);
  const after = prose.find(([i, line]) => i > sub[0] && /^#{1,3} /.test(line));
  const text = lines.slice(sub[0], after ? after[0] : lines.length).join('\n').trimEnd() + '\n';
  this.helpStatesRequestShapeSubsection = text;
  assert.ok(Buffer.byteLength(text) <= limit, `${title} is ${Buffer.byteLength(text)} bytes, want at most ${limit}:\n${text}`);
});

Then(P + 'that subsection says:', function (table) {
  const plain = (text) => text.replace(/[`*_]/g, '').replace(/\s+/g, ' ').toLowerCase();
  const text = plain(this.helpStatesRequestShapeSubsection);
  for (const [phrase] of table.raw()) {
    assert.ok(text.includes(plain(phrase)), `the subsection lacks "${phrase}":\n${this.helpStatesRequestShapeSubsection}`);
  }
});

Then(P + '{string} has this whole line:', function (file, line) {
  assert.ok(fs.readFileSync(file, 'utf8').split('\n').includes(line), `${file} lacks the line:\n${line}`);
});

Then(P + 'the kogen intent commands in the code blocks of {string} are, in order:', function (file, table) {
  let fenced = false;
  const commands = [];
  for (const line of fs.readFileSync(file, 'utf8').split('\n')) {
    if (line.startsWith('```')) fenced = !fenced;
    else if (fenced && line.startsWith('kogen intent ')) commands.push(line.replace(/\s+#.*$/, ''));
  }
  assert.deepEqual(commands, table.raw().map(([command]) => command));
});
