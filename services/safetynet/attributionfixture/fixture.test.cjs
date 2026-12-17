const test = require('node:test');
const assert = require('node:assert/strict');
const { MissFixture } = require('./fixture.cjs');
const miss = require('../../../api/examples/miss-pending.json');
const pending = { status: 'pending' };
const a = 'a'.repeat(40);
const b = 'b'.repeat(64);

test('unresolved candidate snapshots preserve the complete observed record', () => {
  const fixture = new MissFixture();
  fixture.observe(miss);
  assert.deepEqual(fixture.observedMisses, [miss]);
  for (const snapshot of [undefined, { complete: true }, { complete: true, candidates: [] },
    { complete: false, candidates: [a] }, { complete: true, candidates: [null] },
    { complete: true, candidates: [a, b] }, { complete: true, candidates: [b, a] }]) {
    fixture.updateCandidates(miss, snapshot);
    assert.deepEqual(fixture.observedMisses, [miss]);
  }
});

test('late evidence revises attribution while redelivery preserves annotations', () => {
  const fixture = new MissFixture();
  const record = { ...miss, flaky_classification: 'flaky' };
  fixture.observe(record);
  for (const [candidates, expected] of [
    [[a, a], { status: 'attributed', commit_sha: a }],
    [[a, b], pending],
    [[b], { status: 'attributed', commit_sha: b }],
  ]) {
    fixture.updateCandidates(record, { complete: true, candidates });
    fixture.observe(record);
    assert.deepEqual(fixture.observedMisses, [{ ...record, attribution: expected }]);
  }
});

test('every identity dimension distinguishes occurrences and scopes updates', () => {
  const fixture = new MissFixture();
  const variations = { decision_id: 'second', repo: 'fixture/second', head_sha: a,
    runner: 'go', run_id: 'second', run_attempt_id: 'second', test_id: 'second', test_attempt: 2 };
  const records = [miss, ...Object.entries(variations).map(([k, v]) => ({ ...miss, [k]: v }))];
  for (const record of records) fixture.observe(record);
  fixture.updateCandidates(miss, { complete: true, candidates: [a] });
  assert.throws(() => fixture.observe({ ...miss, pr: 999 }), /Conflicting/);
  assert.deepEqual(fixture.observedMisses, [
    { ...miss, attribution: { status: 'attributed', commit_sha: a } }, ...records.slice(1)]);
});

test('missing or conflicting provenance cannot resolve or erase attribution', () => {
  const fixture = new MissFixture();
  const retry = { ...miss, test_attempt: 2, flaky_classification: 'flaky' };
  const unique = { complete: true, candidates: [a] };
  const ambiguous = { complete: true, candidates: [a, b] };
  const withoutPr = { ...miss };
  delete withoutPr.pr;
  const withoutTime = { ...miss };
  delete withoutTime.observed_at;

  function refuses(action, error) {
    const before = fixture.observedMisses;
    assert.throws(action, error);
    assert.deepEqual(fixture.observedMisses, before);
  }

  fixture.observe(retry);
  for (const incomplete of [withoutPr, withoutTime]) {
    refuses(() => fixture.observe(incomplete), /Conflicting/);
  }
  fixture.observe(miss);
  for (const snapshot of [unique, ambiguous]) {
    for (const invalid of [withoutPr, withoutTime, { ...miss, pr: 999 },
      { ...miss, observed_at: '2026-11-01T10:01:00Z' }]) {
      refuses(() => fixture.updateCandidates(invalid, snapshot), /Conflicting/);
      refuses(() => fixture.observe(invalid), /Conflicting/);
    }
    refuses(() => fixture.updateCandidates({ ...miss, test_attempt: 3 }, snapshot), /Unknown/);
    if (snapshot === unique) fixture.updateCandidates(miss, unique);
    assert.deepEqual(fixture.observedMisses, [
      retry, { ...miss, attribution: { status: 'attributed', commit_sha: a } },
    ]);
  }
});

test('interleaved retries retain annotations and order through attribution corrections', () => {
  const fixture = new MissFixture();
  const first = { ...miss, test_attempt: 2, flaky_classification: 'flaky' };
  const second = { ...miss, test_attempt: 3, observed_at: '2026-11-01T10:02:00Z' };
  fixture.observe(first);
  fixture.observe(second);
  const attributedA = { status: 'attributed', commit_sha: a };
  const attributedB = { status: 'attributed', commit_sha: b };
  for (const [record, candidates, left, right] of [
    [second, [b], pending, attributedB],
    [first, [a, a], attributedA, attributedB],
    [second, [a, b], attributedA, pending],
    [first, [b, a], pending, pending],
    [second, [a], pending, attributedA],
    [first, [b], attributedB, attributedA],
  ]) {
    fixture.updateCandidates({ ...record, flaky_classification: 'unknown' },
      { complete: true, candidates });
    fixture.observe(record);
    assert.deepEqual(fixture.observedMisses, [
      { ...first, attribution: left }, { ...second, attribution: right },
    ]);
  }
});

