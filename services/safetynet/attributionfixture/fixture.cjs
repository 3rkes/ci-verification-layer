// Input observations are normalized, revision-bound miss.v1 records. Each
// evidence snapshot contains verified candidate revisions for one occurrence.
const fields = ['decision_id', 'repo', 'head_sha', 'runner', 'run_id',
  'run_attempt_id', 'test_id', 'test_attempt'];

function occurrence(record) {
  return JSON.stringify(fields.map(field => record[field]));
}

function attribution(snapshot) {
  if (snapshot?.complete === true && Array.isArray(snapshot.candidates)) {
    const candidates = new Set(snapshot.candidates);
    const [sha] = candidates;
    if (candidates.size === 1 && typeof sha === 'string' &&
        [40, 64].includes(sha.length) && !/[^0-9a-f]/.test(sha)) {
      return { status: 'attributed', commit_sha: sha };
    }
  }
  return { status: 'pending' };
}

class MissFixture {
  #observed = new Map();

  observe(record) {
    const key = occurrence(record);
    const existing = this.#observed.get(key);
    if (existing) {
      if (record.pr !== existing.pr || record.observed_at !== existing.observed_at) {
        throw new Error('Conflicting observation for the same occurrence');
      }
      return;
    }
    this.#observed.set(key, { ...record, attribution: { status: 'pending' } });
  }

  updateCandidates(identity, snapshot) {
    const record = this.#observed.get(occurrence(identity));
    if (!record) throw new Error('Unknown miss occurrence');
    record.attribution = attribution(snapshot);
  }

  // Only observed occurrences; this collection says nothing about coverage.
  get observedMisses() {
    return structuredClone([...this.#observed.values()]);
  }
}

module.exports = { MissFixture };
