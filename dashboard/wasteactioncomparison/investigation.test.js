import assert from 'node:assert/strict';
import { execFileSync } from 'node:child_process';
import { mkdtempSync, writeFileSync, rmSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import test from 'node:test';

const expected = {
  title: 'Synthetic job investigation',
  jobs: [
    {run:'synthetic-run-11', attempt:1, job:'job-41', name:'Unit tests', event:'push', ref:'refs/heads/fixture'},
    {run:'synthetic-run-12', attempt:1, job:'job-42', name:'Unit tests', event:'pull_request', ref:'refs/pull/7/merge'}
  ],
  action: 'Compare the triggers for these two job records.'
};
const lines = [
  expected.title,
  'Unit tests | synthetic-run-11 attempt 1 | job-41 | push refs/heads/fixture',
  'Unit tests | synthetic-run-12 attempt 1 | job-42 | pull_request refs/pull/7/merge',
  expected.action
];

function verify(args, finding) {
  function render(format) {
    return execFileSync(process.execPath, ['investigation.js', format, ...args], {
      cwd: new URL('.', import.meta.url), encoding: 'utf8'
    });
  }
  const json = render('json');
  const report = finding ? {...expected, finding} : expected;
  assert.deepEqual(JSON.parse(json), report);
  assert.equal(json, JSON.stringify(report, null, 2) + '\n');
  assert.equal(render('text'), [...lines, ...(finding ? [finding] : [])].join('\n') + '\n');
}

test('matching job names alone invite trigger comparison in text and JSON', () => verify([]));

test('independent equivalence for both run attempts supports the finding in text and JSON', () => {
  verify(['equivalent.json'], 'Duplicate run work established by synthetic-review-3.');
});

function verifyReview(t, review, finding) {
  const dir = mkdtempSync(join(tmpdir(), 'synthetic-review-'));
  t.after(() => rmSync(dir, {recursive:true, force:true}));
  const file = join(dir, 'review.json');
  writeFileSync(file, Buffer.isBuffer(review) ? review : JSON.stringify(review));
  verify([file], finding);
}

const [first, second] = expected.jobs.map(({run, attempt}) => ({run, attempt}));
const review = {id:'synthetic-review-4', finding:'equivalent', runs:[first, second]};

test('fractional attempts cannot establish duplicate work through rounding', t => {
  for (const runs of [[first, second], [second, first]]) {
    const source = JSON.stringify({...review, runs});
    function encoded(a, b) {
      const attempts = [a, b];
      return Buffer.from(source.replaceAll('"attempt":1', () => '"attempt":' + attempts.shift()));
    }
    verifyReview(t, encoded('1.0000000000000001', '1'));
    verifyReview(t, encoded('1', '99999999999999999e-17'));
    verifyReview(t, encoded('1.00', '10e-1'), 'Duplicate run work established by synthetic-review-4.');
  }
});

test('repeated review fields preserve the investigation without a finding', t => {
  const source = JSON.stringify(review);
  for (const [key, escaped, valid, other] of [
    ['finding', 'find\\u0069ng', '"equivalent"', '"different"'],
    ['attempt', 'att\\u0065mpt', '1', '2']
  ]) {
    for (const alias of [key, escaped]) {
      for (const [a, b] of [[valid, other], [other, valid]]) {
        const raw = source.replace(`"${key}":${valid}`, `"${key}":${a},"${alias}":${b}`);
        verifyReview(t, Buffer.from(raw));
      }
    }
  }
});

test('quoted punctuation and separate run fields preserve either exact pair', t => {
  const id = 'review-}",{"finding": "yes"\\';
  for (const runs of [[first, second], [second, first]]) {
    verifyReview(t, {...review, id, runs}, 'Duplicate run work established by ' + id + '.');
  }
});

test('incomplete optional review preserves both observed jobs in text and JSON', t => {
  verifyReview(t, Buffer.alloc(0));
  verifyReview(t, Buffer.from(JSON.stringify(review).slice(0, -1)));
});

test('invalid UTF-8 inside a review ID withholds the finding in text and JSON', t => {
  const bytes = Buffer.from(JSON.stringify({...review, id:'synthetic-#-4'}));
  bytes[bytes.indexOf('#')] = 0xff;
  verifyReview(t, bytes);
});

test('valid UTF-8 U+FFFD inside a review ID survives in text and JSON', t => {
  const id = 'synthetic-\uFFFD-4';
  verifyReview(t, {...review, id}, `Duplicate run work established by ${id}.`);
});

test('reversed exact pair supports the finding in text and JSON', t => {
  verifyReview(t, {...review, runs:[second, first]}, 'Duplicate run work established by synthetic-review-4.');
});

for (const [reason, changes] of [
  ['equivalence for another attempt', {runs:[first, {...second, attempt:2}]}],
  ['a duplicated run', {runs:[first, first]}],
  ['an omitted run', {runs:[first]}],
  ['an extra run', {runs:[first, second, {run:'synthetic-run-13', attempt:1}]}],
  ['a string attempt ID', {runs:[{...first, attempt:'1'}, second]}],
  ['a blank review ID', {id:'   '}],
  ['Unicode whitespace only', {id:'\t\u00a0\u3000'}],
  ['a Braille blank alone', {id:'\u2800'}],
  ['Braille blanks with whitespace and format marks', {id:' \u2800\u200b\u2800\t'}],
  ['format marks only', {id:'\u200b\u200d\u200e\u2060'}],
  ['whitespace mixed with invisible marks', {id:' \u034f\t\ufe0f\u200c '}],
  ['control characters only', {id:'\u0000\u001b'}],
  ['a non-equivalent finding', {finding:'not-equivalent'}]
]) {
  test(`${reason} leaves the finding withheld in text and JSON`, t => {
    verifyReview(t, {...review, ...changes});
  });
}

for (const [order, runs] of [['forward', [first, second]], ['reversed', [second, first]]]) {
  test(order + ' exact pair preserves a single-line non-ASCII review ID in text and JSON', t => {
    verifyReview(t, {...review, runs, id:'révision-東京'}, 'Duplicate run work established by révision-東京.');
  });

  test(order + ' exact pair preserves a visible Unicode reference verbatim in text and JSON', t => {
    const id = ' \u200b👩\u200d💻\u00a0';
    verifyReview(t, {...review, runs, id}, `Duplicate run work established by ${id}.`);
  });

  test(order + ' exact pair preserves visible Braille surrounded by blanks in text and JSON', t => {
    const id = '\u2800\u2801\u2800';
    verifyReview(t, {...review, runs, id}, 'Duplicate run work established by ' + id + '.');
  });

  for (const [name, id] of [
    ['a lone high surrogate', '\ud800'],
    ['a lone low surrogate', '\udfff'],
    ['an unpaired high surrogate after text', 'review-\ud800'],
    ['an unpaired low surrogate before text', '\udfffreview']
  ]) {
    test(order + ' exact pair with ' + name + ' withholds finding in text and JSON', t => {
      verifyReview(t, {...review, runs, id});
    });
  }

  for (const [name, separator] of Object.entries({
    LF:'\n', CR:'\r', CRLF:'\r\n', VT:'\v', FF:'\f', NEL:'\u0085', LS:'\u2028', PS:'\u2029'
  })) {
    test(order + ' exact pair with embedded ' + name + ' in review ID withholds finding in text and JSON', t => {
      verifyReview(t, {...review, runs, id:'synthetic-review' + separator + 'extra evidence'});
    });
  }
}
