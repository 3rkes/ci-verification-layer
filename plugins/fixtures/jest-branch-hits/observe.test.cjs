'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');
const { observe } = require('./observe.cjs');

test('branch arm attribution', async (t) => {
  const sample = (counts) => ({ scope: 'isolated', complete: true, b: { 7: counts } });
  const read = (input) => observe(input, '7', 2);
  const unknown = { status: 'unknown' };

  for (const [name, counts, arms] of [
    ['first arm', [1, 0], [0]],
    ['second arm', [0, 1], [1]],
    ['all zero', [0, 0], []],
    ['repeated hits', [4, 2], [0, 1]],
  ]) {
    await t.test(name, () => {
      assert.deepEqual(read(sample(counts)), { status: 'measured', arms });
    });
  }

  await t.test('missing branch', () => {
    assert.deepEqual(read({ ...sample([0, 0]), b: { 8: [0, 0] } }), unknown);
  });

  await t.test('wrong arm count', () => {
    for (const counts of [[], [0], [0, 0, 0]]) {
      assert.deepEqual(read(sample(counts)), unknown);
    }
  });

  await t.test('malformed counters', () => {
    for (const bad of [-1, 0.5, NaN, Infinity, 2 ** 53, '0', null, false]) {
      assert.deepEqual(read(sample([1, bad])), unknown);
    }
    assert.deepEqual(read(sample([, 0])), unknown);
    assert.deepEqual(read(sample(0)), unknown);
  });

  await t.test('incomplete or aggregate input', () => {
    const zeros = sample([0, 0]);
    assert.deepEqual(read({ ...zeros, complete: false }), unknown);
    assert.deepEqual(read({ scope: 'isolated', b: zeros.b }), unknown);
    assert.deepEqual(read({ ...zeros, scope: 'aggregate' }), unknown);
    assert.deepEqual(read({ ...sample([1, 0]), scope: 'aggregate' }), unknown);
    assert.deepEqual(read({ complete: true, b: zeros.b }), unknown);
  });
});
