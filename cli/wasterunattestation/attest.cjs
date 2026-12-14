const { readFileSync } = require('node:fs');

function matches(receipt, role, invocation, scope) {
  return receipt?.kind === role && receipt.invocation === invocation &&
    receipt.scope === scope && receipt.current === true;
}

function attest(args) {
  const [invocation, scope, capturePath, eventPath] = args;
  if (args.length !== 4 || !invocation.trim() || !scope.trim()) return null;
  const capture = JSON.parse(readFileSync(capturePath, 'utf8'));
  const event = JSON.parse(readFileSync(eventPath, 'utf8'));
  if (!matches(capture, 'capture', invocation, scope) ||
      !matches(event, 'elapsed', invocation, scope) || event.timer !== 'synthetic-complete') return null;

  return {
    verdict: capture.accepted === true ? 'pass' : 'fail',
    elapsedEvent: 'synthetic-complete'
  };
}

let result;
try {
  result = attest(process.argv.slice(2));
} catch {
  // Even parser errors and filesystem paths can contain protected input.
}
result ??= { verdict: 'fail', elapsedEvent: 'unmeasured' };
process.stdout.write(JSON.stringify(result) + '\n');
if (result.verdict === 'fail') process.exitCode = 1;
