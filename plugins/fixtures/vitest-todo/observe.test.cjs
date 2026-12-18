'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');
const { observe } = require('./observe.cjs');

test('todo declarations versus runtime skips', async (t) => {
  const declarations = [
    { id: 'future', mode: 'todo' },
    { id: 'current', mode: 'run' },
  ];
  const pass = { id: 'current', status: 'pass' };
  const expected = {
    todos: ['future'],
    skips: [],
    failures: [],
    missing: [],
    complete: true,
    runFullSuite: false,
    selectionMisses: null,
  };
  const incomplete = { ...expected, complete: false, runFullSuite: true };

  await t.test('todo without execution', () => {
    assert.deepEqual(observe(declarations, [pass]), expected);
  });

  await t.test('explicit runtime skip', () => {
    const skip = { id: 'current', reason: 'feature disabled' };
    assert.deepEqual(observe(declarations, [{ ...skip, status: 'skip' }]),
      { ...expected, skips: [skip] });
  });

  await t.test('missing runnable result', () => {
    assert.deepEqual(observe(declarations, []), { ...incomplete, missing: ['current'] });
  });

  await t.test('relabeled runnable', () => {
    assert.deepEqual(observe(declarations, [{ id: 'current', status: 'todo' }]),
      { ...incomplete, missing: ['current'] });
  });

  await t.test('unexpectedly executed todo', () => {
    assert.deepEqual(observe(declarations, [pass, { id: 'future', status: 'pass' }]),
      incomplete);
  });

  await t.test('failed sibling', () => {
    const fail = { id: 'current', status: 'fail' };
    assert.deepEqual(observe(declarations, [fail]), { ...expected, failures: ['current'] });
    assert.deepEqual(observe(declarations, [{ id: 'future', status: 'pass' }, fail]),
      { ...incomplete, failures: ['current'] });
  });

  await t.test('skip without a reason', () => {
    assert.deepEqual(observe(declarations, [{ id: 'current', status: 'skip' }]),
      { ...incomplete, missing: ['current'] });
  });
});
