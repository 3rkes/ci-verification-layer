import { fixtures } from './fixtures.ts'
import { render } from './view.ts'

const example = process.argv[2] ?? 'complete'
if (example === 'complete' || example === 'partial' || example === 'missing') {
  process.stdout.write(render(fixtures[example]))
} else {
  process.stderr.write('Choose complete, partial, or missing.\n')
  process.exitCode = 1
}
