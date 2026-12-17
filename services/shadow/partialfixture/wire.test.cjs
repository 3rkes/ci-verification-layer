const { test } = require('node:test');
const assert = require('node:assert/strict');
const { serializePartial } = require('./wire.cjs');

const id = { decision: 'fixture-d', head: 'a'.repeat(40), run: 'fixture-r', attempt: 2 };
const proof = { ...id, terminal: true };
const snapshot = { ...id, misses: [{ raw: 'PRIVATE-A' }, { log: 'PRIVATE-B' }], actor: 'PRIVATE-C' };
function expectWire(input, evidence, lowerBound, terminal) {
  assert.deepEqual(JSON.parse(serializePartial(input, evidence)), {
    comparisonComplete: false, observedMissesLowerBound: lowerBound, totalMisses: null, terminal
  });
}

test('partial wire emits only allowlisted aggregates even with matching terminal proof', () => {
  expectWire(snapshot, proof, 2, 'confirmed');
});
test('stale, absent or malformed proof leaves terminal unknown and retains observed misses', () => {
  for (const evidence of [null, {}, { ...proof, terminal: 'true' },
    ...Object.keys(id).map(key => ({ ...proof, [key]: key === 'attempt' ? 1 : 'stale' }))]) {
    expectWire(snapshot, evidence, 2, 'unknown');
  }
  for (const key of Object.keys(proof)) {
    for (const throws of [false, true]) {
      let calls = 0;
      const evidence = Object.defineProperty({ ...proof }, key, {
        get() {
          calls++;
          if (throws) throw new Error('Unexpected proof read: ' + key);
          return proof[key];
        }
      });
      expectWire(snapshot, evidence, 2, 'unknown');
      assert.equal(calls, 0, key);
    }
  }
  expectWire({ misses: [] }, { terminal: true }, 0, 'unknown');
});
test('empty observations give a zero lower bound while absent observations stay unknown', () => {
  expectWire({ ...id, misses: [] }, null, 0, 'unknown');
  expectWire(id, null, null, 'unknown');
  assert.throws(() => serializePartial({ ...id, misses: 'PRIVATE' }, proof), TypeError);
});

for (const key of ['decision', 'head', 'run']) {
  test('matching blank ' + key + ' leaves terminal unknown', () => {
    for (const blank of [' ', '\t', ' \t ']) {
      const input = { ...snapshot, [key]: blank };
      const evidence = { ...proof, [key]: blank };
      expectWire(input, evidence, 2, 'unknown');
      expectWire({ ...input, misses: [] }, evidence, 0, 'unknown');
      expectWire({ ...id, [key]: blank }, evidence, null, 'unknown');
    }
  });

  test('nonblank ' + key + ' must match exactly including padding', () => {
    const padded = ' ' + id[key] + '\t';
    const input = { ...snapshot, [key]: padded };
    const evidence = { ...proof, [key]: padded };
    expectWire(input, evidence, 2, 'confirmed');
    expectWire(input, proof, 2, 'unknown');
    expectWire(snapshot, evidence, 2, 'unknown');
  });
}

const [first, last] = snapshot.misses;
for (const [kind, misses] of [
  ['leading hole', [, first, last]],
  ['middle hole', [first, , last]],
  ['trailing hole', [first, last, ,]],
  ['null row', [first, null, last]],
  ['undefined row', [first, undefined, last]]
]) {
  test('partial wire rejects ' + kind + ' without exposing evidence', () => {
    assert.throws(() => serializePartial({ ...snapshot, misses }, proof), {
      name: 'TypeError', message: 'Invalid miss collection'
    });
  });
}

test('absent or inherited terminal flags cannot confirm matching identities', () => {
  expectWire(snapshot, id, 2, 'unknown');
  expectWire(snapshot, Object.assign(Object.create({ terminal: true }), id), 2, 'unknown');
});

test('inherited miss lists leave the lower bound unknown even with terminal proof', () => {
  for (const misses of [[], snapshot.misses]) {
    expectWire(Object.assign(Object.create({ misses }), id), proof, null, 'confirmed');
  }
});

test('null-prototype records retain explicit proof and observed lower bounds', () => {
  const evidence = Object.assign(Object.create(null), proof);
  const input = Object.assign(Object.create(null), id);
  expectWire(input, evidence, null, 'confirmed');
  input.misses = [];
  expectWire(input, evidence, 0, 'confirmed');
  input.misses = snapshot.misses;
  expectWire(input, evidence, 2, 'confirmed');
});
