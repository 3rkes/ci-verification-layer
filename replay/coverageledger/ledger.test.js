import assert from 'node:assert/strict';
import { execFileSync } from 'node:child_process';
import { fileURLToPath } from 'node:url';
import test from 'node:test';
import { ledger } from './ledger.js';

test('fixture entry point matches every runner and exact exclusion', () => {
  const script = fileURLToPath(new URL('./ledger.js', import.meta.url));
  const actual = JSON.parse(execFileSync(process.execPath, [script]));
  const counts = (surveyed, eligible, excluded, unassessed, unsurveyed, reasons) =>
    ({ surveyed, eligible, excluded, unassessed, unsurveyed, reasons });
  assert.deepEqual(actual, {
    jest: counts(2, 1, 1, 0, 0, { B: 'missing test durations' }),
    vitest: counts(1, 0, 1, 0, 0, { A: 'head SHA mismatch' }),
    pytest: counts(0, 0, 0, 0, 1, {}),
    'go test': counts(1, 0, 0, 1, 0, {})
  });
});

test('conflicting copy cannot promote incomplete evidence', () => {
  const rows = [['jest', 'A', true, null], ['jest', 'A', true, 'complete']];
  for (const order of [rows, [...rows].reverse()]) {
    assert.throws(() => ledger(order), /conflicting records/);
  }
  assert.throws(() => ledger([['jest', 'A', false, 'complete']]), /invalid fixture/);
});
