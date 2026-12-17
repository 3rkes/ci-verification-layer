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

function checkViews(olderParentsCovered, text, json, evidence = completeEvidence) {
  const roster = new Set(observed);
  const complete = olderParentsCovered && evidence.retained &&
    evidence.currentParentsCovered && evidence.listingsTerminated &&
    [evidence.attemptJobs, evidence.runWideJobs].every(
      ids => new Set(ids).size === roster.size && ids.every(id => roster.has(id))
    );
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
  const report = JSON.parse(json);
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

function checkPartialOnly(evidence) {
  checkViews(true, partialText, partialJSON, evidence);
  assert.throws(() => checkViews(true, completeText, completeJSON, evidence), /Cohort/);
  assert.throws(() => checkViews(true, completeText, partialJSON, evidence), /Cohort/);
  assert.throws(() => checkViews(true, partialText, completeJSON, evidence), /cohort/);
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
