const test = require('node:test');
const assert = require('node:assert/strict');

// Each fake response is the sole page for its attempt. The body is text so
// cutting off its final byte exercises the decoder, even with all rows present.
function terminal(attempt, jobs, declared = jobs.length) {
  return { attempt, next: null, body: JSON.stringify({ declared, jobs }) };
}

function assess(pages, roster) {
  const rows = [];
  const validated = new Set();
  let intact = true;
  for (const page of pages) {
    let body;
    try {
      body = JSON.parse(page.body);
    } catch (error) {
      if (!(error instanceof SyntaxError)) throw error;
      intact = false;
      continue;
    }

    // This synthetic fixture accepts only the compact JSON emitted by terminal().
    // Parsing collapses duplicate keys; encoding the decoded fields once and
    // comparing the original text exposes that loss, including escaped aliases.
    if (page.next !== null || !Array.isArray(body?.jobs) ||
        body.declared !== body.jobs.length ||
        page.body !== JSON.stringify({ declared: body.declared, jobs: body.jobs }) ||
        validated.has(page.attempt)) {
      intact = false;
      continue;
    }
    validated.add(page.attempt);
    for (const job of body.jobs) rows.push([page.attempt, job]);
  }

  const complete = intact && roster instanceof Set && roster.size > 0 &&
    roster.size === validated.size && [...roster].every(id => validated.has(id));
  return {
    status: complete ? 'complete' : 'partial',
    rows,
    retryRows: complete ? rows.filter(([attempt]) => attempt > 1).length : null,
  };
}

// The separately supplied roster identifies attempts even if one has no jobs.
const roster = new Set([1, 2]);
const first = terminal(1, ['build', 'lint']);
const empty = terminal(2, []);
const known = [[1, 'build'], [1, 'lint']];

function checkDamage(later) {
  // Negative control: treating absent next links as proof would publish 0
  // retry rows. The two first-attempt rows are known; that zero is unverified.
  assert.equal(first.next, null);
  assert.equal(later.next, null);
  assert.deepEqual(assess([first, later], roster), {
    status: 'partial', rows: known, retryRows: null,
  });
}

test('later terminal body ends early after the jobs array', () => {
  checkDamage({ ...empty, body: empty.body.slice(0, -1) });
});

test('later terminal body declares one job and delivers zero', () => {
  checkDamage(terminal(2, [], 1));
});

test('clean terminal with identical known rows and independent roster verifies zero', () => {
  assert.deepEqual(assess([first, empty], roster), {
    status: 'complete', rows: known, retryRows: 0,
  });
});

test('clean terminal without roster leaves retry total unknown', () => {
  assert.deepEqual(assess([first, empty], null), {
    status: 'partial', rows: known, retryRows: null,
  });
});

test('clean terminal missing a roster attempt leaves retry total unknown', () => {
  assert.deepEqual(assess([first], roster), {
    status: 'partial', rows: known, retryRows: null,
  });
});

test('clean later terminal contributes its one retry row', () => {
  assert.deepEqual(assess([first, terminal(2, ['build'])], roster), {
    status: 'complete', rows: [...known, [2, 'build']], retryRows: 1,
  });
});

test('conflicting declared counts ending in zero cannot verify zero retries', () => {
  checkDamage({ ...empty, body: '{"declared":1,"declared":0,"jobs":[]}' });
});

test('conflicting declared counts in reverse order leave the total unknown', () => {
  checkDamage({ ...empty, body: '{"declared":0,"declared":1,"jobs":[]}' });
});

test('escaped duplicate declared key cannot verify zero retries', () => {
  checkDamage({ ...empty, body: '{"declared":1,"\\u0064eclared":0,"jobs":[]}' });
});

test('declared count text inside a job name preserves its retry row', () => {
  const job = '"declared":0';
  assert.deepEqual(assess([first, terminal(2, [job])], roster), {
    status: 'complete', rows: [...known, [2, job]], retryRows: 1,
  });
});
