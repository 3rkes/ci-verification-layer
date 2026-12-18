import { ReadJobs } from '../../../adapters/ci/auditattemptjobs/jobs.mjs'

const start = '2026-11-18T16:55:00.000Z'
const end = '2026-12-18T16:55:00.000Z'
const positive = n => Number.isSafeInteger(n) && n > 0

// Each snapshot is already net of previous shared usage. Never reserve
// against remaining alone, which could spend the final fifth of the limit.
function available(snapshot) {
  const { limit, remaining } = snapshot ?? {}
  if (!positive(limit) || !Number.isSafeInteger(remaining) ||
      remaining < 0 || remaining > limit) return NaN
  return remaining - Math.ceil(limit / 5)
}

// One in-memory shared ledger per synthetic exercise. No reset or expansion
// operation. A failed traversal also consumes the pilot slot.
export function createLedger() {
  let claimed = false
  let attempts = 0
  const stop = reason => ({ attempts, complete: false, reason, jobs: [] })

  return function simulate(plan, responses) {
    try {
      if (claimed) return stop('review-required')
      if (plan?.enabled !== true || plan.teamOnlyVerified !== true ||
          plan.coverageReviewed !== true || plan.sharedAccounting !== true ||
          !positive(plan.repository) || !positive(plan.windows) || plan.windows > 3)
        return stop('blocked')

      const { repository, team, origin } = plan.limits ?? {}
      let budget = Math.min(available(repository), available(team), available(origin))
      if (!Number.isFinite(budget)) return stop('unknown-budget')
      if (budget <= 0) return stop('reserve')

      const scope = plan.scope
      if (!Array.isArray(scope) || !scope.length ||
          scope.some(item => item.repository_id !== plan.repository || typeof item.older !== 'boolean'))
        return stop('scope')
      ReadJobs(scope, []) // Check unique, valid parent keys before charging.
      claimed = true
      const pages = []
      const older = []
      let stream = 0
      let next = 1
      let total
      const streams = ['runs', 'pulls', 'older', ...scope.map(() => 'jobs')]
      for (const response of responses) {
        if (attempts >= budget) return stop('reserve')
        attempts++
        if (response.status !== 'ok') {
          switch (response.status) {
            case 'denied': return stop('denied')
            case 'throttled': return stop('throttled')
            case 'unknown-budget': return stop('unknown-budget')
            default: return stop('failed')
          }
        }
        // A post-attempt observation can tighten the original ceiling,
        // never replenish it. Explicit uncertainty stops even on the last page.
        if ('limits' in response) {
          for (const key of ['repository', 'team', 'origin']) {
            const left = available(response.limits?.[key])
            if (!Number.isFinite(left)) return stop('unknown-budget')
            if (left < 0) return stop('reserve')
            budget = Math.min(budget, attempts + left)
          }
        }
        const page = response.page
        if (stream >= streams.length || response.kind !== streams[stream] ||
            page.page !== next || !positive(page.page_count) ||
            (next > 1 && page.page_count !== total) || response.truncated !== false)
          return stop('pagination')
        total = page.page_count
        if (response.kind === 'older') {
          if (response.parentsAvailable !== true || !Array.isArray(page.parents))
            return stop('older-parent')
          older.push(...page.parents)
          if (next === total && scope.some(item => item.older === true &&
              !older.some(parent => parent.repository_id === item.repository_id &&
                parent.run_id === item.run_id && parent.run_attempt === item.run_attempt)))
            return stop('older-parent')
        }
        if (response.kind === 'jobs') {
          const parent = scope[stream - 3]
          if (page.repository_id !== parent.repository_id || page.run_id !== parent.run_id ||
              page.run_attempt !== parent.run_attempt) return stop('scope')
          pages.push(page)
        }
        if (next === total) {
          stream++
          next = 1
        } else next++
      }
      if (stream !== streams.length) return stop('pagination')
      const inventories = ReadJobs(scope, pages)
      if (inventories.some(item => !item.complete)) return stop('incomplete')
      const jobs = []
      for (const job of inventories.flatMap(item => item.jobs)) {
        if (!job.started_at || !job.completed_at) return stop('incomplete')
        if (job.started_at >= start && job.started_at < end) jobs.push(job)
      }
      return { attempts, complete: true, jobs }
    } catch {
      return stop('invalid-fixture')
    }
  }
}
