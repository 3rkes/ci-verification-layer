// Offline review model. Both stores contain synthetic records only.
const occurrence = {
  repo: 'fixture/repo', run: 'night-1', attempt: 1,
  tested_sha: 'a'.repeat(40), test: 'synthetic/test_total'
};
const observed = '2026-01-01T00:00:00.000Z';
const culprit = 'b'.repeat(40);
const key = row => JSON.stringify([
  row.repo, row.run, row.attempt, row.tested_sha, row.test
]);

function boundKey({ repo, run, attempt, tested_sha, test }) {
  if (!Number.isSafeInteger(attempt) || attempt < 1) return null;
  if (![repo, run, tested_sha, test].every(value => typeof value === 'string' && value.trim() !== '')) return null;
  return key({ repo, run, attempt, tested_sha, test });
}

function confirm(store, result) {
  if (result == null) return;
  if (result.selection !== 'skipped' || result.outcome !== 'failed') return;
  const id = boundKey(result);
  if (id === null || store.misses[id]) return;
  const row = { ...result, culprit_sha: null, attributed_at: null, under_24h: null };
  store.misses[id] = row;
  store.pending[id] = { ...row };
}

function instantNs(value) {
  if (typeof value !== 'string') return null;
  const match = /^(\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2})(?:\.(\d{1,9}))?Z$/.exec(value);
  if (!match) return null;
  const [, second, fraction = ''] = match;
  // Round-trip whole seconds to reject normalized dates and keep fractions out of Date.
  const iso = second + '.000Z';
  const date = new Date(iso);
  if (!Number.isFinite(date.getTime()) || date.toISOString() !== iso) return null;
  return BigInt(date.getTime()) * 1_000_000n + BigInt(fraction.padEnd(9, '0'));
}

function attribute(store, evidence, at) {
  if (evidence == null) return;
  const id = boundKey(evidence);
  if (id === null) return;
  const row = store.misses[id];
  if (!row || row.attributed_at || evidence.source !== 'independent-history'
      || evidence.parent_outcome !== 'passed' || evidence.change_outcome !== 'failed'
      || typeof evidence.change_sha !== 'string' || !/^[a-f0-9]{40}$/.test(evidence.change_sha)
      || evidence.change_sha === '0'.repeat(40)) return;
  const start = instantNs(row.observed_at);
  const end = instantNs(at);
  if (start === null || end === null || end < start) return;
  const elapsed = end - start;
  Object.assign(row, {
    culprit_sha: evidence.change_sha, attributed_at: at, under_24h: elapsed < 86_400_000_000_000n
  });
}

function deliver(store, receiver, id, acknowledged) {
  const payload = store.pending[id];
  if (!payload) return;
  receiver.attempts.push({ ...payload });
  receiver.records[id] ??= { ...payload };
  if (acknowledged) delete store.pending[id];
}

function scenario(beforeRetry, minutes) {
  let store = { misses: {}, pending: {} };
  const receiver = { attempts: [], records: {} };
  const id = key(occurrence);
  const transcript = [];
  function record(event) {
    transcript.push(structuredClone({ event, store, receiver }));
  }
  confirm(store, { ...occurrence, selection: 'skipped', outcome: 'failed', observed_at: observed });
  record('confirmed');
  deliver(store, receiver, id, false);
  record('accepted-ack-lost');
  store = JSON.parse(JSON.stringify(store));
  record('restarted');
  function verify() {
    attribute(store, { ...occurrence, source: 'independent-history', change_sha: culprit,
      parent_outcome: 'passed', change_outcome: 'failed' },
    new Date(Date.parse(observed) + minutes * 60000).toISOString());
    record('attributed');
  }
  if (beforeRetry) verify();
  deliver(store, receiver, id, true);
  record('retry-acknowledged');
  if (!beforeRetry) verify();
  return transcript;
}

module.exports = { occurrence, observed, culprit, key, confirm, attribute, scenario };
if (require.main === module) {
  for (const beforeRetry of [true, false])
    for (const minutes of [1439, 1441])
      console.log(JSON.stringify({ beforeRetry, minutes, transcript: scenario(beforeRetry, minutes) }));
}
