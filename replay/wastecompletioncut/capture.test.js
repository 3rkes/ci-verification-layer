import assert from 'node:assert/strict';
import test from 'node:test';

// Fixture clock in seconds. The collector stamps each envelope independently
// of the completion time supplied by the fictional run.
const inventory = Object.freeze(['quartz', 'amber', 'mica']);
const cutoff = 100;
const early = { arrivedAt: 100, event: { run: 'quartz', status: 'completed', endedAt: 95, minutes: 0 } };
const late = { arrivedAt: 101, event: { run: 'amber', status: 'completed', endedAt: 98, minutes: 7 } };
const running = { arrivedAt: 90, event: { run: 'mica', status: 'running' } };
const outside = { arrivedAt: 92, event: { run: 'opal', status: 'completed', endedAt: 91, minutes: 4 } };

function capture(asOf, receipts) {
  const rows = inventory.map(run => {
    const completion = receipts.find(({ arrivedAt, event }) =>
      arrivedAt <= asOf && event.run === run && event.status === 'completed');
    return { run, minutes: completion ? completion.event.minutes : null };
  });
  return { asOf, rows, missing: rows.filter(row => row.minutes === null).length };
}

const original = {
  asOf: 100,
  rows: [{ run: 'quartz', minutes: 0 }, { run: 'amber', minutes: null }, { run: 'mica', minutes: null }],
  missing: 2,
};

test('cutoff includes the observed zero and retains unknown inventory rows', () => {
  assert.deepEqual(capture(cutoff, [running, early, outside]), original);
});

test('late terminal evidence leaves the original capture byte-stable', () => {
  const receipts = [running, early, outside];
  const snapshot = capture(cutoff, receipts);
  const bytes = JSON.stringify(snapshot);
  receipts.push(late);
  assert.deepEqual(capture(cutoff, receipts), original);
  assert.equal(JSON.stringify(capture(cutoff, receipts)), bytes);
  assert.equal(JSON.stringify(snapshot), bytes);
});

test('a new capture admits the late completion at its arrival boundary', () => {
  assert.deepEqual(capture(101, [running, early, outside, late]), {
    asOf: 101,
    rows: [{ run: 'quartz', minutes: 0 }, { run: 'amber', minutes: 7 }, { run: 'mica', minutes: null }],
    missing: 1,
  });
});
