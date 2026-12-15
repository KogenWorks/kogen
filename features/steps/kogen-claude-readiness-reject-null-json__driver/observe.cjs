'use strict';
const assert = require('node:assert/strict');

module.exports = function observe(actual, expected) {
  assert.equal(actual, expected, `models report: got ${JSON.stringify(actual)}, want ${JSON.stringify(expected)}`);
};
