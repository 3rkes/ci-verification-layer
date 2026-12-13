const assert = require('node:assert/strict');
const { test } = require('node:test');
const { isDeepStrictEqual } = require('node:util');

const scope = { repository: 'fixture-repo', run: 'nightly-7', revision: 'revision-a' };
const terminal = { scope, state: 'completed' };
const inventory = [['alpha', 1], ['alpha', 2], ['beta', 1]];

function complete(snapshot, completion) {
  if (!isDeepStrictEqual(snapshot.scope, scope) ||
      !isDeepStrictEqual(completion, terminal)) {
    return false;
  }

  const remaining = new Set(inventory.map(key => JSON.stringify(key)));
  for (const [id, attempt, outcome] of snapshot.rows) {
    if (!['pass', 'fail'].includes(outcome) ||
        !remaining.delete(JSON.stringify([id, attempt]))) {
      return false;
    }
  }
  return remaining.size === 0;
}

const passes = [['alpha', 2, 'pass'], ['beta', 1, 'pass']];
const history = [['alpha', 1, 'fail'], ...passes];
const other = { ...scope, run: 'nightly-8' };

const cases = [
  ['failed attempt and retry retained', history, scope, terminal, true],
  ['all IDs pass but earlier attempt absent', passes, scope, terminal, false],
  ['snapshot alone claims completion', history, scope, null, false],
  ['run still active', history, scope, { scope, state: 'running' }, false],
  ['terminal belongs to another run', history, scope, { ...terminal, scope: other }, false],
  ['snapshot belongs to another run', history, other, terminal, false],
  ['duplicate attempt', [...history, history[0]], scope, terminal, false],
  ['unexpected attempt', [...history, ['beta', 2, 'pass']], scope, terminal, false],
  ['attempt still active', [...passes, ['alpha', 1, 'running']], scope, terminal, false],
];

for (const [name, rows, snapshotScope, completion, expected] of cases) {
  test(name, () => {
    const snapshot = { scope: snapshotScope, rows, completed: true };
    assert.equal(complete(snapshot, completion), expected);
  });
}
