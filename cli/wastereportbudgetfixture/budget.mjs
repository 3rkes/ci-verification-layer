export function evaluateBudget(markers, output) {
  const decision = (outcome, elapsedMs = null) => ({
    simulated: true, outcome, elapsedMs
  })
  if (!Array.isArray(markers) || markers.length < 2) return decision('invalid timing')

  let previous = 0
  for (const [index, marker] of markers.entries()) {
    if (!Array.isArray(marker) || marker.length !== 2) return decision('invalid timing')
    const [event, time] = marker
    if (typeof event !== 'string' || !event.trim()) return decision('invalid timing')
    if ((event === 'invocation') !== (index === 0) ||
        (event === 'output-finalized') !== (index === markers.length - 1)) {
      return decision('invalid timing')
    }
    if (!Number.isSafeInteger(time) || time < previous) return decision('invalid timing')
    previous = time
  }
  const elapsedMs = previous - markers[0][1]
  if (output?.reportComplete !== true || output?.finalization !== 'success') {
    return decision('unconfirmed output', elapsedMs)
  }
  return decision(elapsedMs < 900_000 ? 'pass' : 'over budget', elapsedMs)
}
