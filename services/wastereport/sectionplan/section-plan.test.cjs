'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');
const { planSections } = require('./section-plan.cjs');

const first = { cohortId: 'a', startUtc: '2026-01-01T00:00:00Z', endUtc: '2026-01-02T00:00:00Z' };
const next = { cohortId: 'a', startUtc: first.endUtc, endUtc: '2026-01-03T00:00:00Z' };
const other = { ...first, cohortId: 'b' };
const section = (sectionId, coverage) => ({ sectionId, coverage });

test('shuffled metrics yield one entry per section, weakest first with ID ties, without mutation', () => {
  const rows = [
    section('z', 'partial'), section('b', 'complete'), section('a', 'complete'),
    section('z', 'missing'), section('c', 'partial'), section('b', 'partial'),
    section('y', 'missing'), section('d', 'complete'),
  ].map((row, metricId) => Object.freeze({ ...first, ...row, metricId }));
  const expected = [{ ...first, sections: [
    section('y', 'missing'), section('z', 'missing'), section('b', 'partial'),
    section('c', 'partial'), section('a', 'complete'), section('d', 'complete'),
  ] }];
  for (const input of [rows, rows.toReversed(), [3, 1, 7, 6, 4, 2, 5, 0].map(i => rows[i])]) {
    assert.deepEqual(planSections(Object.freeze(input)), expected);
  }
});

test('missing evidence stays within its cohort and window, measured zero stays complete', () => {
  const complete = section('usage', 'complete');
  const missing = section('usage', 'missing');
  const longer = { ...first, endUtc: next.endUtc };
  assert.deepEqual(planSections([
    { ...other, ...complete, value: 5 },
    { ...next, ...complete, value: 0 },
    { ...longer, ...complete, value: 8 },
    { ...first, ...complete, value: 3 },
    { ...first, ...missing, value: null },
  ]), [
    { ...first, sections: [missing] },
    { ...longer, sections: [complete] },
    { ...next, sections: [complete] },
    { ...other, sections: [complete] },
  ]);
});

test('empty input yields an empty plan', () => {
  assert.deepEqual(planSections([]), []);
});

test('unknown coverage cannot become a section state', () => {
  assert.throws(() => planSections([{ ...first, ...section('usage', 'unknown') }]), TypeError);
});
