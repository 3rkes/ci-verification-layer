const test = require('node:test');
const assert = require('node:assert/strict');
const { candidate, summarize } = require('./fixture');

test('eligible synthetic PR retains original failure and passing retry', () => {
  const source = candidate(1);
  const report = summarize([source]);
  assert.equal(report.eligiblePRs, 1);
  assert.deepEqual(report.rows, [{ ...source, failed: [] }]);

  let conversions = 0;
  const throwing = { toString() {
    conversions++;
    throw new Error('unexpected tree conversion');
  } };
  for (const tree of [[source.testedTree], new String(source.testedTree), throwing]) {
    const rejected = candidate(2);
    rejected.testedTree = tree;
    rejected.provenance.expectedTree = tree;
    for (const cohort of [[source, rejected], [rejected, source]]) {
      const expected = cohort.map(row => row === source
        ? { ...candidate(1), failed: [] }
        : { ...candidate(2), testedTree: tree,
            provenance: { ...candidate(2).provenance, expectedTree: tree }, failed: ['tested-tree'] });
      assert.deepEqual(summarize(cohort), { screenedPRs: 2, eligiblePRs: 1, rows: expected });
      assert.equal(conversions, 0);
    }
  }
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

test('malformed observations stay bounded in either cohort order', () => {
  const both = ['independent-inventory', 'original-retry-proof'];
  const retry = ['original-retry-proof'];
  const raw = 'synthetic-untrusted-value';
  const [first, second] = candidate(2).observations;
  for (const [observations, failed] of [
    [undefined, both], [null, both], [[], both], [raw, both], [{ raw }, both],
    [[first, second, null], both], [[first, second, raw], both],
    [[first, second, []], both], [[first, second, { raw }], both],
    [[first, { ...second, raw }], both],
    [[first, , second], both], [[first, { ...second, test: raw }], both],
    [[first, { ...second, attempt: raw }], retry],
    [[first, { ...second, outcome: raw }], retry],
    [[first, { ...second, duration: raw }], retry]
  ]) {
    const rejected = candidate(2);
    if (observations === undefined) delete rejected.observations;
    else rejected.observations = observations;
    const valid = candidate(1);
    for (const cohort of [[valid, rejected], [rejected, valid]]) {
      const before = structuredClone(cohort);
      const report = summarize(cohort);
      assert.deepEqual(cohort, before);
      assert.deepEqual(report, {
        screenedPRs: 2, eligiblePRs: 1,
        rows: before.map(row => row.provenance.pr === 1
          ? { ...row, failed: [] }
          : { ...row, observations: [], failed })
      });
      assert.ok(!JSON.stringify(report).includes(raw));
    }
  }
});
