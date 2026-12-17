'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');
const { observe } = require('./observe.cjs');

const modules = [{ name: 'private-a', outcome: 'passed' }, { name: 'private-b', outcome: 'passed' }];
const errors = [{ message: 'private-message' }, { stack: 'private-stack' }];
const passed = [{ alias: 'm1', outcome: 'passed' }, { alias: 'm2', outcome: 'passed' }];

test('unhandledRunErrors', async t => {
  for (const [name, list, reason, count, success] of [
    ['clean', [], 'passed', 0, true],
    ['two unhandled errors', errors, 'passed', 2, false],
    ['cancelled', [], 'interrupted', 0, false],
    ['missing list', undefined, 'passed', null, false],
  ]) {
    await t.test(name, () => {
      assert.deepEqual(observe(modules, list, reason, 0), {
        cases: passed,
        failedCases: 0,
        unhandledRunErrors: count,
        originalExitStatus: 0,
        certifiedSuccess: success,
        requiresFullSuite: !success,
        misses: success ? 0 : null,
      });
    });
  }
});

test('failed sibling stays separate from run errors', () => {
  const rows = [modules[0], { outcome: 'failed', stack: 'private-stack' }];
  const result = observe(rows, errors, 'failed', 17);
  assert.deepEqual(result.cases, [passed[0], { alias: 'm2', outcome: 'failed' }]);
  assert.equal(result.failedCases, 1);
  assert.equal(result.unhandledRunErrors, 2);
  assert.equal(result.originalExitStatus, 17);
  assert.equal(result.misses, null);
  assert.doesNotMatch(JSON.stringify(result), /private/);
  assert.equal(observe(rows, [], 'passed', 0).certifiedSuccess, false);
});

test('incomplete evidence and nonzero exit fail safe', () => {
  for (const result of [
    observe([], [], 'passed', 0),
    observe([null, ...modules], [], 'passed', 0),
    observe(modules, {}, 'passed', 0),
    observe(modules, [], undefined, 0),
    observe(modules, [], 'passed', 9),
  ]) {
    assert.equal(result.requiresFullSuite, true);
    assert.equal(result.misses, null);
  }
});
