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
