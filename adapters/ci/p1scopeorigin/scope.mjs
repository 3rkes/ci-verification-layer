export function issue({ repoId, startNs, endNs }, account) {
  if (typeof repoId !== 'string' || repoId.length === 0 ||
      typeof startNs !== 'bigint' || typeof endNs !== 'bigint' || startNs >= endNs) {
    throw new TypeError('Expected a repository ID and an ordered UTC nanosecond interval');
  }

  return function receive(response) {
    if (response?.repoId !== repoId || response.startNs !== startNs || response.endNs !== endNs) {
      return false;
    }
    account();
    return true;
  };
}
