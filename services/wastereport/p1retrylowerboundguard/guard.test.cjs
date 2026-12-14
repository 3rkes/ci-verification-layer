const { test } = require('node:test');
const assert = require('node:assert/strict');
const { check } = require('./guard.cjs');

const mixed = [
  { ms: 750, attempt: 'retry' },
  { ms: 2500, attempt: 'first' },
  { ms: 1250, attempt: null }
];

test('synthetic mixed attribution accepts null exact and 750 ms lower bound', () => {
  check(mixed, { exact_ms: null, lower_ms: 750 });
});

test('synthetic mixed attribution rejects invented exact values and incorrect bounds', () => {
  for (const exact_ms of [750, 0, 'null', undefined]) {
    assert.throws(() => check(mixed, { exact_ms, lower_ms: 750 }), /exact observed retry subtotal/);
  }
  for (const lower_ms of [0, 2000, 3250]) {
    assert.throws(() => check(mixed, { exact_ms: null, lower_ms }), /known retry lower bound/);
  }
});

test('synthetic verified first attempts accept observed zero and reject null', () => {
  const first = mixed.map(({ ms }) => ({ ms, attempt: 'first' }));
  check(first, { exact_ms: 0, lower_ms: 0 });
  assert.throws(() => check(first, { exact_ms: null, lower_ms: 0 }), /exact observed retry subtotal/);
});
