// Local stand-ins. Each observed row is one distinct, already joined miss.
function serializePartial(snapshot, proof) {
  const misses = Object.hasOwn(snapshot ?? {}, 'misses') ? snapshot.misses : null;
  if (misses != null && !Array.isArray(misses)) {
    throw new TypeError('Invalid miss collection');
  }
  for (let i = 0; i < (misses?.length ?? 0); i++) {
    if (!Object.hasOwn(misses, i) || misses[i] == null) {
      throw new TypeError('Invalid miss collection');
    }
  }
  const bound = ['decision', 'head', 'run', 'attempt'].every(key =>
    Object.hasOwn(snapshot ?? {}, key) && Object.hasOwn(proof ?? {}, key) &&
    proof[key] === snapshot[key]
  );
  const validIdentity = bound && ['decision', 'head', 'run'].every(key =>
    typeof snapshot?.[key] === 'string' && snapshot[key].trim().length > 0
  ) && Number.isSafeInteger(snapshot?.attempt) && snapshot.attempt > 0;

  return JSON.stringify({
    comparisonComplete: false,
    observedMissesLowerBound: misses?.length ?? null,
    totalMisses: null,
    terminal: validIdentity && Object.hasOwn(proof, 'terminal') && proof.terminal === true
      ? 'confirmed' : 'unknown'
  });
}

module.exports = { serializePartial };
