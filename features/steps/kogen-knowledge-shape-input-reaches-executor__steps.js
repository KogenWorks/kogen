const assert = require('node:assert/strict');
const { spawnSync } = require('node:child_process');
const { mkdirSync, mkdtempSync, readFileSync, rmSync, writeFileSync } = require('node:fs');
const { tmpdir } = require('node:os');
const { join, resolve } = require('node:path');

const cli = resolve(__dirname, '../../cli');
const file = 'knowledge_shape_input_test.go';
const env = { ...process.env, GOPROXY: 'off', GOSUMDB: 'off', GOTOOLCHAIN: 'local', GOWORK: 'off', GOFLAGS: '' };

const absentTestCoverage = `package main

import "testing"

func TestUnimplementedShapeDelivery(t *testing.T) {
 if err := unimplementedShapeCheck(""); err != nil { t.Fatal(err) }
}

func TestUnimplementedShapeRejection(t *testing.T) {
 if err := unimplementedShapeCheck(""); err != nil { t.Fatal(err) }
}

func unimplementedShapeCheck(input string) error { return nil }
`;

const mutation = String.raw`package main

import (
 "fmt"
 "os"
 "path/filepath"
 "strings"
)

func shapeAcceptanceMutation(args ...*string) (bool, error) {
 mode := os.Getenv("SHAPE_ACCEPTANCE_MUTATION")
 if mode == "" { return false, nil }
 const marker = "# Knowledge for the Shape phase"
 for _, arg := range args {
  if !strings.Contains(*arg, marker) { continue }
  lines := strings.Split(*arg, "\n")
  var artwork string
  for i, line := range lines {
   _, path, ok := strings.Cut(line, ": ")
   if ok && strings.HasPrefix(line, "Approved asset under ") && strings.HasSuffix(path, ".svg") {
    artwork = path
    if mode == "omit-reference" { lines[i] = "" }
   }
  }
  if mode == "accept-missing" && artwork == "" {
   for _, root := range args {
    if _, err := os.Stat(filepath.Join(*root, ".kogen/local/knowledge/shape.md")); err == nil {
     fmt.Fprintln(os.Stderr, "acceptance mutation:", mode)
     return true, nil
    }
   }
  }
  if artwork == "" { continue }
  switch mode {
  case "omit-role":
   *arg = strings.ReplaceAll(*arg, marker, "")
  case "omit-reference":
   *arg = strings.Join(lines, "\n")
  case "different-bytes":
   if !filepath.IsLocal(artwork) { continue }
   fixture := os.Getenv("TMPDIR") + string(filepath.Separator)
   replaced := false
   for _, root := range args {
    file := filepath.Join(*root, artwork)
    if !strings.HasPrefix(file, fixture) { continue }
    bytes, err := os.ReadFile(file)
    if os.IsNotExist(err) { continue }
    if err != nil { return true, err }
    if err := os.Chmod(file, 0600); err != nil { return true, err }
    if err := os.WriteFile(file, append(bytes, '\n'), 0600); err != nil { return true, err }
    replaced = true
    break
   }
   if !replaced { continue }
  default:
   continue
  }
  fmt.Fprintln(os.Stderr, "acceptance mutation:", mode)
 }
 return false, nil
}
`;

