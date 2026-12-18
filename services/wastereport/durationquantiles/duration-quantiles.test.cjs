'use strict';

const { describe, it } = require('node:test');
const assert = require('node:assert/strict');
const { durationQuantiles } = require('./duration-quantiles.cjs');

describe('duration quantiles', () => {
  it('uses nearest ranks in both scopes and preserves caller order', () => {
    const input = Array.from({ length: 20 }, (_, i) => 20 - i);
    const original = [...input];
    const expected = { n: 20, p50Seconds: 10, p95Seconds: 19 };
    assert.deepEqual(durationQuantiles(input, true), { observed: expected, full: expected });
    assert.deepEqual(input, original);
  });

  it('counts repeated zero durations as separate jobs', () => {
    const expected = { n: 3, p50Seconds: 0, p95Seconds: 9 };
    assert.deepEqual(durationQuantiles([0, 0, 9], true), { observed: expected, full: expected });
  });

  it('uses a single known duration for both ranks', () => {
    const expected = { n: 1, p50Seconds: 7, p95Seconds: 7 };
    assert.deepEqual(durationQuantiles([7], true), { observed: expected, full: expected });
  });

  it('withholds full ranks when a duration is missing', () => {
    assert.deepEqual(durationQuantiles([0, null, 9], true), {
      observed: { n: 2, p50Seconds: 0, p95Seconds: 9 },
      full: { n: 3, p50Seconds: null, p95Seconds: null },
    });
  });

  it('withholds full ranks and population size for incomplete inventory', () => {
    assert.deepEqual(durationQuantiles([0, 9], false), {
      observed: { n: 2, p50Seconds: 0, p95Seconds: 9 },
      full: { n: null, p50Seconds: null, p95Seconds: null },
    });
  });

  it('returns no ranks for empty or all-missing samples', () => {
    const empty = { n: 0, p50Seconds: null, p95Seconds: null };
    assert.deepEqual(durationQuantiles([], true), { observed: empty, full: empty });
    assert.deepEqual(durationQuantiles([null, undefined], true), {
      observed: empty,
      full: { n: 2, p50Seconds: null, p95Seconds: null },
    });
  });

  it('rejects a negative duration before returning any ranks', () => {
    assert.throws(() => durationQuantiles([0, -1, 9], true), RangeError);
  });
});
