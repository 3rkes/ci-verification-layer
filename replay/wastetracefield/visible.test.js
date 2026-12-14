// Synthetic native report, JSON export and accompanying trace for one window.
// From the repository root: node --test replay/wastetracefield/visible.test.js
// For Shadow discovery: bash .github/scripts/run-area-tests.sh services/shadow services/safetynet replay
// Only the report varies. One first attempt completed, hence verified retry seconds = 0.
// Neither completeness nor elapsed time here establishes real collection or timing acceptance.
import assert from 'node:assert/strict';
import test from 'node:test';

const sidecar = Object.freeze({
  repository: 'fixture-a', from: '2026-11-01', until: '2026-12-01',
  run: 'fixture-run', attempt: 1, observedSeconds: 7, retrySeconds: 0,
});
const nativeExport = '{"repository":"fixture-a","from":"2026-11-01","until":"2026-12-01","retrySeconds":0}';
const scope = 'Repository fixture-a | UTC [2026-11-01, 2026-12-01)';
const retry = 'Observed retry seconds: 0';

function review({ report, json }) {
  const lines = report.split('\n');
  const exported = JSON.parse(json);
  const exportComplete = exported.repository === 'fixture-a' &&
    exported.from === '2026-11-01' && exported.until === '2026-12-01' &&
    exported.retrySeconds === 0;
  const scopeVisible = lines.includes(scope);
  const retryVisible = lines.includes(retry);
  return {
    status: scopeVisible && retryVisible && exportComplete ? 'complete' : 'incomplete',
    scopeVisible,
    reportRetrySeconds: retryVisible ? 0 : null,
  };
}

const cases = [
  ['native fields expose scope and verified zero retry seconds', [scope, retry],
    {status: 'complete', scopeVisible: true, reportRetrySeconds: 0}],
  ['native scope omission leaves evidence incomplete', [retry],
    {status: 'incomplete', scopeVisible: false, reportRetrySeconds: 0}],
  ['native retry omission leaves retry seconds unknown', [scope],
    {status: 'incomplete', scopeVisible: true, reportRetrySeconds: null}],
];

for (const [name, lines, expected] of cases) {
  test(name, () => {
    const vector = {sidecar, json: nativeExport, report: lines.join('\n')};
    assert.deepEqual(review(vector), expected);
  });
}