function observe(control) {
  const dir = mkdtempSync(join(tmpdir(), 'shape-input-acceptance-'));
  try {
    const target = join(cli, file);
    let source;
    try {
      source = control === undefined ? readFileSync(target, 'utf8') : control;
    } catch (error) {
      if (error.code !== 'ENOENT') throw error;
      source = absentTestCoverage;
    }
    const tests = Array.from(source.matchAll(/^func\s+(Test[\p{L}\p{N}_]+)\s*\([^)\n]+\)\s*\{[^]*?(?=^\})/gmu));
    const names = tests.map(test => test[1]);
    assert.equal(names.length, 2, `got Go test declarations [${names.join(', ')}]; want two runnable tests in cli/${file}`);
    const checker = Array.from(source.matchAll(/^func\s+(\w+)\(\s*([^()\n]+)\)\s+error\s*\{/gmu)).filter(match =>
      tests.every(test => new RegExp(`\\b${match[1]}\\s*\\(`, 'u').test(test[0])));
    assert.equal(checker.length, 1, `got ${checker.length} shared error checks in cli/${file}; want one recorded-input checker exercised by [${names.join(', ')}]`);
    const [signature, , parameters] = checker[0];
    const text = [];
    let group = [];
    for (const part of parameters.split(',')) {
      const [name, type] = part.trim().split(/\s+/u);
      group.push(name);
      if (type) {
        if (type === 'string') text.push(...group.map(member => `&${member}`));
        group = [];
      }
    }
    assert.ok(text.length > 0, `got no text inputs to the shared checker; want recorded text to perturb for [${names.join(', ')}]`);
    const replacement = join(dir, file);
    const driver = join(dir, 'mutation_test.go');
    const driverName = 'shape_acceptance_mutation_test.go';
    const overlay = join(dir, 'overlay.json');
    writeFileSync(replacement, source.replace(signature, `${signature}\n if stop, err := shapeAcceptanceMutation(${text.join(', ')}); stop { return err }\n`));
    writeFileSync(driver, mutation);
    writeFileSync(overlay, JSON.stringify({ Replace: { [target]: replacement, [join(cli, driverName)]: driver } }));
    const list = spawnSync('go', ['list', '-f', '{{join .GoFiles " "}}', '.'], { cwd: cli, env, encoding: 'utf8' });
    assert.equal(list.status, 0, `got go list exit ${list.status}; want CLI sources for [${names.join(', ')}]: ${list.error || list.stderr}`);
    const binary = join(dir, 'cli-tests');
    const compiled = spawnSync('go', ['test', '-c', '-trimpath', '-overlay', overlay, '-o', binary, ...list.stdout.trim().split(/\s+/u), 'knowledge_test.go', file, driverName], { cwd: cli, env, encoding: 'utf8' });
    assert.equal(compiled.status, 0, `got go test -c exit ${compiled.status}; want compiled CLI tests [${names.join(', ')}]: ${compiled.error || compiled.stderr}`);

    const home = join(dir, 'home');
    const tmp = join(dir, 'tmp');
    mkdirSync(home);
    mkdirSync(tmp);
    const log = join(dir, 'calls');
    const execute = mode => spawnSync('strace', ['-f', '-qq', '-s', '512', '-e', mode ? 'trace=socket' : 'trace=socket,execve,openat', '-e', 'inject=socket:error=EPERM', '-o', log, binary, '-test.v'], {
      cwd: cli, encoding: 'utf8', env: { PATH: process.env.PATH, HOME: home, TMPDIR: tmp, GIT_CONFIG_NOSYSTEM: '1', GIT_CONFIG_GLOBAL: '/dev/null', SHAPE_ACCEPTANCE_MUTATION: mode },
    });
    const run = execute('');
    assert.equal(run.error, undefined, `got ${run.error}; want the built CLI tests [${names.join(', ')}] under strace`);
    const prefix = `CLI tests [${names.join(', ')}]`;
    const issues = [];
    const calls = readFileSync(log, 'utf8').split('\n');
    if (calls.some(line => /\bsocket\(/u.test(line))) {
      assert.fail(`${prefix}, traced binary exit ${run.status}:\ngot a socket attempt; want no network calls under the empty test home and credential-free environment`);
    }
    const inFixture = calls.filter(line => line.includes(`${tmp}/`));
    if (!inFixture.some(line => line.includes('execve(') && line.includes('"git", "init"'))) issues.push('got no temporary Git project initialization; want a real Git fixture');
    if (!calls.some(line => line.includes('openat(') && line.includes('.kogen/local/knowledge/shape.md"') && line.includes('O_RDONLY'))) {
      issues.push('got no Shape phase file read; want the CLI to consume its prepared phase file');
    }
    const lines = run.stdout.split('\n');
    for (const name of names) {
      const started = lines.filter(line => line === `=== RUN   ${name}`).length;
      const passed = lines.filter(line => line.startsWith(`--- PASS: ${name} (`)).length;
      if (started !== 1 || passed !== 1) issues.push(`${name}: got run=${started}, pass=${passed}; want one run and pass without a skip`);
    }
    if (run.status !== 0) issues.push(`got traced binary exit ${run.status}; want ${prefix} to pass: ${run.stderr}\n${run.stdout}`);
    const failures = {};
    const problems = issues;
    for (const mode of ['accept-missing', 'omit-role', 'omit-reference', 'different-bytes']) {
      const changed = execute(mode);
      const bad = names.filter(name => changed.stdout?.includes(`--- FAIL: ${name} (`));
      failures[mode] = bad;
      if (changed.status !== 1 || !`${changed.stdout || ''}${changed.stderr || ''}`.includes(`acceptance mutation: ${mode}\n`) || bad.length === 0 || readFileSync(log, 'utf8').includes('socket(')) {
        problems.push(`got exit ${changed.status} with failures [${bad.join(', ')}] for ${mode}; want a named assertion failure in ${prefix} after altering its checker input or result offline`);
      }
    }
    const negative = failures['accept-missing'];
    if (negative.length !== 1) problems.push(`got failing tests [${negative.join(', ')}] accepting missing artwork; want only the rejection test to catch the permissive checker`);
    const positive = names.find(name => !negative.includes(name));
    for (const mode of ['omit-role', 'omit-reference', 'different-bytes']) {
      if (positive && !failures[mode].includes(positive)) problems.push(`got failures [${failures[mode].join(', ')}] for ${mode}; want ${positive} to reject the counterexample`);
    }
    assert.equal(problems.length, 0, problems.join('\n'));
  } finally {
    rmSync(dir, { recursive: true, force: true });
  }
}

if (require.main === module) {
  const controls = JSON.parse(readFileSync(resolve(cli, '../.kogen/intents/kogen-knowledge-shape-input-reaches-executor/controls.json'), 'utf8'));
  const control = process.argv[2] === 'offline' ? controls.correct : controls.wrong.find(item => item.name === 'test attempts a socket');
  try {
    observe(control.files[`cli/${file}`]);
  } catch (error) {
    console.error(error.message);
    process.exitCode = 1;
  }
} else {
  const { Then } = require('@cucumber/cucumber');
  Then('kogen-knowledge-shape-input-reaches-executor: both new Go tests pass their recorded Shape input checks offline without credentials', function () {
    observe();
  });
}
