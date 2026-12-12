const { record, exactName } = require('./events.cjs')
const outcomes = { passed: 'passed', failed: 'failed', pending: 'skipped',
  skipped: 'skipped', disabled: 'skipped', todo: 'todo' }

module.exports = class JestReporter {
  onTestResult(test, result) {
    try {
      const project = test.context.config.displayName?.name || ''
      const occurrences = new Map()
      for (const item of result.testResults) {
        const name = exactName([...item.ancestorTitles, item.title], occurrences)
        record('jest', project, result.testFilePath, name, outcomes[item.status])
      }
    } catch {
      // Reporting is best effort, including malformed runner data and sink failures.
    }
  }
}
