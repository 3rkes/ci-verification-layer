# CI selection CLI

Build with Go 1.23 from this directory using `go build -o ci-select .`.
Supply full base and head commit IDs, repository, runner (pytest, jest, vitest or go),
HTTPS selection endpoint (HTTP is accepted only for literal loopback IPs in tests) and the caller's explicit minimum confidence in (0, 1].
The production threshold is open in docs/decisions.md. Missing configuration selects the full suite.

Generate the changed-path diff on standard input with Git's NUL-delimited name-only format.
Disable rename detection to include both old and new paths. Check the producer's exit status
before using its output, since a failed pipeline can yield a partial diff.

```sh
if git diff --no-ext-diff --no-renames --name-only -z "$base" "$head" -- >"$diff_file"; then
  ./ci-select -api "$endpoint" -repo "$repo" -base "$base" -head "$head" \
    -runner pytest -min-confidence "$minimum" <"$diff_file"
fi
```

The caller owns test execution. Start with the normal full run as the default.
Keep that default if diff generation fails, the binary fails, its output is missing or invalid,
or it prints `{"full_suite":true}`. Exit zero means an instruction was emitted, including fallback.
A write failure exits nonzero. Only a valid instruction such as
`{"full_suite":false,"tests":["test_add"],"skip_reasons":{"test_subtract":"No changed coverage"}}` permits narrowing.
The caller must obtain the complete local inventory. Verify that the selected IDs and
skip_reasons keys are disjoint and together cover that inventory exactly. Store one supplied
reason for every omitted test before dispatching any narrowed run through the trusted runner.
If inventory discovery, reconciliation or reason storage fails, run the full suite. Never evaluate the output as shell code.

The provisional issue #1 request is a JSON POST containing repo, base_sha, head_sha,
changed_files and runner. For narrowing the response must contain exactly full_suite (false),
tests (a nonempty array of unique literal IDs), skip_reasons (a nonempty object mapping each
omitted literal ID to a nonblank reason), and confidence (a number meeting the threshold,
at most 1). Full_suite true always requests a full run. Extra fields, including future schema
extensions, conservatively request a full run until the shared schema lands. IDs use a conservative
ASCII subset, are sorted for output, and never contain options or shell expressions.
The API deadline covers headers and body. Redirects, inputs or responses above 1 MiB,
and ambiguous or unsupported data all request the full suite.

### Runner arguments

Add `-inventory local.json` to emit runner arguments. The CI caller supplies a
complete discovery snapshot for the current revision, runner, configuration and
working directory. Each row is a three-string array containing the decision ID,
repository-relative file (Go package directory, including `.`), and the exact
runner name. IDs can be stable local keys. The name is the part of the pytest
node ID following the filename and first `::`, the complete name used by the
Jest/Vitest name filter, or the reported Go test name including subtests.

For example, a Jest inventory might contain
`[["a","a.test.js","cart adds (one)"],["b","b.test.js","cart adds (one)"]]`.
The formatter checks the complete selected/skipped partition, resolves every
ID locally and adds `argv` to a narrowed decision. Each inner array contains
arguments for one invocation of the caller's trusted executable. Run all
invocations from the discovery root, passing each array directly to a process
API. Keep the same configuration and record all omission reasons first. Use
the original full job if the snapshot is stale, incomplete, spans incompatible
runner projects or cannot identify exactly what the runner's filters match.

Jest uses literal paths. Vitest needs a unique file substring in the complete
inventory. Both group anchored name patterns by file. Go 1.23 groups complete
slash-component patterns by package. Go's harness executes enclosing test
functions to discover subtests. Pytest receives literal node IDs. Unsupported
selectors, ambiguous names, an empty selection or invalid inventory produce
`{"full_suite":true}`. The provisional format supports printable ASCII names
and conservative relative paths. No inventory or runner arguments are sent
to the API. The CLI never launches a runner.
