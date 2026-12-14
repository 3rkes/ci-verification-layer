const test = require('node:test');
const assert = require('node:assert/strict');
const summary = require('./summary.json');

// Review declared metadata only. The fixture never renders a report.
function review(candidate) {
  assert.equal(candidate.synthetic, true);
  assert.deepEqual([...candidate.artifactFormats].sort(), ['json', 'text'], 'artifact formats');
  assert.deepEqual([...candidate.acceptanceEvidence].sort(), ['report.json', 'report.text'], 'P1 evidence');
}

test('synthetic text and JSON summary is accepted', () => review(summary));

test('synthetic extra CSV artifact claim is rejected', () => {
  assert.throws(() => review({
    ...summary, artifactFormats: [...summary.artifactFormats, 'csv']
  }), /artifact formats/);
});

test('synthetic copied spreadsheet cell is rejected as P1 evidence', () => {
  assert.throws(() => review({
    ...summary, acceptanceEvidence: [...summary.acceptanceEvidence, 'spreadsheet.cell.A1']
  }), /P1 evidence/);
});
