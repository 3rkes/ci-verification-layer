import { renderReport } from './report.ts';

console.log(`<!doctype html>
<html lang="en"><meta charset="utf-8"><title>Synthetic waste report</title>
<main><h1>Synthetic waste report</h1>
<section><h2>Partial evidence</h2>${renderReport({ observedMinutes: 12.75 })}</section>
<section><h2>Explicit zero values</h2>${renderReport({
  observedMinutes: 12.75, unrelatedMinutes: 0, agentPercent: 0, flakyMinutes: 0,
  estimatedSavingsMinutes: 0
})}</section></main></html>`);
