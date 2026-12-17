'use strict';

// Fixed synthetic roster. Never derive identities from Jest diagnostics.
const roster = new Map([
  ['f1', 'c1'],
  ['f2', 'c2'],
]);

function observe({ testResults, nativeStatus }) {
  const remaining = new Map(roster);
  const cases = [];
  let unresolved = false;
  for (const file of Array.isArray(testResults) ? testResults : []) {
    const alias = remaining.get(file?.name);
    if (!alias) {
      unresolved = true;
      continue;
    }
    remaining.delete(file.name);
    const rows = file.assertionResults;
    if (!Array.isArray(rows) || rows.length !== 1 || rows[0]?.fullName !== alias) {
      unresolved = true;
      continue;
    }

    const status = rows[0].status;
    if (status !== 'passed' && status !== 'failed') {
      unresolved = true;
      continue;
    }
    cases.push({ alias, status });
    // A passing row survives a failed afterAll, but cannot explain the suite.
    if (file.testExecError != null || file.status !== status) unresolved = true;
  }

  const expectedStatus = cases.some(row => row.status === 'failed') ? 1 : 0;
  return {
    nativeStatus,
    cases,
    complete: !unresolved && remaining.size === 0 && nativeStatus === expectedStatus,
    // No selection evidence in this fixture, even for a complete control.
    misses: null,
  };
}

module.exports = { observe };
