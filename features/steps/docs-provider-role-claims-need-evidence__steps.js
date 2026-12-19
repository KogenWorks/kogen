const { When, Then } = require('@cucumber/cucumber');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { spawnSync } = require('node:child_process');

const PAGE = 'docs/providers.md';
const CONFIG = 'docs/configuration.md';
const RECORD = 'spec/reference/model-family-qualification.md';
const REVIEW_SENTENCE = 'The default review model has no qualification record; the verified Review is gpt-6.1-sol at high or claude-sonnet-5-5 at medium.';
const ROLES = ['Shape', 'Build', 'Review'];
const RV = (model, effort) => ({ state: 'role verified', model, effort });
const CF = { state: 'configurable' };
const WANT = {
  chatgpt: [RV('chatgpt/gpt-6.1-sol', 'high'), RV('chatgpt/gpt-6.1-sol', 'medium'), RV('chatgpt/gpt-6.1-sol', 'high')],
  supergrok: [CF, CF, CF],
  'opencode-go': [CF, CF, CF],
  anthropic: [CF, CF, RV('anthropic/claude-sonnet-5-5', 'medium')],
  'claude-code': [CF, CF, CF],
};
let binary = null;

const read = (p) => fs.readFileSync(p, 'utf8');

function rowOf(text, provider) {
  const line = text.split('\n').find((l) => l.startsWith('| `' + provider + '` |'));
  assert.ok(line, 'docs/providers.md has no table row for ' + provider);
  const cells = line.replace(/^\|/, '').replace(/\|\s*$/, '').split('|').map((c) => c.trim());
  assert.equal(cells.length, 5, 'the row of ' + provider + ' does not have five columns: ' + line);
  return cells;
}

