import { readFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import { resolve } from 'node:path';

export function fixture(name) {
  return JSON.parse(readFileSync(new URL('../../api/history/' + name + '.json', import.meta.url)));
}

// This oracle is specific to the checked-in synthetic transcript. Attempt IDs
// are opaque. Only this explicit fixture binding identifies a retry.
const retry = JSON.stringify(['r', 'old', 'second']);
const initial = JSON.stringify(['r', 'old', 'first']);

export function audit({ request, calls }) {
  const start = Date.parse(request.from_utc);
  const end = Date.parse(request.to_utc);
  if (end - start !== 30 * 86400000) throw Error('Expected a 30-day window');
  const attempts = new Map();
  const jobs = new Map();
  const conflicts = new Set();
  let uncertainStart = false;
  let cursor = null;
  let state;
  for (const { input_cursor, result } of calls) {
    if (input_cursor !== cursor || ['complete', 'partial', 'unavailable'].includes(state)) {
      throw Error('Broken transcript pagination');
    }
    cursor = result.cursor;
    state = result.state;
    for (const row of result.records) {
      if (row.repo_id !== request.repo_id) throw Error('Unexpected repository');
      const key = [row.repo_id, row.run_id, row.run_attempt_id, row.job_id];
      if (key.some(value => typeof value !== 'string' || !value)) throw Error('Missing job identity');
      const id = JSON.stringify(key);
      const previous = jobs.get(id);
      if (previous && ['workflow_id', 'started_at', 'ended_at', 'status', 'runner_category']
        .some(field => previous[field] !== row[field])) conflicts.add(id);
      jobs.set(id, row);
    }
  }
  let seconds = 0;
  let known = 0;
  let unknown = 0;
  let retrySeconds = 0;
  let retryKnown = 0;
  let retryUnknown = false;
  for (const [id, row] of jobs) {
    const began = Date.parse(row.started_at);
    if (conflicts.has(id) || !Number.isFinite(began)) {
      uncertainStart = true;
      continue;
    }
    if (began < start || began >= end) continue;
    const attempt = JSON.stringify([row.repo_id, row.run_id, row.run_attempt_id]);
    if (!attempts.has(attempt)) {
      attempts.set(attempt, { run_id: row.run_id, run_attempt_id: row.run_attempt_id, jobs: [] });
    }
    const ledger = attempts.get(attempt);
    const duration = (Date.parse(row.ended_at) - began) / 1000;
    if (attempt !== retry && attempt !== initial) retryUnknown = true;
    if (!Number.isFinite(duration) || duration < 0) {
      ledger.jobs.push({ job_id: row.job_id, seconds: null });
      unknown++;
      if (attempt === retry) retryUnknown = true;
      continue;
    }
    ledger.jobs.push({ job_id: row.job_id, seconds: duration });
    known++;
    seconds += duration;
    if (attempt === retry) {
      retrySeconds += duration;
      retryKnown++;
    }
  }
  const complete = state === 'complete' && cursor === null && !uncertainStart;
  return {
    evidence: 'synthetic', recorded_history: 'unavailable',
    from_utc: request.from_utc, to_utc: request.to_utc,
    attempts: [...attempts.values()],
    known_attempts: attempts.size, attempt_count: complete ? attempts.size : null,
    measured_jobs: known, unknown_duration_jobs: unknown,
    measured_job_seconds: known || (complete && !unknown) ? seconds : null,
    total_job_seconds: complete && !unknown ? seconds : null,
    measured_retry_seconds: retryKnown || (complete && !retryUnknown) ? retrySeconds : null,
    total_retry_seconds: complete && !retryUnknown ? retrySeconds : null,
    actual_billing: null, realized_savings: null, selector_savings: null,
  };
}

if (process.argv[1] && resolve(process.argv[1]) === fileURLToPath(import.meta.url)) {
  console.log(JSON.stringify(audit(fixture('transcript')), null, 2));
}
