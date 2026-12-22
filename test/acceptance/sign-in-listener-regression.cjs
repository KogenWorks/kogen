'use strict';
const assert = require('node:assert/strict');
const { spawn } = require('node:child_process');
const path = require('node:path');

const feature = path.resolve(__dirname, '../../spec/features/08-chatgpt.feature');
const name = 'A redirect with the wrong state is ignored and the right one succeeds';
const bin = path.join(__dirname, 'node_modules/.bin/cucumber-js');

function run() {
  const child = spawn(bin, ['--strict', '--require', 'steps/*.js', '--require', 'support/*.js', '--format', 'summary',
    '--name', `^${name}$`, feature], { cwd: __dirname, stdio: ['ignore', 'pipe', 'pipe'] });
  let out = '';
  child.stdout.on('data', chunk => { out += chunk; });
  child.stderr.on('data', chunk => { out += chunk; });
  return new Promise(resolve => child.on('close', code => resolve({ code, out })));
}

(async () => {
  const runs = await Promise.all([run(), run()]);
  for (const result of runs) {
    assert.equal(result.code, 0, result.out);
    assert.match(result.out, /1 scenario \(1 passed\)/, result.out);
  }
  console.log('sign-in listener regression passed');
})().catch(error => { console.error(error); process.exit(1); });
