'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');
const { prioritize } = require('./index.cjs');

const rows = Object.freeze([
  { id: 'a1', priorityPoints: 9 },
  { id: 'x2', priorityPoints: null },
  { id: 'b3', priorityPoints: 0 },
  { id: 'Z4', priorityPoints: 9 },
  { id: 'Q5', priorityPoints: 12 },
  { id: 'A6', priorityPoints: null },
  { id: 'm7', priorityPoints: 2 }
].map(row => Object.freeze(row)));

const reversed = Object.freeze([...rows].reverse());

test('cutoffTie', () => {
  const expected = {
    selected: ['Q5'],
    tieReview: ['Z4', 'a1'],
    waitlisted: ['m7', 'b3'],
    unranked: ['A6', 'x2'],
    unusedSlots: 1
  };
  assert.deepEqual(prioritize(rows, 2), expected);
  assert.deepEqual(prioritize(reversed, 2), expected);
});

test('an exact fit admits the entire group and waitlists lower ranks', () => {
  assert.deepEqual(prioritize(rows, 3), {
    selected: ['Q5', 'Z4', 'a1'],
    tieReview: [],
    waitlisted: ['m7', 'b3'],
    unranked: ['A6', 'x2'],
    unusedSlots: 0
  });
});

test('zero slots waitlist every known score without tie review', () => {
  assert.deepEqual(prioritize(rows, 0), {
    selected: [],
    tieReview: [],
    waitlisted: ['Q5', 'Z4', 'a1', 'm7', 'b3'],
    unranked: ['A6', 'x2'],
    unusedSlots: 0
  });
});

test('zero points rank ahead of null even with spare capacity', () => {
  assert.deepEqual(prioritize(reversed, 7), {
    selected: ['Q5', 'Z4', 'a1', 'm7', 'b3'],
    tieReview: [],
    waitlisted: [],
    unranked: ['A6', 'x2'],
    unusedSlots: 2
  });
});

test('exhausting capacity before a tied group sends it to the waitlist', () => {
  assert.deepEqual(prioritize(rows, 1), {
    selected: ['Q5'],
    tieReview: [],
    waitlisted: ['Z4', 'a1', 'm7', 'b3'],
    unranked: ['A6', 'x2'],
    unusedSlots: 0
  });
});
