// Local stand-ins. Each observed row is one distinct, already joined miss.
function serializePartial(snapshot, proof) {
  const misses = snapshot?.misses;
  if (misses != null && !Array.isArray(misses)) {
    throw new TypeError('Invalid miss collection');
  }
  const bound = ['decision', 'head', 'run', 'attempt'].every(key =>
    Object.hasOwn(snapshot ?? {}, key) && Object.hasOwn(proof ?? {}, key) &&
    proof[key] === snapshot[key]
  );
  const validIdentity = ['decision', 'head', 'run'].every(key =>
    typeof snapshot?.[key] === 'string' && snapshot[key].trim().length > 0
  ) && Number.isSafeInteger(snapshot?.attempt) && snapshot.attempt > 0;

  return JSON.stringify({
    comparisonComplete: false,
    observedMissesLowerBound: misses?.length ?? null,
    totalMisses: null,
    terminal: bound && validIdentity && proof.terminal === true ? 'confirmed' : 'unknown'
  });
}

module.exports = { serializePartial };
