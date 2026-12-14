import { mkdirSync, mkdtempSync, readFileSync, writeFileSync } from 'node:fs';
import { basename, join, resolve } from 'node:path';

// JSON.parse has validated the grammar. Track nesting and consume whole strings
// so punctuation inside a string cannot change which object owns a key.
function hasDuplicateVersion(source) {
  let depth = 0;
  let seen = false;
  for (let i = 0; i < source.length; i++) {
    const ch = source[i];
    if (ch === '{' || ch === '[') depth++;
    if (ch === '}' || ch === ']') depth--;
    if (ch !== '"') continue;

    const start = i;
    while (source[++i] !== '"') {
      if (source[i] === '\\') i++;
    }
    if (depth !== 1) continue;
    let next = i + 1;
    while (/\s/.test(source[next] ?? '')) next++;
    if (source[next] !== ':') continue;
    if (JSON.parse(source.slice(start, i + 1)) !== 'schemaVersion') continue;
    if (seen) return true;
    seen = true;
  }
  return false;
}

function run(input, output) {
  const source = readFileSync(input, 'utf8');
  const capture = JSON.parse(source);
  if (hasDuplicateVersion(source)) return 'ambiguous capture version';
  const version = capture?.schemaVersion;
  if (!Number.isSafeInteger(version) || version < 1) return 'invalid capture version';
  if (version !== 1) return 'unsupported capture version';

  const minutes = capture.observedMinutes;
  if (!Number.isSafeInteger(minutes) || minutes < 0) return 'invalid observed minutes';
  mkdirSync(output, { recursive: true });
  const dir = mkdtempSync(join(resolve(output), 'run-'));
  const invocation = basename(dir);
  const report = { scope: 'synthetic fixture', invocation, observedMinutes: minutes, fullMinutes: null };
  writeFileSync(join(dir, 'report.json'), JSON.stringify(report) + '\n', { flag: 'wx' });
  writeFileSync(join(dir, 'report.txt'), [
    report.scope, invocation, `Observed minutes: ${minutes}`, 'Full minutes: unknown', ''
  ].join('\n'), { flag: 'wx' });
  console.log(dir);
}

let reason;
try {
  reason = run(process.argv[2], process.argv[3]);
} catch {
  reason = 'capture or output unavailable';
}
if (reason) {
  console.error(reason);
  process.exitCode = 1;
}
