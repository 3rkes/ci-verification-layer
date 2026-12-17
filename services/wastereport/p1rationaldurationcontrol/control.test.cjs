const assert = require('node:assert/strict');
const { test } = require('node:test');

// Synthetic acceptance control for selfserveaccount's RatString minute output.
function nanoseconds(minutes) {
  if (typeof minutes !== 'string') throw new Error('invalid minute rational');
  const parts = /^([0-9]+)(?:\/([0-9]+))?$/.exec(minutes);
  if (!parts || parts[0] !== minutes) throw new Error('invalid minute rational');
  const denominator = BigInt(parts[2] ?? '1');
  if (denominator === 0n) throw new Error('invalid denominator');
  const scaled = BigInt(parts[1]) * 60_000_000n;
  if (scaled % denominator !== 0n) throw new Error('below source precision');
  const wholeMicroseconds = scaled / denominator;
  return wholeMicroseconds * 1_000n;
}

test('synthetic accounting subtotal of 570 seconds', () => {
  assert.equal(nanoseconds('19/2'), 570_000_000_000n);
});

test('synthetic single source tick', () => {
  assert.equal(nanoseconds('1/60000000'), 1_000n);
});

test('synthetic half tick refuses rounding', () => {
  assert.throws(() => nanoseconds('1/120000000'), /below source precision/);
});

test('synthetic measured zero', () => {
  assert.equal(nanoseconds('0'), 0n);
});

test('synthetic zero numerator cannot mask an invalid denominator', () => {
  assert.throws(() => nanoseconds('0/0'), /invalid denominator/);
});

test('synthetic adjacent large minute numerators stay one tick apart', () => {
  const lower = nanoseconds('9007199254740992/60000000');
  const upper = nanoseconds('9007199254740993/60000000');
  assert.equal(lower, 9_007_199_254_740_992_000n);
  assert.equal(upper, 9_007_199_254_740_993_000n);
  assert.equal(upper - lower, 1_000n);
});

test('synthetic unreduced large rational preserves the exact duration', () => {
  const doubled = nanoseconds('18014398509481986/120000000');
  assert.equal(doubled, 9_007_199_254_740_993_000n);
  assert.equal(doubled, nanoseconds('9007199254740993/60000000'));
});

test('synthetic half tick between large adjacent ticks refuses rounding', () => {
  assert.throws(() => nanoseconds('18014398509481985/120000000'), /below source precision/);
});

for (const [factor, denominator] of [
  [3, 180_000_000],
  [7, 420_000_000],
  [11, 660_000_000],
  [13, 780_000_000],
]) {
  test(`synthetic factor ${factor} reduces to one tick or one minute exactly`, () => {
    assert.equal(nanoseconds(`${factor}/${denominator}`), 1_000n);
    assert.equal(nanoseconds(`${factor}/${factor}`), 60_000_000_000n);
  });

  test(`synthetic 1/${factor} tick refuses rounding`, () => {
    assert.throws(() => nanoseconds(`1/${denominator}`), /below source precision/);
  });
}

test('synthetic zero denominators fail for zero and positive numerators', () => {
  for (const minutes of ['0/00', '1/0', '3/0', '7/0', '11/0', '13/0']) {
    assert.throws(() => nanoseconds(minutes), /invalid denominator/, minutes);
  }
});

function measureRoster(roster, rows) {
  const remaining = new Set();
  for (const key of roster) {
    if (typeof key !== 'string' || !key.trim() || remaining.has(key)) {
      throw new Error('invalid expected roster');
    }
    remaining.add(key);
  }

  let timed = 0;
  let observedNs = 0n;
  let retryNs = 0n;
  let classified = true;

  for (const { key, minutes, kind } of rows) {
    if (!remaining.delete(key)) throw new Error('unexpected or duplicate job');
    if (minutes === null) continue;

    const duration = nanoseconds(minutes);
    timed++;
    observedNs += duration;
    if (kind === 'retry') retryNs += duration;
    else if (kind !== 'original') classified = false;
  }

  const complete = remaining.size === 0;
  return {
    coverage: complete ? { timed, total: roster.length } : null,
    observedNs,
    retryNs: complete && classified ? retryNs : null,
  };
}

test('non-string minute evidence cannot certify measured time', () => {
  const trap = { toString() { assert.fail('minute evidence was coerced'); } };
  for (const minutes of [0, 1, ['0'], [trap], {}, trap]) {
    const row = { key: 'a', minutes, kind: 'original' };
    assert.throws(() => measureRoster(['a'], [row]), /invalid minute rational/);
  }

  const rows = [
    { key: 'a', minutes: null },
    { key: 'b', minutes: '0', kind: 'original' },
    { key: 'c', minutes: '1/30', kind: 'retry' },
  ];
  assert.deepEqual(measureRoster(['a', 'b', 'c'], rows), {
    coverage: { timed: 2, total: 3 },
    observedNs: 2_000_000_000n,
    retryNs: 2_000_000_000n,
  });
});

test('expected roster must be unique before minute reconciliation', () => {
  const rows = [
    { key: 'a', minutes: '1/30', kind: 'retry' },
    { key: ' a ', minutes: null },
  ];
  const roster = ['a', ' a '];
  assert.deepEqual(measureRoster(roster, rows), {
    coverage: { timed: 1, total: 2 },
    observedNs: 2_000_000_000n,
    retryNs: 2_000_000_000n,
  });

  const error = { name: 'Error', message: 'invalid expected roster' };
  for (const key of [...roster, undefined, null, 0, '', ' \t ']) {
    const invalid = [...roster, key];
    assert.throws(() => measureRoster(invalid, rows), error);
    assert.throws(() => measureRoster([...invalid].reverse(), [...rows].reverse()), error);
    assert.throws(() => measureRoster(invalid, rows.slice(0, 1)), error);
    assert.throws(() => measureRoster(invalid, [...rows, rows[0]]), error);
  }
});

test('November measured roster conserves exact retry minutes', () => {
  const roster = ['a', 'b', 'c', 'd'];
  const original = { key: 'a', minutes: '61/60', kind: 'original' };
  const retry = { key: 'b', minutes: '1/30', kind: 'retry' };
  const untimed = [{ key: 'c', minutes: null }, { key: 'd', minutes: null }];
  const rows = [original, retry, ...untimed];
  const expected = {
    coverage: { timed: 2, total: 4 },
    observedNs: 63_000_000_000n,
    retryNs: 2_000_000_000n,
  };

  assert.deepEqual(measureRoster(roster, rows), expected);
  assert.deepEqual(measureRoster(roster, [...rows].reverse()), expected);
  assert.deepEqual(measureRoster(roster, rows.slice(0, -1)), {
    coverage: null, observedNs: expected.observedNs, retryNs: null,
  });
  for (const key of ['c', 'outside']) {
    const replacement = [original, retry, untimed[0], { key, minutes: null }];
    assert.throws(() => measureRoster(roster, replacement), /unexpected or duplicate job/);
  }

  const unclassified = { key: 'b', minutes: '1/30' };
  assert.deepEqual(measureRoster(roster, [original, unclassified, ...untimed]),
    { ...expected, retryNs: null });
  assert.deepEqual(measureRoster(roster, [original, { ...retry, kind: 'original' }, ...untimed]),
    { ...expected, retryNs: 0n });
});
