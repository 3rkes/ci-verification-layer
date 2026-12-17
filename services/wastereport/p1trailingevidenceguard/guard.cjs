// Synthetic P1 framing control. Preserve the accepted specimen's bytes.
const fs = require('node:fs');
const { isUtf8 } = require('node:buffer');

function accept(input) {
  if (!isUtf8(input)) throw new Error('Invalid UTF-8');
  const source = input.toString('utf8');
  const value = JSON.parse(source);
  if (value === null || typeof value !== 'object' || Array.isArray(value)) {
    throw new Error('Expected one object');
  }
  // JSON grammar is already valid. Decode each string token separately so
  // duplicate names cannot hide an earlier value in the parsed object.
  for (const [token] of source.matchAll(/"(?:[^"\\]|\\.)*"/g)) {
    if (!JSON.parse(token).isWellFormed()) throw new Error('Unpaired surrogate');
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
