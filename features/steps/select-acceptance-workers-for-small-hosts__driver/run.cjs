const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { spawn } = require('node:child_process');

const nodeDir = path.dirname(process.execPath);
const acceptanceDir = path.resolve(__dirname, '..', '..', '..', 'test', 'acceptance');

const stepDefinitions = `const fs = require('node:fs');
const path = require('node:path');
const { Then } = require('@cucumber/cucumber');
function mark(name, text) {
  fs.writeFileSync(path.join(process.cwd(), 'out', name), text);
}
Then('the worker total is recorded', function () {
  mark('workers.txt', process.env.CUCUMBER_TOTAL_WORKERS);
});
Then('the normal marker is written', function () {
  mark('normal.txt', 'ran');
});
Then('the live marker is written', function () {
  mark('live.txt', 'ran');
});
Then('the step is pending', function () {
  return 'pending';
});
Then('the step fails deliberately', function () {
  throw new Error('deliberate fixture failure');
});
`;

const features = {
  count: 'Feature: count\n  Scenario: records the worker total\n    Then the worker total is recorded\n',
  selection: 'Feature: selection\n  @live\n  Scenario: live\n    Then the live marker is written\n\n  Scenario: normal\n    Then the normal marker is written\n',
  strict: 'Feature: strict\n  Scenario: pending step\n    Then the step is pending\n',
  failing: 'Feature: failing\n  Scenario: fails\n    Then the step fails deliberately\n',
};

async function run(fixture, cpus, script, extraArgs = []) {
  const root = fs.mkdtempSync(path.join(os.tmpdir(), 'select-workers-'));
  try {
    const dir = path.join(root, 'test', 'acceptance');
    fs.mkdirSync(path.join(dir, 'steps'), { recursive: true });
    fs.mkdirSync(path.join(dir, 'support'));
    fs.mkdirSync(path.join(dir, 'out'));
    fs.mkdirSync(path.join(root, 'spec', 'features'), { recursive: true });
    fs.symlinkSync(path.join(acceptanceDir, 'node_modules'), path.join(dir, 'node_modules'));
    fs.writeFileSync(path.join(dir, 'package.json'), JSON.stringify({ name: 'fixture', private: true, scripts: { test: script } }));
    fs.writeFileSync(path.join(dir, 'steps', 'fixture.js'), stepDefinitions);
    fs.writeFileSync(path.join(dir, 'support', 'fixture.js'), '');
    fs.writeFileSync(path.join(root, 'spec', 'features', `${fixture}.feature`), features[fixture]);
    const preload = path.join(root, 'cpus.cjs');
    fs.writeFileSync(preload, "require('node:os').availableParallelism = () => Number(process.env.FIXTURE_CPUS);\n");
    const child = spawn('npm', ['test', ...extraArgs.map(arg => arg.replaceAll('$OUT', path.join(dir, 'out')))], {
      cwd: dir,
      env: { ...process.env, PATH: `${nodeDir}${path.delimiter}${process.env.PATH}`, NODE_OPTIONS: `--require=${preload}`, FIXTURE_CPUS: String(cpus) },
    });
    let output = '';
    child.stdout.on('data', chunk => { output += chunk; });
    child.stderr.on('data', chunk => { output += chunk; });
    const status = await new Promise((resolve, reject) => {
      child.once('error', reject);
      child.once('close', code => resolve(code));
    });
    const files = {};
    for (const name of fs.readdirSync(path.join(dir, 'out'))) files[name] = fs.readFileSync(path.join(dir, 'out', name), 'utf8');
    return { status, output, files };
  } finally {
    fs.rmSync(root, { recursive: true, force: true });
  }
}

module.exports = { run };
