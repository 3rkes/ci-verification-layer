'use strict';

function requireValid(ok) {
  if (!ok) throw new Error('INVALID_INPUT');
}

function label(value, pattern) {
  return typeof value === 'string' && value.length === 7 && pattern.test(value);
}

function checkRepo(repo) {
  requireValid(label(repo, /^R[0-9]{6}$/));
}

function attribution(actors) {
  if (!Array.isArray(actors) || !actors.length) return 'unknown';
  let identity;
  let kind;
  let human = false;
  let missing = false;
  for (const actor of actors) {
    if (actor?.kind === 'human') {
      human = true;
    } else if ((actor?.kind === 'bot' || actor?.kind === 'app') && label(actor.key, /^A[0-9]{6}$/)) {
      if (identity && (identity !== actor.key || kind !== actor.kind)) return 'conflict';
      identity = actor.key;
      kind = actor.kind;
    } else {
      missing = true;
    }
  }
  if (identity && human) return 'conflict';
  return missing || !identity ? 'unknown' : kind;
}

function screen(rows) {
  requireValid(Array.isArray(rows));
  const ids = new Set();
  const ordered = [];
  for (const row of rows) {
    requireValid(label(row?.id, /^S[0-9]{6}$/) && !ids.has(row.id));
    checkRepo(row.repo);
    requireValid(['qualify', 'exclude', 'defer'].includes(row.eligibility));
    ids.add(row.id);
    ordered.push(row);
  }
  ordered.sort((a, b) => a.id < b.id ? -1 : a.id > b.id ? 1 : 0);
  const winners = new Map();
  return ordered.map(({ id, repo, eligibility, actors, branchMatch }) => {
    const evidence = attribution(actors);
    let reason;
    if (eligibility === 'exclude') reason = 'below_minimum';
    else if (eligibility === 'defer') reason = 'uncertain_counts';
    else if (evidence === 'conflict') reason = 'conflicting_evidence';
    else if (evidence === 'unknown') reason = 'unattributed';
    else if (winners.has(repo)) reason = 'duplicate';
    else {
      winners.set(repo, id);
      reason = 'qualified';
    }
    return {
      id, repo, included: reason === 'qualified', reason,
      duplicateOf: reason === 'duplicate' ? winners.get(repo) : null,
      evidence, branchMatch: typeof branchMatch === 'boolean' ? branchMatch : null,
      billedDollars: null, humanWait: null
    };
  });
}

function ledger(cap) {
  requireValid(Number.isSafeInteger(cap) && cap >= 0);
  const queried = new Map();
  return {
    begin(repo) {
      checkRepo(repo);
      if (queried.has(repo)) return 'repeat';
      if (queried.size >= cap) return 'blocked';
      queried.set(repo, false);
      return 'first_use';
    },
    complete(repo) {
      checkRepo(repo);
      requireValid(queried.has(repo));
      queried.set(repo, true);
    },
    snapshot() {
      return {
        used: queried.size, remaining: cap - queried.size,
        repositories: Array.from(queried, ([repo, complete]) => ({ repo, complete }))
      };
    }
  };
}

module.exports = { screen, ledger };
