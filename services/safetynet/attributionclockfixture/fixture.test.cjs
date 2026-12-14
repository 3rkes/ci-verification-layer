const test = require('node:test');
const assert = require('node:assert/strict');
const { occurrence, observed, culprit, key, confirm, attribute, scenario } = require('./fixture.cjs');

for (const before of [true, false]) {
  for (const [minutes, clock, timely] of [[1439, '01T23:59', true], [1441, '02T00:01', false]]) {
    test(`attribution ${before ? 'before retry' : 'after acknowledgment'}, ${minutes} minutes`, () => {
      const steps = scenario(before, minutes);
      const tail = before ? ['attributed', 'retry-acknowledged'] : ['retry-acknowledged', 'attributed'];
      assert.deepEqual(steps.map(s => s.event), ['confirmed', 'accepted-ack-lost', 'restarted', ...tail]);
      assert.deepEqual(steps[2].store, steps[1].store);
      const id = key(occurrence);
      const initial = steps[0].store.misses[id];
      let attributed = false, acknowledged = false;
      for (const {event, store, receiver} of steps) {
        attributed ||= event === 'attributed';
        acknowledged ||= event === 'retry-acknowledged';
        assert.deepEqual(Object.keys(store.misses), [id]);
        const row = store.misses[id];
        assert.equal(row.observed_at, observed);
        assert.equal(row.culprit_sha, attributed ? culprit : null);
        assert.equal(row.attributed_at, attributed ? '2026-01-' + clock + ':00.000Z' : null);
        assert.equal(row.under_24h, attributed ? timely : null);
        assert.deepEqual(store.pending, acknowledged ? {} : { [id]: initial });
        const attempts = event === 'confirmed' ? 0 : acknowledged ? 2 : 1;
        assert.deepEqual(receiver.attempts, Array(attempts).fill(initial));
        assert.deepEqual(receiver.records, event === 'confirmed' ? {} : { [id]: initial });
      }
    });
  }
}

test('only a skipped failure counts and redelivery preserves observation', () => {
  const store = { misses: {}, pending: {} };
  const row = { ...occurrence, observed_at: observed, selection: 'skipped', outcome: 'failed' };
  confirm(store, { ...row, selection: 'selected' });
  confirm(store, { ...row, outcome: 'passed' });
  assert.deepEqual(store, { misses: {}, pending: {} });
  confirm(store, row);
  const original = structuredClone(store);
  confirm(store, { ...row, observed_at: '2026-01-02T00:00:00Z' });
  assert.deepEqual(store, original);
});

test('unsupported and mismatched attribution leave the confirmed miss pending', () => {
  const store = scenario(false, 1439)[2].store;
  const original = structuredClone(store);
  const evidence = { ...occurrence, source: 'independent-history', change_sha: culprit,
    parent_outcome: 'passed', change_outcome: 'failed' };
  for (const mismatch of [{ source: 'initial-alert' }, { parent_outcome: 'failed' },
    { change_outcome: 'passed' }, { attempt: 2 }, { tested_sha: culprit },
    { run: 'night-2' }, { test: 'other' }, { repo: 'other/repo' }, { change_sha: null }]) {
    attribute(store, { ...evidence, ...mismatch }, '2026-01-02T00:01:00Z');
    assert.deepEqual(store, original);
  }
});
