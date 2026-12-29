const assert = require('node:assert/strict');
const cp = require('node:child_process');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { Given, Then, After } = require('@cucumber/cucumber');

const SLUG = 'release-held-kogen-executor-d7e84bfc-v2';

function stateOf(world) {
  if (!world[SLUG] || typeof world[SLUG] !== 'object') {
    world[SLUG] = { tempDirs: [] };
  }
  return world[SLUG];
}

function makeTempDir(world, prefix) {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), prefix));
  stateOf(world).tempDirs.push(dir);
  return dir;
}

function repoRoot() {
  return process.cwd();
}

function runGoTest(world, testName, mode) {
  const root = repoRoot();
  const env = { ...process.env };
  if (mode) {
    const wrapDir = makeTempDir(world, 'kogen-lean-node-');
    const wrapperJs = path.join(wrapDir, 'wrap.js');
    const wrapperSh = path.join(wrapDir, 'node');
    fs.writeFileSync(
      wrapperJs,
      [
        "const cp = require('node:child_process');",
        "const fs = require('node:fs');",
        "const args = process.argv.slice(2);",
        "const mode = process.env.KOGEN_LEAN_TEST_MODE || '';",
        "if (args[0] && args[0].endsWith('fake-claude.js') && args[1] === '-p') {",
        "  const nextArgs = args.slice();",
        "  let idx = nextArgs.indexOf('--append-system-prompt');",
        "  if (idx < 0) idx = nextArgs.indexOf('--system-prompt');",
        "  let stdinData = fs.readFileSync(0);",
        "  if (idx >= 0 && idx + 1 < nextArgs.length) {",
        "    if (mode === 'lean') {",
        "      nextArgs[idx] = '--system-prompt';",
        "      stdinData = Buffer.from('lean prompt without role framing\\n');",
        "    } else if (mode === 'lean-wrong') {",
        "      nextArgs[idx] = '--system-prompt';",
        "      nextArgs[idx + 1] = 'wrong role framing';",
        "      stdinData = Buffer.from('lean prompt without role framing\\n');",
        "    } else if (mode === 'legacy-no-prompt-framing') {",
        "      nextArgs[idx] = '--append-system-prompt';",
        "      stdinData = Buffer.from('legacy prompt without role framing\\n');",
        "    }",
        "  }",
        "  const res = cp.spawnSync(process.execPath, nextArgs, { input: stdinData, stdio: ['pipe', 'inherit', 'inherit'] });",
        "  process.exit(res.status === null ? 1 : res.status);",
        "} else {",
        "  const res = cp.spawnSync(process.execPath, args, { stdio: 'inherit' });",
        "  process.exit(res.status === null ? 1 : res.status);",
        "}",
        '',
      ].join('\n'),
      'utf8'
    );
    fs.writeFileSync(
      wrapperSh,
      `#!/bin/sh\nexec '${process.execPath.replaceAll("'", "'\\''")}' '${wrapperJs.replaceAll("'", "'\\''")}' "$@"\n`,
      { mode: 0o755 }
    );
    env.PATH = `${wrapDir}:${env.PATH || ''}`;
    env.KOGEN_LEAN_TEST_MODE = mode;
  }
  const cmd = `go test -v -count=1 -run ^${testName}$ .`;
  const res = cp.spawnSync('go', ['test', '-v', '-count=1', '-run', `^${testName}$`, '.'], {
    cwd: path.join(root, 'cli'),
    env,
    encoding: 'utf8',
  });
  return {
    cmd,
    status: res.status === null ? 1 : res.status,
    output: `${res.stdout || ''}${res.stderr || ''}`,
  };
}

