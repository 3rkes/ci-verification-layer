import test from 'node:test';
import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
import { fileURLToPath } from 'node:url';

function run(...args) {
  return spawnSync(process.execPath, ['--experimental-strip-types',
    fileURLToPath(new URL('./report.ts', import.meta.url)), ...args], { encoding: 'utf8' });
}

const cases = [
  ['complete', '4 / 4', '63 s (partial subtotal)', '2 / 4', 'USD 0.024 (partial subtotal)'],
  ['empty', '0 / 0', '0 s (total)', '0 / 0', 'USD 0.000 (total)'],
  ['partial', '1 / unknown', '61 s (partial subtotal)', '1 / 1', 'USD 0.016 (partial subtotal)'],
  ['unavailable', '0 / unknown', 'unknown', '0 / 0', 'unknown']
];
for (const [name, attempts, runtime, covered, cost] of cases) {
  test(name, () => {
    const result = run(name);
    assert.equal(result.status, 0, result.stderr);
    const lines = result.stdout.split('\n');
    for (const expected of [
      'Observed job attempts / window attempts: ' + attempts,
      'Observed runtime: ' + runtime,
      'Timed / observed attempts: ' + covered,
      'Priced / observed attempts: ' + covered,
      'Estimated runner cost: ' + cost
    ]) assert.ok(lines.includes(expected), expected);
    assert.equal(lines.filter(line => line.startsWith('History —')).length, 1);
  });
}
test('default report and invalid choice', () => {
  assert.equal(run().stdout.match(/^History —/gm)?.length, 4);
  const invalid = run('live');
  assert.equal(invalid.status, 2);
  assert.equal(invalid.stdout, '');
});

import { panel } from './panel.ts';
import { readFileSync } from 'node:fs';
const transcript = JSON.parse(readFileSync(new URL('../../api/history/transcript.json', import.meta.url)));
const [first, other] = transcript.calls.at(-1).result.records;
function complete(records) {
  return panel('complete', records.map((record, index) => ({
    records: [record], state: index === records.length - 1 ? 'complete' : 'more', reason: null
  })));
}

for (const [label, changed] of [
  ['workflow', { ...first, workflow_id: 'another-workflow' }],
  ['start time', { ...first, started_at: '2026-11-01T00:00:10Z' }],
  ['end time', { ...first, ended_at: '2026-11-01T00:01:15Z' }],
  ['known runner', { ...first, runner_category: 'windows' }],
  ['timing', { ...first, ended_at: other.ended_at }],
  ['terminal status', { ...first, status: 'not_run' }]
]) {
  test(label + ' conflict persists in both orders and after replay', () => {
    const forward = complete([first, other, changed, first]);
    assert.equal(forward, complete([changed, other, first, changed]));
    for (const expected of [
      'Conflicting attempts: 1',
      'Observed job attempts / window attempts: 2 / unknown',
      'Observed runtime: 2 s (partial subtotal)',
      'Timed / observed attempts: 1 / 2',
      'Estimated runner cost: unverified (conflicting evidence)',
      'Priced / observed attempts: 1 / 2'
    ]) assert.ok(forward.split('\n').includes(expected), expected);
    assert.doesNotMatch(forward, /USD|\(total\)/);
  });
}
test('identical replay and compatible terminal updates preserve exact evidence', () => {
  const baseline = complete([first, other]);
  assert.match(baseline, /Observed runtime: 63 s \(total\)/);
  assert.match(baseline, /Estimated runner cost: USD 0\.024 \(total\)/);
  assert.equal(complete([first, first, other]), baseline);
  const running = { ...first, ended_at: null, status: 'running' };
  assert.equal(complete([running, first, other]), baseline);
  assert.equal(complete([first, running, other]), baseline);
});

const unknownFirst = { ...first, runner_category: 'unknown' };
test('compatible runner enrichment survives A/B/A and B/A/B replay', () => {
  const baseline = complete([first, other]);
  assert.equal(complete([unknownFirst, other, first, unknownFirst]), baseline);
  assert.equal(complete([first, other, unknownFirst, first]), baseline);
});

