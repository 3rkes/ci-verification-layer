const test = require('node:test');
const assert = require('node:assert/strict');

// All inputs share one synthetic skipped test, decision, revision and CI run attempt.
// Only the within-test attempt varies. observedAt comes from the trusted fixture clock.
const failure = { attempt: 1, outcome: 'failed', observedAt: '2026-01-01T23:59:00Z' };
const retry = { attempt: 2, outcome: 'passed', observedAt: '2026-01-02T00:02:00Z' };
const attribution = { attempt: 1, culprit: 'fixture-change', attributedAt: '2026-01-04T12:00:00Z' };

function reconcile(events, updates = []) {
  const history = [];
  const historyIndexByAttempt = new Map();
  let incomplete = false;
  for (const event of events) {
    if (!Number.isSafeInteger(event?.attempt) || event.attempt <= 0) {
      history.push({ ...event, attempt: null });
      incomplete = true;
      continue;
    }
    const isFailure = event.outcome === 'failed' || event.outcome === 'errored';
    if (!isFailure && event.outcome !== 'passed') {
      history.push({ ...event });
      incomplete = true;
      continue;
    }
    const index = historyIndexByAttempt.get(event.attempt);
    if (index !== undefined) {
      const prior = history[index];
      if (prior.outcome !== event.outcome || prior.observedAt !== event.observedAt) incomplete = true;
      if (prior.outcome === 'passed' && isFailure) history[index] = { ...event };
      continue;
    }
    historyIndexByAttempt.set(event.attempt, history.length);
    history.push({ ...event });
  }
  const misses = [];
  for (const index of historyIndexByAttempt.values()) {
    const event = history[index];
    if (event.outcome !== 'passed') misses.push({ ...event, culprit: null, attributedAt: null });
  }
  const disputed = new Set();
  for (const update of updates) {
    if (update == null) continue;
    const miss = misses.find(row => row.attempt === update.attempt);
    if (!miss || disputed.has(miss)) continue;
    if (typeof update.culprit !== 'string' || !update.culprit.trim() ||
        typeof update.attributedAt !== 'string' || typeof miss.observedAt !== 'string') {
      incomplete = true;
      continue;
    }
    const attributedAt = Date.parse(update.attributedAt);
    const observedAt = Date.parse(miss.observedAt);
    if (!Number.isFinite(attributedAt) || !Number.isFinite(observedAt) || attributedAt < observedAt) {
      incomplete = true;
      continue;
    }
    if (miss.culprit === null && miss.attributedAt === null) {
      miss.culprit = update.culprit;
      miss.attributedAt = update.attributedAt;
    } else if (miss.culprit !== update.culprit || miss.attributedAt !== update.attributedAt) {
      disputed.add(miss);
      miss.culprit = null;
      miss.attributedAt = null;
      incomplete = true;
    }
  }
  return { history, misses, incomplete };
}

test('passing retry and late attribution retain the original failure and occurrence clock', () => {
  const events = [failure, retry, failure];
  const pending = { ...failure, culprit: null, attributedAt: null };
  assert.deepEqual(reconcile(events).misses, [pending]);
  assert.deepEqual(reconcile(events, [attribution]), {
    history: [failure, retry],
    misses: [{ ...failure, ...attribution }],
    incomplete: false
  });
});

test('unknown attempt stays explicit through reconciliation and cannot acquire attribution', () => {
  const unknown = { ...retry, attempt: null };
  const result = reconcile([failure, unknown, retry], [attribution, { ...attribution, attempt: null }]);
  assert.deepEqual(result.history, [failure, unknown, retry]);
  assert.deepEqual(result.misses, [{ ...failure, ...attribution }]);
  assert.equal(result.incomplete, true);
});

test('conflicting redelivery cannot replace an earlier failure or remove later attempts', () => {
  const later = { ...retry, attempt: 3, outcome: 'errored', observedAt: '2026-01-02T00:04:00Z' };
  const conflict = { ...retry, attempt: 1 };
  const result = reconcile([failure, retry, later, conflict], [attribution]);
  assert.deepEqual(result.history, [failure, retry, later]);
  assert.deepEqual(result.misses, [{ ...failure, ...attribution }, { ...later, culprit: null, attributedAt: null }]);
  assert.equal(result.incomplete, true);
});

test('a passing event with an omitted attempt leaves evidence incomplete after late attribution', () => {
  const pass = { outcome: 'passed', observedAt: retry.observedAt };
  const result = reconcile([failure, pass], [attribution]);
  assert.deepEqual(result, {
    history: [failure, { ...pass, attempt: null }],
    misses: [{ ...failure, ...attribution }],
    incomplete: true
  });
});

