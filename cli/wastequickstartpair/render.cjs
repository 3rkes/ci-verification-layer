const fs = require('node:fs');
const path = require('node:path');

const fixtures = new Map([
  ['synthetic/alpha', [['2026-01-04T12:00:00.000Z', 7]]],
  ['synthetic/beta', [['2026-02-04T12:00:00.000Z', 7]]],
]);

function canonical(value) {
  const date = new Date(value);
  return Number.isFinite(date.getTime()) && date.toISOString() === value &&
    /^\d{4}-/.test(value);
}

function run(args) {
  const [root, repo, start, end] = args;
  if (args.length !== 4 || !root || !fixtures.has(repo) ||
      !canonical(start) || !canonical(end) || start >= end) {
    throw new Error('Expected output root, known synthetic repo, UTC start and later UTC end');
  }

  const minutes = fixtures.get(repo)
    .filter(([time]) => start <= time && time < end)
    .reduce((total, [, value]) => total + value, 0);
  fs.mkdirSync(root, { recursive: true });
  const dir = fs.mkdtempSync(path.join(path.resolve(root), 'run-'));
  const invocation = path.basename(dir);
  const report = { invocation, repo, start, end, minutes };
  const readable = [
    'Synthetic waste report', 'Invocation: ' + invocation, 'Repository: ' + repo,
    'UTC interval: [' + start + ', ' + end + ')', 'Subtotal: ' + minutes + ' minutes', '',
  ].join('\n');
  try {
    for (const [name, body] of [
      ['report.txt', readable], ['report.json', JSON.stringify(report, null, 2) + '\n'],
    ]) {
      const target = path.join(dir, name);
      fs.writeFileSync(target, body, { flag: 'wx' });
      if (fs.readFileSync(target, 'utf8') !== body) throw new Error('Incomplete artifact');
    }
  } catch (error) {
    fs.rmSync(dir, { recursive: true });
    throw error;
  }
  console.log(dir);
}

try {
  run(process.argv.slice(2));
} catch (error) {
  console.error(error.message);
  process.exitCode = 1;
}
