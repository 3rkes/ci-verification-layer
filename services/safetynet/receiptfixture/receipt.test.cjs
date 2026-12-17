const test = require('node:test');
const assert = require('node:assert/strict');
const { compareReceipt } = require('./receipt.cjs');
const known = require('../../../api/examples/miss-attributed.json');
const receipt = require('./receipt.json');

test('redelivery preserves the original observation and current annotations', () => {
  for (const attribution of [known.attribution, { status: 'pending' }]) {
    const miss = { ...known, attribution, flaky_classification: 'flaky' };
    const original = structuredClone(miss);
    assert.equal(compareReceipt(miss, receipt), 'match');
    assert.equal(compareReceipt(miss, structuredClone(receipt)), 'match');
    assert.deepEqual(miss, original);
  }
});

const changes = {
  version: 'receipt.v2', repo: 'example/other', head_sha: 'a'.repeat(40),
  runner: 'jest', run_id: 'run-12', run_attempt_id: 'attempt-2',
  test_id: receipt.test_id.toUpperCase(), test_attempt: 2, decision_id: 'decision-8',
  pr: 18, observed_at: '2026-11-01T10:00:01Z', attribution: { status: 'pending' },
};

function checkComparison(miss, candidate, expected) {
  const originalMiss = structuredClone(miss);
  const originalReceipt = structuredClone(candidate);
  assert.equal(compareReceipt(miss, candidate), expected);
  assert.deepEqual(miss, originalMiss);
  assert.deepEqual(candidate, originalReceipt);
}

function checkConflict(candidate) {
  const miss = structuredClone(known);
  checkComparison(miss, candidate, 'conflict');
  checkComparison(miss, structuredClone(receipt), 'match');
}

for (const [field, value] of Object.entries(changes)) {
  test('conflicting ' + field + ' preserves the known miss', () => {
    checkConflict({ ...receipt, [field]: value });
  });
}

test('missing observation time preserves the known miss', () => {
  const { observed_at, ...partial } = receipt;
  checkConflict(partial);
});

for (const field of Object.keys(receipt)) {
  if (field === 'observed_at') continue; // Covered by the observation time test above.
  test('missing ' + field + ' conflicts before exact redelivery', () => {
    const partial = structuredClone(receipt);
    delete partial[field];
    checkConflict(partial);
  });
}

for (const field of ['pr', 'test_attempt']) {
  test('string ' + field + ' conflicts before exact redelivery', () => {
    checkConflict({ ...receipt, [field]: String(receipt[field]) });
  });
}

test('numeric run_attempt_id conflicts before exact redelivery', () => {
  checkConflict({ ...receipt, run_attempt_id: 1 });
});

test('unexpected receipt fields conflict before exact redelivery', () => {
  checkConflict({ ...receipt, flaky_classification: known.flaky_classification });
  checkConflict({ ...receipt, extra: true });
});

test('reordered receipt fields match without mutation', () => {
  const reordered = Object.fromEntries(Object.entries(receipt).reverse());
  checkComparison(structuredClone(known), reordered, 'match');
});

test('independent annotation updates preserve the exact receipt', () => {
  const miss = structuredClone(known);
  const snapshot = structuredClone(receipt);
  checkComparison(miss, snapshot, 'match');
  miss.attribution = { status: 'pending' };
  checkComparison(miss, snapshot, 'match');
  miss.flaky_classification = 'flaky';
  checkComparison(miss, snapshot, 'match');
});
