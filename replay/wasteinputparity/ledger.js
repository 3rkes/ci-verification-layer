// Independent reference, including identities with no agreed duration.
const expected = new Map([
  ['build', 13], ['test', 17], ['lint', null], ['check', null],
]);

export function observe(pages) {
  const durations = new Map();
  for (const page of pages) {
    for (const [identity, seconds] of page) {
      if (!durations.has(identity)) durations.set(identity, new Set());
      durations.get(identity).add(seconds);
    }
  }

  const roster = new Map();
  let timed = 0;
  let observedSeconds = 0;
  for (const [identity, values] of durations) {
    const [value] = values;
    const known = values.size === 1 && Number.isSafeInteger(value) && value >= 0;
    roster.set(identity, known ? value : null);
    if (known) {
      timed++;
      observedSeconds += value;
    }
  }
  return { roster, timed, untimed: roster.size - timed, observedSeconds };
}

export function verdict({ roster, timed, untimed, observedSeconds }) {
  if (roster.size !== expected.size) return 'roster-mismatch';
  for (const [identity, seconds] of expected) {
    if (!roster.has(identity)) return 'roster-mismatch';
    if (roster.get(identity) !== seconds) return 'timing-mismatch';
  }
  return timed === 2 && untimed === 2 && observedSeconds === 30
    ? 'match' : 'subtotal-mismatch';
}
