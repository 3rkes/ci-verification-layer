const { test } = require('node:test');
const { spawnSync } = require('node:child_process');
const assert = require('node:assert/strict');
const { check } = require('./guard.cjs');

const mixed = [
  { ms: 750, attempt: 'retry' },
  { ms: 2500, attempt: 'first' },
  { ms: 1250, attempt: null }
];

test('synthetic mixed attribution accepts null exact and 750 ms lower bound', () => {
  check(mixed, { exact_ms: null, lower_ms: 750 });
});

test('synthetic mixed attribution rejects invented exact values and incorrect bounds', () => {
  for (const exact_ms of [750, 0, 'null', undefined]) {
    assert.throws(() => check(mixed, { exact_ms, lower_ms: 750 }), /exact observed retry subtotal/);
  }
  for (const lower_ms of [0, 2000, 3250]) {
    assert.throws(() => check(mixed, { exact_ms: null, lower_ms }), /known retry lower bound/);
  }
});

test('synthetic verified first attempts accept observed zero and reject null', () => {
  const first = mixed.map(({ ms }) => ({ ms, attempt: 'first' }));
  check(first, { exact_ms: 0, lower_ms: 0 });
  assert.throws(() => check(first, { exact_ms: null, lower_ms: 0 }), /exact observed retry subtotal/);
});

const verified = [
  { ms: 300, attempt: 'retry' },
  { ms: 900, attempt: 'first' },
  { ms: 125, attempt: 'retry' }
];

test('unattributed 0 ms preserves exact 425 ms and lower bound in either order', () => {
  const rows = [...verified, { ms: 0, attempt: null }];
  for (const order of [rows, rows.toReversed()]) {
    check(order, { exact_ms: 425, lower_ms: 425 });
    assert.throws(() => check(order, { exact_ms: null, lower_ms: 425 }), /exact observed retry subtotal/);
    assert.throws(() => check(order, { exact_ms: 425, lower_ms: 300 }), /known retry lower bound/);
  }
});

test('unattributed 1 ms preserves the 425 ms lower bound but rules out exactness in either order', () => {
  const rows = [...verified, { ms: 1, attempt: null }];
  for (const order of [rows, rows.toReversed()]) {
    check(order, { exact_ms: null, lower_ms: 425 });
    // Assigning the millisecond to a first attempt or a retry gives two possible totals.
    for (const exact_ms of [425, 426]) {
      assert.throws(() => check(order, { exact_ms, lower_ms: 425 }), /exact observed retry subtotal/);
    }
    assert.throws(() => check(order, { exact_ms: null, lower_ms: 426 }), /known retry lower bound/);
  }
});

const limit = 2n ** 53n - 1n;
const largeRetry = { ms: Number(limit - 2n), attempt: 'retry' };
const unknown = { ms: 1, attempt: null };

test('synthetic retry sum at the safe limit excludes a large first attempt even with unknown attribution', () => {
  const rows = [
    largeRetry,
    { ms: Number(limit), attempt: 'first' },
    { ms: 2, attempt: 'retry' }
  ];
  const total = BigInt(largeRetry.ms) + 2n;
  assert.equal(total, limit);
  const lower_ms = Number(total);
  check(rows, { exact_ms: lower_ms, lower_ms });
  check([...rows, unknown], { exact_ms: null, lower_ms });
});

for (const extra of [1n, 2n]) {
  test(`synthetic retry sum ${extra} ms above the safe limit rejects numeric reports even with unknown attribution`, () => {
    const smallRetry = { ms: Number(2n + extra), attempt: 'retry' };
    const rows = [largeRetry, smallRetry];
    for (const row of rows) assert.ok(Number.isSafeInteger(row.ms));
    const total = BigInt(largeRetry.ms) + BigInt(smallRetry.ms);
    assert.equal(total, limit + extra);
    // Both unsafe totals convert to the same Number, rounding the second down.
    const lower_ms = Number(total);
    assert.throws(() => check(rows, { exact_ms: lower_ms, lower_ms }), assert.AssertionError);
    assert.throws(() => check([unknown, ...rows], { exact_ms: null, lower_ms }), assert.AssertionError);
  });
}

function runGuard(ms, lower = '0', exact = '0', attempt = null) {
  // Keep numeric tokens verbatim through stdin, including fractions below Number precision.
  const input = `{"rows":[{"ms":${ms},"attempt":${JSON.stringify(attempt)}}],
    "report":{"lower_ms":${lower},"exact_ms":${exact}}}`;
  return runRaw(input);
}

function runRaw(input) {
  const result = spawnSync(process.execPath, [require.resolve('./guard.cjs')], { input, encoding: 'utf8' });
  assert.ifError(result.error);
  return result;
}

