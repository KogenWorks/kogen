const { Then } = require('@cucumber/cucumber');
const assert = require('node:assert/strict');
const fs = require('node:fs');

const P = 'kogen-docs-init-bootstrap-paths: ';

function read(file) {
  return fs.readFileSync(file, 'utf8');
}

function norm(text) {
  return text.replace(/\s+/g, ' ').toLowerCase();
}

function guideStep(n) {
  const match = read('docs/getting-started.md').match(
    new RegExp('^## ' + n + '\\. [^\\n]*\\n([\\s\\S]*?)(?=^## |$(?![\\s\\S]))', 'm'),
  );
  assert.ok(match, `docs/getting-started.md must have a step ${n} section`);
  return match[1];
}

function noCommitsSubsection() {
  const doc = read('docs/troubleshooting.md');
  const region = doc.match(/^## Before a command can run\n([\s\S]*?)(?=^## |$(?![\s\S]))/m);
  assert.ok(region, 'docs/troubleshooting.md must have a "## Before a command can run" section');
  const sections = region[1].split(/^(?=### )/m).filter((s) => s.startsWith('### '));
  const found = sections.find((s) => s.includes('environment/no_commits'));
  assert.ok(
    found,
    'no "###" subsection under "## Before a command can run" of docs/troubleshooting.md mentions environment/no_commits',
  );
  return found;
}

Then(P + 'step {int} of the getting-started guide has a paragraph containing these phrases', function (n, table) {
  const paragraphs = guideStep(n).split(/\n\s*\n/).map(norm);
  const phrases = table.raw().map(([phrase]) => norm(phrase));
  assert.ok(
    paragraphs.some((paragraph) => phrases.every((phrase) => paragraph.includes(phrase))),
    `no paragraph of docs/getting-started.md step ${n} contains all of: ${phrases.join(' | ')}`,
  );
});

Then(P + 'line 3 of the getting-started guide does not ask for a committed tree', function () {
  const line = read('docs/getting-started.md').split('\n')[2];
  assert.ok(/\bGit repository\b/.test(line), `line 3 must still name a Git repository: ${line}`);
  assert.ok(!/committed tree|existing commit|at least one commit/i.test(line), `line 3 still requires a commit: ${line}`);
});

Then(P + 'the no_commits troubleshooting subsection contains these phrases', function (table) {
  const text = norm(noCommitsSubsection());
  for (const [phrase] of table.raw()) {
    assert.ok(text.includes(norm(phrase)), `the no_commits subsection is missing: ${phrase}`);
  }
});

Then(P + 'the no_commits troubleshooting subsection has a code block line starting with {string}', function (prefix) {
  const lines = [];
  let fence = false;
  for (const line of noCommitsSubsection().split('\n')) {
    if (line.startsWith('```')) fence = !fence;
    else if (fence) lines.push(line);
  }
  assert.ok(
    lines.some((line) => line.startsWith(prefix)),
    `no code block line of the no_commits subsection starts with: ${prefix}`,
  );
});
