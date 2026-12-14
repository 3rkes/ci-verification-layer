import assert from 'node:assert/strict';
import test from 'node:test';

const scope = 'fixture/workflow-a';
const roster = ['run-a', 'run-b', 'run-c', 'run-d'];
const first = null;
const alpha = 'opaque/+A=';
const beta = 'opaque/+B=';
const gamma = 'opaque/+C=';

function page(id, next) {
  return { scope, ids: [id], proof: { done: false, next } };
}

function terminal(id) {
  return { scope, ids: [id], proof: { done: true, next: null } };
}

function requestSpy(pages) {
  const calls = [];
  return {
    calls,
    request(cursor) {
      calls.push(cursor);
      assert.ok(pages.has(cursor), 'unexpected synthetic request');
      return pages.get(cursor);
    },
  };
}

function walk(request, limit = 4) {
  const seen = new Set();
  const verified = new Set();
  let cursor = first;
  function result(status, reason, exhaustion = 'unknown') {
    return {
      status, reason, exhaustion, verified: [...verified],
      remaining: roster.filter(id => !verified.has(id)),
    };
  }
  while (seen.size < limit) {
    seen.add(cursor);
    const { scope: receivedScope, ids, proof } = request(cursor);
    if (receivedScope !== scope || !Array.isArray(ids) ||
        !ids.every(id => roster.includes(id))) {
      return result('partial', 'invalid-observation');
    }
    for (const id of ids) verified.add(id);
    if (proof?.done === true && proof.next === null) {
      if (verified.size !== roster.length) return result('partial', 'incomplete-roster');
      return result('complete', 'verified-terminal', 'verified');
    }
    if (proof?.done !== false || typeof proof.next !== 'string' || !proof.next.length) {
      return result('partial', 'unknown-terminal');
    }
    if (seen.has(proof.next)) return result('partial', 'repeated-cursor');
    cursor = proof.next;
  }
  return result('partial', 'page-limit');
}

function check(entries, calls, verified, remaining, reason, limit) {
  const spy = requestSpy(new Map(entries));
  const actual = walk(spy.request, limit);
  assert.deepEqual(spy.calls, calls);
  const complete = reason === 'verified-terminal';
  assert.deepEqual(actual, {
    status: complete ? 'complete' : 'partial', reason,
    exhaustion: complete ? 'verified' : 'unknown', verified, remaining,
  });
}

const start = [first, page('run-a', alpha)];
const middle = [alpha, page('run-b', beta)];

test('self-repeat stops before redispatch and retains checked observations', () => {
  check([start, [alpha, page('run-b', alpha)]], [first, alpha],
    ['run-a', 'run-b'], ['run-c', 'run-d'], 'repeated-cursor');
});

test('return to an earlier opaque cursor stops before redispatch', () => {
  check([start, middle, [beta, page('run-c', alpha)]], [first, alpha, beta],
    ['run-a', 'run-b', 'run-c'], ['run-d'], 'repeated-cursor');
});

test('verified terminal completes the independently scoped roster', () => {
  check([start, middle, [beta, page('run-c', gamma)], [gamma, terminal('run-d')]],
    [first, alpha, beta, gamma], roster, [], 'verified-terminal');
});

for (const [label, proof] of [
  ['missing', undefined], ['missing cursor', { done: true }],
  ['contradictory', { done: true, next: alpha }], ['malformed', { done: false, next: 7 }],
]) {
  test(label + ' terminal proof leaves exhaustion unknown even with every run observed', () => {
    check([start, [alpha, { scope, ids: ['run-b', 'run-c', 'run-d'], proof }]],
      [first, alpha], roster, [], 'unknown-terminal');
  });
}

test('clean terminal with a missing expected run remains partial', () => {
  check([start, [alpha, terminal('run-d')]], [first, alpha],
    ['run-a', 'run-d'], ['run-b', 'run-c'], 'incomplete-roster');
});

test('wrong scope cannot verify the current page', () => {
  check([start, [alpha, { ...terminal('run-b'), scope: 'fixture/workflow-b' }]],
    [first, alpha], ['run-a'], ['run-b', 'run-c', 'run-d'], 'invalid-observation');
});

test('fresh cursor at the page limit cannot dispatch another request', () => {
  check([start, middle], [first, alpha], ['run-a', 'run-b'], ['run-c', 'run-d'],
    'page-limit', 2);
});
