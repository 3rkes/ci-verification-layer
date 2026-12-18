'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');
const { confirmedShareBounds } = require('./index.cjs');

const toy = { confirmed: 20, excluded: 50, clueOnly: 10, unresolved: 20 };

test('allocationExtremes', () => {
  assert.deepEqual(confirmedShareBounds(toy), { lower: '20/100', upper: '50/100' });
  assert.deepEqual(confirmedShareBounds({ ...toy, clueOnly: 0, unresolved: 0 }),
    { lower: '20/70', upper: '20/70' });
  assert.deepEqual(confirmedShareBounds({ ...toy, confirmed: 0, excluded: 0 }),
    { lower: '0/30', upper: '30/30' });
});

test('requires complete nonnegative safe integer totals', () => {
  for (const input of [undefined, null, {}, Object.create(toy)]) {
    assert.equal(confirmedShareBounds(input), 'unknown');
  }
  for (const key of Object.keys(toy)) {
    const partial = { ...toy };
    delete partial[key];
    assert.equal(confirmedShareBounds(partial), 'unknown');
    for (const value of [-1, 0.5, '1', null, NaN, Infinity, Number.MAX_SAFE_INTEGER + 1]) {
      assert.equal(confirmedShareBounds({ ...toy, [key]: value }), 'unknown');
    }
  }
});

test('rejects zero and unsafe sums and preserves the largest safe denominator', () => {
  const zero = { confirmed: 0, excluded: 0, clueOnly: 0, unresolved: 0 };
  const max = Number.MAX_SAFE_INTEGER;
  assert.equal(confirmedShareBounds(zero), 'unknown');
  assert.equal(confirmedShareBounds({ ...zero, confirmed: max, unresolved: 1 }), 'unknown');
  assert.deepEqual(confirmedShareBounds({ ...zero, excluded: max - 1, unresolved: 1 }),
    { lower: `0/${max}`, upper: `1/${max}` });
});
