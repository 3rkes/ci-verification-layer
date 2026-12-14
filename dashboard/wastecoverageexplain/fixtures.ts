import type { Summary } from './report.ts';

export const fixtures = {
  'Partial, no runs observed': {
    coverage: 'partial', reasons: ['roster_gap'], observedRuns: 0,
    observedMinutes: { state: 'known', value: 0 }
  },
  'Partial, measured runs': {
    coverage: 'partial', reasons: ['roster_gap', 'missing_duration'], observedRuns: 3,
    observedMinutes: { state: 'known', value: 17.5 }
  },
  'Complete, measured runs': {
    coverage: 'complete', reasons: [], observedRuns: 2,
    observedMinutes: { state: 'known', value: 12 }
  },
  'Confirmed empty roster': {
    coverage: 'complete', reasons: [], observedRuns: 0,
    observedMinutes: { state: 'known', value: 0 }
  },
  'Empty roster with measured minutes': {
    coverage: 'complete', reasons: [], observedRuns: 0,
    observedMinutes: { state: 'known', value: 4.5 }
  },
  'Missing measurement': {
    coverage: 'complete', reasons: [], observedRuns: 1,
    observedMinutes: { state: 'missing' }
  },
  'Unavailable measurement': {
    coverage: 'complete', reasons: [], observedRuns: 1,
    observedMinutes: { state: 'unavailable' }
  }
} satisfies Record<string, Summary>;
