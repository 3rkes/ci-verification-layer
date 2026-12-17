'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');
const { observe } = require('./observe.cjs');

const shared = {
  moduleId: 'spec/shared.test.ts',
  titles: ['basket', 'empty', 'has no items'],
};
const browser = { ...shared, projectName: 'synthetic-browser', state: 'passed' };
const server = { ...shared, projectName: 'synthetic-server', state: 'failed' };

function expected(nativeStatus, first, second, complete = false) {
  return {
    nativeStatus,
    outcomes: [
      { alias: 'a73f', state: first },
      { alias: 'b921', state: second },
    ],
    complete,
    misses: null,
  };
}

test('shared path and nested titles resolve by project in either order', () => {
  const both = expected(1, 'passed', 'failed', true);
  assert.deepEqual(observe([browser, server], 1), both);
  assert.deepEqual(observe([server, browser], 1), both);
  assert.deepEqual(observe([
    { ...server, state: 'passed' },
    { ...browser, state: 'failed' },
  ], 1), expected(1, 'failed', 'passed', true));
});

test('missing and unapproved projects cannot borrow either slot', () => {
  for (const other of [
    { ...shared, state: 'passed' },
    { ...server, projectName: 'synthetic-other' },
  ]) {
    assert.deepEqual(observe([other], 0), expected(0, 'unknown', 'unknown'));
    assert.deepEqual(observe([browser, other], 0), expected(0, 'passed', 'unknown'));
    assert.deepEqual(observe([other, server], 1), expected(1, 'unknown', 'failed'));
    assert.deepEqual(observe([server, other, browser], 1), expected(1, 'passed', 'failed'));
  }
});

test('partial and mismatched observations preserve the native exit status', () => {
  assert.deepEqual(observe([], 0), expected(0, 'unknown', 'unknown'));
  assert.deepEqual(observe([server], 17), expected(17, 'unknown', 'failed'));
  for (const change of [
    { moduleId: 'spec/other.test.ts' },
    { titles: ['basket empty', 'has no items'] },
    { state: 'pending' },
  ]) {
    assert.deepEqual(observe([browser, { ...server, ...change }], 0),
      expected(0, 'passed', 'unknown'));
  }
});

test('conflicting deliveries leave the affected alias unresolved', () => {
  const conflict = { ...browser, state: 'failed' };
  for (const pair of [[browser, conflict], [conflict, browser]]) {
    assert.deepEqual(observe([...pair, server], 1), expected(1, 'unknown', 'failed'));
  }
});

test('a native status disagreement cannot certify completeness', () => {
  assert.deepEqual(observe([browser, server], 0), expected(0, 'passed', 'failed'));
  assert.deepEqual(observe([browser, { ...server, state: 'passed' }], 1),
    expected(1, 'passed', 'passed'));
});
