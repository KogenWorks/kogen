'use strict';
// Reads README.md and docs/ of the checkout. The diagram is checked for structure only: every line must be one of
// the statement forms below. No Mermaid parser is used.
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const { Then } = require('@cucumber/cucumber');

const root = path.resolve(__dirname, '../..');
const P = 'readme-says-what-kogen-is-for: ';
const read = (rel) => fs.readFileSync(path.join(root, rel), 'utf8');
const readme = () => read('README.md');
const plain = (text) => text.replace(/`/g, '').trim();
const sorted = (list) => [...list].sort();
const escape = (text) => text.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');

// Lines of the README with their fenced state, so that a "##" inside a code block is not a heading.
function scan(text) {
  const lines = [];
  const blocks = [];
  let open = null;
  for (const [index, line] of text.split('\n').entries()) {
    const marker = line.match(/^ {0,3}(`{3,}|~{3,})\s*(.*)$/);
    if (open) {
      if (marker && marker[1][0] === open.fence[0] && marker[1].length >= open.fence.length && marker[2] === '') {
        blocks.push(open);
        open = null;
      } else open.lines.push(line);
      lines.push({ index, line, fenced: true });
    } else if (marker) {
      open = { fence: marker[1], info: marker[2].trim(), start: index, lines: [] };
      lines.push({ index, line, fenced: true });
    } else lines.push({ index, line, fenced: false });
  }
  assert.equal(open, null, 'README.md has an unclosed code block');
  return { lines, blocks };
}

const isSecondLevel = (l) => !l.fenced && /^## /.test(l.line);

// The "##" section starting at the given heading line: its end is the next "##" heading.
function sectionFrom(doc, start) {
  const next = doc.lines.find((l) => l.index > start && isSecondLevel(l));
  const end = next ? next.index : doc.lines.length;
  return {
    lines: doc.lines.filter((l) => l.index > start && l.index < end),
    blocks: doc.blocks.filter((b) => b.start > start && b.start < end),
  };
}

