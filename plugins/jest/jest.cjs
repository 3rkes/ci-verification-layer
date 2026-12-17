const { record } = require('./events.cjs')
const { loadIdMap } = require('./id-map.cjs')
const outcomes = { passed: 'passed', failed: 'failed', pending: 'skipped',
  skipped: 'skipped', disabled: 'skipped', todo: 'skipped' }
const title = item => [...item.ancestorTitles, item.title]
const fileKey = test => JSON.stringify([test.context.config.id, test.path])

module.exports = class JestReporter {
  mapping = loadIdMap('jest')
  attempts = new Map()

  onTestCaseResult(test, item) {
    try {
      if (!this.mapping || item.wouldRun) return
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
      const counts = new Map()
      for (const item of result.testResults) {
        const label = JSON.stringify(title(item))
        counts.set(label, (counts.get(label) || 0) + 1)
      }
      for (const item of result.testResults) {
        if (item.wouldRun) continue
        const names = title(item)
        const label = JSON.stringify(names)
        if (counts.get(label) !== 1) continue
        const attempts = cases?.get(label)
        for (const entry of attempts || []) {
          if (entry.invocations >= item.invocations) continue
          record(this.mapping, 'jest', project, result.testFilePath, names, outcomes[entry.status],
            entry.invocations, entry.duration, entry.observed)
        }
        const outcome = outcomes[item.status]
        const skipped = outcome === 'skipped'
        record(this.mapping, 'jest', project, result.testFilePath, names, outcome,
          skipped ? 1 : item.invocations, skipped ? 0 : item.duration, new Date().toISOString())
      }
    } catch { /* Leave the native result intact on reporter or sink failure. */ }
  }
}
