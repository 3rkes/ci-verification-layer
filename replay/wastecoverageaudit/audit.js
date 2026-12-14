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
  const partitions = new Map();
  for (const { workflow, start, end } of proof.partitions) {
    if (!selected.has(workflow) || start < request.start || end > request.end ||
        (start - request.start) % DAY !== 0 || end !== start + DAY) {
      return partial('invalid coverage partition');
    }
    if (!partitions.has(workflow)) partitions.set(workflow, new Set());
    partitions.get(workflow).add(start);
  }
  for (const workflow of selected) {
    for (let day = request.start; day < request.end; day += DAY) {
      if (!partitions.get(workflow)?.has(day)) return partial('uncovered workflow day');
    }
  }
  return { status: 'complete', subtotal };
}
