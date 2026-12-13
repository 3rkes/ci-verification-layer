import type { Snapshot } from './fixtures.ts'

function escape(value: string): string {
  return value.replaceAll('&', '&amp;').replaceAll('<', '&lt;').replaceAll('>', '&gt;')
}

function quantity(value: number | null, unit: string): string {
  return value === null ? 'Unknown' : `${value} ${unit}`
}

export function render(view: Snapshot): string {
  const missRate = view.evidence === 'Complete' && view.comparedPRs !== null && view.comparedPRs > 0
    ? `${view.misses.length} misses / ${view.comparedPRs} compared PRs` : 'Unknown'
  const fallback = view.totalPRs !== null && view.totalPRs > 0 && view.fallbackPRs !== null
    ? `${view.fallbackPRs} / ${view.totalPRs} PRs` : 'Unknown'
  const events = view.misses.length
    ? '<ul>' + view.misses.map(m => `<li>PR #${m.pr} · ${escape(m.test)}</li>`).join('') + '</ul>'
    : `<p>${view.evidence === 'Complete' ? '0 missed failures' : 'No miss records available'}</p>`
  return `<!doctype html>
<html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">
<title>Shadow results · ${escape(view.repository)}</title>
<style>
body{font:1rem/1.6 system-ui,sans-serif;color:#17332d;background:#f5f8f6;margin:auto;max-width:48rem;padding:2rem 1.25rem}
h1,h2{line-height:1.2}section{border-top:1px solid #a6bbb2;padding:.5rem 0}
dl{display:grid;grid-template-columns:minmax(8rem,1fr) 1fr;gap:.5rem}dd{margin:0;font-weight:600}
</style><main><p>Synthetic fixture · ${escape(view.repository)}</p><h1>Shadow results</h1>
<p>Comparison evidence: <strong>${view.evidence}</strong></p>
<section><h2>Repository metrics</h2><dl>
<dt>Estimated minutes saved</dt><dd>${quantity(view.estimatedMinutes, 'min')}</dd>
<dt>Measured minutes saved</dt><dd>${quantity(view.measuredMinutes, 'min')}</dd>
<dt>Miss rate</dt><dd>${missRate}</dd>
<dt>Selection latency (p50)</dt><dd>${quantity(view.p50ms, 'ms')}</dd>
<dt>Selection latency (p95)</dt><dd>${quantity(view.p95ms, 'ms')}</dd>
<dt>Full-run fallback share</dt><dd>${fallback}</dd></dl></section>
<section><h2>Individual missed failures</h2>${events}</section>
<section><h2>Repository settings (read-only)</h2><dl><dt>Mode</dt><dd>${view.mode ?? 'Unknown'}</dd></dl></section>
</main></html>\n`
}
