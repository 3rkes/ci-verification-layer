// Synthetic minutes from a shared origin. The two runners overlap.
export const fixture = {
  jobs: [{ start: 0, end: 8 }, { start: 2, end: 7 }],
  hypotheticalSavings: 3
};

export function report({ jobs, hypotheticalSavings }) {
  const row = (label, value, unit, definition) => ({ label, value, unit, definition });
  const runner = row('Observed runner time', jobs.reduce((sum, j) => sum + j.end - j.start, 0),
    'runner-minutes', 'Sum of synthetic job durations, counting each runner separately.');
  const elapsed = row('Observed elapsed time',
    Math.max(...jobs.map(j => j.end)) - Math.min(...jobs.map(j => j.start)),
    'minutes', 'Wall time from the first synthetic job start to the last finish.');
  const savings = row('Hypothetical savings', hypotheticalSavings ?? null, 'runner-minutes',
    'Illustrative runner time avoided in a hypothetical scenario; no measured savings.');
  const billing = row('Billing', null, 'USD', 'Charge undefined because no billing rate is supplied.');
  return { source: 'Synthetic offline fixture', items: [runner, elapsed, savings, billing],
    chart: [runner, elapsed] };
}

export function readable(view) {
  const line = ({ label, value, unit, definition }) =>
    `${label}: ${value ?? 'Undefined'} ${unit} — ${definition}`;
  return [view.source, ...view.items.map(line), 'Observed chart', ...view.chart.map(line)].join('\n');
}
