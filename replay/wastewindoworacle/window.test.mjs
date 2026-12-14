import assert from 'node:assert/strict';
import test from 'node:test';

// Synthetic UTC observations. Each row represents a distinct job execution.
const windowStart = Date.parse('2026-11-01T00:00:00Z');
const windowEnd = Date.parse('2026-12-01T00:00:00Z');
const jobs = [
  // Run, attempt, workflow creation, job start, job finish.
  [11, 1, '2026-10-31T23:57:00Z', '2026-10-31T23:59:00Z', '2026-11-01T00:02:00Z'],
  [12, 1, '2026-10-31T23:59:00Z', '2026-11-01T00:00:00Z', '2026-11-01T00:03:00Z'],
  [11, 2, '2026-10-31T23:57:00Z', '2026-11-15T08:00:00Z', '2026-11-15T08:04:00Z'],
  [13, 1, '2026-11-30T23:55:00Z', '2026-11-30T23:59:00Z', '2026-12-01T00:01:00Z'],
  [14, 1, '2026-11-30T23:59:00Z', '2026-12-01T00:00:00Z', '2026-12-01T00:07:00Z'],
];
const missingStart = [15, 1, '2026-10-30T10:00:00Z', null, '2026-11-12T16:00:00Z'];

function replay(rows) {
  const members = [];
  const excluded = [];
  const unknown = [];
  let measuredSeconds = 0;
  for (const [run, attempt, , started, finished] of rows) {
    const id = `${run}/${attempt}`;
    const start = Date.parse(started);
    if (!Number.isFinite(start)) {
      unknown.push(id);
    } else if (start < windowStart || start >= windowEnd) {
      excluded.push(id);
    } else {
      members.push(id);
      measuredSeconds += (Date.parse(finished) - start) / 1000;
    }
  }
  return {members, excluded, unknown, measuredSeconds,
    totalSeconds: unknown.length ? null : measuredSeconds};
}

// Literal ledger derived by hand, independent of the timestamp calculation.
// 12/1: 3 min; 11/2: 4 min; 13/1: 2 min including its post-cutoff minute.
const ledger = {
  members: ['12/1', '11/2', '13/1'], excluded: ['11/1', '14/1'], unknown: [],
  measuredSeconds: 540, totalSeconds: 540,
};

test('UTC job starts include the lower bound, crossing job and older workflow retry', () => {
  assert.deepEqual(replay(jobs), ledger);
});

test('missing job start preserves measured subtotal and makes the window total unknown', () => {
  assert.deepEqual(replay([...jobs, missingStart]), {
    ...ledger, unknown: ['15/1'], totalSeconds: null,
  });
});
