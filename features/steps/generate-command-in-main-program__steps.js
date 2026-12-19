'use strict';

const assert = require('node:assert/strict');
const fs = require('node:fs');
const http = require('node:http');
const os = require('node:os');
const path = require('node:path');
const { spawn, spawnSync } = require('node:child_process');
const { Given, When, Then, After, AfterAll } = require('@cucumber/cucumber');

const P = 'generate-command-in-main-program: ';
let scratchRoot;
let binaryPath;
const activeServers = [];

function ensureBinary() {
  if (binaryPath) return binaryPath;
  scratchRoot = fs.realpathSync(fs.mkdtempSync(path.join(os.tmpdir(), 'kogen-generate-')));
  const target = path.join(scratchRoot, 'kogen');
  const build = spawnSync('go', ['build', '-o', target, '.'], {
    cwd: path.resolve(__dirname, '../../cli'),
    encoding: 'utf8',
    timeout: 95000,
  });
  if (build.error) throw build.error;
  assert.equal(
    build.status,
    0,
    `go build in cli failed (exit ${build.status}): ${build.stderr || build.stdout}`
  );
  binaryPath = target;
  return binaryPath;
}

function makeTempDir(prefix) {
  return fs.realpathSync(fs.mkdtempSync(path.join(scratchRoot, prefix)));
}

function startFixtureMenu() {
  const fixtureMenu = {
    starting_points: [
      {
        commands: {
          create: "sh -c 'mkdir -p \"$1\" && printf \"sp1\" > \"$1/created.txt\" && echo \"generator-log\"' _ '{{app}}'",
          build: 'true',
          test: 'true',
          run: 'true',
        },
      },
      {
        commands: {
          create: "sh -c 'mkdir -p \"$1\" && printf \"sp2\" > \"$1/selected.txt\" && dir=\"$1\" && shift && printf \"%s\\n\" \"$@\" > \"$dir/flags.txt\"' _ '{{app}}'",
          build: 'true',
          test: 'true',
          run: 'true',
        },
      },
    ],
  };

  return new Promise((resolve, reject) => {
    const server = http.createServer((req, res) => {
      if (req.url === '/fixture-stack.json') {
        res.writeHead(200, { 'Content-Type': 'application/json', Connection: 'close' });
        res.end(JSON.stringify(fixtureMenu));
        return;
      }
      res.writeHead(404, { 'Content-Type': 'text/plain', Connection: 'close' });
      res.end('not found');
    });
    server.on('error', reject);
    server.listen(0, '127.0.0.1', () => {
      const addr = server.address();
      activeServers.push(server);
      resolve({ server, prefix: `http://127.0.0.1:${addr.port}/` });
    });
  });
}

function runCommand(file, args, options) {
  return new Promise((resolve, reject) => {
    const child = spawn(file, args, { stdio: ['ignore', 'pipe', 'pipe'], ...options });
    let stdout = '';
    let stderr = '';
    child.stdout.setEncoding('utf8');
    child.stderr.setEncoding('utf8');
    child.stdout.on('data', chunk => { stdout += chunk; });
    child.stderr.on('data', chunk => { stderr += chunk; });
    child.on('error', reject);
    child.on('close', (code, signal) => {
      if (signal) {
        reject(new Error(`${file} terminated by signal ${signal}`));
        return;
      }
      resolve({ status: code, stdout, stderr });
    });
  });
}

function parseSingleJSONObject(stdout, context) {
  const trimmed = stdout.trim();
  assert.ok(trimmed.length > 0, `expected one JSON object on stdout, got empty output (${context})`);
  let parsed;
  try {
    parsed = JSON.parse(trimmed);
  } catch (err) {
    assert.fail(`expected valid JSON object on stdout (${context}): ${err.message}\nstdout: ${stdout}`);
  }
  assert.ok(parsed && typeof parsed === 'object' && !Array.isArray(parsed), `expected a JSON object on stdout (${context}), got ${typeof parsed}`);
  return parsed;
}

After(function () {
  while (activeServers.length > 0) {
    const server = activeServers.pop();
    server.close();
    if (typeof server.closeAllConnections === 'function') {
      server.closeAllConnections();
    }
    server.unref();
  }
});

AfterAll(function () {
  if (scratchRoot) {
    fs.rmSync(scratchRoot, { recursive: true, force: true });
    scratchRoot = null;
    binaryPath = null;
  }
});

Given(P + 'a built kogen binary', { timeout: 110000 }, function () {
  this.genBinary = ensureBinary();
});

Given(P + 'a built kogen binary, an isolated empty home and an empty target directory', { timeout: 110000 }, function () {
  this.genBinary = ensureBinary();
  this.genHome = makeTempDir('home-');
  this.genTarget = makeTempDir('target-');
});

Given(P + 'a built kogen binary, an isolated empty home, an empty target directory and a local fixture menu', { timeout: 110000 }, async function () {
  this.genBinary = ensureBinary();
  this.genHome = makeTempDir('home-');
  this.genTarget = makeTempDir('target-');
  const { prefix } = await startFixtureMenu();
  this.genMenuPrefix = prefix;
});

When(P + 'kogen generate runs for stack {string} and app {string} using the fixture menu', { timeout: 30000 }, async function (stack, app) {
  this.genApp = app;
  this.genResult = await runCommand(
    this.genBinary,
    ['generate', '--menu', this.genMenuPrefix, stack, app, this.genTarget],
    { cwd: this.genTarget, env: { ...process.env, HOME: this.genHome } }
  );
});

