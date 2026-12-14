// Local synthetic histories use whole runner-minutes and invented model units.
export function audit(jobs, rates) {
  if (jobs === null) return { timedMinutes: null, modeledSubtotal: null, modeledTotal: null, actualBilling: null };

  let timedMinutes = 0;
  let modeledUnits = 0;
  let timedJobs = 0;
  let modeledJobs = 0;
  for (const { runner, minutes } of jobs) {
    if (minutes === null) continue;
    if (!Number.isSafeInteger(minutes) || minutes < 0) throw new Error('invalid fixture minutes');
    timedJobs++;
    timedMinutes += minutes;
    const candidates = rates.filter(rate => rate.runner === runner);
    const rate = candidates[0];
    if (!rate || !candidates.every(other =>
      other.revision === rate.revision && other.units === rate.units)) continue;
    if (!Number.isSafeInteger(rate.units) || rate.units < 0) throw new Error('invalid fixture units');
    modeledJobs++;
    modeledUnits += minutes * rate.units;
  }
  return {
    timedMinutes: timedJobs || !jobs.length ? timedMinutes : null,
    modeledSubtotal: modeledJobs || !jobs.length ? modeledUnits : null,
    modeledTotal: modeledJobs === jobs.length ? modeledUnits : null,
    actualBilling: null
  };
}
