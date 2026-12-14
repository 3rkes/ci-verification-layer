import assert from 'node:assert/strict';
import test from 'node:test';

const jsonReport = `{
  "repository": "fixture/orchard",
  "startInclusive": "2026-04-01T00:00:00Z",
  "endExclusive": "2026-05-01T00:00:00Z",
  "status": "partial",
  "reason": "1 of 3 jobs has no end time",
  "observedSeconds": 125,
  "actualCost": "unavailable",
  "unrelatedTestTime": "unavailable",
  "agentAuthoredShare": "unavailable",
  "flakyTime": "unavailable",
  "estimatedSavings": "unavailable"
}`;

const textReport = `Repository: fixture/orchard
UTC window: [2026-04-01T00:00:00Z, 2026-05-01T00:00:00Z)
Coverage: partial (1 of 3 jobs has no end time)
Observed duration: 125 seconds
Actual cost: unavailable
Unrelated-test time: unavailable
Agent-authored share: unavailable
Flaky time: unavailable
Estimated savings: unavailable`;

const signals = [
  ['actualCost', 'Actual cost'],
  ['unrelatedTestTime', 'Unrelated-test time'],
  ['agentAuthoredShare', 'Agent-authored share'],
  ['flakyTime', 'Flaky time'],
  ['estimatedSavings', 'Estimated savings'],
];

function checkJson(raw) {
  const r = JSON.parse(raw);
  assert.equal(r.repository, 'fixture/orchard');
  assert.equal(r.startInclusive, '2026-04-01T00:00:00Z');
  assert.equal(r.endExclusive, '2026-05-01T00:00:00Z');
  assert.equal(r.status, 'partial');
  assert.equal(r.reason, '1 of 3 jobs has no end time');
  assert.ok(Number.isSafeInteger(r.observedSeconds));
  assert.equal(r.observedSeconds, 61 + 64);
  for (const [key] of signals) assert.ok(r[key] === 'unavailable', key);
}

function checkText(raw) {
  const lines = raw.split('\n');
  for (const line of [
    'Repository: fixture/orchard',
    'UTC window: [2026-04-01T00:00:00Z, 2026-05-01T00:00:00Z)',
    'Coverage: partial (1 of 3 jobs has no end time)',
    `Observed duration: ${61 + 64} seconds`,
  ]) assert.ok(lines.includes(line), line);
  for (const [, label] of signals) {
    assert.ok(lines.includes(`${label}: unavailable`), label);
  }
}

test('JSON independently identifies scope, partial duration and unavailable signals', () => checkJson(jsonReport));
test('Text independently identifies scope, partial duration and unavailable signals', () => checkText(textReport));

test('Same-total JSON fails for each suppressed unavailable signal', () => {
  for (const [key] of signals) {
    const report = JSON.parse(jsonReport);
    delete report[key];
    assert.throws(() => checkJson(JSON.stringify(report)), { message: key });
  }
  const summary = JSON.parse(jsonReport);
  for (const [key] of signals) delete summary[key];
  assert.throws(() => checkJson(JSON.stringify(summary)), { message: 'actualCost' });
});

test('Same-total text fails for each suppressed unavailable signal', () => {
  for (const [, label] of signals) {
    const report = textReport.split('\n').filter(line => !line.startsWith(label + ':')).join('\n');
    assert.throws(() => checkText(report), { message: label });
  }
  const summary = textReport.split('\n').slice(0, 4).join('\n');
  assert.throws(() => checkText(summary), { message: 'Actual cost' });
});
