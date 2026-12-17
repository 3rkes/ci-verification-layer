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

const verified = [
  { ms: 300, attempt: 'retry' },
  { ms: 900, attempt: 'first' },
  { ms: 125, attempt: 'retry' }
];

test('unattributed 0 ms preserves exact 425 ms and lower bound in either order', () => {
  const rows = [...verified, { ms: 0, attempt: null }];
  for (const order of [rows, rows.toReversed()]) {
    check(order, { exact_ms: 425, lower_ms: 425 });
    assert.throws(() => check(order, { exact_ms: null, lower_ms: 425 }), /exact observed retry subtotal/);
    assert.throws(() => check(order, { exact_ms: 425, lower_ms: 300 }), /known retry lower bound/);
  }
});

test('unattributed 1 ms preserves the 425 ms lower bound but rules out exactness in either order', () => {
  const rows = [...verified, { ms: 1, attempt: null }];
  for (const order of [rows, rows.toReversed()]) {
    check(order, { exact_ms: null, lower_ms: 425 });
    // Assigning the millisecond to a first attempt or a retry gives two possible totals.
    for (const exact_ms of [425, 426]) {
      assert.throws(() => check(order, { exact_ms, lower_ms: 425 }), /exact observed retry subtotal/);
    }
    assert.throws(() => check(order, { exact_ms: null, lower_ms: 426 }), /known retry lower bound/);
  }
});

const limit = 2n ** 53n - 1n;
const largeRetry = { ms: Number(limit - 2n), attempt: 'retry' };
const unknown = { ms: 1, attempt: null };

test('synthetic retry sum at the safe limit excludes a large first attempt even with unknown attribution', () => {
  const rows = [
    largeRetry,
    { ms: Number(limit), attempt: 'first' },
    { ms: 2, attempt: 'retry' }
  ];
  const total = BigInt(largeRetry.ms) + 2n;
  assert.equal(total, limit);
  const lower_ms = Number(total);
  check(rows, { exact_ms: lower_ms, lower_ms });
  check([...rows, unknown], { exact_ms: null, lower_ms });
});

for (const extra of [1n, 2n]) {
  test(`synthetic retry sum ${extra} ms above the safe limit rejects numeric reports even with unknown attribution`, () => {
    const smallRetry = { ms: Number(2n + extra), attempt: 'retry' };
    const rows = [largeRetry, smallRetry];
    for (const row of rows) assert.ok(Number.isSafeInteger(row.ms));
    const total = BigInt(largeRetry.ms) + BigInt(smallRetry.ms);
    assert.equal(total, limit + extra);
    // Both unsafe totals convert to the same Number, rounding the second down.
    const lower_ms = Number(total);
    assert.throws(() => check(rows, { exact_ms: lower_ms, lower_ms }), assert.AssertionError);
    assert.throws(() => check([unknown, ...rows], { exact_ms: null, lower_ms }), assert.AssertionError);
  });
}
