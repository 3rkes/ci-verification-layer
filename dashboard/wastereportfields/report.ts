// Each optional value represents independently supplied synthetic evidence.
export type Report = {
  observedMinutes: number;
  unrelatedMinutes?: number;
  agentPercent?: number;
  flakyMinutes?: number;
  estimatedSavingsMinutes?: number;
};

function value(amount: number | undefined, unit: string): string {
  return amount === undefined || !Number.isFinite(amount) || amount < 0 ? 'Unavailable' : `${amount}${unit}`;
}

export function renderReport(report: Report): string {
  function optional(key: Exclude<keyof Report, 'observedMinutes'>) {
    return Object.hasOwn(report, key) ? report[key] : undefined;
  }

  const agentPercent = optional('agentPercent');
  if (agentPercent !== undefined && (!Number.isFinite(agentPercent) || agentPercent < 0 || agentPercent > 100)) {
    throw new RangeError('agentPercent must be a finite number between 0 and 100');
  }

  return `<dl>
<dt>Observed CI time</dt><dd>${value(report.observedMinutes, ' min')}</dd>
<dt>Unrelated-change time</dt><dd>${value(optional('unrelatedMinutes'), ' min')}</dd>
<dt>Authored-by-agent share</dt><dd>${value(agentPercent, '%')}</dd>
<dt>Flaky time</dt><dd>${value(optional('flakyMinutes'), ' min')}</dd>
<dt>Estimated savings</dt><dd>${value(optional('estimatedSavingsMinutes'), ' min')}</dd>
</dl>`;
}
