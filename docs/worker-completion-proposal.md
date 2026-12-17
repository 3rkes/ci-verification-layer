# Observing a canceled selection worker (#1753)

**Proposed for Lead review.** Keep #1685 held and #1658 test-only. This document grants no implementation, run or activation authority. #44 remains gated.

## Decision requested

Approve only a package-private, request-scoped completion signal in the existing worker in `services/selection/httpapi/handler.go`, subject to separate production scope approval. A package test would supply a fresh channel through a private request context key. Ordinary requests supply none. Register its close as the worker's first defer so it runs last, after the buffered send and any response-affecting cleanup. Only the worker closes it. The handler never waits for it. No shared hook, extra goroutine, public API, new runtime writes, dependencies, permissions, customer calls or observable integration changes.

A private launcher could wrap the entire worker and signal after it returns, but would also let tests replace scheduling or run synchronously. Keep the real launch path. A test-only join would suffice if it observed that same boundary. Today the result channel is local, a selector defer precedes the send, and neither body close nor handler return joins the worker. If the narrow signal is declined, retain the hold.

## Why the final read is safe

On cancellation the handler writes the fallback and returns. The late send fits in the one-slot channel and its result goes unread. On success the handler processes the result and writes before returning. For each request, observe both handler return via a test channel and worker completion via the matching close. Each close happens before its observing receive. Together they cover the last possible write on either path, including deferred work. Detached response work would invalidate the proof and require a new decision.

Keep the single three-second deadline established before body intake, honoring an earlier parent deadline through selection (#1703). Preserve the pre-dispatch cancellation check after a complete bound read (#1705), transport errors and the cancellation check after result validation.

## Proposed synthetic regression check

1. Use one handler, distinct bindings and separate synchronized response writers. Block A inside its selector, then cancel A. Require handler return before release. Snapshot HTTP 200 and exactly one JSON timeout full-suite decision with A's binding and explicit empty selected and skipped arrays.
2. While A remains blocked, finish B with a distinct valid subset. Await B's return and completion. Snapshot HTTP 200 and its exact bound success decision.
3. Release A with a valid subset and receive A's terminal signal. Recheck both statuses and compare copied body bytes to the snapshots. Require one JSON value followed by EOF. A late replacement changes bytes and an append adds bytes even if the first value still decodes. Record and reject extra write attempts even if a writer ignores them.

Use bounded channel waits throughout, locked snapshots and no sleeps or polling. Register cleanup before dispatch to cancel both contexts, release A once and bound waits for started work even on failure.
