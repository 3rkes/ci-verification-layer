import assert from 'node:assert/strict';
import test from 'node:test';

function chooseTransport({ mode, route }, { readCapture, constructFake }) {
  if (mode === 'offline') {
    let capture;
    try {
      capture = readCapture();
    } catch {
      return 'reader-error';
    }
    return capture === 'synthetic-capture:amber' ? 'capture-read' : 'malformed-capture';
  }

  if (mode !== 'fictional-acquire') return 'invalid-mode';
  if (route !== 'fixture:amber') return 'unmatched-route';
  constructFake().acquire();
  return 'fake-acquired';
}

function run(input, reader = () => 'synthetic-capture:amber') {
  const calls = { reads: 0, constructions: 0, acquisitions: 0 };
  const result = chooseTransport(input, {
    readCapture() {
      calls.reads += 1;
      return reader();
    },
    constructFake() {
      calls.constructions += 1;
      return {
        acquire() {
          calls.acquisitions += 1;
        }
      };
    }
  });
  return { result, ...calls };
}

test('a missing mode rejects even the permitted route', () => {
  assert.deepEqual(run({ route: 'fixture:amber' }), {
    result: 'invalid-mode', reads: 0, constructions: 0, acquisitions: 0
  });
});

test('an unknown mode cannot select the fake', () => {
  assert.deepEqual(run({ mode: 'acquire', route: 'fixture:amber' }), {
    result: 'invalid-mode', reads: 0, constructions: 0, acquisitions: 0
  });
});

test('offline reads the synthetic capture once', () => {
  assert.deepEqual(run({ mode: 'offline', route: 'fixture:amber' }), {
    result: 'capture-read', reads: 1, constructions: 0, acquisitions: 0
  });
});

test('a malformed capture ends offline processing even on the permitted route', () => {
  const actual = run({ mode: 'offline', route: 'fixture:amber' }, () => 'synthetic-capture:');
  assert.deepEqual(actual, {
    result: 'malformed-capture', reads: 1, constructions: 0, acquisitions: 0
  });
});

test('an offline reader error ends the attempt without constructing the fake', () => {
  const actual = run({ mode: 'offline', route: 'fixture:amber' }, () => {
    throw new Error('fictional reader failure');
  });
  assert.deepEqual(actual, {
    result: 'reader-error', reads: 1, constructions: 0, acquisitions: 0
  });
});

test('a trailing slash rejects acquisition before construction', () => {
  assert.deepEqual(run({ mode: 'fictional-acquire', route: 'fixture:amber/' }), {
    result: 'unmatched-route', reads: 0, constructions: 0, acquisitions: 0
  });
});

test('acquisition requires a route', () => {
  assert.deepEqual(run({ mode: 'fictional-acquire' }), {
    result: 'unmatched-route', reads: 0, constructions: 0, acquisitions: 0
  });
});

test('explicit fictional acquisition on the exact route reaches the fake once', () => {
  assert.deepEqual(run({ mode: 'fictional-acquire', route: 'fixture:amber' }), {
    result: 'fake-acquired', reads: 0, constructions: 1, acquisitions: 1
  });
});
