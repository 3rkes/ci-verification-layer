// Acceptance oracle for synthetic, fully measured rows. Units are milliseconds.
const assert = require('node:assert/strict');
const fs = require('node:fs');

function check(rows, report) {
  assert.ok(Array.isArray(rows) && rows.length > 0);
  let lower = 0;
  let uncertain = false;
  for (const { ms, attempt } of rows) {
    assert.ok(Number.isSafeInteger(ms) && ms >= 0);
    assert.ok(['first', 'retry', null].includes(attempt));
    if (attempt === 'retry') lower += ms;
    if (attempt === null && ms > 0) uncertain = true;
  }
  assert.ok(Number.isSafeInteger(lower));
  assert.strictEqual(report.lower_ms, lower, 'known retry lower bound');
  assert.strictEqual(report.exact_ms, uncertain ? null : lower, 'exact observed retry subtotal');
}

if (require.main === module) {
  const { rows, report } = JSON.parse(fs.readFileSync(0, 'utf8'));
  check(rows, report);
}
module.exports = { check };
