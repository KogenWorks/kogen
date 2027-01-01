// Offline well-formedness check for the Kogen specification.
// Usage: node tools/check.mjs [--dump-steps] [--trace]
// Needs @cucumber/gherkin and @cucumber/messages (see README "Checking it").
// Checks: every feature parses; every scenario (also under Rule:) carries a
// requirement tag and compiles to at least one test case; every requirement id
// used in README and STEPS.md is covered by a scenario tag; every @model:x
// names a Quint file; every Quint file defines `val Safety`; every step
// matches exactly one pattern in features/STEPS.md; every pattern is used;
// README names every feature and model file. --trace prints requirement ->
// scenarios -> Quint.
import fs from 'node:fs';
import path from 'node:path';
import { createRequire } from 'node:module';

const specDir = path.resolve(path.dirname(new URL(import.meta.url).pathname), '..');
const require = createRequire(path.join(process.env.KOGEN_SPEC_NODE_MODULES || path.join(specDir, 'node_modules'), 'x.js'));
const gherkin = require('@cucumber/gherkin');
const messages = require('@cucumber/messages');

const errors = [];
const fail = (msg) => errors.push(msg);

// ---- quint definitions ----
const quintDir = path.join(specDir, 'quint');
const quintFiles = fs.readdirSync(quintDir).filter((n) => n.endsWith('.qnt')).sort();
for (const f of quintFiles) {
  const text = fs.readFileSync(path.join(quintDir, f), 'utf8');
  const m = text.match(/\bval\s+Safety\s*=([\s\S]*?)(?=\n\s*\n|\n\s*\/\/|\n\s*(?:val|def|action|run)\b)/);
  if (!m) fail(`quint/${f}: has no val Safety`);
}

// ---- README index ----
// Only a whole file name counts: run_control.qnt does not name control.qnt.
const readme = fs.readFileSync(path.join(specDir, 'README.md'), 'utf8');
const indexed = [['features', '.feature'], ['quint', '.qnt']];
for (const [dir, ext] of indexed) {
  for (const f of fs.readdirSync(path.join(specDir, dir)).filter((n) => n.endsWith(ext)).sort()) {
    const whole = new RegExp(`(?<![\\w.-])${f.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')}(?![\\w-]|\\.\\w)`);
    if (!whole.test(readme)) fail(`README.md: does not name ${dir}/${f}`);
  }
}

// ---- step vocabulary ----
const stepsMd = fs.readFileSync(path.join(specDir, 'features', 'STEPS.md'), 'utf8');
const block = stepsMd.match(/```steps\n([\s\S]*?)```/);
if (!block) fail('features/STEPS.md has no ```steps block');
const patterns = (block ? block[1] : '').split('\n').map((l) => l.trim()).filter((l) => l && !l.startsWith('#'))
  .map((l) => ({ src: l, re: new RegExp(l) }));
const used = new Map(patterns.map((p) => [p.src, 0]));

