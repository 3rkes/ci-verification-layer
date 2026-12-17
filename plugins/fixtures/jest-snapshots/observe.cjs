'use strict';

function observe(aggregate, exitStatus) {
  const failure = aggregate?.snapshot?.failure;
  const snapshotVerdict = typeof failure === 'boolean'
    ? (failure ? 'failed' : 'passed')
    : 'unknown';

  const failedAssertions = [];
  const suites = aggregate?.testResults;
  let assertionCount = 0;
  let failedSuiteCount = 0;
  for (const suite of Array.isArray(suites) ? suites : []) {
    if (suite?.status === 'failed') failedSuiteCount++;
    if (!Array.isArray(suite?.assertionResults)) continue;
    for (const assertion of suite.assertionResults) {
      assertionCount++;
      if (assertion?.status === 'failed') {
        failedAssertions.push(`a${assertionCount}`);
      }
    }
  }

  return {
    exitStatus,
    snapshotVerdict,
    suiteCount: Array.isArray(suites) ? suites.length : null,
    failedSuiteCount,
    assertionCount,
    failedAssertions,
    // A single run has no selection baseline for measuring misses.
    misses: null,
    runFullSuite: true,
  };
}

module.exports = { observe };
