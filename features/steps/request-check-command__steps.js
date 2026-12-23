'use strict';

const assert = require('node:assert/strict');
const { execFileSync, spawn } = require('node:child_process');
const fs = require('node:fs');
const http = require('node:http');
const os = require('node:os');
const path = require('node:path');

const root = path.resolve(__dirname, '../..');

// The observations of a finished run, { code, out }, shared by the steps and the self-check below.
function givesLines(run, pairs) {
  for (const [number, text] of pairs) {
    const line = run.out.split('\n').find(l => l.includes(text));
    assert.ok(line, `the output lacks ${JSON.stringify(text)}:\n${run.out}`);
    const numbers = line.replace(text, '').match(/\d+/g) || [];
    assert.ok(numbers.includes(String(number)), `${JSON.stringify(text)} is not given as line ${number}:\n${run.out}`);
  }
}
function isJSON(run, want) {
  let got;
  try { got = JSON.parse(run.out); } catch { assert.fail(`the output is not one JSON object:\n${run.out}`); }
  assert.deepEqual(got, want);
}
function exitIs(run, code) {
  assert.equal(run.code, code, `exit code ${run.code}, want ${code}:\n${run.out}${run.err || ''}`);
}

function selfCheck(mode) {
  const quotes = ['Uploads are limited to 1,000 rows.', 'Uploads have no row limit.'];
  const swapped = mode === 'bad';
  const text = { code: 5, out: `line ${swapped ? 7 : 3}: ${quotes[0]}\nline ${swapped ? 3 : 7}: ${quotes[1]}\n` };
  const findings = [{ kind: 'contradiction', lines: [3, 7], quotes, why: 'both' }];
  exitIs(text, 5);
  isJSON({ code: 5, out: `${JSON.stringify({ findings })}\n` }, { findings });
  try {
    givesLines(text, [[3, quotes[0]], [7, quotes[1]]]);
  } catch (e) {
    if (e.code !== 'ERR_ASSERTION') throw e;
    console.log('rejected wrong line numbers');
    process.exitCode = 1;
    return;
  }
  console.log('accepted both lines with their numbers');
}

