import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import { renderStatus } from './confidence.js';

const cases = [
  ['missing-duration', 'exhaustive roster with missing duration', { membership: 'complete', jobs: [3, null], durationsRun: true }],
  ['partial-retention', 'partial retention has no roster denominator', { membership: 'partial', jobs: [3, 0], durationsRun: true }],
  ['verified-empty', 'verified empty window has no activity', { membership: 'complete', jobs: [], durationsRun: true }],
  ['measured-zero', 'measured zero for an observed job', { membership: 'complete', jobs: [0], durationsRun: true }],
  ['not-run', 'duration measurements not run', { membership: 'complete', jobs: [null], durationsRun: false }],
];

for (const [id, name, fixture] of cases) {
  test(name, () => {
    const snapshot = new URL(`./snapshots/${id}.txt`, import.meta.url);
    assert.equal(renderStatus(fixture), readFileSync(snapshot, 'utf8'));
  });
}
