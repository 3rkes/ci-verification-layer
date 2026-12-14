import assert from 'node:assert/strict';
import test from 'node:test';

function fixture() {
  return {
    allowance: { budget: 'shared', limit: 4 },
    ledger: [
      { budget: 'shared', listing: 'runs', id: 'fixture-a' },
      { budget: 'shared', listing: 'jobs', id: 'fixture-b' },
      { budget: 'shared', listing: 'runs', id: 'fixture-c' },
      { budget: 'shared', listing: 'jobs', id: 'fixture-d' },
    ],
    receipts: [
      { budget: 'shared', listing: 'jobs', ids: ['fixture-d', 'fixture-b'] },
      { budget: 'shared', listing: 'runs', ids: ['fixture-a', 'fixture-c'] },
    ],
  };
}

function reconcile({ allowance, ledger, receipts }) {
  const { budget, limit } = allowance;
  assert.ok(typeof budget === 'string' && budget.trim().length > 0, 'missing budget');
  assert.ok(Number.isSafeInteger(limit) && limit >= 0, 'invalid allowance');
  const listings = new Set(['runs', 'jobs']);
  const dispatched = new Map();
  for (const row of ledger) {
    assert.equal(row.budget, budget, 'isolated dispatch budget');
    assert.ok(listings.has(row.listing), 'unknown dispatch listing');
    assert.ok(typeof row.id === 'string' && /^fixture-[a-z]+$/.test(row.id), 'invalid dispatch ID');
    assert.ok(!dispatched.has(row.id), 'duplicate dispatch');
    dispatched.set(row.id, row.listing);
  }

  const claimed = new Map();
  const counts = {};
  for (const { listing, budget: receiptBudget, ids } of receipts) {
    assert.equal(receiptBudget, budget, 'isolated receipt budget');
    assert.ok(listings.has(listing), 'unknown receipt listing');
    assert.ok(!Object.hasOwn(counts, listing), 'duplicate listing receipt');
    assert.ok(Array.isArray(ids), 'missing charge list');
    for (const id of ids) {
      assert.ok(!claimed.has(id), 'duplicate receipt charge');
      claimed.set(id, listing);
    }
    counts[listing] = ids.length;
  }
  assert.equal(Object.keys(counts).length, listings.size, 'missing listing receipt');
  for (const [id, listing] of claimed) {
    assert.ok(dispatched.has(id), 'extra receipt charge');
    assert.equal(dispatched.get(id), listing, 'misassigned receipt charge');
  }
  assert.equal(claimed.size, dispatched.size, 'missing receipt charge');
  assert.ok(dispatched.size <= limit, 'combined charges exceed allowance');
  return { counts, consumed: dispatched.size, remaining: limit - dispatched.size };
}

test('two independent listing receipts exactly consume one allowance', () => {
  assert.deepEqual(reconcile(fixture()), {
    counts: { runs: 2, jobs: 2 }, consumed: 4, remaining: 0,
  });
});

function rejects(name, change, reason) {
  test(name, () => {
    const evidence = fixture();
    change(evidence);
    assert.throws(() => reconcile(evidence), reason);
  });
}

rejects('each listing fits alone but their union exceeds the allowance', e => {
  e.allowance.limit = 3;
}, /combined charges exceed allowance/);

rejects('a dispatch ID cannot be charged twice across listings', e => {
  e.ledger[1].id = e.ledger[0].id;
}, /duplicate dispatch/);

rejects('a listing cannot claim the same charge twice', e => {
  e.receipts[0].ids[1] = e.receipts[0].ids[0];
}, /duplicate receipt charge/);

rejects('two responses cannot claim the same charge even with equal listing totals', e => {
  e.receipts[1].ids[0] = e.receipts[0].ids[0];
}, /duplicate receipt charge/);

rejects('every dispatch needs a receipt charge', e => {
  e.receipts[0].ids.pop();
}, /missing receipt charge/);

rejects('an invented charge fails even when it replaces a missing one', e => {
  e.receipts[0].ids[0] = 'fixture-extra';
}, /extra receipt charge/);

rejects('swapped assignments preserve both counts and the union but fail reconciliation', e => {
  const [jobs, runs] = e.receipts;
  [jobs.ids[0], runs.ids[0]] = [runs.ids[0], jobs.ids[0]];
}, /misassigned receipt charge/);

rejects('a receipt cannot use an isolated allowance', e => {
  e.receipts[1].budget = 'separate';
}, /isolated receipt budget/);

rejects('a dispatch cannot draw on another budget', e => {
  e.ledger[1].budget = 'separate';
}, /isolated dispatch budget/);

rejects('the second listing needs its own receipt', e => {
  e.receipts.pop();
}, /missing listing receipt/);

rejects('another receipt for one listing cannot stand in for the other', e => {
  e.receipts[1].listing = e.receipts[0].listing;
}, /duplicate listing receipt/);
