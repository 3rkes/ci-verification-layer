import assert from 'node:assert/strict';
import test from 'node:test';
import { fixtures } from './fixtures.ts';
import { render, type Summary } from './report.ts';

test('Partial empty shows observed zero and explains the unknown total', () => {
  assert.equal(render(fixtures['Partial, no runs observed']), `Coverage: Partial
The list of CI runs is incomplete.
Observed runs: 0
Observed CI minutes (subtotal): 0
Whole-window CI minutes (total): Unknown`);
});

test('Partial known retains measured minutes alongside both coverage reasons', () => {
  assert.equal(render(fixtures['Partial, measured runs']), `Coverage: Partial
The list of CI runs is incomplete.
Some run durations are missing.
Observed runs: 3
Observed CI minutes (subtotal): 17.5
Whole-window CI minutes (total): Unknown`);
});

test('Complete known shows the measured whole-window total', () => {
  assert.equal(render(fixtures['Complete, measured runs']), `Coverage: Complete
Observed runs: 2
Observed CI minutes (subtotal): 12
Whole-window CI minutes (total): 12`);
});

test('Complete empty roster verifies a zero total', () => {
  assert.equal(render(fixtures['Confirmed empty roster']), `Coverage: Verified empty
Observed runs: 0
Observed CI minutes (subtotal): 0
Whole-window CI minutes (total): 0`);
});

test('A roster gap overrides a complete claim for empty and measured observations', () => {
  for (const name of ['Partial, no runs observed', 'Partial, measured runs'] as const) {
    const partial = fixtures[name];
    assert.equal(render({ ...partial, coverage: 'complete' }), render(partial));
  }
});

test('Complete claim with missing minutes explains partial coverage exactly once', () => {
  const summary = fixtures['Missing measurement'];
  const expected = `Coverage: Partial
Some run durations are missing.
Observed runs: 1
Observed CI minutes (subtotal): Missing
Whole-window CI minutes (total): Unknown`;
  assert.equal(render(summary), expected);
  assert.equal(render({ ...summary, reasons: ['missing_duration'] }), expected);
});

test('Complete claim with unavailable minutes explains partial coverage exactly once', () => {
  const summary = fixtures['Unavailable measurement'];
  const expected = `Coverage: Partial
Some run durations are unavailable.
Observed runs: 1
Observed CI minutes (subtotal): Unavailable
Whole-window CI minutes (total): Unknown`;
  assert.equal(render(summary), expected);
  assert.equal(render({ ...summary, reasons: ['unavailable_duration'] }), expected);
});

test('Empty roster with positive minutes preserves only the observed subtotal', () => {
  assert.equal(render(fixtures['Empty roster with measured minutes']), `Coverage: Partial
The run list is empty, but the measured CI subtotal is positive.
Observed runs: 0
Observed CI minutes (subtotal): 4.5
Whole-window CI minutes (total): Unknown`);
});

test('Duplicate roster gaps and positive minutes each warn once for a complete empty claim', () => {
  assert.equal(render({
    ...fixtures['Empty roster with measured minutes'],
    reasons: ['roster_gap', 'roster_gap']
  }), `Coverage: Partial
The list of CI runs is incomplete.
The run list is empty, but the measured CI subtotal is positive.
Observed runs: 0
Observed CI minutes (subtotal): 4.5
Whole-window CI minutes (total): Unknown`);
});

test('Duplicate roster gaps and missing minutes each warn once for a complete empty claim', () => {
  assert.equal(render({
    ...fixtures['Missing measurement'],
    observedRuns: 0,
    reasons: ['roster_gap', 'roster_gap']
  }), `Coverage: Partial
The list of CI runs is incomplete.
Some run durations are missing.
Observed runs: 0
Observed CI minutes (subtotal): Missing
Whole-window CI minutes (total): Unknown`);
});

