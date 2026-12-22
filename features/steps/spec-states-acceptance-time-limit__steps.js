'use strict';

const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const { Then } = require('@cucumber/cucumber');

const slug = 'spec-states-acceptance-time-limit';
const root = path.resolve(__dirname, '../..');
const read = file => fs.readFileSync(path.join(root, file), 'utf8');

function lineContains(file, prefix, table) {
  const lines = read(file).split('\n').filter(line => line.startsWith(prefix));
  assert.equal(lines.length, 1, `${file}: got ${lines.length} lines starting "${prefix}", want 1`);
  const missing = table.raw().flat().filter(text => !lines[0].includes(text));
  assert.deepEqual(missing, [], `${file}: the line starting "${prefix}" lacks ${JSON.stringify(missing)}`);
}

Then(`${slug}: file {string} does not contain {string}`, (file, text) => {
  assert.ok(!read(file).includes(text), `${file} still contains: ${text}`);
});

Then(`${slug}: the {string} paragraph of {string} contains each of:`, (id, file, table) => {
  lineContains(file, `**${id} — `, table);
});

Then(`${slug}: the {string} bullet of {string} contains each of:`, (name, file, table) => {
  lineContains(file, `- **${name}** `, table);
});
