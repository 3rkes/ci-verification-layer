const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const test = require('node:test');

const budgetMs = 900_000;
const expected = {
  repository: 'synthetic/example',
  interval: '[2026-11-01T00:00:00Z,2026-12-01T00:00:00Z)',
  traversal: 'complete', observedJobs: 1, timedJobs: 1, pricedJobs: 0,
  observedSeconds: 7, retrySeconds: 0, fullSeconds: 7, billing: 'unknown',
};
const expectedText = 'Synthetic report for synthetic/example [2026-11-01T00:00:00Z,2026-12-01T00:00:00Z)\n' +
  'Complete traversal, 1 job, 1/1 timed, 0/1 priced. Observed 7s, retry 0s, full 7s. Billing unknown.\n';

function syntheticInvocation(directory, finalReadMs) {
  let nowMs = 42_000;
  const started = nowMs;
  const textPath = path.join(directory, 'report.txt');
  const jsonPath = path.join(directory, 'report.json');
  fs.writeFileSync(textPath, expectedText, { flush: true });
  fs.writeFileSync(jsonPath, JSON.stringify(expected), { flush: true });
  nowMs += 899_990;
  const secondWriteMs = nowMs - started;

  const dirFd = fs.openSync(directory, 'r');
  try {
    fs.fsyncSync(dirFd);
  } finally {
    fs.closeSync(dirFd);
  }
  assert.equal(fs.readFileSync(textPath, 'utf8'), expectedText);
  nowMs += 1;
  assert.deepEqual(JSON.parse(fs.readFileSync(jsonPath, 'utf8')), expected);
  nowMs += finalReadMs;
  const elapsedMs = nowMs - started;
  return { elapsedMs, secondWriteMs, accepted: elapsedMs < budgetMs };
}

for (const [name, finalReadMs, expectedMs, accepted] of [
  ['synthetic final readback at 900 seconds fails despite early write pass', 9, 900_000, false],
  ['synthetic final readback one millisecond under passes', 8, 899_999, true],
]) {
  test(name, (t) => {
    const directory = fs.mkdtempSync(path.join(os.tmpdir(), 'p1-clock-'));
    t.after(() => fs.rmSync(directory, { recursive: true, force: true }));
    const result = syntheticInvocation(directory, finalReadMs);
    assert.equal(result.elapsedMs, expectedMs);
    assert.equal(result.secondWriteMs, 899_990);
    assert.equal(result.secondWriteMs < budgetMs, true);
    assert.equal(result.accepted, accepted);
  });
}
