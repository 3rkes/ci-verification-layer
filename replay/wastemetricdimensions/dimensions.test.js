import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import { summarize } from './dimensions.js';

const cases = JSON.parse(readFileSync(new URL('./jobs.json', import.meta.url), 'utf8'));

// Handwritten oracles for the checked-in jobs, including both measure and unit.
for (const [name, runnerSeconds, spanSeconds] of [
  ['parallel', 120, 60],
  ['sequential', 120, 120],
  ['gap', 120, 150],
  ['missingStart', 120, null],
  ['missingEnd', 120, null],
  ['zero', 0, 0],
  ['missingDuration', null, 0]
]) {
  test(`waste metric dimensions / ${name}`, () => {
    assert.deepEqual(summarize(cases[name]), {
      runner: { measure: 'summed runner time', unit: 'runner-seconds', value: runnerSeconds },
      span: { measure: 'observed job span', unit: 'seconds', value: spanSeconds }
    });
  });
}
