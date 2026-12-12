const test = require('node:test');
const assert = require('node:assert/strict');
const { MissFixture } = require('./fixture.cjs');
const miss = require('../../../api/examples/miss-pending.json');
const pending = { status: 'pending' };
const a = 'a'.repeat(40);
const b = 'b'.repeat(64);

test('unresolved candidate snapshots preserve the complete observed record', () => {
  const fixture = new MissFixture();
  fixture.observe(miss);
  assert.deepEqual(fixture.observedMisses, [miss]);
  for (const snapshot of [undefined, { complete: true }, { complete: true, candidates: [] },
    { complete: false, candidates: [a] }, { complete: true, candidates: [null] },
    { complete: true, candidates: [a, b] }, { complete: true, candidates: [b, a] }]) {
    fixture.updateCandidates(miss, snapshot);
    assert.deepEqual(fixture.observedMisses, [miss]);
  }
});

test('late evidence revises attribution while redelivery preserves annotations', () => {
  const fixture = new MissFixture();
  const record = { ...miss, flaky_classification: 'flaky' };
  fixture.observe(record);
  for (const [candidates, expected] of [
    [[a, a], { status: 'attributed', commit_sha: a }],
    [[a, b], pending],
    [[b], { status: 'attributed', commit_sha: b }],
  ]) {
    fixture.updateCandidates(record, { complete: true, candidates });
    fixture.observe(record);
    assert.deepEqual(fixture.observedMisses, [{ ...record, attribution: expected }]);
  }
});

test('every identity dimension distinguishes occurrences and scopes updates', () => {
  const fixture = new MissFixture();
  const variations = { decision_id: 'second', repo: 'fixture/second', head_sha: a,
    runner: 'go', run_id: 'second', run_attempt_id: 'second', test_id: 'second', test_attempt: 2 };
  const records = [miss, ...Object.entries(variations).map(([k, v]) => ({ ...miss, [k]: v }))];
  for (const record of records) fixture.observe(record);
  fixture.updateCandidates(miss, { complete: true, candidates: [a] });
  assert.throws(() => fixture.observe({ ...miss, pr: 999 }), /Conflicting/);
  assert.deepEqual(fixture.observedMisses, [
    { ...miss, attribution: { status: 'attributed', commit_sha: a } }, ...records.slice(1)]);
});
