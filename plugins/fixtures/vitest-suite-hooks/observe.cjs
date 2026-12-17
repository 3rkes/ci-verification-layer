'use strict';

function observe(root, originalExitStatus) {
  const suites = [];
  const leaves = [];
  let hookFailures = 0;
  let failedLeaves = 0;
  let complete = true;
  let suiteFailed = false;

  function completion(value) {
    if (value === 'passed' || value === 'failed') return value;
    complete = false;
    return 'unresolved';
  }

  function visit(suite) {
    const alias = `s${suites.length + 1}`;
    const beforeAll = completion(suite?.beforeAll);
    const afterAll = completion(suite?.afterAll);
    suites.push({ alias, beforeAll, afterAll });
    if (beforeAll === 'failed') hookFailures++;
    if (afterAll === 'failed') hookFailures++;
    // Aggregate failure can veto success but cannot identify a hook.
    if (suite?.outcome === 'failed') suiteFailed = true;

    if (!Array.isArray(suite?.children) || !suite.children.length) {
      complete = false;
      return;
    }
    for (const child of suite.children) {
      if (child?.kind === 'suite') {
        visit(child);
      } else if (child?.kind === 'test') {
        let outcome = child.outcome;
        if (outcome === 'unstarted') complete = false;
        else outcome = completion(outcome);
        if (outcome === 'failed') failedLeaves++;
        leaves.push({ alias: `t${leaves.length + 1}`, suite: alias, outcome });
      } else {
        complete = false;
      }
    }
  }

  visit(root);
  const certifiedSuccess = complete && !suiteFailed && !hookFailures
    && !failedLeaves && originalExitStatus === 0;
  return {
    suites, leaves, hookFailures, failedLeaves, originalExitStatus,
    certifiedSuccess, requiresFullSuite: !certifiedSuccess,
    misses: certifiedSuccess ? 0 : null,
  };
}

module.exports = { observe };
