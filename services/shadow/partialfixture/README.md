# Partial shadow snapshot fixture

The tests supply synthetic snapshots with one row per distinct observed miss. Even when terminal proof matches the decision, head, run, and attempt, the serialized count remains a lower bound and the total stays unknown.

**Production snapshot producer (unverified).** The fixture supplies the inputs that a producer would assemble by joining a shadow decision to full-suite observations, deduplicating deliveries, and binding terminal evidence to the same run attempt. It exercises only serialization.

**Advisory consumer (unverified).** The offline summary builder in [services/shadow/advisory](../advisory/advisory.go) accepts an `advisory.Comparison` and returns an `adapter.Summary`. Conversion from this fixture’s JSON to that input, and delivery of the resulting summary to the GitHub App’s non-blocking check for the evaluated head, remain unverified.
