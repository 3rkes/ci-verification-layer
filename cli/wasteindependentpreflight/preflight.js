'use strict';

const start = '2024-02-01T00:00:00.000Z';
const end = '2024-03-02T00:00:00.000Z';
const interval = '[start,end)';

function pinnedScope(id) {
  return Object.freeze({ id, start, end, interval });
}

const target = pinnedScope('fixture-target');
const control = pinnedScope('fixture-control');

function matches(binding, expected) {
  return binding != null && Object.keys(expected).every(
    key => Object.hasOwn(binding, key) && binding[key] === expected[key]
  );
}

function runPreflight(request, { startStopwatch, collect }) {
  if (!matches(request?.target, target) || !matches(request?.control, control)) {
    throw new RangeError('Frozen target or control binding mismatch');
  }
  const verified = Object.freeze({ target, control });
  startStopwatch(verified);
  return collect(verified);
}

module.exports = { runPreflight };
