const positive = n => Number.isSafeInteger(n) && n > 0

function key({ repository_id, run_id, run_attempt }) {
  if (![repository_id, run_id, run_attempt].every(positive)) {
    throw new TypeError('Invalid attempt scope')
  }
  return { repository_id, run_id, run_attempt }
}

function matches(row, attempt) {
  return row?.repository_id === attempt.repository_id &&
    row.run_id === attempt.run_id && row.run_attempt === attempt.run_attempt
}

// Fixtures use UTC seconds or milliseconds. Never round a higher precision input.
function timestamp(value) {
  if (value === null) return null
  if (typeof value !== 'string' ||
      !/^\d{4}-\d\d-\d\dT\d\d:\d\d:\d\d(?:\.\d{3})?Z$/.test(value)) return undefined
  const date = new Date(value)
  if (!Number.isFinite(date.valueOf())) return undefined
  const iso = date.toISOString()
  if (iso === value || iso.replace('.000Z', 'Z') === value) return iso
}

function execution(job, attempt) {
  if (!matches(job, attempt) || !positive(job.id)) return
  const created_at = timestamp(job.created_at)
  const started_at = timestamp(job.started_at)
  const completed_at = timestamp(job.completed_at)
  if (!created_at || started_at === undefined || completed_at === undefined ||
      (started_at && started_at < created_at) ||
      (completed_at && (!started_at || completed_at < started_at))) return
  return { ...attempt, id: job.id, created_at, started_at, completed_at }
}

function inventory(attempt, pages) {
  const seen = new Set()
  const rows = new Map()
  const total = pages[0]?.page_count
  let complete = positive(total)
  for (const page of pages) {
    if (!positive(page.page_count) || !positive(page.page) ||
        page.page > page.page_count || !Array.isArray(page.jobs)) {
      complete = false
      continue
    }
    if (page.page_count !== total || seen.has(page.page)) complete = false
    seen.add(page.page)
    for (const job of page.jobs) {
      const row = execution(job, attempt)
      if (!row) {
        complete = false
        if (matches(job, attempt) && positive(job.id)) rows.set(job.id, null)
        continue
      }
      const prior = rows.get(row.id)
      // A conflict stays rejected even if a later page repeats the first row.
      if (prior === null || (prior && (prior.created_at !== row.created_at ||
          prior.started_at !== row.started_at || prior.completed_at !== row.completed_at))) {
        rows.set(row.id, null)
        complete = false
      } else {
        rows.set(row.id, row)
      }
    }
  }
  return { ...attempt, complete: complete && seen.size === total,
    jobs: [...rows.values()].filter(Boolean).sort((a, b) => a.id - b.id) }
}

/**
 * Read one inventory per distinct requested (repository_id, run_id, run_attempt)
 * in scope order. Fixture envelopes carry the same keys, page (1-based),
 * page_count and jobs. Ignore out-of-scope envelopes. Each job repeats its
 * parent keys and carries a positive execution id. Return only those keys and
 * UTC created_at, started_at and completed_at (last two may be null).
 * Incomplete inventories retain unambiguous observations, never imply absence.
 */
export function ReadJobs(scope, fixturePages) {
  const attempts = new Map()
  for (const item of scope) {
    const attempt = key(item)
    const token = JSON.stringify(attempt)
    if (attempts.has(token)) throw new TypeError('Duplicate attempt scope')
    attempts.set(token, inventory(attempt, fixturePages.filter(p => matches(p, attempt))))
  }
  return [...attempts.values()]
}