function introduction() {
  const doc = scan(readme());
  const first = doc.lines.find(isSecondLevel);
  assert.ok(first, 'README.md has no "##" heading');
  assert.match(doc.lines[0].line, /^# /, `README.md must start with its title, got: ${doc.lines[0].line}`);
  return doc.lines.filter((l) => l.index > 0 && l.index < first.index);
}

// Splits the introduction into paragraphs and lists.
function introBlocks() {
  const blocks = [];
  let current = null;
  for (const { line, fenced } of introduction()) {
    assert.ok(!fenced, 'the introduction must not hold a code block');
    if (line.trim() === '') { current = null; continue; }
    const item = /^[-*+] /.test(line);
    const continuation = current && current.type === 'list' && /^\s+\S/.test(line);
    const type = item || continuation ? 'list' : 'paragraph';
    if (!current || current.type !== type) { current = { type, lines: [] }; blocks.push(current); }
    current.lines.push(line);
  }
  // Blank lines between list items make one list, not several.
  return blocks.reduce((out, b) => {
    const last = out[out.length - 1];
    if (last && last.type === 'list' && b.type === 'list') last.lines.push(...b.lines);
    else out.push(b);
    return out;
  }, []);
}

Then(P + 'the introduction is one sentence containing {string}, then {int} to {int} list items', function (phrase, min, max) {
  const blocks = introBlocks();
  const shape = blocks.map((b) => b.type).join(', ') || '(empty)';
  assert.ok(blocks[0] && blocks[0].type === 'paragraph' && blocks[1] && blocks[1].type === 'list', `before the first "##": want a paragraph then a list, got: ${shape}`);
  const sentence = blocks[0].lines.join(' ').trim();
  assert.ok(sentence.includes(phrase), `the first paragraph does not contain "${phrase}": ${sentence}`);
  assert.match(sentence, /[.?!]$/, `the first paragraph must end its sentence: ${sentence}`);
  assert.doesNotMatch(sentence, /[.?!]["')\]]*\s+(?=[A-Z`[*])/, `the first paragraph must be one sentence: ${sentence}`);
  const items = blocks[1].lines.filter((l) => /^[-*+] /.test(l)).length;
  assert.ok(items >= min && items <= max, `the list has ${items} items, want ${min} to ${max}`);
  const extra = blocks.slice(2).filter((b) => !b.lines.join(' ').includes('https://kogen.dev'));
  assert.deepEqual(extra.map((b) => b.lines.join(' ')), [], 'only the sentence, the list and the link may stand before the first "##"');
});

Then(P + 'the introduction links to {string}', function (url) {
  const text = introduction().map((l) => l.line).join('\n');
  assert.match(text, new RegExp(`(^|[\\s(<])${escape(url)}/?(?=[)>\\s.,]|$)`, 'm'), `no link to ${url} before the first "##"`);
});

function firstSection() {
  const doc = scan(readme());
  const first = doc.lines.find(isSecondLevel);
  assert.ok(first, 'README.md has no "##" heading');
  return { doc, section: sectionFrom(doc, first.index) };
}

const ID = '[A-Za-z0-9_]+(?:-[A-Za-z0-9_]+)*';
const SHAPES = [['([', '])'], ['[(', ')]'], ['[[', ']]'], ['((', '))'], ['{{', '}}'], ['[', ']'], ['(', ')'], ['{', '}']];

// Reads one node (`id` or `id[label]`) from the start of the text.
function takeNode(text) {
  const m = text.match(new RegExp(`^\\s*(${ID})`));
  if (!m) return null;
  const id = m[1];
  const rest = text.slice(m[0].length);
  for (const [open, close] of SHAPES) {
    if (!rest.startsWith(open)) continue;
    const body = rest.slice(open.length);
    const quoted = body.match(/^\s*"([^"]*)"\s*/);
    if (quoted && body.slice(quoted[0].length).startsWith(close)) return { id, label: quoted[1], rest: body.slice(quoted[0].length + close.length) };
    const end = body.indexOf(close);
    if (end < 0 || /["[\](){}]/.test(body.slice(0, end))) return null;
    return { id, label: body.slice(0, end).trim(), rest: body.slice(end + close.length) };
  }
  return { id, label: null, rest };
}

// Reads one solid or dotted arrow, with its optional label, from the start of the text.
function takeArrow(text) {
  const forms = [
    ['solid', /^\s*-{2,}>\s*(?:\|([^|]*)\|)?/],
    ['dotted', /^\s*-\.+->\s*(?:\|([^|]*)\|)?/],
    ['solid', /^\s*--\s+([^->|][^|>]*?)\s+-{2,}>/],
    ['dotted', /^\s*-\.\s+([^|>]*?)\s+\.+->/],
  ];
  for (const [style, form] of forms) {
    const m = text.match(form);
    if (m) return { style, label: (m[1] || '').replace(/"/g, '').trim(), rest: text.slice(m[0].length) };
  }
  return null;
}

// A node or edge statement: node groups joined by "&", connected by arrows.
function takeStatement(line) {
  let rest = line.replace(/;\s*$/, '');
  const nodes = [];
  const edges = [];
  const group = () => {
    const members = [];
    for (;;) {
      const node = takeNode(rest);
      if (!node) return null;
      members.push(node);
      nodes.push(node);
      rest = node.rest;
      const and = rest.match(/^\s*&/);
      if (!and) return members;
      rest = rest.slice(and[0].length);
    }
  };
  let from = group();
  if (!from) return null;
  while (rest.trim() !== '') {
    const arrow = takeArrow(rest);
    if (!arrow) return null;
    rest = arrow.rest;
    const to = group();
    if (!to) return null;
    for (const a of from) for (const b of to) edges.push({ from: a.id, to: b.id, style: arrow.style, label: arrow.label });
    from = to;
  }
  return { nodes, edges };
}

function diagram() {
  const { doc, section } = firstSection();
  const all = doc.blocks.filter((b) => b.info === 'mermaid');
  assert.equal(all.length, 1, `README.md must have exactly one mermaid block, it has ${all.length}`);
  assert.ok(section.blocks.includes(all[0]), 'the mermaid block must be in the first "##" section');
  const lines = all[0].lines.map((l) => l.trim()).filter(Boolean);
  assert.match(lines[0] || '', /^flowchart(\s+(TB|TD|BT|RL|LR))?$/, `the mermaid block must start with flowchart, got: ${lines[0]}`);
  const groups = [];
  const seen = new Map();
  const edges = [];
  const clicks = [];
  let group = null;
  for (const line of lines.slice(1)) {
    if (line === 'end') {
      assert.ok(group, 'end without subgraph');
      group = null;
    } else if (/^subgraph\s/.test(line)) {
      assert.equal(group, null, `nested subgraph: ${line}`);
      const text = line.slice('subgraph'.length).trim();
      const titled = text.match(new RegExp(`^(${ID})\\s*\\[\\s*"?([^\\]"]*?)"?\\s*\\]$`));
      const bare = text.replace(/^"(.*)"$/, '$1');
      group = { id: titled ? titled[1] : bare, title: titled ? titled[2] : bare, members: new Set() };
      groups.push(group);
    } else if (/^click\s/.test(line)) {
      const m = line.match(new RegExp(`^click\\s+(${ID})\\s+(?:href\\s+)?"([^"]*)"(?:\\s+"[^"]*")?(?:\\s+_(?:blank|self|parent|top))?;?$`));
      assert.ok(m, `not a click statement with a URL: ${line}`);
      clicks.push({ id: m[1], url: m[2] });
    } else {
      const statement = takeStatement(line);
      assert.ok(statement, `not a node, edge, subgraph, end or click statement: ${line}`);
      for (const node of statement.nodes) {
        const known = seen.get(node.id);
        if (node.label !== null) assert.ok(known === undefined || known === null || known === node.label, `node ${node.id} has two labels: ${known} and ${node.label}`);
        seen.set(node.id, node.label !== null ? node.label : known === undefined ? null : known);
        if (group) group.members.add(node.id);
      }
      edges.push(...statement.edges);
    }
  }
  assert.equal(group, null, 'subgraph without end');
  const groupIds = new Map(groups.map((g) => [g.id, g.title]));
  const labels = new Map([...seen].filter(([id]) => !groupIds.has(id)).map(([id, label]) => [id, label === null ? id : label]));
  const name = (id) => (groupIds.has(id) ? groupIds.get(id) : labels.get(id));
  return {
    block: all[0],
    labels,
    groups: groups.map((g) => ({ title: g.title, members: [...g.members].map(name) })),
    edges: edges.map((e) => ({ from: name(e.from), to: name(e.to), style: e.style, label: e.label })),
    clicks: clicks.map((c) => ({ name: name(c.id), url: c.url })),
  };
}

Then(P + 'the one mermaid block is a flowchart in the first {string} section', function (marker) {
  assert.equal(marker, '##');
  diagram();
});

Then(P + 'the diagram nodes are exactly:', function (table) {
  assert.deepEqual(sorted(diagram().labels.values()), sorted(table.raw().map(([label]) => label)));
});

Then(P + 'the diagram click lines are exactly:', function (table) {
  const got = diagram().clicks.map((c) => `${c.name} ${c.url}`);
  assert.deepEqual(sorted(got), sorted(table.raw().map(([name, url]) => `${name} ${url}`)));
});

Then(P + 'the diagram edges are exactly:', function (table) {
  const show = (e) => `${e.from} -> ${e.to} [${e.style}] ${e.label}`.trim();
  assert.deepEqual(sorted(diagram().edges.map(show)), sorted(table.hashes().map(show)));
});

Then(P + 'the diagram groups are exactly:', function (table) {
  const want = new Map();
  for (const { group, member } of table.hashes()) want.set(group, [...(want.get(group) || []), member]);
  const show = (title, members) => `${title}: ${sorted(members).join(', ')}`;
  assert.deepEqual(sorted(diagram().groups.map((g) => show(g.title, g.members))), sorted([...want].map(([title, members]) => show(title, members))));
});

Then(P + 'the table below the diagram has exactly one row for each of these components:', function (table) {
  const { section } = firstSection();
  const block = section.blocks.find((b) => b.info === 'mermaid');
  assert.ok(block, 'the first "##" section has no mermaid block');
  const rows = section.lines
    .filter((l) => !l.fenced && l.index > block.start && l.line.trim().startsWith('|'))
    .map((l) => l.line.trim().replace(/^\|/, '').replace(/\|$/, '').split('|').map((c) => c.trim()));
  assert.ok(rows.length > 2 && rows[1].every((c) => /^:?-{3,}:?$/.test(c)), 'no Markdown table below the diagram');
  const got = rows.slice(2).map((cells) => {
    const links = [...cells.join(' | ').matchAll(/\[[^\]]*\]\(([^)\s]+)\)/g)].map((m) => m[1]);
    return { name: plain(cells[0].replace(/\[([^\]]*)\]\([^)]*\)/g, '$1')), links, cells: cells.map(plain) };
  });
  const want = table.hashes();
  assert.deepEqual(sorted(got.map((r) => r.name)), sorted(want.map((w) => w.name)), 'component rows of the table');
  for (const { name, role, url } of want) {
    const row = got.find((r) => r.name === name);
    assert.ok(row.cells.includes(plain(role)), `the row of ${name} lacks its role "${plain(role)}": ${row.cells.join(' | ')}`);
    assert.deepEqual(row.links, [url], `the Markdown link of ${name}`);
  }
});

Then(P + 'README.md links to no {string} repository under {string}', function (repos, owners) {
  const list = (text) => text.split(',').map((s) => escape(s.trim())).join('|');
  const found = readme().match(new RegExp(`github\\.com[/:](${list(owners)})/(${list(repos)})(?![\\w-])`, 'gi'));
  assert.equal(found, null, `links to private repositories: ${found}`);
});

function headed(title) {
  const doc = scan(readme());
  const heading = doc.lines.find((l) => isSecondLevel(l) && l.line.slice(3).trim() === title);
  assert.ok(heading, `README.md has no "## ${title}" section`);
  return sectionFrom(doc, heading.index);
}

Then(P + 'the {string} section has one code block, exactly:', function (title, doc) {
  const { blocks } = headed(title);
  assert.equal(blocks.length, 1, `the "${title}" section has ${blocks.length} code blocks, want 1`);
  this.transcript = blocks[0].lines.map((l) => l.trimEnd()).join('\n').trimEnd();
  assert.equal(this.transcript, doc.trimEnd());
});

Then(P + 'every non-blank line of that block not starting with {string} occurs in {string}', function (prompt, file) {
  const known = new Set(read(file).split('\n').map((l) => l.trimEnd()));
  const missing = this.transcript.split('\n').filter((l) => l.trim() !== '' && !l.startsWith(prompt) && !known.has(l));
  assert.deepEqual(missing, [], `lines not found in ${file}`);
});

Then(P + 'the {string} section text outside the code block names {string}', function (title, text) {
  const prose = headed(title).lines.filter((l) => !l.fenced).map((l) => l.line).join('\n');
  assert.ok(prose.includes(text), `the "${title}" prose does not name: ${text}`);
});

Then(P + 'README.md has fewer than {int} lines', function (limit) {
  const text = readme();
  const count = text.split('\n').length - (text.endsWith('\n') ? 1 : 0);
  assert.ok(count < limit, `README.md has ${count} lines, want fewer than ${limit}`);
});

Then(P + 'README.md keeps these lines:', function (table) {
  const lines = new Set(readme().split('\n').map((l) => l.trim()));
  assert.deepEqual(table.raw().map(([l]) => l).filter((l) => !lines.has(l)), [], 'missing lines');
});

Then(P + 'README.md keeps these texts:', function (table) {
  const text = readme();
  assert.deepEqual(table.raw().map(([t]) => t).filter((t) => !text.includes(t)), [], 'missing texts');
});

Then(P + 'README.md does not contain {string}', function (text) {
  assert.ok(!readme().includes(text), `README.md must not contain: ${text}`);
});

Then(P + 'every relative link in README.md and docs resolves', function () {
  const files = ['README.md', ...fs.readdirSync(path.join(root, 'docs')).filter((f) => f.endsWith('.md')).map((f) => `docs/${f}`)];
  const missing = [];
  for (const file of files) {
    for (const [, link] of read(file).matchAll(/\]\(([^)\s]+)\)/g)) {
      const target = link.split('#')[0];
      if (!target || /^[a-z][a-z0-9+.-]*:/i.test(target)) continue;
      if (!fs.existsSync(path.resolve(root, path.dirname(file), target))) missing.push(`${file} -> ${link}`);
    }
  }
  assert.deepEqual(missing, [], 'broken relative links');
});
