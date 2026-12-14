// Private synthetic oracle. Bounds and timestamps are UTC epoch seconds.
function inspect(search, reasons) {
  let token = 'first';
  const seen = new Set();
  const jobs = [];
  while (token !== null) {
    if (seen.has(token) || seen.size >= search.pageLimit) {
      reasons.add('pagination-cap');
      break;
    }
    const page = search.pages[token];
    if (!page) {
      reasons.add('lost-page');
      break;
    }
    seen.add(token);
    jobs.push(...page.jobs);
    token = page.next;
  }
  return jobs;
}

function executionKey(row) {
  return JSON.stringify([row.run, row.attempt, row.job]);
}

function inWindow(start, from, to) {
  return Number.isSafeInteger(start) && start >= from && start < to;
}

export function summarize(fixture) {
  const { from, to, search, partitions, retentionKnown } = fixture;
  const roster = new Set();
  const timing = new Set();
  if (!retentionKnown) roster.add('retention-unknown');
  const jobs = inspect(search, roster);
  if (jobs.length >= 1000) {
    const broadMembers = jobs.filter(row => inWindow(row.start, from, to));
    const partitionMembers = new Set();
    let coveredUntil = from;
    let exhaustive = true;
    for (const part of [...partitions].sort((a, b) => a.from - b.from)) {
      const gaps = new Set();
      const rows = inspect(part.search, gaps);
      if (part.from !== coveredUntil || part.to <= part.from ||
          rows.length >= 1000 || gaps.size) exhaustive = false;
      coveredUntil = part.to;
      for (const row of rows) {
        if (inWindow(row.start, part.from, part.to)) partitionMembers.add(executionKey(row));
        else roster.add('invalid-partition-start');
      }
      jobs.push(...rows);
    }
    if (!exhaustive || coveredUntil !== to) roster.add('search-result-cap');
    else if (broadMembers.some(row => !partitionMembers.has(executionKey(row)))) {
      roster.add('missing-partition-member');
    }
  }

  const executions = new Map();
  for (const row of jobs) {
    const key = executionKey(row);
    if (!executions.has(key)) executions.set(key, { starts: new Set(), durations: new Set() });
    const entry = executions.get(key);
    if (Number.isSafeInteger(row.start)) entry.starts.add(row.start);
    if (Number.isSafeInteger(row.seconds) && row.seconds >= 0) entry.durations.add(row.seconds);
  }
  let known = 0, unresolved = 0, measured = 0, seconds = 0;
  for (const { starts, durations } of executions.values()) {
    if (starts.size !== 1) {
      unresolved++;
      roster.add('uncertain-start');
      continue;
    }
    const [start] = starts;
    if (start < from || start >= to) continue;
    known++;
    if (durations.size !== 1) {
      timing.add(durations.size ? 'conflicting-duration' : 'unavailable-duration');
      continue;
    }
    measured++;
    seconds += [...durations][0];
  }
  const complete = !roster.size && !timing.size;
  return {
    cohortReasons: [...roster].sort(), durationReasons: [...timing].sort(),
    known, unresolved, measured,
    observedSeconds: measured || (complete && !known) ? seconds : null,
    fullSeconds: complete ? seconds : null, actualBilling: null
  };
}
