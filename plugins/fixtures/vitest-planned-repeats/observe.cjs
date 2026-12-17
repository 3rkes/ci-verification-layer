'use strict';

// Synthetic aliases only. Each plan entry names one scheduled execution.
function slotKey(record) {
  const { leaf, slot } = record ?? {};
  if (typeof leaf !== 'string' || !/^t[1-9][0-9]*$/.test(leaf) ||
      !Number.isSafeInteger(slot) || slot < 0) return null;
  return leaf + ':' + slot;
}

function plannedRepeats({ plan, events, exitCode }) {
  const scheduled = new Set();
  const seen = new Set();
  const failed = new Set();
  const affected = new Set();
  let valid = Array.isArray(plan) && plan.length > 0 && Array.isArray(events);
  let observedFailure = false;

  for (const entry of Array.isArray(plan) ? plan : []) {
    const key = slotKey(entry);
    if (!key || scheduled.has(key)) valid = false;
    else scheduled.add(key);
  }

  for (const event of Array.isArray(events) ? events : []) {
    const failure = event?.status === 'fail';
    observedFailure ||= failure;
    const key = slotKey(event);
    if (!scheduled.has(key) || event.kind !== 'repeat' || event.retry !== 0 ||
        (!failure && event.status !== 'pass')) {
      valid = false;
      continue;
    }

    // Conflicting duplicates cannot erase a failure, in either order.
    if (seen.has(key)) valid = false;
    seen.add(key);
    if (failure) {
      failed.add(key);
      affected.add(event.leaf);
    }
  }

  const complete = valid && seen.size === scheduled.size;
  return {
    exitCode,
    complete,
    fullSuiteRequired: !complete,
    observedFailure,
    failedExecutions: failed.size,
    affectedLeaves: affected.size,
    selectionMisses: null, // No selection comparison, even for complete evidence.
  };
}

module.exports = { plannedRepeats };
