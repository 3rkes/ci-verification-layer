const assert = require('node:assert/strict');
const test = require('node:test');

// The coordinator ledger is independent of both the inventory read and event delivery.
const run = 'synthetic-run-attempt';
const ledger = [
  { alias: 'a', attempt: 1, omitted: true },
  { alias: 'b', attempt: 1, omitted: true },
  { alias: 'a', attempt: 2, omitted: true },
  { alias: 'c', attempt: 1, omitted: false },
];
const current = { run, revision: 2, aliases: ['a', 'b', 'c'] };
const earlier = { run, revision: 1, aliases: ['a', 'b', 'd'] };

function sampleEvents() {
  return ledger.map(({ alias, attempt }, i) => ({
    run, alias, attempt, outcome: ['failed', 'error', 'passed', 'failed'][i],
  }));
}

// Offline second-read view. Each call consults the current independent receipt.
function read(loadReceipt, prepared, events) {
  const receipt = loadReceipt();
  const aliases = new Set(prepared.aliases);
  let complete = receipt?.run === run && prepared.run === run
    && receipt.revision === current.revision && prepared.revision === receipt.revision
    && aliases.size === prepared.aliases.length && aliases.size === receipt.aliases.length
    && new Set(receipt.aliases).size === aliases.size
    && receipt.aliases.every(alias => aliases.has(alias));

  const seen = new Map();
  const misses = new Set();
  for (const event of events) {
    const slot = ledger.find(row => row.alias === event.alias && row.attempt === event.attempt);
    if (event.run !== run || !slot || !['passed', 'failed', 'error'].includes(event.outcome)) {
      complete = false;
      continue;
    }
    if (seen.has(slot) && seen.get(slot) !== event.outcome) complete = false;
    seen.set(slot, event.outcome);
    if (slot.omitted && event.outcome !== 'passed') misses.add(slot);
  }
  complete = complete && seen.size === ledger.length;
  return { complete, confirmed: misses.size, total: complete ? misses.size : null };
}

test('second read loses independent binding and retains two distinct omitted failures', () => {
  let receipt = structuredClone(current);
  const load = () => receipt;
  const events = sampleEvents();
  events.push({ ...events[0] });
  assert.deepEqual(read(load, current, events), { complete: true, confirmed: 2, total: 2 });
  receipt = undefined;
  assert.deepEqual(read(load, current, events), { complete: false, confirmed: 2, total: null });
});

test('equal-sized earlier inventory cannot certify a later view', () => {
  for (const [receipt, prepared] of [
    [current, earlier], [earlier, earlier], [current, { ...earlier, revision: 2 }],
    [undefined, earlier],
  ]) {
    assert.deepEqual(read(() => receipt, prepared, sampleEvents()),
      { complete: false, confirmed: 2, total: null });
  }
});

test('foreign failure cannot certify a miss and incomplete evidence cannot certify zero', () => {
  const events = sampleEvents().map(event => ({ ...event, outcome: 'passed' }));
  assert.deepEqual(read(() => current, current, events), { complete: true, confirmed: 0, total: 0 });
  events.push({ ...events[0], run: 'other-attempt', outcome: 'failed' });
  assert.deepEqual(read(() => undefined, current, events), { complete: false, confirmed: 0, total: null });
});