const unknownOther = { ...other, runner_category: 'unknown' };

for (const [name, records, priced, cost] of [
  ['both attempts timed but only the 61 s attempt priced', [first, unknownOther], '1 / 2', 'USD 0.016 (partial subtotal)'],
  ['both attempts timed with all pricing unknown', [unknownFirst, unknownOther], '0 / 2', 'unknown']
]) {
  test(name, () => {
    const lines = complete(records).split('\n');
    for (const expected of [
      'Observed job attempts / window attempts: 2 / 2',
      'Observed runtime: 63 s (total)',
      'Timed / observed attempts: 2 / 2',
      'Priced / observed attempts: ' + priced,
      'Estimated runner cost: ' + cost
    ]) assert.ok(lines.includes(expected), expected);
  });
}

test('runner enrichment in either order and identical replay count each attempt once', () => {
  const baseline = complete([first, unknownOther]);
  assert.equal(complete([unknownFirst, unknownOther, first, first]), baseline);
  assert.equal(complete([first, unknownOther, unknownFirst, unknownFirst]), baseline);
});

test('compatible replay counts 61 rated and 2 unrated seconds once without changing rated cost', () => {
  const output = complete([unknownFirst, unknownOther, first, unknownOther, unknownFirst]);
  assert.match(output, /^Observed runtime: 63 s \(total\)$/m);
  assert.match(output, /^Timed attempts excluded from estimate: 1 \(2 s observed\)$/m);
  assert.match(output, /^Estimated runner cost: USD 0\.016 \(partial subtotal\)$/m);
});

test('verified zero unpriced timed work differs from unavailable history', () => {
  for (const name of ['complete', 'empty']) {
    assert.match(run(name).stdout, /^Timed attempts excluded from estimate: 0 \(0 s observed\)$/m);
  }
  assert.match(run('unavailable').stdout, /^Timed attempts excluded from estimate: unknown$/m);
});

test('quarantined and untimed attempts contribute no unpriced work while the warning remains', () => {
  const conflict = { ...unknownFirst, workflow_id: 'another-workflow' };
  const untimed = { ...unknownOther, job_id: 'untimed', ended_at: null };
  const output = complete([unknownFirst, conflict, unknownFirst, unknownOther, untimed]);
  assert.match(output, /^Timed attempts excluded from estimate: 1 \(2 s observed\)$/m);
  assert.match(output, /^Conflicting attempts: 1$/m);
  assert.match(output, /^Estimated runner cost: unverified \(conflicting evidence\)$/m);
});

test('invalid calendar day cannot earn a runner estimate', () => {
  const leap = { ...other, runner_category: 'linux',
    started_at: '2024-02-29T00:00:00Z', ended_at: '2024-02-29T00:01:01Z' };
  const valid = complete([leap]);
  assert.match(valid, /^Observed runtime: 61 s \(total\)$/m);
  assert.match(valid, /^Estimated runner cost: USD 0\.016 \(total\)$/m);

  // Each pair would have positive elapsed time if the impossible day rolled over.
  for (const [started_at, ended_at] of [
    ['2024-02-30T00:00:00Z', '2024-03-01T00:00:05Z'],
    ['2023-02-28T23:59:55Z', '2023-02-29T00:00:00Z'],
    ['2024-04-30T23:59:55Z', '2024-04-31T00:00:00Z']
  ]) {
    assertUntimed({ ...first, started_at, ended_at }, leap);
  }
});

