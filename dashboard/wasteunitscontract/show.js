import { fixture, readable, report } from './report.js';

const view = report(fixture);
console.log(process.argv.includes('--json') ? JSON.stringify(view, null, 2) : readable(view));
