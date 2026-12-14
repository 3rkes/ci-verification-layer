// Offline acceptance control for normalized synthetic job observations.
import { types } from 'node:util';

function record(value) {
  if (value === null || typeof value !== 'object' || types.isProxy(value)) return false;
  const proto = Object.getPrototypeOf(value);
  return proto === null || proto === Object.prototype;
}

export function assess(job, expectedLabel) {
  if (!record(job)) throw new TypeError('Invalid synthetic job');
  const field = key => Object.getOwnPropertyDescriptor(job, key);
  const jobId = field('jobId')?.value;
  if (typeof jobId !== 'string' || !/^fake-job-[0-9]+$/.test(jobId)) {
    throw new TypeError('Invalid synthetic job identity');
  }
  const duration = field('durationMs')?.value;
  const verified = field('timingVerified')?.value === true &&
    Number.isSafeInteger(duration) && duration >= 0;
  const durationMs = verified ? duration : null;
  const result = (eligibility, reason) => ({ jobId, durationMs, eligibility, reason });
  if (!verified) return result('unknown', 'unverified-timing');
  if (typeof expectedLabel !== 'string' || !expectedLabel.trim()) {
    return result('unknown', 'invalid-expectation');
  }
  const label = field('runnerLabel');
  if (!label) return result('unknown', 'absent-label');
  if (label.value === '') return result('unknown', 'empty-label');
  if (typeof label.value !== 'string' || !label.value.trim()) {
    return result('unknown', 'invalid-label');
  }
  return label.value === expectedLabel
    ? result('fictionally-eligible', 'exact-label')
    : result('ineligible', 'mismatched-label');
}
