import assert from 'node:assert/strict';
import test from 'node:test';
import { Reason, traverse } from './cutoff.mjs';

const lower = Date.parse('2026-01-02T00:00:00Z');
const upper = Date.parse('2026-01-03T00:00:00Z');
const expected = new Map([
  ['runs', ['queued', 'today', 'older']],
  ['runs/queued/attempts', ['1']],
  ['runs/queued/attempts/1/jobs', ['at-lower']],
  ['runs/today/attempts', ['1']],
  ['runs/today/attempts/1/jobs', ['at-upper']],
  ['runs/older/attempts', ['1']],
  ['runs/older/attempts/1/jobs', []],
]);

function fixture({ creationFilter = false, unresolved = false, cap = 7 } = {}) {
  const runs = [
    { id: 'queued', created: '2026-01-01T22:00:00Z' },
    { id: 'today', created: '2026-01-02T01:00:00Z' },
    { id: 'older', created: '2025-12-31T00:00:00Z' },
  ];
  const pages = new Map([
    ['runs', creationFilter ? runs.filter(run => {
      const time = Date.parse(run.created);
      return lower <= time && time < upper;
    }) : runs],
    ['runs/queued/attempts', [{ id: '1' }]],
    ['runs/queued/attempts/1/jobs', [{ id: 'at-lower', started: '2026-01-02T00:00:00Z' }]],
    ['runs/today/attempts', [{ id: '1' }]],
    ['runs/today/attempts/1/jobs', [{ id: 'at-upper', started: '2026-01-03T00:00:00Z' }]],
    ['runs/older/attempts', unresolved ? undefined : [{ id: '1' }]],
    ['runs/older/attempts/1/jobs', []],
  ]);
  const calls = [];
  const result = traverse({ lower, upper, expected, cap, read(path) {
    calls.push(path);
    assert.ok(calls.length <= cap);
    return pages.get(path);
  } });
  assert.deepEqual(result.requests, calls);
  return result;
}

test('older queued job starts at lower bound and upper-bound job is excluded', () => {
  const result = fixture();
  assert.deepEqual(result.jobs, ['at-lower']);
  assert.deepEqual(result.requests, [...expected.keys()]);
  assert.deepEqual(result.reasons, []);
  assert.equal(result.complete, true);
});

test('naive run-creation cutoff returns an empty unverifiable cohort', () => {
  const result = fixture({ creationFilter: true });
  assert.deepEqual(result.jobs, []);
  assert.equal(result.requests.length, 3);
  assert.deepEqual(result.reasons, [Reason.runs]);
  assert.equal(result.complete, false);
});

test('unresolved older attempt inventory preserves the known lower-bound job', () => {
  const result = fixture({ unresolved: true });
  assert.deepEqual(result.jobs, ['at-lower']);
  assert.equal(result.requests.length, 6);
  assert.deepEqual(result.reasons, [Reason.attempts]);
  assert.equal(result.complete, false);
});

test('request cap before the final jobs path preserves partial evidence', () => {
  const result = fixture({ cap: 6 });
  assert.deepEqual(result.jobs, ['at-lower']);
  assert.equal(result.requests.length, 6);
  assert.deepEqual(result.reasons, [Reason.cap]);
  assert.equal(result.complete, false);
});
