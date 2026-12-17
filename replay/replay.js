import { readFileSync } from 'node:fs';
import { pathToFileURL } from 'node:url';

// Only fixed validation categories may reach stderr.
class EvidenceError extends Error {}

function requireEvidence(condition, message) {
  if (!condition) throw new EvidenceError(message);
}

function rows(value, name) {
  requireEvidence(Array.isArray(value) && value.length > 0, 'missing or empty ' + name);
  return value;
}

function id(value, name) {
  requireEvidence(typeof value === 'string' && value.trim() !== '', 'missing ' + name);
  return value;
}

function insert(map, key, value) {
  requireEvidence(!map.has(key), 'duplicate entry');
  map.set(key, value);
}

function decisions(entries, suite) {
  const byTest = new Map();
  for (const entry of rows(entries, 'decisions')) {
    requireEvidence(suite.has(entry.test_id), 'unknown decision test');
    requireEvidence(['run', 'skip'].includes(entry.action), 'invalid decision');
    if (entry.action === 'skip') id(entry.reason, 'skip reason');
    insert(byTest, entry.test_id, entry);
  }
  requireEvidence(byTest.size === suite.size, 'incomplete selection decisions');
  return byTest;
}

function fullRun(record) {
  requireEvidence(record.complete === true, 'incomplete full run');
  const suite = new Set();
  for (const test of rows(record.suite, 'suite inventory')) {
    id(test, 'suite test');
    requireEvidence(!suite.has(test), 'duplicate suite test');
    suite.add(test);
  }
  const observations = new Map();
  const observed = new Set();
  for (const result of rows(record.results, 'full-run observations')) {
    requireEvidence(suite.has(result.test_id), 'unknown result test');
    requireEvidence(['failed', 'passed', 'skipped'].includes(result.outcome), 'invalid outcome');
    requireEvidence(typeof result.flaky === 'boolean', 'missing flaky flag');
    requireEvidence(Number.isSafeInteger(result.duration_ms) && result.duration_ms >= 0,
      'invalid duration_ms');
    insert(observations, id(result.observation_id, 'observation ID'), result);
    observed.add(result.test_id);
  }
  requireEvidence(observed.size === suite.size, 'incomplete suite results');
  return { suite, observations };
}

function summary() {
  return { skipped_tests: 0, skips: [], misses: [], estimated_saved_ms: 0 };
}

function evaluate(side, context, choices, observations) {
  const missed = new Set();
  for (const decision of choices.values()) {
    if (decision.action === 'skip') {
      side.skips.push({ ...context, test_id: decision.test_id, reason: decision.reason });
      side.skipped_tests++;
    }
  }
  for (const [observation_id, result] of observations) {
    if (choices.get(result.test_id).action === 'run') continue;
    side.estimated_saved_ms += result.duration_ms;
    requireEvidence(Number.isSafeInteger(side.estimated_saved_ms), 'duration total overflow');
    if (result.outcome === 'failed') {
      side.misses.push({ ...context, observation_id, test_id: result.test_id, flaky: result.flaky });
      missed.add(observation_id);
    }
  }
  return missed;
}

export function replay(history) {
  requireEvidence(history.version === 1, 'unsupported history version');
  const report = { before: summary(), after: summary(), new_misses: [] };
  const runs = new Map();
  for (const record of rows(history.runs, 'history')) {
    const context = { pr: id(record.pr, 'PR'), run_id: id(record.run_id, 'run ID') };
    insert(runs, JSON.stringify([context.pr, context.run_id]), true);
    const { suite, observations } = fullRun(record);
    const baseline = evaluate(report.before, context, decisions(record.before, suite), observations);
    const first = report.after.misses.length;
    evaluate(report.after, context, decisions(record.after, suite), observations);
    for (const miss of report.after.misses.slice(first)) {
      if (!baseline.has(miss.observation_id)) report.new_misses.push(miss);
    }
  }
  for (const side of [report.before, report.after]) {
    side.estimated_minutes_saved = side.estimated_saved_ms / 60000;
    side.miss_count = side.misses.length;
  }
  return report;
}

// JSON.parse can round a fraction to an integer, including underflow to zero.
// After shifting the decimal point, only zeros may remain to its right.
function integralMilliseconds(raw) {
  const [mantissa, exponent = '0'] = raw.split(/[eE]/);
  const [whole, fraction = ''] = mantissa.split('.');
  const digits = whole + fraction;
  const places = fraction.length - Number(exponent);
  return places <= 0 || !/[1-9]/.test(digits.slice(-places));
}

// JSON.parse validates the grammar but silently overwrites duplicate object fields.
function readHistory(path) {
  const bytes = readFileSync(path);
  let source;
  try {
    source = new TextDecoder('utf-8', { fatal: true, ignoreBOM: true }).decode(bytes);
  } catch {
    throw new EvidenceError('invalid UTF-8');
  }
  const history = JSON.parse(source);
  const objects = [];
  const number = /\s*(-?\d+(?:\.\d+)?(?:[eE][+-]?\d+)?)/y;
  for (const match of source.matchAll(/"(?:\\.|[^"\\])*"\s*:?|[{}]/gs)) {
    const token = match[0];
    if (token === '{') objects.push(new Set());
    else if (token === '}') objects.pop();
    else if (token.endsWith(':')) {
      const key = JSON.parse(token.slice(0, -1));
      const fields = objects.at(-1);
      requireEvidence(!fields.has(key), 'duplicate field');
      fields.add(key);
      if (key === 'duration_ms') {
        number.lastIndex = match.index + token.length;
        const value = number.exec(source);
        if (value) requireEvidence(integralMilliseconds(value[1]), 'invalid duration_ms');
      }
    }
  }
  return history;
}

if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href) {
  try {
    requireEvidence(process.argv.length === 3, 'usage: node replay.js HISTORY.json');
    const report = replay(readHistory(process.argv[2]));
    console.log(JSON.stringify(report, null, 2));
    if (report.new_misses.length) {
      console.error('Replay failed: ' + report.new_misses.length + ' new miss observation(s)');
      process.exitCode = 1;
    }
  } catch (error) {
    const category = error instanceof EvidenceError ? error.message : 'cannot read or parse history';
    console.error('Invalid replay evidence: ' + category);
    process.exitCode = 2;
  }
}
