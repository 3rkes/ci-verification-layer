const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const test = require('node:test');

const budgetMs = 900_000;
const completeExpected = {
  json: {
    repository: 'synthetic/example',
    interval: '[2026-11-01T00:00:00Z,2026-12-01T00:00:00Z)',
    traversal: 'complete', observedJobs: 1, timedJobs: 1, pricedJobs: 0,
    observedSeconds: 7, retrySeconds: 0, fullSeconds: 7, billing: 'unknown',
  },
  text: 'Synthetic report for synthetic/example [2026-11-01T00:00:00Z,2026-12-01T00:00:00Z)\n' +
    'Complete traversal, 1 job, 1/1 timed, 0/1 priced. Observed 7s, retry 0s, full 7s. Billing unknown.\n',
};

const completeFixture = {
  text: 'Synthetic report for synthetic/example [2026-11-01T00:00:00Z,2026-12-01T00:00:00Z)\n' +
    'Complete traversal, 1 job, 1/1 timed, 0/1 priced. Observed 7s, retry 0s, full 7s. Billing unknown.\n',
  json: {
    repository: 'synthetic/example',
    interval: '[2026-11-01T00:00:00Z,2026-12-01T00:00:00Z)',
    traversal: 'complete', observedJobs: 1, timedJobs: 1, pricedJobs: 0,
    observedSeconds: 7, retrySeconds: 0, fullSeconds: 7, billing: 'unknown',
  },
};

function parseNovemberReadback(raw) {
  const parsed = JSON.parse(raw);
  // In this flat fixture, only field names are followed by a colon.
  // Consume whole strings so punctuation inside a value stays inert.
  const names = new Set();
  for (const [, quotedName, colon] of raw.matchAll(/("(?:[^"\\]|\\.)*")\s*(:)?/g)) {
    if (colon) {
      const name = JSON.parse(quotedName);
      if (names.has(name)) throw new Error('duplicate JSON readback field');
      names.add(name);
    }
  }
  return parsed;
}

function syntheticInvocation(t, ticks, fixture = completeFixture, expected = completeExpected) {
  const directory = fs.mkdtempSync(path.join(os.tmpdir(), 'p1-clock-'));
  t.after(() => fs.rmSync(directory, { recursive: true, force: true }));
  const started = ticks[0];
  const textPath = path.join(directory, 'report.txt');
  const jsonPath = path.join(directory, 'report.json');
  fs.writeFileSync(textPath, fixture.text, { flush: true });
  fs.writeFileSync(jsonPath, fixture.rawJson ?? JSON.stringify(fixture.json), { flush: true });
  const written = ticks[1];

  const dirFd = fs.openSync(directory, 'r');
  try {
    fs.fsyncSync(dirFd);
  } finally {
    fs.closeSync(dirFd);
  }
  assert.equal(fs.readFileSync(textPath, 'utf8'), expected.text, 'text readback mismatch');
  const textRead = ticks[2];
  assert.deepEqual(parseNovemberReadback(fs.readFileSync(jsonPath, 'utf8')), expected.json, 'JSON readback mismatch');
  const jsonRead = ticks[3];

  let previous = started;
  for (const tick of [started, written, textRead, jsonRead]) {
    if (!Number.isSafeInteger(tick) || tick < 0 || tick < previous) {
      return { accepted: false };
    }
    previous = tick;
  }
  // Ordered nonnegative safe integers also bound both differences.
  const secondWriteMs = written - started;
  const elapsedMs = jsonRead - started;
  return { elapsedMs, secondWriteMs, accepted: elapsedMs < budgetMs };
}

for (const [name, finalReadMs, expectedMs, accepted] of [
  ['synthetic final readback at 900 seconds fails despite early write pass', 9, 900_000, false],
  ['synthetic final readback one millisecond under passes', 8, 899_999, true],
]) {
  test(name, (t) => {
    const started = 42_000;
    const written = started + 899_990;
    const textRead = written + 1;
    const result = syntheticInvocation(t, [started, written, textRead, textRead + finalReadMs]);
    assert.equal(result.elapsedMs, expectedMs);
    assert.equal(result.secondWriteMs, 899_990);
    assert.equal(result.secondWriteMs < budgetMs, true);
    assert.equal(result.accepted, accepted);
  });
}

test('synthetic equal valid ticks pass with zero elapsed time', (t) => {
  assert.deepEqual(syntheticInvocation(t, Array(4).fill(Number.MAX_SAFE_INTEGER)),
    { elapsedMs: 0, secondWriteMs: 0, accepted: true });
});

