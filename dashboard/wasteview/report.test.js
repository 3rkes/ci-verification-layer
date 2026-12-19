import { readFileSync } from 'node:fs';
import test from 'node:test';
import assert from 'node:assert/strict';
import { execFileSync } from 'node:child_process';
import { fileURLToPath } from 'node:url';
import { panel } from './report.js';

const html = execFileSync(process.execPath, [fileURLToPath(new URL('report.js', import.meta.url))], { encoding: 'utf8' });
const panels = html.match(/<section>[\s\S]*?<\/section>/g);
const examples = [
  ['Measured totals', ['50 min', '14 min', '1/2 (50%)', '3 min', 'test_clock'],
    ['Modeled $1.20 (50/50 CI minutes priced)', 'Modeled $0.32 (14/14 unrelated-test minutes priced)']],
  ['Partial price coverage', ['50 min', '15 min', '0/2 (0%)', '0 min', 'None recorded'],
    ['Modeled $0.60 partial (20/50 CI minutes priced)', 'Modeled $0.15 partial (5/15 unrelated-test minutes priced)']],
  ['Missing history', Array(5).fill('Unknown'), Array(2).fill('Unknown')],
  ['Known empty window', ['0 min', '0 min', 'N/A (no changes)', '0 min', 'None recorded'],
    ['Modeled $0.00 (no CI minutes to price)', 'Modeled $0.00 (no unrelated-test minutes to price)']]
];

test('agent share counts one of two changes (50%) despite 40 of 50 CI minutes', () => {
  const fixture = new URL('../testdata/waste-report/cases.json', import.meta.url);
  const { complete } = JSON.parse(readFileSync(fixture, 'utf8'));
  assert.deepEqual(complete.changes.map(({ author, ci_minutes }) => [author, ci_minutes]), [
    ['agent', 40], ['human', 10]
  ]);

  const intro = html.slice(html.indexOf('<main>'), html.indexOf('<section>'));
  assert.ok(intro.includes('The share of agent-written changes counts each change once, regardless of its elapsed CI minutes.'));
  const measured = panels.find(section => section.includes('<h2>Measured totals</h2>'));
  assert.ok(measured.includes('<dt>Agent-written changes</dt><dd>1/2 (50%)</dd>'));
});

for (const [title, observed, estimated] of examples) {
  test(`${title} preserves observed and estimated labels and values`, () => {
    assert.equal(panels.length, 4);
    const panel = panels.find(section => section.includes(`<h2>${title}</h2>`));
    assert.ok(panel);
    const groups = [...panel.matchAll(/<h3>(.*?)<\/h3><dl>([\s\S]*?)<\/dl>/g)];
    assert.deepEqual(groups.map(match => match[1]), ['Observed', 'Estimated']);
    const labels = [['CI minutes', 'Unrelated-test minutes', 'Agent-written changes', 'Flaky retry time', 'Flaky tests'],
      ['CI cost', 'Potential savings']];
    for (const [i, expected] of [observed, estimated].entries()) {
      const rows = [...groups[i][2].matchAll(/<dt>(.*?)<\/dt><dd>(.*?)<\/dd>/g)];
      assert.deepEqual(rows.map(row => row.slice(1)), labels[i].map((label, j) => [label, expected[j]]));
    }
  });
}

function checkPricing(ci, unrelated, cost, savings, tests = [], expectedTests = 'None recorded') {
  const section = panel(['complete', { expected: {
    measured_ci: ci, unrelated_tests: unrelated, agent_share: '1/4 (25%)',
    flaky_time: '0 min', flaky_tests: tests, estimated_cost: cost.input, estimated_savings: savings.input
  } }]);
  const groups = [...section.matchAll(/<h3>(.*?)<\/h3><dl>([\s\S]*?)<\/dl>/g)];
  assert.deepEqual(groups.map(([, title, rows]) => [
    title, [...rows.matchAll(/<dt>(.*?)<\/dt><dd>(.*?)<\/dd>/g)].map(row => row.slice(1))
  ]), [
    ['Observed', [
      ['CI minutes', ci], ['Unrelated-test minutes', unrelated], ['Agent-written changes', '1/4 (25%)'],
      ['Flaky retry time', '0 min'], ['Flaky tests', expectedTests]
    ]],
    ['Estimated', [['CI cost', cost.output], ['Potential savings', savings.output]]]
  ]);
}

