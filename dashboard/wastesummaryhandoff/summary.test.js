import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';

const summary = readFileSync(new URL('./summary.txt', import.meta.url));
const scope = [
  'Repository: fictional-orchard/clockwork',
  'Workflow: orchard-checks, run 120, attempt 2 only',
  'Window start (inclusive): 2026-09-01T00:00:00Z',
  'Window end (exclusive): 2026-10-01T00:00:00Z',
];
const warning = 'Incomplete: 1 expected job is missing and 1 observed job has no duration.';

// The manifest attests four jobs for this run attempt. Only three were observed.
const expectedJobs = 4;
const observedMinutes = [5, 7, null];
const timed = observedMinutes.filter(minutes => minutes !== null);
const expected = Buffer.from([
  'Synthetic waste report (partial)',
  ...scope,
  `Jobs observed: ${observedMinutes.length}`,
  `Jobs expected: ${expectedJobs} (fixture manifest)`,
  `Timed coverage: ${timed.length} of ${observedMinutes.length} observed jobs, ${timed.reduce((a, b) => a + b, 0)} runner-minutes`,
  'Cost: unknown',
  warning,
  '',
].join('\n'));

function validateHandoff(bytes) {
  assert.deepEqual(bytes, expected, 'handoff must preserve the complete summary');
}

test('complete handoff matches the attested plain-text bytes', () => {
  validateHandoff(summary);
});

for (const line of [...scope, warning]) {
  test(`reject excerpt missing ${line.split(':')[0]}`, () => {
    const excerpt = summary.toString('utf8').replace(line + '\n', '');
    assert.throws(() => validateHandoff(Buffer.from(excerpt)), assert.AssertionError);
  });
}
