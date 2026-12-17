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

for (const [name, proof] of [
  ['string "false"', { durationsRun: 'false' }],
  ['string "true"', { durationsRun: 'true' }],
  ['null', { durationsRun: null }],
  ['missing', {}],
  ['numeric', { durationsRun: 1 }],
  ['object', { durationsRun: {} }],
]) {
  test(`${name} duration proof keeps measured and full totals unknown for a zero-minute job`, () => {
    const snapshot = new URL('./snapshots/not-run.txt', import.meta.url);
    assert.equal(renderStatus({ membership: 'complete', jobs: [0], ...proof }), readFileSync(snapshot, 'utf8'));
  });
}

test('whole-minute sum exceeds safe precision', () => {
  for (const membership of ['complete', 'partial']) {
    const complete = membership === 'complete';
    for (const minutes of [2 ** 53, Number.MAX_SAFE_INTEGER]) {
      for (const jobs of [[minutes, 1], [1, minutes]]) {
        const output = renderStatus({ membership, jobs, durationsRun: true });
        assert.ok(output.includes(complete
          ? 'Jobs with measured duration: 2 of 2.'
          : 'Jobs with measured duration observed so far: 2.'));
        assert.doesNotMatch(output, /Measured job minutes|Full duration:/);
        assert.match(output, /Full duration unknown\./);
      }
    }
  }
});

const durationCases = [
  ['complete history reports the exact safe boundary', 'complete', [Number.MAX_SAFE_INTEGER - 1, 1], [
    'Jobs with measured duration: 2 of 2.',
    `Measured job minutes: ${Number.MAX_SAFE_INTEGER}.`,
    `Full duration: ${Number.MAX_SAFE_INTEGER} job minutes.`,
  ]],
  ['partial history reports an ordinary fractional sum', 'partial', [0.25, 1.5], [
    'Jobs observed so far: 2.',
    'Jobs with measured duration observed so far: 2.',
    'Measured job minutes observed so far: 1.75.',
    'Full duration unknown.',
  ]],
  ['complete history withholds the largest finite total', 'complete', [Number.MAX_VALUE / 2, Number.MAX_VALUE / 2], [
    'Jobs with measured duration: 2 of 2.',
    'Full duration unknown.',
  ]],
  ['partial history withholds the largest finite subtotal', 'partial', [Number.MAX_VALUE / 2, Number.MAX_VALUE / 2], [
    'Jobs observed so far: 2.',
    'Jobs with measured duration observed so far: 2.',
    'Full duration unknown.',
  ]],
  ['partial empty history leaves activity and full duration unknown', 'partial', [], [
    'Jobs observed so far: 0.',
    'Jobs with measured duration observed so far: 0.',
    'Full duration unknown.',
  ]],
  ['complete history with no measured durations omits the subtotal', 'complete', [null, null], [
    'Jobs with measured duration: 0 of 2.',
    'Full duration unknown.',
  ]],
  ['partial history reports measured zero without a roster denominator', 'partial', [0, null], [
    'Jobs observed so far: 2.',
    'Jobs with measured duration observed so far: 1.',
    'Measured job minutes observed so far: 0.',
    'Full duration unknown.',
  ]],
  ['complete history counts measured zero toward all three jobs and totals five minutes', 'complete', [3, 0, 2], [
    'Jobs with measured duration: 3 of 3.',
    'Measured job minutes: 5.',
    'Full duration: 5 job minutes.',
  ]],
];

for (const [name, membership, jobs, lines] of durationCases) {
  test(name, () => {
    const expected = ['30-day waste report', `History membership ${membership}.`, ...lines, ''];
    assert.equal(renderStatus({ membership, jobs, durationsRun: true }), expected.join('\n'));
  });
}

