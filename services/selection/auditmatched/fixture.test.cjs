'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');
const { auditMatched } = require('./index.cjs');

test('unevenMix', () => {
  const result = auditMatched(
    [
      { stratum: 'small', cost: 2 },
      { stratum: 'small', cost: 4 },
      { stratum: 'large', cost: 100 },
      { stratum: 'partial', cost: 3 },
      { stratum: 'partial' },
      { stratum: 'zero', cost: 0 },
    ],
    [
      { stratum: 'small', cost: 5 },
      { stratum: 'partial', cost: 1 },
      { stratum: 'zero', cost: 2 },
    ]
  );
  assert.deepEqual(result, {
    differences: new Map([['small', -2], ['partial', null], ['zero', -2]]),
    unmatched: { first: 1, second: 0 },
  });
});

test('counts every observation in second-only strata', () => {
  assert.deepEqual(auditMatched([], [
    { stratum: 'large', cost: 1 },
    { stratum: 'large', cost: 2 },
  ]), { differences: new Map(), unmatched: { first: 0, second: 2 } });
});

test('withholds incomplete second means and preserves measured ties', () => {
  const result = auditMatched(
    [{ stratum: 'a', cost: 1 }, { stratum: 'b', cost: 0 }],
    [{ stratum: 'a', cost: null }, { stratum: 'b', cost: 0 }]
  );
  assert.deepEqual(result.differences, new Map([['a', null], ['b', 0]]));
});
