'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');
const { statementHits } = require('./observe.cjs');

function file(s) {
  const location = { start: { line: 7, column: 0 }, end: { line: 7, column: 5 } };
  return { statementMap: { first: location, last: location }, s };
}

function sample() {
  return {
    scope: 'isolated',
    assertions: [{ status: 'failed', title: 'synthetic assertion' }],
    coverage: {
      f2: file({ last: 0, first: 0 }),
      f1: file({ last: 2, first: 1 }),
    },
  };
}

function check(input, hits) {
  assert.deepEqual(statementHits(input, 17), {
    exitStatus: 17, failedAssertions: ['a1'], hits, misses: null, runFullSuite: true,
  });
}

test('statementHits', () => {
  const input = sample();
  check(input, ['f1']);
  input.coverage.f2.s.first = 1;
  check(input, ['f1', 'f2']);

  // Identical locations give no evidence of execution.
  input.coverage.f1.s = { first: 0, last: 0 };
  input.coverage.f2.s.first = 0;
  input.assertions[0].status = 'passed';
  assert.deepEqual(statementHits(input, 0), {
    exitStatus: 0, failedAssertions: [], hits: [], misses: null, runFullSuite: true,
  });

  // A valid hit in f1 must never survive an invalid f2.
  for (const s of [
    { first: 1 }, { first: 1, last: 0, extra: 0 }, { first: 1, other: 0 },
    ...[-1, 0.5, '1', true, null, NaN, Infinity, 2 ** 53].map(last => ({ first: 1, last })),
  ]) {
    const invalid = sample();
    invalid.coverage.f2.s = s;
    check(invalid, null);
  }

  for (const evidence of [null, {}, { statementMap: {}, s: {} },
    { statementMap: [], s: [] }, { statementMap: { first: {} } }]) {
    const invalid = sample();
    invalid.coverage.f2 = evidence;
    check(invalid, null);
  }

  const { f1, f2 } = sample().coverage;
  for (const coverage of [null, { f1 }, { f1, f2, extra: f1 }, { f1, other: f2 }]) {
    check({ ...sample(), coverage }, null);
  }
  check({ ...sample(), scope: 'suite' }, null);
  check({ ...sample(), scope: undefined }, null);
  const multiple = sample();
  multiple.assertions.push({ status: 'passed' });
  check(multiple, null);
});
