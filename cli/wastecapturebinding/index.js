'use strict';
const { createHash } = require('node:crypto');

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

// The caller supplies proof from its trusted store separately from the capture.
function bindCapture(request, capture, proof) {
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
  if (proof?.repositoryId !== request.repositoryId || utc(proof.start) !== start ||
      utc(proof.end) !== end || proof.invocationHash !== request.invocationHash ||
      proof.captureId !== request.captureId)
    return rejected('unverified_capture');

  // Accept only losslessly round-trippable JSON text. Hash and decode the same
  // immutable string, rejecting ill-formed UTF-16 before encoding it as UTF-8.
  const source = capture.report;
  if (typeof source !== 'string' || !source.isWellFormed() ||
      createHash('sha256').update(source, 'utf8').digest('hex') !== proof.sha256)
    return rejected('unverified_capture');
  try {
    const report = JSON.parse(source);
    if (report !== null && JSON.stringify(report) === source)
      return { report, reason: null };
  } catch {
    // Malformed JSON carries the same fixed diagnosis as unusable proof.
  }
  return rejected('unverified_capture');
}

module.exports = { bindCapture };
