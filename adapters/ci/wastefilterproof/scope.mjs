const repositoryPattern = /^[a-z0-9]+(?:-[a-z0-9]+)*\/[a-z0-9]+(?:-[a-z0-9]+)*$/;
const timestampPattern = /^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}Z$/;

function validTimestamp(value) {
  if (typeof value !== 'string' || !timestampPattern.test(value)) return false;
  const millis = Date.parse(value);
  return Number.isFinite(millis)
    && new Date(millis).toISOString() === value.slice(0, -1) + '.000Z';
}

function validScope(scope) {
  return typeof scope?.repository === 'string'
    && repositoryPattern.test(scope.repository)
    && validTimestamp(scope.start)
    && validTimestamp(scope.end)
    && scope.start < scope.end;
}

// Local proof inputs. Observations have already been verified for the intended cohort.
export function summarize(intended, request, verifiedExhaustion, observedMinutes) {
  const subtotal = observedMinutes.reduce((sum, minutes) => sum + minutes, 0);
  const complete = verifiedExhaustion === true
    && validScope(intended)
    && validScope(request)
    && request.repository === intended.repository
    && request.start === intended.start
    && request.end === intended.end
    && Array.isArray(request.filters)
    && request.filters.length === 0;

  return complete
    ? { kind: 'complete', subtotal, total: subtotal }
    : { kind: 'partial', subtotal, total: null };
}
