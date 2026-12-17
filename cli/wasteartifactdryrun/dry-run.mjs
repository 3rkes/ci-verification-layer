import { randomUUID } from 'node:crypto';
import { readFileSync, writeFileSync } from 'node:fs';

const scope = {
  repository: 'synthetic/example',
  fromInclusive: '2026-01-01T00:00:00Z',
  untilExclusive: '2026-01-02T00:00:00Z',
};
const invocation = randomUUID();
const start = 100;
const report = { scope, knownSubtotalMinutes: 7, fullTotalMinutes: null };
const scenario = process.argv[2] ?? 'complete';

function emit(kind, tick, overrides = {}) {
  const receipt = { ...scope, invocation, kind, tick, status: 'written', ...overrides };
  const data = { ...report, receipt };
  const content = kind === 'json' ? JSON.stringify(data) : [
    'Synthetic waste report',
    ...Object.entries(receipt).map(([key, value]) => key + '=' + value),
    'knownSubtotalMinutes=7', 'fullTotalMinutes=unknown',
  ].join('\n');
  writeFileSync('report.' + (kind === 'json' ? 'json' : 'txt'), content + '\n', { flag: 'wx' });
}

function readTextReceipt() {
  const lines = readFileSync('report.txt', 'utf8').trimEnd().split('\n');
  const receipt = Object.fromEntries(lines.slice(1, -2).map(line => line.split('=')));
  receipt.tick = Number(receipt.tick);
  return receipt;
}

function valid(receipt, role) {
  return receipt?.status === 'written' && receipt.kind === role &&
    receipt.invocation === invocation &&
    Object.entries(scope).every(([key, value]) => receipt[key] === value) &&
    Number.isSafeInteger(receipt.tick) && receipt.tick >= start;
}

const result = {
  ...report, invocation, status: 'incomplete', syntheticElapsedSeconds: null,
  real15MinuteCriterion: 'unmeasured/unverified',
};
try {
  const old = { invocation: 'historical' };
  const staleText = scenario === 'old-pair' || scenario === 'old-text';
  emit('text', 147, staleText ? old : {});
  const text = readTextReceipt();
  let json;
  switch (scenario) {
    case 'json-last': emit('json', 163); break;
    case 'equal-ticks': emit('json', 147); break;
    case 'old-text':
    case 'complete': emit('json', 124); break;
    case 'missing-json': break;
    case 'pending-json': json = { ...text, kind: 'json', status: 'pending' }; break;
    case 'old-json':
    case 'old-pair': emit('json', 124, old); break;
    case 'wrong-repository': emit('json', 124, { repository: 'synthetic/other' }); break;
    case 'wrong-window': emit('json', 124, { untilExclusive: '2026-01-03T00:00:00Z' }); break;
    case 'wrong-kind': emit('json', 124, { kind: 'text' }); break;
    case 'before-start': emit('json', 99); break;
    default: throw new Error('unknown scenario');
  }
  if (scenario !== 'missing-json' && scenario !== 'pending-json') {
    json = JSON.parse(readFileSync('report.json', 'utf8')).receipt;
  }
  const textValid = valid(text, 'text');
  const jsonValid = valid(json, 'json');
  if (textValid && jsonValid) {
    result.status = 'synthetic-complete';
    result.syntheticElapsedSeconds = Math.max(text.tick, json.tick) - start;
  }
} catch (error) {
  result.error = error.code ?? error.message;
}
console.log(JSON.stringify(result));
if (result.status === 'incomplete') process.exitCode = 1;
