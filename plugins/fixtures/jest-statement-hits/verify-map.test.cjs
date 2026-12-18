'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');
const { verifyMap } = require('./verify-map.cjs');

function span(line, column, endLine, endColumn) {
  return { start: { line, column }, end: { line: endLine, column: endColumn } };
}

function sample() {
  return {
    scope: 'isolated',
    assertions: [{ status: 'failed' }],
    coverage: {
      f2: {
        statementMap: { last: span(5, 0, 5, 8), first: span(2, 1, 2, 7) },
        s: { first: 0, last: 0 },
      },
      f1: {
        statementMap: { last: span(3, 2, 4, 6), first: span(1, 0, 1, 5) },
        s: { first: 2, last: 1 },
      },
    },
  };
}

test('statement map integrity', () => {
  function check(input, hits, message) {
    assert.deepEqual(verifyMap(input, 17), {
      exitStatus: 17, failedAssertions: ['a1'], hits, misses: null, runFullSuite: true,
    }, message);
  }

  check(sample(), ['f1'], 'reordered files, locations and counters');
  for (const alias of ['f2', 'f1']) {
    const input = sample();
    const file = input.coverage[alias];
    // Dropping both keeps the reported IDs consistent with each other.
    delete file.statementMap.last;
    delete file.s.last;
    check(input, null, `omitted statement in ${alias}`);
  }

  const shifted = sample();
  shifted.coverage.f2.statementMap.first.end.column++;
  check(shifted, null, 'shifted span under the same ID');

  const foreign = sample();
  foreign.coverage.f2.path = 'foreign';
  check(foreign, null, 'foreign path under a known alias');

  const extra = sample();
  extra.coverage.foreign = extra.coverage.f1;
  check(extra, null, 'foreign file');

  const missing = sample();
  delete missing.coverage.f1.s.first;
  check(missing, null, 'missing counter');
});
