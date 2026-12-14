import test from 'node:test';
import assert from 'node:assert/strict';
import { execFileSync } from 'node:child_process';

for (const scenario of ['verified', 'unknown', 'unverified']) {
  test(`${scenario} denominator in text and JSON`, () => {
    const render = format => execFileSync(process.execPath, ['cue.js', scenario, format],
      { cwd: new URL('.', import.meta.url), encoding: 'utf8' });
    const investigation = 'Compare the triggers for index-check on the fictional Alder change.';
    const limit = 'Matching job names alone cannot establish that the work was redundant or safe to skip.';
    const report = { investigation, evidence: ['ash', 'elm'], limit, denominator: scenario };
    const lines = [investigation, 'Fixture job records: ash, elm', 'Denominator: ' + scenario];
    if (scenario === 'verified') {
      report.observation = { matchingExecutions: 2, totalJobExecutions: 3 };
      lines.push('index-check accounted for 2 of 3 job executions on this change.');
    }
    assert.deepEqual(JSON.parse(render('json')), report);
    assert.equal(render('text'), [...lines, limit, ''].join('\n'));
  });
}
