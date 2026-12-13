const { isDeepStrictEqual } = require('node:util');

// The caller supplies one already normalized miss.v1 occurrence.
function compareReceipt(miss, receipt) {
  if (miss.version !== 'miss.v1') throw new Error('Expected normalized miss.v1');
  const { version, attribution, flaky_classification, ...evidence } = miss;
  const expected = { version: 'receipt.v1', ...evidence };
  return isDeepStrictEqual(expected, receipt) ? 'match' : 'conflict';
}

module.exports = { compareReceipt };
