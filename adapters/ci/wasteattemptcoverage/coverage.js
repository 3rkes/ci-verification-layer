// The roster is the synthetic scope contract, independent of returned evidence.
const roster = [
  ['original', ['first', 'second']],
  ['retry', ['first']],
];

export function fixturePage(attempt, page) {
  const records = {
    original: {
      first: { work: 3, next: 'second' },
      second: { work: 5, next: null },
    },
    retry: { first: { work: 2, next: null } },
  };
  return { attempt, page, ...records[attempt][page] };
}

export function walk(allowance, read = fixturePage) {
  if (!Number.isSafeInteger(allowance) || allowance < 0) {
    throw new RangeError('Expected a nonnegative integer request allowance');
  }
  const requests = [];
  const attempts = {};
  let remaining = allowance;
  let observedWork = 0;
  for (const [attempt, pages] of roster) {
    const result = { coverage: 'missing', observedWork: null, confirmedPages: [] };
    attempts[attempt] = result;
    for (const [index, page] of pages.entries()) {
      if (remaining === 0) break;
      remaining -= 1;
      requests.push({ attempt, page });
      result.coverage = 'partial';
      const record = read(attempt, page);
      if (record?.attempt !== attempt || record.page !== page ||
          !Number.isSafeInteger(record.work) || record.work < 0) break;
      result.confirmedPages.push(page);
      result.observedWork = (result.observedWork ?? 0) + record.work;
      observedWork += record.work;
      const next = pages[index + 1] ?? null;
      if (record.next !== next) break;
      if (next === null) result.coverage = 'complete';
    }
  }
  const complete = Object.values(attempts).every(a => a.coverage === 'complete');
  return { requests, remaining, attempts, observedWork,
    coverage: complete ? 'complete' : 'unknown', totalWork: complete ? observedWork : null };
}
