// Offline fixture executable. All timestamps are seconds on one synthetic clock.
import { readFileSync } from 'node:fs';

const input = JSON.parse(readFileSync(new URL('./synthetic.json', import.meta.url)));
const duration = interval => interval.end - interval.start;
const remaining = input.tests.find(test => test.name === input.remainingTest);
const work = input.tests.reduce((sum, test) => sum + duration(test), 0);

const report = {
  source: input.source,
  observed: {
    jobWallSeconds: duration(input.job),
    testWorkSeconds: work,
    retryWallSeconds: duration(input.retry),
    billedMinutes: 'unknown',
  },
  workOnlyModel: {
    testWorkSeconds: duration(remaining),
    testWorkReductionSeconds: work - duration(remaining),
    jobWallSeconds: 'unknown',
  },
  fixedScheduleModel: {
    jobWallSeconds: remaining.end - input.job.start,
  },
};
console.log(JSON.stringify(report, null, 2));
