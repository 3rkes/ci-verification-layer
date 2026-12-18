'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');
const { comparePreviews } = require('./preview-diff.cjs');

function row(id, value = 0, state = 'observed', unit = 'seconds') {
  return Object.freeze({ id, value, state, unit });
}

function preview(...rows) {
  return Object.freeze({
    scopeKey: 'fixture-a',
    startUtc: '2026-01-01T00:00:00Z',
    endUtc: '2026-01-02T00:00:00Z',
    rows: Object.freeze(rows),
  });
}

test('reordered frozen rows return only sorted unchanged IDs', () => {
  const before = preview(row('z'), row('a'));
  const after = preview(row('a'), row('z'));
  assert.deepEqual(comparePreviews(before, after), {
    added: [], removed: [], stateChanged: [], valueChanged: [], unchanged: ['a', 'z'],
  });
});

test('zero to unknown and estimate to observation take precedence over values', () => {
  const before = preview(row('z'), row('b', 4, 'estimated'), row('x'), row('a', 1, 'estimated'));
  const after = preview(row('z', null, 'unknown'), row('b', 4), row('x', 5), row('a', 2, 'estimated'));
  assert.deepEqual(comparePreviews(before, after), {
    added: [], removed: [], stateChanged: ['b', 'z'], valueChanged: ['a', 'x'], unchanged: [],
  });
});

test('additions and removals reverse without changing either preview', () => {
  const before = preview(row('y'), row('c'), row('keep'));
  const after = preview(row('z'), row('b'), row('keep'));
  const common = { stateChanged: [], valueChanged: [], unchanged: ['keep'] };
  assert.deepEqual(comparePreviews(before, after), {
    ...common, added: ['b', 'z'], removed: ['c', 'y'],
  });
  assert.deepEqual(comparePreviews(after, before), {
    ...common, added: ['c', 'y'], removed: ['b', 'z'],
  });
});

const baseline = preview(row('a'), row('z'));
for (const [reason, other] of [
  ['scope', { ...baseline, scopeKey: 'fixture-b' }],
  ['start', { ...baseline, startUtc: '2025-12-31T00:00:00Z' }],
  ['end', { ...baseline, endUtc: '2026-01-03T00:00:00Z' }],
  ['common unit mismatch', preview(row('b'), row('z', 9, 'estimated', 'minutes'))],
  ['duplicate ID', preview(row('b'), row('b'))],
]) {
  test(reason + ' yields no partial diff in either direction', () => {
    assert.deepEqual(comparePreviews(baseline, other), { comparable: false });
    assert.deepEqual(comparePreviews(other, baseline), { comparable: false });
  });
}
