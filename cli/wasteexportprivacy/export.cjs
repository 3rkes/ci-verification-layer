const { readFileSync } = require('node:fs');

try {
  const [format] = process.argv.slice(2);
  if (process.argv.length !== 3 || !['text', 'json'].includes(format)) {
    throw new Error();
  }

  const { jobs } = JSON.parse(readFileSync(0, 'utf8'));
  if (!Array.isArray(jobs)) throw new Error();

  let totalSeconds = 0;
  for (const { durationSeconds } of jobs) {
    if (!Number.isSafeInteger(durationSeconds) || durationSeconds < 0) throw new Error();
    totalSeconds += durationSeconds;
    if (!Number.isSafeInteger(totalSeconds)) throw new Error();
  }

  const report = { jobCount: jobs.length, totalSeconds };
  const artifact = format === 'json'
    ? JSON.stringify(report)
    : `Jobs: ${report.jobCount}\nTotal seconds: ${report.totalSeconds}`;
  process.stdout.write(artifact + '\n');
} catch {
  process.stderr.write('Invalid fixture input.\n');
  process.exitCode = 1;
}
