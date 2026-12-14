import { pathToFileURL } from 'node:url';

const requested = Object.freeze({
  start: '2026-04-01T00:00:00Z',
  end: '2026-05-01T00:00:00Z'
});

export const partial = {
  verified: { start: '2026-04-08T00:00:00Z', end: '2026-04-15T00:00:00Z' },
  durations: [12, 30],
  control: {
    interval: { start: '2026-04-08T00:00:00Z', end: '2026-04-15T00:00:00Z' },
    seconds: 42
  }
};

function utcSecond(value) {
  if (typeof value !== 'string' || !/^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}Z$/.test(value)) {
    throw new RangeError('Expected a UTC timestamp at whole-second precision');
  }
  const ms = Date.parse(value);
  if (!Number.isFinite(ms) || new Date(ms).toISOString() !== value.slice(0, -1) + '.000Z') {
    throw new RangeError('Invalid UTC calendar timestamp');
  }
  return ms;
}

function checkInterval(interval) {
  const start = utcSecond(interval?.start);
  const end = utcSecond(interval?.end);
  if (start >= end) throw new RangeError('Interval must have positive length');
  if (start < Date.parse(requested.start) || end > Date.parse(requested.end)) {
    throw new RangeError('Interval exceeds the requested bounds');
  }
}

function sameInterval(left, right) {
  return left.start === right.start && left.end === right.end;
}

function seconds(value) {
  if (!Number.isSafeInteger(value) || value < 0) throw new RangeError('Invalid seconds');
  return value;
}

export function receipt({ verified, durations, control }) {
  checkInterval(verified);
  checkInterval(control.interval);
  if (!Array.isArray(durations)) throw new TypeError('Expected synthetic durations');
  let verifiedSeconds = 0;
  for (const duration of durations) verifiedSeconds = seconds(verifiedSeconds + seconds(duration));
  const controlSeconds = seconds(control.seconds);
  const controlMatches = sameInterval(verified, control.interval) && verifiedSeconds === controlSeconds;
  const complete = sameInterval(requested, verified) && controlMatches;
  return {
    requested: { ...requested },
    verified: { start: verified.start, end: verified.end },
    verifiedSeconds,
    control: { interval: { start: control.interval.start, end: control.interval.end }, seconds: controlSeconds },
    controlMatches,
    completion: complete ? 'complete' : 'withheld',
    requestedSeconds: complete ? verifiedSeconds : null
  };
}

if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href) {
  console.log(JSON.stringify(receipt(partial), null, 2));
}
