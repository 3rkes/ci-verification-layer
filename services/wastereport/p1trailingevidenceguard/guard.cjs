// Synthetic P1 framing control. Preserve the accepted specimen's bytes.
const fs = require('node:fs');
const { isUtf8 } = require('node:buffer');

function accept(input) {
  if (!isUtf8(input)) throw new Error('Invalid UTF-8');
  const value = JSON.parse(input.toString('utf8'));
  if (value === null || typeof value !== 'object' || Array.isArray(value)) {
    throw new Error('Expected one object');
  }
  return input;
}

if (require.main === module) {
  try {
    process.stdout.write(accept(fs.readFileSync(0)));
  } catch {
    process.exitCode = 1;
  }
}
