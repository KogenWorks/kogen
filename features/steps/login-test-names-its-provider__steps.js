'use strict';
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const { spawnSync } = require('node:child_process');
const { Given, When, Then } = require('@cucumber/cucumber');

const ROOT = path.resolve(__dirname, '../..');

function stripGoComments(src) {
  let out = '';
  let i = 0;
  while (i < src.length) {
    const ch = src[i];
    const next = src[i + 1];
    if (ch === '"') {
      out += ch;
      i++;
      while (i < src.length) {
        out += src[i];
        if (src[i] === '\\' && i + 1 < src.length) {
          i++;
          out += src[i];
          i++;
          continue;
        }
        if (src[i] === '"') {
          i++;
          break;
        }
        i++;
      }
      continue;
    }
    if (ch === '`') {
      out += ch;
      i++;
      while (i < src.length) {
        out += src[i];
        if (src[i] === '`') {
          i++;
          break;
        }
        i++;
      }
      continue;
    }
    if (ch === '\'') {
      out += ch;
      i++;
      while (i < src.length) {
        out += src[i];
        if (src[i] === '\\' && i + 1 < src.length) {
          i++;
          out += src[i];
          i++;
          continue;
        }
        if (src[i] === '\'') {
          i++;
          break;
        }
        i++;
      }
      continue;
    }
    if (ch === '/' && next === '/') {
      i += 2;
      while (i < src.length && src[i] !== '\n') i++;
      continue;
    }
    if (ch === '/' && next === '*') {
      i += 2;
      while (i < src.length && !(src[i] === '*' && src[i + 1] === '/')) {
        if (src[i] === '\n') out += '\n';
        i++;
      }
      i += 2;
      continue;
    }
    out += ch;
    i++;
  }
  return out;
}

function findBalanced(src, openIdx, openChar, closeChar) {
  let depth = 0;
  let i = openIdx;
  while (i < src.length) {
    const ch = src[i];
    if (ch === '"') {
      i++;
      while (i < src.length) {
        if (src[i] === '\\') { i += 2; continue; }
        if (src[i] === '"') { i++; break; }
        i++;
      }
      continue;
    }
    if (ch === '`') {
      i++;
      while (i < src.length && src[i] !== '`') i++;
      i++;
      continue;
    }
    if (ch === '\'') {
      i++;
      while (i < src.length) {
        if (src[i] === '\\') { i += 2; continue; }
        if (src[i] === '\'') { i++; break; }
        i++;
      }
      continue;
    }
    if (ch === openChar) depth++;
    else if (ch === closeChar) {
      depth--;
      if (depth === 0) return i;
    }
    i++;
  }
  return -1;
}

function splitTopLevel(src, sep) {
  const parts = [];
  let start = 0;
  let paren = 0;
  let brace = 0;
  let bracket = 0;
  let i = 0;
  while (i < src.length) {
    const ch = src[i];
    if (ch === '"') {
      i++;
      while (i < src.length) {
        if (src[i] === '\\') { i += 2; continue; }
        if (src[i] === '"') { i++; break; }
        i++;
      }
      continue;
    }
    if (ch === '`') {
      i++;
      while (i < src.length && src[i] !== '`') i++;
      i++;
      continue;
    }
    if (ch === '\'') {
      i++;
      while (i < src.length) {
        if (src[i] === '\\') { i += 2; continue; }
        if (src[i] === '\'') { i++; break; }
        i++;
      }
      continue;
    }
    if (ch === '(') paren++;
    else if (ch === ')') paren--;
    else if (ch === '{') brace++;
    else if (ch === '}') brace--;
    else if (ch === '[') bracket++;
    else if (ch === ']') bracket--;
    else if (ch === sep && paren === 0 && brace === 0 && bracket === 0) {
      parts.push(src.slice(start, i).trim());
      start = i + 1;
    }
    i++;
  }
  const tail = src.slice(start).trim();
  if (tail.length > 0) parts.push(tail);
  return parts;
}

function unquoteGoString(expr) {
  const s = expr.trim();
  if (s.startsWith('"') && s.endsWith('"') && s.length >= 2) {
    try {
      return { ok: true, value: JSON.parse(s) };
    } catch {
      return { ok: false, value: '' };
    }
  }
  if (s.startsWith('`') && s.endsWith('`') && s.length >= 2) {
    return { ok: true, value: s.slice(1, -1) };
  }
  return { ok: false, value: '' };
}

