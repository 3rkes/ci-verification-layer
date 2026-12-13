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

function checkConflict(candidate) {
  const miss = structuredClone(known);
  assert.equal(compareReceipt(miss, candidate), 'conflict');
  assert.deepEqual(miss, known);
  assert.equal(compareReceipt(miss, receipt), 'match');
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
