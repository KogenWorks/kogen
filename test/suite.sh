#!/bin/sh
# The suite (REL-4): complete on a clean checkout or with KOGEN_SUITE_SCOPE=full, else only what uncommitted
# paths map to. Builds one archive, prepares dependencies, then runs the selected layers concurrently:
# go, spec, live-helper and acceptance. Needs Go, Node and git. The ex-app test fixture also uses Mix, Elixir and Erlang.
# Every selected layer must pass. KOGEN_ARCHIVE selects an already-built archive.
set -eu
cd "$(dirname "$0")/.."
archive=${KOGEN_ARCHIVE:-$(sh packaging/package.sh)}
[ -f "$archive" ] || { echo "suite: archive not found: $archive" >&2; exit 1; }
KOGEN_ARCHIVE=$(cd "$(dirname "$archive")" && pwd)/$(basename "$archive")
export KOGEN_ARCHIVE
echo "suite: archive $KOGEN_ARCHIVE"

# Reuse only an install made for these exact manifests. Incomplete installs have
# no stamp and are retried; separate dependency directories never share writes.
install_node_deps() (
  cd "$1"
  stamp=node_modules/.kogen-suite-manifests
  expected=$(shasum -a 256 package.json package-lock.json)
  if [ ! -f "$stamp" ] || [ "$(cat "$stamp")" != "$expected" ] || [ ! -x "node_modules/.bin/$2" ]; then
    npm ci --silent --no-audit --no-fund
    printf '%s\n' "$expected" > "$stamp"
  fi
)
install_node_deps spec quint
install_node_deps test/acceptance cucumber-js

