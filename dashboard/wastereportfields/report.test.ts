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

const fields = [
  ['unrelatedMinutes', 'Unrelated-change time', 1.25, '1.25 min', '0 min'],
  ['agentPercent', 'Authored-by-agent share', 37.5, '37.5%', '0%'],
  ['flakyMinutes', 'Flaky time', 2.75, '2.75 min', '0 min'],
  ['estimatedSavingsMinutes', 'Estimated savings', 3.125, '3.125 min', '0 min']
] as const;

for (const mode of ['fractional', 'zero']) {
  for (let mask = 0; mask < 2 ** fields.length; mask++) {
    const present = fields.filter((_, index) => mask & (1 << index));
    const names = present.map(([key]) => key).join(', ') || 'none';
    test(`${mode} optional fields present: ${names}`, () => {
      const optional = Object.fromEntries(present.map(([key, , amount]) =>
        [key, mode === 'zero' ? 0 : amount]
      ));
      const report = renderReport({ observedMinutes: 12.75, ...optional });
      assert.deepEqual(rows(report), [
        ['Observed CI time', '12.75 min'],
        ...fields.map(([key, label, , fractional, zero]) => {
          const expected = mode === 'zero' ? zero : fractional;
          return [label, Object.hasOwn(optional, key) ? expected : 'Unavailable'];
        })
      ]);
    });
  }
}

const fixedMinutes = {
  observedMinutes: 12.75, unrelatedMinutes: 1.25, flakyMinutes: 2.75, estimatedSavingsMinutes: 3.125
};

for (const [share, expected] of [
  [{}, 'Unavailable'],
  [{ agentPercent: 0 }, '0%'],
  [{ agentPercent: 37.5 }, '37.5%'],
  [{ agentPercent: 100 }, '100%']
] as const) {
  test(`agent share renders as ${expected} with minutes unchanged`, () => {
    assert.deepEqual(rows(renderReport({ ...fixedMinutes, ...share })), [
      ['Observed CI time', '12.75 min'],
      ['Unrelated-change time', '1.25 min'],
      ['Authored-by-agent share', expected],
      ['Flaky time', '2.75 min'],
      ['Estimated savings', '3.125 min']
    ]);
  });
}

for (const agentPercent of [-0.01, 100.01, NaN, Infinity, -Infinity]) {
  test(`rejects invalid agent share ${agentPercent}`, () => {
    assert.throws(() => renderReport({ ...fixedMinutes, agentPercent }), RangeError);
  });
}

for (const field of Object.keys(fixedMinutes)) {
  for (const invalid of [-0.01, NaN, Infinity, -Infinity]) {
    test(`withholds only ${field} for ${invalid}`, () => {
      const report = renderReport({ ...fixedMinutes, agentPercent: 37.5, [field]: invalid });
      assert.deepEqual(rows(report), [
        ['Observed CI time', field === 'observedMinutes' ? 'Unavailable' : '12.75 min'],
        ['Unrelated-change time', field === 'unrelatedMinutes' ? 'Unavailable' : '1.25 min'],
        ['Authored-by-agent share', '37.5%'],
        ['Flaky time', field === 'flakyMinutes' ? 'Unavailable' : '2.75 min'],
        ['Estimated savings', field === 'estimatedSavingsMinutes' ? 'Unavailable' : '3.125 min']
      ]);
    });
  }
}

test('zero observed minutes retain units alongside fractional estimates', () => {
  assert.deepEqual(rows(renderReport({ ...fixedMinutes, observedMinutes: 0 })), [
    ['Observed CI time', '0 min'],
    ['Unrelated-change time', '1.25 min'],
    ['Authored-by-agent share', 'Unavailable'],
    ['Flaky time', '2.75 min'],
    ['Estimated savings', '3.125 min']
  ]);
});

test('inherited optional values cannot fill missing report evidence', () => {
  for (const agentPercent of [37.5, -1, 101, NaN, Infinity]) {
    const report = Object.assign(Object.create({ ...fixedMinutes, agentPercent }), { observedMinutes: 9.5 });
    assert.deepEqual(rows(renderReport(report)), [
      ['Observed CI time', '9.5 min'],
      ...fields.map(([, label]) => [label, 'Unavailable'])
    ]);
  }
});

test('own zero and fractional values override inherited report defaults', () => {
  const defaults = { unrelatedMinutes: 8, agentPercent: 101, flakyMinutes: 6, estimatedSavingsMinutes: 4 };
  for (const prototype of [defaults, null]) {
    for (const [key, , amount, fractional, zero] of fields) {
      for (const [input, expected] of [[0, zero], [amount, fractional]] as const) {
        const report = Object.assign(Object.create(prototype), { observedMinutes: 12.75, [key]: input });
        assert.deepEqual(rows(renderReport(report)), [
          ['Observed CI time', '12.75 min'],
          ...fields.map(([field, label]) => [label, field === key ? expected : 'Unavailable'])
        ]);
      }
    }
  }
});
