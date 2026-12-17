import assert from 'node:assert/strict';
import test from 'node:test';

// One synthetic repository, PR and runner. Each decision has an immutable
// inventory; comparison inputs are normalized advisory observations.
function advisoryFixture() {
  const decisions = new Map();
  let current;

  function start(head, decision, selected, skipped) {
    function requireId(id) {
      assert.ok(typeof id === 'string' && id.trim().length > 0);
    }

    requireId(head);
    requireId(decision);
    assert.ok(!decisions.has(decision));
    const ids = new Set();
    for (const list of [selected, skipped]) {
      assert.ok(Array.isArray(list));
      for (let i = 0; i < list.length; i++) {
        assert.ok(Object.hasOwn(list, i));
        const id = list[i];
        requireId(id);
        assert.ok(!ids.has(id));
        ids.add(id);
      }
    }

    current = decision;
    decisions.set(decision, {
      head, decision, wouldRun: selected.length, inventory: ids.size,
      complete: false, misses: new Set(),
    });
  }

  function observe(update) {
    if (!update) return;
    if (!Object.hasOwn(update, 'head') || !Object.hasOwn(update, 'decision')) return;
    if (!Object.hasOwn(update, 'missedAttempts')) return;
    const { head, decision, missedAttempts } = update;
    const revision = decisions.get(decision);
    if (!revision || revision.head !== head) return;
    if (!Array.isArray(missedAttempts)) return;

    // Keep each known miss even when a sibling entry prevents completion.
    let valid = Object.hasOwn(update, 'complete') && update.complete === true;
    for (let i = 0; i < missedAttempts.length; i++) {
      const occurrence = missedAttempts[i];
      if (!Object.hasOwn(missedAttempts, i) || typeof occurrence !== 'string' || !occurrence.trim()) {
        valid = false;
        continue;
      }
      revision.misses.add(occurrence);
    }
    revision.complete ||= valid;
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

test('invalid starts leave the last verified advisory intact', () => {
  const retry = 'run-1/attempt-2/skipped-test/1';
  const verified = { ...first, wouldRun: 1, inventory: 2, complete: true, observedMisses: 2 };
  function reject(head, decision, selected, skipped) {
    const f = startFirst();
    f.observe({ ...first, complete: true, missedAttempts: [miss, retry] });
    assert.deepEqual(f.summary(), verified);
    assert.throws(() => f.start(head, decision, selected, skipped), assert.AssertionError);
    assert.deepEqual(f.summary(), verified);
    assert.deepEqual(f.summary(first.decision), verified);

    f.start(next.head, next.decision, ['one'], [' one ']);
    assert.deepEqual(f.summary(), {
      ...next, wouldRun: 1, inventory: 2, complete: false, observedMisses: 0,
    });
    assert.deepEqual(f.summary(first.decision), verified);
  }

  for (const invalid of ['', ' \t', new String('boxed'), 1, null]) {
    reject(invalid, next.decision, ['one'], ['two']);
    reject(next.head, invalid, ['one'], ['two']);
    reject(next.head, next.decision, [invalid], ['two']);
    reject(next.head, next.decision, ['one'], [invalid]);
  }
  for (const list of ['abc', ['a', 'a'], ['a', , 'b']]) {
    reject(next.head, next.decision, list, ['two']);
    reject(next.head, next.decision, ['one'], list);
  }
  reject(next.head, next.decision, ['one', 'two'], ['three', 'two']);
  reject(next.head, first.decision, ['one'], ['two']);
});

test('all-selected and all-skipped inventories remain provisional', () => {
  const ids = ['one', 'two'];
  for (const [selected, skipped, wouldRun] of [[ids, [], 2], [[], ids, 0]]) {
    const f = advisoryFixture();
    f.start(first.head, first.decision, selected, skipped);
    assert.deepEqual(f.summary(), {
      ...first, wouldRun, inventory: 2, complete: false, observedMisses: 0,
    });
  }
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

test('only boolean true can establish a completed zero-miss comparison', () => {
  const f = startFirst();
  const pending = f.summary();
  for (const complete of [undefined, null, false, 0, 1, 'false', 'true', {}, []]) {
    f.observe({ ...first, complete, missedAttempts: [] });
    assert.deepEqual(f.summary(), pending);
  }
  f.observe({ ...first, complete: true, missedAttempts: [] });
  assert.deepEqual(f.summary(), { ...pending, complete: true });
});

test('malformed deliveries before and after valid proof preserve revision evidence', () => {
  const sparse = new Array(2);
  sparse[1] = miss;
  for (const missedAttempts of [undefined, null, miss, {}, [null], [''], [' \t'], [1], sparse]) {
    const f = startFirst();
    const malformed = { ...first, complete: true, missedAttempts };
    f.observe(malformed);
    assert.equal(f.summary().complete, false);
    assert.equal(f.summary().observedMisses, missedAttempts === sparse ? 1 : 0);

    f.observe({ ...first, complete: true, missedAttempts: [miss] });
    const compared = f.summary();
    assert.equal(compared.complete, true);
    assert.equal(compared.observedMisses, 1);
    f.start(next.head, next.decision, ['one'], ['two']);
    const pending = f.summary();
    f.observe(malformed);
    assert.deepEqual(f.summary(first.decision), compared);
    assert.deepEqual(f.summary(), pending);
  }
});

test('mixed updates retain distinct misses on both sides of invalid entries exactly once', () => {
  const f = startFirst();
  const retry = 'run-1/attempt-2/skipped-test/1';
  f.observe({ ...first, complete: 'true', missedAttempts: [miss] });
  assert.equal(f.summary().observedMisses, 1);
  assert.equal(f.summary().complete, false);
  const mixed = { ...first, complete: true, missedAttempts: [miss, null, retry, retry] };
  f.observe(mixed);
  assert.equal(f.summary().observedMisses, 2);
  assert.equal(f.summary().complete, false);
  f.observe({ ...first, complete: true, missedAttempts: [] });
  f.observe(mixed);
  assert.equal(f.summary().observedMisses, 2);
  assert.equal(f.summary().complete, true);
});

test('inherited fields cannot close a revision', () => {
  const retry = 'run-1/attempt-2/skipped-test/1';
  for (const field of ['head', 'decision', 'complete', 'missedAttempts']) {
    function inherited(binding, missedAttempts) {
      const update = { ...binding, complete: true, missedAttempts };
      const { [field]: value, ...own } = update;
      return Object.assign(Object.create({ [field]: value }), own);
    }

    const f = startFirst();
    const pending = f.summary();
    f.observe(inherited(first, []));
    assert.deepEqual(f.summary(), pending, field);

    const count = field === 'complete' ? 1 : 0;
    f.observe(inherited(first, [miss, miss]));
    assert.deepEqual(f.summary(), { ...pending, observedMisses: count }, field);

    f.observe({ ...first, complete: true, missedAttempts: [miss] });
    const compared = { ...pending, complete: true, observedMisses: 1 };
    assert.deepEqual(f.summary(), compared, field);
    f.observe(inherited(first, [miss, retry]));
    const retained = { ...compared, observedMisses: 1 + count };
    assert.deepEqual(f.summary(), retained, field);

    f.start(next.head, next.decision, ['one'], ['two']);
    const fresh = f.summary();
    f.observe(inherited(first, [retry]));
    assert.deepEqual(f.summary(), fresh, field);
    f.observe(inherited(next, []));
    assert.deepEqual(f.summary(), fresh, field);
    f.observe(inherited(next, [miss]));
    assert.deepEqual(f.summary(), { ...fresh, observedMisses: count }, field);
    assert.deepEqual(f.summary(first.decision), retained, field);
  }
});

test('same head revisions retain independent miss histories', () => {
  const newer = { head: first.head, decision: 'decision-b' };
  const retry = 'run-1/attempt-2/skipped-test/1';
  const oldPartial = { ...first, complete: false, missedAttempts: [miss] };
  const newPartial = { ...newer, complete: false, missedAttempts: [miss] };
  const oldFinal = { ...first, complete: true, missedAttempts: [miss, retry] };
  const newFinal = { ...newer, complete: true, missedAttempts: [miss] };

  const oldPending = { ...first, wouldRun: 1, inventory: 2, complete: false, observedMisses: 0 };
  const newPending = { ...newer, wouldRun: 2, inventory: 3, complete: false, observedMisses: 0 };
  const oldOpen = { ...oldPending, observedMisses: 1 };
  const newOpen = { ...newPending, observedMisses: 1 };
  const oldDone = { ...oldPending, complete: true, observedMisses: 2 };
  const newDone = { ...newPending, complete: true, observedMisses: 1 };

  for (const steps of [
    [
      [oldPartial, oldOpen, newPending],
      [newPartial, oldOpen, newOpen],
      [oldFinal, oldDone, newOpen],
      [newFinal, oldDone, newDone],
      [oldFinal, oldDone, newDone],
    ],
    [
      [newPartial, oldPending, newOpen],
      [oldPartial, oldOpen, newOpen],
      [newFinal, oldOpen, newDone],
      [oldFinal, oldDone, newDone],
      [newPartial, oldDone, newDone],
    ],
  ]) {
    const f = startFirst();
    f.start(newer.head, newer.decision, ['one', 'two'], ['skipped-test']);

    function check(oldExpected, newExpected) {
      assert.deepEqual(f.summary(), newExpected);
      assert.deepEqual(f.summary(first.decision), oldExpected);
      assert.deepEqual(f.summary(newer.decision), newExpected);
    }

    check(oldPending, newPending);
    for (const [update, oldExpected, newExpected] of steps) {
      f.observe(update);
      check(oldExpected, newExpected);
    }
  }
});
