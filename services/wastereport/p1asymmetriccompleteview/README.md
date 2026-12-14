# P1 partial-window acceptance worksheet (#775)

## Synthetic ledger

Fix the request to synthetic/worksheet for the half-open UTC interval
[2026-11-01T00:00:00Z, 2026-12-01T00:00:00Z). Both job listings agree on
these distinct executions. Retention and enumeration of current parents
are verified. Older parents whose retries could start inside this window
have incomplete enumeration. The roster therefore gives partial coverage.

| Run | Attempt | Job | UTC start | UTC end | Attribution | Price |
| --- | ---: | --- | --- | --- | --- | --- |
| A | 1 | build | Nov 1 00:00:00 | Nov 1 00:00:13 | verified first | unknown |
| A | 2 | build | Nov 2 08:00:00 | Nov 2 08:00:05 | verified retry | unknown |

By hand, two executions contribute 13 + 5 = 18 observed job-seconds,
including 5 retry seconds. Timing covers 2/2 observed jobs and pricing
covers 0/2. Missing discovery proof leaves whole-window count, duration and
retry duration unknown. Billing is unknown. These are invented timestamps
and local specimen fields for an offline review.

## Expected decisions

Read each native view independently against the ledger. In text require
the exact scoped interval, partial traversal, measured quantities and four
explicit unknowns. In decoded JSON require the same scope, partial
traversal, numeric totals, coverage strings and four present null members.
The two expected files were transcribed from the ledger separately.

| Candidate pair | Text | JSON | Pair decision |
| --- | --- | --- | --- |
| Both original views | Accept | Accept | Accept |
| Only the text traversal line claims complete | Reject | Accept | Reject |
| Only the JSON traversal member claims complete | Accept | Reject | Reject |

The negative judgments follow from the missing older-parent proof even if
the companion view is accurate and every quantity still matches.

## Offline reproduction

From the patched repository root, use a POSIX shell, sed, cmp and Python 3.
The two substitutions preserve every other byte, including the totals.
Compare each pair to the hand-authored expectations. The JSON comparison
is structural on these single-object, duplicate-free specimens.

```sh
cd services/wastereport/p1asymmetriccompleteview
d=$(mktemp -d)
trap 'rm -rf "$d"' EXIT
sed 's/^Traversal: partial$/Traversal: complete/' expected.txt > "$d/complete.txt"
sed 's/"traversal": "partial"/"traversal": "complete"/' expected.json > "$d/complete.json"

for pair in original text-only json-only; do
  t=expected.txt
  j=expected.json
  case "$pair" in
    text-only) t="$d/complete.txt" ;;
    json-only) j="$d/complete.json" ;;
  esac
  if cmp -s expected.txt "$t"; then t_result=accept; else t_result=reject; fi
  if python3 -c 'import json,sys; a,b=(json.load(open(p)) for p in sys.argv[1:]); sys.exit(a != b)' expected.json "$j"
  then j_result=accept; else j_result=reject; fi
  echo "$pair $t_result $j_result"
done
```

Expected output in text/JSON order:

```text
original accept accept
text-only reject accept
json-only accept reject
```

This manual worksheet exercises synthetic native specimens. It supplies
no provider measurement, hosted suite result, renderer run or D14 timing.
