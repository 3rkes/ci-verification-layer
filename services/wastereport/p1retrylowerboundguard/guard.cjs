// Acceptance oracle for synthetic, fully measured rows. Units are milliseconds.
const assert = require('node:assert/strict');
const fs = require('node:fs');
const { isUtf8 } = require('node:buffer');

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

function validateMilliseconds(key, value, context) {
  if (typeof value !== 'number' || !['ms', 'lower_ms', 'exact_ms'].includes(key)) return value;
  // JSON.parse may round a fraction to a safe integer. Check the original
  // decimal digits, without expanding powers of ten or rounding the mantissa.
  const [mantissa, exponent = '0'] = context.source.split(/[eE]/);
  const [whole, fraction = ''] = mantissa.split('.');
  const digits = whole + fraction;
  if (/[1-9]/.test(digits)) {
    let trailingZeros = 0;
    while (digits.at(-1 - trailingZeros) === '0') trailingZeros++;
    assert.ok(Number(exponent) >= fraction.length - trailingZeros, 'expected integer milliseconds');
  }
  return value;
}

function hasDuplicateKeys(input) {
  // A reviver only sees the last value. Consume whole strings so braces and
  // escaped quotes in values cannot change the scope of an object key.
  const scopes = [];
  for (const [token, key] of input.matchAll(/[{}]|("(?:[^"\\]|\\[\s\S])*")\s*:?/g)) {
    if (token === '{') scopes.push(new Set());
    else if (token === '}') scopes.pop();
    else if (token.endsWith(':')) {
      const keys = scopes.at(-1);
      const name = JSON.parse(key);
      if (keys.has(name)) return true;
      keys.add(name);
    }
  }
  return false;
}

function run() {
  let diagnostic = 'invalid retry input';
  try {
    const bytes = fs.readFileSync(0);
    if (!isUtf8(bytes)) return 'retry input requires valid UTF-8';
    const input = bytes.toString('utf8');
    if (hasDuplicateKeys(input)) return 'duplicate JSON key';
    const { rows, report } = JSON.parse(input, validateMilliseconds);
    if (!report || typeof report !== 'object' || Array.isArray(report)) return 'invalid retry report';
    diagnostic = 'invalid retry rows';
    check(rows, report);
  } catch (error) {
    // Assertion messages may contain a diff. Only emit the fixed category.
    if (error instanceof assert.AssertionError && error.operator === 'strictEqual') {
      for (const category of ['known retry lower bound', 'exact observed retry subtotal']) {
        if (error.message.startsWith(category)) return category;
      }
    }
    return diagnostic;
  }
}

if (require.main === module) {
  const diagnostic = run();
  if (diagnostic) {
    console.error(diagnostic);
    process.exitCode = 1;
  }
}
module.exports = { check };
