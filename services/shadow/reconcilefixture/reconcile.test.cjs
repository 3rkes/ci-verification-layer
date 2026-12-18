const test = require('node:test');
const assert = require('node:assert/strict');

// Synthetic summaries of already identified misses. Occurrence tuples are
// [decision, repo, head, runner, run, run attempt, test ID, test attempt].
const target = Object.freeze({ repo: 'fixture/repo', windowId: 'window-A' });
const shared = ['d1', 'fixture/repo', 'a'.repeat(40), 'pytest', 'run1', '1', 'test_x', 1];
const retry = [...shared.slice(0, -1), 2];
const otherDecision = ['d2', ...shared.slice(1)];
const shadow = { ...target, misses: [shared, retry], prs: [1, 2], complete: true };
const safetyNet = { ...target, misses: [shared, otherDecision], prs: [2, 3], complete: true };

function snapshotInventory(lane) {
  const { complete, prs } = lane ?? {};
  if (complete !== true || !Array.isArray(prs)) return null;
  const snapshot = [];
  const length = prs.length;
  for (let i = 0; i < length; i++) {
    if (!Object.hasOwn(prs, i)) return null;
    const pr = prs[i];
    if (!Number.isSafeInteger(pr) || pr <= 0) return null;
    snapshot.push(pr);
  }
  return snapshot;
}

function snapshotOccurrence(row) {
  if (!Array.isArray(row) || row.length !== 8) return null;
  const fields = [];
  for (let i = 0; i < 7; i++) {
    if (!Object.hasOwn(row, i)) return null;
    const value = row[i];
    if (typeof value !== 'string' || !value.trim()) return null;
    fields.push(value);
  }
  if (!Object.hasOwn(row, 7)) return null;
  const attempt = row[7];
  if (!Number.isSafeInteger(attempt) || attempt <= 0) return null;
  fields.push(attempt);
  return fields;
}

function targetLane(lane) {
  return lane?.repo === target.repo && lane.windowId === target.windowId ? lane : null;
}

// Count the union of evaluated PRs only when both inventories are complete.
function reconcile(left, right) {
  const lanes = [targetLane(left), targetLane(right)];
  const misses = new Map();
  let incomplete = false;
  for (const lane of lanes) {
    if (!Array.isArray(lane?.misses)) {
      incomplete = true;
      continue;
    }
    for (const row of lane.misses) {
      const occurrence = snapshotOccurrence(row);
      if (!occurrence || occurrence[1] !== target.repo) {
        incomplete = true;
        continue;
      }
      misses.set(JSON.stringify(occurrence), occurrence);
    }
  }
  const [leftPRs, rightPRs] = lanes.map(snapshotInventory);
  const inventoriesComplete = leftPRs !== null && rightPRs !== null;
  return {
    occurrences: [...misses.values()],
    // Keep confirmed misses, but require complete evidence to report zero.
    count: misses.size > 0 || (!incomplete && inventoriesComplete) ? misses.size : null,
    denominator: inventoriesComplete
      ? new Set([...leftPRs, ...rightPRs]).size
      : null,
  };
}

const expected = { occurrences: [shared, retry, otherDecision], count: 3, denominator: 3 };

test('shared occurrence and PR count once, distinct attempt and decision survive', () => {
  assert.deepEqual(reconcile(shadow, safetyNet), expected);
});

test('only target repository and window contribute to reconciliation', () => {
  const empty = { ...target, misses: [], prs: [], complete: true };
  const foreign = ['d3', 'fixture/other', ...shared.slice(2)];
  const unknown = { occurrences: [], count: null, denominator: null };
  const confirmed = { occurrences: [shared, retry], count: 2, denominator: null };

  function checkBoth(left, right, result) {
    assert.deepEqual(reconcile(left, right), result);
    assert.deepEqual(reconcile(right, left), result);
  }

  for (const lane of [
    { ...safetyNet, repo: foreign[1], misses: [foreign, otherDecision] },
    { ...safetyNet, windowId: 'window-B' },
    { ...safetyNet, repo: undefined },
    { ...safetyNet, windowId: undefined },
  ]) {
    checkBoth(shadow, lane, confirmed);
    checkBoth(empty, { ...lane, misses: [] }, unknown);
    checkBoth(lane, { ...lane, prs: [1, 2] }, unknown);
  }

  checkBoth({ ...shadow, misses: [shared, foreign, retry] },
    { ...safetyNet, misses: [] }, { ...confirmed, denominator: 3 });
  checkBoth(empty, { ...shadow, misses: [foreign] }, { ...unknown, denominator: 2 });
});