test('caller mutations cannot rewrite attribution history across retries and corrections', () => {
  const fixture = new MissFixture();
  const retry = { ...miss, test_attempt: 2, flaky_classification: 'flaky' };
  const attributedA = { status: 'attributed', commit_sha: a };
  const attributedB = { status: 'attributed', commit_sha: b };

  for (const record of [miss, retry]) {
    const submitted = structuredClone(record);
    fixture.observe(submitted);
    submitted.pr = 999;
    submitted.observed_at = '2026-11-01T11:00:00Z';
    submitted.flaky_classification = 'changed';
  }
  assert.deepEqual(fixture.observedMisses, [miss, retry]);

  for (const [record, candidates, first, second] of [
    [miss, [a], attributedA, pending],
    [retry, [b], attributedA, attributedB],
    [miss, [a, b], pending, attributedB],
    [miss, [b], attributedB, attributedB],
  ]) {
    const submitted = structuredClone(record);
    const snapshot = { complete: true, candidates };
    fixture.updateCandidates(submitted, snapshot);
    submitted.pr = 999;
    submitted.observed_at = '2026-11-01T11:00:00Z';
    submitted.test_attempt = 3;
    snapshot.complete = false;
    candidates.splice(0, candidates.length, candidates[0] === a ? b : a);

    const expected = [{ ...miss, attribution: first }, { ...retry, attribution: second }];
    const read = fixture.observedMisses;
    assert.deepEqual(read, expected);
    for (const entry of read) {
      entry.attribution.status = 'changed';
      entry.attribution.commit_sha = 'changed';
    }
    assert.deepEqual(fixture.observedMisses, expected);
    fixture.observe(structuredClone(record));
    assert.deepEqual(fixture.observedMisses, expected);
  }
});

const inheritedEntry = Object.setPrototypeOf([a, ,], [a, a]);
const sparse = [a, ,];
sparse[Symbol.iterator] = () => [a].values();

for (const [name, snapshot] of [
  ['inherited completion', { __proto__: { complete: true }, candidates: [a] }],
  ['inherited candidates', { __proto__: { candidates: [a] }, complete: true }],
  ['inherited candidate entry', { complete: true, candidates: inheritedEntry }],
  ['sparse candidates with a custom iterator', { complete: true, candidates: sparse }],
  ['computed completion', { get complete() { return true; }, candidates: [a] }],
  ['computed candidates', { complete: true, get candidates() { return [a]; } }],
  ['computed candidate entry', { complete: true, candidates: Object.defineProperty([], 0, {
    get() { return a; },
  }) }],
]) {
  test(`${name} leaves only the affected retry pending until explicit evidence arrives`, () => {
    const fixture = new MissFixture();
    const retry = { ...miss, test_attempt: 2, flaky_classification: 'flaky' };
    fixture.observe(miss);
    fixture.observe(retry);
    fixture.updateCandidates(miss, { complete: true, candidates: [b] });
    const sibling = { ...miss, attribution: { status: 'attributed', commit_sha: b } };
    const explicit = { complete: true, candidates: [a, a] };
    fixture.updateCandidates(retry, explicit);
    fixture.updateCandidates({ ...retry, flaky_classification: 'unknown' }, snapshot);
    assert.deepEqual(fixture.observedMisses, [sibling, retry]);

    fixture.updateCandidates(retry, explicit);
    assert.deepEqual(fixture.observedMisses, [
      sibling, { ...retry, attribution: { status: 'attributed', commit_sha: a } },
    ]);
  });
}

test('serialized identity aliases cannot update a stored miss', () => {
  const fixture = new MissFixture();
  const first = { ...miss, test_attempt: 2, flaky_classification: 'flaky' };
  const second = { ...miss, test_attempt: 3 };
  let calls = 0;
  const forged = [
    { ...first, test_id: { toJSON() { calls++; return first.test_id; } } },
    { ...first, get runner() { calls++; return first.runner; } },
    { ...second, get test_attempt() { calls++; return second.test_attempt; } },
    Object.assign(Object.create(first), { pr: first.pr, observed_at: first.observed_at }),
    ...[0, -1, 1.5, '2', Number.MAX_SAFE_INTEGER + 1].map(test_attempt => ({ ...first, test_attempt })),
  ];
  for (const record of forged) {
    assert.throws(() => fixture.observe(record), /Invalid miss identity/);
    assert.deepEqual(fixture.observedMisses, []);
  }

  fixture.observe(first);
  fixture.observe(second);
  fixture.updateCandidates(first, { complete: true, candidates: [a] });
  const attributedA = { status: 'attributed', commit_sha: a };
  const correction = { complete: true, candidates: [b] };
  for (const record of forged) {
    assert.throws(() => fixture.observe(record), /Invalid miss identity/);
    assert.throws(() => fixture.updateCandidates(record, correction), /Invalid miss identity/);
    assert.deepEqual(fixture.observedMisses, [{ ...first, attribution: attributedA }, second]);
  }
  assert.equal(calls, 0);
  fixture.updateCandidates(first, correction);
  assert.deepEqual(fixture.observedMisses, [
    { ...first, attribution: { status: 'attributed', commit_sha: b } }, second,
  ]);
});

