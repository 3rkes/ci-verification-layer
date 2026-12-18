'use strict';

// Synthetic declarations are independent of the reported runtime outcomes.
function observe(declarations, results) {
  const runnable = new Set();
  const todos = new Set();
  const failures = [];
  const skips = [];
  let invalid = false;

  for (const { id, mode } of declarations) {
    if (typeof id !== 'string' || !id.trim() || runnable.has(id) || todos.has(id)) {
      invalid = true;
    } else if (mode === 'todo') {
      todos.add(id);
    } else if (mode === 'run') {
      runnable.add(id);
    } else {
      invalid = true;
    }
  }

  for (const { id, status, reason } of results) {
    // Keep failures visible even if the report contradicts the declarations.
    if (status === 'fail') failures.push(id);
    if (!runnable.has(id)) {
      invalid = true;
      continue;
    }
    if (status === 'skip' && typeof reason === 'string' && reason.trim()) {
      skips.push({ id, reason });
    } else if (status !== 'pass' && status !== 'fail') {
      invalid = true;
      continue;
    }
    runnable.delete(id);
  }

  const complete = !invalid && runnable.size === 0;
  return {
    todos: [...todos],
    skips,
    failures,
    missing: [...runnable],
    complete,
    runFullSuite: !complete,
    selectionMisses: null,
  };
}

module.exports = { observe };
