const assert = require('node:assert/strict');
const { execFileSync, spawnSync } = require('node:child_process');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { Given, Then } = require('@cucumber/cucumber');

function repoFile(rel) {
  return path.resolve(process.cwd(), rel);
}

function scenarioLines(text, title) {
  const lines = text.split(/\r?\n/);
  const header = `Scenario: ${title}`;
  const start = lines.findIndex(line => line.trim() === header);
  assert.ok(start >= 0, `scenario not found: ${title}`);
  let end = lines.length;
  for (let i = start + 1; i < lines.length; i += 1) {
    const trimmed = lines[i].trim();
    if (trimmed.startsWith('Scenario:') || trimmed.startsWith('@')) {
      end = i;
      break;
    }
  }
  return lines.slice(start + 1, end);
}

Given('release-held-kogen-setup-fbb2212d: the checkout contains {string}', function (rel) {
  assert.ok(fs.existsSync(repoFile(rel)), `missing file: ${rel}`);
});

Then('release-held-kogen-setup-fbb2212d: the shell check {string} succeeds', function (command) {
  const res = spawnSync('/bin/sh', ['-c', command], { cwd: process.cwd(), encoding: 'utf8' });
  assert.equal(res.status, 0, `command failed (status ${res.status}): ${command}\n${res.stdout}${res.stderr}`);
});

Then('release-held-kogen-setup-fbb2212d: the fake node helper in {string} handles {string} with {string} and keeps writing {string}', function (rel, flag, version, reportVar) {
  const text = fs.readFileSync(repoFile(rel), 'utf8');
  const start = text.indexOf('f.program("node", `');
  assert.ok(start >= 0, `f.program("node", ...) not found in ${rel}`);
  const end = text.indexOf('`)', start);
  assert.ok(end > start, `unterminated f.program("node", ...) raw string in ${rel}`);
  const body = text.slice(start + 'f.program("node", `'.length, end);
  assert.ok(body.includes(`[ "$1" = ${flag} ]`), `fake node body does not test [ "$1" = ${flag} ]:\n${body}`);
  assert.ok(body.includes(`echo ${version}`), `fake node body does not echo ${version}:\n${body}`);
  assert.ok(body.includes(reportVar), `fake node body no longer references ${reportVar}:\n${body}`);

  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'kogen-fake-node-'));
  try {
    const script = path.join(dir, 'node');
    const report = path.join(dir, 'report.json');
    fs.writeFileSync(script, `#!/bin/sh\n${body}\n`, { mode: 0o755 });
    const ver = spawnSync(script, [flag], { encoding: 'utf8' });
    assert.equal(ver.status, 0, `fake node ${flag} exited ${ver.status}: ${ver.stderr}`);
    assert.equal(ver.stdout.trim(), version, `fake node ${flag} output mismatch`);
    const run = spawnSync(script, [], { encoding: 'utf8', env: { ...process.env, KOGEN_ACCEPTANCE_REPORT: report } });
    assert.equal(run.status, 0, `fake node report run exited ${run.status}: ${run.stderr}`);
    assert.equal(fs.readFileSync(report, 'utf8').trim(), '{}');
  } finally {
    fs.rmSync(dir, { recursive: true, force: true });
  }
});

Then('release-held-kogen-setup-fbb2212d: scenario {string} in {string} has only the matching stdout step after {string}', function (title, rel, whenCmd) {
  const text = fs.readFileSync(repoFile(rel), 'utf8');
  const lines = scenarioLines(text, title).map(line => line.trim()).filter(Boolean);
  const whenIdx = lines.indexOf(`When the caller runs "${whenCmd}"`);
  assert.ok(whenIdx >= 0, `missing When step for "${whenCmd}" in scenario "${title}"`);
  const after = lines.slice(whenIdx + 1);
  assert.deepEqual(after, [
    'Then stdout matches "(Acceptance: not configured: |environment/acceptance_unavailable: .*)the runner check failed with status 1"',
  ]);
});

Then('release-held-kogen-setup-fbb2212d: scenario {string} in {string} uses the required stdout contains steps and keeps the commit message step', function (title, rel) {
  const text = fs.readFileSync(repoFile(rel), 'utf8');
  const lines = scenarioLines(text, title).map(line => line.trim()).filter(Boolean);
  assert.ok(!lines.includes('And stdout is:'), 'scenario still uses exact "stdout is:" block');
  const expected = [
    'And stdout contains "Initialized Kogen in {abs:.}"',
    'And stdout contains "Commit: {sha8} Initial commit (the first commit of this repository)"',
    'And stdout contains "Next: add the project\'s checks to commands.checks in"',
    'And stdout contains "ok install - {installed_version}; node, cucumber and quint run"',
    'And stdout contains "ok git - repository {abs:.}"',
    'And stdout contains "ok config - "',
    'And stdout contains "project.yaml is valid"',
    'And stdout contains "fail models - shape: chatgpt has no stored login; build: chatgpt has no stored login; review: chatgpt has no stored login"',
    'And stdout contains "fix: kogen provider login chatgpt"',
  ];
  for (const step of expected) {
    assert.ok(lines.includes(step), `missing step in "${title}": ${step}`);
  }
  assert.ok(lines.includes("And the new commit's message is:"), 'missing commit message step');
  assert.ok(lines.includes('Initial commit'), 'missing Initial commit message body');
});

