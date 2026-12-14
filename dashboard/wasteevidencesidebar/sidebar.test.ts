import assert from 'node:assert/strict';
import test from 'node:test';
import { renderFixture } from './sidebar.ts';

const html = renderFixture();

function section(id: string) {
  const body = html.match(new RegExp(`<section aria-labelledby="${id}">([\\s\\S]*?)</section>`))?.[1];
  assert.ok(body);
  assert.match(body, new RegExp(`<h2 id="${id}">`));
  const list = body.match(/<dl>([\s\S]*?)<\/dl>/)?.[1];
  assert.ok(list);
  const pairs = new Map<string, string>();
  for (const match of list.matchAll(/<div>\s*<dt>([^<]+)<\/dt>\s*<dd>([^<]+)<\/dd>\s*<\/div>/g)) {
    assert.ok(!pairs.has(match[1]), 'each term identifies one value');
    pairs.set(match[1], match[2]);
  }
  return { body, pairs };
}

test('partial coverage keeps measured time and its retry subset beside the headline', () => {
  const { body, pairs } = section('partial');
  assert.match(body, /<h2[^>]*>63 observed job-seconds<\/h2>\s*<p>[^<]*None of those fields can be read as zero\.<\/p>/);
  assert.match(pairs.get('Coverage') ?? '', /^Partial/);
  assert.equal(pairs.get('Observed job time'), '63 job-seconds');
  assert.equal(pairs.get('Retry time included in observed job time'), '2 job-seconds');
  assert.match(pairs.get('Whole-window job time') ?? '', /^Unknown/);
});

test('verified-empty coverage supports an explicit zero observed jobs', () => {
  const { pairs } = section('empty');
  assert.match(pairs.get('Coverage') ?? '', /^Complete/);
  assert.equal(pairs.get('Observed jobs'), '0 jobs');
});

for (const id of ['partial', 'empty']) {
  test(`${id} pairs each scope boundary and unavailable metric with its own value`, () => {
    const { pairs } = section(id);
    assert.equal(pairs.get('Request starts (inclusive)'), '2026-11-01T00:00:00Z');
    assert.equal(pairs.get('Request ends (exclusive)'), '2026-12-01T00:00:00Z');
    assert.match(pairs.get('Cost') ?? '', /^Unknown\..*billing evidence/);
    assert.match(pairs.get('Authorship') ?? '', /^Unknown\..*who wrote/);
    assert.match(pairs.get('Estimated savings') ?? '', /^Unknown\..*could have been skipped/);
  });
}
