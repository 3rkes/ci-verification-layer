const test = require('node:test');
const assert = require('node:assert/strict');
const manifest = require('./manifest.json');
const { mismatchedFields } = require('./provenance.cjs');

const expected = {
  checkoutTree: '1'.repeat(40),
  eventBase: '2'.repeat(40),
  eventHead: '3'.repeat(40),
  runner: 'go-test',
  runId: 'synthetic-run-8',
  attemptId: '2',
  inventoryOrigin: 'synthetic-full-suite-inventory-v3',
  jobId: 'synthetic-job-12',
  shardId: 'linux/01'
};

test('recorded fixture matches every independently expected field', () => {
  assert.deepEqual(mismatchedFields(manifest, expected), []);
});

test('a sibling shard matches its own distinct identity', () => {
  assert.deepEqual(mismatchedFields(
    { ...manifest, shardId: 'linux/02' }, { ...expected, shardId: 'linux/02' }
  ), []);
});

const conflicts = {
  checkoutTree: expected.eventHead,
  eventBase: expected.eventHead,
  eventHead: expected.eventBase,
  runner: 'pytest',
  runId: 'synthetic-run-9',
  attemptId: '1',
  inventoryOrigin: 'synthetic-selected-tests-v3',
  jobId: 'synthetic-job-13',
  shardId: 'linux/1'
};

for (const [field, conflict] of Object.entries(conflicts)) {
  test('missing ' + field, () => {
    const record = { ...manifest };
    delete record[field];
    assert.deepEqual(mismatchedFields(record, expected), [field]);
  });

  test('conflicting ' + field, () => {
    assert.deepEqual(mismatchedFields({ ...manifest, [field]: conflict }, expected), [field]);
  });
}
