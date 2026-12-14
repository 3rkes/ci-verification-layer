'use strict';

function present(value) {
  return typeof value === 'string' && value.trim() === value && value.length > 0;
}

// UTC seconds, optionally followed by up to three fractional digits.
function utc(value) {
  if (typeof value !== 'string' ||
      !/^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(?:\.\d{1,3})?Z$/.test(value)) return NaN;
  const [seconds, fraction = ''] = value.slice(0, -1).split('.');
  const canonical = seconds + '.' + fraction.padEnd(3, '0') + 'Z';
  const ms = Date.parse(canonical);
  return Number.isFinite(ms) && new Date(ms).toISOString() === canonical ? ms : NaN;
}

function rejected(reason) {
  return { report: null, reason };
}

// Inputs are decoded offline descriptors. Each return value replaces the prior handoff.
function bindCapture(request, capture) {
  if (!present(request?.repositoryId) || !present(capture?.repositoryId))
    return rejected('missing_repository_id');
  if (request.repositoryId !== capture.repositoryId) return rejected('repository_mismatch');

  const start = utc(request.start);
  const end = utc(request.end);
  if (!(start < end) || start !== utc(capture.start) || end !== utc(capture.end))
    return rejected('window_mismatch');

  if (!present(request.invocationHash) || request.invocationHash !== capture.invocationHash)
    return rejected('invocation_mismatch');
  if (!present(request.captureId) || request.captureId !== capture.captureId)
    return rejected('capture_mismatch');
  if (capture.verified !== true || !Object.hasOwn(capture, 'report') || capture.report == null)
    return rejected('unverified_capture');

  return { report: capture.report, reason: null };
}

module.exports = { bindCapture };
