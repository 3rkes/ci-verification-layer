// Each optional value represents independently supplied synthetic evidence.
export type Report = {
  observedMinutes: number;
  unrelatedMinutes?: number;
  agentPercent?: number;
  flakyMinutes?: number;
  estimatedSavingsMinutes?: number;
};

function value(amount: number | undefined, unit: string): string {
  return amount === undefined ? 'Unavailable' : `${amount}${unit}`;
}

export function renderReport(report: Report): string {
  return `<dl>
<dt>Observed CI time</dt><dd>${value(report.observedMinutes, ' min')}</dd>
<dt>Unrelated-change time</dt><dd>${value(report.unrelatedMinutes, ' min')}</dd>
<dt>Authored-by-agent share</dt><dd>${value(report.agentPercent, '%')}</dd>
<dt>Flaky time</dt><dd>${value(report.flakyMinutes, ' min')}</dd>
<dt>Estimated savings</dt><dd>${value(report.estimatedSavingsMinutes, ' min')}</dd>
</dl>`;
}