const unknown = { state: 'unknown', input: 'Unknown', output: 'Unknown' };
const costs = [
  unknown,
  { state: 'partial', input: '$0.40 partial (20/60 min priced)', output: 'Modeled $0.40 partial (20/60 CI minutes priced)' },
  { state: 'complete', input: '$1.20', output: 'Modeled $1.20 (60/60 CI minutes priced)' }
];
const savings = [
  unknown,
  { state: 'partial', input: '$0.08 partial (4/12 min priced)', output: 'Modeled $0.08 partial (4/12 unrelated-test minutes priced)' },
  { state: 'complete', input: '$0.24', output: 'Modeled $0.24 (12/12 unrelated-test minutes priced)' }
];

for (const cost of costs) {
  for (const saving of savings) {
    test(`synthetic pricing with ${cost.state} CI cost and ${saving.state} savings`, () => {
      checkPricing('60 min', '12 min', cost, saving);
    });
  }
}

test('partial pricing requires a matching observed minute basis', () => {
  const withheldCost = { input: costs[1].input, output: 'Unknown' };
  const withheldSavings = { input: savings[1].input, output: 'Unknown' };

  for (const basis of ['Unknown', '0 min', '30 min']) {
    checkPricing(basis, '12 min', withheldCost, savings[1]);
  }
  for (const basis of ['Unknown', '0 min', '10 min']) {
    checkPricing('60 min', basis, costs[1], withheldSavings);
  }
  checkPricing('Unknown', 'Unknown', withheldCost, withheldSavings);
  checkPricing('60 min', '12 min', { input: '$0.40 partial (61/60 min priced)', output: 'Unknown' }, savings[1]);
  checkPricing('60 min', '12 min', costs[1], { input: '$0.08 partial (13/12 min priced)', output: 'Unknown' });
});

test('unknown minute basis cannot certify full pricing', () => {
  const withheldCost = { input: costs[2].input, output: 'Unknown' };
  const withheldSavings = { input: savings[2].input, output: 'Unknown' };

  checkPricing('Unknown', '12 min', withheldCost, savings[2]);
  checkPricing('60 min', 'Unknown', costs[2], withheldSavings);
  checkPricing('Unknown', 'Unknown', withheldCost, withheldSavings);
  checkPricing('Unknown', '12 min', withheldCost, savings[1]);
  checkPricing('60 min', 'Unknown', costs[1], withheldSavings);
  checkPricing('Unknown', '0 min', withheldCost, {
    input: '$0.00', output: 'Modeled $0.00 (no unrelated-test minutes to price)'
  });
});

test('zero unrelated-test minutes affect only savings with priced CI', () => {
  checkPricing('60 min', '0 min', costs[2], {
    input: '$0.00', output: 'Modeled $0.00 (no unrelated-test minutes to price)'
  });
});

test('zero CI minutes leave unknown savings unknown', () => {
  checkPricing('0 min', '0 min', {
    input: '$0.00', output: 'Modeled $0.00 (no CI minutes to price)'
  }, unknown);
});

test('zero amounts still show priced fractions for nonzero minutes', () => {
  checkPricing('60 min', '12 min',
    { input: '$0.00', output: 'Modeled $0.00 (60/60 CI minutes priced)' },
    { input: '$0.00', output: 'Modeled $0.00 (12/12 unrelated-test minutes priced)' });
});

for (const [description, names, expected] of [
  ['comma in first name', ['z, b', 'a'], '<ul><li>z, b</li><li>a</li></ul>'],
  ['comma in second name', ['z', 'b, a'], '<ul><li>z</li><li>b, a</li></ul>'],
  ['markup as text in each entry', ['<x>&', '&</li>'], '<ul><li>&lt;x&gt;&amp;</li><li>&amp;&lt;/li&gt;</li></ul>'],
  ['unknown', null, 'Unknown'],
  ['empty', [], 'None recorded'],
  ['singleton', ['<x>, y & z'], '&lt;x&gt;, y &amp; z']
]) {
  test(`flaky tests with ${description}`, () => {
    checkPricing('60 min', '12 min', costs[2], savings[2], names, expected);
  });
}