test('zone-free endpoints stay observed but untimed', () => {
  const control = { ...other, runner_category: 'linux',
    started_at: '2024-02-29T00:00:00Z', ended_at: '2024-02-29T00:01:01Z' };
  for (const endpoint of ['2024-02-29', '2024-02-29T00:00:00']) {
    assertUntimed({ ...first, started_at: endpoint, ended_at: '2024-03-01T00:00:00Z' }, control);
    assertUntimed({ ...first, started_at: '2024-02-28T00:00:00Z', ended_at: endpoint }, control);
  }

  const offset = { ...control, started_at: '2024-02-28T19:00:00-05:00',
    ended_at: '2024-02-29T01:01:01+01:00' };
  assert.equal(complete([offset]), complete([control]));
  const zero = complete([{ ...offset, ended_at: control.started_at }]);
  assert.match(zero, /^Observed runtime: 0 s \(total\)$/m);
  assert.match(zero, /^Timed \/ observed attempts: 1 \/ 1$/m);
});

test('submillisecond endpoints cannot certify measured or priced attempts', () => {
  const control = { ...first, job_id: 'sibling' };
  for (const fraction of ['0001', '12300010']) {
    assertUntimed({ ...first, started_at: '2026-11-01T00:00:00.' + fraction + 'Z' }, control);
    assertUntimed({ ...first, ended_at: '2026-11-01T00:01:01.' + fraction + '+00:00' }, control);
  }

  const exact = { ...first, started_at: '2026-10-31T19:00:00.123000-05:00',
    ended_at: '2026-11-01T01:01:01.1230+0100' };
  assert.equal(complete([exact]), complete([control]));
  const zero = complete([{ ...exact, ended_at: '2026-11-01T00:00:00.123Z' }]);
  assert.match(zero, /^Observed runtime: 0 s \(total\)$/m);
  assert.match(zero, /^Timed \/ observed attempts: 1 \/ 1$/m);
  assert.match(zero, /^Priced \/ observed attempts: 1 \/ 1$/m);
  assert.match(zero, /^Estimated runner cost: USD 0\.000 \(total\)$/m);
});

function assertUntimed(invalid, control) {
  const { started_at, ended_at } = invalid;
  for (const [records, count, coverage, runtime, cost, excluded] of [
    [[invalid], '1 / 1', '0 / 1', 'unknown', 'unknown', 'unknown'],
    [[invalid, control], '2 / 2', '1 / 2', '61 s (partial subtotal)', 'USD 0.016 (partial subtotal)', '0 (0 s observed)']
  ]) {
    const lines = complete(records).split('\n');
    for (const expected of [
      'Observed job attempts / window attempts: ' + count,
      'Observed runtime: ' + runtime,
      'Timed / observed attempts: ' + coverage,
      'Observed attempts with unknown duration: 1',
      'Estimated runner cost: ' + cost,
      'Priced / observed attempts: ' + coverage,
      'Timed attempts excluded from estimate: ' + excluded
    ]) assert.ok(lines.includes(expected), started_at + ' to ' + ended_at + ' expected ' + expected);
  }
}

test('no history pages differ from a verified empty page', () => {
  const unavailableRows = [
    'Conflicting attempts: 0',
    'Observed job attempts / window attempts: 0 / unknown',
    'Observed runtime: unknown',
    'Timed / observed attempts: 0 / 0',
    'Observed attempts with unknown duration: 0',
    'Estimated runner cost: unknown',
    'Priced / observed attempts: 0 / 0',
    'Timed attempts excluded from estimate: unknown'
  ];
  assert.deepEqual(panel('weekly', []).split('\n'), [
    'History — weekly (unavailable: no history pages)', ...unavailableRows
  ]);
  assert.deepEqual(panel('weekly', [
    { records: [], state: 'complete', reason: null }
  ]).split('\n'), [
    'History — weekly',
    'Conflicting attempts: 0',
    'Observed job attempts / window attempts: 0 / 0',
    'Observed runtime: 0 s (total)',
    'Timed / observed attempts: 0 / 0',
    'Observed attempts with unknown duration: 0',
    'Estimated runner cost: USD 0.000 (total)',
    'Priced / observed attempts: 0 / 0',
    'Timed attempts excluded from estimate: 0 (0 s observed)'
  ]);
  assert.deepEqual(panel('weekly', [
    { records: [], state: 'unavailable', reason: 'access denied' }
  ]).split('\n'), [
    'History — weekly (access denied)', ...unavailableRows
  ]);
});
