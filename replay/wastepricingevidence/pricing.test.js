import assert from 'node:assert/strict';
import test from 'node:test';
import { replay } from '../replay.js';

// Independent synthetic observations. Usage minutes are fictional rate inputs.
// They are separate from test duration and carry no invoice evidence.
const rows = [
  { id: 'amber', minutes: 2, runner: 'toy-a', usage: 4 },
  { id: 'birch', minutes: 3, runner: 'toy-b', usage: 1 },
  { id: 'cedar', minutes: 4, runner: 'toy-x', usage: 4 },
  { id: 'dune', minutes: 5, runner: 'toy-a', usage: null },
];
const centsPerUsageMinute = new Map([['toy-a', 3], ['toy-b', 8]]);

// Hand ledger: observed 2+3+4+5=14; priced usage 4+1=5;
// fictional modeled cents 4*3+1*8=20. Actual billing is unknown.
const ledger = {
  observedMinutes: 14, pricedUsageMinutes: 5, modeledCents: 20,
  actualBilledCents: null, priced: ['amber', 'birch'],
  runnerMismatch: ['cedar'], missingBasis: ['dune'],
};

function summarize(skipped = []) {
  const run = {
    pr: 'synthetic/477', run_id: 'paper', complete: true,
    suite: rows.map(row => row.id),
    results: rows.map(row => ({
      test_id: row.id, observation_id: row.id, duration_ms: row.minutes * 60000,
      outcome: 'passed', flaky: false,
    })),
    before: rows.map(row => ({ test_id: row.id, action: 'run' })),
    after: rows.map(row => skipped.includes(row.id)
      ? { test_id: row.id, action: 'skip', reason: 'Synthetic disjoint coverage' }
      : { test_id: row.id, action: 'run' }),
  };
  const report = replay({ version: 1, runs: [run] });
  const observedMs = run.results.reduce((sum, result) => sum + result.duration_ms, 0);
  const totals = {
    observedMinutes: observedMs / 60000, pricedUsageMinutes: 0,
    modeledCents: 0, actualBilledCents: null, priced: [], runnerMismatch: [], missingBasis: [],
  };
  for (const row of rows) {
    if (!centsPerUsageMinute.has(row.runner)) totals.runnerMismatch.push(row.id);
    else if (row.usage === null) totals.missingBasis.push(row.id);
    else {
      totals.priced.push(row.id);
      totals.pricedUsageMinutes += row.usage;
      totals.modeledCents += row.usage * centsPerUsageMinute.get(row.runner);
    }
  }
  return { totals, estimatedSavedMs: report.after.estimated_saved_ms };
}

function audit(claim) {
  assert.deepEqual(claim, ledger);
}

test('partial fictional pricing preserves all observed time', () => audit(summarize().totals));

test('changing a hypothetical skip changes the estimate while preserving the observed and pricing ledger', () => {
  const runAll = summarize();
  const skipBirch = summarize(['birch']);
  assert.equal(runAll.estimatedSavedMs, 0);
  assert.equal(skipBirch.estimatedSavedMs, 180000);
  audit(runAll.totals);
  audit(skipBirch.totals);
});

for (const [name, field, value] of [
  ['same cost with observed time as priced denominator', 'pricedUsageMinutes', 14],
  ['priced rows alone understate observed time', 'observedMinutes', 5],
  ['same total with mismatched runner credited', 'priced', ['cedar', 'birch']],
  ['missing basis reported as covered', 'missingBasis', []],
  ['mismatched runner suppressed', 'runnerMismatch', []],
  ['modeled cents substituted for billing', 'actualBilledCents', 20],
  ['incorrect fictional rate total', 'modeledCents', 19],
]) {
  test('rejects ' + name, () => {
    const claim = summarize().totals;
    audit(claim);
    claim[field] = value;
    assert.throws(() => audit(claim), assert.AssertionError);
  });
}
