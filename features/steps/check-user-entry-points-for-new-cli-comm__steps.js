'use strict';
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { When, Then, After } = require('@cucumber/cucumber');

const root = path.resolve(__dirname, '../..');
const P = 'check-entry-points: ';
const newCommand = /new user-facing command/i;

After(function () {
  if (this.checkEntryPointsHome) fs.rmSync(this.checkEntryPointsHome, { recursive: true, force: true });
});

function workflowItems(world, skill) {
  const text = fs.readFileSync(path.join(world.checkEntryPointsHome, '.claude/skills', skill, 'SKILL.md'), 'utf8');
  const lines = text.split('\n');
  const start = lines.indexOf('## Workflow');
  assert.ok(start >= 0, `${skill}: no "## Workflow" section`);
  const items = [];
  for (const line of lines.slice(start + 1)) {
    if (line.startsWith('## ')) break;
    const item = /^(\d+)\. (.*)$/.exec(line);
    if (item) items.push({ number: Number(item[1]), text: item[2] });
    else if (items.length && line.startsWith('   ')) items[items.length - 1].text += `\n${line}`;
  }
  return items;
}

When(P + 'the skills are installed into a fresh agent home', function () {
  this.checkEntryPointsHome = fs.mkdtempSync(path.join(os.tmpdir(), 'check-entry-points-'));
  fs.cpSync(path.join(root, 'skills'), path.join(this.checkEntryPointsHome, '.claude/skills'), { recursive: true });
});

Then(P + 'a workflow step of the installed {string} skill requires to {string} for a new user-facing command:', function (skill, action, table) {
  const wanted = [action, ...table.raw().map(([word]) => word)];
  const items = workflowItems(this, skill).filter((item) => newCommand.test(item.text));
  const complete = items.some((item) => wanted.every((word) => item.text.toLowerCase().includes(word)));
  assert.ok(complete, `${skill}: got ${JSON.stringify(items)}, want one step on a new user-facing command naming ${wanted.join(', ')}`);
});

Then(P + 'the installed {string} workflow is numbered without gaps and one item covers a new user-facing command', function (skill) {
  const items = workflowItems(this, skill);
  assert.deepEqual(items.map((item) => item.number), items.map((_, index) => index + 1), `${skill}: got a gap or repeat in the numbering`);
  const covering = items.filter((item) => newCommand.test(item.text));
  assert.equal(covering.length, 1, `${skill}: got ${covering.length} items on a new user-facing command, want 1`);
});
