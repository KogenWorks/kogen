'use strict';

const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { spawnSync } = require('node:child_process');

const slug = 'kogen-guided-login-normalize-crlf-models';
const cli = path.resolve(__dirname, '../../cli');
const test = 'TestAcceptanceGuidedModelsLineEndings';
const driver = path.join(__dirname, `${slug}__driver/observe_test.go`);
const formats = new Map([
  ['CRLF', ['', '\r\n']], ['LF', ['', '\n']],
  ['BOM+CRLF', ['\uFEFF', '\r\n']], ['BOM+LF', ['\uFEFF', '\n']],
]);

function cases(text, list) {
  return list.split(', ').map(name => {
    if (!formats.has(name)) throw new Error(`got ${name}, want a declared lineup format`);
    const [bom, newline] = formats.get(name);
    return { name, input: bom + (text + '\n').replaceAll('\n', newline) };
  });
}

function observe(fixture) {
  const temp = fs.mkdtempSync(path.join(os.tmpdir(), `${slug}-`));
  try {
    const overlay = path.join(temp, 'overlay.json');
    const virtual = path.join(cli, 'zz_acceptance_guided_models_line_endings_test.go');
    fs.writeFileSync(overlay, JSON.stringify({ Replace: { [virtual]: driver } }));
    const args = ['test', '-overlay', overlay, '-count=1', '-json', '-run', `^${test}$`, '.'];
    const run = spawnSync('go', args, {
      cwd: cli,
      env: { ...process.env, GOPROXY: 'off', GOSUMDB: 'off', GOTOOLCHAIN: 'local',
        KOGEN_ACCEPTANCE_GUIDED_CRLF: JSON.stringify(fixture) },
      encoding: 'utf8',
    });
    const output = `${run.stdout}${run.stderr}`;
    const context = `go ${args.join(' ')} (cli, ${test}): exit ${run.status}, signal ${run.signal}`;
    if (run.error || ![0, 1].includes(run.status)) {
      throw new Error(`${context}\n${output}`, { cause: run.error });
    }
    const events = [];
    try {
      for (const line of run.stdout.split('\n').filter(Boolean)) events.push(JSON.parse(line));
    } catch (error) {
      throw new Error(`${context}\n${output}`, { cause: error });
    }
    const problems = [];
    for (const name of [test, ...fixture.cases.map(c => `${test}/${c.name}`)]) {
      const actions = events.filter(event => event.Test === name).map(event => event.Action);
      if (actions.filter(action => action === 'run').length !== 1 || actions.includes('skip') ||
          actions.filter(action => action === 'pass' || action === 'fail').length !== 1) {
        problems.push(`${name}: got ${JSON.stringify(actions)}, want one completed unskipped test`);
      }
    }
    if (problems.length) throw new Error(`${context}\n${problems.join('\n')}\n${output}`);
    return { status: run.status, events, context, output };
  } finally {
    fs.rmSync(temp, { recursive: true, force: true });
  }
}

function verify(fixture) {
  const result = observe(fixture);
  const failures = fixture.cases.map(c => `${test}/${c.name}`).filter(name =>
    result.events.some(event => event.Test === name && event.Action === 'fail'));
  if (result.status === 0 && failures.length === 0) return;
  const message = `${result.context}\n${result.output}`;
  const behaviorFailure = /(?:withBuildRole|line endings|rewrite bytes|project\.LoadModels): got /;
  if (result.status !== 1 || failures.length === 0 || !failures.every(name =>
    result.events.some(event => event.Test === name && behaviorFailure.test(event.Output || '')))) {
    throw new Error(message);
  }
  assert.fail(message);
}

if (require.main === module) {
  const mode = process.argv[2];
  const baseURL = 'https://example.com/v1';
  const input = '# Team lineup\nmodels:\n    shape:\n      provider: chatgpt\n      model: gpt-6.1-sol\n      effort: low';
  const build = `    build:\n      provider: openai-compatible\n      model: qwen4-max\n      effort: high\n      base_url: ${baseURL}\n`;
  const fixture = { baseURL, want: input + '\n' + build, loadable: true, cases: cases(input, 'LF, BOM+LF') };
  if (mode === 'good') {
    verify(fixture);
    console.log('Accepted exact loadable LF rewrites');
  } else if (mode === 'bad') {
    const invalid = '    invalid: [\n';
    const rejected = [
      [{ ...fixture, baseURL: baseURL + '\r', want: fixture.want.replace(baseURL, baseURL + '\r') },
        'LF', 'line endings: got a carriage return'],
      [{ ...fixture, want: fixture.want.replace('# Team lineup', '# Changed lineup') },
        'LF', 'rewrite bytes: got '],
      [{ ...fixture, baseURL: baseURL + '\n' + invalid.trimEnd(), want: fixture.want + invalid },
        'LF', 'project.LoadModels: got '],
    ];
    const problems = [];
    for (const [bad, name, diagnostic] of rejected) {
      const result = observe(bad);
      const named = result.events.filter(event => event.Test === `${test}/${name}`);
      if (result.status !== 1 || !named.some(event => event.Action === 'fail') ||
          !named.some(event => event.Output?.includes(diagnostic))) {
        problems.push(`${result.context}\n${test}/${name}: want rejection at ${diagnostic}\n${result.output}`);
      }
    }
    if (problems.length) throw new Error(problems.join('\n'));
    console.log('Rejected carriage return, changed bytes and invalid YAML');
    process.exitCode = 1;
  } else {
    throw new Error('got an unknown observer control, want good or bad');
  }
} else {
  const { Given, Then } = require('@cucumber/cucumber');
  Given(`${slug}: this models.yaml in {string} format`, function (list, text) {
    this.lineupCases = cases(text, list);
  });
  Then(`${slug}: setting Build at {string} returns this exact LF text`, { timeout: 120000 },
    function (baseURL, expected) {
      verify({ baseURL, want: expected + '\n', loadable: false, cases: this.lineupCases });
    });
  Then(`${slug}: setting Build at {string} returns this exact loadable LF text`, { timeout: 120000 },
    function (baseURL, expected) {
      verify({ baseURL, want: expected + '\n', loadable: true, cases: this.lineupCases });
    });
}
