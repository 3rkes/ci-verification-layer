import { pathToFileURL } from 'node:url';

// One entry per fictional job attempt. null marks an absent duration.
const cases = {
  partial: [2, 4, null],
  zero: [0],
  unavailable: [null],
  empty: []
};

function minutes(value) {
  return value === null ? 'Unavailable' : value + ' min';
}

export function render(name, format) {
  const attempts = cases[name];
  if (!Object.hasOwn(cases, name)) throw new Error('Unknown fixture');
  const timed = attempts.filter(value => value !== null);
  const total = timed.reduce((sum, value) => sum + value, 0);
  const missing = attempts.length - timed.length;
  const rows = [
    ['Observed time', minutes(timed.length ? total : null)],
    ['Coverage', attempts.length === 0 ? 'Unknown' : missing ? 'Open duration gap' : 'Complete'],
    ['Attempts', String(attempts.length)],
    ['Timed', String(timed.length)],
    ['Missing duration', String(missing)]
  ];
  if (missing && timed.length) {
    // Model one average timed attempt for each missing duration.
    rows.push(['Estimated total (modeled)', minutes(total / timed.length * attempts.length)]);
  }
  if (format === 'text') {
    return rows.map(([label, value]) => label + '\n' + value).join('\n');
  }
  if (format !== 'html') throw new Error('Unknown format');
  return '<!doctype html><html lang="en"><meta charset="utf-8">' +
    '<meta name="viewport" content="width=device-width,initial-scale=1">' +
    '<title>Waste report</title><main><h1>Waste report</h1><dl>' +
    rows.map(([label, value]) => '<dt>' + label + '</dt><dd>' + value + '</dd>').join('') +
    '</dl></main></html>';
}

if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href) {
  console.log(render(process.argv[2] ?? 'partial', process.argv[3] ?? 'text'));
}
