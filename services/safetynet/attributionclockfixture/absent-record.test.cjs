const test = require('node:test');
const assert = require('node:assert/strict');
const { occurrence, observed, culprit, key, confirm, attribute } = require('./fixture.cjs');

const id = key(occurrence);
const failure = { ...occurrence, selection: 'skipped', outcome: 'failed', observed_at: observed };
const pending = { ...failure, culprit_sha: null, attributed_at: null, under_24h: null };
const deadline = '2026-01-02T00:00:00.000Z';

test('null and undefined before and after a skipped failure preserve one pending miss', () => {
  const store = { misses: {}, pending: {} };
  function checkAbsent(expected) {
    for (const absent of [null, undefined]) {
      confirm(store, absent);
      assert.deepEqual(store, expected);
      attribute(store, absent, deadline);
      assert.deepEqual(store, expected);
    }
  }

  checkAbsent({ misses: {}, pending: {} });
  confirm(store, failure);
  const expected = { misses: { [id]: pending }, pending: { [id]: pending } };
  checkAbsent(expected);
  confirm(store, { ...failure, observed_at: deadline });
  assert.deepEqual(store, expected);
});

test('after restart attribution is timely one nanosecond below 24 hours but not exactly at 24 hours', () => {
  const store = { misses: {}, pending: {} };
  confirm(store, failure);
  attribute(store, null, deadline);
  const snapshot = JSON.stringify(store);
  for (const [at, timely] of [['2026-01-01T23:59:59.999999999Z', true], [deadline, false]]) {
    const restored = JSON.parse(snapshot);
    confirm(restored, undefined);
    attribute(restored, { ...occurrence, source: 'independent-history', change_sha: culprit,
      parent_outcome: 'passed', change_outcome: 'failed' }, at);
    assert.deepEqual(restored.misses, {
      [id]: { ...pending, culprit_sha: culprit, attributed_at: at, under_24h: timely }
    });
    assert.deepEqual(restored.pending, { [id]: pending });
  }
});
