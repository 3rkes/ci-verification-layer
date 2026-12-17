'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');
const { summarize } = require('./summarize.cjs');

const balanced = Object.freeze({
  numTotalTestSuites: 3,
  numPassedTestSuites: 3,
  numFailedTestSuites: 0,
  numPendingTestSuites: 0,
});

function check(fields, expected, exit = 0) {
  const summary = summarize({ ...balanced, ...fields }, exit);
  assert.deepEqual(summary.diagnostics, expected);
  assert.equal(summary.interruptionCheckPassed, expected.length === 0);
  assert.equal(summary.nativeExit, exit);
  assert.equal(summary.inventoryComplete, null);
  return summary.suites;
}

test('identical counts require explicit false', () => {
  check({ wasInterrupted: false }, []);
  check({ wasInterrupted: true }, ['interrupted']);
  check({}, ['unknown-interruption']);
  check({ wasInterrupted: 'false' }, ['unknown-interruption']);
});

test('shortfall and interruption are independent', () => {
  const partial = { numPassedTestSuites: 2 };
  check({ ...partial, wasInterrupted: false }, ['suite-shortfall']);
  const suites = check({ ...partial, wasInterrupted: true },
    ['interrupted', 'suite-shortfall'], 130);
  assert.deepEqual(suites, { total: 3, passed: 2, failed: 0, pending: 0 });
});

test('pending suites count separately and can expose overcounts', () => {
  const fields = { wasInterrupted: false, numPendingTestSuites: 1 };
  const suites = check({ ...fields, numPassedTestSuites: 2 }, []);
  assert.deepEqual(suites, { total: 3, passed: 2, failed: 0, pending: 1 });
  check(fields, ['suite-overcount']);
});

test('malformed counts remain unknown without erasing other failures', () => {
  for (const key of Object.keys(balanced)) {
    for (const value of [-1, 0.5, '1', undefined, Number.MAX_SAFE_INTEGER + 1]) {
      const suites = check({
        wasInterrupted: false,
        numPassedTestSuites: 2,
        numFailedTestSuites: 1,
        [key]: value,
      }, ['invalid-suite-count'], 1);
      assert.equal(suites.failed, key === 'numFailedTestSuites' ? null : 1);
    }
  }
});

test('interruption preserves observed failures and native exit without reading rows', () => {
  const summary = summarize({
    ...balanced,
    wasInterrupted: true,
    numPassedTestSuites: 1,
    numFailedTestSuites: 1,
    failureMessage: 'RAW_SENTINEL',
    get testResults() { assert.fail('read file or assertion data'); },
  }, 137);
  assert.deepEqual(summary, {
    nativeExit: 137,
    suites: { total: 3, passed: 1, failed: 1, pending: 0 },
    diagnostics: ['interrupted', 'suite-shortfall'],
    interruptionCheckPassed: false,
    inventoryComplete: null,
  });
  assert.ok(!JSON.stringify(summary).includes('RAW_SENTINEL'));
});
