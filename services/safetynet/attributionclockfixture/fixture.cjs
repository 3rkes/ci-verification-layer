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

function confirm(store, result) {
  if (result.selection !== 'skipped' || result.outcome !== 'failed') return;
  const id = key(result);
  if (store.misses[id]) return;
  const row = { ...result, culprit_sha: null, attributed_at: null, under_24h: null };
  store.misses[id] = row;
  store.pending[id] = { ...row };
}

function attribute(store, evidence, at) {
  const row = store.misses[key(evidence)];
  if (!row || row.attributed_at || evidence.source !== 'independent-history'
      || evidence.parent_outcome !== 'passed' || evidence.change_outcome !== 'failed'
      || !/^[a-f0-9]{40}$/.test(evidence.change_sha)) return;
  const elapsed = Date.parse(at) - Date.parse(row.observed_at);
  if (!(elapsed >= 0)) return;
  Object.assign(row, {
    culprit_sha: evidence.change_sha, attributed_at: at, under_24h: elapsed < 86400000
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
