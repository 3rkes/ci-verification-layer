'use strict';

function field(state, unit, value = null) {
  return { state, unit, value };
}

function valid(value) {
  return Number.isSafeInteger(value) && value >= 0;
}

// All four normalized summaries describe the same synthetic window.
// Attribution completeness includes resolved start membership. Accounting
// and queue completeness independently require their respective timings.
function BuildFindingInput(normalizedEvidence = {}) {
  const { attribution, accounting, retry, queue } = normalizedEvidence ?? {};
  const jobs = attribution?.observedJobs;
  const scope = !valid(jobs) ? 'missing'
    : attribution.complete === true ? 'complete' : 'partial';

  function total(value, complete, unit = 'ms') {
    if (scope === 'missing' || !valid(value)) return field('unknown', unit);
    if (scope !== 'complete' || !complete) return field('incomplete', unit);
    return field('measured', unit, value);
  }

  // The producer supplies an observed bound even if some attempts are
  // unattributed. Only a matching exact subtotal can certify retry time.
  const lower = retry?.lower_ms;
  const exact = retry?.exact_ms;
  const boundKnown = scope !== 'missing' && valid(lower);
  const durationComplete = accounting?.complete === true && valid(accounting.jobMs);
  const estimate = accounting?.estimatedCents;

  return {
    scope,
    jobs: total(jobs, true, 'jobs'),
    jobTime: total(accounting?.jobMs, durationComplete),
    queueTime: total(queue?.ms, queue?.complete === true),
    retryLowerBound: boundKnown
      ? field('lower_bound', 'ms', lower) : field('unknown', 'ms'),
    retryTime: boundKnown && exact === null
      ? field('incomplete', 'ms')
      : total(exact, durationComplete && boundKnown && exact === lower),
    observedCost: valid(estimate)
      ? field('estimated', 'USD cents', estimate) : field('unknown', 'USD cents'),
    // No billing evidence exists in this local contract.
    actualBilled: field('unknown', 'USD cents'),
  };
}

module.exports = { BuildFindingInput };
