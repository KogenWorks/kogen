'use strict';
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const assert = require('node:assert/strict');
const { createRequire } = require('node:module');
const childProcess = require('node:child_process');

const repository = process.argv[2];
const spec = JSON.parse(process.argv[3]);
const worldFile = path.join(repository, 'test/acceptance/support/world.js');
const harness = createRequire(worldFile);

const originalExecFileSync = childProcess.execFileSync;
const listings = [];
const isPs = file => path.basename(String(file)) === 'ps';
for (const name of ['execFileSync', 'spawnSync', 'execFile', 'spawn']) {
  const original = childProcess[name];
  childProcess[name] = function (file, ...rest) {
    if (isPs(file)) listings.push(`${file} ${Array.isArray(rest[0]) ? rest[0].join(' ') : ''}`.trim());
    return original.call(this, file, ...rest);
  };
}
const originalExecSync = childProcess.execSync;
childProcess.execSync = function (command, ...rest) {
  if (/(^|[\s/])ps\s/.test(String(command))) listings.push(String(command));
  return originalExecSync.call(this, command, ...rest);
};

const builder = harness('@cucumber/cucumber/lib/support_code_library_builder/index').default;
builder.reset(repository, () => 'id');
const { AcceptanceWorld } = harness('./world.js');

function liveMembers(group) {
  const output = originalExecFileSync('/bin/ps', ['-axo', 'pid=,pgid=,stat='], { encoding: 'utf8', maxBuffer: 64 * 1024 * 1024 });
  return output.split('\n').flatMap(line => {
    const match = line.trim().match(/^(\d+)\s+(\d+)\s+(\S+)/);
    return match && Number(match[2]) === group && !match[3].startsWith('Z') ? [Number(match[1])] : [];
  });
}

const sleep = ms => new Promise(resolve => setTimeout(resolve, ms));

async function main() {
  const scratch = fs.mkdtempSync(path.join(os.tmpdir(), 'avoid-host-scans-'));
  const fakeKogen = path.join(scratch, 'kogen');
  fs.writeFileSync(fakeKogen, `#!${process.execPath}
const { spawn } = require('node:child_process');
const supervised = spawn(process.execPath, ['-e', 'setInterval(() => {}, 1000)', '__kogen_supervise'], { detached: true, stdio: 'ignore' });
supervised.unref();
console.log('supervised ' + supervised.pid);
setInterval(() => {}, 1000);
`);
  fs.chmodSync(fakeKogen, 0o755);
  const world = new AcceptanceWorld({ attach() {}, log() {}, parameters: {} });
  world.prefix = scratch;
  await world.setup();
  world.commandOverride = fakeKogen;
  world.observeProcessArguments = spec.observe;
  const report = { observe: spec.observe, listings: [], supervisedGroup: null, aliveBeforeTeardown: false, aliveAfterTeardown: null, argumentsSeen: [] };
  let group = null;
  try {
    listings.length = 0;
    const record = await world.invoke('kogen run', { background: true });
    let ended = false;
    record.done.then(() => { ended = true; });
    const match = () => record.stdout.match(/supervised (\d+)/);
    while (!match() && !ended) await sleep(20);
    assert(match(), `the fake kogen command ended without starting its supervised group: ${record.stdout}${record.stderr}`);
    group = Number(match()[1]);
    report.supervisedGroup = group;
    await sleep(spec.activeMs);
    report.listings = listings.slice();
    report.aliveBeforeTeardown = liveMembers(group).length > 0;
    report.argumentsSeen = [...record.processArguments.values()].flatMap(values => [...values]).filter(text => text.includes('__kogen_supervise'));
    await world.cleanup();
    report.aliveAfterTeardown = liveMembers(group).length > 0;
    for (let waited = 0; report.aliveAfterTeardown && waited < 5000; waited += 50) {
      await sleep(50);
      report.aliveAfterTeardown = liveMembers(group).length > 0;
    }
  } finally {
    if (group) { try { process.kill(-group, 'SIGKILL'); } catch {} }
    fs.rmSync(scratch, { recursive: true, force: true });
  }
  process.stdout.write(JSON.stringify(report));
  process.exit(0);
}

main().catch(error => { process.stderr.write(String(error && error.stack || error)); process.exit(1); });
