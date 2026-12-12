import events from './events.cjs'

export default class VitestReporter {
  onTestModuleEnd(module) {
    try {
      const occurrences = new Map()
      for (const test of module.children.allTests()) {
        const names = [test.name]
        for (let parent = test.parent; parent.type === 'suite'; parent = parent.parent) {
          names.unshift(parent.name)
        }
        const result = test.result()
        const outcomes = { passed: 'passed', failed: 'failed', skipped: 'skipped' }
        const name = events.exactName(names, occurrences)
        const timing = test.diagnostic()
        // Diagnostics for a retried/repeated case accumulate all attempts.
        if (timing?.retryCount || timing?.repeatCount) continue
        const unexecuted = ['skip', 'todo'].includes(test.options.mode) && !timing
        events.record('vitest', test.project.name, module.moduleId, name, outcomes[result.state],
          1, unexecuted ? 0 : timing?.duration, new Date().toISOString())
      }
    } catch {
      // Leave the runner's own result and exit status alone.
    }
  }
}
