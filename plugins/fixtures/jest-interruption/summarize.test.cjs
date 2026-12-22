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

const ordinaryFailure = {
  ...balanced, numPassedTestSuites: 2, numFailedTestSuites: 1, wasInterrupted: false,
};

test('explicit balanced suite counts preserve an ordinary failure', () => {
  assert.deepEqual(check(ordinaryFailure, [], 1), { total: 3, passed: 2, failed: 1, pending: 0 });
});

for (const presence of ['absent', 'inherited']) {
  for (const key of Object.keys(ordinaryFailure)) {
    test(`${presence} ${key} cannot certify suite completion`, () => {
      const fields = { ...ordinaryFailure };
      delete fields[key];
      if (presence === 'inherited') {
        Object.setPrototypeOf(fields, { [key]: ordinaryFailure[key] });
      }

      const summary = summarize(fields, 1);
      assert.deepEqual(summary.diagnostics,
        [key === 'wasInterrupted' ? 'unknown-interruption' : 'invalid-suite-count']);
      assert.equal(summary.interruptionCheckPassed, false);
      assert.equal(summary.suites.failed, key === 'numFailedTestSuites' ? null : 1);
      assert.equal(summary.nativeExit, 1);
      assert.equal(summary.inventoryComplete, null);
    });
  }
}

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

const assertionCounts = Object.freeze({
  numTotalTests: 7,
  numPassedTests: 3,
  numFailedTests: 1,
  numPendingTests: 2,
  numTodoTests: 1,
});

function checkAssertions(fields, diagnostics, exit = 1) {
  const summary = summarize({
    ...balanced,
    wasInterrupted: false,
    ...fields,
    get testResults() { assert.fail('read file rows'); },
    get assertionResults() { assert.fail('read assertion rows'); },
  }, exit);
  assert.deepEqual(summary.diagnostics, diagnostics);
  assert.equal(summary.interruptionCheckPassed, diagnostics.length === 0);
  assert.equal(summary.nativeExit, exit);
  assert.equal(summary.inventoryComplete, null);
  return summary;
}

test('balanced suites can hide assertion shortfalls and overcounts', () => {
  checkAssertions({ ...assertionCounts, numTotalTests: 8 }, ['assertion-shortfall'], 0);
  checkAssertions({ ...assertionCounts, numTotalTests: 6 }, ['assertion-overcount']);
});

test('pending and todo each count once and remain separate from tested outcomes', () => {
  assert.deepEqual(checkAssertions(assertionCounts, []).assertions,
    { total: 7, passed: 3, failed: 1, pending: 2, todo: 1 });
});

test('missing assertion counters stay unknown even when known counts balance', () => {
  assert.equal(checkAssertions({}, []).assertions, undefined);
  for (const key of Object.keys(assertionCounts)) {
    const fields = { ...assertionCounts, numTotalTests: 6 };
    delete fields[key];
    const { assertions } = checkAssertions(fields, ['unknown-assertion-count']);
    assert.equal(Object.values(assertions).filter(value => value === null).length, 1);
    assert.equal(assertions.failed, key === 'numFailedTests' ? null : 1);
  }
});

test('invalid assertion counters leave known suite and assertion failures intact', () => {
  for (const key of Object.keys(assertionCounts)) {
    for (const value of [-1, 0.5, '1', null, undefined, NaN, Infinity, Number.MAX_SAFE_INTEGER + 1]) {
      const summary = checkAssertions({
        ...assertionCounts, [key]: value, numPassedTestSuites: 2, numFailedTestSuites: 1,
      }, ['invalid-assertion-count']);
      assert.equal(summary.suites.failed, 1);
      assert.equal(summary.assertions.failed, key === 'numFailedTests' ? null : 1);
    }
  }
});

test('assertion reconciliation preserves interruption and suite diagnostics without reading rows', () => {
  const summary = checkAssertions({
    ...assertionCounts, wasInterrupted: true, numPassedTestSuites: 2, numTotalTests: 8,
  }, ['interrupted', 'suite-shortfall', 'assertion-shortfall'], 137);
  assert.equal(summary.assertions.failed, 1);
  checkAssertions({ ...assertionCounts, wasInterrupted: undefined }, ['unknown-interruption']);
});
