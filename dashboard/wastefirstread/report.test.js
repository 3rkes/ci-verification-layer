import assert from 'node:assert/strict';
import { test } from 'node:test';
import { render } from './report.js';

function check(name, expected) {
  const plain = render(name, 'text');
  assert.equal(plain, expected.flat().join('\n'));
  assert.ok(plain.split('\n').every(line => line.length <= 26));
  const html = render(name, 'html');
  const list = html.match(/<main><h1>Waste report<\/h1><dl>(.*?)<\/dl><\/main>/s);
  assert.ok(list);
  assert.equal(list[1], expected.map(([term, detail]) =>
    `<dt>${term}</dt><dd>${detail}</dd>`).join(''));
}

test('partial durations put observed time and open coverage before the modeled estimate', () => {
  check('partial', [
    ['Observed time', '6 min'], ['Coverage', 'Open duration gap'],
    ['Attempts', '3'], ['Timed', '2'], ['Missing duration', '1'],
    ['Estimated total (modeled)', '9 min']
  ]);
});

test('a measured zero remains visible with complete duration evidence', () => {
  check('zero', [
    ['Observed time', '0 min'], ['Coverage', 'Complete'],
    ['Attempts', '1'], ['Timed', '1'], ['Missing duration', '0']
  ]);
});

test('an untimed attempt leaves time unavailable and suppresses the model', () => {
  check('unavailable', [
    ['Observed time', 'Unavailable'], ['Coverage', 'Open duration gap'],
    ['Attempts', '1'], ['Timed', '0'], ['Missing duration', '1']
  ]);
});

test('empty evidence leaves coverage unknown and time unavailable', () => {
  check('empty', [
    ['Observed time', 'Unavailable'], ['Coverage', 'Unknown'],
    ['Attempts', '0'], ['Timed', '0'], ['Missing duration', '0']
  ]);
});
