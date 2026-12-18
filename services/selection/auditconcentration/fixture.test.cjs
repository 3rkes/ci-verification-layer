'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');
const { topKShare } = require('./index.cjs');

test('tiedCutoff', () => {
  for (const units of [[6, 3, 3, 0], [3, 0, 6, 3], [0, 3, 3, 6]]) {
    assert.deepEqual(topKShare(Object.freeze(units), 2), {
      numerator: 9, denominator: 12, tieCount: 2,
    });
  }
});

test('counts the entire boundary group even at either end', () => {
  const units = [0, 10, 2, 10, 0];
  assert.deepEqual(topKShare(units, 1), { numerator: 10, denominator: 22, tieCount: 2 });
  assert.deepEqual(topKShare(units, 5), { numerator: 22, denominator: 22, tieCount: 2 });
});

test('withholds empty, zero, incomplete and invalid cohorts', () => {
  for (const units of [null, [], [0, 0], [4, , 2], [4, null], [4, undefined],
    [4, '2'], [4, -1], [4, 0.5], [4, NaN], [4, Infinity]]) {
    assert.equal(topKShare(units, 1), null);
  }
});

test('withholds unsafe entries and totals', () => {
  const max = Number.MAX_SAFE_INTEGER;
  assert.equal(topKShare([max + 1], 1), null);
  assert.equal(topKShare([max, 1], 1), null);
  assert.deepEqual(topKShare([max - 1, 1], 1), {
    numerator: max - 1, denominator: max, tieCount: 1,
  });
});

test('withholds invalid k', () => {
  for (const k of [0, -1, 1.5, 3, '1', NaN, undefined]) {
    assert.equal(topKShare([2, 1], k), null);
  }
});
