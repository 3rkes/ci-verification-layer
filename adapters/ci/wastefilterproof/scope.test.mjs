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
  ['verified empty full scope', full, true, [], 0, 0],
  ['different repository', { ...full, repository: 'fixture/other' }, true, [], 0, null],
  ['different window start', { ...full, start: intended.end }, true, [], 0, null],
  ['different window end', { ...full, end: intended.start }, true, [], 0, null],
  ['unverified exhaustion on full scope', full, false, [2], 2, null],
];

for (const [label, request, exhausted, observed, subtotal, total] of cases) {
  test(`${label}: observed ${subtotal} min, total ${total ?? 'unknown'}`, () => {
    assert.deepEqual(summarize(intended, request, exhausted, observed), { subtotal, total });
  });
}
