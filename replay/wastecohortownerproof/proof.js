// Synthetic evidence uses [workflow ID, run ID, attempt] partition keys.
function partitionKey(parts) {
  if (!Array.isArray(parts) || parts.length !== 3) return null;
  const [workflow, run, attempt] = parts;
  if (typeof workflow !== 'string' || !workflow || typeof run !== 'string' || !run ||
      !Number.isSafeInteger(attempt) || attempt < 1) return null;
  return JSON.stringify(parts);
}

export function reconcile(inventory, partitions) {
  const known = [];
  let complete = inventory.length > 0;
  for (const owner of inventory) {
    const key = partitionKey(owner.partition);
    const matches = partitions.filter(p => key !== null && partitionKey(p.partition) === key);
    if (matches.length !== 1) {
      complete = false;
      continue;
    }
    const jobs = matches[0].jobs;
    if (jobs.length !== owner.jobIds.length) complete = false;
    for (const jobId of owner.jobIds) {
      const rows = jobs.filter(job => typeof job.id === 'string' && job.id === jobId);
      if (rows.length !== 1 || !Number.isSafeInteger(rows[0].seconds) || rows[0].seconds < 0) {
        complete = false;
        continue;
      }
      known.push({ partition: owner.partition, jobId, seconds: rows[0].seconds });
    }
  }
  if (partitions.length !== inventory.length) complete = false;
  return { coverage: complete ? 'complete' : 'unknown', known };
}