for (const [index, checkpoint] of ['start', 'second write', 'text read', 'JSON read'].entries()) {
  test(`synthetic invalid or unsafe tick at ${checkpoint} rejects readback`, (t) => {
    for (const invalid of [-1, 10.5, NaN, Infinity, '10', undefined, Number.MAX_SAFE_INTEGER + 1]) {
      const ticks = [0, 5, 15, 20];
      ticks[index] = invalid;
      assert.deepEqual(syntheticInvocation(t, ticks), { accepted: false }, String(invalid));
    }
  });

  if (index > 0) {
    test(`synthetic clock regression at ${checkpoint} rejects an otherwise fast readback`, (t) => {
      const ticks = [10, 20, 30, 40];
      ticks[index] = ticks[index - 1] - 1;
      assert.deepEqual(syntheticInvocation(t, ticks), { accepted: false });
    });
  }
}

test('synthetic unsafe ticks cannot certify a zero elapsed time', (t) => {
  const unsafe = Number.MAX_SAFE_INTEGER + 1;
  assert.deepEqual(syntheticInvocation(t, Array(4).fill(unsafe)), { accepted: false });
});

function partialNovember() {
  const fixture = {
    text: 'Synthetic report for synthetic/example [2026-11-01T00:00:00Z,2026-12-01T00:00:00Z)\n' +
      'Partial traversal, 4 jobs, 2/4 timed, 0/4 priced. Observed 63s, retry 2s, full unknown. Billing unknown.\n',
    json: {
      repository: 'synthetic/example',
      interval: '[2026-11-01T00:00:00Z,2026-12-01T00:00:00Z)',
      traversal: 'partial', observedJobs: 4, timedJobs: 2, pricedJobs: 0,
      observedSeconds: 63, retrySeconds: 2, fullSeconds: 'unknown', billing: 'unknown',
    },
  };
  const expected = {
    text: 'Synthetic report for synthetic/example [2026-11-01T00:00:00Z,2026-12-01T00:00:00Z)\n' +
      'Partial traversal, 4 jobs, 2/4 timed, 0/4 priced. Observed 63s, retry 2s, full unknown. Billing unknown.\n',
    json: {
      repository: 'synthetic/example',
      interval: '[2026-11-01T00:00:00Z,2026-12-01T00:00:00Z)',
      traversal: 'partial', observedJobs: 4, timedJobs: 2, pricedJobs: 0,
      observedSeconds: 63, retrySeconds: 2, fullSeconds: 'unknown', billing: 'unknown',
    },
  };
  return { fixture, expected };
}

test('duplicate readback fields cannot earn a timing pass', (t) => {
  const ticks = [0, 5, 15, 20];
  const complete = JSON.stringify(completeFixture.json);
  const { fixture, expected } = partialNovember();
  const duplicate = { message: 'duplicate JSON readback field' };
  for (const rawJson of [
    complete.replace('{', '{"observedJobs":9,'),
    complete.replace('}', ',"observedJobs":9}'),
    complete.replace('{', '{"trav\\u0065rsal":"complete",'),
  ]) {
    assert.throws(() => syntheticInvocation(t, ticks, { ...completeFixture, rawJson }), duplicate);
  }
  const partial = JSON.stringify(fixture.json).replace('{', '{"fullSeconds":63,');
  assert.throws(() => syntheticInvocation(t, ticks, { ...fixture, rawJson: partial }, expected), duplicate);

  const reordered = Object.fromEntries(Object.entries(completeFixture.json).reverse());
  assert.deepEqual(syntheticInvocation(t, ticks, { ...completeFixture, rawJson: JSON.stringify(reordered) }),
    { elapsedMs: 20, secondWriteMs: 5, accepted: true });
});

test('fast readback requires matching partial November coverage', (t) => {
  const { fixture, expected } = partialNovember();
  const start = 42_000;
  const ticks = [start, start + 899_990, start + 899_991, start + 899_999];
  assert.deepEqual(syntheticInvocation(t, ticks, fixture, expected),
    { elapsedMs: 899_999, secondWriteMs: 899_990, accepted: true });
  assert.throws(() => syntheticInvocation(t, ticks, {
    ...fixture, text: fixture.text.replace('2/4 timed', '2/5 timed'),
  }, expected), /text readback mismatch/);
  assert.throws(() => syntheticInvocation(t, ticks, {
    ...fixture, json: { ...fixture.json, observedJobs: 5 },
  }, expected), /JSON readback mismatch/);
  assert.deepEqual(syntheticInvocation(t, [...ticks.slice(0, 3), start + 900_000], fixture, expected),
    { elapsedMs: 900_000, secondWriteMs: 899_990, accepted: false });
});
