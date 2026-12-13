const { execFile } = require('node:child_process');
const { promisify } = require('node:util');
const path = require('node:path');
const assert = require('node:assert/strict');

const driver = path.join(__dirname, 'acceptance-preserve-selected-erlang__driver', 'resolve.cjs');
const run = promisify(execFile);

async function resolve(layout, control) {
  const args = [driver, layout];
  if (control) args.push(control);
  try {
    return (await run(process.execPath, args, { encoding: 'utf8' })).stdout;
  } catch (error) {
    throw new Error(`${error.message}\n${error.stderr || ''}`);
  }
}

function verify(output, section, expected) {
  const lines = output.split('\n').filter(line => line.startsWith(section + ' ')).map(line => line.slice(section.length + 1));
  assert.equal(lines.join('\n'), expected);
}

if (require.main === module) {
  const [layout, control, expected] = process.argv.slice(2);
  resolve(layout, control).then(output => verify(output, 'world', expected)).catch(error => {
    if (error.code !== 'ERR_ASSERTION') throw error;
    console.log('observation rejected');
    process.exitCode = 1;
  });
} else {
  const { Given, When, Then } = require('@cucumber/cucumber');
  Given('acceptance-preserve-selected-erlang: the {string} tool layout', function (layout) {
    this.erlangLayout = layout;
  });
  When('acceptance-preserve-selected-erlang: the fixture world resolves its programs', { timeout: -1 }, async function () {
    this.erlangOutput = await resolve(this.erlangLayout);
  });
  Then('acceptance-preserve-selected-erlang: the world resolves', function (expected) {
    verify(this.erlangOutput, 'world', expected);
  });
  Then('acceptance-preserve-selected-erlang: the wrong-runtime control resolves', function (expected) {
    verify(this.erlangOutput, 'control', expected);
  });
}
