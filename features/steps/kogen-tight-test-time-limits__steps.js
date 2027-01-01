'use strict';

const assert = require('node:assert/strict');
const { spawn } = require('node:child_process');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { After, When, Then } = require('@cucumber/cucumber');

const repository = path.resolve(__dirname, '../..');
const worldKey = 'kogenTightTestTimeLimits';
const stepTimeout = { timeout: 9 * 60 * 1000 };
const hangOnly = '[ -z "${KOGEN_STUB_HANG:-}" ] ||';

const interruptTest = '^TestSpecCheckInterrupt';

function replaceOnce(script, from, to) {
  assert.equal(script.split(from).length, 2, `check.sh: want exactly one ${JSON.stringify(from)}`);
  return script.replace(from, () => to);
}

function killSleepsLater(script, afterwards) {
  const kill = '[ -z "$all" ] || kill $all 2>/dev/null || true\n  wait 2>/dev/null || true\n';
  return replaceOnce(script, kill, [
    'now=""; late=""',
    '  for p in $all; do case "$(ps -o comm= -p "$p")" in *sleep) late="$late $p" ;; *) now="$now $p" ;; esac; done',
    '  kill $now 2>/dev/null || true',
    `  ${afterwards}`,
    '',
  ].join('\n'));
}

const versions = {
  'unchanged': (s) => s,
  'starts its lanes 25 seconds late': (s) => replaceOnce(s, 'set -eu\n', `set -eu\n${hangOnly} sleep 25\n`),
  'exits 25 seconds after SIGTERM': (s) => replaceOnce(s, 'exit 130', 'sleep 25\n  exit 130'),
  'leaves children alive for 3 seconds': (s) => killSleepsLater(s, '(sleep 3; kill $late) >/dev/null 2>&1 &'),
  'never starts its lanes': (s) => replaceOnce(s, 'set -eu\n', `set -eu\n${hangOnly} sleep 900\n`),
  'never exits after SIGTERM': (s) => replaceOnce(s, 'exit 130', 'sleep 900\n  exit 130'),
  'leaves children running': (s) => killSleepsLater(s, ':'),
  'exits 0 after SIGTERM': (s) => replaceOnce(s, 'exit 130', 'exit 0'),
  'runs one by one': (s) => replaceOnce(s, '\nl=1\n', '\nJOBS=1\nl=1\n'),
};

function privateCopy(world, version) {
  const root = fs.mkdtempSync(path.join(os.tmpdir(), 'kttl-'));
  world[worldKey].roots.push(root);
  const nodeModules = path.join(repository, 'spec', 'node_modules');
  fs.cpSync(path.join(repository, 'cli'), path.join(root, 'cli'), { recursive: true });
  fs.cpSync(path.join(repository, 'spec'), path.join(root, 'spec'), {
    recursive: true,
    filter: (source) => source !== nodeModules,
  });
  fs.symlinkSync(nodeModules, path.join(root, 'spec', 'node_modules'));
  const check = path.join(root, 'spec', 'check.sh');
  fs.writeFileSync(check, versions[version](fs.readFileSync(check, 'utf8')));
  return root;
}

function goTest(world, version, pattern) {
  const root = privateCopy(world, version);
  const started = Date.now();
  return new Promise((resolve, reject) => {
    const child = spawn('go', ['test', '-count=1', '-v', '-timeout', '8m', '-run', pattern, '.'], {
      cwd: path.join(root, 'cli'),
      detached: true,
    });
    world[worldKey].groups.push(child.pid);
    let output = '';
    child.stdout.on('data', (chunk) => { output += chunk; });
    child.stderr.on('data', (chunk) => { output += chunk; });
    child.on('error', reject);
    child.on('close', (status) => resolve({ version, status, output, elapsed: Date.now() - started }));
  });
}

function state(world) {
  world[worldKey] ||= { roots: [], groups: [], runs: [] };
  return world[worldKey];
}

After({ timeout: 60 * 1000 }, function () {
  for (const group of this[worldKey]?.groups ?? []) {
    try {
      process.kill(-group, 'SIGKILL');
    } catch (error) {
      if (error.code !== 'ESRCH') throw error;
    }
  }
  for (const root of this[worldKey]?.roots ?? []) fs.rmSync(root, { recursive: true, force: true });
});

async function runInterruptTest(world, table) {
  state(world).runs = await Promise.all(table.hashes().map((row) => goTest(world, Object.values(row)[0], interruptTest)));
}

When('the interrupt test runs against these delayed versions of check.sh', stepTimeout, async function (table) {
  await runInterruptTest(this, table);
});

When('the interrupt test runs against these hung versions of check.sh', stepTimeout, async function (table) {
  await runInterruptTest(this, table);
});

When('the spec check tests run against the unchanged check.sh', stepTimeout, async function () {
  state(this).runs = [await goTest(this, 'unchanged', '^TestSpecCheck')];
});

When('check.sh exits 0 after SIGTERM', stepTimeout, async function () {
  state(this).runs = [await goTest(this, 'exits 0 after SIGTERM', interruptTest)];
});

When('check.sh runs its Quint invocations one by one', stepTimeout, async function () {
  state(this).runs = [await goTest(this, 'runs one by one', '^TestSpecCheckRunsQuintInParallel')];
});

Then('every run passes', function () {
  const failed = this[worldKey].runs.filter((run) => run.status !== 0 || !run.output.includes('--- PASS:'));
  assert.deepEqual(failed.map((run) => `${run.version}:\n${run.output}`), []);
});

Then('each run fails within {int} minutes naming its wait', function (minutes, table) {
  for (const { hang, message } of table.hashes()) {
    const run = this[worldKey].runs.find((candidate) => candidate.version === hang);
    assert.notEqual(run.status, 0, `${hang} passed:\n${run.output}`);
    assert.match(run.output, new RegExp(message), hang);
    assert.ok(run.elapsed < minutes * 60 * 1000, `${hang} took ${run.elapsed}ms`);
  }
});

Then('the run fails printing {string}', function (message) {
  const [run] = this[worldKey].runs;
  assert.notEqual(run.status, 0, run.output);
  assert.ok(run.output.includes(message), run.output);
});
