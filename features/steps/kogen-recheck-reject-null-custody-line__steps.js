'use strict';

const assert = require('node:assert/strict');
const { execFileSync, spawnSync } = require('node:child_process');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');

const slug = 'kogen-recheck-reject-null-custody-line';
const cli = path.resolve(__dirname, '../../cli');
const driver = path.join(__dirname, `${slug}__driver/hash.go`);
const gate = 'contract_review';
const draft = 'fixture';
const eventLog = '.kogen/local/shaping/fixture/events.ndjson';

function observe({ status, stdout, stderr }, exit, detail) {
  const expected = `intent/recheck_unavailable: ${detail}\n  gate: ${gate}\n`;
  assert.deepEqual([status, stdout], [exit, expected],
    `recheck got exit ${status}, stdout ${JSON.stringify(stdout)}, stderr ${JSON.stringify(stderr)}; want exit ${exit}, stdout ${JSON.stringify(expected)}`);
}

if (require.main === module) {
  const detail = 'unreadable retained custody';
  const samples = {
    good: 'intent/recheck_unavailable: unreadable retained custody\n  gate: contract_review\n',
    bad: 'intent/recheck_unavailable: contract_review is unavailable for model-free recheck; retained findings are not a new verdict\n  gate: contract_review\n',
  };
  const kind = process.argv[2];
  try {
    observe({ status: 3, stdout: samples[kind], stderr: '' }, 3, detail);
    console.log('accepted the unreadable-custody diagnostic');
  } catch (error) {
    if (kind !== 'bad' || !(error instanceof assert.AssertionError)) throw error;
    console.log('rejected the model-free diagnostic in place of unreadable custody');
    process.exitCode = 1;
  }
} else {
  const { Given, When, Then, After, AfterAll } = require('@cucumber/cucumber');
  const prefix = `${slug}: `;
  const key = Symbol(slug);
  let tools;

  function buildTools() {
    const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'kogen-recheck-bin-'));
    const env = { ...process.env, GOPROXY: 'off', GOSUMDB: 'off', GOTOOLCHAIN: 'local' };
    try {
      const bin = path.join(dir, 'kogen');
      const hash = path.join(dir, 'draft-hash');
      execFileSync('go', ['build', '-o', bin, '.'], { cwd: cli, env });
      execFileSync('go', ['build', '-o', hash, driver], { cwd: cli, env });
      return { bin, hash, dir };
    } catch (error) {
      fs.rmSync(dir, { recursive: true, force: true });
      throw error;
    }
  }

  Given(prefix + 'a current retained session with static_checks and session_end object lines', { timeout: 120000 }, function () {
    tools ??= buildTools();
    const root = fs.mkdtempSync(path.join(os.tmpdir(), 'kogen-recheck-custody-'));
    const env = Object.fromEntries(Object.entries(process.env).filter(([k]) => !/^(GIT_|KOGEN_)/.test(k)));
    Object.assign(env, { HOME: path.join(root, 'home'), GIT_CONFIG_GLOBAL: '/dev/null', GIT_CONFIG_NOSYSTEM: '1' });
    const repo = path.join(root, 'repo');
    this[key] = { root, repo, env };
    fs.mkdirSync(env.HOME);
    execFileSync('git', ['clone', '-q', '--shared', '--no-checkout', '--', path.dirname(cli), repo],
      { cwd: root, env });
    const options = { cwd: repo, env, encoding: 'utf8' };
    const git = (...args) => execFileSync('git', args, options).trim();
    const config = '.kogen/project.yaml';
    const intent = `.kogen/intents/${draft}`;
    const write = (name, body) => {
      const file = path.join(repo, name);
      fs.mkdirSync(path.dirname(file), { recursive: true });
      fs.writeFileSync(file, body);
    };
    write(config, 'version: 1\n');
    write(`${intent}/intent.md`, `# Fixture draft\n\nSlug: ${draft}\nModel: not applicable — fixture\nAcceptance:\n- ${intent}/acceptance.feature\n\nFixture.\n\n## Decisions\n- This is a fixture. (source: request)\n\n## Tests\n- none: fixture\n\n## Feasibility\n- none\n`);
    write(`${intent}/acceptance.feature`, 'Feature: Fixture draft\n  Scenario: Fixture\n    Then the fixture holds\n');
    const head = git('rev-parse', 'HEAD');
    const sha256 = execFileSync(tools.hash, [repo, draft], options).trim();
    const lines = [JSON.stringify({ event: 'static_checks', head, sha256 }), JSON.stringify({ event: 'session_end' })];
    const save = () => write(eventLog, lines.join('\n') + '\n');
    Object.assign(this[key], { lines, save });
    save();
  });

  Given(prefix + 'the line {string} is inserted at position {int}', function (value, position) {
    const { lines, save } = this[key];
    lines.splice(position, 0, value);
    save();
  });

  Given(prefix + 'the object lines have surrounding whitespace and include an empty object', function () {
    const { lines, save } = this[key];
    lines.splice(1, 0, '{}');
    lines.forEach((line, index) => { lines[index] = ` \t${line}\t `; });
    save();
  });

  Given(prefix + 'the line at position {int} has {int} MiB of leading JSON whitespace', function (position, mib) {
    const { lines, save } = this[key];
    lines[position] = ' '.repeat(mib * 1024 * 1024) + lines[position];
    save();
  });

  When(prefix + 'I run intent recheck fixture contract_review for that checkout', function () {
    const { repo, env } = this[key];
    const result = spawnSync(tools.bin, ['intent', 'recheck', draft, gate, '--project', repo], { cwd: repo, env, encoding: 'utf8' });
    if (result.error) throw result.error;
    this[key].result = result;
  });

  Then(prefix + 'recheck exits {int} with intent\\/recheck_unavailable and detail {string}', function (exit, detail) {
    observe(this[key].result, exit, detail);
  });

  After({ tags: `@${slug}` }, function () {
    if (this[key]) fs.rmSync(this[key].root, { recursive: true, force: true });
  });
  AfterAll(function () {
    if (tools) fs.rmSync(tools.dir, { recursive: true, force: true });
  });
}
