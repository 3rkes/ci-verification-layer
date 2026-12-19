const assert = require('node:assert/strict');
const { test } = require('node:test');

const decision = { repo: 'fixture', sha: 'head-a', selected: ['beta'] };
const failure = { repo: 'fixture', sha: 'head-a', run: 'full-1', test: 'alpha', attempt: 1, outcome: 'fail' };

function key(row) {
  return JSON.stringify([row.repo, row.sha, row.run, row.test, row.attempt]);
}

// Only independent full-run observations and the selection decision establish misses.
function confirmed(fullRun, annotations) {
  const misses = new Map();
  for (const row of fullRun) {
    if (row.repo === decision.repo && row.sha === decision.sha &&
        row.outcome === 'fail' && !decision.selected.includes(row.test)) {
      misses.set(key(row), 'unknown');
    }
  }
  for (const id of misses.keys()) {
    const matching = annotations.filter(note => key(note) === id);
    if (!matching.length) continue;
    const latest = Math.max(...matching.map(note => note.version));
    const labels = new Set(matching.filter(note => note.version === latest).map(note => note.label));
    if (labels.size === 1) misses.set(id, [...labels][0]);
  }
  return misses;
}

const note = { ...failure, version: 1, label: 'flaky' };
const revised = { ...note, version: 2, label: 'non-flaky' };
const firstKey = key(failure);

for (const [name, annotations, expected] of [
  ['awaiting classification', [], 'unknown'],
  ['delayed flaky annotation', [note], 'flaky'],
  ['later non-flaky revision', [note, revised], 'non-flaky'],
  ['older revision delivered last', [revised, note], 'non-flaky'],
  ['same revision replay', [note, note], 'flaky'],
  ['conflicting revision', [note, { ...note, label: 'non-flaky' }], 'unknown'],
  ['reversed conflict', [{ ...note, label: 'non-flaky' }, note], 'unknown'],
]) {
  test(name, () => {
    assert.deepEqual(confirmed([failure], annotations), new Map([[firstKey, expected]]));
  });
}

for (const [field, value] of Object.entries({
  repo: 'foreign', sha: 'head-b', run: 'other-run', test: 'beta', attempt: 2,
})) {
  test('foreign annotation differs only in ' + field, () => {
    assert.deepEqual(confirmed([failure], [{ ...note, [field]: value }]),
      new Map([[firstKey, 'unknown']]));
  });
}

test('classification alone cannot establish an omitted failure', () => {
  for (const rows of [[], [{ ...failure, outcome: 'pass' }], [{ ...failure, test: 'beta' }],
    [{ ...failure, sha: 'head-b' }]]) {
    assert.deepEqual(confirmed(rows, [note]), new Map());
  }
});

test('replay and passing retry preserve each distinct failed attempt', () => {
  const retry = { ...failure, attempt: 2, outcome: 'pass' };
  const laterFailure = { ...failure, attempt: 3 };
  const history = [failure, failure, retry];
  assert.deepEqual(confirmed(history, [note]), new Map([[firstKey, 'flaky']]));
  assert.deepEqual(confirmed([...history, laterFailure, laterFailure], [note, revised]),
    new Map([[firstKey, 'non-flaky'], [key(laterFailure), 'unknown']]));
});
