import assert from 'node:assert/strict';
import test from 'node:test';

// In-memory fixture only. The caller owns the expected binding.
function accountPair(current, reader, recount, account) {
  if (typeof current !== 'symbol' || reader?.binding !== current || recount?.binding !== current) {
    return false;
  }
  if (reader.repositoryId !== recount.repositoryId || reader.from !== recount.from ||
      reader.until !== recount.until || reader.subtotalSeconds !== recount.subtotalSeconds) {
    return false;
  }
  account(reader.subtotalSeconds);
  return true;
}

// Equal descriptions deliberately leave identity as the only distinction.
const earlier = Symbol('invocation');
const current = Symbol('invocation');
const observation = Object.freeze({
  repositoryId: 'synthetic-repository-17',
  from: '2030-01-01T00:00:00Z',
  until: '2030-01-31T00:00:00Z',
  subtotalSeconds: 42,
  startedAt: '2030-02-01T00:00:00Z',
  elapsedMilliseconds: 80,
});

function receipt(binding) {
  return Object.freeze({ ...observation, binding });
}

const previousReader = receipt(earlier);
const previousRecount = receipt(earlier);
const currentReader = receipt(current);
const currentRecount = receipt(current);

function exercise(expectedBinding, reader, recount) {
  const calls = [];
  const accepted = accountPair(expectedBinding, reader, recount, seconds => calls.push(seconds));
  return { accepted, calls };
}

test('current matching pair accounts exactly 42 seconds once', () => {
  assert.deepEqual(exercise(current, currentReader, currentRecount), { accepted: true, calls: [42] });
});

const rejected = [
  ['same-scope earlier pair replayed during current invocation', current, previousReader, previousRecount],
  ['earlier reader with current recount', current, previousReader, currentRecount],
  ['current reader with earlier recount', current, currentReader, previousRecount],
  ['matching current pair under unrelated caller', Symbol('invocation'), currentReader, currentRecount],
  ['absent reader receipt', current, undefined, currentRecount],
  ['absent recount receipt', current, currentReader, undefined],
  ['reader has no binding', current, observation, currentRecount],
  ['recount has no binding', current, currentReader, observation],
  ['absent caller binding', undefined, currentReader, currentRecount],
  ['all bindings absent', undefined, observation, observation],
  ['repository mismatch', current, currentReader, { ...currentRecount, repositoryId: 'synthetic-repository-18' }],
  ['opening bound mismatch', current, currentReader, { ...currentRecount, from: '2030-01-01T00:00:01Z' }],
  ['closing bound mismatch', current, currentReader, { ...currentRecount, until: '2030-01-31T00:00:01Z' }],
  ['subtotal mismatch', current, currentReader, { ...currentRecount, subtotalSeconds: 41 }],
];

for (const [name, caller, reader, recount] of rejected) {
  test(`${name} leaves accounting untouched`, () => {
    assert.deepEqual(exercise(caller, reader, recount), { accepted: false, calls: [] });
  });
}
