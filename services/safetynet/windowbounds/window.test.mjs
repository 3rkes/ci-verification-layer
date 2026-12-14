import assert from 'node:assert/strict';
import test from 'node:test';
import { recordWindow } from './window.mjs';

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
