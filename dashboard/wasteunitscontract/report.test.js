import assert from 'node:assert/strict';
import test from 'node:test';
import { execFileSync } from 'node:child_process';
import { fixture, report, readable } from './report.js';

const runner = ['Observed runner time', 13, 'runner-minutes', 'Sum of synthetic job durations, counting each runner separately.'];
const elapsed = ['Observed elapsed time', 8, 'minutes', 'Wall time from the first synthetic job start to the last finish.'];
const savings = ['Hypothetical savings', 3, 'runner-minutes', 'Illustrative runner time avoided in a hypothetical scenario; no measured savings.'];
const billing = ['Billing', null, 'USD', 'Charge undefined because no billing rate is supplied.'];
const item = ([label, value, unit, definition]) => ({ label, value, unit, definition });
const line = ([label, value, unit, definition]) => `${label}: ${value ?? 'Undefined'} ${unit} — ${definition}`;
const run = (...args) => execFileSync(process.execPath, ['show.js', ...args],
  { cwd: new URL('.', import.meta.url), encoding: 'utf8' });

test('machine view keeps parallel runner time, elapsed time and scenario distinct', () => {
  assert.deepEqual(JSON.parse(run('--json')), {
    source: 'Synthetic offline fixture', items: [runner, elapsed, savings, billing].map(item),
    chart: [runner, elapsed].map(item)
  });
});

test('readable view places units and definitions beside each value and chart entry', () => {
  assert.deepEqual(run().trimEnd().split('\n'), ['Synthetic offline fixture',
    ...[runner, elapsed, savings, billing].map(line), 'Observed chart', line(runner), line(elapsed)]);
});

test('undefined estimate and billing stay explicit and outside both charts', () => {
  const view = report({ jobs: fixture.jobs });
  const unknown = [...savings];
  unknown[1] = null;
  const items = [runner, elapsed, unknown, billing];
  assert.deepEqual(JSON.parse(JSON.stringify(view)).items, items.map(item));
  assert.deepEqual(view.chart, [runner, elapsed].map(item));
  assert.deepEqual(readable(view).split('\n'), ['Synthetic offline fixture',
    ...items.map(line), 'Observed chart', line(runner), line(elapsed)]);
});

test('a defined zero scenario stays zero while both observations remain independent', () => {
  const view = report({ jobs: [{ start: 1, end: 3 }, { start: 8, end: 9 }], hypotheticalSavings: 0 });
  assert.deepEqual(view.items.map(i => i.value), [3, 8, 0, null]);
});
