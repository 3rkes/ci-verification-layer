const MAX_PAGES = 2;

// Each call represents a distinct synthetic invocation, even for identical scope.
export function begin() {
  return Object.freeze({ context: Symbol(), scope: 'fixture-window-a' });
}

// Each fixture page represents one normalized observation. A stopped stream
// supplies no evidence about the number or contents of any remaining pages.
export function stream(invocation, pages, end = 'stopped') {
  return { ...invocation, pages, end };
}

function bounded(stream) {
  return Array.isArray(stream.pages) && stream.pages.length <= MAX_PAGES &&
    (stream.end === 'stopped' || stream.end === 'terminal');
}

function receipt(reason, verified, complete = false) {
  return Object.freeze({ reason, verified: Object.freeze(verified), complete });
}

export function review(current, capture, recount) {
  const verified = [];
  if (!capture || !recount || capture.context !== current.context || recount.context !== current.context) {
    return receipt('context_mismatch', verified);
  }
  if (capture.scope !== current.scope || recount.scope !== current.scope) {
    return receipt('scope_mismatch', verified);
  }
  if (!bounded(capture) || !bounded(recount)) return receipt('invalid_stream', verified);

  const shared = Math.min(capture.pages.length, recount.pages.length);
  for (let index = 0; index < shared; index++) {
    const expected = ['fixture-a', 'fixture-b'][index];
    if (capture.pages[index] !== expected || recount.pages[index] !== expected) {
      return receipt('capture_mismatch', verified);
    }
    verified.push(expected);
  }
  if (capture.end === 'stopped' || recount.end === 'stopped') return receipt('interrupted', verified);
  if (capture.pages.length !== MAX_PAGES || recount.pages.length !== MAX_PAGES) return receipt('capture_mismatch', verified);
  return receipt('complete', verified, true);
}