# Node is already required by the suite. Separate process groups let Ctrl-C stop
# each layer and its children, while per-layer logs avoid interleaved diagnostics.
node <<'JS'
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { spawn, execFileSync } = require('node:child_process');
const root = process.cwd();
const logs = fs.mkdtempSync(path.join(os.tmpdir(), 'kogen-suite-'));
const layers = [
  ['go', path.join(root, 'cli'), 'go', ['test', '-race', '-count=1', '-timeout=40m', './...']],
  ['spec', path.join(root, 'spec'), 'sh', ['check.sh']],
  ['live-helper', root, 'sh', ['-c', 'sh test/live/check-verify.sh && sh test/live/check-journey.sh']],
  ['acceptance', path.join(root, 'test/acceptance'), 'npm', ['test']],
];
function changedFiles() {
  const git = args => execFileSync('git', args, { cwd: root, encoding: 'utf8', stdio: ['ignore', 'pipe', 'ignore'], maxBuffer: 16 * 1024 * 1024 });
  try {
    if (fs.realpathSync(git(['rev-parse', '--show-toplevel']).trim()) !== root) return [];
  } catch (error) {
    if (error.status !== 128) throw error;
    return [];
  }
  return git(['status', '--porcelain', '-z', '--untracked-files=all', '--no-renames']).split('\0').filter(Boolean)
    .map(entry => ({ added: entry[0] === '?' || entry[0] === 'A', file: entry.slice(3) }));
}
function goPackages() {
  const format = '{{.ImportPath}}\t{{.Dir}}\t{{join .Imports " "}}\t{{join .TestImports " "}} {{join .XTestImports " "}}';
  const cli = path.join(root, 'cli');
  return execFileSync('go', ['list', '-f', format, './...'], { cwd: cli, encoding: 'utf8' })
    .split('\n').filter(Boolean).map(line => {
      const [name, dir, imports, testImports] = line.split('\t');
      return { name, dir: path.relative(cli, dir), imports: imports.split(' '), testImports: testImports.split(' ') };
    });
}
function selectScope(changes) {
  const selected = new Set();
  const goDirs = new Set();
  let packages;
  const addGo = file => {
    packages ||= goPackages();
    const isGoFile = file.endsWith('.go');
    let dir = path.dirname(file);
    while (!isGoFile && dir !== '.' && !packages.some(p => p.dir === dir)) dir = path.dirname(dir);
    const changed = packages.find(p => p.dir === (dir === '.' ? '' : dir));
    if (!changed) return false;
    selected.add('go');
    goDirs.add(changed.dir);
    if (file.endsWith('_test.go') || file.split('/').includes('testdata')) return true;
    const affected = new Set([changed.name]);
    let size;
    do {
      size = affected.size;
      for (const p of packages) if (p.imports.some(name => affected.has(name))) affected.add(p.name);
    } while (affected.size !== size);
    for (const p of packages) {
      if (affected.has(p.name) || p.testImports.some(name => affected.has(name))) goDirs.add(p.dir);
      if (p.dir === '' && affected.has(p.name)) selected.add('acceptance');
    }
    return true;
  };
  const addRootTests = (...others) => {
    for (const name of ['go', ...others]) selected.add(name);
    goDirs.add('');
  };
  for (const { added, file } of changes) {
    if (file.startsWith('.kogen/intents/') || (added && file.startsWith('features/'))) continue;
    if (file.startsWith('features/')) addRootTests();
    else if (file.startsWith('spec/features/')) addRootTests('spec', 'acceptance');
    else if (file.startsWith('spec/')) addRootTests('spec');
    else if (file.startsWith('docs/') || file.startsWith('test/acceptance/')) addRootTests('acceptance');
    else if (file.startsWith('test/live/')) addRootTests('live-helper');
    else if (!file.startsWith('cli/') || /^cli\/(go\.(mod|sum)$|third_party\/)/.test(file) || !addGo(file.slice(4))) {
      return { full: `${file} maps to every layer` };
    }
  }
  return { selected, goPatterns: [...goDirs].sort().map(dir => dir ? `./${dir}` : '.') };
}
function scopedLayers() {
  const requested = process.env.KOGEN_SUITE_SCOPE || '';
  if (requested !== '' && requested !== 'full') throw new Error(`suite: KOGEN_SUITE_SCOPE must be full or unset, got ${requested}`);
  const changes = requested ? [] : changedFiles();
  const scope = requested ? { full: 'KOGEN_SUITE_SCOPE=full' }
    : changes.length === 0 ? { full: 'no uncommitted paths' } : selectScope(changes);
  if (scope.full) {
    console.log(`suite: scope full: ${scope.full}`);
    return layers;
  }
  const chosen = layers.filter(([name]) => scope.selected.has(name)).map(([name, cwd, executable, args]) =>
    [name, cwd, executable, name === 'go' ? [...args.slice(0, -1), ...scope.goPatterns] : args]);
  const names = chosen.map(([name]) => name === 'go' ? `go ${scope.goPatterns.join(' ')}` : name);
  console.log(`suite: scope changed paths: ${names.join(', ') || 'no layer is mapped'}`);
  return chosen;
}
const groups = new Set();
let interrupted = 0;
let stopping;
function signalAll(signal) {
  for (const pid of groups) {
    try { process.kill(-pid, signal); } catch (error) {
      if (error.code !== 'ESRCH') throw error;
    }
  }
}
function includeDetachedChildren() {
  const rows = execFileSync('ps', ['-axo', 'pid=,ppid=,pgid='], { encoding: 'utf8', maxBuffer: 16 * 1024 * 1024 })
    .trim().split('\n').map(line => line.trim().split(/\s+/).map(Number));
  const descendants = new Set(groups);
  let previous;
  do {
    previous = descendants.size;
    for (const [pid, ppid] of rows) if (descendants.has(ppid)) descendants.add(pid);
  } while (descendants.size !== previous);
  for (const [pid, , pgid] of rows) if (descendants.has(pid)) groups.add(pgid);
}
for (const [signal, status] of [['SIGINT', 130], ['SIGTERM', 143], ['SIGHUP', 129]]) {
  process.on(signal, () => {
    if (interrupted) return;
    interrupted = status;
    // Acceptance commands can detach their own process groups. Capture only this
    // suite's descendants before signalling; never kill unrelated host processes.
    includeDetachedChildren();
    signalAll(signal);
    const deadline = Date.now() + 5000;
    stopping = new Promise(resolve => {
      const timer = setInterval(() => {
        const alive = [...groups].some(pid => {
          try { process.kill(-pid, 0); return true; } catch (error) {
            if (error.code !== 'ESRCH') throw error;
            return false;
          }
        });
        if (!alive || Date.now() >= deadline) {
          if (alive) signalAll('SIGKILL');
          clearInterval(timer);
          resolve();
        }
      }, 50);
    });
  });
}
async function run([name, cwd, executable, args]) {
  const started = Date.now();
  const log = path.join(logs, `${name}.log`);
  const fd = fs.openSync(log, 'w');
  const child = spawn(executable, args, { cwd, detached: true, stdio: ['ignore', fd, fd] });
  fs.closeSync(fd);
  if (child.pid) groups.add(child.pid);
  const status = await new Promise(resolve => {
    child.once('error', error => {
      fs.appendFileSync(log, `${error.message}\n`);
      resolve(1);
    });
    child.once('close', code => resolve(code === null ? 1 : code));
  });
  if (!interrupted) groups.delete(child.pid);
  console.log(`suite: ${name} ${status === 0 ? 'passed' : 'FAILED'} (${((Date.now() - started) / 1000).toFixed(1)}s)`);
  process.stdout.write(fs.readFileSync(log));
  return status;
}
Promise.all(scopedLayers().map(run)).then(async statuses => {
  if (stopping) await stopping;
  fs.rmSync(logs, { recursive: true, force: true });
  process.exitCode = interrupted || (statuses.some(status => status !== 0) ? 1 : 0);
  if (process.exitCode === 0) console.log('suite: all passed');
}).catch(error => {
  signalAll('SIGKILL');
  console.error(error);
  console.error(`suite: logs retained in ${logs}`);
  process.exitCode = 1;
});
JS
