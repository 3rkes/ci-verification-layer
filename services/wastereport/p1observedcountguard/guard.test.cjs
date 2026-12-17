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

function parseReport(json) {
  const report = JSON.parse(json);
  // Syntax is valid. Scan whole strings so punctuation inside values is inert.
  // Only a string followed by a colon names a member of the current object.
  const objects = [];
  for (const [token, name, colon] of json.matchAll(/("(?:[^"\\]|\\.)*")(\s*:)?|[{}]/g)) {
    if (token === '{') objects.push(new Set());
    else if (token === '}') objects.pop();
    else if (colon) {
      const key = JSON.parse(name);
      const keys = objects.at(-1);
      if (keys.has(key)) assert.fail('duplicate JSON key: ' + key);
      keys.add(key);
    }
  }
  return report;
}

function checkViews(olderParentsCovered, text, json, evidence = completeEvidence) {
  const roster = new Set(observed);
  const complete = olderParentsCovered === true && evidence.retained === true &&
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
  const lines = text.trimEnd().split('\n');
  const report = parseReport(json);
  for (const [label, key, expected] of fields) {
    assert.deepEqual(lines.filter(line => line.startsWith(label + ':')),
      [label + ': ' + (expected ?? 'unknown')], label);
    assert.strictEqual(report[key], expected, key);
  }
}

function specimen(name, ext) {
  return readFileSync(join(__dirname, name + '.' + ext), 'utf8');
}

for (const [name, covered] of [['partial', false], ['complete', true]]) {
  test('synthetic ' + name + ' roster accepts both views', () => {
    checkViews(covered, specimen(name, 'txt'), specimen(name, 'json'));
  });
}

const partialText = specimen('partial', 'txt');
const partialJSON = specimen('partial', 'json');
test('synthetic partial roster rejects a numeric text total alone', () => {
  const falseTotal = partialText.replace('Full cohort total: unknown', 'Full cohort total: 2');
  assert.throws(() => checkViews(false, falseTotal, partialJSON), /Full cohort total/);
});
test('synthetic partial roster rejects a numeric JSON total alone', () => {
  const falseTotal = JSON.parse(partialJSON);
  falseTotal.full_cohort_total = 2;
  assert.throws(() => checkViews(false, partialText, JSON.stringify(falseTotal)), /full_cohort_total/);
});

const completeText = specimen('complete', 'txt');
const completeJSON = specimen('complete', 'json');

function checkPartialOnly(evidence, olderParentsCovered = true) {
  checkViews(olderParentsCovered, partialText, partialJSON, evidence);
  assert.throws(() => checkViews(olderParentsCovered, completeText, completeJSON, evidence), /Cohort/);
  assert.throws(() => checkViews(olderParentsCovered, completeText, partialJSON, evidence), /Cohort/);
  assert.throws(() => checkViews(olderParentsCovered, partialText, completeJSON, evidence), /cohort/);
}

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
      assert.throws(() => checkViews(covered, changedText, json), err => err.message.startsWith(label));
      assert.throws(() => checkViews(covered, text, changedJSON), err => err.message.startsWith(key));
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
    assert.throws(() => checkViews(false, partialText, raw), { message: 'duplicate JSON key: ' + key });
  });
}

test('synthetic roster ignores key-like text and names in separate objects', () => {
  const json = JSON.stringify({
    ...JSON.parse(partialJSON),
    note: '}"full_cohort_total":2{',
    metadata: [{ observed_rows: 2 }, { observed_rows: 2 }],
  });
  checkViews(false, partialText, json);
});
