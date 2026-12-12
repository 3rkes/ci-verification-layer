# GitHub App transport fixture

The manifest records the [owner decision in #50](https://github.com/3rkes/ci-verification-layer/issues/50). Metadata read is implicit. Pull requests and Actions are read-only. Checks write is limited by project policy to the App’s own non-blocking summaries. The receiver performs zero check writes. Both URLs are inert placeholders. Only pull_request and workflow_run are subscribed. Nightly scheduling belongs to the customer.

NewReceiver returns an HTTP handler and requires a secret and an in-process callback. The handler accepts at most 4 MiB per delivery, verifies the raw request bytes before parsing JSON, and projects only repository, installation, revision and event-specific identifiers. It returns 204 after callback success and 503 on callback failure. Oversized deliveries receive 413 and remain unprocessed. The handler emits no logs. The delivery GUID is a transport header outside the signed body. Callbacks must treat repeated deliveries as possible.

The merged #1 test-events schema describes individual test attempts. A cross-area GitHub provider ingest schema, downstream retry handling and production forwarding remain open for #16. The callback tests exercise the HTTP entry point entirely in memory with synthetic fixtures. Run `go test ./...` in this directory.

[GitHub manifest fields](https://docs.github.com/en/apps/sharing-github-apps/registering-a-github-app-from-a-manifest) · [Delivery headers and events](https://docs.github.com/en/webhooks/webhook-events-and-payloads) · [Signature verification](https://docs.github.com/en/webhooks/using-webhooks/validating-webhook-deliveries)
