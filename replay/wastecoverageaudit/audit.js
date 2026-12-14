// Offline oracle for the daily UTC partitions in the synthetic waste-report fixture.
const DAY = 86_400_000;

export function auditCoverage(request, roster, proof) {
  const subtotal = roster.reduce((sum, row) => sum + row.units, 0);
  const partial = reason => ({ status: 'partial', reason, subtotal });
  if (!proof || proof.repositoryId !== request.repositoryId ||
      proof.start !== request.start || proof.end !== request.end) {
    return partial('repository or interval lacks matching proof');
  }
  const selected = new Set(request.workflows);
  const certified = new Set(proof.workflows);
  if (!selected.size || selected.size !== certified.size ||
      [...selected].some(workflow => !certified.has(workflow))) {
    return partial('workflow scope lacks matching proof');
  }

  // Each certified partition attests exhaustive capture for one workflow and day,
  // even when that partition has no runs. Roster rows cannot certify a day.
  if (!Array.isArray(proof.partitions)) return partial('missing coverage partitions');
  const partitions = new Map();
  for (const { workflow, start, end, expectedRows } of proof.partitions) {
    if (!Number.isSafeInteger(expectedRows) || expectedRows < 0 || !selected.has(workflow) || start < request.start || end > request.end ||
        (start - request.start) % DAY !== 0 || end !== start + DAY) {
      return partial('invalid coverage partition');
    }
    if (!partitions.has(workflow)) partitions.set(workflow, new Map());
    const counts = partitions.get(workflow);
    if (counts.has(start)) return partial('duplicate coverage partition');
    counts.set(start, expectedRows);
  }
  for (const workflow of selected) {
    for (let day = request.start; day < request.end; day += DAY) {
      if (!partitions.get(workflow)?.has(day)) return partial('uncovered workflow day');
    }
  }
  // Consume one certified row for each observation in its exact partition.
  for (const { workflow, date } of roster) {
    const counts = partitions.get(workflow);
    const remaining = counts?.get(date);
    if (!remaining) return partial('roster differs from certified workflow-day counts');
    counts.set(date, remaining - 1);
  }
  for (const counts of partitions.values()) {
    if ([...counts.values()].some(count => count > 0)) {
      return partial('roster differs from certified workflow-day counts');
    }
  }
  return { status: 'complete', subtotal };
}
