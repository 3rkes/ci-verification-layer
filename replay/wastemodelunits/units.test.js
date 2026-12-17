import assert from 'node:assert/strict';
import { execFileSync } from 'node:child_process';
import test from 'node:test';

const renderer = new URL('../../services/wastereport/selfserveoutput/', import.meta.url);
const basis = 'Synthetic per-change rates (fixture v1)';

// Hand-counted from dashboard/testdata/waste-report/cases.json.
// The 30 unpriced minutes in partial_rates contribute no known cost.
const cases = [
  { name: 'complete', coverage: 'complete', minutes: 50, priced: 50, cents: 40 * 2 + 10 * 4 },
  { name: 'partial_rates', coverage: 'partial', minutes: 50, priced: 20, cents: 20 * 3 },
  { name: 'missing_history', coverage: 'unavailable', minutes: null, priced: null, cents: null },
];

function render(name, format, optIn) {
  const args = ['run', '.', '--case', name, '--format', format];
  if (optIn) args.push('--include-model');
  return execFileSync('go', args, {
    cwd: renderer, encoding: 'utf8',
    env: { ...process.env, GOWORK: 'off', GOTOOLCHAIN: 'local', GOPROXY: 'off' },
  });
}

function auditJSON(output, { name, coverage, minutes, priced, cents }, optIn) {
  const report = JSON.parse(output);
  assert.equal(report.case, name);
  assert.equal(report.observed_job_minutes, minutes);
  assert.equal(report.actual_billing, null);
  const { source, case: id, window, history_completeness, coverage_reason,
    observed_job_minutes, actual_billing, waste_attribution, realized_savings,
    selector_savings, ...extra } = report;
  assert.deepEqual(extra, optIn ? {
    model_estimate: {
      basis, currency: 'USD', coverage, priced_job_minutes: priced, cost_cents: cents,
    },
  } : {});
}

function auditText(output, { name, coverage, minutes, priced, cents }, optIn) {
  const lines = output.trimEnd().split('\n');
  assert.equal(lines[0], 'Synthetic GitHub Actions fixture / ' + name);
  const fields = lines.filter(line => !/^(Observation window |History completeness: |Coverage reason: )/.test(line));
  assert.deepEqual(fields.slice(1), [
    'Observed job minutes: ' + (minutes ?? 'unknown'),
    'Actual billing: unknown',
    'Waste attribution: unknown',
    'Realized savings: unknown',
    'Selector savings: unknown',
    ...(optIn ? [
      'Model estimate: ' + basis,
      'Rate coverage: ' + coverage,
      'Priced job minutes: ' + (priced ?? 'unknown'),
      'Modeled cost (USD cents): ' + (cents ?? 'unknown'),
    ] : []),
  ]);
}

// Change only metadata in the real output. Even the unavailable amount stays null/unknown.
const mutations = [
  ['wrong currency', ['"USD"', '"EUR"'], ['USD cents', 'EUR cents']],
  ['dollars', ['"cost_cents"', '"cost_dollars"'], ['USD cents', 'USD dollars']],
  ['missing basis', [/"basis":\s*"[^"]+",/, ''], ['Model estimate: ' + basis, 'Model estimate:']],
  ['bill', ['"model_estimate"', '"bill"'], ['Model estimate:', 'Bill:']],
];

for (const fixture of cases) {
  for (const [format, audit] of [['json', auditJSON], ['text', auditText]]) {
    test('model units ' + fixture.name + ' ' + format, async t => {
      const output = render(fixture.name, format, true);
      audit(output, fixture, true);
      for (const [label, json, text] of mutations) {
        await t.test('rejects ' + label, () => {
          const changed = output.replace(...(format === 'json' ? json : text));
          assert.notEqual(changed, output);
          assert.throws(() => audit(changed, fixture, true), assert.AssertionError);
        });
      }
      await t.test('no model without opt-in', () => {
        audit(render(fixture.name, format, false), fixture, false);
        assert.throws(() => audit(output, fixture, false), assert.AssertionError);
      });
    });
  }
}
