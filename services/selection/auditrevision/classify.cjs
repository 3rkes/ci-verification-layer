'use strict';

function classify(originalAuthor = 'unknown', revisionContributors = []) {
  const known = new Set(revisionContributors);
  known.delete('unknown');
  const revision = known.size > 1 ? 'mixed' : [...known][0] ?? 'unknown';
  return { originalAuthor, revision };
}

module.exports = { classify };
