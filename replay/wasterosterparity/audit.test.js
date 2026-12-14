import assert from 'node:assert/strict';
import test from 'node:test';
import {audit} from './audit.js';

const scope = {repo: 'synthetic/roster', from: 10, until: 20};
const roster = {...scope, allPages: 2, allJobs: 5, parents: [
  {run: 1, created: 5, latest: 2, attempts: [[1, 2, 2], [2, 1, 1]]},
  {run: 2, created: 12, latest: 1, attempts: [[1, 1, 2]]},
]};
const retention = {...scope, intact: true};
const page = (path, number, last, rows) => ({...scope, path, number, last, rows});
function fixture() {
  return [page([], 1, false, [
    [1,1,7,'success',9,11], [1,1,8,'success',10,14], [1,2,8,'failure',19,22],
  ]), page([], 2, true, [[2,1,3,'success',20,21], [2,1,4,'success',21,24]]),
  page([1,1], 1, false, [[1,1,7,'success',9,11]]),
  page([1,1], 2, true, [[1,1,8,' SUCCESS ',10,14]]),
  page([1,2], 1, true, [[1,2,8,'failure',19,22]]),
  page([2,1], 1, true, [[2,1,4,'success',21,24], [2,1,3,'success',20,21]])];
}
const check = (pages, expected = roster, retained = retention) => audit(scope, expected, retained, pages);
test('roster parity uses half-open job starts across older parents and attempts', () => {
  const pages = fixture();
  pages.push(structuredClone(pages[0]));
  pages.at(-1).rows.reverse();
  assert.deepEqual(check(pages.reverse()), {complete: true, parity: true, knownJobs: 2});
});
test('roster parity rejects equal subtotal identity swaps, coercion and inconsistent observations', () => {
  for (const [column, replacement] of [[2,9], [2,'8'], [3,'failure'], [4,11], [5,15]]) {
    const pages = fixture();
    pages[3].rows[0][column] = replacement;
    assert.equal(check(pages).complete, false);
    assert.equal(check(pages).parity, false);
  }
});
test('roster coverage requires each attested page, terminal and older attempt', () => {
  for (const mutate of [
    p => p.splice(2,1), p => p.splice(2,2), p => {p[3].last = false;},
    p => {p[2].number = 2;}, p => {p[0].repo = 'other';},
    p => {p[2].until++;},
  ]) {
    const pages = fixture();
    mutate(pages);
    assert.equal(check(pages).complete, false);
    assert.equal(check(pages).knownJobs, 2);
  }
});
test('matching truncated listings and shared retention gaps preserve known rows without coverage', () => {
  const pages = fixture();
  pages[0].rows.pop();
  pages.splice(4,1);
  assert.deepEqual(check(pages), {complete: false, parity: true, knownJobs: 1});
  for (const [expected, retained] of [
    [roster, {...retention, intact: false}], [roster, {...retention, repo: 'other'}],
    [roster, {...retention, from: 11}], [{...roster, until: 21}, retention],
  ]) assert.deepEqual(check(fixture(), expected, retained), {complete: false, parity: true, knownJobs: 2});
});
test('conflicting starts on different pages straddle the exclusive end and preserve the agreed sibling', () => {
  const pages = fixture();
  pages[1].rows.push([1,2,8,'failure',20,22]);
  const partial = {complete: false, parity: false, knownJobs: 1};
  assert.deepEqual(check(pages), partial);
  assert.deepEqual(check(pages.reverse()), partial);
});
test('absent roster or retention evidence preserves observations with incomplete coverage', () => {
  for (const absent of [null, undefined]) {
    const partial = {complete: false, parity: true, knownJobs: 2};
    assert.deepEqual(audit(scope, absent, retention, fixture()), partial);
    assert.deepEqual(audit(scope, roster, absent, fixture()), partial);
  }
});
