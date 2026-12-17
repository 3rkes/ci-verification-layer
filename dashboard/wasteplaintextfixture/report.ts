import { readFileSync } from 'node:fs';

type Day = { ciMinutes: number; unrelatedMinutes: number; retryMinutes: number;
  changesWithAgentSignal: number; changes: number; flakyTests: string[] };
type Scenario = { days: (Day | null)[] };

function render({ days }: Scenario): string {
  // Each of the three positions represents one UTC day. Null means unobserved.
  if (days.length !== 3) throw new Error('Expected three daily observations');
  const observed = days.filter((day): day is Day => day !== null);
  for (const day of observed) {
    const { changes, changesWithAgentSignal, ciMinutes, unrelatedMinutes, retryMinutes } = day;
    if (![ciMinutes, unrelatedMinutes, retryMinutes].every(minutes => Number.isFinite(minutes) && minutes >= 0)) {
      throw new Error('Invalid daily minutes');
    }
    if (!Number.isSafeInteger(changes) || changes < 0 ||
        !Number.isSafeInteger(changesWithAgentSignal) || changesWithAgentSignal < 0 ||
        changesWithAgentSignal > changes) {
      throw new Error('Invalid daily agent counts');
    }
  }
  const coverage = observed.length + '/3 days observed';
  const complete = observed.length === days.length;
  const sum = (key: 'ciMinutes' | 'unrelatedMinutes' | 'retryMinutes') => {
    const total = observed.reduce((total, day) => total + day[key], 0);
    if (!Number.isFinite(total)) throw new Error('Nonfinite minute total');
    return total;
  };
  const ci = sum('ciMinutes');
  const unrelated = sum('unrelatedMinutes');
  const sumCounts = (key: 'changes' | 'changesWithAgentSignal') =>
    observed.reduce((total, day) => total + BigInt(day[key]), 0n);
  const changes = sumCounts('changes');
  const tests = [...new Set(observed.flatMap(day => day.flakyTests))].sort();
  const value = (text: string) => {
    if (observed.length === 0) return 'Unknown';
    return complete ? text : text + ' (partial, ' + coverage + ')';
  };
  return [
    'Simulated CI waste report | November 1-3, 2026 UTC',
    'History: ' + coverage,
    'Status: ' + (complete ? (ci === 0 ? 'Verified zero CI minutes' : 'Complete') : 'Incomplete history'),
    'Observed CI minutes: ' + value(ci + ' min'),
    'Observed unrelated-test time: ' + value(unrelated + ' min'),
    'Changes with a recorded agent signal: ' + value(changes ? sumCounts('changesWithAgentSignal') + '/' + changes + ' changes' : 'N/A (no observed changes)'),
    'Observed flaky retry time: ' + value(sum('retryMinutes') + ' min'),
    'Observed flaky tests: ' + value(tests.join(', ') || 'None recorded on observed days'),
  ].join('\n') + '\n';
}

const cases: Record<string, Scenario> = JSON.parse(readFileSync(new URL('./cases.json', import.meta.url), 'utf8'));
const [name, ...extra] = process.argv.slice(2);
if (!Object.hasOwn(cases, name) || extra.length) {
  console.error('Choose one fixture: complete, partial, partial-zero, unobserved or verified-zero');
  process.exitCode = 2;
} else {
  process.stdout.write(render(cases[name]));
}
