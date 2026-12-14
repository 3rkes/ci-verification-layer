import { randomUUID } from 'node:crypto';
import { writeFileSync } from 'node:fs';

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
  const text = emit('text', 147, scenario === 'old-pair' ? old : {});
  let json;
  switch (scenario) {
    case 'complete': json = emit('json', 124); break;
    case 'missing-json': break;
    case 'pending-json': json = { ...text, kind: 'json', status: 'pending' }; break;
    case 'old-json':
    case 'old-pair': json = emit('json', 124, old); break;
    case 'wrong-repository': json = emit('json', 124, { repository: 'synthetic/other' }); break;
    case 'wrong-window': json = emit('json', 124, { untilExclusive: '2026-01-03T00:00:00Z' }); break;
    case 'wrong-kind': json = emit('json', 124, { kind: 'text' }); break;
    case 'before-start': json = emit('json', 99); break;
    default: throw new Error('unknown scenario');
  }
  if (valid(text, 'text') && valid(json, 'json')) {
    result.status = 'synthetic-complete';
    result.syntheticElapsedSeconds = Math.max(text.tick, json.tick) - start;
  }
} catch (error) {
  result.error = error.code ?? error.message;
}
console.log(JSON.stringify(result));
if (result.status === 'incomplete') process.exitCode = 1;
