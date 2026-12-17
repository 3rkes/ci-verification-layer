// Synthetic acceptance specimens. All job identities belong to one window.
const test = require('node:test');
const assert = require('node:assert/strict');
const { readFileSync } = require('node:fs');
const { join } = require('node:path');

const observed = ['run-R/attempt-1/job-A', 'run-R/attempt-1/job-B'];
const completeEvidence = {
  retained: true,
  currentParentsCovered: true,
  listingsTerminated: true,
  attemptJobs: [...observed],
  runWideJobs: [...observed],
};

function matchesRoster(ids, roster) {
  if (!Array.isArray(ids) || ids.length !== roster.size) return false;
  const remaining = new Set(roster);
  for (let i = 0; i < ids.length; i++) {
    if (!Object.hasOwn(ids, i) || !remaining.delete(ids[i])) return false;
  }
  return true;
}

function parseReport(json, fields) {
  const report = JSON.parse(json);
  // Syntax is valid. Scan whole strings so punctuation inside values is inert.
  // Only a string followed by a colon names a member of the current object.
  const objects = [];
  const numbers = new Map();
  const tokens = /("(?:[^"\\]|\\.)*")(\s*:\s*([-\d.eE+]+)?)?|[{}]/g;
  for (const [token, name, member, number] of json.matchAll(tokens)) {
    if (token === '{') objects.push(new Set());
    else if (token === '}') objects.pop();
    else if (member) {
      const key = JSON.parse(name);
      const keys = objects.at(-1);
      if (keys.has(key)) {
        const field = fields.find(([, known]) => known === key);
        assert.fail('duplicate JSON key: ' + (field ? field[1] : 'unknown'));
      }
      keys.add(key);
      if (objects.length === 1 && number) numbers.set(key, number);
    }
  }
  return { report, numbers };
}

function exactCount(token, count) {
  const [mantissa, exponent = '0'] = token.split(/[eE]/);
  const [whole, fraction = ''] = mantissa.split('.');
  const digits = (whole + fraction).replace(/^0+/, '');
  if (!digits) return count === 0;
  // Compare decimal positions without allocating zeros for a large exponent.
  const expected = String(count);
  return Number(exponent) === expected.length - digits.length + fraction.length &&
    digits.replace(/0+$/, '') === expected.replace(/0+$/, '');
}

function checkViews(olderParentsCovered, text, json, evidence) {
  const roster = new Set(observed);
  const complete = olderParentsCovered === true && evidence != null &&
    Object.keys(completeEvidence).every(key => Object.hasOwn(evidence, key)) &&
    evidence.retained === true &&
    evidence.currentParentsCovered === true && evidence.listingsTerminated === true &&
    matchesRoster(evidence.attemptJobs, roster) && matchesRoster(evidence.runWideJobs, roster);
  const fields = [
    ['Cohort', 'cohort', complete ? 'complete' : 'partial'],
    ['Observed rows', 'observed_rows', roster.size],
    ['Full cohort total', 'full_cohort_total', complete ? roster.size : null],
    ['Observed seconds', 'observed_seconds', null],
    ['Full duration (seconds)', 'full_duration_seconds', null],
    ['Actual billing', 'actual_billing', null],
    ['Timed among observed rows', 'timed_among_observed_rows', '0/2'],
    ['Priced among observed rows', 'priced_among_observed_rows', '0/2'],
  ];
  const lines = text.split('\n');
  assert.equal(lines.pop(), '', 'roster final newline');
  assert.equal(lines.length, fields.length, 'roster line count');
  const { report, numbers } = parseReport(json, fields);
  for (const [label, key, expected] of fields) {
    assert.deepEqual(lines.filter(line => line.startsWith(label + ':')),
      [label + ': ' + (expected ?? 'unknown')], label);
    assert.strictEqual(report[key], expected, key);
    if (typeof expected === 'number') assert.ok(exactCount(numbers.get(key), expected), key);
  }
}

function specimen(name, ext) {
  return readFileSync(join(__dirname, name + '.' + ext), 'utf8');
}

for (const [name, covered] of [['partial', false], ['complete', true]]) {
  test('synthetic ' + name + ' roster accepts both views', () => {
    checkViews(covered, specimen(name, 'txt'), specimen(name, 'json'), completeEvidence);
  });
}

