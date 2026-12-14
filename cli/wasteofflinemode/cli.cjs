'use strict';

const args = process.argv.slice(2);
if (args.length === 2 && args[0] === '--local' && args[1] === 'synthetic.json') {
  const fixture = require('./synthetic.json');
  process.stdout.write(JSON.stringify({ source: fixture.kind, runs: fixture.runs.length }) + '\n');
} else {
  process.stderr.write('Expected --local synthetic.json\n');
  process.exitCode = 2;
}
