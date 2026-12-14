import assert from 'node:assert/strict';
import { execFileSync } from 'node:child_process';
import { fileURLToPath } from 'node:url';
import test from 'node:test';

const script = fileURLToPath(new URL('./report.js', import.meta.url));
const printed = JSON.parse(execFileSync(process.execPath, [script], { encoding: 'utf8' }));

// Independent, hand-checked oracle for the complete printed report.
const expected = {
  source: 'synthetic',
  observed: {
    jobWallSeconds: 90, testWorkSeconds: 120, retryWallSeconds: 30, billedMinutes: 'unknown',
  },
  workOnlyModel: {
    testWorkSeconds: 60, testWorkReductionSeconds: 60, jobWallSeconds: 'unknown',
  },
  fixedScheduleModel: { jobWallSeconds: 90 },
};
const checkReport = output => assert.deepStrictEqual(output, expected);

test('printed report matches the hand-checked parallel and retry example', () => {
  checkReport(printed);
});

for (const [label, section, field, value] of [
  ['unsupported savings', 'workOnlyModel', 'savings', 60],
  ['realized savings', 'observed', 'realizedSavings', 60],
  ['zero billing', 'observed', 'billedMinutes', 0],
  ['wall time inferred from test seconds', 'workOnlyModel', 'jobWallSeconds', 30],
  ['shortened fixed schedule', 'fixedScheduleModel', 'jobWallSeconds', 30],
  ['retry counted as modeled reduction', 'workOnlyModel', 'testWorkReductionSeconds', 90],
]) {
  test('rejects ' + label, () => {
    const candidate = structuredClone(printed);
    candidate[section][field] = value;
    assert.throws(() => checkReport(candidate), assert.AssertionError);
  });
}
