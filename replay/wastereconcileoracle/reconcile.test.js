import test from 'node:test';
import assert from 'node:assert/strict';
import { reconcile } from './reconcile.js';

const first = [['build', 120], ['lint', 0], ['unit', 75], ['docs', null]];
const second = [['unit', 90], ['lint', 0], ['e2e', 45]];
const expected = {
  roster: ['build', 'docs', 'e2e', 'lint', 'unit'],
  measured: new Map([['build', 120], ['e2e', 45], ['lint', 0]]),
  timedCount: 3, observedSeconds: 165, missing: ['docs'],
  conflicts: ['unit'], modeledSeconds: null
};

for (const [order, pages, prefix] of [
  ['forward', [first, second], {
    roster: ['build', 'docs', 'lint', 'unit'],
    measured: new Map([['build', 120], ['lint', 0], ['unit', 75]]), timedCount: 3,
    observedSeconds: 195, missing: ['docs'], conflicts: [], modeledSeconds: null
  }],
  ['reverse', [second, first], {
    roster: ['e2e', 'lint', 'unit'],
    measured: new Map([['e2e', 45], ['lint', 0], ['unit', 90]]), timedCount: 3,
    observedSeconds: 135, missing: [], conflicts: [], modeledSeconds: null
  }]
]) {
  test('synthetic partial overlap ' + order, () => {
    assert.deepEqual(reconcile([pages[0]]), prefix);
    assert.deepEqual(reconcile([pages[0], pages[0]]), prefix);
    assert.deepEqual(reconcile(pages), expected);
    assert.deepEqual(reconcile([...pages, ...pages]), expected);
  });
}

test('synthetic modeled seconds remain separate from observed and unknown', () => {
  assert.deepEqual(reconcile([first, second], 30), { ...expected, modeledSeconds: 30 });
  assert.deepEqual(reconcile([first, second], 0), { ...expected, modeledSeconds: 0 });
  assert.deepEqual(reconcile([first, second]), expected);
});

test('synthetic opaque job identity counts as one verified timed row', () => {
  const job = 'run/007:job.03';
  const report = reconcile([[[job, 17]]]);
  assert.deepEqual(report.roster, [job]);
  assert.deepEqual(report.measured, new Map([[job, 17]]));
  assert.equal(report.timedCount, 1);
  assert.equal(report.observedSeconds, 17);
});

test('synthetic object property names preserve verified row count and seconds', () => {
  for (const job of Object.getOwnPropertyNames(Object.prototype)) {
    const report = reconcile([[[job, 23]]]);
    assert.deepEqual(report.roster, [job], job);
    assert.deepEqual(report.measured, new Map([[job, 23]]), job);
    assert.equal(report.timedCount, 1, job);
    assert.equal(report.observedSeconds, 23, job);
  }
});
