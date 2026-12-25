const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { execFile } = require('node:child_process');
const { Given, When, Then, After } = require('@cucumber/cucumber');

const REPO = path.resolve(__dirname, '../..');
const SPEC = path.join(REPO, 'spec');
const PREFIX = 'spec-index-and-model-list-are-true: ';
const KEY = 'specIndexAndModelListAreTrue';

const read = (file) => fs.readFileSync(path.join(REPO, file), 'utf8');
const escapeRe = (text) => text.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');

function state(world) {
  world[KEY] ||= { copies: [] };
  return world[KEY];
}

After(function () {
  for (const dir of this[KEY]?.copies || []) fs.rmSync(dir, { recursive: true, force: true });
});

// A temporary copy of spec/ without its node_modules; commands there use the installed ones.
function copySpec(world) {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'spec-index-'));
  state(world).copies.push(dir);
  const spec = path.join(dir, 'spec');
  fs.cpSync(SPEC, spec, { recursive: true, filter: (source) => path.basename(source) !== 'node_modules' });
  return spec;
}

function run(command, args, cwd) {
  const env = {
    ...process.env,
    KOGEN_SPEC_NODE_MODULES: path.join(SPEC, 'node_modules'),
    PATH: `${path.dirname(process.execPath)}${path.delimiter}${process.env.PATH}`,
  };
  delete env.NODE_PATH;
  return new Promise((resolve) => {
    execFile(command, args, { cwd, env, maxBuffer: 16 * 1024 * 1024 }, (error, stdout, stderr) => {
      resolve({ status: error ? error.code ?? error.signal : 0, output: stdout + stderr });
    });
  });
}

const checkMjs = (spec) => run('node', ['tools/check.mjs'], spec);

Then(PREFIX + '{string} does not contain {string}', function (file, text) {
  assert.ok(!read(file).includes(text), `${file} still contains "${text}"`);
});

Then(PREFIX + 'the {string} paragraph of {string} names no provider listed in {string}', function (start, file, providersFile) {
  const paragraph = read(file).split(/\n\s*\n/).find((part) => part.startsWith(start));
  assert.ok(paragraph, `${file} has no "${start}" paragraph`);
  const providers = [...read(providersFile).matchAll(/^\|\s*`([a-z-]+)`\s*\|/gm)].map((match) => match[1]);
  assert.ok(providers.length >= 6, `found only these providers in ${providersFile}: ${providers}`);
  const named = providers.filter((name) => paragraph.toLowerCase().includes(name));
  assert.deepEqual(named, [], `the "${start}" paragraph still names ${named}:\n${paragraph}`);
});

Then(PREFIX + '{string} has a described line for every {string} file in {string}', function (file, extension, dir) {
  const lines = read(file).split('\n');
  const names = fs.readdirSync(path.join(REPO, dir)).filter((name) => name.endsWith(extension));
  assert.ok(names.length > 0, `no ${extension} files in ${dir}`);
  const missing = names.filter((name) => {
    const whole = new RegExp(`(?<![\\w.-])${escapeRe(name)}(?![\\w-])`);
    const nameWithPath = new RegExp(`(?:[\\w.-]+/)*${escapeRe(name)}`, 'g');
    return !lines.some((line) => whole.test(line) && /[A-Za-z]{3,}/.test(line.replace(nameWithPath, ' ')));
  });
  assert.deepEqual(missing, [], `${file} has no line naming and describing: ${missing.join(', ')}`);
});

Given(PREFIX + '{string} exits 0 in a temporary copy of spec\\/', async function (command) {
  const [program, ...args] = command.split(' ');
  const result = await run(program, args, copySpec(this));
  assert.equal(result.status, 0, `${command} on a clean copy of spec/:\n${result.output}`);
});

async function refuses(world, prepare, name) {
  const spec = copySpec(world);
  prepare(spec);
  const result = await checkMjs(spec);
  assert.notEqual(result.status, 0, `check.mjs exited 0 although ${name} is not in the README:\n${result.output}`);
  assert.ok(result.output.includes(name), `check.mjs did not name ${name} (exit ${result.status}):\n${result.output}`);
}

Then(PREFIX + 'with an empty {string} added to a copy of spec\\/, check.mjs exits nonzero naming {string}', async function (added, name) {
  await refuses(this, (spec) => fs.writeFileSync(path.join(spec, added), ''), name);
});

