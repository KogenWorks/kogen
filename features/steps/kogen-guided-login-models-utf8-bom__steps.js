'use strict';

const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { spawnSync } = require('node:child_process');

const slug = 'kogen-guided-login-models-utf8-bom';
const cli = path.resolve(__dirname, '../../cli');
const test = 'TestAcceptanceGuidedModelsBOM';
const driver = path.join(__dirname, `${slug}__driver/observe_test.go`);

function observe(input, baseURL, want) {
  const temp = fs.mkdtempSync(path.join(os.tmpdir(), `${slug}-`));
  try {
    const overlay = path.join(temp, 'overlay.json');
    const virtual = path.join(cli, 'acceptance_guided_models_bom_test.go');
    fs.writeFileSync(overlay, JSON.stringify({ Replace: { [virtual]: driver } }));
    const args = ['test', '-overlay', overlay, '-count=1', '-json', '-run', `^${test}$`, '.'];
    const run = spawnSync('go', args, {
      cwd: cli,
      env: { ...process.env, GOPROXY: 'off', GOSUMDB: 'off', GOTOOLCHAIN: 'local',
        KOGEN_ACCEPTANCE_GUIDED_BOM: JSON.stringify({ input, baseURL, want }) },
      encoding: 'utf8',
    });
    const context = `go ${args.join(' ')} (cli, ${test}): exit ${run.status}, signal ${run.signal}\n${run.stdout}${run.stderr}`;
    if (run.error) throw new Error(context, { cause: run.error });
    const events = (run.stdout || '').split('\n').filter(Boolean).map(line => JSON.parse(line));
    const named = events.filter(event => event.Test === test);
    const count = action => named.filter(event => event.Action === action).length;
    if (count('run') === 1 && count('skip') === 0) {
      if (run.status === 0 && count('pass') === 1) return { passed: true, context };
      if (run.status === 1 && count('fail') === 1) {
        return { passed: false, context, output: named.map(event => event.Output || '').join('') };
      }
    }
    throw new Error(`${context}\n${test}: got an absent, skipped, or incomplete run, want one completed test`);
  } finally {
    fs.rmSync(temp, { recursive: true, force: true });
  }
}

function verify(input, baseURL, want) {
  const result = observe(input, baseURL, want);
  if (!result.passed) throw new Error(result.context);
}

if (require.main === module) {
  const mode = process.argv[2];
  if (mode !== 'good' && mode !== 'bad') throw new Error('Expected good or bad observer control');
  const baseURL = 'https://token-plan.maas.qwencloudapi.com/compatible-mode/v1';
  const input = 'models:\n  shape:\n    provider: chatgpt\n    model: gpt-6.1-sol\n    effort: low\n';
  const want = 'models:\n  shape:\n    provider: chatgpt\n    model: gpt-6.1-sol\n    effort: low\n  build:\n    provider: openai-compatible\n    model: qwen4-max\n    effort: high\n    base_url: https://token-plan.maas.qwencloudapi.com/compatible-mode/v1\n';
  if (mode === 'good') {
    verify(input, baseURL, want);
    verify('models: {shape: {model: a}}\n', baseURL, null);
    console.log('Valid rewrite loaded and inline mapping refused');
  } else {
    const badURL = baseURL + '\n  unknown_role: yes';
    for (const [result, diagnostic] of [
      [observe(input, baseURL, '\uFEFF' + want), 'rewrite bytes: got '],
      [observe(input, badURL, want.replace(baseURL, badURL)), 'rewritten lineup LoadConfig: got '],
      [observe(input, baseURL, null), 'unsupported lineup: got '],
    ]) {
      if (result.passed || !result.output.includes(diagnostic)) {
        throw new Error(`${result.context}\n${test}: want rejection at ${diagnostic}`);
      }
    }
    console.log('Wrong bytes, invalid YAML lineup and unexpected success rejected');
    process.exitCode = 1;
  }
} else {
  const { Given, Then } = require('@cucumber/cucumber');
  Given(`${slug}: a lineup file beginning with a UTF-8 BOM followed by`, function (text) {
    this.lineup = '\uFEFF' + text + '\n';
  });
  Then(`${slug}: setting Build with base URL {string} returns the following loadable lineup`,
    { timeout: 120000 }, function (baseURL, expected) {
      verify(this.lineup, baseURL, expected + '\n');
    });
  Then(`${slug}: setting Build with base URL {string} returns errUnsupportedLineup`,
    { timeout: 120000 }, function (baseURL) {
      verify(this.lineup, baseURL, null);
    });
}
