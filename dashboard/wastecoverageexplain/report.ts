export type Minutes =
  | { state: 'known', value: number }
  | { state: 'missing' }
  | { state: 'unavailable' };

const explanations = {
  roster_gap: 'The list of CI runs is incomplete.',
  missing_duration: 'Some run durations are missing.',
  unavailable_duration: 'Some run durations are unavailable.',
  conflicting_evidence: 'The run list is empty, but the measured CI subtotal is positive.'
} as const;

export type Summary = {
  coverage: 'partial' | 'complete',
  reasons: readonly (keyof typeof explanations)[],
  observedRuns: number,
  observedMinutes: Minutes
};

function minutesText(minutes: Minutes): string {
  switch (minutes?.state) {
    case 'known':
      if (!Number.isFinite(minutes.value) || minutes.value < 0) {
        throw new RangeError('observedMinutes.value must be finite and nonnegative');
      }
      return String(minutes.value);
    case 'missing': return 'Missing';
    case 'unavailable': return 'Unavailable';
    default: throw new TypeError('observedMinutes.state must be known, missing or unavailable');
  }
}

export function render(summary: Summary): string {
  const { coverage, reasons: supplied } = summary;
  if ((coverage !== 'partial' && coverage !== 'complete') || !Array.isArray(supplied)) {
    throw new TypeError('Unsupported coverage evidence');
  }
  const reasons = new Set<keyof typeof explanations>(supplied);
  for (const reason of reasons) {
    if (typeof reason !== 'string' || !Object.hasOwn(explanations, reason)) {
      throw new TypeError('Unsupported coverage evidence');
    }
  }

  if (!Number.isSafeInteger(summary.observedRuns) || summary.observedRuns < 0) {
    throw new RangeError('observedRuns must be a nonnegative safe integer');
  }
  const minutes = summary.observedMinutes;
  const observed = minutesText(minutes);

  if (minutes.state === 'missing') reasons.add('missing_duration');
  if (minutes.state === 'unavailable') reasons.add('unavailable_duration');
  if (summary.observedRuns === 0 && minutes.state === 'known' && minutes.value > 0) {
    reasons.add('conflicting_evidence');
  }
  const complete = coverage === 'complete' && reasons.size === 0;
  const messages: string[] = Array.from(reasons, reason => explanations[reason]);
  if (coverage === 'partial' && reasons.size === 0) {
    messages.push('No reason was supplied for partial coverage.');
  }
  const verifiedEmpty = complete && summary.observedRuns === 0 &&
    minutes.state === 'known' && minutes.value === 0;

  return [
    'Coverage: ' + (verifiedEmpty ? 'Verified empty' : complete ? 'Complete' : 'Partial'),
    ...messages,
    'Observed runs: ' + summary.observedRuns,
    'Observed CI minutes (subtotal): ' + observed,
    'Whole-window CI minutes (total): ' + (complete ? observed : 'Unknown')
  ].join('\n');
}
