# GitHub App transport fixture

The manifest records the [owner decision in #50](https://github.com/3rkes/ci-verification-layer/issues/50). Metadata read is implicit. Pull requests and Actions are read-only. Checks write is limited by project policy to the App’s own non-blocking summaries. Both URLs are inert placeholders. The subscribed events are `pull_request` and `workflow_run`. Nightly scheduling belongs to the customer.

`NewReceiver` takes a webhook secret, an independent scope lookup and an in-process byte sink. It verifies the body HMAC over the original bytes, then checks UTF-8 and JSON syntax. The body supplies the action, subject, revision and numeric scope IDs. The event header must agree with the signed subject. The delivery header must be a hyphenated UUID and is serialized in lowercase.

The lookup receives the ordered GitHub installation and repository pair. Once authorized, `opened`, `reopened` and `synchronize` produce a PR notification. `completed` produces a workflow-run notification. The sink receives one allowlisted v1 JSON object of at most 2,048 bytes. A retry can invoke the sink again. A completed notification identifies a run, attempt and revision. Establishing execution requires independent runner observations.

Successful emission returns 204. A valid authorized notification with an unknown action also returns 204 and emits nothing. Invalid signed input returns 400, a failed signature returns 401 and denied scope returns 403. The receiver returns 405 for unsupported methods, 413 for bodies exceeding 4 MiB and 503 for sink failure. It emits no logs.

Run `go test ./...` from this directory. The tests use repository-owned synthetic fixtures, a fixed authorization pair and an in-memory byte sink. The [provider event ingest contract](https://github.com/3rkes/ci-verification-layer/blob/967065433d320730ae1d9904b14d894bfbefae89/docs/provider-event-ingest.md) specifies the notification fields and downstream receipt semantics.