// ---- features ----
const featDir = path.join(specDir, 'features');
const scenariosByReq = new Map();
const modelTagsByReq = new Map();
const stepTexts = new Map();
let scenarioCount = 0, pickleCount = 0;
const newId = messages.IdGenerator.uuid();
for (const f of fs.readdirSync(featDir).filter((n) => n.endsWith('.feature')).sort()) {
  const data = fs.readFileSync(path.join(featDir, f), 'utf8');
  let doc;
  try {
    const parser = new gherkin.Parser(new gherkin.AstBuilder(newId), new gherkin.GherkinClassicTokenMatcher());
    doc = parser.parse(data);
  } catch (e) { fail(`${f}: does not parse: ${e.message}`); continue; }
  if (!doc.feature) { fail(`${f}: has no Feature`); continue; }
  const featureTags = doc.feature.tags.map((t) => t.name);
  const pickles = gherkin.compile(doc, f, newId);
  pickleCount += pickles.length;
  const scenarios = [];
  for (const child of doc.feature.children) {
    if (child.scenario) scenarios.push({ sc: child.scenario, inherited: [] });
    if (child.rule) {
      const ruleTags = child.rule.tags.map((t) => t.name);
      for (const rc of child.rule.children) if (rc.scenario) scenarios.push({ sc: rc.scenario, inherited: ruleTags });
    }
  }
  for (const { sc, inherited } of scenarios) {
    scenarioCount++;
    const tags = [...featureTags, ...inherited, ...sc.tags.map((t) => t.name)];
    const reqTags = tags.filter((t) => /^@[A-Z]+-\d+a?$/.test(t)).map((t) => t.slice(1));
    if (reqTags.length === 0) fail(`${f}:${sc.location.line}: scenario "${sc.name}" has no requirement tag`);
    const modelTags = tags.filter((t) => t.startsWith('@model:'));
    for (const r of reqTags) {
      if (!scenariosByReq.has(r)) scenariosByReq.set(r, []);
      scenariosByReq.get(r).push(`${f}:${sc.location.line}`);
      if (!modelTagsByReq.has(r)) modelTagsByReq.set(r, new Set());
      for (const t of modelTags) modelTagsByReq.get(r).add(t.slice(7));
    }
    for (const t of modelTags) {
      if (!quintFiles.includes(`${t.slice(7)}.qnt`)) fail(`${f}:${sc.location.line}: ${t} names no quint file`);
    }
    if (pickles.filter((p) => p.astNodeIds[0] === sc.id).length === 0) fail(`${f}:${sc.location.line}: scenario "${sc.name}" compiles to no test case`);
    if (sc.steps.length === 0) fail(`${f}:${sc.location.line}: scenario has no steps`);
    if (!sc.steps.some((s) => s.keyword.trim() === 'Then')) fail(`${f}:${sc.location.line}: scenario has no Then step`);
  }
  for (const p of pickles) {
    for (const s of p.steps) {
      // Like a Cucumber runner: exactly one pattern may match (else undefined or ambiguous).
      const hits = patterns.filter((pt) => pt.re.test(s.text));
      if (hits.length === 0) fail(`${f}: step has no vocabulary pattern: ${s.text}`);
      else if (hits.length > 1) fail(`${f}: step matches ${hits.length} patterns (ambiguous): ${s.text} -> ${hits.map((h) => h.src).join(' | ')}`);
      else used.set(hits[0].src, used.get(hits[0].src) + 1);
      stepTexts.set(s.text, (stepTexts.get(s.text) || 0) + 1);
    }
  }
}
for (const [src, n] of used) if (n === 0) fail(`unused step pattern: ${src}`);

// Every requirement id used in README and STEPS.md must have a scenario tag.
const idRe = /\b(?:SET|SHP|AUT|LOOP|VER|REV|GIT|GPT|CLI|INS|REL)-\d+a?\b/g;
for (const [f, text] of [['README.md', readme], [path.join('features', 'STEPS.md'), stepsMd]]) {
  for (const id of new Set(text.match(idRe) || [])) {
    if (!scenariosByReq.has(id)) fail(`${f}: uses requirement id ${id}, which has no scenario in features/`);
  }
}

if (process.argv.includes('--dump-steps')) {
  for (const t of [...stepTexts.keys()].sort()) console.log(t);
}

// ---- Trace: requirement -> scenarios -> Quint, printed with --trace ----
if (process.argv.includes('--trace')) {
  console.log('| Requirement | Scenarios | Quint |\n| --- | --- | --- |');
  for (const id of [...scenariosByReq.keys()].sort((a, b) => a.localeCompare(b, 'en', { numeric: true }))) {
    const models = [...(modelTagsByReq.get(id) || [])].sort().map((m) => `${m}.qnt`).join('; ');
    console.log(`| ${id} | ${scenariosByReq.get(id).join(', ')} | ${models} |`);
  }
}

console.log(`requirements ${scenariosByReq.size}, scenarios ${scenarioCount}, pickles ${pickleCount}, step patterns ${patterns.length}, distinct steps ${stepTexts.size}`);
if (errors.length) {
  console.log(`${errors.length} problem(s):`);
  for (const e of errors) console.log('  ' + e);
  process.exit(1);
}
console.log('spec check: ok');
