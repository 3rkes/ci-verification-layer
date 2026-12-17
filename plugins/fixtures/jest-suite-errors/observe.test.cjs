'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');
const { observe } = require('./observe.cjs');

const message = 'MESSAGE_SENTINEL';
const stack = 'STACK_SENTINEL';

function file(name, fullName, status) {
  return {
    name, status,
    assertionResults: [{
      fullName, status,
      failureMessages: status === 'failed' ? [message, stack] : [],
    }],
  };
}

const first = file('f1', 'c1', 'passed');
const second = file('f2', 'c2', 'passed');
const sibling = file('f2', 'c2', 'failed');
const loadError = {
  name: 'f1', status: 'failed', assertionResults: [],
  testExecError: { message, stack },
};
const afterAll = { ...first, status: 'failed', message, stack };
const pass1 = { alias: 'c1', status: 'passed' };
const pass2 = { alias: 'c2', status: 'passed' };
const fail2 = { alias: 'c2', status: 'failed' };

function check(testResults, nativeStatus, cases, complete = false) {
  const run = { testResults, nativeStatus };
  const before = structuredClone(run);
  const result = observe(run);
  assert.deepEqual(run, before);
  assert.deepEqual(result, { nativeStatus, cases, complete, misses: null });
  assert.doesNotMatch(JSON.stringify(result), /MESSAGE_SENTINEL|STACK_SENTINEL/);
}

test('two clean files reconcile', () => {
  check([first, second], 0, [pass1, pass2], true);
});

test('an ordinary assertion failure explains the native failure', () => {
  check([first, sibling], 1, [pass1, fail2], true);
});

test('a load error contributes no invented case', () => {
  check([loadError, second], 1, [pass2]);
  check([loadError, sibling], 1, [fail2]);
});

test('a failed afterAll leaves passing rows and sibling failures intact', () => {
  check([afterAll, second], 1, [pass1, pass2]);
  check([afterAll, sibling], 1, [pass1, fail2]);
});

test('execution errors remain unresolved even with matching rows', () => {
  check([{ ...first, testExecError: { message, stack } }, second], 0, [pass1, pass2]);
});

test('missing, duplicate, unknown and contradictory evidence stays unresolved', () => {
  check([first], 0, [pass1]);
  check([first, second, second], 0, [pass1, pass2]);
  check([file('f1', 'c1', 'unknown'), sibling], 1, [fail2]);
  check([file('f1', message, 'passed'), second], 0, [pass2]);
  check([first, second], 1, [pass1, pass2]);
});
