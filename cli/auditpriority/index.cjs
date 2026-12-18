'use strict';

/**
 * Allocate slots among already qualified samples with unique ASCII IDs.
 * @param {ReadonlyArray<{id: string, priorityPoints: number|null}>} rows
 * @param {number} slots Nonnegative integer capacity.
 * @returns {{selected: string[], tieReview: string[], waitlisted: string[], unranked: string[], unusedSlots: number}}
 */
function prioritize(rows, slots) {
  const groups = new Map();
  const result = {
    selected: [],
    tieReview: [],
    waitlisted: [],
    unranked: [],
    unusedSlots: slots
  };

  for (const { id, priorityPoints } of rows) {
    if (priorityPoints === null) {
      result.unranked.push(id);
      continue;
    }
    if (!groups.has(priorityPoints)) groups.set(priorityPoints, []);
    groups.get(priorityPoints).push(id);
  }

  // Default string ordering matches ASCII for these IDs.
  result.unranked.sort();
  const scores = [...groups.keys()].sort((a, b) => b - a);
  for (const score of scores) {
    const ids = groups.get(score).sort();
    let destination;
    if (result.unusedSlots === 0 || result.tieReview.length > 0) {
      destination = result.waitlisted;
    } else if (ids.length <= result.unusedSlots) {
      destination = result.selected;
      result.unusedSlots -= ids.length;
    } else {
      // Leave the remaining slots open and prevent lower ranks from filling them.
      destination = result.tieReview;
    }
    for (const id of ids) destination.push(id);
  }

  return result;
}

module.exports = { prioritize };
