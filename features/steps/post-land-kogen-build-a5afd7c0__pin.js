const assert = require('node:assert/strict');
const { spawn } = require('node:child_process');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { Given, Then, After } = require('@cucumber/cucumber');

const key = 'post-land-kogen-build-a5afd7c0';
const timeout = 115000;

function run(command, args, cwd, extra = {}) {
  const env = Object.fromEntries(Object.entries(process.env).filter(([name]) => !name.startsWith('KOGEN_') && name !== 'NODE_PATH'));
  env.GOPRIVATE = [env.GOPRIVATE, 'github.com/KogenAI/*'].filter(Boolean).join(',');
  return new Promise((resolve, reject) => {
    const child = spawn(command, args, { cwd, env: { ...env, ...extra }, detached: true, stdio: ['ignore', 'pipe', 'pipe'] });
    let output = '';
    child.stdout.on('data', chunk => { output += chunk; });
    child.stderr.on('data', chunk => { output += chunk; });
    const timer = setTimeout(() => process.kill(-child.pid, 'SIGKILL'), 110000);
    child.on('error', reject);
    child.on('close', status => {
      clearTimeout(timer);
      resolve({ status, output });
    });
  });
}

async function must(command, args, cwd, extra) {
  const result = await run(command, args, cwd, extra);
  assert.equal(result.status, 0, `${command} ${args.join(' ')}: status ${result.status}\n${result.output.slice(-6000)}`);
  return result.output;
}

Given('post-land-kogen-build-a5afd7c0: a copy of this checkout pinned to kogen-build {word}', { timeout }, async function (version) {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'kgp-'));
  this[key] = { dir };
  const source = process.cwd();
  const skipped = new Set(['.git', 'node_modules', 'dist', path.join('.kogen', 'local')]);
  fs.cpSync(source, dir, {
    recursive: true,
    filter: from => !skipped.has(path.relative(source, from)) && path.basename(from) !== 'node_modules',
  });
  for (const project of ['spec', path.join('test', 'acceptance')]) {
    fs.symlinkSync(path.join(source, project, 'node_modules'), path.join(dir, project, 'node_modules'));
  }
  const cli = path.join(dir, 'cli');
  await must('go', ['mod', 'edit', `-require=github.com/KogenAI/kogen-build@${version}`], cli);
  await must('go', ['mod', 'tidy'], cli);
});

Then('post-land-kogen-build-a5afd7c0: go build and go vet of all packages pass there', { timeout }, async function () {
  const cli = path.join(this[key].dir, 'cli');
  await must('go', ['build', './...'], cli);
  await must('go', ['vet', './...'], cli);
});

Then('post-land-kogen-build-a5afd7c0: these Go tests pass there:', { timeout }, async function (table) {
  const names = table.raw().map(row => row[0]);
  const tops = [...new Set(names.map(name => name.split('/')[0]))];
  const args = ['test', '-count=1', '-v', '-run', `^(${tops.join('|')})$`, '.'];
  const result = await run('go', args, path.join(this[key].dir, 'cli'));
  for (const name of names) {
    assert.ok(result.output.includes(`--- PASS: ${name} (`), `go ${args.join(' ')}: ${name} did not pass (status ${result.status})\n${result.output.slice(-6000)}`);
  }
  assert.equal(result.status, 0, `go ${args.join(' ')} for ${names.join(', ')}: status ${result.status}\n${result.output.slice(-6000)}`);
});

Then('post-land-kogen-build-a5afd7c0: these specification scenarios pass there in {int} runs:', { timeout }, async function (runs, table) {
  const dir = this[key].dir;
  const names = table.raw().map(row => row[0]);
  const archive = (await must('sh', ['packaging/package.sh'], dir)).trim().split('\n').pop();
  const acceptance = path.join(dir, 'test', 'acceptance');
  const filters = names.flatMap(name => ['--name', `^${name.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')}$`]);
  const output = await must(process.execPath, [
    path.join('node_modules', '@cucumber', 'cucumber', 'bin', 'cucumber.js'),
    '--parallel', '8', '--strict', '--require', 'steps/*.js', '--require', 'support/*.js', '--format', 'progress',
    ...filters, '../../spec/features',
  ], acceptance, { KOGEN_ARCHIVE: path.resolve(dir, archive) });
  assert.ok(output.includes(`${runs} scenarios (${runs} passed)`), `expected ${runs} passing runs of ${names.join('; ')}:\n${output.slice(-6000)}`);
});

After(function () {
  if (this[key]?.dir) fs.rmSync(this[key].dir, { recursive: true, force: true });
});
