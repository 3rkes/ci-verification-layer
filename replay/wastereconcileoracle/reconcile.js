// Offline oracle for synthetic job durations within one report.
export function reconcile(pages, modeledSeconds = null) {
  const durations = new Map();
  for (const page of pages) {
    for (const [job, seconds] of page) {
      if (!durations.has(job)) durations.set(job, new Set());
      if (seconds !== null) durations.get(job).add(seconds);
    }
  }

  const measured = new Map();
  const missing = [];
  const conflicts = [];
  let observedSeconds = 0;
  const roster = [...durations.keys()].sort();
  for (const job of roster) {
    const values = durations.get(job);
    if (values.size === 0) missing.push(job);
    else if (values.size > 1) conflicts.push(job);
    else {
      const [seconds] = values;
      measured.set(job, seconds);
      observedSeconds += seconds;
    }
  }
  return { roster, measured, timedCount: measured.size,
    observedSeconds, missing, conflicts, modeledSeconds };
}