test('redelivery within one lane preserves counts', () => {
  assert.deepEqual(reconcile({ ...shadow, misses: [...shadow.misses, [...shared]] }, safetyNet), expected);
});

test('reconciled occurrences own their eight coordinates', () => {
  for (const hook of [() => shared, () => { throw new Error('unexpected serialization'); }]) {
    const first = [...shared];
    const second = [...retry];
    const redelivery = [...shared];
    let calls = 0;
    second.toJSON = () => {
      calls++;
      return hook();
    };

    const result = reconcile(
      { ...shadow, misses: [first, second] },
      { ...safetyNet, misses: [redelivery] },
    );
    assert.equal(calls, 0);
    const original = { occurrences: [shared, retry], count: 2, denominator: 3 };
    assert.deepEqual(result, original);
    for (const row of [first, second, redelivery]) row.fill('reused');
    assert.deepEqual(result, original);
  }
});

for (const lane of ['shadow', 'safety net']) {
  test('incomplete ' + lane + ' inventory preserves failures and leaves denominator unknown', () => {
    const left = { ...shadow, complete: lane !== 'shadow' };
    const right = { ...safetyNet, complete: lane !== 'safety net' };
    assert.deepEqual(reconcile(left, right), { ...expected, denominator: null });
  });
}

test('complete empty inventories have a known zero denominator', () => {
  const empty = { ...target, misses: [], prs: [], complete: true };
  assert.deepEqual(reconcile(empty, empty), { occurrences: [], count: 0, denominator: 0 });
});

for (const [reason, evidence] of [
  ['string completeness', { complete: 'true' }],
  ['numeric completeness', { complete: 1 }],
  ['undefined completeness', { complete: undefined }],
  ['absent inventory', { prs: undefined }],
  ['null inventory', { prs: null }],
  ['string inventory', { prs: '12' }],
  ['sparse inventory', { prs: [1, , 3] }],
  ['undefined ID', { prs: [1, undefined] }],
  ['null ID', { prs: [1, null] }],
  ['string ID', { prs: [1, '2'] }],
  ['boolean ID', { prs: [1, true] }],
  ['zero ID', { prs: [1, 0] }],
  ['negative ID', { prs: [1, -2] }],
  ['fractional ID', { prs: [1, 2.5] }],
  ['unsafe ID', { prs: [1, Number.MAX_SAFE_INTEGER + 1] }],
  ['NaN ID', { prs: [1, NaN] }],
  ['infinite ID', { prs: [1, Infinity] }],
]) {
  for (const lane of ['shadow', 'safety net']) {
    test(lane + ' with ' + reason + ' preserves all misses and leaves denominator unknown', () => {
      const left = lane === 'shadow' ? { ...shadow, ...evidence } : shadow;
      const right = lane === 'safety net' ? { ...safetyNet, ...evidence } : safetyNet;
      assert.deepEqual(reconcile(left, right), { ...expected, denominator: null });
    });
  }
}

test('PR union uses one validated snapshot per lane', () => {
  for (const lane of [shadow, safetyNet]) {
    const unique = lane === shadow ? 1 : 3;
    for (const first of [2, 0]) {
      let rosterReads = 0;
      let indexReads = 0;
      let iterations = 0;
      const prs = [unique, first];
      Object.defineProperty(prs, 1, {
        get() { return ++indexReads === 1 ? first : 99; },
      });
      prs[Symbol.iterator] = function* () {
        iterations++;
        yield unique;
        yield 2;
        yield 98;
      };
      const changing = {
        ...lane,
        get prs() { return ++rosterReads === 1 ? prs : [unique, 2, 97]; },
      };
      const result = lane === shadow ? reconcile(changing, safetyNet) : reconcile(shadow, changing);
      assert.deepEqual(result, { ...expected, denominator: first === 2 ? 3 : null });
      assert.equal(rosterReads, 1);
      assert.equal(indexReads, 1);
      assert.equal(iterations, 0);
    }
  }
});

