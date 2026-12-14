// One fictional report. Each attempt owns its two record slots.
class FixtureStore {
  #attempts = []

  append(summary, detail, { interruptAfterSummary = false } = {}) {
    const generation = this.#attempts.length + 1
    const records = new Map()
    this.#attempts.push({ generation, records })
    records.set('summary', summary)
    if (interruptAfterSummary) return
    records.set('detail', detail)
  }

  read() {
    const complete = ({ records }) => records.has('summary') && records.has('detail')
    const latest = this.#attempts.at(-1)
    const visible = this.#attempts.findLast(complete)
    return {
      latestAttempt: latest ? {
        generation: latest.generation,
        status: complete(latest) ? 'complete' : 'incomplete'
      } : null,
      latestComplete: visible ? {
        generation: visible.generation,
        ...Object.fromEntries(visible.records)
      } : null
    }
  }
}

if (require.main === module) {
  const store = new FixtureStore()
  for (const generation of [1, 2, 3]) {
    store.append('summary-' + generation, 'detail-' + generation, {
      interruptAfterSummary: generation === 2
    })
    console.log(JSON.stringify(store.read()))
  }
}

module.exports = { FixtureStore }
