import { readFileSync } from 'node:fs';
import { pathToFileURL } from 'node:url';

const titles = {
  complete: 'Measured totals',
  partial_rates: 'Partial price coverage',
  missing_history: 'Missing history',
  known_empty: 'Known empty window'
};

function escapeHtml(value) {
  return value.replaceAll('&', '&amp;').replaceAll('<', '&lt;').replaceAll('>', '&gt;');
}

function metricHtml(value) {
  if (!Array.isArray(value)) return escapeHtml(value);
  if (value.length === 0) return 'None recorded';
  if (value.length === 1) return escapeHtml(value[0] || 'None recorded');
  return `<ul>${value.map(name => `<li>${escapeHtml(name)}</li>`).join('')}</ul>`;
}

function group(title, metrics) {
  const rows = metrics.map(([label, value]) =>
    `<dt>${label}</dt><dd>${metricHtml(value)}</dd>`
  ).join('\n');
  return `<h3>${title}</h3><dl>${rows}</dl>`;
}

function modeled(amount, minutes, kind) {
  if (amount === 'Unknown' || minutes === 'Unknown') return 'Unknown';
  if (amount.includes(' partial ')) {
    const fraction = amount.match(/ partial \((\d+)\/([1-9]\d*) min priced\)$/);
    if (!fraction) return 'Unknown';
    const [, priced, observed] = fraction;
    if (minutes !== `${observed} min` || BigInt(priced) > BigInt(observed)) return 'Unknown';
    return `Modeled ${amount.replace(' min priced)', ` ${kind} minutes priced)`)}`;
  }
  if (minutes === '0 min') return `Modeled ${amount} (no ${kind} minutes to price)`;
  const total = minutes.replace(/ min$/, '');
  return `Modeled ${amount} (${total}/${total} ${kind} minutes priced)`;
}

export function panel([name, { expected: values }]) {
  const tests = values.flaky_tests;
  const observed = group('Observed', [
    ['CI minutes', values.measured_ci],
    ['Unrelated-test minutes', values.unrelated_tests],
    ['Agent-written changes', values.agent_share],
    ['Flaky retry time', values.flaky_time],
    ['Flaky tests', tests ?? 'Unknown']
  ]);
  const estimated = group('Estimated', [
    ['CI cost', modeled(values.estimated_cost, values.measured_ci, 'CI')],
    ['Potential savings', modeled(values.estimated_savings, values.unrelated_tests, 'unrelated-test')]
  ]);
  return `<section><h2>${titles[name]}</h2>${observed}${estimated}</section>`;
}

if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href) {
  const cases = JSON.parse(readFileSync(
    new URL('../testdata/waste-report/cases.json', import.meta.url), 'utf8'
  ));
  console.log(`<!doctype html>
<html lang="en"><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>CI waste report · Synthetic fixtures</title>
<style>
* { box-sizing: border-box }
body { margin: auto; max-width: 68rem; padding: 2rem 1rem; font: 1rem/1.5 system-ui; color: #172e33; background: #f4f7f6 }
article { display: grid; grid-template-columns: repeat(auto-fit,minmax(min(100%,26rem),1fr)); gap: 1rem }
section { padding: 1.3rem; background: white; border: 1px solid #bacbc7; border-radius: .5rem }
h2 { margin: 0 } h3 { color: #315c52; margin-bottom: .4rem }
dl { margin: 0; display: grid; grid-template-columns: 1fr 1fr; gap: .4rem 1rem }
dd { margin: 0; font-variant-numeric: tabular-nums; overflow-wrap: anywhere }
dd ul { margin: 0; padding-inline-start: 1.25rem }
</style>
<main><h1>CI waste report</h1><p>Synthetic evidence · November 1–30, 2026 UTC</p>
<p>The share of agent-written changes counts each change once, regardless of its elapsed CI minutes.</p>
<article>${Object.entries(cases).map(panel).join('\n')}</article></main></html>`);
}
