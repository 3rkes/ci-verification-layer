import assert from 'node:assert/strict';
import test from 'node:test';
import { recordWindow } from './window.mjs';
import './target.test.mjs';

const start = Date.parse('2028-12-31T23:55:00Z');
const end = Date.parse('2029-01-01T00:05:00Z');
const identity = { repository: 'fixture/repo', head: 'a'.repeat(40), runner: 'jest',
  branch: 'main', workflow: 'fixture-nightly' };
const target = { ...identity, start, end };
const tick = { ...identity, kind: 'schedule', verified: true, attempt: 'A',
  started: start, received: Date.parse('2029-01-01T00:00:00Z') };
const missing = { status: 'missing', attempts: [], missedDeadline: true };

test('one scheduled attempt crosses midnight and redelivery is idempotent', () => {
  assert.deepEqual(recordWindow(target, [tick, tick], end),
    { status: 'on-time', attempts: ['A'], missedDeadline: false });
});

test('deadline closes at end and a later receipt preserves the breach', () => {
  const late = { ...tick, started: end - 1, received: end + 1 };
  assert.deepEqual(recordWindow(target, [late], end - 1),
    { status: 'pending', attempts: [], missedDeadline: false });
  assert.deepEqual(recordWindow(target, [late], end), missing);
  for (const received of [end, end + 1]) {
    assert.deepEqual(recordWindow(target, [{ ...late, received }], received),
      { status: 'late', attempts: ['A'], missedDeadline: true });
  }
});

test('late distinct attempt reopens attribution', () => {
  const second = { ...tick, attempt: 'B', received: end + 1 };
  assert.deepEqual(recordWindow(target, [second, tick], end + 1),
    { status: 'ambiguous', attempts: ['A', 'B'], missedDeadline: false });
});

for (const [field, value] of Object.entries({ kind: 'selection', verified: false,
  workflow: 'other', repository: 'other', head: 'b'.repeat(40), runner: 'pytest',
  branch: 'feature', attempt: '', received: start - 1 })) {
  test('isolated mismatch in ' + field, () => {
    assert.deepEqual(recordWindow(target, [{ ...tick, [field]: value }], end), missing);
  });
}
test('adjacent windows own disjoint start instants', () => {
  for (const started of [start - 1, end]) {
    assert.deepEqual(recordWindow(target, [{ ...tick, started, received: end }], end), missing);
  }
  assert.equal(recordWindow({ ...target, start: end, end: end + 86400000 },
    [{ ...tick, started: end, received: end }], end).status, 'on-time');
});

test('later delivery of the same start preserves timely evidence in either order', () => {
  const retry = { ...tick, received: end };
  for (const receipts of [[tick, retry], [retry, tick]]) {
    assert.deepEqual(recordWindow(target, receipts, end),
      { status: 'on-time', attempts: ['A'], missedDeadline: false });
  }
});

test('one attempt becomes ambiguous exactly when its conflicting start is visible', () => {
  const conflict = { ...tick, started: start + 1, received: end + 1 };
  for (const first of [tick, { ...tick, received: end }]) {
    const missedDeadline = first.received === end;
    for (const receipts of [[first, conflict], [conflict, first]]) {
      assert.deepEqual(recordWindow(target, receipts, end),
        { status: missedDeadline ? 'late' : 'on-time', attempts: ['A'], missedDeadline });
      assert.deepEqual(recordWindow(target, receipts, end + 1),
        { status: 'ambiguous', attempts: ['A'], missedDeadline });
    }
  }
});

test('only eligible starts affect identity and deadline across attempts', () => {
  const late = { ...tick, attempt: 'B', received: end };
  const ignored = [
    { ...late, started: start + 1, received: end - 1, verified: false },
    { ...late, started: start + 2, received: end - 1, workflow: 'other' },
    { ...late, started: start - 1, received: end - 1 },
    { ...late, started: end },
  ];
  assert.deepEqual(recordWindow(target, ignored, end - 1),
    { status: 'pending', attempts: [], missedDeadline: false });
  assert.deepEqual(recordWindow(target, ignored, end), missing);
  assert.deepEqual(recordWindow(target, [late, ...ignored], end),
    { status: 'late', attempts: ['B'], missedDeadline: true });
  const conflict = { ...late, started: start + 3 };
  const receipts = [late, ...ignored, conflict, { ...tick, received: end }];
  assert.deepEqual(recordWindow(target, receipts, end),
    { status: 'ambiguous', attempts: ['A', 'B'], missedDeadline: true });
  assert.deepEqual(recordWindow(target, [...receipts, tick], end),
    { status: 'ambiguous', attempts: ['A', 'B'], missedDeadline: false });
});

function deliveryOrders(first, second) {
  return [[first, second], [second, first],
    [first, second, { ...first }], [second, first, { ...second }]];
}

test('two late attempts keep the missed deadline when attribution becomes ambiguous', () => {
  const first = { ...tick, attempt: 'B', received: end };
  const second = { ...tick, received: end + 1 };
  for (const receipts of deliveryOrders(first, second)) {
    assert.deepEqual(recordWindow(target, receipts, end - 1),
      { status: 'pending', attempts: [], missedDeadline: false });
    assert.deepEqual(recordWindow(target, receipts, end),
      { status: 'late', attempts: ['B'], missedDeadline: true });
    assert.deepEqual(recordWindow(target, receipts, end + 1),
      { status: 'ambiguous', attempts: ['A', 'B'], missedDeadline: true });
  }
});

test('a timely attempt meets the deadline even when another arrives exactly at end', () => {
  const timely = { ...tick, attempt: 'B', received: end - 1 };
  const late = { ...tick, received: end };
  for (const receipts of deliveryOrders(timely, late)) {
    assert.deepEqual(recordWindow(target, receipts, end - 1),
      { status: 'on-time', attempts: ['B'], missedDeadline: false });
    assert.deepEqual(recordWindow(target, receipts, end),
      { status: 'ambiguous', attempts: ['A', 'B'], missedDeadline: false });
  }
});

test('conflicting starts for one attempt stay ambiguous across the deadline', () => {
  const conflict = { ...tick, started: end - 1, received: end - 1 };
  const adjacent = { ...tick, attempt: 'B', started: end, received: end };
  for (const receipts of deliveryOrders(tick, conflict)) {
    assert.deepEqual(recordWindow(target, receipts, end - 2),
      { status: 'on-time', attempts: ['A'], missedDeadline: false });
    for (const asOf of [end - 1, end]) {
      assert.deepEqual(recordWindow(target, [...receipts, adjacent], asOf),
        { status: 'ambiguous', attempts: ['A'], missedDeadline: false });
    }
  }
});

test('only direct receipt fields establish an on-time attempt', () => {
  const invalid = [null];
  let reads = 0;
  for (const field of Object.keys(tick)) {
    const { [field]: value, ...rest } = tick;
    invalid.push(Object.assign(Object.create({ [field]: value }), rest));
    invalid.push(Object.defineProperty(rest, field, {
      get() {
        reads++;
        throw new Error('Unexpected read of ' + field);
      },
    }));
  }
  const late = { ...tick, attempt: 'B', received: end + 1 };
  for (const receipts of [[...invalid, late], [late, ...invalid]]) {
    assert.deepEqual(recordWindow(target, receipts, end), missing);
    assert.deepEqual(recordWindow(target, receipts, late.received),
      { status: 'late', attempts: ['B'], missedDeadline: true });
  }
  assert.equal(reads, 0);
  assert.deepEqual(recordWindow(target, [tick], end),
    { status: 'on-time', attempts: ['A'], missedDeadline: false });
});