test('retry input requires valid UTF8', () => {
  for (const { attempt, ms } of mixed) {
    const lower_ms = attempt === 'retry' ? ms : 0;
    const report = { lower_ms, exact_ms: attempt === null ? null : lower_ms };
    const rows = [{ attempt, ms, note: 'fixture:MARK' }];
    const [prefix, suffix] = JSON.stringify({ rows, report }).split('MARK');
    const run = value => runRaw(Buffer.concat([
      Buffer.from(prefix), Buffer.from(value), Buffer.from(suffix)
    ]));

    const valid = run('café 東京 🌐 �');
    assert.equal(valid.status, 0, valid.stderr);
    assert.equal(valid.stdout, '');
    assert.equal(valid.stderr, '');
    for (const bytes of [[0x80], [0xe2, 0x82], [0xf0, 0x9f, 0x8c]]) {
      const result = run(bytes);
      assert.equal(result.status, 1);
      assert.equal(result.stdout, '');
      assert.equal(result.stderr, 'retry input requires valid UTF-8\n');
    }
  }
});

test('stdin rejects unknown attribution underflow that would certify exact zero', () => {
  assert.equal(runGuard('1e-400').status, 1);
});

test('stdin rejects fractions rounding to integers in rows and report totals', () => {
  const fraction = '1.0000000000000001';
  assert.equal(runGuard(fraction, '0', 'null').status, 1);
  assert.equal(runGuard('1', fraction, '1', 'retry').status, 1);
  assert.equal(runGuard('1', '1', fraction, 'retry').status, 1);
});

test('stdin preserves true zero and positive unknown integer equivalents', () => {
  for (const zero of ['0', '0.00e-400']) assert.equal(runGuard(zero).status, 0);
  for (const positive of ['1', '1.0', '10e-1', '0.01E+2']) {
    assert.equal(runGuard(positive, '0', 'null').status, 0);
  }
});

test('stdin accepts the safe integer limit and rejects the next integer', () => {
  assert.equal(runGuard(`${limit}.0`, limit, limit, 'retry').status, 0);
  assert.equal(runGuard(limit + 1n, '0', 'null').status, 1);
});

test('duplicate retry fields cannot certify exact zero', () => {
  const first = '{"ms":1,"attempt":"first"}';
  const uncertain = '{"ms":1,"attempt":null}';
  const report = '"report":{"lower_ms":0,"exact_ms":0}';
  const cases = [
    ['attempt', 'null', '"first"', fields => `{"rows":[{"ms":1,${fields}}],${report}}`],
    ['ms', '1', '0', fields => `{"rows":[{"attempt":null,${fields}}],${report}}`],
    ['exact_ms', 'null', '0', fields => `{"rows":[${first}],"report":{"lower_ms":0,${fields}}}`],
    ['rows', `[${uncertain}]`, `[${first}]`, fields => `{${fields},${report}}`]
  ];
  for (const [key, a, b, wrap] of cases) {
    const escaped = '\\u' + key.charCodeAt(0).toString(16).padStart(4, '0') + key.slice(1);
    for (const second of [key, escaped]) {
      for (const [left, right] of [[a, b], [b, a], [b, b]]) {
        const input = wrap(`"${key}":${left}, "${second}" : ${right}`);
        const result = runRaw(input);
        assert.equal(result.status, 1, input);
        assert.equal(result.stdout, '');
        assert.equal(result.stderr, 'duplicate JSON key\n', input);
      }
    }
  }
  assert.equal(runRaw(`{"rows":[${first},${first}],${report}}`).status, 0);
  assert.equal(runRaw(`{"rows":[${first},${uncertain}],"report":{"lower_ms":0,"exact_ms":null}}`).status, 0);
});

test('retry CLI failures never echo synthetic evidence', () => {
  const marker = 'SYNTHETIC_RETRY_MARKER';
  const report = { lower_ms: 750, exact_ms: null };
  const cases = [
    ['{"rows":' + marker, 'invalid retry input'],
    [JSON.stringify({ rows: [{ ms: 1, attempt: marker }], report }), 'invalid retry rows'],
    [JSON.stringify({ rows: mixed, report: marker }), 'invalid retry report'],
    [JSON.stringify({ rows: mixed, report: { ...report, lower_ms: marker } }), 'known retry lower bound'],
    [JSON.stringify({ rows: mixed, report: { ...report, exact_ms: marker } }), 'exact observed retry subtotal']
  ];
  for (const [input, diagnostic] of cases) {
    const result = runRaw(input);
    assert.equal(result.status, 1);
    assert.equal(result.stdout, '');
    assert.equal(result.stderr, diagnostic + '\n');
  }

  const valid = runRaw(JSON.stringify({ rows: mixed, report }));
  assert.equal(valid.status, 0);
  assert.equal(valid.stdout, '');
  assert.equal(valid.stderr, '');
});