function runInstructedStep(world, argv, promptText, expectedText) {
  const dir = makeTempDir(world, 'kogen-instructed-');
  fs.writeFileSync(path.join(dir, 'argv-build-1.json'), JSON.stringify(argv), 'utf8');
  fs.writeFileSync(path.join(dir, 'prompt-build-1.txt'), promptText, 'utf8');
  const script = [
    "const Module = require('node:module');",
    'const origLoad = Module._load;',
    'Module._load = function(request, parent, isMain) {',
    "  if (request === '@cucumber/cucumber') return { World: class {}, setWorldConstructor() {}, setDefaultTimeout() {} };",
    '  return origLoad.apply(this, arguments);',
    '};',
    "const path = require('node:path');",
    "const { dispatch } = require(path.join(process.cwd(), 'test/acceptance/support/handlers.js'));",
    'const world = { fakeClaude: { stateDir: process.env.KOGEN_TEST_STATE_DIR } };',
    'const pattern = \'^fake claude role "([^"]*)" invocation (\\\\d+) was instructed "([^"]*)"$\';',
    "dispatch(world, pattern, ['build', '1', process.env.KOGEN_TEST_EXPECTED]).then(",
    '  () => process.exit(0),',
    '  (err) => { process.stderr.write(String(err && err.message || err) + "\\n"); process.exit(1); }',
    ');',
  ].join('\n');
  const res = cp.spawnSync(process.execPath, ['-e', script], {
    cwd: repoRoot(),
    env: {
      ...process.env,
      KOGEN_TEST_STATE_DIR: dir,
      KOGEN_TEST_EXPECTED: expectedText,
    },
    encoding: 'utf8',
  });
  return {
    status: res.status === null ? 1 : res.status,
    output: `${res.stdout || ''}${res.stderr || ''}`,
  };
}

After(function () {
  const state = this && this[SLUG];
  if (!state || !Array.isArray(state.tempDirs)) return;
  for (const dir of state.tempDirs.splice(0)) {
    fs.rmSync(dir, { recursive: true, force: true });
  }
});

Given('release-held-kogen-executor-d7e84bfc-v2: the repository checkout is ready', function () {
  stateOf(this);
  assert.ok(fs.existsSync(path.join(repoRoot(), 'cli/claude_limits_test.go')));
});

Then('release-held-kogen-executor-d7e84bfc-v2: file {string} contains literal {string}', function (relPath, literal) {
  const full = path.join(repoRoot(), relPath);
  const content = fs.readFileSync(full, 'utf8');
  assert.ok(content.includes(`"${literal}"`), `${relPath} does not contain "${literal}"`);
});

Then('release-held-kogen-executor-d7e84bfc-v2: {string} passes on the pinned executor', function (testName) {
  const res = runGoTest(this, testName, '');
  assert.equal(res.status, 0, `${res.cmd} in cli failed for ${testName} (exit ${res.status}):\n${res.output}`);
  assert.ok(
    res.output.includes(`--- PASS: ${testName}`),
    `${res.cmd} in cli did not report --- PASS: ${testName} (test absent, skipped, or ran zero times):\n${res.output}`
  );
});

Then(
  'release-held-kogen-executor-d7e84bfc-v2: {string} passes when round 1 passes role framing in {string} without framing in {string}',
  function (testName, _flag, _promptFile) {
    const res = runGoTest(this, testName, 'lean');
    assert.equal(res.status, 0, `${res.cmd} in cli failed in lean mode for ${testName} (exit ${res.status}):\n${res.output}`);
    assert.ok(
      res.output.includes(`--- PASS: ${testName}`),
      `${res.cmd} in cli did not report --- PASS: ${testName} in lean mode (test absent, skipped, or ran zero times):\n${res.output}`
    );
  }
);

Then(
  'release-held-kogen-executor-d7e84bfc-v2: {string} fails when round 1 passes wrong framing in {string}',
  function (testName, _flag) {
    const res = runGoTest(this, testName, 'lean-wrong');
    assert.notEqual(res.status, 0, `${res.cmd} in cli unexpectedly passed in lean-wrong mode for ${testName}:\n${res.output}`);
    assert.ok(
      res.output.includes(`--- FAIL: ${testName}`),
      `${res.cmd} in cli did not report --- FAIL: ${testName} in lean-wrong mode:\n${res.output}`
    );
  }
);

Then(
  'release-held-kogen-executor-d7e84bfc-v2: {string} fails when round 1 uses {string} without framing in {string}',
  function (testName, _flag, _promptFile) {
    const res = runGoTest(this, testName, 'legacy-no-prompt-framing');
    assert.notEqual(
      res.status,
      0,
      `${res.cmd} in cli unexpectedly passed in legacy-no-prompt-framing mode for ${testName}:\n${res.output}`
    );
    assert.ok(
      res.output.includes(`--- FAIL: ${testName}`),
      `${res.cmd} in cli did not report --- FAIL: ${testName} in legacy-no-prompt-framing mode:\n${res.output}`
    );
  }
);

