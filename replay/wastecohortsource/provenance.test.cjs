const { test } = require('node:test');
const assert = require('node:assert/strict');

// Each marker is a fictional traversal receipt for the named source.
function compare(left, right) {
  const sources = [left, right];
  const complete = sources.every(source =>
    source.receipt?.source === source.name && source.receipt?.terminal === true
  );
  const observed = [...new Set(sources.flatMap(source => source.ids))].sort();
  return { observed, completeness: complete ? 'verified' : 'unknown',
    cohortSize: complete ? observed.length : null };
}

const a = { name: 'roster', ids: ['run-7'], receipt: { source: 'roster', terminal: true } };
const b = { name: 'ledger', ids: ['run-7'], receipt: { source: 'ledger', terminal: true } };

test('matching identifiers with two terminal receipts verify the cohort', () => {
  assert.deepEqual(compare(a, b), { observed: ['run-7'], completeness: 'verified', cohortSize: 1 });
});

test('matching identifiers without the ledger receipt retain the observation', () => {
  assert.deepEqual(compare(a, { ...b, receipt: undefined }),
    { observed: ['run-7'], completeness: 'unknown', cohortSize: null });
});

test('a copied ledger receipt cannot verify roster traversal', () => {
  assert.deepEqual(compare({ ...a, receipt: b.receipt }, b),
    { observed: ['run-7'], completeness: 'unknown', cohortSize: null });
});

test('two empty traversals verify zero only with both receipts', () => {
  const left = { ...a, ids: [] };
  const right = { ...b, ids: [] };
  assert.deepEqual(compare(left, right), { observed: [], completeness: 'verified', cohortSize: 0 });
  assert.deepEqual(compare(left, { ...right, receipt: undefined }),
    { observed: [], completeness: 'unknown', cohortSize: null });
});
