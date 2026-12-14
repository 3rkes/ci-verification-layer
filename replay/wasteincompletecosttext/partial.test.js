import assert from 'node:assert/strict';
import test from 'node:test';

// Synthetic job inventory and the timing rows visible in the report.
const groups = [
  { name: 'unit', jobs: ['compile', 'verify'], minutes: { compile: 7 } },
  { name: 'lint', jobs: ['style'], minutes: { style: 0 } },
];

function summarize({ name, jobs, minutes }) {
  const missing = jobs.filter(job => !Object.hasOwn(minutes, job));
  const observed = Object.values(minutes).reduce((sum, n) => sum + n, 0);
  return {
    name, observed, missing,
    total: missing.length ? null : observed,
    recommendation: missing.length ? `Check the missing duration for ${missing.join(', ')}.` : null,
    estimatedSavings: null,
  };
}

// Handwritten independently of the synthetic summary generator.
const ledger = [
  { name: 'unit', observed: 7, missing: ['verify'], total: null,
    recommendation: 'Check the missing duration for verify.', estimatedSavings: null },
  { name: 'lint', observed: 0, missing: [], total: 0,
    recommendation: null, estimatedSavings: null },
];

function audit(rows) {
  assert.deepEqual(rows, ledger);
}

test('partial report identifies the missing job and preserves measured zero', () => {
  audit(groups.map(summarize));
});

for (const [name, index, change] of [
  ['rejects a check aimed at an already measured job', 0, { recommendation: 'Check the missing duration for compile.' }],
  ['rejects an omitted evidence check', 0, { recommendation: null }],
  ['rejects missing work counted as zero in the total', 0, { total: 7 }],
  ['rejects invented minutes for the missing job', 0, { total: 14 }],
  ['rejects estimated savings for unresolved work', 0, { estimatedSavings: 7 }],
  ['rejects measured zero reported as unknown', 1, { total: null }],
]) {
  test(name, () => {
    const rows = groups.map(summarize);
    Object.assign(rows[index], change);
    assert.throws(() => audit(rows), assert.AssertionError);
  });
}