const partialText = specimen('partial', 'txt');
const partialJSON = specimen('partial', 'json');
test('synthetic partial roster rejects a numeric text total alone', () => {
  const falseTotal = partialText.replace('Full cohort total: unknown', 'Full cohort total: 2');
  assert.throws(() => checkViews(false, falseTotal, partialJSON, completeEvidence), /Full cohort total/);
});
test('synthetic partial roster rejects a numeric JSON total alone', () => {
  const falseTotal = JSON.parse(partialJSON);
  falseTotal.full_cohort_total = 2;
  assert.throws(() => checkViews(false, partialText, JSON.stringify(falseTotal), completeEvidence), /full_cohort_total/);
});

const completeText = specimen('complete', 'txt');
const completeJSON = specimen('complete', 'json');

test('roster text accounts for every line', () => {
  for (const [covered, text, json] of [
    [false, partialText, partialJSON],
    [true, completeText, completeJSON],
  ]) {
    const lines = text.slice(0, -1).split('\n');
    checkViews(covered, lines.reverse().join('\n') + '\n', json, completeEvidence);
    for (const extra of [
      '  Full cohort total: ' + (covered ? 'unknown' : '2'),
      'Private marker: synthetic',
      'Observed rows: 2',
      '',
    ]) {
      assert.throws(() => checkViews(covered, text + extra + '\n', json, completeEvidence), /roster line count/);
    }
    const duplicate = text.replace('Observed seconds: unknown', 'Observed rows: 2');
    assert.throws(() => checkViews(covered, duplicate, json, completeEvidence), /Observed rows/);
    assert.throws(() => checkViews(covered, text.slice(0, -1), json, completeEvidence), /roster final newline/);
  }
});

function checkPartialOnly(...args) {
  const [evidence, olderParentsCovered = true] = args;
  const evidenceArgs = args.length ? [evidence] : [];
  checkViews(olderParentsCovered, partialText, partialJSON, ...evidenceArgs);
  assert.throws(() => checkViews(olderParentsCovered, completeText, completeJSON, ...evidenceArgs), /Cohort/);
  assert.throws(() => checkViews(olderParentsCovered, completeText, partialJSON, ...evidenceArgs), /Cohort/);
  assert.throws(() => checkViews(olderParentsCovered, partialText, completeJSON, ...evidenceArgs), /cohort/);
}

test('missing roster evidence cannot certify completeness', () => {
  checkPartialOnly();
  for (const evidence of [undefined, null, {}, Object.create(completeEvidence)]) {
    checkPartialOnly(evidence);
  }
  for (const key of Object.keys(completeEvidence)) {
    const evidence = { ...completeEvidence };
    delete evidence[key];
    Object.setPrototypeOf(evidence, { [key]: completeEvidence[key] });
    checkPartialOnly(evidence);
  }
});

for (const prerequisite of ['retained', 'currentParentsCovered', 'listingsTerminated']) {
  test(`synthetic roster requires ${prerequisite} for completeness`, () => {
    checkPartialOnly({ ...completeEvidence, [prerequisite]: false });
  });
}

for (const role of ['attemptJobs', 'runWideJobs']) {
  test(`synthetic ${role} with an unrelated ID at equal size stays partial`, () => {
    checkPartialOnly({
      ...completeEvidence,
      [role]: ['run-R/attempt-1/job-A', 'run-R/attempt-1/job-C'],
    });
  });

  test(`synthetic reordered ${role} stays complete`, () => {
    checkViews(true, completeText, completeJSON, {
      ...completeEvidence,
      [role]: ['run-R/attempt-1/job-B', 'run-R/attempt-1/job-A'],
    });
  });
}

for (const proof of ['olderParentsCovered', 'retained', 'currentParentsCovered', 'listingsTerminated']) {
  test(`synthetic completeness requires literal true for ${proof}`, () => {
    for (const value of ['false', 1, {}, []]) {
      if (proof === 'olderParentsCovered') {
        checkPartialOnly(completeEvidence, value);
      } else {
        checkPartialOnly({ ...completeEvidence, [proof]: value });
      }
    }
  });
}

for (const role of ['attemptJobs', 'runWideJobs']) {
  test(`synthetic ${role} rejects sparse listings even at matching set size`, () => {
    checkPartialOnly({ ...completeEvidence, [role]: [observed[0], ,] });
  });

  test(`synthetic ${role} requires a dense array of distinct observed IDs`, () => {
    for (const ids of [null, {}, new Set(observed), [...observed, observed[0]],
      [observed[0], null], [observed[0], undefined], [observed[0], [observed[1]]]]) {
      checkPartialOnly({ ...completeEvidence, [role]: ids });
    }
  });
}

