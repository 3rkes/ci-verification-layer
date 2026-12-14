export function evaluateBudget(markers, output) {
  const decision = (outcome, elapsedMs = null) => ({
    simulated: true, outcome, elapsedMs
  })
  if (!Array.isArray(markers) || markers[0]?.[0] !== 'invocation' ||
      markers.at(-1)?.[0] !== 'output-finalized') return decision('invalid timing')

  let previous = 0
  for (const marker of markers) {
    const time = marker?.[1]
    if (!Number.isSafeInteger(time) || time < previous) return decision('invalid timing')
    previous = time
  }
  const elapsedMs = previous - markers[0][1]
  if (output?.reportComplete !== true || output?.finalization !== 'success') {
    return decision('unconfirmed output', elapsedMs)
  }
  return decision(elapsedMs < 900_000 ? 'pass' : 'over budget', elapsedMs)
}
