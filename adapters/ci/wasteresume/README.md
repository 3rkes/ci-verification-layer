# Waste history resume fixture

Run from this module directory with Go 1.22 or later:

```sh
GOWORK=off GOTOOLCHAIN=local GOPROXY=off go test -count=1 ./...
```

Read accepts normalized synthetic pages, an immutable numeric repository ID, an independent nonzero synthetic traversal ID, a half-open UTC Unix-second window, an explicit as-of time and a maximum checkpoint age in seconds. A retry must be at or after the most recent as-of time on its checkpoint branch, even if the previous call stopped on an unresolved page. It must also be within the maximum age measured from the initial read, including the exact expiry second. Retrying leaves the parent checkpoint unchanged. A checkpoint assumes the same immutable fixture history on retry. The page budget counts pages per call; the traversal accepts at most 64 consecutive pages of 128 rows each. Only an explicit terminal page yields complete evidence. On a conflicting page, clean observations survive and every row for a conflicting identity is removed, including earlier observations. An unresolved page can be supplied again. Conflicts and ambiguous links stop traversal.

Rows model only normalized executions with a known start and a measured duration in whole seconds. Zero represents a measured zero. Unknown durations fall outside this fixture input model.

Tests exercise synthetic retry identity, replay, scope, expiry, page bounds and completeness. Production provider pagination, snapshot stability, durable checkpoint integrity and adapter integration remain unverified. These fixtures establish no measured savings, billing, shadow-mode readiness or selector performance.
