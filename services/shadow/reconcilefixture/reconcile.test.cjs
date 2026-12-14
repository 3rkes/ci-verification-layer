const test = require('node:test');
const assert = require('node:assert/strict');

// Synthetic summaries of already identified misses. Occurrence tuples are
// [decision, repo, head, runner, run, run attempt, test ID, test attempt].
const shared = ['d1', 'fixture/repo', 'a'.repeat(40), 'pytest', 'run1', '1', 'test_x', 1];
const retry = [...shared.slice(0, -1), 2];
const otherDecision = ['d2', ...shared.slice(1)];
const shadow = { misses: [shared, retry], prs: [1, 2], complete: true };
const safetyNet = { misses: [shared, otherDecision], prs: [2, 3], complete: true };

// Both lanes summarize the same synthetic repository and reporting window.
// Count the union of evaluated PRs only when both inventories are complete.
function reconcile(left, right) {
  const misses = new Map();
  for (const occurrence of [...left.misses, ...right.misses]) {
    misses.set(JSON.stringify(occurrence), occurrence);
  }
  return {
    occurrences: [...misses.values()],
    count: misses.size,
    denominator: left.complete && right.complete ? new Set([...left.prs, ...right.prs]).size : null,
  };
}

const expected = { occurrences: [shared, retry, otherDecision], count: 3, denominator: 3 };

test('shared occurrence and PR count once, distinct attempt and decision survive', () => {
  assert.deepEqual(reconcile(shadow, safetyNet), expected);
});

test('redelivery within one lane preserves counts', () => {
  assert.deepEqual(reconcile({ ...shadow, misses: [...shadow.misses, [...shared]] }, safetyNet), expected);
});

for (const lane of ['shadow', 'safety net']) {
  test('incomplete ' + lane + ' inventory preserves failures and leaves denominator unknown', () => {
    const left = { ...shadow, complete: lane !== 'shadow' };
    const right = { ...safetyNet, complete: lane !== 'safety net' };
    assert.deepEqual(reconcile(left, right), { ...expected, denominator: null });
  });
}

test('complete empty inventories have a known zero denominator', () => {
  const empty = { misses: [], prs: [], complete: true };
  assert.deepEqual(reconcile(empty, empty), { occurrences: [], count: 0, denominator: 0 });
});