test('identical late annotations are idempotent', () => {
  assert.deepEqual(reconcile([failure, retry], [attribution, { ...attribution }]), {
    history: [failure, retry],
    misses: [{ ...failure, ...attribution }],
    incomplete: false
  });
});

for (const [field, value] of [
  ['culprit', 'other-change'],
  ['attributedAt', '2026-01-05T12:00:00Z']
]) {
  test(`conflicting ${field} in either order leaves only the disputed miss unresolved after replay`, () => {
    const sibling = { attempt: 3, outcome: 'errored', observedAt: '2026-01-02T00:04:00Z' };
    const independent = { attempt: 3, culprit: 'sibling-change', attributedAt: '2026-01-03T09:00:00Z' };
    const conflict = { ...attribution, [field]: value };
    for (const [first, second] of [[attribution, conflict], [conflict, attribution]]) {
      const updates = [first, independent, second];
      for (const replay of [[], [first], [second]]) {
        assert.deepEqual(reconcile([failure, retry, sibling], [...updates, ...replay]), {
          history: [failure, retry, sibling],
          misses: [
            { ...failure, culprit: null, attributedAt: null },
            { ...sibling, ...independent }
          ],
          incomplete: true
        });
      }
    }
  });
}

test('invalid attempts cannot receive a culprit', () => {
  const later = { attempt: 3, outcome: 'errored', observedAt: '2026-01-02T00:04:00Z' };
  const independent = { attempt: 3, culprit: 'later-change', attributedAt: '2026-01-03T09:00:00Z' };
  const invalid = [0, -1, 1.5, Number.MAX_SAFE_INTEGER + 1, true, false, '1', '3'];
  const events = invalid.map(attempt => ({ ...failure, attempt }));
  const annotations = invalid.map(attempt => ({ ...attribution, attempt, culprit: 'invalid-change' }));
  for (const [index, event] of events.entries()) {
    assert.deepEqual(reconcile([event], [annotations[index]]), {
      history: [{ ...event, attempt: null }],
      misses: [],
      incomplete: true
    });
  }

  const unknowns = events.map(event => ({ ...event, attempt: null }));
  const updates = [attribution, ...annotations, independent];
  const misses = [{ ...failure, ...attribution }, { ...later, ...independent }];
  assert.deepEqual(reconcile([failure, ...events, retry, later], updates), {
    history: [failure, ...unknowns, retry, later],
    misses,
    incomplete: true
  });
  assert.deepEqual(reconcile([later, retry, ...events, failure], updates.reverse()), {
    history: [later, retry, ...unknowns, failure],
    misses: [misses[1], misses[0]],
    incomplete: true
  });
});

test('unknown outcome cannot consume a confirmed retry slot', () => {
  const absent = { attempt: 1, observedAt: '2026-01-01T23:58:00Z' };
  const later = { attempt: 3, outcome: 'failed', flaky: true, observedAt: '2026-01-02T00:04:00Z' };
  for (const unknown of [absent, ...['', '  ', 'unexpected'].map(outcome => ({ ...absent, outcome }))]) {
    for (const outcome of ['failed', 'errored']) {
      const confirmed = { ...failure, outcome };
      for (const pair of [[unknown, confirmed], [confirmed, unknown]]) {
        assert.deepEqual(reconcile([...pair, retry, later, confirmed], [attribution]), {
          history: [...pair, retry, later],
          misses: [
            { ...confirmed, ...attribution },
            { ...later, culprit: null, attributedAt: null }
          ],
          incomplete: true
        });
      }
    }
    assert.deepEqual(reconcile([unknown], [attribution]), {
      history: [unknown],
      misses: [],
      incomplete: true
    });
  }
});

test('null and sparse event slots retain the failure clock and retry as incomplete evidence', () => {
  const missing = { attempt: null };
  for (const events of [
    [null, failure, null, retry, null],
    [, failure, , retry, ,]
  ]) {
    assert.deepEqual(reconcile(events, [{ ...attribution, attempt: null }, attribution]), {
      history: [missing, failure, missing, retry, missing],
      misses: [{ ...failure, ...attribution }],
      incomplete: true
    });
  }
});

test('null updates preserve late attribution, duplicate delivery and unresolved disputes', () => {
  const updates = [null, attribution, null, { ...attribution }, null];
  assert.deepEqual(reconcile([failure, retry], updates), {
    history: [failure, retry],
    misses: [{ ...failure, ...attribution }],
    incomplete: false
  });
  const conflict = { ...attribution, culprit: 'other-change' };
  assert.deepEqual(reconcile([failure, retry], [...updates, conflict, null, attribution]), {
    history: [failure, retry],
    misses: [{ ...failure, culprit: null, attributedAt: null }],
    incomplete: true
  });
});

