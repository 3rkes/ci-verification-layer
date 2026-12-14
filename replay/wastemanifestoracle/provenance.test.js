import assert from 'node:assert/strict';
import { createHash } from 'node:crypto';
import test from 'node:test';

const inputs = Object.freeze({
  repository: 'fixture/paper',
  startInclusive: '2000-01-01T00:00:00Z',
  endExclusive: '2000-02-01T00:00:00Z',
});
const capture = 'sample-A';
const otherCapture = 'sample-B';

// These records belong to the fixture's trusted invocation log. The caller
// selects a record independently of the manifest that accompanied the bytes.
function record(invocation, captureId, text, json) {
  return Object.freeze({ invocation, captureId, ...inputs, text, json, coverage: 'partial' });
}
const first = record('print-1', capture, '6410a430918538c5b0ee0a672753f71df245be85aa1539cb058c5b8d2743411e', 'b521aff17eede74ccb9d949942ab8b438b62ba51e7171eb94b35d6528a7735d9');
const second = record('print-2', capture, 'f8feaa75877bc8f6333d0b734e73289d7e7d4af5442641dd8d6a211203962330', '56e08ba70cfa56181edfddc54dda2ea0ae9253fb39918a51c5b3796ce736d79a');
const other = record('print-3', otherCapture, '39a6186bc1fd23429980f3e8dbe9edcc6ad443a177f08fb7b4f888d396157daa', '7bd186bca8bfdd0beb0a358316c189adf9866760adbfae5ba2378dfddee7717d');

const samples = [
  ['Paper A / copy 1 / partial / 63 seconds\n', '{"paper":"A","copy":1,"partial":true,"seconds":63}\n'],
  ['Paper A / copy 2 / partial / 63 seconds\n', '{"paper":"A","copy":2,"partial":true,"seconds":63}\n'],
  ['Paper B / copy 3 / partial / 63 seconds\n', '{"paper":"B","copy":3,"partial":true,"seconds":63}\n'],
];

function digest(bytes) {
  return createHash('sha256').update(bytes).digest('hex');
}

function submission(evidence, sample) {
  const { captureId, invocation, repository, startInclusive, endExclusive } = evidence;
  return {
    captureId, invocation, repository, startInclusive, endExclusive,
    artifacts: ['text', 'json'].map((role, index) => {
      const bytes = Buffer.from(sample[index]);
      return { role, bytes, claimedDigest: digest(bytes) };
    }),
  };
}

function verify(expectedCapture, expectedInputs, evidence, manifest) {
  assert.ok(evidence && expectedCapture, 'expected capture and invocation required');
  assert.equal(evidence.captureId, expectedCapture, 'trusted capture');
  assert.equal(manifest.captureId, expectedCapture, 'manifest capture');
  assert.equal(manifest.invocation, evidence.invocation, 'invocation');
  for (const field of ['repository', 'startInclusive', 'endExclusive']) {
    assert.ok(expectedInputs?.[field], 'missing input proof: ' + field);
    assert.equal(evidence[field], expectedInputs[field], 'trusted ' + field);
    assert.equal(manifest[field], expectedInputs[field], 'manifest ' + field);
  }
  assert.equal(manifest.artifacts.length, 2, 'artifact count');
  for (const role of ['text', 'json']) {
    const matches = manifest.artifacts.filter(artifact => artifact.role === role);
    assert.equal(matches.length, 1, 'one ' + role);
    const { bytes, claimedDigest } = matches[0];
    assert.ok(Buffer.isBuffer(bytes), 'original bytes required');
    const actual = digest(bytes);
    assert.equal(actual, evidence[role], role + ' pinned bytes');
    assert.equal(actual, claimedDigest, role + ' manifest digest');
  }
  return { integrity: 'verified', coverage: evidence.coverage };
}

const pair = () => submission(first, samples[0]);

test('valid partial report pair passes integrity and remains partial', () => {
  assert.deepEqual(verify(capture, inputs, first, pair()), { integrity: 'verified', coverage: 'partial' });
});

for (const [index, role] of ['text', 'json'].entries()) {
  test('isolated same-63-second ' + role + ' swap fails its independent pin', () => {
    const foreign = submission(other, samples[2]);
    assert.equal(verify(otherCapture, inputs, other, foreign).integrity, 'verified');
    const candidate = pair();
    candidate.artifacts[index] = foreign.artifacts[index];
    assert.throws(() => verify(capture, inputs, first, candidate), new RegExp(role + ' pinned bytes'));
  });
}

test('changed raw bytes fail even with a matching manifest digest', () => {
  const candidate = pair();
  const json = candidate.artifacts[1];
  json.bytes = json.bytes.subarray(0, -1); // Remove only the final newline.
  json.claimedDigest = digest(json.bytes);
  assert.throws(() => verify(capture, inputs, first, candidate), /json pinned bytes/);
});

test('duplicate and mislabeled formats fail', () => {
  const candidate = pair();
  candidate.artifacts[1].role = 'text';
  assert.throws(() => verify(capture, inputs, first, candidate), /one text/);
  candidate.artifacts[0].role = 'json';
  assert.throws(() => verify(capture, inputs, first, candidate), /text pinned bytes/);
});

test('capture and every half-open input require separate matching proof', () => {
  assert.throws(() => verify(otherCapture, inputs, first, pair()), /trusted capture/);
  assert.throws(() => verify(capture, undefined, first, pair()), /missing input proof/);
  for (const field of Object.keys(inputs)) {
    const incomplete = { ...inputs };
    delete incomplete[field];
    assert.throws(() => verify(capture, incomplete, first, pair()), /missing input proof/);
    assert.throws(() => verify(capture, inputs, first, { ...pair(), [field]: 'different' }), /manifest/);
  }
});

test('fresh invocation verifies its new pair and rejects old outputs for identical inputs', () => {
  const fresh = submission(second, samples[1]);
  assert.equal(verify(capture, inputs, second, fresh).integrity, 'verified');
  assert.throws(() => verify(capture, inputs, second, pair()), /invocation/);
  fresh.artifacts = pair().artifacts;
  assert.throws(() => verify(capture, inputs, second, fresh), /text pinned bytes/);
});