for (const [name, text, json] of [['partial', partialText, partialJSON], ['complete', completeText, completeJSON]]) {
  for (const [label, key, expectedText, wrong] of [
    ['Observed rows', 'observed_rows', '2', 1],
    ['Observed seconds', 'observed_seconds', 'unknown', 0],
    ['Full duration (seconds)', 'full_duration_seconds', 'unknown', 0],
  ]) {
    test(`synthetic ${name} checks ${key} independently in text and JSON`, () => {
      const covered = name === 'complete';
      const changedText = text.replace(label + ': ' + expectedText, label + ': ' + wrong);
      const changedJSON = JSON.stringify({ ...JSON.parse(json), [key]: wrong });
      assert.throws(() => checkViews(covered, changedText, json, completeEvidence), err => err.message.startsWith(label));
      assert.throws(() => checkViews(covered, text, changedJSON, completeEvidence), err => err.message.startsWith(key));
    });
  }
}

for (const [name, members, key] of [
  ['numeric then null', '"full_cohort_total":2,"full_cohort_total":null', 'full_cohort_total'],
  ['null then numeric', '"full_cohort_total":null,"full_cohort_total":2', 'full_cohort_total'],
  ['agreeing totals', '"full_cohort_total":null,"full_cohort_total":null', 'full_cohort_total'],
  ['escaped equivalent', '"full_cohort_\\u0074otal":2,"full_cohort_total":null', 'full_cohort_total'],
  ['agreeing billing', '"actual_billing":null,"actual_billing":null', 'actual_billing'],
]) {
  test('synthetic partial roster rejects duplicate JSON evidence: ' + name, () => {
    const raw = partialJSON.replace('"' + key + '": null', members);
    assert.throws(() => checkViews(false, partialText, raw, completeEvidence), { message: 'duplicate JSON key: ' + key });
  });
}

test('unknown duplicate roster keys never enter diagnostics', () => {
  const check = members => checkViews(false, partialText,
    partialJSON.replace('{', '{' + members + ','), completeEvidence);
  for (const members of [
    '"marker":1,"marker":2',
    '"marker":1,"mar\\u006ber":2',
    '"metadata":{"marker":1,"marker":2}',
    '"metadata":[{"mar\\u006ber":1,"marker":2}]',
  ]) {
    assert.throws(() => check(members), { message: 'duplicate JSON key: unknown' });
  }
  assert.throws(() => check('"observed\\u005frows":2'), { message: 'duplicate JSON key: observed_rows' });
  assert.throws(() => check('"metadata":{"cohort":1,"cohort":2}'), { message: 'duplicate JSON key: cohort' });
  check('"metadata":[{"marker":1},{"mar\\u006ber":2}]');
});

test('synthetic roster ignores key-like text and names in separate objects', () => {
  const json = JSON.stringify({
    ...JSON.parse(partialJSON),
    note: '}"full_cohort_total":2{',
    metadata: [{ observed_rows: 2 }, { observed_rows: 2 }],
  });
  checkViews(false, partialText, json, completeEvidence);
});

test('roster counts require exact numeric evidence', () => {
  for (const [covered, text, json, key] of [
    [false, partialText, partialJSON, 'observed_rows'],
    [true, completeText, completeJSON, 'observed_rows'],
    [true, completeText, completeJSON, 'full_cohort_total'],
  ]) {
    for (const name of [key, key.replace('_', '\\u005f')]) {
      const withCount = token => json.replace('"' + key + '": 2', '"' + name + '": ' + token);
      for (const token of ['2.0000000000000001', '1.9999999999999999',
        '20000000000000001e-16', '0.19999999999999999E+1']) {
        assert.equal(JSON.parse(token), 2);
        assert.throws(() => checkViews(covered, text, withCount(token), completeEvidence), new RegExp(key), token);
      }
      for (const token of ['2.0', '20e-1', '0.02E+2']) {
        checkViews(covered, text, withCount(token), completeEvidence);
      }
      assert.throws(() => checkViews(covered, text, withCount('2e999999999'), completeEvidence), new RegExp(key));
    }
  }
});
