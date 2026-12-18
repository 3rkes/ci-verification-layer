'use strict';

const assert = require('node:assert/strict');
const { Buffer } = require('node:buffer');
const { test } = require('node:test');
const { encodeFrame } = require('./index.cjs');

test('singleRecordBytes', () => {
  assert.deepEqual(encodeFrame([]), Buffer.from('{"version":1,"sections":[]}\n', 'utf8'));

  const sections = [
    { id: 'z', text: '  snow 雪\r\n"quoted"\\path\n' },
    { id: 'a', text: '\t🌙  ' }
  ];
  const expected = Buffer.from(
    String.raw`{"version":1,"sections":[{"id":"z","text":"  snow 雪\r\n\"quoted\"\\path\n"},{"id":"a","text":"\t🌙  "}]}` + '\n',
    'utf8'
  );
  const bytes = encodeFrame(sections);
  assert.ok(Buffer.isBuffer(bytes));
  assert.deepEqual(bytes, expected);
  assert.deepEqual(JSON.parse(bytes.toString('utf8')), { version: 1, sections });

  const reordered = sections.map(({ id, text }) => ({ text, sentinel: 'omit-me', id }));
  assert.deepEqual(encodeFrame(reordered), expected);
  assert.deepEqual(encodeFrame([{ id: ' ', text: '' }]),
    Buffer.from('{"version":1,"sections":[{"id":" ","text":""}]}\n', 'utf8'));

  for (const invalid of [
    [...sections, { id: 'z', text: 'late duplicate' }],
    [...sections, { id: 'b', text: 42 }],
    [...sections, { id: 'b', text: null }],
    [...sections, { id: 'b' }],
    [...sections, { id: '', text: 'empty id' }],
    [...sections, { id: 1, text: 'numeric id' }],
    [...sections, { text: 'missing id' }],
    [...sections, null],
    Array(1),
    null,
    {}
  ]) {
    let result;
    assert.throws(() => {
      result = encodeFrame(invalid);
    }, { name: 'Error', message: 'INVALID_FRAME' });
    assert.equal(result, undefined);
  }
  assert.deepEqual(encodeFrame(sections), expected);
});
