'use strict';

// Page ceilings are declared independently of the fake transport's responses.
const target = Object.freeze({ repo: 'private-amber', runs: 2, roster: 1 });
const control = Object.freeze({ repo: 'private-indigo', runs: 1, roster: 2 });
const partitions = Object.freeze([target, control]);
const preflight = '/fixture/preflight';
const endpoints = new Map([
  [preflight, null],
  ['/private-amber/runs/1', 2], ['/private-amber/runs/2', null],
  ['/private-amber/roster/1', null],
  ['/private-indigo/runs/1', null],
  ['/private-indigo/roster/1', 2], ['/private-indigo/roster/2', null],
]);

function fakeTransport(limit) {
  if (!Number.isSafeInteger(limit) || limit < 0) throw new RangeError('Invalid limit');
  const trace = [];
  const allowance = Object.freeze({ limit });
  return {
    allowance,
    get trace() { return trace.slice(); },
    get remaining() { return limit - trace.length; },
    get(path) {
      if (trace.length >= limit) throw new RangeError('GET allowance exhausted');
      trace.push(path);
      if (!endpoints.has(path)) throw new Error('Unrecognized fixture endpoint');
      return endpoints.get(path);
    },
  };
}

function incomplete(reason) {
  return { status: 'incomplete', reason };
}

function recount(transport, allowance) {
  if (allowance !== transport.allowance) return incomplete('unbound-allowance');
  if (transport.remaining < 1) return incomplete('insufficient-preflight-budget');
  transport.get(preflight);
  const required = partitions.reduce((sum, plan) => sum + plan.runs + plan.roster, 0);
  if (required > transport.remaining) return incomplete('insufficient-combined-budget');

  for (const plan of partitions) {
    for (const arm of ['runs', 'roster']) {
      let page = 1;
      while (page !== null) {
        const next = transport.get(`/${plan.repo}/${arm}/${page}`);
        if (next !== null && (next !== page + 1 || next > plan[arm])) {
          return incomplete('invalid-pagination');
        }
        page = next;
      }
    }
  }
  return { status: 'complete' };
}

module.exports = { fakeTransport, recount };
