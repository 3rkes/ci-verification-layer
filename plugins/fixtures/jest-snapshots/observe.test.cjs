'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');
const { observe } = require('./observe.cjs');

const green = {
  name: 'synthetic.test.js',
  status: 'passed',
  assertionResults: [{ fullName: 'synthetic example', status: 'passed' }],
};
const obsolete = {
  unchecked: 1,
  uncheckedKeysByFile: [{ filePath: 'synthetic.snap', keys: ['obsolete key'] }],
};

test('snapshotVerdict follows the explicit flag with identical green rows and obsolete keys', () => {
  for (const failure of [true, false]) {
    const result = observe({ testResults: [green], snapshot: { ...obsolete, failure } }, 17);
    assert.deepEqual(result, {
      exitStatus: 17,
      snapshotVerdict: failure ? 'failed' : 'passed',
      suiteCount: 1,
      failedSuiteCount: 0,
      assertionCount: 1,
      failedAssertions: [],
      misses: null,
      runFullSuite: true,
    });
  }
});

test('missing or malformed snapshot verdict stays unknown', () => {
  for (const snapshot of [undefined, null, obsolete, { failure: 'false' }, { failure: 1 }]) {
    const result = observe({ testResults: [green], snapshot }, 0);
    assert.equal(result.snapshotVerdict, 'unknown');
    assert.equal(result.exitStatus, 0);
    assert.equal(result.misses, null);
    assert.equal(result.runFullSuite, true);
  }
});

test('sibling assertion failure keeps its opaque alias alongside a run failure', () => {
  const sibling = {
    status: 'failed',
    assertionResults: [{ fullName: 'synthetic sibling', status: 'failed' }],
  };
  const result = observe({
    testResults: [green, sibling],
    snapshot: { failure: true, unchecked: 0 },
  }, 9);
  assert.equal(result.snapshotVerdict, 'failed');
  assert.equal(result.failedSuiteCount, 1);
  assert.deepEqual(result.failedAssertions, ['a2']);
  assert.equal(result.exitStatus, 9);
  assert.equal(result.misses, null);
});
