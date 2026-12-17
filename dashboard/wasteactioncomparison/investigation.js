import { isUtf8 } from 'node:buffer';
import { readFileSync } from 'node:fs';
import { isDeepStrictEqual } from 'node:util';

function fixture(name) {
  return JSON.parse(readFileSync(new URL(name, import.meta.url), 'utf8'));
}

function parseReview(bytes) {
  if (!isUtf8(bytes)) return null;
  try {
    return JSON.parse(bytes.toString('utf8'));
  } catch (error) {
    if (error instanceof SyntaxError) return null;
    throw error;
  }
}

const [format = 'text', recordFile] = process.argv.slice(2);
if (!['text', 'json'].includes(format) || process.argv.length > 4) {
  throw new Error('Usage: node investigation.js [text|json] [run-equivalence.json]');
}

const jobs = fixture('jobs.json');
const report = {
  title: 'Synthetic job investigation',
  jobs,
  action: 'Compare the triggers for these two job records.'
};
if (recordFile) {
  const record = parseReview(readFileSync(recordFile));
  const runs = jobs.map(({run, attempt}) => ({run, attempt}));
  if (record?.finding === 'equivalent' && typeof record.id === 'string' &&
      record.id.isWellFormed() &&
      /[^\p{White_Space}\p{Cc}\p{Cf}\p{Default_Ignorable_Code_Point}\u2800]/u.test(record.id) &&
      !/[\r\n\v\f\u0085\u2028\u2029]/.test(record.id) &&
      (isDeepStrictEqual(record.runs, runs) || isDeepStrictEqual(record.runs, [...runs].reverse()))) {
    report.finding = `Duplicate run work established by ${record.id}.`;
  }
}

if (format === 'json') {
  console.log(JSON.stringify(report, null, 2));
} else {
  console.log(report.title);
  for (const {name, run, attempt, job, event, ref} of jobs) {
    console.log(`${name} | ${run} attempt ${attempt} | ${job} | ${event} ${ref}`);
  }
  console.log(report.action);
  if (report.finding) console.log(report.finding);
}
