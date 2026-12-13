import assert from 'node:assert/strict';
import test from 'node:test';
import { audit } from './audit.js';

const job = (runner, minutes) => ({ runner, minutes });
const rate = (runner, revision, units) => ({ runner, revision, units });
const a = rate('A', 'v1', 3);
const b = rate('B', 'v1', 5);
const jobs = [job('A', 2), job('B', 4)];

// Literal oracle columns: observed minute subtotal, estimated unit subtotal,
// estimated whole-history units. No fixture supplies actual billing.
const cases = [
  ['complete priced', jobs, [a, b], 6, 26, 26],
  ['unpriced', jobs, [], 6, null, null],
  ['mixed priced and unpriced', jobs, [a], 6, 6, null],
  ['conflicting revisions', jobs, [a, b, rate('B', 'v2', 7)], 6, 6, null],
  ['conflicting revisions with equal units', [job('B', 4)], [b, rate('B', 'v2', 5)], 4, null, null],
  ['conflicting values in one revision', [job('B', 4)], [b, rate('B', 'v1', 7)], 4, null, null],
  ['identical rate copies', jobs, [a, b, b], 6, 26, 26],
  ['measured empty', [], [], 0, 0, 0],
  ['missing history', null, [a], null, null, null],
  ['missing duration', [job('A', null)], [a], null, null, null],
  ['partially timed', [job('A', 2), job('B', null)], [a, b], 2, 6, null]
];

for (const [name, history, rates, timedMinutes, modeledSubtotal, modeledTotal] of cases) {
  test('synthetic runner rates / ' + name, () => {
    for (const evidence of [rates, [...rates].reverse()]) {
      assert.deepEqual(audit(history, evidence), {
        timedMinutes, modeledSubtotal, modeledTotal, actualBilling: null
      });
    }
  });
}