test('Duplicate roster gaps and unavailable minutes each warn once for a complete empty claim', () => {
  assert.equal(render({
    ...fixtures['Unavailable measurement'],
    observedRuns: 0,
    reasons: ['roster_gap', 'roster_gap']
  }), `Coverage: Partial
The list of CI runs is incomplete.
Some run durations are unavailable.
Observed runs: 0
Observed CI minutes (subtotal): Unavailable
Whole-window CI minutes (total): Unknown`);
});

test('Rejects negative, fractional and unsafe run counts', () => {
  for (const observedRuns of [-1, 0.5, Number.MAX_SAFE_INTEGER + 1, NaN, Infinity, -Infinity]) {
    assert.throws(() => render({ ...fixtures['Partial, measured runs'], observedRuns }),
      RangeError, String(observedRuns));
  }
});

test('Rejects negative and nonfinite known minutes', () => {
  for (const value of [-0.5, NaN, Infinity, -Infinity]) {
    assert.throws(() => render({
      ...fixtures['Confirmed empty roster'],
      observedMinutes: { state: 'known', value }
    }), RangeError, String(value));
  }
});

test('Complete nonempty runs retain fractional minutes and measured zero', () => {
  for (const value of [0.25, 0]) {
    assert.equal(render({
      ...fixtures['Complete, measured runs'],
      observedMinutes: { state: 'known', value }
    }), `Coverage: Complete
Observed runs: 2
Observed CI minutes (subtotal): ${value}
Whole-window CI minutes (total): ${value}`);
  }
});

test('partial-without-reason preserves observed subtotals and leaves the total unknown', () => {
  const fallback = 'No reason was supplied for partial coverage.';
  for (const [summary, subtotal] of [
    [fixtures['Partial, no runs observed'], 0],
    [fixtures['Partial, measured runs'], 17.5]
  ] as const) {
    assert.equal(render({ ...summary, reasons: [] }), `Coverage: Partial
${fallback}
Observed runs: ${summary.observedRuns}
Observed CI minutes (subtotal): ${subtotal}
Whole-window CI minutes (total): Unknown`);
    assert.ok(!render(summary).includes(fallback));
  }

  const complete = fixtures['Complete, measured runs'];
  assert.ok(!render(complete).includes(fallback));
  const inferred = render({ ...complete, coverage: 'partial', observedMinutes: { state: 'missing' } });
  assert.match(inferred, /Some run durations are missing/);
  assert.ok(!inferred.includes(fallback));
});

test('unknown duration tag cannot certify a window', () => {
  for (const summary of [fixtures['Confirmed empty roster'], fixtures['Complete, measured runs']]) {
    for (const observedMinutes of [{}, { state: 'unexpected', value: 0 }, { state: null }]) {
      const input = { ...summary, observedMinutes } as unknown as Summary;
      assert.throws(() => render(input), {
        name: 'TypeError',
        message: 'observedMinutes.state must be known, missing or unavailable'
      });
    }
  }
});

test('unsupported coverage evidence cannot render a report', () => {
  const error = { name: 'TypeError', message: 'Unsupported coverage evidence' };
  for (const summary of [fixtures['Partial, measured runs'], fixtures['Confirmed empty roster']]) {
    const reject = (evidence: unknown) =>
      assert.throws(() => render(evidence as Summary), error);
    reject({ ...summary, coverage: 'unexpected' });
    for (const reasons of [null, undefined, 'roster_gap', new Set(['roster_gap'])]) {
      reject({ ...summary, reasons });
    }
    for (const bad of ['unexpected', 'constructor', '__proto__', 'toString', ['roster_gap']]) {
      for (const reasons of [[bad], [bad, 'roster_gap'], ['roster_gap', bad]]) {
        reject({ ...summary, reasons });
      }
    }
  }

  assert.equal(render({
    ...fixtures['Partial, measured runs'],
    reasons: ['roster_gap', 'roster_gap']
  }), `Coverage: Partial
The list of CI runs is incomplete.
Observed runs: 3
Observed CI minutes (subtotal): 17.5
Whole-window CI minutes (total): Unknown`);
});
