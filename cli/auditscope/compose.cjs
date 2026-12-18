'use strict';

const sections = ['source', 'roster', 'job'];

function block(reason) {
  return { ok: false, reason };
}

// Headers are normalized local records. Tokens are opaque, nonempty strings.
function compose(headers) {
  if (!Array.isArray(headers)) return block('invalid_header');

  const bySection = new Map();
  let duplicate = false;
  for (const header of headers) {
    if (!header || typeof header !== 'object' || Array.isArray(header) ||
        !sections.includes(header.section) ||
        typeof header.scope !== 'string' || header.scope.length === 0 ||
        typeof header.interval !== 'string' || header.interval.length === 0) {
      return block('invalid_header');
    }
    if (bySection.has(header.section)) duplicate = true;
    bySection.set(header.section, header);
  }

  // Resolve failures in a fixed order regardless of header order.
  if (duplicate) return block('duplicate_section');
  if (bySection.size !== sections.length) return block('missing_section');

  const source = bySection.get('source');
  const others = [bySection.get('roster'), bySection.get('job')];
  if (others.some(header => header.scope !== source.scope)) {
    return block('scope_mismatch');
  }
  if (others.some(header => header.interval !== source.interval)) {
    return block('interval_mismatch');
  }
  return { ok: true };
}

module.exports = { compose };
