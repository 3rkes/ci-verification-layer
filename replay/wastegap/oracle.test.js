import assert from 'node:assert/strict';
import test from 'node:test';
import { summarize } from './oracle.js';

const row = (job, seconds, start = 10) => ({ run: 1, attempt: 1, job, start, seconds });
const page = (jobs, next = null) => ({ jobs, next });
const search = jobs => ({ pages: { first: page(jobs) }, pageLimit: 2 });
function synthetic() {
  const first = row(1, 60);
  return { from: 10, to: 20, retentionKnown: true, partitions: [],
    search: { pageLimit: 2, pages: {
      first: page([first, row(2, 0)], 'second'),
      second: page([first, row(3, 30)])
    } }
  };
}

test('complete two-page control and missing duration over an exhaustive roster', () => {
  const f = synthetic();
  assert.deepEqual(summarize(f), { known: 3, unresolved: 0, measured: 3,
    observedSeconds: 90, fullSeconds: 90, actualBilling: null, cohortReasons: [], durationReasons: [] });
  f.search.pages.second.jobs[1].seconds = null;
  assert.deepEqual(summarize(f), { known: 3, unresolved: 0, measured: 2,
    observedSeconds: 60, fullSeconds: null, actualBilling: null, cohortReasons: [],
    durationReasons: ['unavailable-duration'] });
});

test('lost page and unresolved continuation preserve first-page observations', () => {
  for (const reason of ['lost-page', 'pagination-cap']) {
    const f = synthetic();
    if (reason === 'lost-page') delete f.search.pages.second;
    else f.search.pageLimit = 1;
    const result = summarize(f);
    assert.deepEqual(result.cohortReasons, [reason]);
    assert.deepEqual(result.durationReasons, []);
    assert.equal(result.measured, 2);
    assert.equal(result.observedSeconds, 60);
    assert.equal(result.fullSeconds, null);
  }
});

test('conflicting terminal deliveries withdraw only that duration in either order', () => {
  const f = synthetic();
  f.search.pages.second = page([row(1, 60), row(2, 9), row(3, null)]);
  const expected = { known: 3, unresolved: 0, measured: 1, observedSeconds: 60,
    fullSeconds: null, actualBilling: null, cohortReasons: [],
    durationReasons: ['conflicting-duration', 'unavailable-duration'] };
  assert.deepEqual(summarize(f), expected);
  f.search.pages.first.jobs[1].seconds = 9;
  f.search.pages.second.jobs[1].seconds = 0;
  assert.deepEqual(summarize(f), expected);
});

test('empty history requires coverage and retention evidence', () => {
  const f = { ...synthetic(), search: search([]) };
  assert.equal(summarize(f).fullSeconds, 0);
  f.retentionKnown = false;
  assert.deepEqual(summarize(f).cohortReasons, ['retention-unknown']);
  assert.equal(summarize(f).observedSeconds, null);
  assert.equal(summarize(f).fullSeconds, null);
});

test('job starts use half-open bounds and retries retain distinct identities', () => {
  const f = synthetic();
  f.search = search([row(1, 60), { ...row(1, 12), attempt: 2 }, row(2, 20, 20), row(3, 7, null)]);
  const r = summarize(f);
  assert.deepEqual(r.cohortReasons, ['uncertain-start']);
  assert.deepEqual([r.known, r.unresolved, r.measured, r.observedSeconds, r.fullSeconds], [2, 1, 2, 72, null]);
});

test('terminal 1000-result search requires independently exhaustive sub-cap partitions', () => {
  const rows = Array.from({ length: 1000 }, (_, i) => row(i, 1, i < 500 ? 10 : 15));
  const f = { ...synthetic(), search: search(rows) };
  const capped = summarize(f);
  assert.deepEqual(capped.cohortReasons, ['search-result-cap']);
  assert.equal(capped.observedSeconds, 1000);
  assert.equal(capped.fullSeconds, null);
  f.partitions = [{ from: 10, to: 15, search: search(rows.slice(0, 500)) },
    { from: 15, to: 20, search: search([...rows.slice(500), row(1000, null, 19)]) }];
  const covered = summarize(f);
  assert.deepEqual(covered.cohortReasons, []);
  assert.deepEqual(covered.durationReasons, ['unavailable-duration']);
  assert.deepEqual([covered.known, covered.measured, covered.observedSeconds, covered.fullSeconds],
    [1001, 1000, 1000, null]);
  f.partitions.pop();
  assert.deepEqual(summarize(f).cohortReasons, ['search-result-cap']);
});

function partitionControl() {
  const rows = Array.from({ length: 1000 }, (_, i) => row(i, 1, i < 500 ? 10 : 15));
  return { ...synthetic(), search: search(rows), partitions: [
    { from: 10, to: 15, search: search(rows.slice(0, 500)) },
    { from: 15, to: 20, search: search(rows.slice(500)) }
  ] };
}

test('a partition cannot certify a row at its exclusive end or with unknown start', () => {
  for (const start of [15, null]) {
    const f = partitionControl();
    // A valid delivery also exists: the malformed copy alone invalidates coverage.
    f.partitions[0].search.pages.first.jobs.push(row(500, 1, start));
    const result = summarize(f);
    assert.deepEqual(result.cohortReasons, ['invalid-partition-start']);
    assert.deepEqual([result.measured, result.observedSeconds, result.fullSeconds], [1000, 1000, null]);
  }
});

test('broad-only known execution contradicts an otherwise exhaustive partition roster', () => {
  const f = partitionControl();
  assert.equal(summarize(f).fullSeconds, 1000);
  f.partitions[1].search.pages.first.jobs.shift();
  const result = summarize(f);
  assert.deepEqual(result.cohortReasons, ['missing-partition-member']);
  assert.deepEqual([result.known, result.measured, result.observedSeconds, result.fullSeconds],
    [1000, 1000, 1000, null]);
});
