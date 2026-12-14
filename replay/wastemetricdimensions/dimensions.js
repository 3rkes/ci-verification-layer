// Fictional timestamps are seconds from a common origin within each case.
export function summarize(jobs) {
  const durationsKnown = jobs.length > 0 && jobs.every(job => Number.isFinite(job.runnerSeconds));
  const endpointsKnown = jobs.length > 0 && jobs.every(job =>
    Number.isFinite(job.start) && Number.isFinite(job.end) && job.start <= job.end
  );
  return {
    runner: {
      measure: 'summed runner time',
      unit: 'runner-seconds',
      value: durationsKnown ? jobs.reduce((sum, job) => sum + job.runnerSeconds, 0) : null
    },
    span: {
      measure: 'observed job span',
      unit: 'seconds',
      value: endpointsKnown
        ? Math.max(...jobs.map(job => job.end)) - Math.min(...jobs.map(job => job.start))
        : null
    }
  };
}
