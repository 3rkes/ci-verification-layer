const test = require('node:test');
const assert = require('node:assert/strict');
const { occurrence, observed, culprit, key, confirm, attribute, scenario } = require('./fixture.cjs');
require('./absent-record.test.cjs');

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
  let serialized = false;
  const alias = { toJSON() { serialized = true; return 1; } };
  for (const mismatch of [{ source: 'initial-alert' }, { parent_outcome: 'failed' },
    { change_outcome: 'passed' }, { attempt: 2 }, { attempt: [1] },
    { attempt: new Number(1) }, { attempt: alias }, { attempt: 1n }, { attempt: 1.5 }, { tested_sha: culprit },
    { run: 'night-2' }, { test: 'other' }, { repo: 'other/repo' }, { change_sha: null }]) {
    attribute(store, { ...evidence, ...mismatch }, '2026-01-02T00:01:00Z');
    assert.equal(serialized, false);
    assert.deepEqual(store, original);
  }
  checkResolution(JSON.parse(JSON.stringify(store)), '2026-01-01T23:59:59.999999999Z', true);
  checkResolution(JSON.parse(JSON.stringify(store)), '2026-01-02T00:00:00Z', false);
});

const history = { ...occurrence, source: 'independent-history', change_sha: culprit,
  parent_outcome: 'passed', change_outcome: 'failed' };
const id = key(occurrence);

function confirmed(observed_at) {
  const store = { misses: {}, pending: {} };
  confirm(store, { ...occurrence, selection: 'skipped', outcome: 'failed', observed_at });
  return store;
}

function checkResolution(store, at, timely) {
  const initial = structuredClone(store.misses[id]);
  attribute(store, history, at);
  assert.deepEqual(store.misses[id], { ...initial, culprit_sha: culprit,
    attributed_at: at, under_24h: timely });
  assert.deepEqual(store.pending, { [id]: initial });
}

test('only evidence strictly before the 24-hour deadline is timely across leap day', () => {
  const start = '2024-02-29T23:59:59.123456789Z';
  for (const [fraction, timely] of [['123456788', true], ['123456789', false], ['123456790', false]]) {
    checkResolution(confirmed(start), '2024-03-01T23:59:59.' + fraction + 'Z', timely);
  }
});

test('equivalent fractions preserve spelling and a one-nanosecond reversal stays unresolved', () => {
  const store = confirmed('2026-01-01T00:00:00.10000001Z');
  const initial = structuredClone(store);
  attribute(store, history, '2026-01-01T00:00:00.100000009Z');
  assert.deepEqual(store, initial);
  checkResolution(store, '2026-01-01T00:00:00.100000010Z', true);
  checkResolution(confirmed('2026-01-01T00:00:00.100000001Z'), '2026-01-02T00:00:00.1Z', true);
});

test('invalid clocks on either side preserve the miss and valid evidence survives restart', () => {
  const start = '2026-02-28T00:00:00Z';
  const end = '2026-03-03T00:00:00Z';
  const store = confirmed(start);
  const initial = structuredClone(store);
  for (const invalid of ['2026-02-29T00:00:00Z', '2026-02-30T00:00:00Z',
    '2026-03-01T24:00:00Z', '2026-03-01T00:00:00', '2026-03-01T00:00:00+00:00',
    '2026-03-01T00:00:00.1234567890Z', ['2026-03-01T00:00:00Z']]) {
    const badObservation = confirmed(invalid);
    const snapshot = structuredClone(badObservation);
    attribute(badObservation, history, end);
    assert.deepEqual(badObservation, snapshot);
    attribute(store, history, invalid);
    assert.deepEqual(store, initial);
  }
  checkResolution(JSON.parse(JSON.stringify(store)), '2026-02-28T23:59:59.999999999Z', true);
});

for (const [kind, change_sha] of [['array', [culprit]], ['boxed string', new String(culprit)], ['null', null]]) {
  test(`rejects ${kind} as a revision and attributes a plain string from the original observation`, () => {
    const store = confirmed(observed);
    const initial = structuredClone(store);
    attribute(store, { ...history, change_sha }, '2026-01-01T23:59:00Z');
    assert.deepEqual(store, initial);
    checkResolution(store, '2026-01-02T00:00:00Z', false);
  });
}

test('aliased occurrence cannot stop the original miss clock', () => {
  for (const field of ['repo', 'run', 'tested_sha', 'test']) {
    let calls = 0;
    const alias = { toJSON() { calls++; return occurrence[field]; } };
    for (const value of [new String(occurrence[field]), alias]) {
      const store = confirmed(observed);
      const original = structuredClone(store);
      attribute(store, { ...history, [field]: value }, '2026-01-01T12:00:00Z');
      assert.equal(calls, 0, field);
      assert.deepEqual(store, original, field);
      checkResolution(JSON.parse(JSON.stringify(store)), '2026-01-02T00:00:00Z', false);
      checkResolution(JSON.parse(JSON.stringify(store)), '2026-01-01T23:59:59.999999999Z', true);
    }
  }
});

test('only bound failures start a pending attribution clock', () => {
  const store = { misses: {}, pending: {} };
  const failure = { ...occurrence, selection: 'skipped', outcome: 'failed', observed_at: observed };
  const invalid = [];
  for (const field of ['repo', 'run', 'test', 'tested_sha', 'attempt']) {
    const missing = { ...failure };
    delete missing[field];
    invalid.push(missing);
    const values = field === 'attempt' ? [0, -1, 1.5, '1', Number.MAX_SAFE_INTEGER + 1] : ['', ' \t', null];
    for (const value of values) invalid.push({ ...failure, [field]: value });
  }
  for (const row of invalid) {
    confirm(store, row);
    assert.deepEqual(store, { misses: {}, pending: {} });

    // Even a matching entry from an older store cannot bind invalid evidence.
    const legacy = { misses: { [key(row)]: { ...row } }, pending: {} };
    const original = structuredClone(legacy);
    attribute(legacy, { ...row, source: history.source, change_sha: culprit,
      parent_outcome: 'passed', change_outcome: 'failed' }, '2026-01-01T12:00:00Z');
    assert.deepEqual(legacy, original);
  }

  confirm(store, failure);
  confirm(store, { ...failure, observed_at: '2026-01-01T12:00:00Z' });
  const reopened = JSON.parse(JSON.stringify(store));
  const snapshot = { ...failure, culprit_sha: null, attributed_at: null, under_24h: null };
  assert.deepEqual(reopened, { misses: { [id]: snapshot }, pending: { [id]: snapshot } });
  checkResolution(reopened, '2026-01-02T00:00:00Z', false);
});

test('null change evidence cannot stop or reset the original deadline', () => {
  const initial = confirmed(observed);
  const store = JSON.parse(JSON.stringify(initial));
  const marker = { ...history, change_sha: '0'.repeat(40) };
  attribute(store, marker, '2026-01-01T12:00:00Z');
  assert.deepEqual(store, initial);

  confirm(store, { ...occurrence, selection: 'skipped', outcome: 'failed',
    observed_at: '2026-01-01T18:00:00Z' });
  assert.deepEqual(store, initial);

  checkResolution(structuredClone(store), '2026-01-01T23:59:59.999999999Z', true);
  checkResolution(store, '2026-01-02T00:00:00Z', false);
  const resolved = structuredClone(store);
  attribute(store, marker, '2026-01-02T01:00:00Z');
  assert.deepEqual(store, resolved);
});
