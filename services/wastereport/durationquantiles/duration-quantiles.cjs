'use strict';

// One entry per execution. Null and undefined mean missing, zero is observed.
function durationQuantiles(durations, inventoryComplete) {
  if (!Array.isArray(durations) || typeof inventoryComplete !== 'boolean') {
    throw new TypeError('Expected a duration array and a boolean inventoryComplete');
  }

  const seconds = [];
  for (const value of durations) {
    if (value == null) continue;
    if (!Number.isSafeInteger(value) || value < 0) {
      throw new RangeError('Expected nonnegative safe integer seconds');
    }
    seconds.push(value);
  }

  seconds.sort((a, b) => a - b);
  const n = seconds.length;
  const rank = percent => n ? seconds[Math.ceil(percent * n / 100) - 1] : null;
  const observed = { n, p50Seconds: rank(50), p95Seconds: rank(95) };
  const full = inventoryComplete && n === durations.length
    ? { ...observed }
    : { n: inventoryComplete ? durations.length : null, p50Seconds: null, p95Seconds: null };

  return { observed, full };
}

module.exports = { durationQuantiles };