Then('release-held-kogen-setup-fbb2212d: invoking the uncommitted configuration step in {string} writes an acceptance runner with run {string} and steps_dir {string} while keeping initTemplate unchanged', function (rel, runCmd, stepsDir) {
  const handlersPath = repoFile(rel);
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'kogen-handlers-check-'));
  try {
    const uncommittedDir = path.join(dir, 'uncommitted');
    const initDir = path.join(dir, 'initialized');
    fs.mkdirSync(uncommittedDir, { recursive: true });
    fs.mkdirSync(initDir, { recursive: true });
    const probeScript = [
      'const M = require("node:module");',
      'const orig = M._load;',
      'M._load = (req, ...rest) => req === "@cucumber/cucumber" ? { World: class {}, setWorldConstructor() {}, setDefaultTimeout() {} } : orig(req, ...rest);',
      `const { dispatch } = require(${JSON.stringify(handlersPath)});`,
      'async function main() {',
      `  await dispatch({ project: ${JSON.stringify(uncommittedDir)}, workspace: ${JSON.stringify(uncommittedDir)} }, "^the project has the Kogen configuration and ignore line written but not committed$", [], null);`,
      `  await dispatch({ project: ${JSON.stringify(initDir)}, workspace: ${JSON.stringify(initDir)}, git: () => ({ status: 0, stdout: "", stderr: "" }) }, "^the project is initialized$", [], null);`,
      '}',
      'main().catch(err => { console.error(err); process.exit(1); });',
    ].join('\n');
    execFileSync(process.execPath, ['-e', probeScript], { encoding: 'utf8' });

    const uncommittedYaml = fs.readFileSync(path.join(uncommittedDir, '.kogen/project.yaml'), 'utf8');
    const initYaml = fs.readFileSync(path.join(initDir, '.kogen/project.yaml'), 'utf8');

    assert.ok(!uncommittedYaml.includes('run: null'), `uncommitted config still has run: null:\n${uncommittedYaml}`);
    assert.ok(!uncommittedYaml.includes('steps_dir: null'), `uncommitted config still has steps_dir: null:\n${uncommittedYaml}`);
    assert.ok(
      uncommittedYaml.includes(`run: '${runCmd}'`) || uncommittedYaml.includes(`run: "${runCmd}"`),
      `uncommitted config does not set quoted run command "${runCmd}":\n${uncommittedYaml}`
    );
    assert.ok(
      uncommittedYaml.includes(`steps_dir: ${stepsDir}`) || uncommittedYaml.includes(`steps_dir: '${stepsDir}'`) || uncommittedYaml.includes(`steps_dir: "${stepsDir}"`),
      `uncommitted config does not set steps_dir to ${stepsDir}:\n${uncommittedYaml}`
    );
    assert.ok(initYaml.includes('run: null'), `initTemplate was modified (missing run: null):\n${initYaml}`);
    assert.ok(initYaml.includes('steps_dir: null'), `initTemplate was modified (missing steps_dir: null):\n${initYaml}`);
  } finally {
    fs.rmSync(dir, { recursive: true, force: true });
  }
});

Then('release-held-kogen-setup-fbb2212d: {string} documents fbb2212d behavior in SET-2, SET-3, and SET-13', function (rel) {
  const text = fs.readFileSync(repoFile(rel), 'utf8');
  const paragraphs = text.split(/\r?\n\r?\n/);

  const howPara = paragraphs.find(p => p.includes('`<how>`'));
  assert.ok(howPara, 'missing SET-2 <how> paragraph');
  assert.ok(!howPara.includes('not configured: <reason>'), 'SET-2 <how> still lists not configured: <reason>');
  assert.ok(howPara.includes('committed configuration'), 'SET-2 Next line does not explain committed configuration without an acceptance command');

  const emptyRepoPara = paragraphs.find(p => p.includes('In an empty repository'));
  assert.ok(emptyRepoPara, 'missing SET-2 empty repository paragraph');
  assert.ok(emptyRepoPara.includes('Cucumber bridge'), 'SET-2 empty repository does not mention the verified Cucumber bridge');
  assert.ok(!emptyRepoPara.includes('writes the template unchanged'), 'SET-2 empty repository still says writes the template unchanged');
  assert.ok(!emptyRepoPara.includes('both `Next:` lines'), 'SET-2 empty repository still says both Next lines');

  const set3Para = paragraphs.find(p => p.startsWith('**SET-3'));
  assert.ok(set3Para, 'missing SET-3 paragraph');
  assert.ok(set3Para.includes('acceptance runner'), 'SET-3 does not require an acceptance runner for leftover configuration');
  assert.ok(set3Para.includes('environment/acceptance_unavailable'), 'SET-3 does not mention environment/acceptance_unavailable');

  const set13Para = paragraphs.find(p => p.startsWith('**SET-13'));
  assert.ok(set13Para, 'missing SET-13 paragraph');
  assert.ok(set13Para.includes('environment/acceptance_unavailable'), 'SET-13 does not mention environment/acceptance_unavailable');
  assert.ok(set13Para.includes('Node') && set13Para.includes('Cucumber'), 'SET-13 does not mention Node or Cucumber unavailability');
  assert.ok(set13Para.includes('commits no configuration'), 'SET-13 does not say commits no configuration');
  assert.ok(!set13Para.includes('Acceptance: not configured:'), 'SET-13 still mentions Acceptance: not configured:');
  assert.ok(!set13Para.includes('acceptance stays unset'), 'SET-13 still says acceptance stays unset');
});
