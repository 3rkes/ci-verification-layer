# Same-invocation acceptance fixture

This offline design models two emissions of the November synthetic report. The fixture operator gives each invocation a fresh private directory and records both artifact handles there at emission time. A handle consists of the invocation directory and a format-specific filename. The operator retains the original handles through pairing. This models trusted local capture. Relabeling a copied file after emission would destroy that assumption. Given only two detached byte strings, their common origin is unknowable.

## Independent oracles

Use the [November projection and snapshots at 963b64a](https://github.com/3rkes/ci-verification-layer/tree/963b64ac7cd5a4301f150ea1ff37e120350ff167/services/wastereport/exactdurationrender). The projection has four observed jobs. Two have measured durations, totaling 61 + 2 = 63 seconds. Neither timed job is priced. Both views must therefore show 4 rows, 63 observed seconds, timed coverage 2/4 and priced coverage 0/4. Partial traversal leaves the full count and duration unknown. Billing is unknown. The text spells out unknowns and JSON represents them as null.

Each format has its own pinned SHA-256 below. Matching it establishes exact agreement with the corresponding reviewed view, including its unknowns. Both emissions use identical bytes within each format, so a digest comparison alone accepts every combination. Generation binding requires the operator's original capture handles.

| Text handle | JSON handle | Text valid | JSON valid | Expected pair |
| --- | --- | --- | --- | --- |
| A/text | A/json | yes | yes | accept |
| B/text | B/json | yes | yes | accept |
| A/text | B/json | yes | yes | reject |
| B/text | A/json | yes | yes | reject |

## Reproduce from the repository root

Run this Bash block locally. Each call to emit copies both pinned snapshots into a fresh directory, standing in for one renderer invocation. The directory creation fails on reuse. Capture and verification happen within this one private exercise.

```bash
(
  set -eu
  source_dir=services/wastereport/exactdurationrender/snapshots
  work=$(mktemp -d)
  trap 'rm -rf "$work"' EXIT
  emit() {
    mkdir "$work/$1"
    cp "$source_dir/november.txt" "$work/$1/text"
    cp "$source_dir/november.json" "$work/$1/json"
  }
  emit A
  emit B
  cd "$work"
  for run in A B; do
    sha256sum -c <<SUMS
955337280ce66a39aa03336dde0854af6168c3ba252f8c7757107ef793b1c543  $run/text
9ac0cdcf2b6c433e5e107edcd3874f38b7ff4a53f7aa3ae91b1df496cbf4066d  $run/json
SUMS
  done
  cmp A/text B/text
  cmp A/json B/json
  check_pair() {
    result=reject
    if [[ ${1%/*} == "${2%/*}" ]]; then result=accept; fi
    printf '%s + %s -> %s\n' "$1" "$2" "$result"
    [[ $result == "$3" ]]
  }
  check_pair A/text A/json accept
  check_pair B/text B/json accept
  check_pair A/text B/json reject
  check_pair B/text A/json reject
)
```

The digest checks are prerequisites for all four pairing decisions. The invocation comparison is meaningful only inside the fixture's controlled capture. A production receipt, authenticity mechanism and reader-to-renderer handoff are outside this design.
