const test = require('node:test');
const assert = require('node:assert/strict');

// Synthetic schedule, full-suite inventory and selection fixed before delivery.
const target = {
  repository: 'fixture/repo', workflow: 'nightly', head: 'a'.repeat(40),
  runner: 'pytest', run: 'run-17', attempt: 'attempt-2',
};
const inventory = ['checkout', 'refund', 'search', 'smoke'];
const selected = new Set(['smoke']);
const producers = new Set(['fixture-a', 'fixture-b']);

function summarize(events) {
  const claims = new Map(inventory.map(id => [id, new Set()]));
  for (const event of events) {
    if (!producers.has(event?.producer) || event.kind !== 'proof' || event.terminal !== true ||
        !Object.keys(target).every(key => event[key] === target[key]) ||
        !['passed', 'failed', 'error'].includes(event.outcome)) continue;
    claims.get(event.testId)?.add(event.outcome);
  }
  const misses = [];
  let complete = true;
  for (const [id, outcomes] of claims) {
    if (outcomes.size !== 1) complete = false;
    else if (!selected.has(id) && !outcomes.has('passed')) misses.push(id);
  }
  return { misses, finalCount: complete ? misses.length : null };
}

function proof(testId, outcome, producer = 'fixture-a') {
  return { ...target, kind: 'proof', producer, terminal: true, testId, outcome };
}
const receipt = { ...target, kind: 'receipt', producer: 'fixture-b', delivery: 'notice-1' };
const complete = [receipt, proof('checkout', 'passed'), proof('refund', 'failed'),
  proof('search', 'error', 'fixture-b'), proof('smoke', 'failed')];

test('agreeing producers finalize two omitted failures once, including on redelivery', () => {
  const events = [...complete, proof('refund', 'failed', 'fixture-b'), ...complete];
  assert.deepEqual(summarize(events), { misses: ['refund', 'search'], finalCount: 2 });
  assert.deepEqual(summarize(inventory.map(id => proof(id, 'passed'))), { misses: [], finalCount: 0 });
});

test('a conflicting terminal claim keeps the total open and preserves both other misses', () => {
  const conflict = proof('checkout', 'failed', 'fixture-b');
  const expected = { misses: ['refund', 'search'], finalCount: null };
  for (let position = 0; position <= complete.length; position++) {
    const events = [...complete];
    events.splice(position, 0, conflict, { ...conflict });
    assert.deepEqual(summarize(events), expected);
    assert.deepEqual(summarize(events.reverse()), expected);
  }
});

test('receipt, foreign attempt, unknown producer and incomplete proof cannot complete inventory', () => {
  const missingCheckout = complete.filter(event => event.testId !== 'checkout');
  for (const patch of [{ kind: 'receipt' }, { attempt: 'attempt-1' }, { producer: 'unknown' },
    { terminal: false }, { outcome: 'skipped' }, { testId: 'unknown' }]) {
    assert.deepEqual(summarize([...missingCheckout, { ...proof('checkout', 'passed'), ...patch }]),
      { misses: ['refund', 'search'], finalCount: null });
  }
  assert.deepEqual(summarize([receipt, receipt]), { misses: [], finalCount: null });
});
