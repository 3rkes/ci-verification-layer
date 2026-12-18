'use strict';

const sections = ['roster', 'inventory', 'projection'];

function decideExit(verdicts) {
  const validInput = verdicts !== null && typeof verdicts === 'object' && !Array.isArray(verdicts);
  let status = 0;
  const diagnostics = [];

  for (const section of sections) {
    const verdict = validInput && Object.hasOwn(verdicts, section)
      ? verdicts[section]
      : undefined;

    if (verdict === 'complete') continue;

    if (verdict === 'partial') {
      status = Math.max(status, 1);
      diagnostics.push(`${section}_partial`);
    } else {
      status = 2;
      diagnostics.push(`${section}_invalid`);
    }
  }

  return { status, diagnostics };
}

module.exports = { decideExit };
