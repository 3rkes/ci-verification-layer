import test from 'node:test';
import assert from 'node:assert/strict';
import { reconcile } from './reconcile.js';

const first = [['build', 120], ['lint', 0], ['unit', 75], ['docs', null]];
const second = [['unit', 90], ['lint', 0], ['e2e', 45]];
const expected = {
  roster: ['build', 'docs', 'e2e', 'lint', 'unit'],
  measured: { build: 120, e2e: 45, lint: 0 },
  timedCount: 3, observedSeconds: 165, missing: ['docs'],
  conflicts: ['unit'], modeledSeconds: null
};

for (const [order, pages, prefix] of [
  ['forward', [first, second], {
    roster: ['build', 'docs', 'lint', 'unit'],
    measured: { build: 120, lint: 0, unit: 75 }, timedCount: 3,
    observedSeconds: 195, missing: ['docs'], conflicts: [], modeledSeconds: null
  }],
  ['reverse', [second, first], {
    roster: ['e2e', 'lint', 'unit'],
    measured: { e2e: 45, lint: 0, unit: 90 }, timedCount: 3,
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
