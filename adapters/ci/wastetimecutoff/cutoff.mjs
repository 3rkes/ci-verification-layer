// All inputs are canned. Expected paths and child IDs come from a separate fixture.
export const Reason = Object.freeze({
  runs: 'run_inventory_mismatch',
  attempts: 'attempt_inventory_unresolved',
  jobs: 'job_inventory_unresolved',
  path: 'expected_path_unvisited',
  cap: 'request_cap_reached',
});

export function traverse({ read, expected, lower, upper, cap }) {
  if (!Number.isSafeInteger(cap) || cap < 0) throw new RangeError('invalid cap');
  const requests = [];
  const jobs = [];
  const reasons = new Set();
  const visited = new Set();

  function page(path, kind) {
    if (requests.length === cap) {
      reasons.add(Reason.cap);
      return [];
    }
    requests.push(path);
    const rows = read(path);
    const ids = rows?.map(row => row.id);
    const wanted = expected.get(path);
    if (ids && wanted && ids.length === wanted.length &&
        new Set(ids).size === ids.length && wanted.every(id => ids.includes(id))) {
      visited.add(path);
    } else {
      reasons.add(Reason[kind]);
    }
    return rows ?? [];
  }

  for (const run of page('runs', 'runs')) {
    const attempts = 'runs/' + run.id + '/attempts';
    for (const attempt of page(attempts, 'attempts')) {
      for (const job of page(attempts + '/' + attempt.id + '/jobs', 'jobs')) {
        const start = Date.parse(job.started);
        if (lower <= start && start < upper) jobs.push(job.id);
      }
    }
  }
  if (!reasons.size && [...expected.keys()].some(path => !visited.has(path))) reasons.add(Reason.path);
  const complete = reasons.size === 0;
  return { jobs, complete, reasons: [...reasons], requests };
}
