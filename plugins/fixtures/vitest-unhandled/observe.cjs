'use strict';

function observe(modules, unhandledErrors, reason, originalExitStatus) {
  const cases = [];
  let complete = Array.isArray(modules) && modules.length > 0;
  if (complete) {
    for (const [index, row] of modules.entries()) {
      const outcome = row?.outcome;
      if (outcome !== 'passed' && outcome !== 'failed') {
        complete = false;
        continue;
      }
      cases.push({ alias: `m${index + 1}`, outcome });
    }
  }

  // An absent list gives no upper bound on process-level errors.
  const unhandledRunErrors = Array.isArray(unhandledErrors) ? unhandledErrors.length : null;
  const failedCases = cases.filter(row => row.outcome === 'failed').length;
  const certifiedSuccess = complete && reason === 'passed' && originalExitStatus === 0
    && unhandledRunErrors === 0 && failedCases === 0;

  return {
    cases,
    failedCases,
    unhandledRunErrors,
    originalExitStatus,
    certifiedSuccess,
    requiresFullSuite: !certifiedSuccess,
    misses: certifiedSuccess ? 0 : null,
  };
}

module.exports = { observe };