if (require.main === module) {
  selfCheck(process.argv[2]);
} else {
  const { After, Given, Then, When } = require('@cucumber/cucumber');
  const P = 'request-check-command: ';
  const key = Symbol('request-check-command');
  const slow = { timeout: 115000 };
  let built;

  // The CLI is built once per process and copied into the install folder of each fixture.
  function binary() {
    if (!built) {
      const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'kogen-rcc-bin-'));
      process.once('exit', () => fs.rmSync(dir, { recursive: true, force: true }));
      execFileSync('go', ['build', '-o', path.join(dir, 'kogen'), '.'], { cwd: path.join(root, 'cli'), timeout: 110000 });
      built = path.join(dir, 'kogen');
    }
    return built;
  }

  function git(w, ...args) {
    return execFileSync('git', args, { cwd: w.project, env: w.env, encoding: 'utf8' });
  }
  function intents(w) {
    const dir = path.join(w.project, '.kogen', 'intents');
    return fs.existsSync(dir) ? fs.readdirSync(dir, { recursive: true }).sort() : [];
  }
  function state(w) {
    return { status: git(w, 'status', '--porcelain', '--untracked-files=all'), head: git(w, 'rev-parse', 'HEAD'), intents: intents(w) };
  }

  // One streamed answer of the model: a single call of the request check's answer tool.
  function answer(contradictions) {
    const frame = v => `data: ${JSON.stringify(v)}\n\n`;
    return frame({ type: 'response.output_item.done', output_index: 0, item: { type: 'function_call', id: 'fc_1', call_id: 'call_1',
      name: 'submit_request_check', arguments: JSON.stringify({ request_contradictions: contradictions }), status: 'completed' } }) +
      frame({ type: 'response.completed', response: { usage: { input_tokens: 100, input_tokens_details: { cached_tokens: 0 },
        output_tokens: 20, output_tokens_details: { reasoning_tokens: 5 } } } });
  }

  async function fixture(request) {
    const w = { tmp: fs.mkdtempSync(path.join(os.tmpdir(), 'kogen-rcc-')), request: `${request}\n`, reply: null };
    w.project = path.join(w.tmp, 'project');
    w.bin = path.join(w.tmp, 'install', 'bin', 'kogen');
    const write = (file, text, mode) => {
      fs.mkdirSync(path.dirname(path.join(w.tmp, file)), { recursive: true });
      fs.writeFileSync(path.join(w.tmp, file), text, { mode });
    };
    write('install/node-path', `${process.execPath}\n`);
    fs.mkdirSync(path.dirname(w.bin));
    fs.copyFileSync(binary(), w.bin);
    fs.mkdirSync(path.join(w.tmp, 'install/lib/cucumber'), { recursive: true });
    fs.symlinkSync(path.resolve(path.dirname(require.resolve('@cucumber/cucumber/package.json')), '../..'),
      path.join(w.tmp, 'install/lib/cucumber/node_modules'), 'dir');
    w.server = http.createServer((req, res) => {
      req.resume();
      req.on('end', () => {
        if (w.reply) res.writeHead(200, { 'Content-Type': 'text/event-stream' }).end(w.reply);
        else res.writeHead(400).end('{"error":{"message":"refused by the stand-in","code":"invalid_request_error"}}');
      });
    });
    await new Promise(resolve => w.server.listen(0, '127.0.0.1', resolve));
    const url = `http://127.0.0.1:${w.server.address().port}`;
    w.env = Object.fromEntries(Object.entries(process.env).filter(([k]) => !/^(GIT_|KOGEN_)/.test(k)));
    Object.assign(w.env, { HOME: path.join(w.tmp, 'home'), GIT_CONFIG_GLOBAL: '/dev/null', GIT_CONFIG_NOSYSTEM: '1',
      KOGEN_PROVIDER_URL: url, KOGEN_AUTH_URL: url });
    write('home/.kogen/credentials/chatgpt.json', JSON.stringify({ client_id: 'oaiapp_fixture', access_token: 'fake-access',
      refresh_token: 'fake-refresh', expires_at: Math.floor(Date.now() / 1000) + 3600 }), 0o600);
    write('request.md', w.request);
    write('project/.gitignore', '.kogen/local/\n');
    write('project/README.md', '# Fixture\n');
    write('project/.kogen/project.yaml', 'version: 1\ncommands:\n  acceptance: {run: sh accept.sh, steps_dir: features/steps}\n');
    write('project/accept.sh', ': > "$KOGEN_ACCEPTANCE_REPORT"\n');
    write('project/features/steps/fixture_steps.js', '// fixture steps\n');
    git(w, 'init', '-q');
    git(w, 'config', 'user.name', 'Fixture Owner');
    git(w, 'config', 'user.email', 'fixture@example.invalid');
    git(w, 'config', 'commit.gpgsign', 'false');
    git(w, 'add', '-A');
    git(w, 'commit', '-qm', 'Fixture project');
    return w;
  }

  async function dispose(w) {
    if (!w) return;
    w.server.closeAllConnections();
    await new Promise(resolve => w.server.close(resolve));
    fs.rmSync(w.tmp, { recursive: true, force: true });
  }

  function run(w, command, { cwd = w.tmp, input = '' } = {}) {
    const [program, ...args] = command.split(' ');
    assert.equal(program, 'kogen');
    return new Promise((resolve, reject) => {
      const child = spawn(w.bin, args, { cwd, env: w.env, timeout: 100000 });
      const r = { out: '', err: '' };
      child.stdout.on('data', d => { r.out += d; });
      child.stderr.on('data', d => { r.err += d; });
      child.stdin.on('error', () => {}); // a command that does not read its input may close it first
      child.on('error', reject);
      child.on('close', code => resolve({ ...r, code }));
      child.stdin.end(input);
    });
  }

  Given(P + 'a project and the request', slow, async function (request) {
    await dispose(this[key]);
    this[key] = undefined;
    this[key] = await fixture(request);
  });
  Given(P + 'the model reports {string} against {string} because {string}', function (first, second, why) {
    this[key].reply = answer([{ request_quotes: [first, second], why }]);
  });
  Given(P + 'the model reports no contradiction', function () { this[key].reply = answer([]); });
  Given(P + 'the model answers every call with an error', function () { this[key].reply = null; });
  Given(P + 'kogen intent shape refuses the request with {int} finding line(s)', slow, async function (count) {
    const w = this[key];
    const shaped = await run(w, 'kogen intent shape fixture request.md --project project');
    w.finding = shaped.out.split('\n').filter(l => l.startsWith('  '));
    assert.notEqual(shaped.code, 0, shaped.out);
    assert.equal(w.finding.length, count, `kogen intent shape printed:\n${shaped.out}${shaped.err}`);
    assert.match(w.finding[0], /request line 4.*request line 5/);
  });

  When(P + 'I run {string}', slow, async function (command) {
    const w = this[key];
    w.before = state(w);
    w.run = await run(w, command);
  });
  When(P + 'I run {string} inside the project with the request on standard input', slow, async function (command) {
    const w = this[key];
    w.before = state(w);
    w.run = await run(w, command, { cwd: w.project, input: w.request });
  });

  Then(P + 'the exit code is {int}', function (code) { exitIs(this[key].run, code); });
  Then(P + 'the exit code is neither {int} nor {int}', function (a, b) {
    const { code, out } = this[key].run;
    assert.ok(Number.isInteger(code) && code !== a && code !== b, `exit code ${code}:\n${out}`);
  });
  Then(P + 'the output gives line {int} {string} and line {int} {string}', function (n, first, m, second) {
    givesLines(this[key].run, [[n, first], [m, second]]);
  });
  Then(P + 'the output contains {string}', function (text) {
    assert.ok(this[key].run.out.includes(text), `the output lacks ${JSON.stringify(text)}:\n${this[key].run.out}`);
  });
  Then(P + 'the output does not contain {string}', function (text) {
    assert.ok(!this[key].run.out.includes(text), `the output has ${JSON.stringify(text)}:\n${this[key].run.out}`);
  });
  Then(P + 'the output is {string}', function (text) { assert.equal(this[key].run.out, `${text}\n`); });
  Then(P + 'the output is an error line of Kogen', function () {
    assert.match(this[key].run.out, /^[a-z]+\/[a-z_]+: \S/, 'expected <class>/<reason>: <detail>');
  });
  Then(P + 'the output is one JSON object equal to', function (text) { isJSON(this[key].run, JSON.parse(text)); });
  Then(P + 'the output has the finding line that kogen intent shape printed', function () {
    const w = this[key];
    assert.deepEqual(w.run.out.split('\n').filter(l => l.startsWith('  ')), w.finding);
  });
  Then(P + 'the JSON findings are that line with the kind {string}', function (kind) {
    const w = this[key];
    isJSON(w.run, { findings: w.finding.map(l => ({ kind, text: l.slice(2) })) });
  });
  Then(P + 'the project has the Git status and the Intents it had before', function () {
    const w = this[key];
    assert.deepEqual(state(w), w.before);
    assert.ok(!fs.existsSync(path.join(w.project, '.kogen/local/shaping')), 'the command started a shaping');
  });

  Then(P + 'the command reference and the intentHelp text hold this output', function () {
    const page = this[key].run.out;
    const chapter = fs.readFileSync(path.join(root, 'spec/prose/09-cli-and-process.md'), 'utf8');
    assert.ok(chapter.includes(`\n\`kogen intent\`:\n\`\`\`\n${page}\`\`\`\n`), 'chapter 09 does not hold the printed page');
    assert.match(chapter, /^kogen intent check-request /m, 'CLI-1 of chapter 09 does not list the command');
    const handlers = fs.readFileSync(path.join(root, 'test/acceptance/support/handlers.js'), 'utf8');
    assert.ok(handlers.includes(`const intentHelp = \`${page.replaceAll('\n', '\\n')}\`;`), 'intentHelp is not the printed page');
  });
  Then(P + 'Zsh offers {string} beside {string} after kogen intent', slow, async function (added, kept) {
    const w = this[key];
    const completion = await run(w, 'kogen completion zsh');
    exitIs(completion, 0);
    const file = path.join(w.tmp, '_kogen');
    fs.writeFileSync(file, completion.out);
    const script = 'compdef() { :; }\ncompadd() { print -l -- "$@"; }\nsource "$1"\nwords=(kogen intent ""); CURRENT=3; PREFIX=""; _kogen\n';
    const offered = execFileSync('zsh', ['-f', '-c', script, 'fixture', file], { env: w.env, encoding: 'utf8' }).split('\n');
    for (const name of [added, kept]) assert.ok(offered.includes(name), `Zsh does not offer ${name}: ${offered.join(' ')}`);
  });

  After({ tags: '@request-check-command' }, async function () { await dispose(this[key]); });
}
