import assert from 'node:assert/strict';

export function ledger(deliveries, terminalAttempt) {
  assert.ok(Number.isSafeInteger(terminalAttempt) && terminalAttempt >= 1);
  const attempts = new Map();
  let original = 0;
  let retry = 0;
  let timedRetries = 0;
  for (const row of deliveries) {
    const {attempt, start, end} = row;
    assert.ok(Number.isSafeInteger(attempt) && attempt > 0 && attempt <= terminalAttempt);
    if (attempts.has(attempt)) {
      assert.deepEqual(row, attempts.get(attempt), 'conflicting redelivery');
      continue;
    }
    attempts.set(attempt, row);
    assert.ok(Number.isSafeInteger(start) && start >= 0);
    if (end === null) continue;
    assert.ok(Number.isSafeInteger(end) && end >= start);
    if (attempt === 1) original = end - start;
    else {
      retry += end - start;
      timedRetries++;
    }
  }
  assert.ok(attempts.has(1));
  const retries = terminalAttempt - 1;
  const overall = original + retry;
  assert.ok(Number.isSafeInteger(overall));
  const complete = timedRetries === retries;
  return {original, retry, overall, timedRetries, retries,
    retryCoverage: complete ? 'complete' : 'incomplete',
    verifiedRetrySeconds: complete ? retry : null};
}

export function checkText(line, name, expected) {
  const {original, retry, overall, timedRetries, retries, retryCoverage, verifiedRetrySeconds} = expected;
  const verified = verifiedRetrySeconds === null ? 'unknown' : verifiedRetrySeconds + ' s';
  assert.equal(line, [name, 'original observed ' + original + ' s', 'retry observed ' + retry + ' s',
    'overall observed ' + overall + ' s', 'retries timed ' + timedRetries + '/' + retries +
    ' (' + retryCoverage + ')', 'verified retry ' + verified].join(' | '));
}