Then(
  'release-held-kogen-executor-d7e84bfc-v2: {string} uses the instructed step for {string}',
  function (relPath, text) {
    const content = fs.readFileSync(path.join(repoRoot(), relPath), 'utf8');
    const expectedStep = `And fake claude role "build" invocation 1 was instructed "${text}"`;
    const oldStep = `And fake claude role "build" invocation 1 received a prompt containing "${text}"`;
    assert.ok(content.includes(expectedStep), `${relPath} is missing: ${expectedStep}`);
    assert.ok(!content.includes(oldStep), `${relPath} still contains old step: ${oldStep}`);
    assert.ok(
      content.includes('And fake claude role "review" invocation 1 received a prompt containing "# Intent"'),
      `${relPath} lost existing review prompt step`
    );
    assert.ok(
      content.includes('And fake claude role "review" invocation 1 received a prompt not containing "BUILDER-CLAIM-MARKER-7f3a"'),
      `${relPath} lost existing review exclusion step`
    );
  }
);

Then(
  'release-held-kogen-executor-d7e84bfc-v2: {string} lists the instructed pattern directly after the prompt containing pattern',
  function (relPath) {
    const content = fs.readFileSync(path.join(repoRoot(), relPath), 'utf8');
    const block = content.match(/```steps\n([\s\S]*?)```/);
    assert.ok(block, `${relPath} has no steps block`);
    const lines = block[1].split('\n').map((l) => l.trim()).filter(Boolean);
    const promptPattern = '^fake claude role "([^"]*)" invocation (\\d+) received a prompt containing "([^"]*)"$';
    const instructedPattern = '^fake claude role "([^"]*)" invocation (\\d+) was instructed "([^"]*)"$';
    const idx = lines.indexOf(promptPattern);
    assert.ok(idx >= 0, `${relPath} is missing pattern: ${promptPattern}`);
    assert.equal(
      lines[idx + 1],
      instructedPattern,
      `${relPath} must place ${instructedPattern} directly after ${promptPattern}, got ${lines[idx + 1]}`
    );
  }
);

Then('release-held-kogen-executor-d7e84bfc-v2: the spec check passes', function () {
  const res = cp.spawnSync(process.execPath, ['tools/check.mjs'], {
    cwd: path.join(repoRoot(), 'spec'),
    encoding: 'utf8',
  });
  const output = `${res.stdout || ''}${res.stderr || ''}`;
  assert.equal(res.status, 0, `spec check failed (exit ${res.status}):\n${output}`);
  assert.ok(output.includes('spec check: ok'), `spec check did not report ok:\n${output}`);
});

Then('release-held-kogen-executor-d7e84bfc-v2: the instructed step passes when the text is only in {string}', function (flag) {
  const res = runInstructedStep(
    this,
    ['-p', flag, 'Do not edit the protected paths'],
    'Build the feature without framing here.',
    'Do not edit the protected paths'
  );
  assert.equal(res.status, 0, `instructed step failed when text was in ${flag}:\n${res.output}`);
});

Then('release-held-kogen-executor-d7e84bfc-v2: the instructed step passes when the text is only in the prompt', function () {
  const res = runInstructedStep(
    this,
    ['-p', '--append-system-prompt', 'other instructions'],
    'Do not edit the protected paths\nBuild the feature.',
    'Do not edit the protected paths'
  );
  assert.equal(res.status, 0, `instructed step failed when text was in prompt:\n${res.output}`);
});

Then(
  'release-held-kogen-executor-d7e84bfc-v2: the instructed step fails when the text is in neither {string} nor the prompt',
  function (flag) {
    const res = runInstructedStep(
      this,
      ['-p', flag, 'other system prompt', '--append-system-prompt', 'Do not edit the protected paths'],
      'Build the feature without that rule.',
      'Do not edit the protected paths'
    );
    assert.notEqual(res.status, 0, `instructed step unexpectedly passed when text was absent from ${flag} and prompt`);
  }
);
