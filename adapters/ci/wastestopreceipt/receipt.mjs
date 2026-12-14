const stopReasons = new Set(['deadline', 'quota']);

function observedCount(value) {
  return Number.isSafeInteger(value) && value >= 0 ? Math.abs(value) : null;
}

function simulatedTiming(clock) {
  const start = observedCount(clock?.startMs);
  const end = observedCount(clock?.endMs);
  if (start === null || end === null || end < start) {
    return { state: 'unknown', elapsedMs: null };
  }
  return { state: 'simulated', elapsedMs: end - start };
}

export function stopReceipt({ partial, reason, clock } = {}) {
  return {
    partial: {
      pagesRead: observedCount(partial?.pagesRead),
      runsObserved: observedCount(partial?.runsObserved)
    },
    reason: stopReasons.has(reason) ? reason : 'unknown',
    timing: simulatedTiming(clock)
  };
}
