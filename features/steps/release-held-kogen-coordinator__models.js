const { Then } = require('@cucumber/cucumber')
const fs = require('node:fs')
const path = require('node:path')
const { spawnSync } = require('node:child_process')

Then('release-held-kogen-coordinator: the focused regression passes with the approved fixture', function (table) {
  const expected = table.rowsHash()
  const tmp = fs.mkdtempSync(path.join(require('node:os').tmpdir(), 'models-'))
  const problems = []
  try {
    const mod = fs.readFileSync('cli/go.mod', 'utf8')
    const pin = 'github.com/KogenAI/kogen-coordinator ' + expected.main
    if (!mod.includes(pin)) throw Error('got unexpected cli/go.mod, want ' + pin)
    const file = path.join(tmp, 'check.mod')
    fs.writeFileSync(file, mod.replace(expected.main, expected.candidate))
    fs.writeFileSync(path.join(tmp, 'check.sum'), fs.readFileSync('cli/go.sum', 'utf8') +
      `github.com/KogenAI/kogen-coordinator ${expected.candidate} h1:t6nD4uWVfLeEPdzLuXdMSzGrmpJ5meHWsKiViWXxrp4=\ngithub.com/KogenAI/kogen-coordinator ${expected.candidate}/go.mod h1:SR9BBvnCfFrNHnL7J3D9lCicIubivffh21/q/4TXIFk=\n`)
    for (const [version, flags] of [[expected.main, []], [expected.candidate, ['-mod=mod', '-modfile=' + file]]]) {
      const args = ['test', './readiness', '-run', '^TestModelsChecks$', '-count=1', '-v', ...flags]
      const r = spawnSync('go', args, {cwd: 'cli', encoding: 'utf8', env: {...process.env, GOPROXY:'off', GOSUMDB:'off', GOWORK:'off'}})
      const observe = require('./release-held-kogen-coordinator__proof/pass.cjs')
      if (!observe(r, expected)) problems.push(`${version} go ${args.join(' ')} got ${r.error || r.status}; want TestModelsChecks including ${expected.precedence} and ${expected.refused} PASS (failed, absent, skipped or zero runs do not count)\n${r.stdout}${r.stderr}`)
    }
    const source = fs.readFileSync('cli/readiness/readiness_test.go', 'utf8')
    const part = source.split('the host-local models file wins per role')[1].split('t.Run(')[0]
    const refused = source.split('a refused models file is a fail line naming the file')[1].split('t.Run(')[0]
    const local = part.split('project.LocalModelsPath')[1]?.match(/build:\s*\{provider:\s*([^, ]+)/)?.[1]
    const want = expected.detail.replace('@local', local)
    const fixes = expected.fixes.replace('@local', local)
    if (!local || local === expected.team || !part.includes(want) || !part.includes('"' + fixes + '"') || !/if\s+c\s*!=\s*want\s*\{\s*t\.Fatal/.test(part))
      problems.push(`./readiness ${expected.precedence} got ${part}, want distinct local Build and full comparison with ${want}; ${fixes}`)
    if (!refused.includes(expected.invalid) || !['c.Status != "fail"', 'strings.HasPrefix(c.Detail, project.LocalModelsPath+": line 2: ")', 'c.Fix != "edit "+project.LocalModelsPath', 't.Fatalf'].every(text => refused.includes(text)))
      problems.push(`./readiness ${expected.refused} got ${refused}, want invalid provider failure, line and edit fix assertions`)
  } finally {
    fs.rmSync(tmp, {recursive:true, force:true})
  }
  require('node:assert/strict').equal(problems.length, 0, problems.join('\n'))
})
