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
        const outcomes = { passed: 'passed', failed: 'failed', skipped: test.options.mode === 'todo' ? 'todo' : 'skipped' }
        const name = events.exactName(names, occurrences)
        events.record('vitest', test.project.name, module.moduleId, name, outcomes[result.state])
      }
    } catch {
      // Leave the runner's own result and exit status alone.
    }
  }
}
