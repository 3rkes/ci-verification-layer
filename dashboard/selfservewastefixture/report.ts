import { readFileSync } from 'node:fs';

type Job = {
  repo_id: string; run_id: string; run_attempt_id: string; job_id: string;
  status: string; started_at: string; ended_at: string | null; runner_category: string;
};
type Page = { records: Job[]; state: string; reason: string | null };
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

// The committed transcript contains one exact redelivery and no conflicting identities.
function panel(name: string, history: Page[]): string {
  const terminal = history[history.length - 1];
  const exhaustive = terminal.state === 'complete';
  const jobs = new Map<string, Job>();
  for (const page of history) {
    for (const job of page.records) {
      jobs.set(JSON.stringify([job.repo_id, job.run_id, job.run_attempt_id, job.job_id]), job);
    }
  }

  let seconds = 0, timed = 0, priced = 0, modeledMinutes = 0;
  for (const job of jobs.values()) {
    if (job.status !== 'completed' || job.ended_at === null) continue;
    const elapsed = (Date.parse(job.ended_at) - Date.parse(job.started_at)) / 1000;
    if (!(elapsed >= 0)) continue;
    timed++;
    seconds += elapsed;
    if (job.runner_category === 'linux') {
      priced++;
      modeledMinutes += Math.ceil(elapsed / 60);
    }
  }

  const empty = exhaustive && jobs.size === 0;
  const denominator = exhaustive ? String(jobs.size) : 'unknown';
  const durationKnown = timed > 0 || empty;
  const priceKnown = priced > 0 || empty;
  const durationScope = exhaustive && timed === jobs.size ? 'total' : 'partial subtotal';
  const priceScope = exhaustive && priced === jobs.size ? 'total' : 'partial subtotal';
  return [
    'History — ' + name + (terminal.reason ? ' (' + terminal.reason + ')' : ''),
    'Observed job attempts / window attempts: ' + jobs.size + ' / ' + denominator,
    'Observed runtime: ' + (durationKnown ? seconds + ' s (' + durationScope + ')' : 'unknown'),
    'Timed / observed attempts: ' + timed + ' / ' + jobs.size,
    'Observed attempts with unknown duration: ' + (jobs.size - timed),
    'Estimated runner cost: ' + (priceKnown ? 'USD ' + (modeledMinutes * 0.008).toFixed(3) + ' (' + priceScope + ')' : 'unknown'),
    'Priced / observed attempts: ' + priced + ' / ' + jobs.size
  ].join('\n');
}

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
