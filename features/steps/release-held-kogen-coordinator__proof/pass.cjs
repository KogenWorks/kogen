module.exports = function observe(r, expected) {
  const lines = (r.stdout || '').split('\n').map(s => s.trim())
  return r.status === 0 && ['TestModelsChecks', expected.precedence, expected.refused].every(name =>
    lines.some(line => line.startsWith('--- PASS: ' + name + ' (')))
}
