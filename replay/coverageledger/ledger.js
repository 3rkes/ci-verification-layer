import { readFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';

const runners = ['jest', 'vitest', 'pytest', 'go test'];

export function ledger(rows) {
  const report = Object.fromEntries(runners.map(runner => [runner, {
    surveyed: 0, eligible: 0, excluded: 0, unassessed: 0, unsurveyed: 0, reasons: {}
  }]));
  const seen = new Map();
  for (const row of rows) {
    const [runner, id, surveyed, assessment] = row;
    if (row.length !== 4 || !runners.includes(runner) || typeof id !== 'string' ||
        !id.trim() || typeof surveyed !== 'boolean' || (!surveyed && assessment !== null) ||
        !(assessment === null || (typeof assessment === 'string' && assessment.trim()))) {
      throw new Error('invalid fixture record');
    }
    const key = JSON.stringify([runner, id]);
    const value = JSON.stringify([surveyed, assessment]);
    if (seen.has(key)) {
      if (seen.get(key) !== value) throw new Error('conflicting records for ' + key);
      continue;
    }
    seen.set(key, value);
    const totals = report[runner];
    if (!surveyed) {
      totals.unsurveyed++;
      continue;
    }
    totals.surveyed++;
    if (assessment === null) totals.unassessed++;
    else if (assessment === 'complete') totals.eligible++;
    else {
      totals.excluded++;
      Object.defineProperty(totals.reasons, id, { value: assessment, enumerable: true });
    }
  }
  return report;
}

if (process.argv[1] === fileURLToPath(import.meta.url)) {
  const rows = JSON.parse(readFileSync(new URL('./fixture.json', import.meta.url), 'utf8'));
  console.log(JSON.stringify(ledger(rows), null, 2));
}
