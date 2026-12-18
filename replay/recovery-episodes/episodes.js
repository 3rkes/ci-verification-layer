const isSecond = value => Number.isSafeInteger(value) && value >= 0
const hasKey = value => typeof value === 'string' && value.trim().length > 0

// Local normalized events use opaque string keys, including canonical matrix
// and runner identifiers. "recovery" denotes an already verified recovery.
// Each eventId identifies one immutable event in the supplied observation.
export function recoveryEpisodes(events, cutoff) {
  if (!isSecond(cutoff)) throw new RangeError('Expected an inclusive cutoff in seconds')

  const observed = events.filter(event =>
    isSecond(event.completedAt) && event.completedAt <= cutoff &&
    [event.eventId, event.pr, event.revision, event.lane, event.runner, event.matrix].every(hasKey) &&
    (event.kind === 'failure' || event.kind === 'recovery')
  )
  observed.sort((a, b) => a.completedAt - b.completedAt ||
    (a.eventId < b.eventId ? -1 : a.eventId > b.eventId ? 1 : 0))

  const seen = new Set()
  const open = new Map()
  const byPr = new Map()
  for (const event of observed) {
    const { eventId, pr, revision, lane, runner, matrix, completedAt, kind } = event
    if (seen.has(eventId)) continue
    seen.add(eventId)

    const key = JSON.stringify([pr, revision, lane, runner, matrix])
    const episode = open.get(key)
    if (kind === 'failure' && !episode) {
      const start = {
        revision, lane, runner, matrix, firstFailureAt: completedAt,
        status: 'right-censored', recoveredAt: null, durationSeconds: null,
        lowerBoundSeconds: cutoff - completedAt
      }
      if (!byPr.has(pr)) byPr.set(pr, [])
      byPr.get(pr).push(start)
      open.set(key, start)
    } else if (kind === 'recovery' && episode && completedAt > episode.firstFailureAt) {
      episode.status = 'resolved'
      episode.recoveredAt = completedAt
      episode.durationSeconds = completedAt - episode.firstFailureAt
      episode.lowerBoundSeconds = null
      open.delete(key)
    }
  }
  return Object.fromEntries(byPr)
}
