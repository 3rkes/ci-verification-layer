'use strict';

// Outcomes use { kind: 'ready', payload, warnings } or { kind: 'failed' }.
function route(outcome, sinks) {
  let payload;
  let lines;

  if (outcome?.kind === 'failed') {
    lines = ['FAILED\n'];
  } else if (outcome?.kind === 'ready') {
    const { payload: value, warnings } = outcome;
    if (typeof value === 'string' && value.length > 0 && Array.isArray(warnings)) {
      const pending = [];
      for (const code of warnings) {
        if (code !== 'PARTIAL' && code !== 'EMPTY') {
          return write(sinks, undefined, ['INVALID\n']);
        }
        pending.push(code + '\n');
      }
      payload = value;
      lines = pending;
    }
  }

  return write(sinks, payload, lines ?? ['INVALID\n']);
}

function write(sinks, payload, lines) {
  try {
    if (payload !== undefined) sinks.out(payload);
    for (const line of lines) sinks.err(line);
  } catch {
    return 'WRITE_FAILED';
  }
  return 'SENT';
}

module.exports = { route };
