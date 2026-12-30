const assert = require('assert');
const { execFile } = require('child_process');
const fs = require('fs');
const path = require('path');
const { promisify } = require('util');
const { Then } = require('@cucumber/cucumber');

const execFileAsync = promisify(execFile);

const OLD_PIN_VERSION = 'v0.0.0-20261229173556-0e858a03589d';
const OLD_PIN_TS = '20261229173556';
const KOGEN_BUILD_MOD = 'github.com/KogenAI/kogen-build';
const REMOVED_PROVIDER_YAML = /\bprovider\s*:\s*['"]?(openai-compatible|messages-compatible|supergrok)['"]?/;

function repoRoot() {
  return process.cwd();
}

async function runCmd(cmd, args, cwd) {
  try {
    const { stdout, stderr } = await execFileAsync(cmd, args, {
      cwd,
      maxBuffer: 16 * 1024 * 1024,
      timeout: 110 * 1000,
    });
    return { code: 0, output: `${stdout || ''}${stderr || ''}` };
  } catch (err) {
    const output = `${err.stdout || ''}${err.stderr || ''}${err.message || ''}`;
    const code = typeof err.code === 'number' ? err.code : 1;
    return { code, output };
  }
}

Then(
  'release-held-kogen-build-5341c440: cli\\/go.mod pins a kogen-build version newer than v0.0.0-20261229173556-0e858a03589d without BaseURL forwarding',
  { timeout: 60 * 1000 },
  async function () {
    const cliDir = path.join(repoRoot(), 'cli');
    const goMod = fs.readFileSync(path.join(cliDir, 'go.mod'), 'utf8');
    const match = goMod.match(/github\.com\/KogenAI\/kogen-build\s+(\S+)/);
    assert.ok(match, 'cli/go.mod must require github.com/KogenAI/kogen-build');
    const version = match[1];
    assert.notStrictEqual(
      version,
      OLD_PIN_VERSION,
      `cli/go.mod still pins old kogen-build ${OLD_PIN_VERSION}`
    );
    const tsMatch = version.match(/^v0\.0\.0-(\d{14})-[0-9a-f]+$/);
    assert.ok(
      tsMatch,
      `kogen-build version ${version} is not a Go pseudo-version`
    );
    assert.ok(
      tsMatch[1] > OLD_PIN_TS,
      `kogen-build version ${version} timestamp ${tsMatch[1]} must be newer than ${OLD_PIN_TS}`
    );

    const modDirRes = await runCmd(
      'go',
      ['list', '-m', '-f', '{{.Dir}}', KOGEN_BUILD_MOD],
      cliDir
    );
    assert.strictEqual(
      modDirRes.code,
      0,
      `go list -m -f '{{.Dir}}' ${KOGEN_BUILD_MOD} in cli failed (exit ${modDirRes.code}):\n${modDirRes.output}`
    );
    const modDir = modDirRes.output.trim();
    const roleGo = fs.readFileSync(path.join(modDir, 'build', 'role.go'), 'utf8');
    assert.ok(
      !roleGo.includes('BaseURL:'),
      `adopted kogen-build ${version} build/role.go still forwards BaseURL to provider.Role`
    );
  }
);

Then(
  'release-held-kogen-build-5341c440: go build, go vet, TestProtectedFileEditsE2E, and TestKnowledgeStudioRules pass in cli',
  { timeout: 115 * 1000 },
  async function () {
    const cliDir = path.join(repoRoot(), 'cli');

    const buildRes = await runCmd('go', ['build', './...'], cliDir);
    assert.strictEqual(
      buildRes.code,
      0,
      `go build ./... in cli failed (exit ${buildRes.code}):\n${buildRes.output}`
    );

    const vetRes = await runCmd('go', ['vet', './...'], cliDir);
    assert.strictEqual(
      vetRes.code,
      0,
      `go vet ./... in cli failed (exit ${vetRes.code}):\n${vetRes.output}`
    );

    const testArgs = [
      'test',
      '-v',
      '-count=1',
      '-run',
      '^(TestProtectedFileEditsE2E|TestKnowledgeStudioRules)$',
      '.',
    ];
    const testRes = await runCmd('go', testArgs, cliDir);
    const cmdDesc = `go ${testArgs.join(' ')} (in cli)`;
    assert.strictEqual(
      testRes.code,
      0,
      `${cmdDesc} failed (exit ${testRes.code}):\n${testRes.output}`
    );
    assert.ok(
      !testRes.output.includes('no tests to run'),
      `${cmdDesc} ran zero tests for TestProtectedFileEditsE2E or TestKnowledgeStudioRules:\n${testRes.output}`
    );

    for (const name of ['TestProtectedFileEditsE2E', 'TestKnowledgeStudioRules']) {
      const passRe = new RegExp(`^--- PASS: ${name}\\b`, 'm');
      const skipRe = new RegExp(`^--- SKIP: ${name}\\b`, 'm');
      const failRe = new RegExp(`^--- FAIL: ${name}\\b`, 'm');
      assert.ok(
        !failRe.test(testRes.output),
        `Test ${name} failed in ${cmdDesc}:\n${testRes.output}`
      );
      assert.ok(
        !skipRe.test(testRes.output),
        `Test ${name} was skipped in ${cmdDesc}:\n${testRes.output}`
      );
      assert.ok(
        passRe.test(testRes.output),
        `Test ${name} did not run or pass in ${cmdDesc} (absent or ran zero times):\n${testRes.output}`
      );
    }
  }
);

Then(
  'release-held-kogen-build-5341c440: no cli test file configures a removed provider in models YAML',
  { timeout: 30 * 1000 },
  function () {
    const cliDir = path.join(repoRoot(), 'cli');
    const entries = fs.readdirSync(cliDir, { withFileTypes: true });
    const hits = [];
    for (const entry of entries) {
      if (!entry.isFile() || !entry.name.endsWith('_test.go')) continue;
      const filePath = path.join(cliDir, entry.name);
      const lines = fs.readFileSync(filePath, 'utf8').split(/\r?\n/);
      for (let i = 0; i < lines.length; i++) {
        if (REMOVED_PROVIDER_YAML.test(lines[i])) {
          hits.push(`cli/${entry.name}:${i + 1}: ${lines[i].trim()}`);
        }
      }
    }
    assert.strictEqual(
      hits.length,
      0,
      `Found removed provider configured in Go test models YAML:\n${hits.join('\n')}`
    );
  }
);
