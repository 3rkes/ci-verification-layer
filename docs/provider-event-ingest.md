# Verified provider notifications v1 (proposed)

Dot 3 projects a notification after authenticating the delivery. Dot 5 accepts it only in a trusted caller context bound to the provider, installation and authorized repository. A producer-supplied verification flag or an envelope alone cannot establish this context. The design covers an offline handoff under D8. Dot 3 and Dot 5 must agree on the binding and contract before forwarding in #16. Draft PR #74's callback already projects the subject IDs and SHA. It must also take the action from the verified payload and normalize the delivery ID before it can implement v1. A missing action has no default.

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
