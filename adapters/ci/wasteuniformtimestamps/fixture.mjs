const syntax = /^(\d{4})-(\d{2})-(\d{2})T(\d{2}):(\d{2}):(\d{2})(?:\.(\d{1,3}))?(Z|([+-])(\d{2}):(\d{2}))$/u;

function instant(value) {
  if (typeof value !== 'string' || value.length > 29) return null;
  const match = syntax.exec(value);
  if (!match || match[0] !== value) return null;
  const [, year, month, day, hour, minute, second, fraction = '', zone, sign, oh, om] = match;
  const local = new Date(0);
  local.setUTCFullYear(Number(year), Number(month) - 1, Number(day));
  if (year === '0000' || local.getUTCMonth() !== Number(month) - 1 ||
      local.getUTCDate() !== Number(day) || +hour > 23 || +minute > 59 || +second > 59) return null;
  local.setUTCHours(+hour, +minute, +second, Number(fraction.padEnd(3, '0')));
  if (zone === 'Z') return local.getTime();
  if (zone === '-00:00' || +oh > 23 || +om > 59) return null;
  const offsetMinutes = (+oh * 60 + +om) * (sign === '+' ? 1 : -1);
  return local.getTime() - offsetMinutes * 60000;
}

const validId = id => typeof id === 'string' && id.length > 0;

export function reconcile({ expectedIds, lower, upper, asOf, receipts }) {
  const from = instant(lower);
  const until = instant(upper);
  const cutoff = instant(asOf);
  if ([from, until, cutoff].includes(null) || from >= until || until > cutoff) {
    throw new RangeError('Supply a closed reporting period and valid as-of instant');
  }
  if (!Array.isArray(expectedIds)) throw new TypeError('Expected a job ID array');
  const starts = new Map();
  for (const id of expectedIds) {
    if (!validId(id) || starts.has(id)) throw new TypeError('Expected unique nonempty job IDs');
    starts.set(id, undefined);
  }

  let defective = !Array.isArray(receipts);
  for (const receipt of Array.isArray(receipts) ? receipts : []) {
    if (!receipt || !Object.hasOwn(receipt, 'id') || !starts.has(receipt.id)) {
      defective = true;
      continue;
    }
    const time = Object.hasOwn(receipt, 'start') ? instant(receipt.start) : null;
    const previous = starts.get(receipt.id);
    const ambiguous = time === null || time > cutoff || (previous !== undefined && previous !== time);
    starts.set(receipt.id, ambiguous ? null : time);
  }

  const inside = [], outside = [], unknown = [];
  for (const [id, time] of starts) {
    if (time == null) {
      unknown.push(id);
      continue;
    }
    const rows = time >= from && time < until ? inside : outside;
    rows.push({ id, start: new Date(time).toISOString() });
  }
  return { complete: !defective && unknown.length === 0, inside, outside, unknown };
}
