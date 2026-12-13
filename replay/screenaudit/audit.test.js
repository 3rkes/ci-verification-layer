const test = require('node:test');
const assert = require('node:assert/strict');
const { audit, fixture } = require('./audit');

const expected = { screenedPRs: 3, eligiblePRs: 1, failedGatePRs: {
  'public-marks': 1, 'tested-tree': 1, 'independent-inventory': 1, 'original-retry-proof': 1
}, multipleGatePRs: 2, verifiedOmittedFailures: 2, totalOmittedFailures: null };

test('distinct repository/PR gate counts survive permutations and copies', () => {
  const rows = fixture();
  assert.deepEqual(audit(rows), expected);
  assert.deepEqual(audit([...rows.reverse(), ...structuredClone(rows)]), expected);
});

test('two reports on one PR retain one verified original failure after a passing retry', () => {
  const [row] = fixture();
  const copy = structuredClone(row);
  copy.provenance.report = copy.decision.provenance.report = 'second.json';
  const result = audit([row, copy]);
  assert.equal(result.screenedPRs, 1);
  assert.equal(result.totalOmittedFailures, 1);
  row.decision.selected.push('unit/example');
  assert.equal(audit([row]).totalOmittedFailures, 0);
});

test('unsupported tree and unbound selection leave comparison outstanding', () => {
  const [row,, unsupported] = fixture();
  row.decision.provenance.head = 'c'.repeat(40);
  const result = audit([row, unsupported]);
  assert.equal(result.verifiedOmittedFailures, 0);
  assert.equal(result.totalOmittedFailures, null);
  assert.equal(audit([unsupported]).eligiblePRs, 0);
  assert.equal(audit([]).totalOmittedFailures, null);
});

test('conflicting copies and incomplete provenance fail closed', () => {
  const [row] = fixture();
  const changed = structuredClone(row);
  changed.marks.reportPublic = false;
  for (const rows of [[row, changed], [changed, row]]) assert.throws(() => audit(rows), /Conflicting/);
  delete row.provenance.head;
  assert.throws(() => audit([row]), /provenance/);
});
