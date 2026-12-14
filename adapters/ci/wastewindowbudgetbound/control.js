// Offline model. Bounds describe this synthetic window only.
const pageBounds = Object.freeze({ discovery: 2, older: 1, runRoster: 2, attemptRoster: 2 });
const runBound = 2;
export const estimate = pageBounds.discovery + pageBounds.older + runBound * (pageBounds.runRoster + pageBounds.attemptRoster);

export function collect(get, allowance) {
  if (!Number.isSafeInteger(allowance) || allowance < 0) throw new RangeError('allowance');
  const counts = {};
  const rows = [];
  const runs = new Map();
  let spent = 0;
  let incomplete;
  function stop(reason, endpoint, page) {
    incomplete = { status: 'incomplete', reason, endpoint, page, counts, rows };
  }
  function walk(kind, endpoint, accept) {
    for (let page = 1; ; page++) {
      if (page > pageBounds[kind]) return stop('page-bound', endpoint, page);
      if (spent >= allowance) return stop('request-budget', endpoint, page);
      spent++;
      counts[endpoint] = (counts[endpoint] ?? 0) + 1;
      let response;
      try {
        response = get(endpoint, page);
      } catch {
        return stop('transport-error', endpoint, page);
      }
      if (!response || !Array.isArray(response.items) ||
          !(response.next === null || response.next === page + 1) ||
          !accept(response.items)) return stop('ambiguous-response', endpoint, page);
      if (response.next === null) return;
    }
  }
  walk('discovery', 'runs/window', items => {
    for (const item of items) {
      if (!item || typeof item.run !== 'string' || !/^[a-z]+$/.test(item.run) ||
          !Number.isSafeInteger(item.attempt) || item.attempt < 1 ||
          runs.has(item.run) || runs.size >= runBound) return false;
      runs.set(item.run, item.attempt);
    }
    return true;
  });
  if (incomplete) return incomplete;
  walk('older', 'runs/older', items => items.length === 1 && items[0]?.beforeWindow === true);
  for (const [run, attempt] of runs) {
    if (incomplete) break;
    const runJobs = new Set();
    const attemptJobs = new Set();
    const runPath = 'runs/' + run + '/jobs';
    const attemptPath = 'runs/' + run + '/attempts/' + attempt + '/jobs';
    function addJobs(items, seen) {
      if (items.some(id => typeof id !== 'string' || !id || seen.has(id)) ||
          new Set(items).size !== items.length) return false;
      for (const id of items) seen.add(id);
      return true;
    }
    walk('runRoster', runPath, items => addJobs(items, runJobs));
    if (incomplete) break;
    walk('attemptRoster', attemptPath, items => addJobs(items, attemptJobs));
    for (const job of attemptJobs) {
      if (runJobs.has(job)) rows.push({ run, attempt, job });
    }
    if (!incomplete && (runJobs.size !== attemptJobs.size ||
        [...attemptJobs].some(id => !runJobs.has(id)))) {
      incomplete = { status: 'incomplete', reason: 'roster-disagreement',
        endpoint: attemptPath, counts, rows };
    }
  }
  return incomplete ?? { status: 'complete', counts, rows };
}
