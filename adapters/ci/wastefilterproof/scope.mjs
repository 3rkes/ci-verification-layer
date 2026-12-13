// Local proof inputs. Observations have already been verified for the intended cohort.
export function summarize(intended, request, verifiedExhaustion, observedMinutes) {
  const subtotal = observedMinutes.reduce((sum, minutes) => sum + minutes, 0);
  const complete = verifiedExhaustion === true
    && request?.repository === intended.repository
    && request.start === intended.start
    && request.end === intended.end
    && Array.isArray(request.filters)
    && request.filters.length === 0;

  return { subtotal, total: complete ? subtotal : null };
}
