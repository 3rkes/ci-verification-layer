import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';

const fixture = JSON.parse(readFileSync(new URL('./fixture.json', import.meta.url)));
const [original, foreign, later] = fixture.captures;

// All manifests and deliveries in this fixture belong to fixture.window.
function report(capture, deliveries) {
  const pages = deliveries.filter(p => p.repo === capture.repo && p.revision === capture.revision);
  const observedSeconds = pages.flatMap(p => p.jobSeconds).reduce((sum, n) => sum + n, 0);
  const missingPages = Array.from({ length: capture.pageCount }, (_, i) => i + 1)
    .filter(number => !pages.some(page => page.page === number));
  return { observedSeconds, missingPages, totalSeconds: missingPages.length ? null : observedSeconds };
}

test('same-window foreign repository and revision cannot complete a partial capture', () => {
  const partial = { observedSeconds: 150, missingPages: [2], totalSeconds: null };
  for (const delivered of [1, 2, 3]) {
    assert.deepEqual(report(original, fixture.pages.slice(0, delivered)), partial);
  }
  assert.deepEqual(report(foreign, fixture.pages), {
    observedSeconds: 600, missingPages: [1], totalSeconds: null
  });
});

test('later complete capture supersedes the partial view and preserves its history', () => {
  function preferred(deliveries) {
    const candidate = report(later, deliveries);
    return candidate.totalSeconds === null ? original : later;
  }
  const before = fixture.pages.slice(0, 3);
  assert.equal(preferred(before), original);
  assert.deepEqual(report(later, before), {
    observedSeconds: 120, missingPages: [1], totalSeconds: null
  });
  assert.equal(preferred(fixture.pages), later);
  assert.deepEqual(report(preferred(fixture.pages), fixture.pages), {
    observedSeconds: 255, missingPages: [], totalSeconds: 255
  });
  assert.deepEqual(report(original, fixture.pages), {
    observedSeconds: 150, missingPages: [2], totalSeconds: null
  });
});
