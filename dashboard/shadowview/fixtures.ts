// Local presentation examples only. All counts, names and settings are synthetic.
export type Snapshot = Readonly<{
  repository: string
  evidence: 'Complete' | 'Partial' | 'Missing'
  comparedPRs: number | null
  fallbackPRs: number | null
  totalPRs: number | null
  estimatedMinutes: number | null
  measuredMinutes: number | null
  p50ms: number | null
  p95ms: number | null
  misses: readonly Readonly<{ pr: number, test: string }>[]
  mode: 'Shadow' | null
}>

const missing: Snapshot = {
  repository: 'example/widget', evidence: 'Missing', comparedPRs: null,
  fallbackPRs: null, totalPRs: null, estimatedMinutes: null,
  measuredMinutes: null, p50ms: null, p95ms: null, misses: [], mode: null
}
const complete: Snapshot = {
  ...missing, evidence: 'Complete', comparedPRs: 5, fallbackPRs: 1, totalPRs: 5,
  estimatedMinutes: 18, p50ms: 125, p95ms: 310, mode: 'Shadow',
  misses: [{ pr: 12, test: 'cart total' }, { pr: 12, test: 'discount rounding' }]
}
const partial: Snapshot = {
  ...complete, evidence: 'Partial', comparedPRs: null, totalPRs: null,
  estimatedMinutes: null, p95ms: null
}
export const fixtures = { complete, partial, missing } as const
