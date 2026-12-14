# Exact duration renderer

Call `exactdurationrender.Render(Projection)` to get both views of the same normalized input. From this module directory, run either CLI view offline with Go 1.23:

```sh
GOTOOLCHAIN=local GOPROXY=off go run ./cmd/render fixtures/november.json text
GOTOOLCHAIN=local GOPROXY=off go run ./cmd/render fixtures/november.json json
```

The local fixture represents the [pinned synthetic capture](https://github.com/3rkes/ci-verification-layer/blob/10df65b5715004cb46979df7228ded03b88a09a9/api/waste-history/capture.json). Five deliveries from the half-open November UTC window have already been normalized to four executions. The capture records partial traversal with reason `invalid_interval`. The four observed executions therefore leave the full-window count unknown. The retry contributes its full two seconds. A missing measurement uses null. Timed and priced coverage use observed rows as their denominator. Pricing coverage requires both a measured duration and a pricing flag. A partial window has an unknown full cohort total. Actual billing remains unknown throughout.

Run the [platform job’s discovery script](https://github.com/3rkes/ci-verification-layer/blob/967065433d320730ae1d9904b14d894bfbefae89/.github/workflows/ci-platform.yml#L13-L25) from the repository root:

```sh
GOTOOLCHAIN=local GOPROXY=off GOFLAGS='-v' .github/scripts/run-area-tests.sh services/wastereport/exactdurationrender
```

Discovery runs Go vet and race-enabled tests. TestSnapshots covers the partial November capture, a separate synthetic verified-complete case, both empty states, and partial observed rows with an untimed pricing flag. TestRejectChangedSnapshots checks that both views reject altered seconds, per-job minute rounding, and dropping an unknown execution.

### Local projection binding (#392)

For the verified November views, append `r 2026-11-01T00:00:00Z 2026-12-01T00:00:00Z` to either CLI command above. These three expected values come from the independent fixture control. The Go equivalent is `RenderScoped(p, expected)`. The existing two-argument CLI and `Render(p)` render unbound scope and retry as unknown.

After #391 validates traversal, exact execution identities, and accounting scope, map its measured scope to `repo` and `window: [from_utc, to_utc]`. The local identifier is an opaque ASCII token starting with a letter or digit, followed by letters, digits, dots, underscores or hyphens. Endpoints are canonical RFC3339Nano UTC Z strings, start inclusive and end exclusive. Compare both endpoints and the repository exactly with the independent expected scope.

Keep the existing `complete`, `jobs[].seconds` and `jobs[].priced`. Set `jobs[].is_retry` on every validated row using its verified execution identity (the synthetic second attempt is the retry). Supply `retry_basis: "verified_execution_roster"` and nullable integer `observed_retry_seconds` from the reconciled roster. The renderer cross-checks this amount against the sum of timed retry rows. A measured zero requires explicit evidence. The observed duration includes all measured rows regardless of retry evidence. Identity, duplicate delivery and traversal checks remain with the driver before projection.

JSON adds nullable `scope` with `repo`, `start_inclusive_utc`, and `end_exclusive_utc`, plus nullable `observed_retry_seconds`. Text appends the same values as Repository, Window start (UTC, inclusive), Window end (UTC, exclusive), and Observed retry seconds. Missing evidence displays as unknown.
