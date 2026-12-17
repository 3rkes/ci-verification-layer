import { isUtf8 } from 'node:buffer';
import { readFileSync } from 'node:fs';
import { isDeepStrictEqual } from 'node:util';

function fixture(name) {
  return JSON.parse(readFileSync(new URL(name, import.meta.url), 'utf8'));
}

// Once JSON syntax is valid, only strings followed by a colon are keys.
// Consume whole strings so quoted punctuation cannot change object scope.
function hasRepeatedFields(source) {
  const objects = [];
  for (const [token, key] of source.matchAll(/[{}]|("(?:[^"\\]|\\.)*")\s*:?/g)) {
    if (token === '{') objects.push(new Set());
    else if (token === '}') objects.pop();
    else if (token.endsWith(':')) {
      const fields = objects.at(-1);
      const name = JSON.parse(key);
      if (fields.has(name)) return true;
      fields.add(name);
    }
  }
  return false;
}

function parseAttempt(key, value, context) {
  if (key !== 'attempt' || typeof value !== 'number') return value;
  if (!Number.isSafeInteger(value) || value <= 0) return null;

  // The parsed number may have rounded. Check the original decimal point
  // after applying the exponent against the last nonzero digit.
  const [mantissa, exponent = '0'] = context.source.split(/[eE]/);
  const [whole, fraction = ''] = mantissa.split('.');
  const digits = whole + fraction;
  const point = whole.length + Number(exponent);
  return /[1-9]/.test(digits.slice(Math.max(0, point))) ? null : value;
}

function parseReview(bytes) {
  if (!isUtf8(bytes)) return null;
  try {
    const source = bytes.toString('utf8');
    const review = JSON.parse(source, parseAttempt);
    return hasRepeatedFields(source) ? null : review;
  } catch (error) {
    if (error instanceof SyntaxError || error instanceof RangeError) return null;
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
