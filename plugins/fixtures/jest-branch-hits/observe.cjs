'use strict';

// armCount comes from the expected branch layout, independently of the counters.
// Only a measured result can describe an empty set of hit arms.
function observe(sample, branchId, armCount) {
  const unknown = { status: 'unknown' };
  if (sample?.scope !== 'isolated' || sample.complete !== true ||
      !Number.isSafeInteger(armCount) || armCount < 1 ||
      typeof branchId !== 'string' || !branchId) return unknown;

  const branches = sample.b;
  if (!branches || typeof branches !== 'object' || Array.isArray(branches) ||
      !Object.hasOwn(branches, branchId)) return unknown;

  const counters = branches[branchId];
  if (!Array.isArray(counters) || counters.length !== armCount) return unknown;

  const arms = [];
  for (let i = 0; i < armCount; i++) {
    if (!Object.hasOwn(counters, i)) return unknown;
    const count = counters[i];
    if (!Number.isSafeInteger(count) || count < 0) return unknown;
    if (count > 0) arms.push(i);
  }
  return { status: 'measured', arms };
}

module.exports = { observe };
