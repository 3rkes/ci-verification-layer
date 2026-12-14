// All inputs are normalized, synthetic adapter receipts. Times are epoch milliseconds.
export function recordWindow(target, receipts, asOf) {
  const { start, end } = target;
  if (![start, end, asOf].every(Number.isSafeInteger) || start >= end) {
    throw new RangeError('Invalid window or observation time');
  }
  const attempts = new Map();
  const fields = ['repository', 'head', 'runner', 'branch', 'workflow'];
  if (fields.some(key => typeof target[key] !== 'string' || !target[key].trim())) {
    throw new TypeError('Missing configured target identity');
  }
  for (const tick of receipts) {
    if (tick.kind !== 'schedule' || tick.verified !== true ||
        fields.some(key => tick[key] !== target[key]) ||
        typeof tick.attempt !== 'string' || !tick.attempt.trim() ||
        !Number.isSafeInteger(tick.started) || !Number.isSafeInteger(tick.received) ||
        tick.started < start || tick.started >= end ||
        tick.received < tick.started || tick.received > asOf) continue;
    const first = attempts.get(tick.attempt) ?? Infinity;
    attempts.set(tick.attempt, Math.min(first, tick.received));
  }
  const ids = [...attempts.keys()].sort();
  const onTime = [...attempts.values()].some(time => time < end);
  let status = asOf < end ? 'pending' : 'missing';
  if (ids.length === 1) status = onTime ? 'on-time' : 'late';
  if (ids.length > 1) status = 'ambiguous';
  return { status, attempts: ids, missedDeadline: asOf >= end && !onTime };
}
