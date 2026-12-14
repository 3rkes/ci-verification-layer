import { readFixture, type FixtureMetrics } from './fixture.ts';

function group(title: string, rows: [string, string][]): string {
  const items = rows.map(([label, text]) => {
    const value = text.replaceAll('&', '&amp;').replaceAll('<', '&lt;').replaceAll('>', '&gt;');
    return `<dt>${label}</dt><dd>${value}</dd>`;
  });
  return `<h3>${title}</h3><dl>${items.join('\n')}</dl>`;
}

function render({ title, metrics }: { title: string; metrics: FixtureMetrics }): string {
  const tests = metrics.flaky_tests;
  return `<!doctype html>
<html lang="en"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>${title} · CI waste report</title>
<style>
body { max-width: 42rem; margin: auto; padding: 1rem; font: 1rem/1.5 system-ui; color: #17342f }
dl { display: grid; grid-template-columns: 1fr 1fr; gap: .5rem 1rem }
dd { margin: 0; font-variant-numeric: tabular-nums }
</style></head><body><main><h1>CI waste report</h1>
<p>Synthetic fixture · November 1–30, 2026 UTC</p>
<section><h2>${title}</h2>
${group('Observed', [
    ['CI minutes', metrics.measured_ci],
    ['Unrelated-test minutes', metrics.unrelated_tests],
    ['Agent-written changes', metrics.agent_share],
    ['Flaky retry time', metrics.flaky_time],
    ['Flaky tests', tests === null ? 'Unknown' : tests.join(', ') || 'None recorded']
  ])}
${group('Estimated', [
    ['CI cost', metrics.estimated_cost],
    ['Potential savings', metrics.estimated_savings]
  ])}
<p>Dollar estimates use assumed runner rates. Partial amounts cover the priced minutes shown.</p>
</section></main></body></html>`;
}

try {
  if (process.argv.length > 3) throw new Error('Expected one fixture name');
  console.log(render(readFixture(process.argv[2] ?? 'complete')));
} catch (error) {
  console.error(error instanceof Error ? error.message : error);
  process.exitCode = 1;
}
