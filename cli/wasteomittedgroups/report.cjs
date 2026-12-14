const roster = ['w01', 'w02', 'w03']
const scope = 's01'

// Independent observations bind each subtotal to its original workflow.
const evidence = [
  { scope, workflow: 'w01', minutes: 7 },
  { scope, workflow: 'w02', minutes: 0 }
]

function report(proof = { scope, workflows: roster }, claims = evidence) {
  const exact = proof?.scope === scope && Array.isArray(proof.workflows)
    && proof.workflows.length === roster.length
    && roster.every(id => proof.workflows.includes(id))

  const groups = roster.map(workflow => {
    const rows = claims.filter(row => row?.scope === scope && row.workflow === workflow)
    const source = evidence.find(row => row.workflow === workflow)
    const minutes = source && rows.length === 1 && rows[0].minutes === source.minutes
      ? source.minutes : null
    return { workflow, minutes, status: minutes === null ? 'unresolved' : 'observed' }
  })

  return {
    scope, expectedGroups: exact ? roster.length : null,
    observedGroups: groups.filter(row => row.status === 'observed').length,
    status: 'partial', totalMinutes: null, groups
  }
}

function render(result) {
  return [
    `Scope ${result.scope} | ${result.status} | expected groups ${result.expectedGroups ?? 'unknown'} | observed groups ${result.observedGroups}`,
    ...result.groups.map(row => `${row.workflow} | ${row.status} | minutes ${row.minutes ?? 'unknown'}`),
    'Total minutes ' + (result.totalMinutes ?? 'unknown')
  ].join('\n')
}

module.exports = { report, render }
if (require.main === module) {
  const result = report()
  console.log(process.argv[2] === '--json' ? JSON.stringify(result) : render(result))
}
