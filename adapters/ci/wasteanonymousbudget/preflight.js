const count = value => Number.isSafeInteger(value) && value >= 0;
const pages = value => count(value) && value > 0;

// Page bounds include the first page. Each entry represents one run, with
// older controls supplied separately from the selected runs.
function forecast(plan) {
  if (!pages(plan?.discoveryPages)) return null;
  let total = plan.discoveryPages;
  for (const group of [plan.runs, plan.olderControls]) {
    if (!Array.isArray(group)) return null;
    for (const run of group) {
      for (const bound of [run?.firstTraversalPages, run?.secondTraversalPages]) {
        if (!pages(bound) || bound > Number.MAX_SAFE_INTEGER - total) return null;
        total += bound;
      }
    }
  }
  return total;
}

export function preflight(plan, allowance) {
  const requests = forecast(plan);
  let primaryBudget = 'unknown';
  if (count(allowance?.limit) && count(allowance?.remaining) &&
      allowance.remaining <= allowance.limit) {
    if (allowance.remaining === 0) primaryBudget = 'depleted';
    else if (requests !== null) {
      primaryBudget = requests <= allowance.remaining ? 'fits' : 'insufficient';
    }
  }
  return {
    requests, primaryBudget, planningAllowed: primaryBudget === 'fits',
    capture: 'unobserved', timing: 'unmeasured', retry: 'not-scheduled',
  };
}
