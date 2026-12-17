import assert from 'node:assert/strict';
import test from 'node:test';
import { partial, receipt } from './receipt.mjs';

const month = { start: '2026-04-01T00:00:00Z', end: '2026-05-01T00:00:00Z' };
const full = {
  verified: { ...month },
  durations: [8, 12, 30, 10],
  control: { interval: { ...month }, seconds: 60 }
};

test('matching seven-day subtotal preserves both scopes and withholds the monthly total', () => {
  const result = receipt(partial);
  assert.deepEqual(result.requested, month);
  assert.equal(Date.parse(month.end) - Date.parse(month.start), 30 * 86400000);
  assert.deepEqual(result.verified, { start: '2026-04-08T00:00:00Z', end: '2026-04-15T00:00:00Z' });
  assert.equal(result.verifiedSeconds, 42);
  assert.equal(result.controlMatches, true);
  assert.equal(result.completion, 'withheld');
  assert.equal(result.requestedSeconds, null);
});

test('exact verified and control bounds permit the reconciled monthly total', () => {
  const result = receipt(full);
  assert.deepEqual(result.verified, result.requested);
  assert.equal(result.controlMatches, true);
  assert.equal(result.completion, 'complete');
  assert.equal(result.requestedSeconds, 60);
});

for (const [name, control] of [
  ['equal subtotal from a different control scope', { interval: partial.verified, seconds: 60 }],
  ['unequal subtotal from the same control scope', { interval: month, seconds: 59 }]
]) {
  test(`${name} withholds completion even with full verified coverage`, () => {
    const result = receipt({ ...full, control });
    assert.equal(result.controlMatches, false);
    assert.equal(result.completion, 'withheld');
    assert.equal(result.requestedSeconds, null);
  });
}

for (const [name, interval] of [
  ['missing UTC designation', { ...month, start: '2026-04-02T00:00:00' }],
  ['impossible calendar date', { ...month, start: '2026-04-31T00:00:00Z' }],
  ['start before request', { ...month, start: '2026-03-31T23:59:59Z' }],
  ['end after request', { ...month, end: '2026-05-01T00:00:01Z' }],
  ['reversed bounds', { start: month.end, end: month.start }],
  ['empty interval', { start: month.start, end: month.start }]
]) {
  test(`rejects ${name} in either verified or control evidence`, () => {
    assert.throws(() => receipt({ ...full, verified: interval }), RangeError);
    assert.throws(() => receipt({ ...full, control: { ...full.control, interval } }), RangeError);
  });
}

test('the receipt projects only the verified time bounds, not fixture metadata', () => {
  const verified = { ...month, note: 'fixture sentinel' };
  const control = { interval: verified, seconds: 60 };
  const result = receipt({ ...full, verified, control });
  assert.deepEqual(result.verified, month);
  assert.deepEqual(result.control.interval, month);
  assert.equal(JSON.stringify(result).includes('fixture sentinel'), false);
});

const max = Number.MAX_SAFE_INTEGER;

function fullReceipt(durations, seconds) {
  return receipt({ ...full, durations, control: { ...full.control, seconds } });
}

for (const [name, durations, seconds] of [
  ['verified zero', [0], 0],
  ['maximum safe seconds plus zero', [max, 0], max]
]) {
  test(`${name} completes with matching control evidence`, () => {
    const result = fullReceipt(durations, seconds);
    assert.equal(result.verifiedSeconds, seconds);
    assert.equal(result.control.seconds, seconds);
    assert.equal(result.controlMatches, true);
    assert.equal(result.completion, 'complete');
    assert.equal(result.requestedSeconds, seconds);
  });
}

test('a one-second mismatch at the safe limit keeps requested seconds unknown', () => {
  const result = fullReceipt([max, 0], max - 1);
  assert.equal(result.verifiedSeconds, max);
  assert.equal(result.control.seconds, max - 1);
  assert.equal(result.controlMatches, false);
  assert.equal(result.completion, 'withheld');
  assert.equal(result.requestedSeconds, null);
});

test('rejects overflow from individually safe durations in either order', () => {
  assert.throws(() => fullReceipt([max, 1], max), RangeError);
  assert.throws(() => fullReceipt([1, max], max), RangeError);
});

for (const [name, value, durations] of [
  ['negative', -1, [1, -1]],
  ['fractional', 0.5, [0.5, 0.5]],
  ['unsafe', max + 1, [max + 1]],
  ['string', '0', ['0']]
]) {
  test(`rejects ${name} seconds in either durations or control evidence`, () => {
    assert.throws(() => fullReceipt(durations, 0), RangeError);
    assert.throws(() => fullReceipt([0], value), RangeError);
  });
}
