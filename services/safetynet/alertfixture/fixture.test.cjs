const assert = require('node:assert/strict');
const { execFileSync } = require('node:child_process');
const { readFileSync } = require('node:fs');
const { join } = require('node:path');
const test = require('node:test');

test('fixture stdout matches all safety-net alert golden bytes', () => {
  const actual = execFileSync('python3', [join(__dirname, 'fixture.py')]);
  const expected = readFileSync(join(__dirname, 'expected.jsonl'));
  assert.deepEqual(actual, expected);
});

const tested = 'a'.repeat(40);
const first = 'b'.repeat(40);
const second = 'c'.repeat(40);

function failure(culprit, attempt = 1, selected = false, outcome = 'failed') {
  return ['night-1', attempt, tested, 'synthetic/test_total', selected, outcome, culprit];
}

function alerts(attempts, nights = []) {
  const script = `
import json, sys
from fixture import payloads
attempts, nights = json.load(sys.stdin)
print(json.dumps(list(payloads(iter(attempts), nights))))
`;
  return JSON.parse(execFileSync('python3', ['-B', '-c', script], {
    cwd: __dirname, input: JSON.stringify([attempts, nights]), encoding: 'utf8',
  }));
}

function miss(attempt, culprit) {
  return {
    kind: 'confirmed_miss', run: 'night-1', attempt, tested_sha: tested,
    test: 'synthetic/test_total', attribution: culprit === null ? 'pending' : 'resolved',
    culprit_sha: culprit,
  };
}

test('one distinct culprit resolves a miss in either order and emits once', () => {
  for (const evidence of [[null, first], [first, null], [first, first]]) {
    assert.deepEqual(alerts(evidence.map(sha => failure(sha))), [miss(1, first)]);
  }
});

test('conflicting culprits stay pending after repeated evidence', () => {
  assert.deepEqual(alerts([failure(first), failure(second), failure(first)]), [miss(1, null)]);
});

test('retries retain first occurrence order and only skipped failures contribute', () => {
  const attempts = [
    failure(first, 1, true), failure(null, 2), failure(first, 1),
    failure(second, 2, true), failure(second, 2, false, 'passed'),
    failure(second, 1, false, 'passed'),
  ];
  assert.deepEqual(alerts(attempts, ['2026-01-02', '2026-01-02']), [
    miss(2, null), miss(1, first),
    { kind: 'missing_night', night: '2026-01-02', evidence: 'overdue', misses: null },
  ]);
});

test('malformed culprit identities retain confirmed misses with pending attribution', () => {
  const invalid = [
    '', '   ', first.slice(0, 7), first.slice(1), first + 'b', first + '\n',
    'g'.repeat(40), '0'.repeat(40), 123, false, [first], { sha: first },
  ];
  assert.deepEqual(alerts(invalid.map((value, i) => failure(value, i + 1))),
    invalid.map((_, i) => miss(i + 1, null)));
});

test('malformed evidence keeps only its occurrence pending in either order', () => {
  for (const evidence of [['', first, first], [first, first, '']]) {
    assert.deepEqual(alerts([
      ...evidence.map(value => failure(value)), failure(second, 2), failure(null, 3),
    ]), [miss(1, null), miss(2, second), miss(3, null)]);
  }
});

test('invalid attempt cannot resolve a pending nightly alert', () => {
  // Construct floats in Python because JSON.stringify(1.0) produces "1".
  const script = `
import json
from fixture import payloads, TESTED, TEST, CULPRIT

def failure(attempt, culprit):
    return ("night-1", attempt, TESTED, TEST, False, "failed", culprit)

pending = failure(1, None)
retry = failure(2, CULPRIT)
valid = [pending, pending, retry, retry]
invalid = [failure(value, "c" * 40)
           for value in (True, 1.0, 2.0, False, 0, -1, "1", None, [])]
for rows in (invalid + valid, valid + invalid):
    print(json.dumps(list(payloads(iter(rows), ["2026-01-02"]))))
`;
  const output = execFileSync('python3', ['-B', '-c', script], {
    cwd: __dirname, encoding: 'utf8',
  });
  const expected = [
    ...Array(9).fill({ kind: 'rejected_row', reason: 'invalid_attempt' }),
    miss(1, null), miss(2, first),
    { kind: 'missing_night', night: '2026-01-02', evidence: 'overdue', misses: null },
  ];
  assert.deepEqual(output.trim().split('\n').map(line => JSON.parse(line)), [expected, expected]);
});

test('invalid selection cannot resolve a skipped failure', () => {
  const rejected = { kind: 'rejected_row', reason: 'invalid_selection' };
  const pending = failure(null);
  const retry = failure(second, 2);
  const selected = failure(first, 3, true);
  for (const flag of [null, 0, 1, '', 'false', 'true']) {
    const invalid = failure(first, 1, flag);
    assert.deepEqual(alerts([invalid]), [rejected]);
    for (const pair of [[invalid, pending], [pending, invalid]]) {
      assert.deepEqual(alerts([...pair, pending, retry, selected]), [
        rejected, miss(1, null), miss(2, second),
      ]);
    }
  }
});

test('malformed occurrence rows cannot suppress neighboring confirmed alerts', () => {
  const invalid = [];
  for (const index of [0, 2, 3]) {
    const missing = failure(second);
    missing.splice(index, 1);
    invalid.push(missing);
    for (const value of [null, '', ' \t', [], {}, 1, false]) {
      const row = failure(second);
      row[index] = value;
      invalid.push(row);
    }
  }
  for (const sha of ['0'.repeat(40), 'g'.repeat(40), tested.slice(1), tested + '\n']) {
    const row = failure(second);
    row[2] = sha;
    invalid.push(row);
  }

  const retry = failure(first, 2);
  const pending = failure(null);
  assert.deepEqual(alerts([retry, ...invalid, pending, retry, pending], ['2026-01-02']), [
    ...invalid.map(() => ({ kind: 'rejected_row', reason: 'invalid_occurrence' })),
    miss(2, first), miss(1, null),
    { kind: 'missing_night', night: '2026-01-02', evidence: 'overdue', misses: null },
  ]);
});

test('malformed overdue dates cannot suppress valid nights or retry alerts', () => {
  const invalid = [
    [], {}, null, 20260102, '2026-02-29', '2026-02-29', '2026-04-31',
    '2026-01-02T00:00:00Z', '20260102', '2026-W01-5', '2026-1-2', '2026-01-02\n',
  ];
  const dates = ['2026-01-02', '2024-02-29', '2026-01-01'];
  const valid = [dates[0], dates[1], dates[0], dates[2], dates[1]];
  const missing = dates.map(night => ({
    kind: 'missing_night', night, evidence: 'overdue', misses: null,
  }));
  const rejected = Array(12).fill({ kind: 'rejected_row', reason: 'invalid_night' });
  const attempts = [failure(null), failure(first, 2)];
  assert.deepEqual(alerts(attempts, [...invalid, ...valid]), [
    miss(1, null), miss(2, first), ...rejected, ...missing,
  ]);
  assert.deepEqual(alerts(attempts, [...valid, ...invalid]), [
    miss(1, null), miss(2, first), ...missing, ...rejected,
  ]);
});
