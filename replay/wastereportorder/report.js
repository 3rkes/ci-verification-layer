import { readFileSync } from 'node:fs';

const groups = JSON.parse(readFileSync(new URL('./observations.json', import.meta.url)));
const measured = groups.filter(row => row.seconds !== null);
measured.sort((a, b) => b.seconds - a.seconds);
const unknown = groups.filter(row => row.seconds === null);
console.log(JSON.stringify({ measured, unknown }, null, 2));
