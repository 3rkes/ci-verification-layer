'use strict';

function emptyRow() {
  return { agent: 0, human: 0, unknown: 0 };
}

function bucket(value) {
  return value === 'agent' || value === 'human' ? value : 'unknown';
}

// Each input row represents one distinct attempt, including repeated reruns.
function countAttempts(attempts) {
  const table = { agent: emptyRow(), human: emptyRow(), unknown: emptyRow() };
  for (const { authorClass, initiatorClass } of attempts) {
    table[bucket(authorClass)][bucket(initiatorClass)]++;
  }
  return table;
}

module.exports = { countAttempts };
