type Job = {
  repo_id: string; run_id: string; run_attempt_id: string; job_id: string;
  workflow_id: string; status: string; started_at: string | null; ended_at: string | null; runner_category: string;
};
export type Page = { records: Job[]; state: string; reason: string | null };

// Compatible observations may fill missing facts or advance a running job to terminal.
function reconcile(previous: Job, incoming: Job): Job | null {
  const merged = { ...previous };
  if (previous.workflow_id !== incoming.workflow_id) return null;
  for (const field of ['started_at', 'ended_at'] as const) {
    if (previous[field] !== null && incoming[field] !== null && previous[field] !== incoming[field]) return null;
    merged[field] = previous[field] ?? incoming[field];
  }
  if (previous.runner_category !== incoming.runner_category) {
    if (previous.runner_category === 'unknown') merged.runner_category = incoming.runner_category;
    else if (incoming.runner_category !== 'unknown') return null;
  }
  if (previous.status !== incoming.status) {
    const stages = ['pending', 'running'];
    // An unknown observation has no status evidence. Distinct terminal states conflict.
    const rank = (status: string) => status === 'unknown' ? -1 : stages.includes(status) ? stages.indexOf(status) : 2;
    if (rank(previous.status) === rank(incoming.status)) return null;
    if (rank(previous.status) < rank(incoming.status)) merged.status = incoming.status;
  }
  return merged;
}

function hasZonedDateTime(timestamp: string): boolean {
  // Date.parse otherwise assumes UTC midnight or the host's local timezone.
  // Date.parse truncates fractional seconds after three digits. Only zeros may follow.
  if (!/^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}(?::\d{2}(?:\.\d{1,3}0*)?)?(?:Z|[+-]\d{2}:?\d{2})$/i.test(timestamp)) return false;
  // Round-trip the written date alone so a timezone offset cannot shift the day.
  const day = timestamp.slice(0, 10);
  const date = new Date(day + 'T00:00:00Z');
  return Number.isFinite(date.getTime()) && date.toISOString().slice(0, 10) === day;
}

export function panel(name: string, history: Page[]): string {
  const terminal = history.at(-1) ?? { state: 'unavailable', reason: 'unavailable: no history pages' };
  const jobs = new Map<string, Job | null>();
  for (const page of history) {
    for (const job of page.records) {
      const key = JSON.stringify([job.repo_id, job.run_id, job.run_attempt_id, job.job_id]);
      const prior = jobs.get(key);
      if (prior === null) continue; // Quarantine survives subsequent replays.
      jobs.set(key, prior ? reconcile(prior, job) : job);
    }
  }

  let seconds = 0, timed = 0, priced = 0, modeledMinutes = 0;
  let conflicts = 0;
  let unpricedSeconds = 0;
  for (const job of jobs.values()) {
    if (job === null) {
      conflicts++;
      continue;
    }
    if (job.status !== 'completed' || job.started_at === null || job.ended_at === null) continue;
    if (!hasZonedDateTime(job.started_at) || !hasZonedDateTime(job.ended_at)) continue;
    const elapsed = (Date.parse(job.ended_at) - Date.parse(job.started_at)) / 1000;
    if (!(elapsed >= 0)) continue;
    timed++;
    seconds += elapsed;
    if (job.runner_category === 'linux') {
      priced++;
      modeledMinutes += Math.ceil(elapsed / 60);
    } else {
      unpricedSeconds += elapsed;
    }
  }

  const exhaustive = terminal.state === 'complete' && conflicts === 0;
  const empty = exhaustive && jobs.size === 0;
  const denominator = exhaustive ? String(jobs.size) : 'unknown';
  const durationKnown = timed > 0 || empty;
  const priceKnown = priced > 0 || empty;
  const durationScope = exhaustive && timed === jobs.size ? 'total' : 'partial subtotal';
  const priceScope = exhaustive && priced === jobs.size ? 'total' : 'partial subtotal';
  return [
    'History — ' + name + (terminal.reason ? ' (' + terminal.reason + ')' : ''),
    'Conflicting attempts: ' + conflicts,
    'Observed job attempts / window attempts: ' + jobs.size + ' / ' + denominator,
    'Observed runtime: ' + (durationKnown ? seconds + ' s (' + durationScope + ')' : 'unknown'),
    'Timed / observed attempts: ' + timed + ' / ' + jobs.size,
    'Observed attempts with unknown duration: ' + (jobs.size - timed),
    'Estimated runner cost: ' + (conflicts ? 'unverified (conflicting evidence)' : priceKnown ? 'USD ' + (modeledMinutes * 0.008).toFixed(3) + ' (' + priceScope + ')' : 'unknown'),
    'Priced / observed attempts: ' + priced + ' / ' + jobs.size,
    'Timed attempts excluded from estimate: ' + (durationKnown ? (timed - priced) + ' (' + unpricedSeconds + ' s observed)' : 'unknown')
  ].join('\n');
}
