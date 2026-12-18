'use strict';

function mean(values) {
  if (!values.every(Number.isFinite)) return null;
  return values.reduce((sum, value) => sum + value, 0) / values.length;
}

// Each array contains preclassified synthetic { stratum, cost } observations.
function auditMatched(first, second) {
  const strata = new Map();
  for (const [side, rows] of [first, second].entries()) {
    for (const { stratum, cost } of rows) {
      if (!strata.has(stratum)) strata.set(stratum, [[], []]);
      strata.get(stratum)[side].push(cost);
    }
  }

  const differences = new Map();
  const unmatched = { first: 0, second: 0 };
  for (const [stratum, [left, right]] of strata) {
    // Match whole strata, so unequal group sizes still contribute all values.
    if (!left.length || !right.length) {
      unmatched.first += left.length;
      unmatched.second += right.length;
      continue;
    }
    const a = mean(left);
    const b = mean(right);
    differences.set(stratum, a === null || b === null ? null : a - b);
  }
  return { differences, unmatched };
}

module.exports = { auditMatched };
