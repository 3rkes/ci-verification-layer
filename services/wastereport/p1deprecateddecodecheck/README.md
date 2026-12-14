# Can a legacy projection attest standalone P1 evidence?

Offline design control for #691. All comparisons below use synthetic rows. A successful legacy render establishes only that the flat projection was displayable. Even a passing versioned example establishes only this design control.

## Baseline at 963b64ac7cd5a4301f150ea1ff37e120350ff167

From the repository root, inspect `services/wastereport/exactdurationrender/`. Its `cmd/render/main.go` accepts exactly FILE and text|json and uses json.Unmarshal into Projection. In `render.go` the only projection fields are complete and jobs, and each job supplies nullable integer seconds and priced. Extra fields are ignored. Missing or null jobs yields “jobs must be an array”. Typed package callers can also construct a Projection with no evidence.

The checked-in november fixture includes repo, window and execution identifiers. The native snapshots show partial, four observed rows, 63 observed seconds (61 + 2), 2/4 timed and 0/4 priced. Full rows, full duration and billing are unknown. Neither artifact carries the scope or a verified retry subtotal. This observation comes from the pinned source and snapshots. The proposed explicit mode in docs/waste-evidence-handoff-proposal.md (#655) does not exist at this revision. #667 concerns acquisition design only.

## Three inputs and independent expectations

Use the following shell block at the repository root. It materializes three local specimens. Field names and decimal seconds in the envelope are illustrative for this exercise. The shared wire format is still open.

```sh
d=$(mktemp -d)
r=services/wastereport/exactdurationrender
cp "$r/fixtures/november.json" "$d/flat.json"
python3 - "$d" <<'PY'
import json, sys
from pathlib import Path
d = Path(sys.argv[1])
scope = dict(repo="r", from_utc="2026-11-01T00:00:00Z", to_utc="2026-12-01T00:00:00Z")
rows = [
    dict(run="r1", attempt=1, job="j1", seconds="7.25", priced=False, retry=False),
    dict(run="r1", attempt=2, job="j2", seconds="2", priced=False, retry=True),
    dict(run="r2", attempt=1, job="j3", seconds=None, priced=False, retry=False),
]
envelope = dict(version="p1-example-1", projection=dict(complete=False, jobs=rows),
                verification=dict(scope=scope, traversal="partial", rows=rows))
(d/"versioned.json").write_text(json.dumps(envelope))
hybrid = dict(envelope, complete=True, jobs=[])
(d/"hybrid.json").write_text(json.dumps(hybrid))
PY
```

| Input | Existing two-argument CLI, by source inspection | Proposed explicit evidence mode |
|---|---|---|
| flat.json | Both native november snapshots as above | Reject before output. Flat extras, including scope, cannot attest provenance or retry. |
| versioned.json | Both formats fail with missing jobs, nonzero exit and empty stdout | Accept only after comparing scope and each row with the independent request and capture below. |
| hybrid.json | Both formats silently render the flat complete empty roster. Native JSON has cohort “verified empty”, 0 observed/full rows and seconds, null billing, and both coverage fields “not applicable”. Text displays the same zeros and unknown billing. | Reject the competing top-level complete/jobs before rendering, even if their values agree with the envelope. Never retry legacy decoding after failure. |

To reproduce the **baseline CLI** from the same shell with Go 1.23 installed, run:

```sh
(
  set -eu
  cd "$r"
  export GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local
  go build -o "$d/render" ./cmd/render
  for fmt in text json; do
    ext=$fmt
    [ "$fmt" != text ] || ext=txt
    "$d/render" "$d/flat.json" "$fmt" > "$d/out"
    diff -u "snapshots/november.$ext" "$d/out"
    if "$d/render" "$d/versioned.json" "$fmt" > "$d/out" 2>"$d/err"; then exit 1; fi
    test ! -s "$d/out"
    grep -Fx 'jobs must be an array' "$d/err"
    "$d/render" "$d/hybrid.json" "$fmt" > "$d/out"
    diff -u "snapshots/verified-empty.$ext" "$d/out"
  done
)
```

## Hand-check the proposed evidence mode

The independent invocation requests repo r over [2026-11-01T00:00:00Z, 2026-12-01T00:00:00Z). Its capture traversed only part of that window. The capture ledger in milliseconds is (r1,1,j1): 7250 first attempt, (r1,2,j2): 2000 retry and (r2,1,j3): unmeasured first attempt. All three are unpriced. Compare exact scope, traversal and per-identity evidence before totaling. A sidecar copied from the envelope supplies no independent proof.

For the positive, inspect each native artifact separately against that ledger:

- Text must give r, the two exact half-open UTC bounds, partial, 3 observed rows, 2/3 timed, 0/3 priced, 9.25 observed seconds and 2 observed retry seconds. Full count, full duration and actual billing read “unknown”.
- JSON must independently encode the same scope and endpoint semantics, partial coverage, count 3, fractions 2/3 and 0/3, exact decimal seconds “9.25” and “2”, and present null full count, duration and billing. Neither artifact exposes raw execution IDs.

Independently reproduce the arithmetic without a renderer or network:

```sh
python3 - <<'PY'
from fractions import Fraction
rows = [(7250, False), (2000, True), (None, False)]
timed = [(ms, retry) for ms, retry in rows if ms is not None]
print(len(rows), len(timed), Fraction(sum(ms for ms, _ in timed), 1000),
      Fraction(sum(ms for ms, retry in timed if retry), 1000))
PY
```

Expected output: `3 2 37/4 2`. Removing attribution for the 2000 ms row in both capture and projection preserves 9.25 observed seconds but makes retry unknown (present null in JSON). Independently mark both timed rows verified first attempts in a consistent alternate roster and retry becomes measured zero. Partial coverage in all three cases precludes a full-window total.

For a downgrade challenge, delete version, change it to an unsupported value, or remove verification from the versioned specimen. Each mutation independently requires nonzero exit and empty stdout in both formats. Repeat with a valid flat jobs array added: the evidence invocation must still fail. Changing the repository or either endpoint only in the supplied envelope, replacing the retry identity at equal duration, or dropping the untimed identity also invalidates the evidence. Equal totals cannot repair a scope or roster mismatch. These are design expectations for a future explicit mode.
