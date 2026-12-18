// A script covers one synthetic scope. Discovery precedes the ordered page
// outcomes. Each attempted event consumes one unit, including a denied or
// timed-out attempt. The fake clock counts ticks until an exclusive deadline.
// Only successful pages move from pending to observed, including zero rows.
export function SimulateBudget(allowance, fakeClock, scriptedEvents) {
  const { scope, discovery, pages } = scriptedEvents;
  let ticks = fakeClock.ticksLeft;
  if (!Number.isSafeInteger(allowance) || allowance < 0 ||
      !Number.isSafeInteger(ticks) || ticks < 0 ||
      typeof scope !== 'string' || !scope.trim() || !Array.isArray(pages)) {
    throw new TypeError('Invalid scenario');
  }

  const receipt = {
    scope, remaining: allowance, discovered: false,
    observed: [], pending: pages.map((_, i) => i + 1),
    status: 'complete',
  };

  function attempt(event) {
    if (receipt.remaining === 0) return 'exhausted';
    if (ticks === 0) return 'timeout';
    receipt.remaining--;
    if (!Number.isSafeInteger(event.ticks) || event.ticks < 0) {
      throw new TypeError('Invalid event duration');
    }
    ticks -= event.ticks;
    if (ticks <= 0) return 'timeout';
    if (event.outcome === 'denied') return 'denied';
    if (event.outcome !== 'ok') throw new TypeError('Unknown outcome');
    return 'complete';
  }

  receipt.status = attempt(discovery);
  if (receipt.status !== 'complete') return receipt;
  receipt.discovered = true;

  for (const page of pages) {
    receipt.status = attempt(page);
    if (receipt.status !== 'complete') break;
    if (!Number.isSafeInteger(page.rows) || page.rows < 0) {
      throw new TypeError('Missing or invalid observed count');
    }
    receipt.observed.push({ page: receipt.observed.length + 1, rows: page.rows });
  }
  receipt.pending = receipt.pending.slice(receipt.observed.length);
  return receipt;
}