const measurementCases = [
  ['complete history keeps coverage but omits overflowing totals', 'complete', [Number.MAX_VALUE, Number.MAX_VALUE], [
    'Jobs in history: 2.',
    'Duration measurements not run.',
    'Full duration unknown.',
  ], [
    'Jobs with measured duration: 2 of 2.',
    'Full duration unknown.',
  ]],
  ['partial history keeps observed counts but omits an overflowing subtotal', 'partial', [Number.MAX_VALUE, Number.MAX_VALUE], [
    'Jobs observed so far: 2.',
    'Duration measurements not run.',
    'Full duration unknown.',
  ], [
    'Jobs observed so far: 2.',
    'Jobs with measured duration observed so far: 2.',
    'Full duration unknown.',
  ]],
  ['fractional minutes and measured zero count only after measurement', 'complete', [0, 0.25], [
    'Jobs in history: 2.',
    'Duration measurements not run.',
    'Full duration unknown.',
  ], [
    'Jobs with measured duration: 2 of 2.',
    'Measured job minutes: 0.25.',
    'Full duration: 0.25 job minutes.',
  ]],
  ['complete empty history confirms no activity only after measurement', 'complete', [], [
    'Jobs in history: 0.',
    'Duration measurements not run.',
    'Full duration unknown.',
  ], [
    'No activity in the confirmed window.',
    'Full duration: 0 job minutes.',
  ]],
  ['partial empty history leaves activity unknown before and after measurement', 'partial', [], [
    'Jobs observed so far: 0.',
    'Duration measurements not run.',
    'Full duration unknown.',
  ], [
    'Jobs observed so far: 0.',
    'Jobs with measured duration observed so far: 0.',
    'Full duration unknown.',
  ]],
  ['complete history reports two of three jobs and three minutes only after measurement', 'complete', [3, 0, null], [
    'Jobs in history: 3.',
    'Duration measurements not run.',
    'Full duration unknown.',
  ], [
    'Jobs with measured duration: 2 of 3.',
    'Measured job minutes: 3.',
    'Full duration unknown.',
  ]],
  ['partial history reports two measured jobs and three minutes so far only after measurement', 'partial', [3, 0, null], [
    'Jobs observed so far: 3.',
    'Duration measurements not run.',
    'Full duration unknown.',
  ], [
    'Jobs observed so far: 3.',
    'Jobs with measured duration observed so far: 2.',
    'Measured job minutes observed so far: 3.',
    'Full duration unknown.',
  ]],
];

for (const [name, membership, jobs, before, after] of measurementCases) {
  test(name, () => {
    const header = ['30-day waste report', `History membership ${membership}.`];
    assert.equal(renderStatus({ membership, jobs, durationsRun: false }), [...header, ...before, ''].join('\n'));
    assert.equal(renderStatus({ membership, jobs, durationsRun: true }), [...header, ...after, ''].join('\n'));
  });
}

for (const [name, jobs] of [
  ['negative duration cancelling a positive duration', [3, -3]],
  ['NaN alone', [NaN]],
  ['positive infinity alone', [Infinity]],
  ['negative infinity alone', [-Infinity]],
  ['nonfinite duration alongside missing and measured jobs', [null, 3, Infinity]],
]) {
  test(`rejects ${name} with a fixed error`, () => {
    for (const membership of ['complete', 'partial']) {
      assert.throws(() => renderStatus({ membership, jobs, durationsRun: true }), {
        name: 'RangeError',
        message: 'Job duration must be finite and nonnegative.',
      });
    }
  });
}

test('only an actual empty job array can certify no activity', () => {
  for (const membership of ['complete', 'partial']) {
    for (const durationsRun of [true, false]) {
      for (const roster of [{ jobs: '' }, { jobs: { length: 0 } }, { jobs: null }, {}]) {
        assert.throws(() => renderStatus({ membership, durationsRun, ...roster }), {
          name: 'TypeError',
          message: 'Jobs must be an array.',
        });
      }
    }
  }

  const report = jobs => renderStatus({ membership: 'complete', durationsRun: true, jobs });
  assert.match(report([]), /No activity in the confirmed window\./);
  assert.match(report([0]), /Jobs with measured duration: 1 of 1\.\nMeasured job minutes: 0\.\nFull duration: 0 job minutes\./);
  assert.match(report([null]), /Jobs with measured duration: 0 of 1\.\nFull duration unknown\./);
});
