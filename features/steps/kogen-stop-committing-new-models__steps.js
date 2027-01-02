'use strict';
const assert = require('node:assert/strict');
const fs = require('node:fs');
const http = require('node:http');
const os = require('node:os');
const path = require('node:path');
const {spawn} = require('node:child_process');
const {Given, When, Then, After} = require('@cucumber/cucumber');

const prefix = 'working-models: ';
const key = 'kogenStopCommittingNewModels';
const slug = 'greeting';
const slow = {timeout: 300000};
const model = 'module greeting {\n  var count: int\n  action init = count\' = 0\n  action step = count\' = count\n}\n';
let builtProgram;

function execute(command, args, cwd, env) {
  return new Promise((resolve, reject) => {
    const child = spawn(command, args, {cwd, env, stdio: ['ignore', 'pipe', 'pipe']});
    let output = '';
    child.stdout.on('data', data => { output += data; });
    child.stderr.on('data', data => { output += data; });
    child.on('error', reject);
    child.on('close', status => resolve({status, output}));
  });
}

async function succeed(command, args, cwd, env) {
  const {status, output} = await execute(command, args, cwd, env);
  assert.equal(status, 0, `${command} ${args.join(' ')}: got exit ${status}, want 0\n${output}`);
  return output;
}

function git(state, ...args) {
  return succeed('git', args, state.repo, state.env);
}

async function program() {
  if (!builtProgram) {
    const folder = fs.mkdtempSync(path.join(os.tmpdir(), 'working-models-bin-'));
    process.on('exit', () => fs.rmSync(folder, {recursive: true, force: true}));
    const binary = path.join(folder, 'bin', 'kogen');
    await succeed('go', ['build', '-o', binary, '.'], path.resolve('cli'), process.env);
    fs.writeFileSync(path.join(folder, 'node-path'), process.execPath + '\n');
    fs.mkdirSync(path.join(folder, 'lib', 'cucumber'), {recursive: true});
    fs.mkdirSync(path.join(folder, 'lib', 'quint'), {recursive: true});
    fs.symlinkSync(process.env.KOGEN_CUCUMBER || path.resolve('test/acceptance/node_modules'), path.join(folder, 'lib', 'cucumber', 'node_modules'));
    fs.symlinkSync(path.resolve('spec/node_modules'), path.join(folder, 'lib', 'quint', 'node_modules'));
    builtProgram = binary;
  }
  return builtProgram;
}

function write(state, file, content) {
  const target = path.join(state.repo, file);
  fs.mkdirSync(path.dirname(target), {recursive: true});
  fs.writeFileSync(target, content);
}

function startProvider(state) {
  const server = http.createServer((request, response) => {
    let body = '';
    request.on('data', data => { body += data; });
    request.on('end', () => {
      const tools = (JSON.parse(body).tools || []).map(tool => tool.name || (tool.function && tool.function.name));
      let call;
      if (tools.includes('submit_review')) call = {name: 'submit_review', args: {verdict: 'approve', findings: []}};
      else if (tools.includes('write_file')) call = state.writes.shift();
      const id = ++state.requests;
      const item = call
        ? {type: 'function_call', id: `fc-${id}`, call_id: `call-${id}`, name: call.name, arguments: JSON.stringify(call.args)}
        : {type: 'message', id: `msg-${id}`, role: 'assistant', content: [{type: 'output_text', text: 'done'}]};
      const usage = {input_tokens: 10, output_tokens: 5, input_tokens_details: {cached_tokens: 0}, output_tokens_details: {reasoning_tokens: 0}};
      response.writeHead(200, {'content-type': 'text/event-stream'});
      response.write(`data: ${JSON.stringify({type: 'response.output_item.done', output_index: 0, item})}\n\n`);
      response.end(`data: ${JSON.stringify({type: 'response.completed', response: {status: 'completed', usage}})}\n\n`);
    });
  });
  return new Promise(resolve => server.listen(0, '127.0.0.1', () => resolve(server)));
}

