// Fixture times are integer UTC seconds. Identity components are positive safe integers.
const integer = Number.isSafeInteger;
const id = n => integer(n) && n > 0;
const key = parts => JSON.stringify(parts);
const scoped = (item, scope) => item?.repo === scope.repo &&
  item.from === scope.from && item.until === scope.until;

export function audit(scope, roster, retention, deliveries) {
  let covered = typeof scope.repo === 'string' && scope.repo.length > 0 &&
    integer(scope.from) && integer(scope.until) && scope.from < scope.until &&
    scoped(roster, scope) && scoped(retention, scope) && retention.intact === true;
  const streams = new Map();
  function expect(parts, pageCount, jobs) {
    const name = key(parts);
    if (streams.has(name) || !id(pageCount) || !integer(jobs) || jobs < 0) covered = false;
    streams.set(name, {pageCount, jobs, pages: new Map(), ids: new Set()});
  }
  if (roster) expect([], roster.allPages, roster.allJobs);
  const parents = new Set();
  for (const parent of roster?.parents ?? []) {
    if (!id(parent.run) || parents.has(parent.run) || !id(parent.latest) ||
        parent.attempts.length !== parent.latest) covered = false;
    parents.add(parent.run);
    for (const [attempt, pages, jobs] of parent.attempts) {
      if (!id(attempt) || attempt > parent.latest) covered = false;
      expect([parent.run, attempt], pages, jobs);
    }
  }
  const listings = [new Map(), new Map()];
  const observations = new Map();
  const inside = new Set();
  const outside = new Set();
  let conflict = false;
  for (const page of deliveries) {
    const stream = streams.get(key(page.path));
    if (!scoped(page, scope) || (roster && !stream)) {
      covered = false;
      continue;
    }
    if (!id(page.number) || page.number > stream?.pageCount ||
        page.last !== (page.number === stream?.pageCount)) covered = false;
    const listing = listings[Number(page.path.length !== 0)];
    const contents = new Set();
    for (const [run, attempt, job, state, start, end] of page.rows) {
      if (![run, attempt, job].every(id) || (roster && !streams.has(key([run, attempt]))) ||
          (page.path.length && (run !== page.path[0] || attempt !== page.path[1]))) {
        covered = false;
        continue;
      }
      const identity = key([run, attempt, job]);
      stream?.ids.add(identity);
      const status = typeof state === 'string' ? state.trim().toLowerCase() : '';
      if (!['success', 'failure', 'cancelled'].includes(status) ||
          !integer(start) || !integer(end) || end < start) {
        covered = false;
        continue;
      }
      const value = key([status, start, end]);
      contents.add(key([identity, value]));
      if (observations.has(identity) && observations.get(identity) !== value) conflict = true;
      observations.set(identity, value);
      if (start < scope.from || start >= scope.until) {
        outside.add(identity);
        continue;
      }
      inside.add(identity);
      listing.set(identity, value);
    }
    const signature = key([...contents].sort());
    if (stream?.pages.has(page.number) && stream.pages.get(page.number) !== signature) covered = false;
    stream?.pages.set(page.number, signature);
  }
  for (const stream of streams.values()) {
    if (stream.pages.size !== stream.pageCount || stream.ids.size !== stream.jobs) covered = false;
  }
  const [all, attempts] = listings;
  const parity = !conflict && all.size === attempts.size &&
    [...all].every(([identity, value]) => attempts.get(identity) === value);
  return {parity, complete: Boolean(covered && parity),
    knownJobs: [...inside].filter(identity => !outside.has(identity)).length};
}
