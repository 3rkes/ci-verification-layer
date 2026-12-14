// Each tick is an injected, nonnegative whole second in this simulation.
export const phases = Object.freeze(['start', 'reportReady', 'textReceived', 'jsonReceived']);

export function compareClock(ticks) {
  let previous;
  let start;
  for (const phase of phases) {
    const tick = ticks?.[phase];
    if (!Number.isSafeInteger(tick) || tick < 0 || tick < previous) {
      return { kind: 'synthetic-clock', comparison: 'unknown', phase, realTiming: 'unassessed' };
    }
    if (phase === 'start') start = tick;
    previous = tick;
  }
  return {
    kind: 'synthetic-clock',
    comparison: previous - start < 900 ? 'under-900s' : 'at-or-over-900s',
    realTiming: 'unassessed',
  };
}

// Exact fixture receipts for the requested report and invocation.
export function verifyOutputs({ scope, invocation }, { text, json }) {
  const complete = typeof scope === 'string' && scope.trim().length > 0 &&
    typeof invocation === 'string' && invocation.trim().length > 0 &&
    text === `Synthetic waste report\nScope: ${scope}\nInvocation: ${invocation}\n` &&
    json?.report === 'synthetic-waste' && json.scope === scope && json.invocation === invocation;
  return { kind: 'fixture-outputs', complete };
}
