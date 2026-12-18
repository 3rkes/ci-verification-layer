'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');
const { expectedFailureStatus, observe } = require('./observe.cjs');

for (const failing of [true, false]) {
  for (const status of ['passed', 'failed']) {
    test(`keeps finalized ${status} with failing=${failing}`, () => {
      assert.equal(expectedFailureStatus({ failing, status }), status);
    });
  }
}

test('mixed evidence retains both failures, order and exit without leaking metadata', () => {
  const result = observe(17, [
    { status: 'failed', failing: true, title: 'synthetic title' },
    { status: 'pending', failing: true },
    { failing: true },
    { status: 'passed', failing: true },
    { status: 'failed', failureMessages: ['synthetic message'] },
  ]);
  assert.deepEqual(result, {
    exitCode: 17,
    results: [
      { alias: 'a1', status: 'failed' },
      { alias: 'a2', status: 'pending' },
      { alias: 'a3', status: 'unknown' },
      { alias: 'a4', status: 'passed' },
      { alias: 'a5', status: 'failed' },
    ],
    failures: ['a1', 'a5'],
    selectionMisses: 'unknown',
    fallback: 'full-suite',
  });
});

test('zero exit cannot erase a finalized failure', () => {
  const result = observe(0, [{ failing: true, status: 'failed' }]);
  assert.equal(result.exitCode, 0);
  assert.deepEqual(result.failures, ['a1']);
});

test('green, absent and incomplete evidence never establish zero misses', () => {
  for (const input of [[{ status: 'passed' }], [], undefined, [null, { status: 'other' }]]) {
    const result = observe(0, input);
    assert.equal(result.selectionMisses, 'unknown');
    assert.equal(result.fallback, 'full-suite');
    assert.deepEqual(result.failures, []);
  }
  assert.equal(expectedFailureStatus({ status: 'other' }), 'unknown');
});
