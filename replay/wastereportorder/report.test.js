import assert from 'node:assert/strict';
import { execFileSync } from 'node:child_process';
import test from 'node:test';
import { fileURLToPath } from 'node:url';

function readReport() {
  const entry = fileURLToPath(new URL('./report.js', import.meta.url));
  return JSON.parse(execFileSync(process.execPath, [entry], { encoding: 'utf8' }));
}

function checkReport(report) {
  assert.deepStrictEqual(report, {
    measured: [
      { group: 'Birch', seconds: 21 },
      { group: 'Quartz', seconds: 8 },
      { group: 'Amber', seconds: 8 },
      { group: 'Cedar', seconds: 0 }
    ],
    unknown: [{ group: 'Willow', seconds: null }]
  });
}

test('waste report ranks measured time with stable ties and keeps unknown separate', () => {
  checkReport(readReport());
});

test('waste report rejects zero substituted for unknown with all rows in place', () => {
  const report = readReport();
  checkReport(report);
  report.unknown[0].seconds = 0;
  assert.throws(() => checkReport(report), assert.AssertionError);
});
