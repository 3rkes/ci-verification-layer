import cases from '../testdata/waste-report/cases.json' with { type: 'json' };

export type FixtureMetrics = {
  measured_ci: string;
  unrelated_tests: string;
  agent_share: string;
  flaky_time: string;
  flaky_tests: string[] | null;
  estimated_cost: string;
  estimated_savings: string;
};

const titles = {
  complete: 'Measured totals',
  partial_rates: 'Partial price coverage',
  missing_history: 'Missing history',
  known_empty: 'Known empty window'
} satisfies Record<keyof typeof cases, string>;

export function readFixture(name: string): { title: string; metrics: FixtureMetrics } {
  if (!Object.hasOwn(titles, name)) {
    throw new Error(`Choose a fixture from ${Object.keys(titles).join(', ')}`);
  }
  const key = name as keyof typeof titles;
  return { title: titles[key], metrics: cases[key].expected };
}
