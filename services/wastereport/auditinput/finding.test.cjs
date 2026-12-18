'use strict';

const { test } = require('node:test');
const assert = require('node:assert/strict');
const { BuildFindingInput } = require('.');

const complete = {
  attribution: { complete: true, observedJobs: 3 },
  accounting: { complete: true, jobMs: 4500, estimatedCents: 2 },
  retry: { lower_ms: 0, exact_ms: 0 },
  queue: { complete: true, ms: 0 },
};

const unknownMs = { state: 'unknown', unit: 'ms', value: null };
const incompleteMs = { state: 'incomplete', unit: 'ms', value: null };
const zero = { state: 'measured', unit: 'ms', value: 0 };
const unknownCost = { state: 'unknown', unit: 'USD cents', value: null };
const estimate = { state: 'estimated', unit: 'USD cents', value: 2 };

test('TestFindingInputKnownness', async t => {
  await t.test('complete with verified first attempts', () => {
    assert.deepEqual(BuildFindingInput(complete), {
      scope: 'complete',
      jobs: { state: 'measured', unit: 'jobs', value: 3 },
      jobTime: { state: 'measured', unit: 'ms', value: 4500 },
      queueTime: zero,
      retryLowerBound: { state: 'lower_bound', unit: 'ms', value: 0 },
      retryTime: zero,
      observedCost: estimate,
      actualBilled: unknownCost,
    });
  });

  await t.test('partial traversal retains observed evidence only', () => {
    assert.deepEqual(BuildFindingInput({
      ...complete,
      attribution: { complete: false, observedJobs: 3 },
      retry: { lower_ms: 750, exact_ms: null },
    }), {
      scope: 'partial',
      jobs: { state: 'incomplete', unit: 'jobs', value: null },
      jobTime: incompleteMs,
      queueTime: incompleteMs,
      retryLowerBound: { state: 'lower_bound', unit: 'ms', value: 750 },
      retryTime: incompleteMs,
      observedCost: estimate,
      actualBilled: unknownCost,
    });
  });

  await t.test('retry time cannot exceed complete job time', () => {
    const report = ms => BuildFindingInput({
      ...complete,
      accounting: { complete: true, jobMs: 1000 },
      retry: { lower_ms: ms, exact_ms: ms },
    });
    const equal = report(1000);
    assert.deepEqual(equal.retryTime, { state: 'measured', unit: 'ms', value: 1000 });
    assert.deepEqual(equal.retryLowerBound, { state: 'lower_bound', unit: 'ms', value: 1000 });

    const impossible = report(1001);
    assert.deepEqual(impossible.retryTime, unknownMs);
    assert.deepEqual(impossible.retryLowerBound, unknownMs);
  });

  await t.test('an estimate requires attribution scope', () => {
    const result = BuildFindingInput({ accounting: complete.accounting });
    assert.equal(result.scope, 'missing');
    assert.deepEqual(result.observedCost, unknownCost);
  });

  await t.test('missing evidence preserves units', () => {
    assert.deepEqual(BuildFindingInput({}), {
      scope: 'missing',
      jobs: { state: 'unknown', unit: 'jobs', value: null },
      jobTime: unknownMs,
      queueTime: unknownMs,
      retryLowerBound: unknownMs,
      retryTime: unknownMs,
      observedCost: unknownCost,
      actualBilled: unknownCost,
    });
  });

  await t.test('only exhaustive empty traversal proves zero jobs', () => {
    for (const exhaustive of [false, true]) {
      const result = BuildFindingInput({
        attribution: { complete: exhaustive, observedJobs: 0 },
      });
      assert.deepEqual(result.jobs, exhaustive
        ? { state: 'measured', unit: 'jobs', value: 0 }
        : { state: 'incomplete', unit: 'jobs', value: null });
      assert.deepEqual(result.retryTime, unknownMs);
    }
  });

  await t.test('complete membership alone cannot certify timing or retries', () => {
    const gaps = BuildFindingInput({
      ...complete,
      accounting: { complete: false, jobMs: 0 },
      queue: { complete: false, ms: 0 },
    });
    assert.deepEqual(gaps.jobTime, incompleteMs);
    assert.deepEqual(gaps.queueTime, incompleteMs);
    assert.deepEqual(gaps.retryTime, incompleteMs);

    // 750 retry + 2500 first + 1250 unattributed milliseconds.
    const mixed = BuildFindingInput({
      ...complete, retry: { lower_ms: 750, exact_ms: null },
    });
    assert.deepEqual(mixed.retryLowerBound, { state: 'lower_bound', unit: 'ms', value: 750 });
    assert.deepEqual(mixed.retryTime, incompleteMs);
    const unresolved = BuildFindingInput({
      ...complete, retry: { lower_ms: 0, exact_ms: null },
    });
    assert.deepEqual(unresolved.retryLowerBound, { state: 'lower_bound', unit: 'ms', value: 0 });
    assert.deepEqual(unresolved.retryTime, incompleteMs);
  });
});
