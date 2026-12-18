'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');
const { evaluate } = require('./index.cjs');

const bounds = (lower, upper = lower) => ({ lower, upper });
const row = (id, run, job) => ({ id, run, job });
const invalid = { code: 'INVALID_INPUT', message: 'INVALID_INPUT' };

test('boundaryDecisions', () => {
  const minima = { run: 3, job: 5 };
  const rows = [
    row('q7', bounds(3), bounds(5, 8)),
    row('a2', bounds(1, 2), bounds(5)),
    row('t9', bounds(2, 3), bounds(6)),
    row('b4', null, bounds(4)),
    row('p1', bounds(0), null),
    row('c8', bounds(0), bounds(2, 4)),
    row('m3', bounds(1, 4), null),
    row('d6', bounds(3), bounds(4, 5))
  ];
  assert.deepEqual(evaluate(rows, minima), [
    { id: 'q7', decision: 'qualify', failed: [], unknown: [] },
    { id: 'a2', decision: 'exclude', failed: ['run'], unknown: [] },
    { id: 't9', decision: 'defer', failed: [], unknown: ['run'] },
    { id: 'b4', decision: 'exclude', failed: ['job'], unknown: ['run'] },
    { id: 'p1', decision: 'exclude', failed: ['run'], unknown: ['job'] },
    { id: 'c8', decision: 'exclude', failed: ['run', 'job'], unknown: [] },
    { id: 'm3', decision: 'defer', failed: [], unknown: ['run', 'job'] },
    { id: 'd6', decision: 'defer', failed: [], unknown: ['job'] }
  ]);

  assert.deepEqual(evaluate([
    row('z2', bounds(0), bounds(0)),
    row('z1', null, bounds(0))
  ], { run: 0, job: 0 }), [
    { id: 'z2', decision: 'qualify', failed: [], unknown: [] },
    { id: 'z1', decision: 'defer', failed: [], unknown: ['run'] }
  ]);

  const batch = [...rows, row('x5', bounds(3), bounds(6, 5))];
  const original = JSON.parse(JSON.stringify(batch));
  let result;
  assert.throws(() => { result = evaluate(batch, minima); }, invalid);
  assert.equal(result, undefined);
  assert.deepEqual(batch, original);
});

test('rejects invalid counts in either minimum or interval endpoint', () => {
  const minima = { run: 1, job: 2 };
  const valid = row('n1', bounds(1), bounds(2));
  for (const value of [-1, 1.5, NaN, Infinity, Number.MAX_SAFE_INTEGER + 1, '2', null, undefined, true]) {
    for (const measure of ['run', 'job']) {
      assert.throws(() => evaluate([], { ...minima, [measure]: value }), invalid);
      for (const endpoint of ['lower', 'upper']) {
        const interval = { lower: 0, upper: Number.MAX_SAFE_INTEGER, [endpoint]: value };
        const late = { ...valid, id: 'n2', [measure]: interval };
        assert.throws(() => evaluate([valid, late], minima), invalid);
      }
    }
  }
  const max = Number.MAX_SAFE_INTEGER;
  assert.deepEqual(evaluate([row('n3', bounds(max), bounds(max))], { run: max, job: max }), [
    { id: 'n3', decision: 'qualify', failed: [], unknown: [] }
  ]);
});

test('validates batch shape and unique opaque IDs', () => {
  const minima = { run: 0, job: 0 };
  const sample = row('k1', null, null);
  assert.deepEqual(evaluate([], minima), []);
  for (const rows of [null, {}, [null], [sample, sample], [row('', null, null)],
    [{ run: null, job: null }], [{ id: 'k2', run: null }], [row('k3', bounds(2, 1), null)]]) {
    assert.throws(() => evaluate(rows, minima), invalid);
  }
  assert.throws(() => evaluate([sample], null), invalid);
});
