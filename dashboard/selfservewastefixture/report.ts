import { readFileSync } from 'node:fs';

import { panel, type Page } from './panel.ts';

const transcript: {
  request: { from_utc: string; to_utc: string };
  calls: { result: Page }[];
  alternative_endings: Page[];
} = JSON.parse(readFileSync(new URL('../../api/history/transcript.json', import.meta.url), 'utf8'));

const pages = transcript.calls.map(call => call.result);
const [partial, , denied] = transcript.alternative_endings;
const scenarios = new Map<string, Page[]>([
  ['complete', pages],
  ['empty', [{ records: [], state: 'complete', reason: null }]],
  ['partial', [pages[0], partial]],
  ['unavailable', [denied]]
]);

const choice = process.argv.slice(2);
if (choice.length > 1 || (choice.length === 1 && !scenarios.has(choice[0]))) {
  console.error('Choose complete, empty, partial or unavailable, or omit the argument for all four.');
  process.exitCode = 2;
} else {
  console.log('GitHub Actions waste report · synthetic job history');
  console.log('Job starts in [' + transcript.request.from_utc + ', ' + transcript.request.to_utc + ')');
  console.log('Fixture model v1: USD 0.008 per Linux minute, rounded up per timed job.');
  console.log('Unknown from job history: unrelated-test time, agent share, flaky retries, actual billing and realized or selector savings.');
  for (const [name, history] of scenarios) {
    if (!choice.length || choice[0] === name) console.log('\n' + panel(name, history));
  }
}
