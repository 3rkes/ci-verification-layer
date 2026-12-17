// All inputs are normalized, synthetic adapter receipts. Times are epoch milliseconds.
export function recordWindow(target, receipts, asOf) {
  const { start, end } = target;
  if (![start, end, asOf].every(Number.isSafeInteger) || start >= end) {
    throw new RangeError('Invalid window or observation time');
  }
  const startsByAttempt = new Map();
  let onTime = false;
  const fields = ['repository', 'head', 'runner', 'branch', 'workflow'];
  if (fields.some(key => typeof target[key] !== 'string' || !target[key].trim())) {
    throw new TypeError('Missing configured target identity');
  }
  const required = [...fields, 'kind', 'verified', 'attempt', 'started', 'received'];
  for (const receipt of receipts) {
    if (receipt == null) continue;
    const tick = Object.create(null);
    for (const key of required) {
      const descriptor = Object.getOwnPropertyDescriptor(receipt, key);
      if (descriptor && Object.hasOwn(descriptor, 'value')) tick[key] = descriptor.value;
    }
    if (tick.kind !== 'schedule' || tick.verified !== true ||
        fields.some(key => tick[key] !== target[key]) ||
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
