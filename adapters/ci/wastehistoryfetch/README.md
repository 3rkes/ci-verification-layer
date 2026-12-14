# Offline Actions history fixture

From the repository root, run:

    cd adapters/ci/wastehistoryfetch
    GOPROXY=off GOTOOLCHAIN=local go vet ./...
    GOPROXY=off GOTOOLCHAIN=local go test -race -count=1 -v ./...
    npm ci --offline --ignore-scripts --no-audit --no-fund
    npm test

The existing Integration dispatcher discovers the local package.json. Its dependency-free npm test script emits named tests and subtests.

TestOlderParentRetryAndBoundaries walks both run pages and attempt-specific job pages, admits a November 1 retry of a September run, excludes the December 1 boundary, and deduplicates redelivery. TestIncompletePreservesKnown exercises missing and malformed pages, rate limits, repository mismatch, absent final evidence and conflicting immutable identities. TestBudgetsRetentionAndScope exercises call, page and elapsed limits, unknown retention, cancellation and exact repository binding.

TestAmbiguousPagePreservesPriorObservation rejects duplicate, case-aliased, missing and null fields while preserving an observation from an earlier valid page.

The adapter-local Go package exposes `ListJobAttempts(ctx, query, transport, retained, budget)`. Supply a `Query` for `fixture/one`, a `Budget`, and an in-memory `http.RoundTripper` that honors the request context. It requests only synthetic pages on `history.invalid`. The external test package calls this same reader and owns the fake transport and page fixtures. `TestPositiveElapsedJobFromOfflineReader` checks a complete 37-second job with its repository, workflow and attempt identity. The in-memory page envelope carries synthetic repository, run, attempt, page number and explicit finality. The caller supplies a synthetic retention assertion. Complete means exhaustive within that fixture. The collector models a single traversal of the job-start history contract. It exposes neither a provider client nor a public cursor API. An in-window job ending before its start is quarantined and marks the traversal partial with reason `invalid_interval`. Other valid jobs remain available. For completed jobs, an empty end leaves duration unmeasured. Equal validated timestamps represent a measured zero. Live retention, provider authentication, billing, savings and production performance require separate evidence.
