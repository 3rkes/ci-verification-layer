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

test('partial job retries establish neither flaky time nor unrelated work', () => {
  const { pairs } = section('partial');
  const control = section('empty').pairs;
  assert.equal(pairs.get('Flaky test identities'),
    'Unknown. Job retries alone cannot identify which tests, if any, are flaky.');
  assert.equal(pairs.get('Time wasted on flaky tests'),
    'Unknown. Job retry time does not show how much time flaky tests wasted.');
  assert.equal(pairs.get('Time spent on tests unrelated to the change'),
    'Unknown. These records do not map changes to tests.');
  assert.equal(control.has('Flaky test identities'), false);
  assert.equal(control.has('Time wasted on flaky tests'), false);
  assert.equal(control.has('Time spent on tests unrelated to the change'), false);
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

// Keep the expected bytes independent of the renderer and its evidence lists.
const start = '<div><dt>Request starts (inclusive)</dt><dd>2026-11-01T00:00:00Z</dd></div>';
const end = '<div><dt>Request ends (exclusive)</dt><dd>2026-12-01T00:00:00Z</dd></div>';
const subtotal = '<div><dt>Observed job time</dt><dd>63 job-seconds</dd></div>';
const zeroJobs = '<div><dt>Observed jobs</dt><dd>0 jobs</dd></div>';
const unavailable = `<div><dt>Cost</dt><dd>Unknown. No billing evidence is available.</dd></div>
<div><dt>Authorship</dt><dd>Unknown. The records do not identify who wrote the changes.</dd></div>
<div><dt>Estimated savings</dt><dd>Unknown. There is no comparison showing which jobs could have been skipped.</dd></div>`;

function validateDocument(document: string) {
  assert.equal(document, `<!doctype html>
<html lang="en"><meta charset="utf-8"><title>Fictional waste report</title>
<main><h1>Fictional 30-day waste report</h1>
<section aria-labelledby="partial"><h2 id="partial">63 observed job-seconds</h2>
<p>These records cover only part of the request. The time shown includes retries.
Missing evidence leaves cost, authorship and estimated savings unknown. None of those fields can be read as zero.</p>
<dl>
${start}
${end}
<div><dt>Coverage</dt><dd>Partial. Only the first day has job records.</dd></div>
${subtotal}
<div><dt>Retry time included in observed job time</dt><dd>2 job-seconds</dd></div>
<div><dt>Flaky test identities</dt><dd>Unknown. Job retries alone cannot identify which tests, if any, are flaky.</dd></div>
<div><dt>Time wasted on flaky tests</dt><dd>Unknown. Job retry time does not show how much time flaky tests wasted.</dd></div>
<div><dt>Time spent on tests unrelated to the change</dt><dd>Unknown. These records do not map changes to tests.</dd></div>
<div><dt>Whole-window job time</dt><dd>Unknown. The other 29 days have no coverage.</dd></div>
${unavailable}
</dl>
</section>
<section aria-labelledby="empty"><h2 id="empty">Verified-empty control</h2>
<dl>
${start}
${end}
<div><dt>Coverage</dt><dd>Complete. The full requested window was checked.</dd></div>
${zeroJobs}
${unavailable}
</dl>
</section></main></html>`);
}

test('the full document matches the scoped partial and verified-empty control byte for byte', () => {
  validateDocument(html);
});

function rejectDocument(mutated: string) {
  assert.notEqual(mutated, html);
  assert.throws(() => validateDocument(mutated), assert.AssertionError);
}

test('rejects a repeated heading inside a section', () => {
  rejectDocument(html.replace(/<h2 id="partial">[^<]+<\/h2>/, '$&$&'));
});

test('rejects two sections bound to the same heading', () => {
  rejectDocument(html.replace('aria-labelledby="empty"', 'aria-labelledby="partial"'));
});

test('rejects a third section even when both expected sections remain intact', () => {
  rejectDocument(html.replace('</main>', '<section aria-labelledby="empty"></section></main>'));
});

test('rejects a request bound moved from partial to verified-empty', () => {
  rejectDocument(html.replace(start + '\n', '').replace(start, start + '\n' + start));
});

test('rejects stray evidence between the two sections', () => {
  rejectDocument(html.replace('</section>', `</section>\n<dl>${subtotal}</dl>`));
});

test('rejects swapping the 63-second subtotal with verified-empty job count', () => {
  const swapped = html.replace(subtotal, '@subtotal@').replace(zeroJobs, subtotal).replace('@subtotal@', zeroJobs);
  rejectDocument(swapped);
});
