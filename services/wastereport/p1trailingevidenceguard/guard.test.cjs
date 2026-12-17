const { test } = require('node:test');
const assert = require('node:assert/strict');
const { spawnSync } = require('node:child_process');

const specimen = '{"observed":0} \t\r\n';
const multilingual = Buffer.from(' \t{\r\n  "text": "café 東京 🌍\\n\\u0041"\r\n} \t\r\n');
const malformed = Buffer.concat([
  Buffer.from('{"text":"'),
  Buffer.from([0xc3, 0x28]),
  Buffer.from('"}'),
]);

function checkFraming(input, status) {
  const result = spawnSync(process.execPath, [require.resolve('./guard.cjs')], { input });
  assert.equal(result.status, status);
  assert.deepEqual(result.stdout, status === 0 ? input : Buffer.alloc(0));
  assert.deepEqual(result.stderr, Buffer.alloc(0));
}

for (const [name, input, status] of [
  ['synthetic object with JSON whitespace', Buffer.from(specimen), 0],
  ['synthetic trailing second value', Buffer.from(specimen + 'false'), 1],
  ['synthetic standalone trailing comma', Buffer.from(specimen + ','), 1],
  ['preserves multilingual text, escapes and whitespace byte for byte', multilingual, 0],
  ['rejects malformed UTF-8 inside a JSON string', malformed, 1],
  ['rejects top-level null', Buffer.from('null'), 1],
  ['rejects a top-level array', Buffer.from('[]'), 1],
  ['rejects a top-level string', Buffer.from('"text"'), 1],
  ['rejects a top-level number', Buffer.from('42'), 1],
  ['rejects a top-level boolean', Buffer.from('true'), 1],
]) {
  test(name, () => {
    checkFraming(input, status);
  });
}

test('framing requires paired Unicode escapes', () => {
  for (const source of [
    String.raw`{"\uD800":0}`,
    String.raw`{"\uDC00":0}`,
    String.raw`{"text":"\udfff"}`,
    String.raw`{"text":"\ud800","text":"later"}`,
    String.raw`{"text":"\uDC00\uD800"}`,
    String.raw`{"items":[[{"\uDBFF":1}]]}`,
    String.raw`{"items":[["\uD800x\uDC00"]]}`,
  ]) {
    checkFraming(Buffer.from(source), 1);
  }
  checkFraming(Buffer.from(String.raw` {"\uD83C\udf0d":[["東京","\ud800\uDC00"]]} `), 0);
  checkFraming(Buffer.from(String.raw`{"\\uD800":"\\uDC00"}`), 0);
  checkFraming(multilingual, 0);
});