test('pass-first conflict retains one failure through late attribution', () => {
  const pass = { attempt: 1, outcome: 'passed', observedAt: '2026-01-01T23:58:00Z' };
  const sibling = { attempt: 3, outcome: 'failed', observedAt: '2026-01-02T00:04:00Z' };
  const pending = { ...sibling, culprit: null, attributedAt: null };
  for (const outcome of ['failed', 'errored']) {
    const confirmed = { ...failure, outcome };
    for (const [first, second] of [[pass, confirmed], [confirmed, pass]]) {
      const events = [first, retry, sibling, second];
      for (const replay of [[], [first, second], [second, first]]) {
        const deliveries = [...events, ...replay];
        assert.deepEqual(reconcile(deliveries), {
          history: [confirmed, retry, sibling],
          misses: [{ ...confirmed, culprit: null, attributedAt: null }, pending],
          incomplete: true
        });
        assert.deepEqual(reconcile(deliveries, [attribution, { ...attribution }]), {
          history: [confirmed, retry, sibling],
          misses: [{ ...confirmed, ...attribution }, pending],
          incomplete: true
        });
      }
    }
  }
});

test('partial late annotations never publish half a resolution', () => {
  const sibling = { attempt: 3, outcome: 'failed', observedAt: '2026-01-02T00:04:00Z' };
  const independent = { attempt: 3, culprit: 'sibling-change', attributedAt: '2026-01-03T09:00:00Z' };
  const history = [failure, retry, sibling];
  const pending = { ...failure, culprit: null, attributedAt: null };
  const resolved = { ...failure, ...attribution };
  const other = { ...sibling, ...independent };

  for (const field of ['culprit', 'attributedAt']) {
    const rest = { ...attribution };
    delete rest[field];
    for (const partial of [rest, ...[null, '', '  ', 42].map(value => ({ ...rest, [field]: value }))]) {
      assert.deepEqual(reconcile(history, [independent, partial]), {
        history, misses: [pending, other], incomplete: true
      });
      for (const updates of [[partial, independent, attribution], [attribution, independent, partial]]) {
        assert.deepEqual(reconcile(history, updates), {
          history, misses: [resolved, other], incomplete: true
        });
      }
    }
  }
});

test('a backdated annotation cannot resolve or dispute a retry', () => {
  const failedRetry = { ...retry, outcome: 'errored' };
  const history = [failure, failedRetry];
  const sibling = { ...failure, ...attribution };
  const early = { attempt: 2, culprit: 'early-change', attributedAt: '2026-01-02T00:01:59Z' };
  const late = { ...attribution, attempt: 2, culprit: 'retry-change' };
  const equal = { ...late, attributedAt: failedRetry.observedAt };

  assert.deepEqual(reconcile(history, [attribution, early]), {
    history, misses: [sibling, { ...failedRetry, culprit: null, attributedAt: null }], incomplete: true
  });
  for (const updates of [[early, attribution, late], [late, attribution, early]]) {
    assert.deepEqual(reconcile(history, updates), {
      history, misses: [sibling, { ...failedRetry, ...late }], incomplete: true
    });
  }
  assert.deepEqual(reconcile(history, [attribution, equal]), {
    history, misses: [sibling, { ...failedRetry, ...equal }], incomplete: false
  });
});

test('an unparseable annotation cannot resolve or dispute a retained failure', () => {
  const failedRetry = { ...retry, outcome: 'errored' };
  const history = [failure, failedRetry];
  const sibling = { ...failure, ...attribution };
  const invalid = { attempt: 2, culprit: 'other-change', attributedAt: 'not-a-timestamp' };
  const valid = { ...attribution, attempt: 2, culprit: 'retry-change' };

  assert.deepEqual(reconcile(history, [attribution, invalid]), {
    history, misses: [sibling, { ...failedRetry, culprit: null, attributedAt: null }], incomplete: true
  });
  for (const updates of [[invalid, attribution, valid], [valid, attribution, invalid]]) {
    assert.deepEqual(reconcile(history, updates), {
      history, misses: [sibling, { ...failedRetry, ...valid }], incomplete: true
    });
  }
});

for (const [reason, clock] of [
  ['missing', {}],
  ['unparsable', { observedAt: 'not-a-timestamp' }],
  ['non-string', { observedAt: 0 }]
]) {
  test(`${reason} observedAt leaves attribution pending while a valid sibling resolves`, () => {
    const original = { attempt: 1, outcome: 'failed', ...clock };
    const sibling = { attempt: 3, outcome: 'errored', observedAt: '2026-01-02T00:04:00Z' };
    const independent = { ...attribution, attempt: 3, culprit: 'sibling-change' };
    assert.deepEqual(reconcile([original, retry, sibling], [attribution, independent]), {
      history: [original, retry, sibling],
      misses: [
        { ...original, culprit: null, attributedAt: null },
        { ...sibling, ...independent }
      ],
      incomplete: true
    });
  });
}
