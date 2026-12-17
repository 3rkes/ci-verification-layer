// Input observations are normalized, revision-bound miss.v1 records. Each
// evidence snapshot contains verified candidate revisions for one occurrence.
const fields = ['decision_id', 'repo', 'head_sha', 'runner', 'run_id',
  'run_attempt_id', 'test_id'];

function occurrence(record) {
  const identity = fields.map(field => ownValue(record, field));
  const attempt = ownValue(record, 'test_attempt');
  if (identity.some(value => typeof value !== 'string' || value.trim() === '') ||
      !Number.isSafeInteger(attempt) || attempt < 1) {
    throw new Error('Invalid miss identity');
  }
  return JSON.stringify([...identity, attempt]);
}

// Read only supplied data, without invoking accessors or array iterators.
function ownValue(object, key) {
  const descriptor = Object.getOwnPropertyDescriptor(object, key);
  return descriptor && Object.hasOwn(descriptor, 'value') ? descriptor.value : undefined;
}

function attribution(snapshot) {
  const pending = { status: 'pending' };
  if (!snapshot || typeof snapshot !== 'object' || Array.isArray(snapshot) ||
      ownValue(snapshot, 'complete') !== true) return pending;

  const candidates = ownValue(snapshot, 'candidates');
  if (!Array.isArray(candidates) || !candidates.length) return pending;
  const sha = ownValue(candidates, 0);
  if (typeof sha !== 'string' || ![40, 64].includes(sha.length) ||
      /[^0-9a-f]/.test(sha) || /^0+$/.test(sha)) return pending;

  for (let i = 1; i < candidates.length; i++) {
    if (ownValue(candidates, i) !== sha) return pending;
  }
  return { status: 'attributed', commit_sha: sha };
}

function checkProvenance(record, existing) {
  const pr = ownValue(record, 'pr');
  const observed_at = ownValue(record, 'observed_at');
  if (pr == null || observed_at == null ||
      (existing && (pr !== existing.pr || observed_at !== existing.observed_at))) {
    throw new Error('Conflicting observation for the same occurrence');
  }
  return { pr, observed_at };
}

class MissFixture {
  #observed = new Map();

  observe(record) {
    const key = occurrence(record);
    const existing = this.#observed.get(key);
    const provenance = checkProvenance(record, existing);
    if (existing) return;
    this.#observed.set(key, { ...record, ...provenance, attribution: { status: 'pending' } });
  }

  updateCandidates(observation, snapshot) {
    const record = this.#observed.get(occurrence(observation));
    if (!record) throw new Error('Unknown miss occurrence');
    checkProvenance(observation, record);
    record.attribution = attribution(snapshot);
  }

  // Only observed occurrences; this collection says nothing about coverage.
  get observedMisses() {
    return structuredClone([...this.#observed.values()]);
  }
}

module.exports = { MissFixture };