test('null revision candidates leave only the affected occurrence pending', () => {
  const retry = { ...miss, test_attempt: 2, observed_at: '2026-11-01T10:02:00Z' };
  const sibling = { ...retry, attribution: { status: 'attributed', commit_sha: b } };
  for (const width of [40, 64]) {
    const zero = '0'.repeat(width);
    const valid = '0'.repeat(width - 1) + '1';
    for (const candidates of [[zero], [zero, zero]]) {
      const fixture = new MissFixture();
      fixture.observe(miss);
      fixture.observe(retry);
      fixture.updateCandidates(retry, { complete: true, candidates: [b] });
      for (const [values, expected] of [
        [candidates, pending],
        [[a], { status: 'attributed', commit_sha: a }],
        [candidates, pending],
        [[valid, valid], { status: 'attributed', commit_sha: valid }],
      ]) {
        fixture.updateCandidates(miss, { complete: true, candidates: values });
        assert.deepEqual(fixture.observedMisses, [{ ...miss, attribution: expected }, sibling]);
      }
    }
  }
});

test('blank identities cannot reserve or revise a miss', () => {
  const fields = ['decision_id', 'repo', 'head_sha', 'runner', 'run_id',
    'run_attempt_id', 'test_id'];
  const sibling = { ...miss, attribution: { status: 'attributed', commit_sha: a } };
  const correction = { complete: true, candidates: [b] };
  for (const field of fields) {
    for (const blank of ['', ' \t\n']) {
      const fixture = new MissFixture();
      fixture.observe(miss);
      fixture.updateCandidates(miss, { complete: true, candidates: [a] });

      const invalid = { ...miss, [field]: blank };
      const error = { message: 'Invalid miss identity' };
      assert.throws(() => fixture.observe(invalid), error, field);
      assert.deepEqual(fixture.observedMisses, [sibling]);
      assert.throws(() => fixture.updateCandidates(invalid, correction), error, field);
      assert.deepEqual(fixture.observedMisses, [sibling]);

      const retry = { ...miss, [field]: ` ${miss[field]} ` };
      fixture.observe(retry);
      assert.deepEqual(fixture.observedMisses, [sibling, retry]);
      fixture.updateCandidates(retry, correction);
      assert.deepEqual(fixture.observedMisses, [
        sibling, { ...retry, attribution: { status: 'attributed', commit_sha: b } },
      ]);
    }
  }
});

test('inherited or computed provenance cannot reserve or revise an occurrence', () => {
  const sibling = { ...miss, attribution: { status: 'attributed', commit_sha: a } };
  const retry = { ...miss, test_attempt: 2 };
  const correction = { complete: true, candidates: [b] };
  for (const field of ['pr', 'observed_at']) {
    let reads = 0;
    const inherited = { ...retry };
    delete inherited[field];
    Object.setPrototypeOf(inherited, { [field]: retry[field] });
    const computed = { ...retry, get [field]() { reads++; return retry[field]; } };

    for (const invalid of [inherited, computed]) {
      const fixture = new MissFixture();
      fixture.observe(miss);
      fixture.updateCandidates(miss, { complete: true, candidates: [a] });
      assert.throws(() => fixture.observe(invalid), /Conflicting/);
      assert.deepEqual(fixture.observedMisses, [sibling]);
      assert.throws(() => fixture.updateCandidates(retry, correction), /Unknown/);

      fixture.observe(retry);
      assert.throws(() => fixture.observe(invalid), /Conflicting/);
      assert.throws(() => fixture.updateCandidates(invalid, correction), /Conflicting/);
      assert.deepEqual(fixture.observedMisses, [sibling, retry]);
      fixture.updateCandidates(retry, correction);
      assert.throws(() => fixture.updateCandidates(invalid, {}), /Conflicting/);
      assert.deepEqual(fixture.observedMisses, [
        sibling, { ...retry, attribution: { status: 'attributed', commit_sha: b } },
      ]);
      assert.equal(reads, 0);
    }
  }
});
