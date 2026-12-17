const assert = require('node:assert/strict');
const { test } = require('node:test');

// Synthetic acceptance control for selfserveaccount's RatString minute output.
function nanoseconds(minutes) {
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
