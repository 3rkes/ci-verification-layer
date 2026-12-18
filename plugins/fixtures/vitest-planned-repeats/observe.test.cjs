'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');
const { plannedRepeats } = require('./observe.cjs');

const plan = [{ leaf: 't1', slot: 0 }, { leaf: 't1', slot: 1 }];
const pass = { ...plan[0], kind: 'repeat', retry: 0, status: 'pass' };
const fail = { ...pass, status: 'fail' };
const later = { ...pass, slot: 1 };
const run = (events, slots = plan, exitCode = 0) =>
  plannedRepeats({ plan: slots, events, exitCode });

test('a separate passing slot preserves the failed execution and supplied exit', () => {
  assert.deepEqual(run([fail, later], plan, 7), {
    exitCode: 7, complete: true, fullSuiteRequired: false,
    observedFailure: true, failedExecutions: 1, affectedLeaves: 1,
    selectionMisses: null,
  });
  assert.equal(run([fail, later]).exitCode, 0);
});

test('all pass still leaves selection misses unknown', () => {
  assert.deepEqual(run([pass, later]), {
    exitCode: 0, complete: true, fullSuiteRequired: false,
    observedFailure: false, failedExecutions: 0, affectedLeaves: 0,
    selectionMisses: null,
  });
});

test('out-of-order delivery is equivalent', () => {
  assert.deepEqual(run([later, fail]), run([fail, later]));
});

test('count failures by execution and distinct leaf', () => {
  const other = { ...fail, leaf: 't2' };
  const result = run([fail, { ...later, status: 'fail' }, other], [...plan, other]);
  assert.equal(result.complete, true);
  assert.equal(result.failedExecutions, 3);
  assert.equal(result.affectedLeaves, 2);
});

for (const [name, events, slots] of [
  ['missing slot', [fail]],
  ['duplicate', [fail, fail, later]],
  ['conflicting duplicate', [pass, fail, later]],
  ['retry presented as repeat', [fail, { ...later, retry: 1 }]],
  ['retry event', [fail, { ...later, kind: 'retry' }]],
  ['implicit slot', [fail, { ...later, slot: undefined }]],
  ['duplicate plan', [fail, later], [...plan, plan[0]]],
  ['unplanned slot', [fail, later, { ...pass, slot: 2 }]],
]) {
  test(name, () => {
    const result = run(events, slots);
    assert.equal(result.complete, false);
    assert.equal(result.fullSuiteRequired, true);
    assert.equal(result.selectionMisses, null);
    assert.equal(result.failedExecutions, 1);
    assert.equal(result.affectedLeaves, 1);
    assert.equal(result.observedFailure, true);
  });
}

test('no inferred schedule or leaked aliases, even for unattributed failures', () => {
  for (const result of [
    plannedRepeats({ events: [fail], exitCode: 1 }),
    run([{ ...fail, leaf: 'raw-name' }], [{ leaf: 'raw-name', slot: 0 }], 1),
    run([{ ...fail, retry: 1 }], plan, 1),
  ]) {
    assert.equal(result.fullSuiteRequired, true);
    assert.equal(result.observedFailure, true);
    assert.equal(result.failedExecutions, 0);
    assert.equal(result.selectionMisses, null);
    assert.doesNotMatch(JSON.stringify(result), /raw-name/);
  }
});
