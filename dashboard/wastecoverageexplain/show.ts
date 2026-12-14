import { fixtures } from './fixtures.ts';
import { render } from './report.ts';

for (const [title, summary] of Object.entries(fixtures)) {
  console.log(title + '\n' + render(summary) + '\n');
}
