import { pathToFileURL } from 'node:url';

// All identifiers and UTC instants below are invented.
const scope = {
  repository: 'synthetic/rehearsal',
  start: '2026-04-01T00:00:00Z',
  end: '2026-05-01T00:00:00Z',
};

function job(workflow, run, attempt, id, started, seconds) {
  return { workflow, run, attempt, id, started, seconds };
}

export function capture() {
  const first = job('build', 'b1', 1, 'compile', scope.start, 60);
  return {
    ...scope,
    pages: [
      { cursor: 'first', next: 'second', jobs: [
        first,
        job('build', 'b1', 1, 'lint', scope.start, 25),
      ] },
      { cursor: 'second', next: 'third', jobs: [
        { ...first },
        job('build', 'b1', 2, 'compile', '2026-04-02T01:00:00Z', 30),
        job('build', 'b1', 2, 'lint', '2026-04-02T01:00:00Z', 10),
      ] },
      { cursor: 'third', next: 'last', jobs: [
        job('check', 'c1', 1, 'unit', '2026-04-16T00:00:00Z', 45),
        job('audit', 'a1', 1, 'scan', '2026-04-30T23:59:59Z', 0),
        job('check', 'c2', 1, 'unit', scope.end, 90),
      ] },
      { cursor: 'last', next: null, exhausted: true, jobs: [] },
    ],
  };
}

if (process.argv[1] && pathToFileURL(process.argv[1]).href === import.meta.url) process.stdout.write(JSON.stringify(capture()) + '\n');
