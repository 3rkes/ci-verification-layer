'use strict';

// Jest has already applied the expected-failure marker (failing).
function expectedFailureStatus(assertion) {
  switch (assertion?.status) {
    case 'passed':
    case 'failed':
    case 'pending':
      return assertion.status;
    default:
      return 'unknown';
  }
}

function observe(exitCode, assertions) {
  const results = Array.isArray(assertions) ? Array.from(assertions, (assertion, index) => ({
    alias: `a${index + 1}`,
    status: expectedFailureStatus(assertion),
  })) : [];

  return {
    exitCode,
    results,
    failures: results.filter(result => result.status === 'failed').map(result => result.alias),
    // No selection comparison is available, even for a complete green run.
    selectionMisses: 'unknown',
    fallback: 'full-suite',
  };
}

module.exports = { expectedFailureStatus, observe };
