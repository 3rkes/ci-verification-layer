const idPattern = /^[A-Za-z0-9._-]+$/u;

function validId(value) {
  return typeof value === 'string' && value.length <= 64 && idPattern.test(value) && !/[\r\n]/u.test(value);
}

export function bindReceipt(receipt) {
  const { invocation, scope, kind, mode, jobs } = receipt;
  if (!validId(invocation) || !validId(scope) || kind !== 'waste-report' ||
      mode !== 'read-only-offline' || !Number.isSafeInteger(jobs) || jobs < 0) {
    throw new TypeError('Invalid offline runner receipt');
  }

  const expectedText = `invocation=${invocation}\nscope=${scope}\nkind=${kind}\nmode=${mode}\njobs=${jobs}\n`;
  const expectedJson = JSON.stringify({ invocation, scope, kind, mode, jobs }) + '\n';
  return function matches(pair) {
    if (pair == null) return false;
    const textMatches = pair.text === expectedText;
    const jsonMatches = pair.json === expectedJson;
    return textMatches && jsonMatches;
  };
}
