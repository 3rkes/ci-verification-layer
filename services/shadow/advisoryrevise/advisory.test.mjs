import assert from 'node:assert/strict';
import test from 'node:test';

// One synthetic repository, PR and runner. Each decision has an immutable
// inventory; comparison inputs are normalized advisory observations.
function advisoryFixture() {
  const decisions = new Map();
  let current;

  function start(head, decision, selected, skipped) {
    assert.ok(!decisions.has(decision));
    current = decision;
    decisions.set(decision, {
      head, decision, wouldRun: selected.length, inventory: selected.length + skipped.length,
      complete: false, misses: new Set(),
    });
  }

  function observe({ head, decision, complete, missedAttempts }) {
    const revision = decisions.get(decision);
    if (!revision || revision.head !== head) return;
    for (const occurrence of missedAttempts) revision.misses.add(occurrence);
    revision.complete ||= complete;
  }

  function summary(decision = current) {
    const { misses, ...revision } = decisions.get(decision);
    return { ...revision, observedMisses: misses.size };
  }
  return { start, observe, summary };
}

const first = { head: 'head-a', decision: 'decision-a' };
const next = { head: 'head-b', decision: 'decision-b' };
const miss = 'run-1/attempt-1/skipped-test/1';

function startFirst() {
  const fixture = advisoryFixture();
  fixture.start(first.head, first.decision, ['selected-test'], ['skipped-test']);
  return fixture;
}

test('advisory moves from provisional counts to comparison, then a fresh head', () => {
  const f = startFirst();
  const provisional = { ...first, wouldRun: 1, inventory: 2, complete: false, observedMisses: 0 };
  assert.deepEqual(f.summary(), provisional);
  f.observe({ ...first, complete: true, missedAttempts: [miss] });
  const compared = { ...provisional, complete: true, observedMisses: 1 };
  assert.deepEqual(f.summary(), compared);

  f.start(next.head, next.decision, ['one', 'two'], ['three']);
  const pending = { ...next, wouldRun: 2, inventory: 3, complete: false, observedMisses: 0 };
  assert.deepEqual(f.summary(), pending);
  f.observe({ ...first, complete: true, missedAttempts: [] });
  assert.deepEqual(f.summary(), pending);
  assert.deepEqual(f.summary(first.decision), compared);
  f.observe({ ...next, complete: true, missedAttempts: [] });
  assert.deepEqual(f.summary(), { ...pending, complete: true });
});

test('correct decision with stale head cannot certify current counts', () => {
  const f = startFirst();
  const pending = f.summary();
  f.observe({ ...first, head: next.head, complete: true, missedAttempts: [miss] });
  assert.deepEqual(f.summary(), pending);
});

test('correct head with another decision cannot certify current counts', () => {
  const f = startFirst();
  const pending = f.summary();
  f.observe({ ...first, decision: next.decision, complete: true, missedAttempts: [miss] });
  assert.deepEqual(f.summary(), pending);
});

test('empty stale update and repeated occurrence preserve established evidence', () => {
  const f = startFirst();
  f.observe({ ...first, complete: false, missedAttempts: [miss] });
  assert.equal(f.summary().observedMisses, 1);
  assert.equal(f.summary().complete, false);
  f.observe({ ...first, complete: true, missedAttempts: [miss] });
  f.observe({ ...first, complete: false, missedAttempts: [] });
  assert.equal(f.summary().observedMisses, 1);
  assert.equal(f.summary().complete, true);
});
