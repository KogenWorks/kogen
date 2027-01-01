'use strict';
const assert = require('node:assert/strict');
const { execFile } = require('node:child_process');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { promisify } = require('node:util');
const { When, Then, After } = require('@cucumber/cucumber');

const run = promisify(execFile);
const root = path.resolve(__dirname, '../..');
const P = 'ship-kogen-skills: ';

After(function () {
  if (this.shipKogenSkillsDir) fs.rmSync(this.shipKogenSkillsDir, { recursive: true, force: true });
});

function installedSkill(world, name) {
  const file = path.join(world.shipKogenSkillsDir, '.claude/skills', name, 'SKILL.md');
  assert.ok(fs.existsSync(file), `the ${name} skill is not installed: no SKILL.md`);
  const text = fs.readFileSync(file, 'utf8');
  const lines = text.split('\n');
  const end = lines.indexOf('---', 1);
  assert.ok(lines[0] === '---' && end > 0, `${name}: SKILL.md has no frontmatter`);
  const yaml = require(path.join(root, 'test/acceptance/node_modules/yaml'));
  return { text, meta: yaml.parse(lines.slice(1, end).join('\n')), body: lines.slice(end + 1) };
}

function kogenCommands(text) {
  const spans = [];
  let fenced = false;
  for (const line of text.split('\n')) {
    if (line.trim().startsWith('```')) fenced = !fenced;
    else if (fenced) spans.push(line);
    else spans.push(...line.split('`').filter((_, index) => index % 2 === 1));
  }
  const commands = new Set();
  for (const span of spans) {
    const words = span.trim().split(/\s+/);
    const start = words.indexOf('kogen');
    if (start < 0) continue;
    const rest = words.slice(start + 1);
    const stop = rest.findIndex((word) => !/^[a-z][a-z-]*$/.test(word));
    commands.add(rest.slice(0, stop < 0 ? rest.length : stop).join(' '));
  }
  commands.delete('');
  return [...commands];
}

When(P + 'every skill folder of the repository is installed into a fresh agent home', function () {
  this.shipKogenSkillsDir = fs.mkdtempSync(path.join(os.tmpdir(), 'ship-kogen-skills-'));
  const source = path.join(root, 'skills');
  assert.ok(fs.existsSync(source), 'the repository ships no skills folder');
  fs.cpSync(source, path.join(this.shipKogenSkillsDir, '.claude/skills'), { recursive: true });
});

Then(P + 'the installed skills are:', function (table) {
  const installed = new Set(fs.readdirSync(path.join(this.shipKogenSkillsDir, '.claude/skills')));
  for (const [name] of table.raw()) {
    assert.ok(installed.has(name), `missing skill ${name}`);
    installedSkill(this, name);
  }
});

Then(P + 'the installed {string} skill declares its name and when to use it', function (name) {
  const { meta } = installedSkill(this, name);
  assert.equal(meta.name, name);
  assert.match(String(meta.description), /Use when /);
});

Then(P + 'the installed {string} skill has numbered workflow steps', function (name) {
  const { body } = installedSkill(this, name);
  const start = body.indexOf('## Workflow');
  assert.ok(start >= 0, `${name}: no "## Workflow" section`);
  assert.ok(body.slice(start).some((line) => line.startsWith('1. ')), `${name}: no numbered step`);
});

Then(P + 'the installed {string} skill holds no personal or machine-specific path', function (name) {
  const { text } = installedSkill(this, name);
  assert.doesNotMatch(text, /\/Users\/|\/home\/|\/Volumes\/|\/var\/folders\/|[A-Za-z]:\\/);
});

Then(P + 'every kogen command in the installed {string} skill is known to the kogen program', { timeout: 180000 }, async function (name) {
  const commands = kogenCommands(installedSkill(this, name).text);
  assert.ok(commands.length > 0, `${name} names no kogen command`);
  const program = path.join(this.shipKogenSkillsDir, 'kogen');
  await run('go', ['build', '-o', program, '.'], { cwd: path.join(root, 'cli') });
  for (const command of commands) {
    await run(program, [...command.split(' '), '--help'], { cwd: this.shipKogenSkillsDir })
      .catch((error) => assert.fail(`${name}: "kogen ${command}" is not a command:\n${error.stdout}${error.stderr}`));
  }
});

Then(P + 'README.md links to the SKILL.md of:', function (table) {
  const readme = fs.readFileSync(path.join(root, 'README.md'), 'utf8');
  for (const [name] of table.raw()) {
    const file = `skills/${name}/SKILL.md`;
    assert.ok(readme.includes(`](https://github.com/KogenWorks/kogen/blob/main/${file})`), `README.md does not link ${file}`);
    assert.ok(fs.existsSync(path.join(root, file)), `${file} does not exist`);
  }
});
