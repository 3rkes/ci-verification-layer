import { pathToFileURL } from 'node:url';

type EvidencePair = readonly [label: string, value: string];

const scope: EvidencePair[] = [
  ['Request starts (inclusive)', '2026-11-01T00:00:00Z'],
  ['Request ends (exclusive)', '2026-12-01T00:00:00Z'],
];

const unavailable: EvidencePair[] = [
  ['Cost', 'Unknown. No billing evidence is available.'],
  ['Authorship', 'Unknown. The records do not identify who wrote the changes.'],
  ['Estimated savings', 'Unknown. There is no comparison showing which jobs could have been skipped.'],
];

// Both the labels and values are authored fixture text.
function evidenceList(pairs: EvidencePair[]): string {
  return '<dl>\n' + pairs.map(([label, value]) =>
    `<div><dt>${label}</dt><dd>${value}</dd></div>`
  ).join('\n') + '\n</dl>';
}

const initialJobSeconds = 61;
const retrySeconds = 2;
const observedSeconds = initialJobSeconds + retrySeconds;

export function renderFixture(): string {
  return `<!doctype html>
<html lang="en"><meta charset="utf-8"><title>Fictional waste report</title>
<main><h1>Fictional 30-day waste report</h1>
<section aria-labelledby="partial"><h2 id="partial">${observedSeconds} observed job-seconds</h2>
<p>These records cover only part of the request. The time shown includes retries.
Missing evidence leaves cost, authorship and estimated savings unknown. None of those fields can be read as zero.</p>
${evidenceList([...scope,
    ['Coverage', 'Partial. Only the first day has job records.'],
    ['Observed job time', `${observedSeconds} job-seconds`],
    ['Retry time included in observed job time', `${retrySeconds} job-seconds`],
    ['Flaky test identities', 'Unknown. Job retries alone cannot identify which tests, if any, are flaky.'],
    ['Time wasted on flaky tests', 'Unknown. Job retry time does not show how much time flaky tests wasted.'],
    ['Time spent on tests unrelated to the change', 'Unknown. These records do not map changes to tests.'],
    ['Whole-window job time', 'Unknown. The other 29 days have no coverage.'],
    ...unavailable,
  ])}
</section>
<section aria-labelledby="empty"><h2 id="empty">Verified-empty control</h2>
${evidenceList([...scope,
    ['Coverage', 'Complete. The full requested window was checked.'],
    ['Observed jobs', '0 jobs'],
    ...unavailable,
  ])}
</section></main></html>`;
}

if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href) {
  console.log(renderFixture());
}
