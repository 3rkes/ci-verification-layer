// Authored job records for a single fictional change.
const runs = [
  { id: 'ash', job: 'index-check' },
  { id: 'elm', job: 'index-check' },
  { id: 'oak', job: 'format-check' }
];
const args = process.argv.slice(2);
const [scenario, format] = args;
if (args.length !== 2 ||
    !['verified', 'unknown', 'unverified'].includes(scenario) ||
    !['text', 'json'].includes(format)) {
  console.error('Usage: node cue.js verified|unknown|unverified text|json');
  process.exit(1);
}

const matches = runs.filter(run => run.job === 'index-check');
const report = {
  investigation: 'Compare the triggers for index-check on the fictional Alder change.',
  evidence: matches.map(run => run.id),
  limit: 'Matching job names alone cannot establish that the work was redundant or safe to skip.',
  denominator: scenario
};
// Only the verified scenario attests that the roster covers the whole change.
if (scenario === 'verified') {
  report.observation = { matchingExecutions: matches.length, totalJobExecutions: runs.length };
}

if (format === 'json') {
  console.log(JSON.stringify(report, null, 2));
} else {
  console.log(report.investigation);
  console.log('Fixture job records:', report.evidence.join(', '));
  console.log('Denominator:', report.denominator);
  if (report.observation) {
    console.log('index-check accounted for', report.observation.matchingExecutions,
      'of', report.observation.totalJobExecutions, 'job executions on this change.');
  }
  console.log(report.limit);
}
