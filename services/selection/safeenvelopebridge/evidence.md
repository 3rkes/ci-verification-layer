# Can the CLI describe a rename to selection.v1?

## Checked behavior

The CLI sends repo, base SHA, head SHA, runner and an array of path strings split from NUL-terminated input. Its optional local inventory formats an already parsed subset response. The inventory ID, roster and change status never enter the outgoing request. [CLI wire type](https://github.com/3rkes/ci-verification-layer/blob/c893b0069666f665b67d029fe51c7fa282ba550a/cli/main.go#L22-L29) · [Input and request construction](https://github.com/3rkes/ci-verification-layer/blob/c893b0069666f665b67d029fe51c7fa282ba550a/cli/main.go#L81-L111) · [Response formatting](https://github.com/3rkes/ci-verification-layer/blob/c893b0069666f665b67d029fe51c7fa282ba550a/cli/main.go#L118-L132)

The service expects exactly nine fields. Six bind the decision to the version, repo, revision pair, runner and inventory ID. The remaining three specify request kind, a roster of unique test IDs and structured changes. A subset response must echo the binding and partition the supplied roster into runner-typed selections and skips with valid reasons. [Binding and types](https://github.com/3rkes/ci-verification-layer/blob/c893b0069666f665b67d029fe51c7fa282ba550a/services/selection/httpapi/contract.go#L13-L31) · [Binding validation](https://github.com/3rkes/ci-verification-layer/blob/c893b0069666f665b67d029fe51c7fa282ba550a/services/selection/httpapi/contract.go#L55-L75) · [Request decoding](https://github.com/3rkes/ci-verification-layer/blob/c893b0069666f665b67d029fe51c7fa282ba550a/services/selection/httpapi/contract.go#L124-L180) · [Decision validation](https://github.com/3rkes/ci-verification-layer/blob/c893b0069666f665b67d029fe51c7fa282ba550a/services/selection/httpapi/contract.go#L185-L216)

## Worked translation by hand

Assume two independent fictional observations for the exact repo, revisions and runner below. Complete head discovery identifies roster `roster-7` with exactly `TestRead` and `TestWrite`. A complete revision-bound diff identifies exactly one change, the rename of `old.go` to `new.go`. A bridge with both observations can represent the request as follows.

```json
{
  "version": "selection.v1",
  "repo": "fiction/bridge",
  "base_sha": "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
  "head_sha": "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb",
  "runner": "go",
  "inventory_id": "roster-7",
  "kind": "request",
  "inventory": ["TestRead", "TestWrite"],
  "changed_files": [{"status": "renamed", "old_path": "old.go", "path": "new.go"}]
}
```

Following the decoder by hand, the keys match, both IDs are distinct, and the rename carries two valid paths. Decoding reaches success. The witnesses establish completeness in this example. Decoding alone establishes only that the submitted fields pass the checks. [Decoder branches](https://github.com/3rkes/ci-verification-layer/blob/c893b0069666f665b67d029fe51c7fa282ba550a/services/selection/httpapi/contract.go#L133-L179)

## Losing the old path

Keep the same revision pair and runner, but give the CLI only `new.go` followed by NUL. An addition, a modification and a rename can all yield that observation. Even with the complete roster, the old path and status are unknown.

| Hand-inspected input | Result in checked-in code |
|---|---|
| Unmodified provisional CLI payload | Missing version and inventory ID prevent a valid binding. The handler returns HTTP 400 with “run full suite”. |
| Valid binding and roster, but `changed_files: ["new.go"]` | The change fails object decoding. With the deadline still open, the handler takes the typed `invalid_data` fallback, echoing the binding with `full_suite: true` and empty selected and skipped lists. |
| Same bound request, with a guessed `{"status":"modified","path":"new.go"}` | The fields decode successfully. They also describe the wrong change in the fictional rename case. Likewise, omitting one roster member leaves a syntactically valid list. Partition checks only cover IDs actually supplied. |

[CLI marshaling](https://github.com/3rkes/ci-verification-layer/blob/c893b0069666f665b67d029fe51c7fa282ba550a/cli/main.go#L89-L107) · [Change and inventory checks](https://github.com/3rkes/ci-verification-layer/blob/c893b0069666f665b67d029fe51c7fa282ba550a/services/selection/httpapi/contract.go#L142-L180) · [HTTP outcomes and fallback construction](https://github.com/3rkes/ci-verification-layer/blob/c893b0069666f665b67d029fe51c7fa282ba550a/services/selection/httpapi/handler.go#L28-L35) · [Handler dispatch](https://github.com/3rkes/ci-verification-layer/blob/c893b0069666f665b67d029fe51c7fa282ba550a/services/selection/httpapi/handler.go#L73-L95) · [Roster partition](https://github.com/3rkes/ci-verification-layer/blob/c893b0069666f665b67d029fe51c7fa282ba550a/services/selection/httpapi/contract.go#L199-L215)

## Required fail-safe and production gap

Run the full suite whenever the revision-bound diff or roster cannot be established as complete, or on error, timeout or low confidence. Never infer a status, old path or missing test ID. The CLI also parses its provisional response fields and rejects unknown keys, so the typed service response needs compatible handling. The production bridge belongs to [issue #6](https://github.com/3rkes/ci-verification-layer/issues/6). This static comparison supplies no runtime result or measurement. [CLI response parser](https://github.com/3rkes/ci-verification-layer/blob/c893b0069666f665b67d029fe51c7fa282ba550a/cli/main.go#L144-L180) · [Product fallback rules](https://github.com/3rkes/ci-verification-layer/blob/c893b0069666f665b67d029fe51c7fa282ba550a/docs/product.md#L21-L34) · [Recorded replay gate #44](https://github.com/3rkes/ci-verification-layer/issues/44)
