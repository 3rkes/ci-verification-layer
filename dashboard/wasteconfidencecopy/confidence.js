// Local synthetic fixture format. Each job has a duration in minutes or null.
export function renderStatus({ membership, jobs, durationsRun }) {
  if (!Array.isArray(jobs)) {
    throw new TypeError('Jobs must be an array.');
  }
  const complete = membership === 'complete';
  const lines = ['30-day waste report', complete ? 'History membership complete.' : 'History membership partial.'];
  const count = jobs.length;
  if (durationsRun !== true) {
    lines.push(complete ? `Jobs in history: ${count}.` : `Jobs observed so far: ${count}.`,
      'Duration measurements not run.', 'Full duration unknown.');
  } else if (complete && count === 0) {
    lines.push('No activity in the confirmed window.', 'Full duration: 0 job minutes.');
  } else {
    const measured = jobs.filter(minutes => minutes !== null);
    if (measured.some(minutes => !Number.isFinite(minutes) || minutes < 0)) {
      throw new RangeError('Job duration must be finite and nonnegative.');
    }
    const total = measured.reduce((sum, minutes) => sum + minutes, 0);
    const hasTotal = measured.length > 0 && total <= Number.MAX_SAFE_INTEGER;
    if (complete) {
      lines.push(`Jobs with measured duration: ${measured.length} of ${count}.`);
    } else {
      lines.push(`Jobs observed so far: ${count}.`,
        `Jobs with measured duration observed so far: ${measured.length}.`);
    }
    if (hasTotal) {
      const scope = complete ? '' : ' observed so far';
      lines.push(`Measured job minutes${scope}: ${total}.`);
    }
    lines.push(hasTotal && complete && measured.length === count
      ? `Full duration: ${total} job minutes.` : 'Full duration unknown.');
  }
  return lines.join('\n') + '\n';
}
