const fs = require('node:fs');
const path = require('node:path');
const assert = require('node:assert/strict');
const { run } = require('./select-acceptance-workers-for-small-hosts__driver/run.cjs');

const acceptanceDir = path.resolve(__dirname, '..', '..', 'test', 'acceptance');
const tail = '--strict --tags "not @live" --require "steps/*.js" --require "support/*.js" --format progress ../../spec/features';
const references = {
  good: `cucumber-js --parallel $(node -p "os.availableParallelism() <= 2 ? 1 : 8") ${tail}`,
  bad: `cucumber-js --parallel 8 ${tail}`,
};

function realScript() {
  return JSON.parse(fs.readFileSync(path.join(acceptanceDir, 'package.json'), 'utf8')).scripts.test;
}

function describe(result) {
  return `status ${result.status}, files ${JSON.stringify(result.files)}, output:\n${result.output}`;
}

if (require.main === module) {
  const [which, cpus, expected] = process.argv.slice(2);
  run('count', Number(cpus), references[which]).then(result => {
    assert.equal(result.files['workers.txt'], expected);
  }).catch(error => {
    if (error.code !== 'ERR_ASSERTION') throw error;
    console.log('observation rejected');
    process.exitCode = 1;
  });
} else {
  const { Given, When, Then } = require('@cucumber/cucumber');
  const prefix = 'select-acceptance-workers-for-small-hosts: ';

  Given(`${prefix}CPU availability of {int}`, function (cpus) {
    this.workerCpus = cpus;
  });
  When(`${prefix}npm test runs the {string} fixture`, { timeout: -1 }, async function (fixture) {
    this.workerResult = await run(fixture, this.workerCpus, realScript());
  });
  When(`${prefix}npm test runs the {string} fixture forwarding the JSON formatter`, { timeout: -1 }, async function (fixture) {
    this.workerResult = await run(fixture, this.workerCpus, realScript(), ['--', '--format', 'json:$OUT/report.json']);
  });
  Then(`${prefix}the command exits with status {int}`, function (status) {
    assert.equal(this.workerResult.status, status, describe(this.workerResult));
  });
  Then(`${prefix}the fixture recorded {int} Cucumber workers`, function (count) {
    assert.equal(this.workerResult.files['workers.txt'], String(count), describe(this.workerResult));
  });
  Then(`${prefix}the fixture ran the normal scenario but not the live scenario`, function () {
    assert.deepEqual(Object.keys(this.workerResult.files), ['normal.txt'], describe(this.workerResult));
  });
  Then(`${prefix}the JSON report lists the scenario {string} as passed`, function (name) {
    const report = JSON.parse(this.workerResult.files['report.json'] || '[]');
    const scenarios = report.flatMap(feature => feature.elements.map(element => [element.name, element.steps.map(step => step.result.status)]));
    assert.deepEqual(scenarios, [[name, ['passed']]], describe(this.workerResult));
  });
  Then(`${prefix}the output names the deliberate failure`, function () {
    assert.match(this.workerResult.output, /deliberate fixture failure/, describe(this.workerResult));
  });
  Then(`${prefix}the test script keeps its other options and reads no environment variable`, function () {
    const pkg = JSON.parse(fs.readFileSync(path.join(acceptanceDir, 'package.json'), 'utf8'));
    const { test, ...otherScripts } = pkg.scripts;
    assert.deepEqual({ ...pkg, scripts: otherScripts }, {
      name: 'kogen-acceptance',
      private: true,
      license: 'Apache-2.0',
      description: "Kogen's deterministic acceptance suite: spec/features against the installed release (REL-4)",
      scripts: {},
      devDependencies: { '@cucumber/cucumber': '13.3.0' },
    });
    assert.ok(test.startsWith('cucumber-js --parallel '), test);
    assert.ok(test.endsWith(` ${tail}`), test);
    assert.ok(test.includes('availableParallelism'), test);
    assert.ok(!test.includes('process.env') && !test.includes('${'), test);
  });
  Then(`${prefix}the README describes the worker selection and keeps its other statements`, function () {
    const readme = fs.readFileSync(path.join(acceptanceDir, 'README.md'), 'utf8');
    assert.ok(!readme.includes('Cucumber runs eight workers'), 'README still says Cucumber runs eight workers');
    const line = readme.split('\n').find(candidate => candidate.includes('availableParallelism()'));
    assert.ok(line, 'README does not mention availableParallelism()');
    for (const word of ['one', 'two', 'eight']) assert.match(line, new RegExp(`\\b${word}\\b`, 'i'), line);
    assert.ok(readme.includes('Coordinator hooks install one immutable program shared by the workers.'));
    assert.ok(readme.includes('keeps the `@GPT-2` login scenarios serial because they share the OAuth callback port.'));
  });
  Then(`${prefix}no acceptance step or hook sets a positive deadline`, function () {
    for (const directory of ['steps', 'support']) {
      for (const name of fs.readdirSync(path.join(acceptanceDir, directory)).filter(file => file.endsWith('.js'))) {
        const source = fs.readFileSync(path.join(acceptanceDir, directory, name), 'utf8');
        assert.doesNotMatch(source, /timeout:\s*[0-9]/, `${directory}/${name} sets a positive timeout`);
      }
    }
  });
}