function extractFunctionBody(code, funcName) {
  const re = new RegExp(`\\bfunc\\s+${funcName}\\s*\\(`, 'g');
  const m = re.exec(code);
  if (!m) return null;
  const openParen = code.indexOf('(', m.index);
  const closeParen = findBalanced(code, openParen, '(', ')');
  if (closeParen < 0) return null;
  const openBrace = code.indexOf('{', closeParen);
  if (openBrace < 0) return null;
  const closeBrace = findBalanced(code, openBrace, '{', '}');
  if (closeBrace < 0) return null;
  return code.slice(openBrace + 1, closeBrace);
}

function findRequireLoginCalls(code) {
  const calls = [];
  const re = /(?:\b[A-Za-z_]\w*\.)?RequireLogin\s*\(/g;
  let m;
  while ((m = re.exec(code)) !== null) {
    const before = code.slice(Math.max(0, m.index - 8), m.index);
    if (/\bfunc\s+$/.test(before)) continue;
    const openParen = code.indexOf('(', m.index);
    const closeParen = findBalanced(code, openParen, '(', ')');
    if (closeParen < 0) continue;
    const line = code.slice(0, m.index).split('\n').length;
    const argsStr = code.slice(openParen + 1, closeParen);
    const args = splitTopLevel(argsStr, ',');
    calls.push({
      line,
      callText: code.slice(m.index, closeParen + 1),
      rolesExpr: args.length >= 2 ? args[1].trim() : '',
    });
  }
  return calls;
}

function parseRoleLiteral(elem) {
  const trimmed = elem.trim().replace(/^(?:[A-Za-z_]\w*\.)?Role\s*/, '');
  if (!trimmed.startsWith('{') || !trimmed.endsWith('}')) {
    return { provider: null, hasProvider: false, raw: elem.trim() };
  }
  const inner = trimmed.slice(1, -1).trim();
  if (inner === '') {
    return { provider: '', hasProvider: false, raw: elem.trim() };
  }
  const fields = splitTopLevel(inner, ',');
  const hasKeyed = fields.some(f => /^[A-Za-z_]\w*\s*:/.test(f));
  if (hasKeyed) {
    for (const f of fields) {
      const km = /^([A-Za-z_]\w*)\s*:([\s\S]*)$/.exec(f);
      if (km && km[1] === 'Provider') {
        const val = km[2].trim();
        const uq = unquoteGoString(val);
        if (uq.ok) {
          return { provider: uq.value, hasProvider: uq.value.length > 0, raw: elem.trim() };
        }
        return { provider: val, hasProvider: val.length > 0, raw: elem.trim() };
      }
    }
    return { provider: '', hasProvider: false, raw: elem.trim() };
  }
  const first = fields[0].trim();
  const uq = unquoteGoString(first);
  if (uq.ok) {
    return { provider: uq.value, hasProvider: uq.value.length > 0, raw: elem.trim() };
  }
  return { provider: first, hasProvider: first.length > 0, raw: elem.trim() };
}

function parseRolesArg(rolesExpr) {
  const s = rolesExpr.trim();
  if (s === 'nil') return { roles: [] };
  const sliceMatch = /^\[\s*\]\s*(?:[A-Za-z_]\w*\.)?Role\s*\{([\s\S]*)\}$/.exec(s);
  if (sliceMatch) {
    const inner = sliceMatch[1].trim();
    if (inner === '') return { roles: [] };
    const elems = splitTopLevel(inner, ',');
    return { roles: elems.map(parseRoleLiteral) };
  }
  const fnMatch = /^[A-Za-z_]\w*\s*\(([\s\S]*)\)$/.exec(s);
  if (fnMatch) {
    const args = splitTopLevel(fnMatch[1], ',');
    if (args.length === 1) {
      const uq = unquoteGoString(args[0]);
      if (uq.ok) {
        return { roles: [{ provider: uq.value, hasProvider: uq.value.length > 0, raw: s }] };
      }
    }
  }
  return { roles: [], unparsed: s };
}

Given('login-test-names-its-provider: the repository checkout', function () {
  this.root = ROOT;
});

When('login-test-names-its-provider: I run {string} in package {string}', { timeout: 110000 }, function (testName, pkg) {
  this.testName = testName;
  this.testPkg = pkg;
  this.testCmd = `go test -v -count=1 -run ^${testName}$ ${pkg}`;
  this.testRun = spawnSync('go', ['test', '-v', '-count=1', '-run', `^${testName}$`, pkg], {
    cwd: path.join(this.root, 'cli'),
    encoding: 'utf8',
    timeout: 100000,
  });
});

Then('login-test-names-its-provider: the named Go test passes', function () {
  const out = (this.testRun.stdout || '') + (this.testRun.stderr || '');
  assert.equal(
    this.testRun.status,
    0,
    `${this.testName} failed under \`${this.testCmd}\` in cli/ (exit ${this.testRun.status}):\n${out}`
  );
  assert.ok(
    !out.includes('[no tests to run]'),
    `${this.testName} ran zero times under \`${this.testCmd}\` in cli/:\n${out}`
  );
  assert.ok(
    !out.includes(`--- SKIP: ${this.testName} (`),
    `${this.testName} was skipped under \`${this.testCmd}\` in cli/:\n${out}`
  );
  assert.ok(
    out.includes(`--- PASS: ${this.testName} (`),
    `${this.testName} did not report PASS (absent, skipped or ran zero times) under \`${this.testCmd}\` in cli/:\n${out}`
  );
});

Then('login-test-names-its-provider: {string} in {string} calls RequireLogin naming {string}', function (funcName, relPath, wantProvider) {
  const fullPath = path.join(this.root, relPath);
  const src = fs.readFileSync(fullPath, 'utf8');
  const code = stripGoComments(src);
  const body = extractFunctionBody(code, funcName);
  const testOut = this.testRun ? ((this.testRun.stdout || '') + (this.testRun.stderr || '')) : '';
  const suffix = testOut ? `\ngo test output:\n${testOut}` : '';
  assert.ok(body !== null, `function ${funcName} not found in ${relPath}${suffix}`);
  const calls = findRequireLoginCalls(body);
  assert.ok(calls.length > 0, `${funcName} in ${relPath} does not call RequireLogin${suffix}`);
  const matched = calls.some(call => {
    const parsed = parseRolesArg(call.rolesExpr);
    return parsed.roles.some(r => r.provider === wantProvider);
  });
  assert.ok(
    matched,
    `${funcName} in ${relPath} does not call RequireLogin with provider ${JSON.stringify(wantProvider)}; found: ${calls.map(c => c.callText).join('; ')}${suffix}`
  );
});

When('login-test-names-its-provider: I inspect all Go test files under {string}', function (relDir) {
  const dir = path.join(this.root, relDir);
  const files = fs.readdirSync(dir).filter(f => f.endsWith('_test.go')).sort();
  assert.ok(files.length > 0, `no *_test.go files found in ${relDir}`);
  this.inspectedDir = relDir;
  this.requireLoginCalls = [];
  for (const file of files) {
    const relPath = path.join(relDir, file);
    const code = stripGoComments(fs.readFileSync(path.join(dir, file), 'utf8'));
    for (const call of findRequireLoginCalls(code)) {
      this.requireLoginCalls.push({
        file: relPath,
        line: call.line,
        callText: call.callText,
        parsed: parseRolesArg(call.rolesExpr),
      });
    }
  }
});

Then('login-test-names-its-provider: no RequireLogin call passes a role without a provider name', function () {
  assert.ok(
    this.requireLoginCalls.length > 0,
    `expected at least one RequireLogin call under ${this.inspectedDir}, found none`
  );
  const violations = [];
  for (const call of this.requireLoginCalls) {
    if (call.parsed.unparsed) {
      violations.push(`${call.file}:${call.line}: unparsed roles argument in ${call.callText}`);
      continue;
    }
    for (const role of call.parsed.roles) {
      if (!role.hasProvider) {
        violations.push(`${call.file}:${call.line}: role ${role.raw} has no provider name in ${call.callText}`);
      }
    }
  }
  assert.deepEqual(
    violations,
    [],
    `RequireLogin calls with a role missing a provider name:\n${violations.join('\n')}`
  );
});
