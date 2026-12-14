import assert from 'node:assert/strict';
import { test } from 'node:test';

const lower = '2024-02-01T00:00:00.000000001Z';
const upper = '2024-03-02T00:00:00.000000001Z';
const utcShape = /^(\d{4})-(\d{2})-(\d{2})T(\d{2}):(\d{2}):(\d{2})(?:\.(\d{1,9}))?Z$/u;

function parseInstant(match) {
  const [, year, month, day, hour, minute, second, fraction = ''] = match;
  const leap = year % 4 === 0 && (year % 100 !== 0 || year % 400 === 0);
  const monthLengths = [31, leap ? 29 : 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31];
  if (month < 1 || month > 12 || day < 1 || day > monthLengths[month - 1]
      || hour > 23 || minute > 59 || second > 59) {
    throw new RangeError('Invalid UTC calendar or clock field');
  }
  return `${year}-${month}-${day}T${hour}:${minute}:${second}.${fraction.padEnd(9, '0')}Z`;
}

function instantKey(input, parse = parseInstant) {
  const match = typeof input === 'string' && utcShape.exec(input);
  if (!match || match[0] !== input) throw new SyntaxError('Invalid UTC shape or precision');
  return parse(match);
}

function insideWindow(input, parse) {
  const key = instantKey(input, parse);
  return lower <= key && key < upper;
}

for (const [name, input, expected] of [
  ['one ns below lower', '2024-02-01T00:00:00.000000000Z', false],
  ['exact lower', '2024-02-01T00:00:00.000000001Z', true],
  ['one ns below upper', '2024-03-02T00:00:00.000000000Z', true],
  ['exact upper', '2024-03-02T00:00:00.000000001Z', false],
]) {
  test(name, () => {
    const parse = test.mock.fn(parseInstant);
    assert.equal(insideWindow(input, parse), expected);
    assert.equal(parse.mock.callCount(), 1);
  });
}

for (const input of ['2024-03-02T00:00:00.0000000009Z', '2024-02-01T00:00:00.0000000010Z']) {
  test(`reject excess precision before parsing ${input}`, () => {
    const parse = test.mock.fn(parseInstant);
    assert.throws(() => insideWindow(input, parse), SyntaxError);
    assert.equal(parse.mock.callCount(), 0);
  });
}

test('canonical keys preserve adjacent nanoseconds across a whole second', () => {
  assert.equal(instantKey('2024-02-29T23:59:59.999999999Z'), '2024-02-29T23:59:59.999999999Z');
  assert.equal(instantKey('2024-03-01T00:00:00Z'), '2024-03-01T00:00:00.000000000Z');
  assert.equal(instantKey('2024-03-01T00:00:00.1Z'), '2024-03-01T00:00:00.100000000Z');
});

test('calendar validation observes Gregorian month lengths and century rules', () => {
  assert.equal(instantKey('2000-02-29T00:00:00Z'), '2000-02-29T00:00:00.000000000Z');
  for (const date of ['1900-02-29', '2023-02-29', '2024-04-31', '2024-00-01', '2024-13-01', '2024-01-00']) {
    assert.throws(() => instantKey(`${date}T00:00:00Z`), RangeError, date);
  }
  for (const clock of ['24:00:00', '00:60:00', '00:00:60']) {
    assert.throws(() => instantKey(`2024-02-01T${clock}Z`), RangeError, clock);
  }
});

test('reject malformed or non-UTC input in full', () => {
  for (const input of [null, '2024-2-01T00:00:00Z', '2024-02-01T00:00:00.Z',
    '2024-02-01T00:00:00+00:00', '2024-02-01T00:00:00z', `${lower}\n`]) {
    assert.throws(() => instantKey(input), SyntaxError);
  }
});