async function createProject(world, tracked) {
  const root = fs.mkdtempSync(path.join(os.tmpdir(), 'working-models-'));
  const home = path.join(root, 'home');
  const repo = path.join(root, 'repo');
  const temporary = path.join(root, 'tmp');
  for (const folder of [home, repo, temporary]) fs.mkdirSync(folder);
  const state = {root, repo, writes: [], requests: 0, tracked};
  world[key] = state;
  state.server = await startProvider(state);
  const url = `http://127.0.0.1:${state.server.address().port}`;
  state.env = {PATH: process.env.PATH, HOME: home, TMPDIR: temporary, GIT_CONFIG_GLOBAL: path.join(home, '.gitconfig'), GIT_CONFIG_NOSYSTEM: '1', KOGEN_PROVIDER_URL: url, KOGEN_AUTH_URL: url};
  const credentials = path.join(home, '.kogen', 'credentials');
  fs.mkdirSync(credentials, {recursive: true, mode: 0o700});
  fs.writeFileSync(path.join(credentials, 'chatgpt.json'), JSON.stringify({client_id: 'oaiapp_fixture', access_token: 'fixture-access', refresh_token: 'fixture-refresh', expires_at: Math.floor(Date.now() / 1000) + 3600}), {mode: 0o600});

  await git(state, 'init', '-q', '--initial-branch=main');
  await git(state, 'config', 'user.name', 'Fixture');
  await git(state, 'config', 'user.email', 'fixture@example.invalid');
  await git(state, 'config', 'commit.gpgsign', 'false');
  const acceptance = 'NODE_PATH="$KOGEN_CUCUMBER" "$KOGEN_NODE" "$KOGEN_CUCUMBER/@cucumber/cucumber/bin/cucumber.js" --strict --require \'features/steps/*.js\' --format "message:$KOGEN_ACCEPTANCE_REPORT" "$KOGEN_ACCEPTANCE_FEATURES"';
  write(state, '.kogen/project.yaml', `version: 1\ncommands:\n  checks:\n    - {name: test, run: "true"}\n  acceptance:\n    run: ${JSON.stringify(acceptance)}\n    steps_dir: features/steps\nprotect: []\n`);
  write(state, '.kogen/models.yaml', 'models:\n  shape: {provider: chatgpt, model: scripted-model, effort: default}\n  build: {provider: chatgpt, model: scripted-model, effort: default}\n  review: {provider: chatgpt, model: scripted-model, effort: default}\n');
  write(state, '.gitignore', '.kogen/local/\n');
  write(state, 'app.txt', 'first\n');
  if (tracked) write(state, tracked, model.replace('greeting', 'earlier'));
  await git(state, 'add', '-A');
  await git(state, 'commit', '-qm', 'baseline');

  write(state, `.kogen/intents/${slug}/intent.md`, `# Change the greeting\n\nSlug: ${slug}\nModel: not applicable — one file changes\nAcceptance:\n- .kogen/intents/${slug}/acceptance.feature\n- features/steps/${slug}__steps.js\n\nChange the greeting.\n\n## Decisions\n- The greeting is second. (source: request)\n\n## Tests\n- The greeting is second: scenario in acceptance.feature (scenario)\n\n## Feasibility\n- none\n`);
  write(state, `.kogen/intents/${slug}/acceptance.feature`, `Feature: Greeting\n  Scenario: The greeting changes\n    Then ${slug}: the greeting is second\n`);
  write(state, `features/steps/${slug}__steps.js`, `const assert = require('node:assert');\nconst fs = require('node:fs');\nconst { Then } = require('@cucumber/cucumber');\nThen('${slug}: the greeting is second', () => assert.strictEqual(fs.readFileSync('app.txt', 'utf8'), 'second\\n'));\n`);

  const binary = await program();
  const card = await execute(binary, ['intent', 'approve', slug], repo, state.env);
  const approval = card.output.match(/kogen intent approve greeting ([0-9a-f]{64})/);
  assert.ok(approval, `got no approval hash, want one (exit ${card.status}):\n${card.output}`);
  await succeed(binary, ['intent', 'approve', slug, approval[1]], repo, state.env);
}

async function build(state, writtenModel) {
  const writes = [{name: 'write_file', args: {path: 'app.txt', content: 'second\n'}}];
  if (writtenModel) writes.unshift({name: 'write_file', args: {path: writtenModel, content: model}});
  state.writes = writes;
  const before = (await git(state, 'rev-parse', 'HEAD')).trim();
  await succeed(await program(), ['intent', 'build', slug], state.repo, state.env);
  assert.equal(state.writes.length, 0, 'got writes the Build never asked for, want none');
  assert.equal((await git(state, 'rev-parse', 'HEAD^')).trim(), before, 'got a HEAD not one commit after the start, want one landed commit');
}

async function committed(state) {
  return (await git(state, 'show', '--name-only', '--format=', 'HEAD')).split('\n').filter(Boolean);
}

Given(prefix + 'a Kogen project with an approved Intent', slow, async function () {
  await createProject(this);
});

Given(prefix + 'a Kogen project with an approved Intent that tracks {string}', slow, async function (tracked) {
  await createProject(this, tracked);
});

When(prefix + 'the Build writes the change and the model {string}', slow, async function (file) {
  await build(this[key], file);
});

When(prefix + 'the Build writes the change', slow, async function () {
  await build(this[key]);
});

Then(prefix + 'the landed commit holds the change and not {string}', async function (file) {
  const files = await committed(this[key]);
  assert.ok(files.includes('app.txt'), `got committed files ${files}, want app.txt among them`);
  assert.ok(!files.includes(file), `got committed files ${files}, want no ${file}`);
});

Then(prefix + 'the landed commit holds the change and {string}', async function (file) {
  const files = await committed(this[key]);
  assert.ok(files.includes('app.txt'), `got committed files ${files}, want app.txt among them`);
  assert.ok(files.includes(file), `got committed files ${files}, want ${file} among them`);
});

Then(prefix + 'the file {string} is still on disk as the Build wrote it', function (file) {
  assert.equal(fs.readFileSync(path.join(this[key].repo, file), 'utf8'), model);
});

Then(prefix + 'the tracked file {string} is unchanged on disk and in HEAD', async function (file) {
  const state = this[key];
  const expected = model.replace('greeting', 'earlier');
  assert.equal(fs.readFileSync(path.join(state.repo, file), 'utf8'), expected);
  assert.equal(await git(state, 'show', 'HEAD:' + file), expected);
});

After(async function () {
  const state = this[key];
  if (!state) return;
  state.server.closeAllConnections();
  await new Promise(resolve => state.server.close(resolve));
  fs.rmSync(state.root, {recursive: true, force: true});
});
