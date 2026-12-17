# Typed Action-to-Selection fixture

Design for #1533 under #1458. The proposed #1474 test asks whether Selection can
return a subset for a known synthetic tree and reject an equally large but
different inventory. It runs entirely in memory. No Action or runner executes.

## Contract and independent inputs

Pinned at `4df7c99f5b6607dab0ec553f702341076e600842` in
[selection.v1](https://github.com/3rkes/ci-verification-layer/blob/4df7c99f5b6607dab0ec553f702341076e600842/api/selection.v1.schema.json),
[Go types and validation](https://github.com/3rkes/ci-verification-layer/blob/4df7c99f5b6607dab0ec553f702341076e600842/services/selection/httpapi/contract.go)
and [handler](https://github.com/3rkes/ci-verification-layer/blob/4df7c99f5b6607dab0ec553f702341076e600842/services/selection/httpapi/handler.go).

Dot 3 supplies two separate inputs for review. The first is the serialized
`httpapi.Request`. The second is an immutable fixture expectation supplied to
Dot 2 outside the request. Freeze the expectation before examining candidate
bytes. For this proposed synthetic case, define the following values explicitly.

| Binding or evidence | Expected value and source |
| --- | --- |
| Repository and inventory | Fixture constants `example/action-fixture` and `fixture-1` |
| Base | `aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa` labels the synthetic starting snapshot |
| Head | `bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb` labels the synthetic checkout |
| Diff | The fixture setup changes only existing `changed.py` between these snapshots. Require exactly one `modified` entry with no `old_path`. |
| Runner | Fixture configuration fixes `pytest` with selector kind `pytest_nodeid`. |
| Complete roster | The full-suite fixture manifest independently lists exactly `fixture/selected` and `fixture/omitted` once each. |

These proposed labels and diff status are test inputs, not observations of a
checkout. The two IDs from [#1474](https://github.com/3rkes/ci-verification-layer/issues/1474)
are opaque strings. They establish no actual pytest discovery or executability.
The merged runner pairs are `pytest` → `pytest_nodeid`, `jest` → `jest_test`,
`vitest` → `vitest_test` and `go` → `go_test`. Never infer one from a file
extension or rewrite an ID to resemble a native selector.

For any later checkout-based case, require separately trusted base and head,
verify the checked-out tree against that head, compare the actual base-to-head
diff and obtain complete discovery for that exact repository, head and runner.
Never substitute these example constants, candidate fields, inferred values or
an echoed inventory ID for independent evidence. Hold the positive case until
Dot 3 supplies the reviewed pair of inputs.

### Local run and checkout evidence

Before preparing the request, the fixture supervisor freezes an independent
local witness for the repository, run ID, attempt ID and expected tested tree.
Keep it outside the payload. The merged `selection.v1` wire has no attempt
field. A `decision_id` scopes reason records and cannot establish provenance.

Pass a separately observed checkout witness to the fixture callback. Before
invoking the underlying selector, the callback must match the observed
repository, run, attempt and tested tree to the frozen expectation and check
the tree against the expected head. Missing, stale, mismatched or untrusted
evidence requires the normal full suite without calling the selector. A trust
flag of `false` fails this check. A boolean alone cannot establish identity.

## Request and positive control

The proposed POST body has exactly these members. The independent expectation
stays outside the wire schema.

```json
{
  "version": "selection.v1",
  "kind": "request",
  "repo": "example/action-fixture",
  "base_sha": "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
  "head_sha": "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb",
  "runner": "pytest",
  "inventory_id": "fixture-1",
  "inventory": ["fixture/selected", "fixture/omitted"],
  "changed_files": [{"status": "modified", "path": "changed.py"}]
}
```

Dot 2 posts the bytes to `httpapi.NewHandler` with a fixture `httpapi.Selector`
that holds the independent expectation. Compare every binding field and the
entire change list. Require exact roster set equality after rejecting duplicates.
The handler validates a partition relative to the submitted inventory. Only the
independent comparison can detect a self-consistent substitution.

For the positive case supply complete matching synthetic coverage and import
evidence, no mandatory inclusion for the omitted test and a fixture cutoff of
0.95. Require a `Decision` with identical version, repo, base_sha, head_sha,
runner and inventory_id, `kind=response`, fresh nonempty `decision_id`,
`full_suite=false`, confidence 0.99 and no fallback reason.

- Require exactly one selected entry with `kind=pytest_nodeid` and
  `test_id=fixture/selected`.
- Require exactly one skipped entry with `test_id=fixture/omitted` and
  `reason.rule=outside_coverage_and_import_graph` without a score.
- Before releasing the subset, save and read back that exact reason under the
  same decision and omitted ID using the fixture reason store. Check that the
  two lists are disjoint and cover the independent roster exactly once.

## Negative controls for #1474

Change one input at a time while retaining the independent expectation.

| Case | Required observation |
| --- | --- |
| Same count | Replace `fixture/omitted` with `fixture/other` even in a matching candidate partition. Reject the extra and missing IDs despite count two. |
| Partial inventory | Remove one ID, duplicate an ID or withhold the independent roster. No subset is admissible. |
| Wrong tree | Keep the entire request unchanged. Give the callback a separately observed checkout witness for a different tree. Assert zero underlying selector calls, full suite and no subset. |
| Other binding failures | Vary base, head, path or status individually. Separately replay a prior attempt or supply a false trust flag. Reject each independently. |
| Missing reason evidence | Fail save, return no record, or read a different decision, ID or rule. A reason in the response alone cannot authorize omission. |

For a valid binding require a bound full response with a decision ID,
`full_suite=true`, an allowed fallback reason, empty selected and skipped
arrays and no confidence. Invalid binding or transport failure may yield no
usable response. In either case run the normal full job independently of the
submitted list. Apply the same rule to any error, missing evidence or cutoff,
low confidence, unsafe selector or expiry of the single 3000 ms budget starting
before request preparation. Never execute response text.

## Evidence and approval gates

This document specifies expectations. A future passing #1474 test would show
only typed in-process behavior with a fixture callback. Package tests cannot
establish native `uses:` behavior. Keep #6 and #12 dependencies, #137's held
composition and #1492's checkout and exit controls separate. Do not reuse or
translate the legacy stub. Native evidence requires a separately authorized
hosted run of the approved composition with matching and wrong checkout
controls and exact preservation of exits 0 and 1.

Dot 2 and Dot 3 review the proposed handoff and the Lead approves before code
or a cross-area label. Existing holds and D14/D15 remain in force. This design
authorizes no workflow, dispatch, access, installation, activation, real data
or results claim.
