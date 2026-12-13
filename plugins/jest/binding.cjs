const fs = require('node:fs')
const path = require('node:path')

const bindings = new WeakMap()
const scopeKeys = ['repo', 'head_sha', 'runner', 'inventory_id', 'decision_id',
  'pr', 'run_id', 'run_attempt_id']

function syncLookup(value) {
  const then = value?.then
  if (typeof then !== 'function') return value
  // Read `then` once and preserve its receiver. Rejecting or throwing during
  // assimilation is contained, and even a fulfilled lookup stays unusable.
  new Promise((resolve, reject) => {
    Reflect.apply(then, value, [resolve, reject])
  }).catch(() => {})
  return undefined
}

// The caller supplies trusted implementations. No environment variable or
// on-disk reporter configuration enables this path.
function withBinding(Reporter, sources) {
  return class extends Reporter {
    constructor(...args) {
      super(...args)
      const candidate = this.mapping
      this.mapping = undefined
      try {
        if (!candidate) return
        const checkout = syncLookup(sources.checkout())
        if (!checkout) return
        const { CVL_RUN_ID: run, CVL_ATTEMPT_ID: attempt } = process.env
        const decision = syncLookup(sources.lookupAttempt(run, attempt))
        if (!decision) return
        const scope = Object.freeze(Object.fromEntries(scopeKeys.map(k => [k, decision[k]])))
        if (!scopeKeys.every(k => typeof scope[k] === 'string' && scope[k].trim() &&
            scope[k].length <= 1024 && !/[\x00-\x1f\x7f]/u.test(scope[k]))) return
        if (scope.run_id !== run || scope.run_attempt_id !== attempt ||
            candidate.repo !== scope.repo || candidate.head_sha !== scope.head_sha ||
            checkout.repo !== scope.repo || checkout.head_sha !== scope.head_sha ||
            !path.isAbsolute(checkout.root) || fs.realpathSync(checkout.root) !== checkout.root ||
            checkout.root !== process.env.CVL_ROOT) return
        const inventory = syncLookup(sources.lookupInventory(scope.inventory_id))
        if (!inventory) return
        for (const key of ['repo', 'head_sha', 'runner', 'inventory_id']) {
          if (scope[key] !== inventory[key]) return
        }
        if (!(inventory.aliases instanceof Map) || inventory.aliases.size !== candidate.ids.size ||
            typeof sources.observe !== 'function') return
        const approved = new Map()
        for (const [native, alias] of candidate.ids) {
          if (inventory.aliases.get(native) !== alias) return
          approved.set(native, alias)
        }
        const mapping = Object.freeze({
          repo: scope.repo, head_sha: scope.head_sha,
          ids: Object.freeze({ get: native => approved.get(native) })
        })
        bindings.set(mapping, { scope, root: checkout.root, observe: sources.observe.bind(sources) })
        this.mapping = mapping
      } catch { /* Invalid or unavailable sources leave this instance disabled. */ }
    }
  }
}

module.exports = { withBinding, bindingFor: mapping => bindings.get(mapping) }
