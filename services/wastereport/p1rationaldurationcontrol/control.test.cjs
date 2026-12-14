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
