// All times are synthetic integer seconds on the same injected timeline.
const MAX_AGE_SECONDS = 60;
const MAX_RESET_HORIZON_SECONDS = 3600;
const nonnegative = value => Number.isSafeInteger(value) && value >= 0;

function result(decision, reason) {
  return { decision, reason, capture: "unobserved", coverage: "unmeasured", timing: "unmeasured" };
}

export function attest(snapshot, invokedAt, expectedOrigin, response) {
  if (response === "rate-limited") return result("stop", "rate-limited");
  if (response !== "ok") return result("stop", "unknown-response");
  if (!snapshot || typeof snapshot !== "object" || Array.isArray(snapshot)) {
    return result("stop", "missing-snapshot");
  }
  if (typeof expectedOrigin !== "string" || expectedOrigin.trim() === "" ||
      snapshot.origin !== expectedOrigin) return result("stop", "unbound-origin");

  const { observedAt, resetAt, limit, remaining } = snapshot;
  if (!nonnegative(invokedAt) || !nonnegative(observedAt) || observedAt > invokedAt ||
      invokedAt - observedAt > MAX_AGE_SECONDS) return result("stop", "invalid-observation");
  if (!nonnegative(resetAt) || resetAt <= invokedAt || resetAt - observedAt > MAX_RESET_HORIZON_SECONDS) {
    return result("stop", "invalid-reset");
  }
  if (!nonnegative(limit) || !nonnegative(remaining) || remaining > limit) {
    return result("stop", "invalid-quota");
  }
  if (remaining === 0) return result("stop", "depleted");
  return result("plan-only", "fresh-quota");
}
