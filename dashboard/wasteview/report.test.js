import test from 'node:test';
import assert from 'node:assert/strict';
import { execFileSync } from 'node:child_process';
import { fileURLToPath } from 'node:url';

const html = execFileSync(process.execPath, [fileURLToPath(new URL('report.js', import.meta.url))], { encoding: 'utf8' });
const examples = [
  ['Measured totals', ['50 min', '14 min', '1/2 (50%)', '3 min', 'test_clock'],
    ['Modeled $1.20 (50/50 CI minutes priced)', 'Modeled $0.32 (14/14 unrelated-test minutes priced)']],
  ['Partial price coverage', ['50 min', '15 min', '0/2 (0%)', '0 min', 'None recorded'],
    ['Modeled $0.60 partial (20/50 CI minutes priced)', 'Modeled $0.15 partial (5/15 unrelated-test minutes priced)']],
  ['Missing history', Array(5).fill('Unknown'), Array(2).fill('Unknown')],
  ['Known empty window', ['0 min', '0 min', 'N/A (no changes)', '0 min', 'None recorded'],
    ['Modeled $0.00 (no CI minutes to price)', 'Modeled $0.00 (no unrelated-test minutes to price)']]
];

for (const [title, observed, estimated] of examples) {
  test(title, () => {
    const panels = html.match(/<section>[\s\S]*?<\/section>/g);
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
