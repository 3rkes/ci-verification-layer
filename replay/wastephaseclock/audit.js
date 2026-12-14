const isMilliseconds = value => Number.isSafeInteger(value) && value >= 0;

export function auditReceipt(receipt) {
  const { invocationId, connectionSetupMs, phases } = receipt ?? {};
  const result = {
    scope: 'synthetic-only',
    connectionSetupMs: isMilliseconds(connectionSetupMs) ? connectionSetupMs : null,
    invocationElapsedMs: null,
    passed: false,
  };
  const reject = reason => ({ ...result, reason });

  if (result.connectionSetupMs === null) return reject('invalid connection setup');
  if (typeof invocationId !== 'string' || !invocationId.trim()) return reject('missing invocation');
  if (!Array.isArray(phases) || phases.length !== 5) return reject('incomplete phase sequence');

  const durable = new Set(['text-durable', 'json-durable']);
  let previous = 0;
  for (const [index, phase] of phases.entries()) {
    if (phase?.invocationId !== invocationId) return reject('phase invocation mismatch');
    if (!isMilliseconds(phase.atMs) || phase.atMs < previous) return reject('invalid phase time');
    previous = phase.atMs;
    if (index === 2 || index === 3) {
      if (!durable.delete(phase.name)) return reject('missing distinct durable output');
    } else if (phase.name !== ['start', 'first-read', null, null, 'end'][index]) {
      return reject('wrong bound phase');
    }
  }

  result.invocationElapsedMs = previous - phases[0].atMs;
  if (result.invocationElapsedMs >= 900_000) return reject('deadline reached');
  return { ...result, passed: true };
}
