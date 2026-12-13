const test = require('node:test');
const assert = require('node:assert/strict');
const { candidate, summarize } = require('./fixture');

test('eligible synthetic PR retains original failure and passing retry', () => {
  const source = candidate(1);
  const report = summarize([source]);
  assert.equal(report.eligiblePRs, 1);
  assert.deepEqual(report.rows, [{ ...source, failed: [] }]);
});

test('every failed gate survives with its original provenance', () => {
  const source = candidate(2);
  source.marks.reportPublic = false;
  source.testedTree = 'b'.repeat(40);
  source.inventory.source = 'result-file';
  source.observations.shift();
  const report = summarize([source]);
  assert.equal(report.screenedPRs, 1);
  assert.equal(report.eligiblePRs, 0);
  assert.deepEqual(report.rows, [{ ...source, failed: [
    'public-marks', 'tested-tree', 'independent-inventory', 'original-retry-proof'
  ] }]);
});

for (const [gate, change] of [
  ['public-marks', r => { delete r.marks.repositoryPublic; }],
  ['tested-tree', r => { delete r.testedTree; }],
  ['independent-inventory', r => { r.inventory.tests.push('missing'); }],
  ['original-retry-proof', r => { r.observations[0].attempt = 2; }]
]) {
  test(gate + ' alone excludes a PR without dropping it from the survey', () => {
    const rejected = candidate(2);
    change(rejected);
    const report = summarize([candidate(1), rejected, structuredClone(rejected)]);
    assert.equal(report.screenedPRs, 2);
    assert.equal(report.eligiblePRs, 1);
    assert.deepEqual(report.rows.map(r => r.failed), [[], [gate], [gate]]);
  });
}