Then(PREFIX + 'with {string} copied to {string} in a copy of spec\\/, check.mjs exits nonzero naming {string}', async function (source, added, name) {
  await refuses(this, (spec) => fs.copyFileSync(path.join(spec, source), path.join(spec, added)), name);
});

Then(PREFIX + 'this command run in spec\\/ exits 0 printing passing tests:', { timeout: 120000 }, async function (command) {
  const result = await run('/bin/sh', ['-c', command], SPEC);
  assert.equal(result.status, 0, `${command}\n${result.output}`);
  assert.match(result.output, /\b[1-9]\d* passing\b/, `no test passed: ${command}\n${result.output}`);
});

Then(PREFIX + '{string} still defines these invariants:', function (file, lines) {
  const actual = read(file).split('\n').map((line) => line.trim());
  for (const line of lines.split('\n').map((l) => l.trim())) {
    assert.ok(actual.includes(line), `${file} no longer has the line: ${line}`);
  }
});

When(PREFIX + 'I run {string} in spec\\/', { timeout: 120000 }, async function (command) {
  const [program, ...args] = command.split(' ');
  state(this).check = await run(program, args, SPEC);
});

Then(PREFIX + 'it exits 0 printing {string}', function (line) {
  const { status, output } = state(this).check;
  assert.equal(status, 0, output);
  assert.ok(output.split('\n').includes(line), `no line "${line}" in:\n${output}`);
});

Then(PREFIX + 'it prints passing typecheck and test, Safety simulation and non-vacuity lines for:', function (table) {
  const { output } = state(this).check;
  for (const { model } of table.hashes()) {
    const name = escapeRe(model);
    assert.match(output, new RegExp(`^== quint typecheck \\+ test ${name}\\n(?:(?!==).*\\n)*?.*\\b[1-9]\\d* passing`, 'm'),
      `no passing typecheck and test lines for ${model}:\n${output}`);
    assert.match(output, new RegExp(`^== quint run ${name} --invariant Safety \\(.*\\)\\n\\[ok\\]`, 'm'),
      `no passing Safety simulation for ${model}:\n${output}`);
    assert.match(output, new RegExp(`^== non-vacuity ok: ${name} reaches not\\(`, 'm'),
      `no non-vacuity check for ${model}:\n${output}`);
  }
});

Then(PREFIX + 'the {string} table of {string} records the seed, samples and steps printed for:', function (heading, file, table) {
  const { output } = state(this).check;
  const section = read(file).split(/^## /m).find((part) => part.startsWith(`${heading}\n`));
  assert.ok(section, `${file} has no "## ${heading}" section`);
  for (const { model } of table.hashes()) {
    const name = escapeRe(model);
    const printed = new RegExp(`^== quint run ${name} --invariant Safety \\(seed (\\d+), (\\d+) samples, (\\d+) steps\\)`, 'm').exec(output);
    assert.ok(printed, `check.sh printed no Safety run for ${model}:\n${output}`);
    const [, seed, samples, steps] = printed;
    assert.match(section, new RegExp(`^\\s*\\|\\s*\`?${name}\`?\\s*\\|\\s*${seed}\\s*\\|\\s*${samples}\\s*\\|\\s*${steps}\\s*\\|`, 'm'),
      `the table does not record ${model} with seed ${seed}, ${samples} samples, ${steps} steps`);
  }
});

Then(PREFIX + 'with {string} set to {string} in {string} of a copy of spec\\/, {string} exits nonzero naming {string}', { timeout: 120000 }, async function (definition, value, model, command, name) {
  const spec = copySpec(this);
  const file = path.join(spec, model);
  const before = fs.readFileSync(file, 'utf8');
  const line = new RegExp(`^(\\s*${escapeRe(definition)}\\s*=).*$`, 'm');
  assert.match(before, line, `${model} has no ${definition}`);
  fs.writeFileSync(file, before.replace(line, `$1 ${value}`));
  const [program, ...args] = command.split(' ');
  const result = await run(program, args, spec);
  assert.notEqual(result.status, 0, `${command} exited 0 with ${definition} = ${value} in ${model}:\n${result.output}`);
  assert.ok(result.output.split('\n').some((l) => l.startsWith('check:') && l.includes(name)),
    `${command} failed without naming ${name} (exit ${result.status}):\n${result.output}`);
});
