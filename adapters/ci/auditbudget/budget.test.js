import assert from 'node:assert/strict';
import test from 'node:test';
import { SimulateBudget } from './budget.js';

const ok = { outcome: 'ok', ticks: 1 };
const denied = { outcome: 'denied', ticks: 1 };
const script = {
  scope: 'synthetic-window-A',
  discovery: ok,
  pages: [{ ...ok, rows: 4 }, { ...ok, rows: 0 }, { ...ok, rows: 2 }],
};
const first = { page: 1, rows: 4 };
const empty = { page: 2, rows: 0 };
const last = { page: 3, rows: 2 };

test('TestBudgetPartialReceipts', () => {
  const clock = { ticksLeft: 5 };
  const exact = SimulateBudget(4, clock, script);
  assert.deepEqual(exact, {
    scope: 'synthetic-window-A', remaining: 0, discovered: true,
    observed: [first, empty, last], pending: [], status: 'complete',
  });
  assert.deepEqual(SimulateBudget(3, clock, script), {
    ...exact, observed: [first, empty], pending: [3], status: 'exhausted',
  });

  const partial = {
    scope: script.scope, remaining: 2, discovered: true,
    observed: [first], pending: [2, 3],
  };
  assert.deepEqual(SimulateBudget(5, clock, {
    ...script, pages: [script.pages[0], denied, script.pages[2]],
  }), { ...partial, status: 'denied' });
  assert.deepEqual(SimulateBudget(5, { ticksLeft: 3 }, script),
    { ...partial, status: 'timeout' });
});

test('TestBudgetDiscoveryBoundary', () => {
  const pending = {
    scope: script.scope, discovered: false, observed: [], pending: [1, 2, 3],
  };
  const clock = { ticksLeft: 5 };
  assert.deepEqual(SimulateBudget(0, clock, script),
    { ...pending, remaining: 0, status: 'exhausted' });
  assert.deepEqual(SimulateBudget(4, { ticksLeft: 0 }, script),
    { ...pending, remaining: 4, status: 'timeout' });
  assert.deepEqual(SimulateBudget(4, clock, { ...script, discovery: denied }),
    { ...pending, remaining: 3, status: 'denied' });
  assert.deepEqual(SimulateBudget(1, clock, { ...script, pages: [] }),
    { ...pending, discovered: true, pending: [], remaining: 0, status: 'complete' });
});

test('TestBudgetMissingCountIsNotEmpty', () => {
  assert.throws(() => SimulateBudget(2, { ticksLeft: 3 },
    { ...script, pages: [ok] }), /observed count/);
});
