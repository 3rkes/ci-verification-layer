'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');
const { failureOverlap } = require('./overlap.cjs');

const states = [
  { revision: 'r1', lane: 'A', start: 0, end: 10 },
  { revision: 'r1', lane: 'A', start: 2, end: 8 },
  { revision: 'r1', lane: 'B', start: 5, end: 12 },
  { revision: 'r1', lane: 'C', start: 10, end: 14 },
];

test('parallelFailures', () => {
  assert.deepEqual(failureOverlap(states).get('r1'), { peak: 2, overlapSeconds: 7 });
});

test('duplicates and input order leave the result unchanged', () => {
  const copies = states.map(state => ({ ...state }));
  assert.deepEqual(failureOverlap([...states, ...copies].reverse()), failureOverlap(states));
});

test('another revision is independent even with coincident failures', () => {
  const other = ['A', 'D', 'E'].map(lane => ({ revision: 'r2', lane, start: 0, end: 14 }));
  assert.deepEqual(failureOverlap([...states, ...other]), new Map([
    ['r1', { peak: 2, overlapSeconds: 7 }],
    ['r2', { peak: 3, overlapSeconds: 14 }],
  ]));
});

test('missing start or end withholds only the affected revision', () => {
  for (const boundary of [{ start: 1 }, { end: 4 }]) {
    const result = failureOverlap([
      { revision: 'r2', lane: 'A', start: 0, end: 10 },
      { revision: 'r1', lane: 'D', ...boundary },
      ...states,
    ]);
    assert.deepEqual(result.get('r1'), { withheld: true });
    assert.deepEqual(result.get('r2'), { peak: 1, overlapSeconds: 0 });
  }
});

test('touching and empty intervals add no overlap', () => {
  const result = failureOverlap([states[3], states[0], { ...states[2], end: 5 }]);
  assert.deepEqual(result.get('r1'), { peak: 1, overlapSeconds: 0 });
});
