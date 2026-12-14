const assignments = new Map([
  ['target', 'r_A09'],
  ['control', 'r_a09'],
]);

function hasFields(value, fields) {
  return value !== null && typeof value === 'object' && !Array.isArray(value)
    && Object.keys(value).length === fields.length
    && fields.every(field => Object.hasOwn(value, field));
}

function matchesAssignments(envelope) {
  if (!hasFields(envelope, ['records']) || !Array.isArray(envelope.records)
      || envelope.records.length !== assignments.size) return false;

  const roles = new Set();
  const repositories = new Set();
  for (const record of envelope.records) {
    if (!hasFields(record, ['role', 'repoId', 'total'])) return false;
    const { role, repoId, total } = record;
    if (!assignments.has(role) || assignments.get(role) !== repoId
        || roles.has(role) || repositories.has(repoId)
        || !Number.isSafeInteger(total) || total < 0) return false;
    roles.add(role);
    repositories.add(repoId);
  }
  return true;
}

export function evaluate(envelope) {
  if (!matchesAssignments(envelope)) return { accepted: false, dispatches: [] };

  const dispatches = [];
  for (const [role, repoId] of assignments) dispatches.push({ role, repoId });
  return { accepted: true, dispatches };
}
