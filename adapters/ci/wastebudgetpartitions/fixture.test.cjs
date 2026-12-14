'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');
const { fakeTransport, recount } = require('./fixture.cjs');

const preflight = '/fixture/preflight';
const target = ['/private-amber/runs/1', '/private-amber/runs/2', '/private-amber/roster/1'];
const control = ['/private-indigo/runs/1', '/private-indigo/roster/1', '/private-indigo/roster/2'];

test('preflight leaves each partition affordable alone but rejects both before either GET', () => {
  const transport = fakeTransport(6);
  assert.deepEqual(recount(transport, transport.allowance), {
    status: 'incomplete', reason: 'insufficient-combined-budget',
  });
  assert.deepEqual(transport.trace, [preflight]);
  assert.equal(transport.remaining, 5);
  assert.ok(target.length <= transport.remaining && control.length <= transport.remaining);
  assert.ok(target.length + control.length > transport.remaining);
});

test('exact fit dispatches every run and independent roster page once across both repositories', () => {
  const transport = fakeTransport(7);
  assert.deepEqual(recount(transport, transport.allowance), { status: 'complete' });
  assert.deepEqual(transport.trace, [preflight, ...target, ...control]);
  assert.equal(transport.remaining, 0);
  assert.throws(() => transport.get(preflight), RangeError);
  assert.equal(transport.trace.length, 7);
});

test('unknown and foreign allowances cannot authorize a recount', () => {
  const transport = fakeTransport(7);
  for (const allowance of [undefined, null, { limit: 7 }, fakeTransport(7).allowance]) {
    assert.deepEqual(recount(transport, allowance), {
      status: 'incomplete', reason: 'unbound-allowance',
    });
  }
  assert.deepEqual(transport.trace, []);
});

test('an exhausted shared allowance cannot dispatch preflight', () => {
  const transport = fakeTransport(0);
  assert.deepEqual(recount(transport, transport.allowance), {
    status: 'incomplete', reason: 'insufficient-preflight-budget',
  });
  assert.deepEqual(transport.trace, []);
});