When(P + 'kogen generate runs for stack {string} and app {string} with starting point {int} and extra flags {string} and {string}', { timeout: 30000 }, async function (stack, app, startingPoint, flag1, flag2) {
  this.genApp = app;
  this.genExpectedFlags = [flag1, flag2];
  this.genResult = await runCommand(
    this.genBinary,
    ['generate', '--menu', this.genMenuPrefix, '--starting-point', String(startingPoint), stack, app, this.genTarget, '--', flag1, flag2],
    { cwd: this.genTarget, env: { ...process.env, HOME: this.genHome } }
  );
});

When(P + 'kogen generate runs with only the positional argument {string}', { timeout: 15000 }, async function (arg) {
  this.genResult = await runCommand(
    this.genBinary,
    ['generate', arg],
    { cwd: this.genTarget, env: { ...process.env, HOME: this.genHome } }
  );
});

When(P + 'kogen help runs', { timeout: 15000 }, async function () {
  this.genResult = await runCommand(this.genBinary, ['help'], { env: { ...process.env } });
});

Then(P + 'the command exits 0, creates {string} with {string}, and prints one JSON object naming that path with generator output on stderr', function (relFile, expectedText) {
  const ctx = `exit ${this.genResult.status}; stdout=${JSON.stringify(this.genResult.stdout)}; stderr=${JSON.stringify(this.genResult.stderr)}`;
  assert.equal(this.genResult.status, 0, `expected exit 0; ${ctx}`);
  const appDir = path.join(this.genTarget, this.genApp);
  assert.ok(fs.existsSync(appDir) && fs.statSync(appDir).isDirectory(), `expected directory ${appDir}; ${ctx}`);
  const filePath = path.join(this.genTarget, relFile);
  assert.ok(fs.existsSync(filePath), `expected file ${filePath}; ${ctx}`);
  assert.equal(fs.readFileSync(filePath, 'utf8'), expectedText, `unexpected file content in ${filePath}`);
  const payload = parseSingleJSONObject(this.genResult.stdout, ctx);
  assert.equal(payload.exit, 0, `expected JSON exit 0; ${ctx}`);
  assert.equal(payload.path, appDir, `expected JSON path ${appDir}; ${ctx}`);
  assert.equal(payload.error, null, `expected JSON error null; ${ctx}`);
  assert.ok(this.genResult.stderr.includes('generator-log'), `expected generator output on stderr; ${ctx}`);
});

Then(P + 'the second starting point ran and received both flags literally', function () {
  const ctx = `exit ${this.genResult.status}; stdout=${JSON.stringify(this.genResult.stdout)}; stderr=${JSON.stringify(this.genResult.stderr)}`;
  assert.equal(this.genResult.status, 0, `expected exit 0; ${ctx}`);
  const appDir = path.join(this.genTarget, this.genApp);
  const payload = parseSingleJSONObject(this.genResult.stdout, ctx);
  assert.equal(payload.exit, 0, `expected JSON exit 0; ${ctx}`);
  assert.equal(payload.path, appDir, `expected JSON path ${appDir}; ${ctx}`);
  assert.equal(payload.error, null, `expected JSON error null; ${ctx}`);
  assert.equal(fs.existsSync(path.join(appDir, 'created.txt')), false, `first starting point ran unexpectedly; ${ctx}`);
  const selected = path.join(appDir, 'selected.txt');
  assert.ok(fs.existsSync(selected), `expected second starting point file ${selected}; ${ctx}`);
  assert.equal(fs.readFileSync(selected, 'utf8'), 'sp2');
  const flagsFile = path.join(appDir, 'flags.txt');
  assert.ok(fs.existsSync(flagsFile), `expected flags file ${flagsFile}; ${ctx}`);
  assert.equal(fs.readFileSync(flagsFile, 'utf8'), this.genExpectedFlags.join('\n') + '\n');
});

Then(P + 'the command exits 2, leaves the target directory empty, and prints a JSON usage error naming the options and positionals', function () {
  const ctx = `exit ${this.genResult.status}; stdout=${JSON.stringify(this.genResult.stdout)}; stderr=${JSON.stringify(this.genResult.stderr)}`;
  assert.equal(this.genResult.status, 2, `expected exit 2; ${ctx}`);
  assert.deepEqual(fs.readdirSync(this.genTarget), [], `expected target directory to stay empty; ${ctx}`);
  const payload = parseSingleJSONObject(this.genResult.stdout, ctx);
  assert.equal(payload.exit, 2, `expected JSON exit 2; ${ctx}`);
  assert.equal(payload.path, null, `expected JSON path null; ${ctx}`);
  assert.equal(typeof payload.error, 'string', `expected JSON error string; ${ctx}`);
  for (const token of ['--menu', '--starting-point', '<stack>', '<app>', '<dir>']) {
    assert.ok(payload.error.includes(token), `expected usage error to include ${token}, got ${JSON.stringify(payload.error)}`);
  }
});

Then(P + 'the help output lists generate with a one-line description beside init', function () {
  const ctx = `exit ${this.genResult.status}; stdout=${JSON.stringify(this.genResult.stdout)}; stderr=${JSON.stringify(this.genResult.stderr)}`;
  assert.equal(this.genResult.status, 0, `expected exit 0; ${ctx}`);
  const lines = this.genResult.stdout.split('\n');
  const genIdx = lines.findIndex(line => /^\s+generate\s+\S/.test(line));
  const initIdx = lines.findIndex(line => /^\s+init\s+\S/.test(line));
  assert.ok(genIdx >= 0, `expected help output to list generate with a description; ${ctx}`);
  assert.ok(initIdx >= 0, `expected help output to list init; ${ctx}`);
  assert.equal(Math.abs(genIdx - initIdx), 1, `expected generate to appear beside init (generate line ${genIdx}, init line ${initIdx}); ${ctx}`);
});
