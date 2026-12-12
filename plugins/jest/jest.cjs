const { record, exactName } = require('./events.cjs')
const outcomes = { passed: 'passed', failed: 'failed', pending: 'skipped',
  skipped: 'skipped', disabled: 'skipped', todo: 'skipped' }
const title = item => [...item.ancestorTitles, item.title]
const fileKey = test => JSON.stringify([test.context.config.id, test.path])

module.exports = class JestReporter {
  attempts = new Map()

  onTestCaseResult(test, item) {
    try {
      if (item.wouldRun) return
      const key = fileKey(test)
      if (!this.attempts.has(key)) this.attempts.set(key, new Map())
      const cases = this.attempts.get(key)
      const name = JSON.stringify(title(item))
      if (!cases.has(name)) cases.set(name, [])
      cases.get(name).push({ status: item.status, invocations: item.invocations,
        duration: item.duration, observed: new Date().toISOString() })
    } catch { /* Best effort. */ }
  }

  onTestResult(test, result) {
    try {
      const key = fileKey(test)
      const cases = this.attempts.get(key)
      this.attempts.delete(key)
      const project = test.context.config.displayName?.name || ''
      const occurrences = new Map()
      const counts = new Map()
      for (const item of result.testResults) {
        const label = JSON.stringify(title(item))
        counts.set(label, (counts.get(label) || 0) + 1)
      }
      for (const item of result.testResults) {
        if (item.wouldRun) continue
        const names = title(item)
        const label = JSON.stringify(names)
        const name = exactName(names, occurrences)
        // Intermediate callbacks with identical titles cannot be joined exactly.
        const attempts = counts.get(label) === 1 && cases?.get(label)
        for (const entry of attempts || []) {
          if (entry.invocations >= item.invocations) continue
          record('jest', project, result.testFilePath, name, outcomes[entry.status],
            entry.invocations, entry.duration, entry.observed)
        }
        const outcome = outcomes[item.status]
        const skipped = outcome === 'skipped'
        record('jest', project, result.testFilePath, name, outcome,
          skipped ? 1 : item.invocations, skipped ? 0 : item.duration, new Date().toISOString())
      }
    } catch { /* Leave the native result intact on reporter or sink failure. */ }
  }
}
