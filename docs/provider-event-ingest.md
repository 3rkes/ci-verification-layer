# Verified provider notifications v1 (proposed)

Dot 3 authenticates the webhook body and projects a notification. Dot 5 accepts the projection only within an independently authorized scope. Under D8, both reviewers approved the offline receipt contract at `a6c0cfa`. The following integration checks remain open before #16 forwarding. [Dot 3 review](https://github.com/3rkes/ci-verification-layer/issues/85#issuecomment-7657012993) · [Dot 5 review](https://github.com/3rkes/ci-verification-layer/issues/85#issuecomment-7656660265)

## Acceptance checks before forwarding

1. **Authenticate and bind the subject.** Verify the body HMAC first. Derive the action, subject and revision from that same authenticated body. The event and delivery headers fall outside the body HMAC and cannot establish scope or execution. Draft #74 must reject missing actions and ambiguous or mismatched subjects before serialization. Unknown actions drop safely. Exercise each case and verify that nothing is forwarded.
2. **Authorize the ordered scope.** Form the tuple `(provider, installation, repository)` using the adapter namespace and signed body IDs. Check it against an independently trusted installation-to-repository authorization before forwarding. Headers, forwarded envelopes and copies of incoming IDs cannot grant authorization. Test that a correctly signed delivery for an unauthorized pair is rejected.
3. **Normalize and project.** Validate the delivery header as a UUID and normalize it to lowercase with hyphens. Verify that UUID case variants on redelivery yield the same scoped identity. Inspect the forwarded bytes in a fixture and verify that they contain only the bounded, allowlisted projection and exclude the raw body.
4. **Test the reader-visible transaction outcome.** Race identical and conflicting projections for one scoped delivery at the receipt writer’s transaction boundary. Exactly one first binding must persist. Matching contenders are duplicates and differing contenders are conflicts. After commit, simulate loss of the acknowledgment and retry: the identical delivery must return duplicate and emit nothing further.
5. **Keep execution evidence independent.** A completed notice and its redelivery cannot certify that tests ran. Verify that coverage and verified totals change only on independently validated runner observations bound to the exact run, attempt and revision.

## Envelope

A single UTF-8 JSON object is at most 2,048 bytes including whitespace. Reject malformed JSON, duplicate member names (including nested objects), non-finite constants and missing or ill-typed required fields. A syntactically valid integer version other than 1 is ignored. In v1 the following field names are case-sensitive.

| Field | Binding |
| --- | --- |
| version | JSON integer 1 |
| provider | Adapter namespace. v1 recognizes the literal github. |
| installation, repository | Positive signed 64-bit integer IDs. Both must match trusted scope. |
| delivery | Stable opaque delivery ID across retries. The GitHub adapter emits its UUID in lowercase, with hyphens. |
| kind, action | Nonempty strings. Allowed pairs appear below. |
| revision | Tested or proposed head, exactly 40 lowercase hexadecimal digits for this adapter. |
| pr | Positive signed 64-bit PR number, required only for pull_request. |
| run, attempt | Positive signed 64-bit run ID and attempt, both required only for workflow_run. |

For pull_request, accept opened, reopened and synchronize. Bind the PR number and proposed head from the same payload. For workflow_run, accept completed and bind the run ID, attempt and run head from the same payload. Reject the other kind’s subject fields even when null. Never infer an attempt, attach a run to a PR by SHA alone, or substitute the current head. The adapter emits only these fields. Consumers discard unknown members before comparison or downstream use. Unknown kinds and actions in a well-scoped v1 envelope are ignored without creating state.

## Receipt and evidence

The identity is the tuple (provider, installation, repository, delivery). Atomically record the first accepted projection per identity. An identical normalized retry is a duplicate. A different normalized projection at that identity is a conflict: keep the first binding, report the conflict, and emit nothing further. New delivery IDs can describe the same subject, and different attempts can arrive out of order. Each accepted value describes only its own subject and revision. Invalid and ignored inputs cannot reserve an identity. The fixture models the atomic decision serially.

A receipt establishes only that a notification arrived. Even a completed action, a later attempt, or repeated delivery supplies no suite manifest or per-test results. Evidence stays outstanding until independently validated runner observations cover the exact run, attempt and tested revision. This seam produces no observation-complete flag, pass count, savings or miss count. It defines no storage lifetime, transport or production consumer.

## Offline contract check

From the repository root run `python3 api/provider-events/test_contract.py -v`. The suite exercises synthetic PR and workflow-run envelopes at the byte-input boundary with an injected trusted scope and an in-memory receipt table.
