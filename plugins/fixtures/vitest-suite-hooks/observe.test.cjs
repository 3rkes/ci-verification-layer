'use strict';

const { test } = require('node:test');
const assert = require('node:assert/strict');
const { observe } = require('./observe.cjs');

test('suiteHooks', () => {
  const leaf = outcome => ({ kind: 'test', name: 'synthetic leaf', outcome });
  const suite = (children, overrides = {}) => ({
    kind: 'suite', name: 'synthetic suite', children,
    beforeAll: 'passed', afterAll: 'passed', ...overrides,
  });
  const green = suite([leaf('passed')]);

  function check(tree, status, hooks, failures) {
    const result = observe(tree, status);
    assert.equal(result.originalExitStatus, status);
    assert.equal(result.hookFailures, hooks);
    assert.equal(result.failedLeaves, failures);
    assert.equal(result.certifiedSuccess, false);
    assert.equal(result.requiresFullSuite, true);
    assert.equal(result.misses, null);
    return result;
  }

  const blocked = suite([leaf('unstarted'), leaf('unstarted')], { beforeAll: 'failed' });
  const mixed = check(suite([blocked, green], { outcome: 'failed' }), 17, 1, 0);
  assert.deepEqual(mixed.suites, [
    { alias: 's1', beforeAll: 'passed', afterAll: 'passed' },
    { alias: 's2', beforeAll: 'failed', afterAll: 'passed' },
    { alias: 's3', beforeAll: 'passed', afterAll: 'passed' },
  ]);
  assert.deepEqual(mixed.leaves, [
    { alias: 't1', suite: 's2', outcome: 'unstarted' },
    { alias: 't2', suite: 's2', outcome: 'unstarted' },
    { alias: 't3', suite: 's3', outcome: 'passed' },
  ]);
  assert.doesNotMatch(JSON.stringify(mixed), /synthetic/);

  const teardown = { afterAll: 'failed' };
  const late = check(suite([leaf('passed')], teardown), 0, 1, 0);
  assert.equal(late.suites[0].afterAll, 'failed');
  assert.equal(late.leaves[0].outcome, 'passed');
  const both = check(suite([leaf('failed')], teardown), 1, 1, 1);
  assert.equal(both.leaves[0].outcome, 'failed');
  check(suite([suite([leaf('failed')])], { outcome: 'failed' }), 1, 0, 1);

  for (const hook of ['beforeAll', 'afterAll']) {
    const partial = { ...green };
    delete partial[hook];
    assert.equal(check(partial, 0, 0, 0).suites[0][hook], 'unresolved');
  }
  check(suite([leaf('failed')], { afterAll: undefined }), 1, 0, 1);
  check(green, 9, 0, 0);
  const success = observe(green, 0);
  assert.equal(success.certifiedSuccess, true);
  assert.equal(success.misses, null);
});
