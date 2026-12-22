'use strict';

function count(value) {
  return Number.isSafeInteger(value) && value >= 0 ? value : null;
}

function reconcileAssertions(result, diagnostics) {
  const fields = ['numTotalTests', 'numPassedTests', 'numFailedTests', 'numPendingTests', 'numTodoTests'];
  // Suite-only reports provide no assertion evidence.
  if (!fields.some(key => Object.hasOwn(result ?? {}, key))) return;

  const values = fields.map(key => Object.hasOwn(result, key) ? count(result[key]) : null);
  const [total, passed, failed, pending, todo] = values;
  if (values.some((value, i) => value === null && Object.hasOwn(result, fields[i]))) {
    diagnostics.push('invalid-assertion-count');
  } else if (values.includes(null)) {
    diagnostics.push('unknown-assertion-count');
  } else {
    const accounted = passed + failed + pending + todo;
    if (accounted < total) diagnostics.push('assertion-shortfall');
    if (accounted > total) diagnostics.push('assertion-overcount');
  }
  return { total, passed, failed, pending, todo };
}

function summarize(result, nativeExit) {
  const field = key => Object.hasOwn(result ?? {}, key) ? result[key] : undefined;
  const total = count(field('numTotalTestSuites'));
  const passed = count(field('numPassedTestSuites'));
  const failed = count(field('numFailedTestSuites'));
  const pending = count(field('numPendingTestSuites'));
  const interrupted = field('wasInterrupted');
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

  const assertions = reconcileAssertions(result, diagnostics);

  // This check only reconciles reported counts. Jest may never have
  // discovered some suites, and pending suites have no execution outcome.
  return {
    nativeExit,
    suites: { total, passed, failed, pending },
    ...(assertions && { assertions }),
    diagnostics,
    interruptionCheckPassed: diagnostics.length === 0,
    inventoryComplete: null,
  };
}

module.exports = { summarize };