test('dense inventories count repeated and overlapping safe PR IDs once', () => {
  const left = { ...shadow, prs: [1, 1, Number.MAX_SAFE_INTEGER] };
  const right = { ...safetyNet, prs: [Number.MAX_SAFE_INTEGER, 3, 3] };
  assert.deepEqual(reconcile(left, right), expected);
});

test('an observed empty lane leaves the other complete PR count intact', () => {
  const empty = { ...target, misses: [], prs: [], complete: true };
  for (const result of [reconcile(empty, shadow), reconcile(shadow, empty)]) {
    assert.deepEqual(result, { occurrences: [shared, retry], count: 2, denominator: 2 });
  }
});

test('invalid occurrences preserve independent misses in either lane', () => {
  const sparse = [...shared];
  delete sparse[3];
  const invalid = [null, sparse, shared.slice(0, 7), [...shared, 'extra']];
  for (const ordinal of [0, -1, 1.5, '1', true, NaN, Infinity, Number.MAX_SAFE_INTEGER + 1]) {
    invalid.push([...shared.slice(0, 7), ordinal]);
  }
  for (let i = 0; i < 7; i++) {
    for (const value of ['', '  ', null, 1, new String('boxed')]) {
      const row = [...shared];
      row[i] = value;
      invalid.push(row);
    }
  }

  const left = { ...shadow, misses: [shared, ...invalid, retry] };
  const right = { ...safetyNet, misses: [[...shared], ...invalid, otherDecision] };
  assert.deepEqual(reconcile(left, safetyNet), expected);
  assert.deepEqual(reconcile(shadow, right), expected);
  assert.deepEqual(reconcile(left, { ...right, complete: false }), { ...expected, denominator: null });
});

test('missing or malformed miss evidence cannot establish zero', () => {
  const inventory = { ...target, prs: [2, 3], complete: true };
  const empty = { ...shadow, misses: [] };
  const malformed = [null, 'bad', {}, [null]].map(misses => ({ ...inventory, misses }));
  for (const lane of [inventory, ...malformed]) {
    for (const result of [reconcile(lane, shadow), reconcile(shadow, lane)]) {
      assert.deepEqual(result, { occurrences: [shared, retry], count: 2, denominator: 3 });
    }
    assert.deepEqual(reconcile(empty, lane), { occurrences: [], count: null, denominator: 3 });
  }
});

test('absent lane leaves the reporting window outstanding', () => {
  const empty = { ...target, misses: [], prs: [], complete: true };
  const surviving = { ...shadow, misses: [shared, retry, [...shared]] };
  const unknown = { occurrences: [], count: null, denominator: null };

  function check(left, right, result) {
    const before = structuredClone([left, right]);
    assert.deepEqual(reconcile(left, right), result);
    assert.deepEqual([left, right], before);
  }

  for (const absent of [null, undefined]) {
    for (const other of [null, undefined]) check(absent, other, unknown);
    for (const [lane, result] of [
      [empty, unknown],
      [surviving, { occurrences: [shared, retry], count: 2, denominator: null }],
    ]) {
      check(absent, lane, result);
      check(lane, absent, result);
    }
  }
  check(empty, structuredClone(empty), { occurrences: [], count: 0, denominator: 0 });
});

test('empty misses require explicit completeness on both reporting lanes', () => {
  const empty = { ...target, prs: [], misses: [] };
  const complete = { ...empty, complete: true };
  const unknown = { occurrences: [], count: null, denominator: null };
  const confirmed = { occurrences: [shared, retry], count: 2, denominator: null };

  const uncertain = [false, null, undefined, 'true', 1].map(value => ({ ...empty, complete: value }));
  for (const lane of [empty, ...uncertain]) {
    assert.deepEqual(reconcile(lane, complete), unknown);
    assert.deepEqual(reconcile(complete, lane), unknown);
    assert.deepEqual(reconcile(lane, shadow), confirmed);
    assert.deepEqual(reconcile(shadow, lane), confirmed);
  }
  assert.deepEqual(reconcile(empty, empty), unknown);
  assert.deepEqual(reconcile(complete, complete), { occurrences: [], count: 0, denominator: 0 });
});
