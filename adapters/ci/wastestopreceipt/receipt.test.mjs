import assert from 'node:assert/strict';
import test from 'node:test';
import { stopReceipt } from './receipt.mjs';

const partial = Object.freeze({ pagesRead: 2, runsObserved: 7 });
const clock = Object.freeze({ startMs: 40, endMs: 65 });

test('deadline and quota retain the same partial observations and simulated interval', () => {
  for (const reason of ['deadline', 'quota']) {
    assert.deepEqual(stopReceipt({ reason, partial, clock }), {
      partial: { pagesRead: 2, runsObserved: 7 }, reason,
      timing: { state: 'simulated', elapsedMs: 25 }
    });
  }
});

test('incomplete, reversed and unsafe readings preserve observations under either cause', () => {
  const invalid = [undefined, null, {}, { startMs: 0 }, { endMs: 0 }, { startMs: 8, endMs: 7 }];
  for (const value of [NaN, Infinity, -Infinity, -1, 0.5, 2 ** 53, '50', null]) {
    invalid.push({ startMs: value, endMs: 60 }, { startMs: 0, endMs: value });
  }
  for (const reason of ['deadline', 'quota']) {
    for (const clock of invalid) {
      assert.deepEqual(stopReceipt({ reason, partial, clock }), {
        partial, reason, timing: { state: 'unknown', elapsedMs: null }
      });
    }
  }
});

test('equal readings certify a simulated zero even at the largest safe tick', () => {
  const tick = Number.MAX_SAFE_INTEGER;
  assert.deepEqual(stopReceipt({ clock: { startMs: tick, endMs: tick } }).timing,
    { state: 'simulated', elapsedMs: 0 });
});

test('unrecognized reasons and extra fields cannot enter the receipt', () => {
  for (const reason of [undefined, null, 'private fixture text', '__proto__', { text: 'quota' }]) {
    assert.deepEqual(stopReceipt({ reason, partial: { ...partial, note: 'private' }, clock, url: 'private' }), {
      partial, reason: 'unknown', timing: { state: 'simulated', elapsedMs: 25 }
    });
  }
});

test('an invalid count leaves its observed partner intact and zero stays observable', () => {
  assert.deepEqual(stopReceipt({ partial: { pagesRead: -0, runsObserved: '7' } }).partial,
    { pagesRead: 0, runsObserved: null });
  assert.deepEqual(stopReceipt({ partial: { runsObserved: 7 } }).partial,
    { pagesRead: null, runsObserved: 7 });
});
