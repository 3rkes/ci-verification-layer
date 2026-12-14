const test = require('node:test');
const assert = require('node:assert/strict');
const { evaluate } = require('./proof.cjs');

function fixture() {
  const scope = { repository: 'mock/project', workflow: 'mock-check', window: 'mock-week' };
  const run = { ...scope, path: 'by-run', partition: 'run-shard' };
  const workflow = { ...scope, path: 'by-workflow', partition: 'workflow-shard' };
  return {
    submission: { count: 2, pages: [
      { ...run, rows: ['alpha', 'beta'] }, { ...workflow, rows: ['beta', 'alpha'] },
    ] },
    receipts: [run, workflow].map(scope => ({ ...scope, visited: 2, next: null })),
  };
}

test('both scoped paths and separate terminal receipts establish fixture completeness', () => {
  const { submission, receipts } = fixture();
  assert.deepEqual(evaluate(submission, receipts), {
    submittedCount: 2, verifiedRows: ['alpha', 'beta'], fixtureRoster: 'complete',
    entireScope: 'unknown', production: false,
  });
});

for (const key of ['partition', 'repository', 'workflow', 'window', 'path']) {
  test('equal count with foreign ' + key + ' retains independently verified rows', () => {
    const { submission, receipts } = fixture();
    submission.pages[0][key] = receipts[0][key] = 'foreign';
    submission.pages[0].rows = ['untrusted', 'foreign'];
    assert.deepEqual(evaluate(submission, receipts), {
      submittedCount: 2, verifiedRows: ['alpha', 'beta'], fixtureRoster: 'unknown',
      entireScope: 'unknown', production: false,
    });
  });
}

test('each path requires its own terminal receipt', () => {
  for (const index of [0, 1]) {
    const { submission, receipts } = fixture();
    submission.pages[index].exhausted = true;
    assert.equal(evaluate(submission, [receipts[index]]).fixtureRoster, 'unknown');
    assert.equal(evaluate(submission, [receipts[index], receipts[index]]).fixtureRoster, 'unknown');
  }
});

test('wrong binding, nonterminal cursor, or wrong visited count invalidates exhaustion', () => {
  for (const change of [{ partition: 'other' }, { next: 'more' }, { visited: '2' }]) {
    const { submission, receipts } = fixture();
    Object.assign(receipts[1], change);
    assert.equal(evaluate(submission, receipts).fixtureRoster, 'unknown');
  }
});

test('malformed evidence and duplicate rows fail closed', () => {
  assert.equal(evaluate(null, null).fixtureRoster, 'unknown');
  for (const rows of [null, {}, ['alpha', 'alpha'], ['alpha', null]]) {
    const { submission, receipts } = fixture();
    submission.pages[0].rows = rows;
    assert.equal(evaluate(submission, receipts).fixtureRoster, 'unknown');
  }
});

test('only a safe submitted aggregate is returned', () => {
  for (const count of [-1, 'secret', {}, 2 ** 53, 3]) {
    const { submission, receipts } = fixture();
    Object.assign(submission, { count, detail: 'private' });
    assert.deepEqual(evaluate(submission, receipts), {
      submittedCount: count === 3 ? 3 : null, verifiedRows: ['alpha', 'beta'],
      fixtureRoster: 'unknown', entireScope: 'unknown', production: false,
    });
  }
});
