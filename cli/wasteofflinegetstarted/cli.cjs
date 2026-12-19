'use strict'
const fs = require('node:fs')

function fail(message) {
  process.stderr.write(message + '\n')
  process.exit(1)
}

if (process.argv.length !== 3) fail('Usage: node cli.cjs LOCAL_INPUT')
let raw
try {
  raw = fs.readFileSync(process.argv[2], 'utf8')
} catch {
  fail('Local input is missing or unreadable.')
}
let observation
try {
  observation = JSON.parse(raw)
} catch {
  fail('Invalid local observation.')
}
const minutes = observation?.observedWasteMinutes
if (!Number.isSafeInteger(minutes) || minutes < 0) fail('Invalid local observation.')
process.stdout.write(JSON.stringify({
  status: 'partial',
  observedWasteMinutes: minutes,
  totalWasteMinutes: null
}) + '\n')
