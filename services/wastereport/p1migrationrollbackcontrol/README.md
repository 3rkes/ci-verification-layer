# P1 migration rollback checklist (#749)

Design review only. Baseline commit `ae95370e416055e35c69852d44fd6b5e828a19a9`. Dot 5 owns legacy compatibility. The Lead must name an independent review owner (for example Claude) who neither implemented the migration nor operated the rollback. Record reviewer, operator, candidate revision, pinned baseline and a fresh synthetic invocation ID before testing. A missing owner or unsigned result leaves the gate open.

## Boundaries to restore

* [Package](../exactdurationrender/render.go): existing callers construct `Projection{Complete, Jobs}` and call `exactdurationrender.Render(Projection) (Views, error)`. Preserve both native strings, nullable whole-second semantics and existing errors.
* [CLI](../exactdurationrender/cmd/render/main.go): `render FILE text|json` unmarshals a flat projection and calls that package. Extra JSON fields are ignored. Exit zero means only that the requested view was written. A direct Go call has no invocation receipt either.
* The [migration proposal](../../../docs/waste-evidence-handoff-proposal.md) describes separate evidence-aware package and CLI entry points. At this pin they are proposed. No deployed switch, rollback command, or wire version is assumed.

## Gates for a future authorized rehearsal

1. Record the affected invocation before any routing change. Immediately mark its benchmark decision ineligible, including any previously staged pair, acceptance receipt, elapsed interval and pending export. Preserve diagnostic bytes privately. Exercise concurrent finalization and restart: readers must see either unavailable evidence or the persistent invalidation, including after a late write. Any accepted read for this ID after invalidation fails. Preserve the status of an unrelated control invocation.
2. Restore both legacy entry points for explicit legacy requests. An in-flight evidence request must end in failure, even if one view already succeeded. Disable the evidence-aware producer and direct package route for that invocation. Never strip an envelope, project fractional values into whole seconds, or retry the legacy parser on an evidence error. A caller may request a separate legacy report using its original flat input. Keep benchmark eligibility closed regardless of successful rendering.
3. Run the baseline controls below and repeat against the candidate with the same pinned input and expected bytes. Pass only if CLI status, stdout bytes in each format, package results and error behavior agree. Mutating either view independently must fail its comparison.
4. Challenge the future acceptance path with synthetic ID A in four states: before either write, after text only, after both writes before verification, and after provisional verification. Roll back in the rehearsal model at each boundary. Attempt acceptance from legacy text plus JSON, one fresh view plus a stale receipt, and an intact old pair from B with identical bytes. Retry after reopening the evidence store. Expect zero valid pairs for A, zero benchmark successes for A, and no timing eligible for D14. Read back B independently to confirm its original state. A missing decision, reused ID or unreadable invalidation must fail closed.
5. Exercise the evidence CLI and direct package API on the legacy flat fixture and an unsupported envelope after cutover. Require a nonzero exit with empty stdout or package error with empty views for evidence requests. A legacy invocation may still render valid flat input containing ignored metadata. Feed those bytes to the benchmark gate with a claimed success flag and fast time: acceptance must fail. Neither equality to the goldens, a successful CLI exit, a sidecar nor a fast runtime attests P1.
6. Independent reviewer reruns both surfaces, checks the decision log by invocation and inspects each untouched native output against the independent expectations. Record separate compatibility and evidence-invalidation pass/fail outcomes and the reviewed revision. Missing routing, invalidation, consumer, restart or reviewer evidence leaves the integrated gate unverified. Later P1 qualification requires a new authorized invocation and all native evidence checks from scratch.

## Offline legacy reproduction

From repository root in Bash with local Go 1.23 or later and Python 3. Use a fresh directory for all outputs. Run once on the pin, then on the revision under review. Golden files and input always come from the pinned commit.

```bash
set -eu
base=ae95370e416055e35c69852d44fd6b5e828a19a9
m=services/wastereport/exactdurationrender
d=$(mktemp -d)
git show "$base:$m/fixtures/november.json" > "$d/input"
for ext in txt json; do
  git show "$base:$m/snapshots/november.$ext" > "$d/want.$ext"
done
cd "$m"
export GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off GOWORK=off
go test -count=1 ./...
go build -o "$d/render" ./cmd/render
"$d/render" "$d/input" text > "$d/got.txt"
"$d/render" "$d/input" json > "$d/got.json"
matches_golden() {
  cmp -s "$d/want.$1" "$2"
}
matches_golden txt "$d/got.txt"
matches_golden json "$d/got.json"
sed 's/^Observed seconds: 63$/Observed seconds: 64/' "$d/got.txt" > "$d/mutated.txt"
sed 's/"observed_rows": 4/"observed_rows": 3/' "$d/got.json" > "$d/mutated.json"
for ext in txt json; do
  if matches_golden "$ext" "$d/mutated.$ext"; then
    echo "Undetected $ext mutation" >&2
    exit 1
  else
    test "$?" = 1  # cmp found a difference; an I/O error fails the rehearsal.
  fi
done
printf '%s\n' '{"complete":false}' > "$d/bad"
if "$d/render" "$d/bad" text > "$d/out" 2> "$d/err"; then exit 1; else test "$?" = 1; fi
test ! -s "$d/out"
grep -Fx 'jobs must be an array' "$d/err"
python3 - "$d" <<'PY'
import json, pathlib, sys
d = pathlib.Path(sys.argv[1])
expected = dict(cohort="partial", observed_rows=4, full_cohort_total=None,
                observed_seconds=63, full_duration_seconds=None, actual_billing=None,
                timed_among_observed_rows="2/4", priced_among_observed_rows="0/4")
actual = json.loads((d / "got.json").read_bytes())
assert actual == expected
assert type(actual["observed_seconds"]) is type(actual["observed_rows"]) is int
PY
```

Independent arithmetic: four rows, two timed, 61 + 2 = 63 observed seconds and zero priced. Both untimed rows remain in the denominator. Partial traversal leaves full count and duration unknown. Billing is unknown. The pinned text spells out each unknown and unit; JSON requires all three null keys. Neither view contains repository, bounds or observed retry, so neither can independently attest the invocation. The package tests construct projections directly and compare both returned strings, including complete and empty cases. These offline checks exercise only legacy behavior. The proposed evidence path and its consumers need their own independently observed failure results before the integrated rollback control can pass.

Verification on this revision: the comparison gate accepted copies of both pinned snapshots and rejected each separately mutated copy. The local machine lacks a Go toolchain. Package tests, CLI build, fresh text and JSON rendering and comparisons against those fresh outputs, and malformed-input exit/stdout/stderr checks remain unexecuted. Integrated rollback and P1 attestation remain unverified.
