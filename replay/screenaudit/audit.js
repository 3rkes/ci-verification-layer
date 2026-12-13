const { isDeepStrictEqual } = require('node:util');
const { candidate, summarize } = require('../rejectionfixture/fixture');

const gates = ['public-marks', 'tested-tree', 'independent-inventory', 'original-retry-proof'];
const positive = value => Number.isSafeInteger(value) && value > 0;
const sha = value => typeof value === 'string' && /^[a-f0-9]{40}$/.test(value);

function fixture() {
  const good = candidate(1);
  const partial = candidate(2);
  partial.inventory.tests.push('unit/outstanding');
  partial.observations.pop();
  const unsupported = candidate(1);
  unsupported.provenance.repository = 'synthetic/other';
  unsupported.testedTree = 'b'.repeat(40);
  unsupported.marks.reportPublic = false;
  for (const row of [good, partial, unsupported]) {
    row.decision = { provenance: { ...row.provenance }, selected: [] };
  }
  return [good, partial, unsupported];
}

function audit(records) {
  const screened = new Set(), eligible = new Set(), multiple = new Set();
  const failedPRs = new Map(gates.map(gate => [gate, new Set()]));
  const reports = new Map(), omitted = new Set();
  let complete = records.length > 0;
  for (const row of records) {
    const p = row.provenance;
    if (!p || typeof p.repository !== 'string' || !/^synthetic\/[a-z0-9-]+$/.test(p.repository) ||
        !positive(p.pr) || !positive(p.run) || !positive(p.attempt) ||
        !sha(p.head) || !sha(p.expectedTree) || typeof p.report !== 'string' || !p.report.trim())
      throw new Error('Incomplete synthetic provenance');
    const pr = JSON.stringify([p.repository, p.pr]);
    const run = [p.repository, p.pr, p.head, p.run, p.attempt];
    const report = JSON.stringify([...run, p.report]);
    if (reports.has(report)) {
      if (!isDeepStrictEqual(reports.get(report), row)) throw new Error('Conflicting report');
      continue;
    }
    reports.set(report, row);
    const { failed } = summarize([row]).rows[0];
    screened.add(pr);
    if (!failed.length) eligible.add(pr);
    if (failed.length > 1) multiple.add(pr);
    for (const gate of failed) failedPRs.get(gate).add(pr);

    const selected = row.decision?.selected;
    const bound = isDeepStrictEqual(row.decision?.provenance, p) && Array.isArray(selected) &&
      selected.every(id => typeof id === 'string' && id.trim()) &&
      !failed.includes('public-marks') && !failed.includes('tested-tree');
    if (failed.length || !bound) complete = false;
    if (!bound) continue;
    for (const o of row.observations ?? []) {
      if (typeof o.test === 'string' && o.test.trim() && positive(o.attempt) &&
          positive(row.attempts?.[o.test]) && o.attempt <= row.attempts[o.test] &&
          o.outcome === 'failed' && !selected.includes(o.test))
        omitted.add(JSON.stringify([...run, o.test, o.attempt]));
    }
  }
  return { screenedPRs: screened.size, eligiblePRs: eligible.size,
    failedGatePRs: Object.fromEntries([...failedPRs].map(([gate, prs]) => [gate, prs.size])),
    multipleGatePRs: multiple.size, verifiedOmittedFailures: omitted.size,
    totalOmittedFailures: complete ? omitted.size : null };
}

if (require.main === module) console.log(JSON.stringify(audit(fixture()), null, 2));
module.exports = { audit, fixture };
