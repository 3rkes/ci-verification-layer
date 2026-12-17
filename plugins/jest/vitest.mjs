import events from './events.cjs'

import idMap from './id-map.cjs'

export default class VitestReporter {
  mapping = idMap.loadIdMap('vitest')

  onTestModuleEnd(module) {
    try {
      if (!this.mapping) return
      const cases = new Map()
      for (const test of module.children.allTests()) {
        const names = [test.name]
        for (let parent = test.parent; parent.type === 'suite'; parent = parent.parent) {
          names.unshift(parent.name)
        }
        const key = JSON.stringify(names)
        cases.set(key, cases.has(key) ? null : { test, names })
      }
      for (const entry of cases.values()) {
        if (!entry) continue
        const { test, names } = entry
        const result = test.result()
        const outcomes = { passed: 'passed', failed: 'failed', skipped: 'skipped' }
        const timing = test.diagnostic()
        // Diagnostics for a retried/repeated case accumulate all attempts.
        if (timing?.retryCount || timing?.repeatCount) continue
        const unexecuted = ['skip', 'todo'].includes(test.options.mode) && !timing
        events.record(this.mapping, 'vitest', test.project.name, module.moduleId, names, outcomes[result.state],
          1, unexecuted ? 0 : timing?.duration, new Date().toISOString())
      }
    } catch {
      // Leave the runner's own result and exit status alone.
    }
  }
}
