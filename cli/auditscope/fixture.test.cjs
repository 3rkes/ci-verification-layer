'use strict';

const { test } = require('node:test');
const assert = require('node:assert/strict');
const { compose } = require('./compose.cjs');

const tokens = { scope: 'Synthetic-Scope-A', interval: 'Synthetic-Interval-A' };
const source = { section: 'source', ...tokens };
const roster = { section: 'roster', ...tokens };
const job = { section: 'job', ...tokens };

function* permutations(items) {
  if (items.length === 0) {
    yield [];
    return;
  }
  for (const [index, item] of items.entries()) {
    const rest = items.filter((_, i) => i !== index);
    for (const tail of permutations(rest)) yield [item, ...tail];
  }
}

test('crossedSections', () => {
  const swappedJob = { ...job, scope: 'Synthetic-Scope-B' };
  const shiftedRoster = { ...roster, interval: 'Synthetic-Interval-B' };
  const cases = [
    [[source, roster, job], { ok: true }],
    [[source, roster, swappedJob], { ok: false, reason: 'scope_mismatch' }],
    [[source, shiftedRoster, job], { ok: false, reason: 'interval_mismatch' }],
    [[source, roster, job, { ...job }], { ok: false, reason: 'duplicate_section' }],
    [[roster, job], { ok: false, reason: 'missing_section' }],
    [[source, roster, swappedJob, job], { ok: false, reason: 'duplicate_section' }],
    [[source, shiftedRoster, swappedJob], { ok: false, reason: 'scope_mismatch' }],
    [[source, roster, { ...job, scope: tokens.scope.toLowerCase() }], { ok: false, reason: 'scope_mismatch' }],
    [[source, { ...roster, interval: tokens.interval + ' ' }, job], { ok: false, reason: 'interval_mismatch' }]
  ];

  for (const [headers, expected] of cases) {
    for (const order of permutations(headers)) {
      // Exact verdict shape also checks that no header or token is returned.
      assert.deepStrictEqual(compose(order), expected);
    }
  }
});

test('invalidHeaders', () => {
  for (const headers of [
    null,
    [source, roster, null],
    [source, roster, { ...job, section: 'unknown' }],
    [source, roster, { ...job, scope: '' }],
    [source, roster, { ...job, interval: 1 }],
    [source, roster, { section: 'job', scope: tokens.scope }]
  ]) {
    assert.deepStrictEqual(compose(headers), { ok: false, reason: 'invalid_header' });
  }
});
