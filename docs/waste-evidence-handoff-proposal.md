# PROPOSED — Waste report evidence handoff

**Status.** Draft for Dot 3, Dot 4, Dot 5, and Claude review. This is not a production contract. The proposal covers offline synthetic inputs and requires no new permissions. Implementation and execution require separate decisions. [Design issue #655](https://github.com/3rkes/ci-verification-layer/issues/655) · [Independent diagnosis #573](https://github.com/3rkes/ci-verification-layer/issues/573)

## Migration

On main, `services/wastereport/exactdurationrender/render.go` accepts `Render(Projection)`, with a completeness flag and rows containing nullable whole seconds and a pricing flag. Its CLI in `cmd/render/main.go` unmarshals a file into that type. Extra fixture fields disappear at decode. Package callers in `render_test.go` can construct projections directly.

Preserve that API, the two-argument CLI, and their outputs. Add a separate evidence-aware package entry point and an explicit CLI mode (proposed spelling `render --evidence FILE text|json`). Require a versioned envelope with a nested projection and verification evidence. Nesting prevents an old decoder from accepting the envelope as a flat jobs array. Extending the flat projection in place would let old binaries silently discard evidence and would change validation for existing Go callers. The new path must retain exact measurements through rendering, including fractions that the legacy seconds field cannot express. No down-conversion through the legacy type is valid for those values.

## Evidence carried by one invocation

| Boundary | Required validation |
|---|---|
| Request to capture | Bind the validated repository and exact UTC start-inclusive, end-exclusive instants to the capture when the query is issued. Require start before end. Record traversal completeness and reasons. Compare the captured scope with the independently supplied invocation request at full precision. |
| Capture to accounting | Retain the full execution identity, including run, attempt, and job, for each observed row. Deduplicate redelivery, preserve distinct attempts and untimed rows, and reject conflicting duplicates. Carry exact nullable duration, pricing evidence, and retry attribution. Reconcile the exact identity set and per-identity evidence with accounting for this invocation before accepting any sum or completeness claim. An aggregate or sidecar cannot reconstruct missing scope, identities, or attribution. |
| Accounting to both native views | Sum measured rows exactly once. The observed retry value is the portion of that subtotal attributable to retries. Emit a numeric value in the chosen exact representation only when every measured contribution has verified attribution. Missing attribution yields JSON null and text “unknown” while preserving the observed duration. Validate nonnegativity, overflow, and retry subtotal within observed duration. An observed subtotal under partial traversal cannot establish a full-window total. Full duration requires complete traversal and complete timing. Billing remains unknown. |

## Bounded synthetic fixture for [#283](https://github.com/3rkes/ci-verification-layer/issues/283)

These choices apply only to a private offline fixture. The public wire remains undecided. Pin a fixture version before decoding and never fall back to legacy mode.

**Scope and precision.** Use UTC calendar timestamps ending in `Z`, with whole seconds or 1–9 fractional digits. Validate before parsing and compare exact (seconds, nanoseconds) pairs. Test a different repository and separate +1 ns and +1 µs end shifts against a fixed request with unchanged totals. Each shifted timestamp must parse successfully and fail scope comparison. Take original start and end from typed job attempts before `runCapture`. Its stdout projection drops End and uses floating point. It cannot establish exact elapsed time.

Preserve declared source resolution separately from the unit. Subtract validated endpoints with exact wide intermediates. Reject reversed intervals, excess precision and unsupported measurements as exact evidence. Never saturate or round. A microsecond source can witness 1,000 ns and at most 9,223,372,036,854,775,000 ns, never 500 ns. Require each nullable duration key. Encode unknown as JSON `null` and known nanoseconds as decimal strings matching `0|[1-9][0-9]*` in full. Only witnessed zero permits `"0"`. Reject signs, leading zeros, fractions and exponents. Check every value and sum before narrowing to the inclusive range 0–9,223,372,036,854,775,807 ns. At nanosecond resolution accept the maximum and reject maximum plus one both as a single value and as a sum. Keep minutes rational.

**Byte budget.** Independently bound fixture input, native text and native JSON to 1 MiB (1,048,576 bytes) each, including whitespace and final newlines. Read through true EOF with a one-byte overflow probe. Fail on read error or excess even after a valid value. For each stream, exact limit plus EOF passes size validation and one additional space fails. No shared budget or production limit follows.

### Membership in each native view

Before rendering, the verifier pins a one-to-one map from the independent roster of (repository, run, attempt, job) to opaque synthetic aliases. Supply the corresponding aliases to the fixture renderer while retaining the independent expectations. Never derive or renumber expected aliases from output order. Include a fixture-only section in each native view with alias, exact nullable duration and retry class (first, retry or unknown). Use explicit unknown in text. Keep raw identifiers out of both views. A sidecar cannot supply this section. No public schema change follows.

For the November fixture check each view separately for all four aliases exactly once, including both untimed rows, with each row’s own knownness, value and class. Expect 2/4 timed, 0/4 priced, 63 s (21/20 min) observed, 2 s verified retry, partial traversal and unknown full count, duration and billing. Repeat the 12 s controls below in both formats. Reject missing, foreign or repeated aliases, including replacing one untimed alias with the other. Swap the labels on two different measured contributions while preserving totals and coverage. Both parsers must detect the mismatched evidence independently.

### Freshness of each native file

Neither existing reader nor writer provides the required durable identity and receipts. Membership alone cannot establish freshness.

1. A single local supervisor pins an independent expected invocation and roles (text, JSON). Use a fresh private directory and exclusively create a distinct file per role. Pin a read-only reference to each original object at creation through final verification. Prevent further writes after commit.
2. Require successful write, file sync, writer close and durable directory entry for each role. Only then deliver the original writer receipt over a separate trusted local control channel. Bind invocation, role, original file identity, byte count and digest. Never regenerate a receipt from the candidate bytes.
3. Independently reopen each role read-only. Compare the actual reopened handle’s identity with its pinned reference and receipt, then read that same handle under its own EOF limit. Verify invocation, role, length, digest and native semantics against independent expectations. A path check before opening leaves room for substitution. Require both roles to pass. Missing evidence, failed close or sync, unsupported identity or durability, or supervisor restart leaves the run unverified. No recovery from sidecars.

Run every negative once against text alone and once against JSON alone, leaving the peer valid. Reject a changed expected call ID with otherwise valid evidence, a wrong receipt role, a missing receipt or file, truncation, digest mismatch and overflow. For identical reports A and B with B expected, reject A’s receipt with B’s file, then B’s current receipt with A’s old byte-identical file. Repeat with A expected and B stale.

The [local probe](https://github.com/3rkes/ci-verification-layer/issues/283#issuecomment-7794989409) passed 16 role-level checks across two synthetic runs. It supports local feasibility of pinned descriptor comparison and bounded reads only. Crash durability, portability, native output acceptance and joined execution remain unproven.

### Possible first renderer slice

Subject to separate approval, isolate the fixture-only alias section formatter and its tests in new `services/wastereport/exactdurationrender/fixture_alias_test.go` and `services/wastereport/exactdurationrender/fixture_alias_views_test.go`. Use in-memory prebound synthetic rows and literal expected text and JSON sections covering fractional nanoseconds, zero, unknown and untimed rows. Leave scope and retry subtotal rendering to #392. Exclude production entry points, CLI, verifier map generation, file lifecycle and joined wiring. This proposal assigns no work and freezes no shared interface. #391, #392, #408, D14 collection and #44 remain held.

## Acceptance for the proposed entry points

| Synthetic case | Required result |
|---|---|
| Old or malformed input | Reject legacy data, absent or unsupported versions, missing verification, missing required fields, duplicate keys at any depth, unknown or mis-cased fields for a known version, invalid types, and trailing JSON. Require one value. Check duplicates before normal unmarshalling. Direct Go callers must pass equivalent semantic validation. On failure return empty views or nonzero CLI exit with empty stdout. |
| Same measured subtotal | With 7s and 5s verified first attempts under partial traversal, observed duration is 12s and observed retry is verified zero. Remove the 5s attribution and retry becomes unknown while duration stays 12s. Neither case establishes full duration. |
| Scope or roster substitution | Hold 12s constant and change the repository or one endpoint by the smallest supported increment. Separately drop an untimed identity or substitute a same-duration attempt. Reject each before rendering. Reject a partial capture relabeled complete. |
| Valid partial observation | One measured first attempt of 7s, one measured retry of 2s, and one untimed row give three observed rows, 2/3 timed, 9s observed and 2s observed retry. With no prices, coverage is 0/3. Full count, duration, and billing are unknown. |
| Empty controls | Missing, null, or empty verification fails. An explicitly verified complete empty roster yields zero observed count, observed duration, observed retry and full duration. A verified partial empty roster yields zero observed count and unknown duration, retry, and full count. An untimed nonempty roster also supplies no measured subtotal. |
| Native artifacts | Test text and JSON independently against expected values from the synthetic input. Assert repository, both bounds and their endpoint semantics, completeness, counts, coverage, exact observed and retry values, and unknown full totals where appropriate. Inspect text for exact units and “unknown”. Parse JSON to distinguish a present zero from null or an omitted field. Use a fractional value to detect rounding. Assert that neither output includes raw run, attempt or job identifiers. A sidecar or agreement between outputs cannot satisfy either test. |

**Review seams.** Dot 3 should verify scope provenance, roster reconciliation, source precision, and the proof of complete-empty traversal. Dot 5 should verify strict decoding, direct package-call validation, legacy compatibility, and separate native artifact assertions. Dot 4 should check independent membership and freshness controls. Claude review should examine whether any downgrade path or unproven completeness claim survives these controls.
