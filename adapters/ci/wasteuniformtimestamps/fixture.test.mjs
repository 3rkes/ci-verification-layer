import test from 'node:test';
import assert from 'node:assert/strict';
import { reconcile } from './fixture.mjs';

const lower = '2024-02-29T00:00:00Z';
const upper = '2024-03-01T00:00:00Z';
const asOf = '2024-03-02T00:00:00Z';
const row = (id, start) => ({ id, start });
const run = (expectedIds, receipts) => reconcile({ expectedIds, receipts, lower, upper, asOf });

test('equivalent offsets and exact fractions deduplicate only within an opaque job ID', () => {
  const utc = '2024-02-29T00:00:00.100Z';
  const records = [row('A', '2024-02-28T19:00:00.1-05:00'), row('A', utc), row('a', utc)];
  assert.deepEqual(run(['A', 'a'], records), {
    complete: true, inside: [row('A', utc), row('a', utc)], outside: [], unknown: []
  });
});

test('offset crossings include the exact lower bound and exclude the exact upper bound', () => {
  const records = [
    row('before', '2024-02-29T00:59:59.999+01:00'), row('lower', '2024-02-28T23:00:00-01:00'),
    row('last', '2024-03-01T00:59:59.999+01:00'), row('upper', '2024-02-29T23:00:00-01:00')
  ];
  assert.deepEqual(run(['before', 'lower', 'last', 'upper'], records), {
    complete: true, unknown: [],
    inside: [row('lower', '2024-02-29T00:00:00.000Z'), row('last', '2024-02-29T23:59:59.999Z')],
    outside: [row('before', '2024-02-28T23:59:59.999Z'), row('upper', '2024-03-01T00:00:00.000Z')]
  });
});

test('invalid leap days, rollovers, offsets and unsupported precision remain unknown', () => {
  for (const value of ['2023-02-29T00:00:00Z', '2024-04-31T00:00:00Z', '2024-02-29T24:00:00Z',
    '2024-02-29T00:00:60Z', '2024-02-29T00:00:00+24:00', '2024-02-29T00:00:00+00:60',
    '2024-02-29T00:00:00.1000Z', '2024-02-29T00:00:00-00:00', lower + '\n']) {
    assert.deepEqual(run(['x'], [row('x', value)]), { complete: false, inside: [], outside: [], unknown: ['x'] });
  }
});

test('conflicting, missing, malformed and future starts stay unknown in either delivery order', () => {
  for (const value of [upper, undefined, 'bad', '2024-03-02T01:00:00.001+01:00']) {
    const receipts = [row('x', value), row('x', lower), row('ok', lower)];
    for (const order of [receipts, [...receipts].reverse()]) {
      assert.deepEqual(run(['x', 'ok'], order), {
        complete: false, inside: [row('ok', '2024-02-29T00:00:00.000Z')], outside: [], unknown: ['x']
      });
    }
  }
  assert.equal(run(['x'], [row('x', asOf)]).complete, true);
});

test('defective receipts and missing expected jobs cannot certify completeness', () => {
  for (const bad of [null, {}, 'bad', row(1, lower), row('unexpected', lower)]) {
    const result = run(['ok'], [bad, row('ok', lower)]);
    assert.equal(result.complete, false);
    assert.deepEqual(result.inside, [row('ok', '2024-02-29T00:00:00.000Z')]);
  }
  for (const receipts of [undefined, {}, [], [{ id: 'x' }]]) {
    assert.deepEqual(run(['x'], receipts), { complete: false, inside: [], outside: [], unknown: ['x'] });
  }
});