Then('docs-provider-role-claims-need-evidence: the fifteen provider and role cells of the providers page hold the fixed states', function () {
  const text = read(PAGE);
  const seen = { 'role verified': 0, configurable: 0 };
  for (const [provider, wants] of Object.entries(WANT)) {
    const entries = rowOf(text, provider)[2].split('; ');
    assert.equal(entries.length, 3, provider + ': the roles cell must hold three entries, one per role: ' + entries.join(' ; '));
    ROLES.forEach((role, i) => {
      const entry = entries[i];
      const who = provider + ' ' + role;
      const want = wants[i];
      const m = entry.match(/^(configurable|connection tested|role verified): (Shape|Build|Review)/);
      assert.ok(m, who + ': the cell must begin with configurable, connection tested or role verified followed by the role: ' + entry);
      assert.equal(m[2], role, who + ': the entry names another role: ' + entry);
      assert.equal(m[1], want.state, who + ': the cell is ' + m[1] + ' but must be ' + want.state + ': ' + entry);
      assert.ok(!/\b(works|supported)\b/i.test(entry), who + ': the cell uses the word works or supported: ' + entry);
      if (m[1] !== 'role verified') assert.ok(!/\bverified\b/i.test(entry), who + ': the word verified appears outside a role verified cell: ' + entry);
      const rest = entry.slice(m[0].length);
      if (want.state === 'configurable') assert.equal(rest, '', who + ': a configurable cell holds more than its state: ' + entry);
      if (want.state === 'role verified') {
        const ticks = [...rest.matchAll(/`([^`]+)`/g)].map((x) => x[1]);
        assert.deepEqual(ticks, [RECORD, want.model, want.effort], who + ': the role verified cell must hold the record path, the provider/model and the effort in that order: ' + entry);
        assert.ok(fs.existsSync(ticks[0]) && fs.statSync(ticks[0]).isFile(), who + ': the record ' + ticks[0] + ' does not exist');
      }
      seen[m[1]] += 1;
    });
  }
  assert.deepEqual(seen, { 'role verified': 4, configurable: 11 }, 'the states of the 15 cells');
});

Then('docs-provider-role-claims-need-evidence: the Chat Completions sentence is kept and the providers page holds no Studio link', function () {
  const text = read(PAGE);
  assert.ok(!/Build verified/.test(text), 'docs/providers.md still says Build verified');
  assert.ok(text.includes('The Chat Completions route streams its reply, and a first byte that arrives 60 seconds late is still waited for.'), 'the Chat Completions sentence is gone');
  const links = text.match(/(?:https?:\/\/)?app\.kogen\.studio[^\s)\]>]*/g) || [];
  assert.deepEqual(links, [], 'docs/providers.md links to ' + links.join(' '));
});

Then('docs-provider-role-claims-need-evidence: the configuration page has the default review model sentence directly after the defaults line', function () {
  const lines = read(CONFIG).split('\n');
  const at = lines.findIndex((l) => l.startsWith('Defaults are '));
  assert.ok(at >= 0, 'docs/configuration.md has no defaults line');
  assert.ok(lines[at].includes('`gpt-6.1-terra` at `medium` for review'), 'the defaults line no longer names gpt-6.1-terra at medium for review: ' + lines[at]);
  assert.equal(lines[at + 1], REVIEW_SENTENCE, 'the line after the defaults line is not the review model sentence');
  assert.ok(!read(PAGE).includes(REVIEW_SENTENCE), 'the review model sentence belongs in docs/configuration.md only');
});

When('docs-provider-role-claims-need-evidence: the Go test binary of the providers guide is compiled', function () {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'dprcne-'));
  binary = path.join(dir, 'cli.test');
  const r = spawnSync('go', ['test', '-c', '-o', binary, '.'], { cwd: 'cli', encoding: 'utf8', timeout: 100000, env: { ...process.env, GOFLAGS: '-trimpath' } });
  assert.equal(r.status, 0, 'cd cli && go test -c failed (status ' + r.status + '):\n' + (r.stdout || '') + (r.stderr || ''));
});

function runBinary() {
  const r = spawnSync(binary, ['-test.v', '-test.count=1', '-test.run', '^TestProvidersGuide'], { cwd: 'cli', encoding: 'utf8', timeout: 60000 });
  return { status: r.status, out: (r.stdout || '') + (r.stderr || '') };
}

function replaceOnce(text, from, to, what) {
  assert.ok(text.includes(from), 'cannot build the page with ' + what + ': the page lacks ' + from);
  return text.replace(from, to);
}

function inRow(text, provider, from, to, what) {
  const line = text.split('\n').find((l) => l.startsWith('| `' + provider + '` |'));
  assert.ok(line, 'cannot build the page with ' + what + ': no row for ' + provider);
  return text.replace(line, replaceOnce(line, from, to, what));
}

Then('docs-provider-role-claims-need-evidence: the providers guide Go tests pass on the page and fail on each over-claiming page', function () {
  assert.ok(binary, 'the Go test binary was not compiled');
  const page = read(PAGE);
  const config = read(CONFIG);
  const command = 'cd cli && <compiled test binary> -test.v -test.run ^TestProvidersGuide';
  const anthropicReview = 'role verified: Review: verified (`' + RECORD + '`, `anthropic/claude-sonnet-5-5`, `medium`)';
  const pageMutations = {
    'anthropic Review verified without a state word, model and effort': (t) => replaceOnce(t, anthropicReview, 'Review: verified', 'the anthropic Review over-claim'),
    'a bare not qualified supergrok Shape cell': (t) => inRow(t, 'supergrok', 'configurable: Shape', 'Shape: not qualified', 'a bare not qualified cell'),
    'a supergrok cell that reads connection tested': (t) => inRow(t, 'supergrok', 'configurable: Shape', 'connection tested: Shape', 'supergrok connection tested'),
    'an opencode-go cell that reads role verified': (t) => inRow(t, 'opencode-go', 'configurable: Review', 'role verified: Review: verified (`' + RECORD + '`, `opencode-go/x`, `high`)', 'opencode-go role verified'),
    'a role verified cell with a missing record path': (t) => inRow(t, 'chatgpt', 'model-family-qualification.md', 'no-such-record.md', 'a missing record path'),
    'a role verified cell without model and effort': (t) => inRow(t, 'chatgpt', 'role verified: Shape: verified (`' + RECORD + '`, `chatgpt/gpt-6.1-sol`, `high`)', 'role verified: Shape: verified (`' + RECORD + '`)', 'a cell without model and effort'),
    'the whole-provider verified marking for chatgpt': (t) => inRow(t, 'chatgpt', 'role verified: Build: verified (`' + RECORD + '`, `chatgpt/gpt-6.1-sol`, `medium`)', 'Build: verified (`' + RECORD + '`)', 'the old chatgpt marking'),
    'a configurable cell containing the word verified': (t) => inRow(t, 'supergrok', 'configurable: Build', 'configurable: Build verified', 'verified in a configurable cell'),
    'a Studio link': (t) => t.trimEnd() + '\nhttps://app.kogen.studio/documents/example\n',
  };
  try {
    const good = runBinary();
    assert.equal(good.status, 0, command + ' failed on the current page (status ' + good.status + '):\n' + good.out);
    for (const name of ['TestProvidersGuideHasARowForEveryAcceptedProvider', 'TestProvidersGuideKeepsTheCompatibleRouteFacts']) {
      assert.ok(good.out.includes('--- PASS: ' + name), command + ' did not run and pass ' + name + ':\n' + good.out);
    }
    const cases = Object.entries(pageMutations).map(([name, fn]) => ({ name, file: PAGE, original: page, changed: fn(page) }));
    cases.push({ name: 'a configuration sentence in other words', file: CONFIG, original: config, changed: replaceOnce(config, REVIEW_SENTENCE, 'The default review model is not qualified; use gpt-6.1-sol or claude-sonnet-5-5.', 'a reworded sentence') });
    for (const c of cases) {
      fs.writeFileSync(c.file, c.changed);
      try {
        const r = runBinary();
        assert.notEqual(r.status, 0, command + ' passed on a page with ' + c.name + '; the test must reject it:\n' + r.out);
        assert.match(r.out, /--- FAIL: TestProvidersGuide/, command + ' failed without a failing TestProvidersGuide test on a page with ' + c.name + ':\n' + r.out);
      } finally {
        fs.writeFileSync(c.file, c.original);
      }
    }
  } finally {
    fs.writeFileSync(PAGE, page);
    fs.writeFileSync(CONFIG, config);
  }
});
