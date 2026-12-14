'use strict';
const { test } = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const childProcess = require('node:child_process');
const builder = require('@cucumber/cucumber/lib/support_code_library_builder/index').default;

const originalExecFileSync = childProcess.execFileSync;
let listings = 0;
for (const name of ['execFileSync', 'spawnSync', 'execFile', 'spawn']) {
  const original = childProcess[name];
  childProcess[name] = function (file, ...args) {
    if (path.basename(String(file)) === 'ps') listings++;
    return original.call(this, file, ...args);
  };
}
const originalExecSync = childProcess.execSync;
childProcess.execSync = function (command, ...args) {
  if (/(^|[\s/])ps\s/.test(String(command))) listings++;
  return originalExecSync.call(this, command, ...args);
};

builder.reset(path.resolve(__dirname, '../..'), () => 'id');
const { AcceptanceWorld } = require('./support/world');
const sleep = ms => new Promise(resolve => setTimeout(resolve, ms));
function liveMembers(group) {
  const output = originalExecFileSync('/bin/ps', ['-axo', 'pid=,pgid=,stat='], { encoding: 'utf8' });
  return output.split('\n').filter(line => {
    const match = line.trim().match(/^(\d+)\s+(\d+)\s+(\S+)/);
    return match && Number(match[2]) === group && !match[3].startsWith('Z');
  });
}

test('observation off does not poll ps and teardown stops the supervised group', async () => {
  const scratch = fs.mkdtempSync(path.join(os.tmpdir(), 'supervised-cleanup-'));
  const fake = path.join(scratch, 'kogen');
  fs.writeFileSync(fake, `#!${process.execPath}
const { spawn } = require('node:child_process');
const child = spawn(process.execPath, ['-e', 'setInterval(() => {}, 1000)', '__kogen_supervise'], { detached: true, stdio: 'ignore' });
child.unref();
console.log('supervised ' + child.pid);
setInterval(() => {}, 1000);
`, { mode: 0o755 });
  const world = new AcceptanceWorld({ attach() {}, log() {}, parameters: {} });
  let group;
  let record;
  try {
    await world.setup();
    world.commandOverride = fake;
    world.observeProcessArguments = false;
    listings = 0;
    record = await world.invoke('kogen run', { background: true });
    let ended = false;
    record.done.then(() => { ended = true; });
    while (!/supervised (\d+)/.test(record.stdout) && !ended) await sleep(20);
    const match = record.stdout.match(/supervised (\d+)/);
    assert.ok(match, `command ended without a supervised group: ${record.stderr}`);
    group = Number(match[1]);
    await sleep(1500);
    const activeListings = listings;
    assert.ok(liveMembers(group).length > 0);
    await world.cleanup();
    for (let waited = 0; liveMembers(group).length && waited < 5000; waited += 50) await sleep(50);
    assert.equal(liveMembers(group).length, 0);
    assert.notEqual(record.child.exitCode === null && record.child.signalCode === null, true);
    assert.ok(activeListings <= 1, `got ${activeListings} ps listings, want at most 1`);
  } finally {
    if (world.workspace) await world.cleanup();
    if (group) { try { process.kill(-group, 'SIGKILL'); } catch {} }
    fs.rmSync(scratch, { recursive: true, force: true });
  }
});
