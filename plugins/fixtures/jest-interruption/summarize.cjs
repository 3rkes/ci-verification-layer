'use strict';

function count(value) {
  return Number.isSafeInteger(value) && value >= 0 ? value : null;
}

function summarize(result, nativeExit) {
  const total = count(result?.numTotalTestSuites);
  const passed = count(result?.numPassedTestSuites);
  const failed = count(result?.numFailedTestSuites);
  const pending = count(result?.numPendingTestSuites);
  const interrupted = result?.wasInterrupted;
  const diagnostics = [];

  if (interrupted === true) diagnostics.push('interrupted');
  else if (interrupted !== false) diagnostics.push('unknown-interruption');

  if ([total, passed, failed, pending].includes(null)) {
    diagnostics.push('invalid-suite-count');
  } else {
    const accounted = passed + failed + pending;
    if (accounted < total) diagnostics.push('suite-shortfall');
    if (accounted > total) diagnostics.push('suite-overcount');
  }

  // This check only reconciles reported counts. Jest may never have
  // discovered some suites, and pending suites have no execution outcome.
  return {
    nativeExit,
    suites: { total, passed, failed, pending },
    diagnostics,
    interruptionCheckPassed: diagnostics.length === 0,
    inventoryComplete: null,
  };
}

module.exports = { summarize };
