import assert from 'node:assert/strict';
import test from 'node:test';
import { summarize } from './scope.mjs';

const intended = {
  repository: 'fixture/example',
  start: '2026-11-01T00:00:00Z',
  end: '2026-12-01T00:00:00Z',
};
const full = { ...intended, filters: [] };
const filtered = (filter) => ({ ...full, filters: [filter] });

// Independently measured synthetic jobs: 2 and 5 minutes on successful runs,
// 3 minutes on a failed run. All observations belong to the intended cohort.
const cases = [
  ['verified unfiltered full scope', full, true, [2, 3, 5], 10, 10],
  ['exhausted successful-only', filtered('successful-only'), true, [2, 5], 7, null],
  ['exhausted one-branch', filtered('one-branch'), true, [2, 3], 5, null],
  ['exhausted one-workflow', filtered('one-workflow'), true, [5], 5, null],
  ['missing query scope', undefined, true, [2], 2, null],
  ['missing filter evidence', { ...intended }, true, [3], 3, null],
  ['exhausted empty narrow scope', filtered('one-workflow'), true, [], 0, null],
  ['valid bound exact-empty full scope', full, true, [], 0, 0],
  ['different repository', { ...full, repository: 'fixture/other' }, true, [], 0, null],
  ['different window start', { ...full, start: '2026-11-02T00:00:00Z' }, true, [], 0, null],
  ['different window end', { ...full, end: '2026-11-30T00:00:00Z' }, true, [], 0, null],
  ['unverified exhaustion on full scope', full, false, [2], 2, null],
];

for (const [label, request, exhausted, observed, subtotal, total] of cases) {
  test(`${label}: observed ${subtotal} min, total ${total ?? 'unknown'}`, () => {
    assert.deepEqual(summarize(intended, request, exhausted, observed), {
      kind: total === null ? 'partial' : 'complete', subtotal, total,
    });
  });
}

const invalidCases = [
  ['both sides missing repository and window on empty input', {}, { filters: [] }, [], 0],
  ['absent intended scope', undefined, full, [2], 2],
  ['matching missing repository', { ...intended, repository: undefined }],
  ['matching invalid repository', { ...intended, repository: 'fixture/ ' }],
  ['matching missing window start', { ...intended, start: undefined }],
  ['matching missing window end', { ...intended, end: undefined }],
  ['matching impossible calendar date', { ...intended, start: '2026-02-29T00:00:00Z' }],
  ['matching non-UTC timestamp', { ...intended, end: '2026-12-01T01:00:00+01:00' }],
  ['matching reversed window', { ...intended, start: intended.end, end: intended.start }],
  ['matching zero-length window', { ...intended, end: intended.start }],
  ['observed request missing end', intended, { ...full, end: undefined }],
];

for (const [label, target, request = { ...target, filters: [] }, observed = [2, 5], subtotal = 7] of invalidCases) {
  test(`${label}: partial, observed ${subtotal} min, total unknown`, () => {
    assert.deepEqual(summarize(target, request, true, observed), {
      kind: 'partial', subtotal, total: null,
    });
  });
}
