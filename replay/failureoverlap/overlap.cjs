'use strict';

// Synthetic failure states only. Boundaries are seconds in [start, end).
function summarize(intervals) {
  const events = [];
  for (const { lane, start, end } of intervals) {
    if (!Number.isFinite(start) || !Number.isFinite(end) || end < start) {
      return { withheld: true };
    }
    if (start === end) continue;
    events.push({ time: start, lane, delta: 1 }, { time: end, lane, delta: -1 });
  }
  events.sort((a, b) => a.time - b.time);

  // Count open intervals per lane so a nested interval cannot close its parent.
  const active = new Map();
  let peak = 0;
  let overlapSeconds = 0;
  let previous;
  for (const { time, lane, delta } of events) {
    // Only score positive spans, after all changes at the previous boundary.
    if (time > previous) {
      peak = Math.max(peak, active.size);
      if (active.size >= 2) overlapSeconds += time - previous;
    }
    const count = (active.get(lane) ?? 0) + delta;
    if (count === 0) active.delete(lane);
    else active.set(lane, count);
    previous = time;
  }
  return { peak, overlapSeconds };
}

function failureOverlap(intervals) {
  const groups = new Map();
  for (const interval of intervals) {
    const { revision } = interval;
    if (!groups.has(revision)) groups.set(revision, []);
    groups.get(revision).push(interval);
  }
  const results = new Map();
  for (const [revision, group] of groups) results.set(revision, summarize(group));
  return results;
}

module.exports = { failureOverlap };
