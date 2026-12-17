function snapshot(source, keys) {
  const result = Object.create(null);
  for (const key of keys) {
    const descriptor = Object.getOwnPropertyDescriptor(source, key);
    if (descriptor && Object.hasOwn(descriptor, 'value')) result[key] = descriptor.value;
  }
  return result;
}

// All inputs are normalized, synthetic adapter receipts. Times are epoch milliseconds.
export function recordWindow(target, receipts, asOf) {
  const fields = ['repository', 'head', 'runner', 'branch', 'workflow'];
  const configured = snapshot(target, [...fields, 'start', 'end']);
  const { start, end } = configured;
  if (![start, end, asOf].every(Number.isSafeInteger) || start >= end) {
    throw new RangeError('Invalid window or observation time');
  }
  const startsByAttempt = new Map();
  let onTime = false;
  if (fields.some(key => typeof configured[key] !== 'string' || !configured[key].trim())) {
    throw new TypeError('Missing configured target identity');
  }
  const required = [...fields, 'kind', 'verified', 'attempt', 'started', 'received'];
  for (const receipt of receipts) {
    if (receipt == null) continue;
    const tick = snapshot(receipt, required);
    if (tick.kind !== 'schedule' || tick.verified !== true ||
        fields.some(key => tick[key] !== configured[key]) ||
        typeof tick.attempt !== 'string' || !tick.attempt.trim() ||
        !Number.isSafeInteger(tick.started) || !Number.isSafeInteger(tick.received) ||
        tick.started < start || tick.started >= end ||
        tick.received < tick.started || tick.received > asOf) continue;
    const starts = startsByAttempt.get(tick.attempt) ?? new Set();
    starts.add(tick.started);
    startsByAttempt.set(tick.attempt, starts);
    if (tick.received < end) onTime = true;
  }
  const ids = [...startsByAttempt.keys()].sort();
  let status = asOf < end ? 'pending' : 'missing';
  if (ids.length > 1 || (ids.length === 1 && startsByAttempt.get(ids[0]).size > 1)) {
    status = 'ambiguous';
  } else if (ids.length === 1) {
    status = onTime ? 'on-time' : 'late';
  }
  return { status, attempts: ids, missedDeadline: asOf >= end && !onTime };
}
