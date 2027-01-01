const assert = require('assert');
const { execFileSync } = require('child_process');
const fs = require('fs');
const os = require('os');
const path = require('path');
const { Given, Then } = require('@cucumber/cucumber');

Given('kogen-spec-only-migrate-runs: the repository has a {string} file', function (relPath) {
  const fullPath = path.join(process.cwd(), relPath);
  assert.ok(fs.existsSync(fullPath), `expected ${relPath} to exist in ${process.cwd()}`);
});

Then(
  'kogen-spec-only-migrate-runs: {string} contains {string} on the line immediately after {string}',
  function (relPath, entry, previousEntry) {
    const fullPath = path.join(process.cwd(), relPath);
    const lines = fs.readFileSync(fullPath, 'utf8').split(/\r?\n/);
    const prevIndex = lines.indexOf(previousEntry);
    assert.notStrictEqual(
      prevIndex,
      -1,
      `expected ${relPath} to contain line ${JSON.stringify(previousEntry)}`
    );
    const actualNext = lines[prevIndex + 1];
    assert.strictEqual(
      actualNext,
      entry,
      `expected ${relPath} line ${prevIndex + 2} (after ${JSON.stringify(previousEntry)}) to be ${JSON.stringify(entry)}, got ${JSON.stringify(actualNext)}`
    );
  }
);

Then(
  'kogen-spec-only-migrate-runs: Git ignores {string} using {string}',
  function (targetPath, gitignoreRelPath) {
    const sourceGitignore = path.join(process.cwd(), gitignoreRelPath);
    const tmpDir = fs.mkdtempSync(path.join(os.tmpdir(), 'kogen-migrate-runs-'));
    try {
      fs.copyFileSync(sourceGitignore, path.join(tmpDir, '.gitignore'));
      execFileSync('git', ['init', '-q'], { cwd: tmpDir, stdio: 'pipe' });
      let ignored = false;
      let status = 0;
      try {
        execFileSync('git', ['check-ignore', '--no-index', '-q', targetPath], {
          cwd: tmpDir,
          stdio: 'pipe',
        });
        ignored = true;
      } catch (err) {
        status = typeof err.status === 'number' ? err.status : -1;
        if (status !== 1) {
          throw err;
        }
      }
      assert.strictEqual(
        ignored,
        true,
        `expected git check-ignore --no-index -q ${targetPath} to exit 0 (ignored), got exit ${status}`
      );
    } finally {
      fs.rmSync(tmpDir, { recursive: true, force: true });
    }
  }
);
