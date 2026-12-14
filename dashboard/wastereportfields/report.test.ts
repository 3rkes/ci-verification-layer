import assert from 'node:assert/strict';
import { execFileSync } from 'node:child_process';
import { test } from 'node:test';
import { renderReport } from './report.ts';

const page = execFileSync(process.execPath, ['--experimental-strip-types', 'fixture.ts'], {
  cwd: new URL('.', import.meta.url), encoding: 'utf8'
});
const sections = [...page.matchAll(/<section>(.*?)<\/section>/gs)].map(match => match[1]);
function rows(section: string) {
  return [...section.matchAll(/<dt>(.*?)<\/dt><dd>(.*?)<\/dd>/g)].map(match => match.slice(1));
}

test('partial report retains fractional observed minutes and labels every unavailable field', () => {
  assert.equal(sections.length, 2);
  assert.deepEqual(rows(sections[0]), [
    ['Observed CI time', '12.75 min'], ['Unrelated-change time', 'Unavailable'],
    ['Authored-by-agent share', 'Unavailable'], ['Flaky time', 'Unavailable'],
    ['Estimated savings', 'Unavailable']
  ]);
});

test('explicit synthetic zeros render with their units', () => {
  assert.deepEqual(rows(sections[1]), [
    ['Observed CI time', '12.75 min'], ['Unrelated-change time', '0 min'],
    ['Authored-by-agent share', '0%'], ['Flaky time', '0 min'], ['Estimated savings', '0 min']
  ]);
});

test('independent classifications cannot imply savings or fill missing fields', () => {
  assert.deepEqual(rows(renderReport({ observedMinutes: 9, unrelatedMinutes: 4, flakyMinutes: 0 })), [
    ['Observed CI time', '9 min'], ['Unrelated-change time', '4 min'],
    ['Authored-by-agent share', 'Unavailable'], ['Flaky time', '0 min'], ['Estimated savings', 'Unavailable']
  ]);
});
