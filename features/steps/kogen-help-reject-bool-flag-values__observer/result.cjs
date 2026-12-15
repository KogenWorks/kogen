const { isDeepStrictEqual } = require('node:util');

module.exports = function observe(row, result) {
  const expected = { status: Number(row.exit), stderr: '', stdout: row.stdout + '\n' };
  const got = { status: result.status, stderr: result.stderr, stdout: result.stdout };
  if (row.format === 'usage') {
    got.stdout = /^([^\n]+\n)\nPurpose: [^\n]+\nArguments: [^\n]+\nOptions: [^\n]+\n/.exec(result.stdout)?.[1] ?? null;
  } else if (row.format === 'json') {
    expected.stdout = JSON.parse(row.stdout);
    try { got.stdout = JSON.parse(result.stdout); } catch (error) {
      got.stdout = { malformed: result.stdout, error: error.message };
    }
  }
  if (!result.error && isDeepStrictEqual(got, expected)) return [];
  return [{ command: `kogen ${row.arguments}`, got, expected, processError: result.error?.message }];
};
