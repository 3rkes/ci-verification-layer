# November evidence-mode rehearsal (#763)

These two synthetic files illustrate inputs to a future explicit evidence mode. All field names, the version tag and the integer-seconds encoding are local examples. The handoff proposal (#655) and D14 are background only.

## Independent November ledger

Fix the invocation before opening either envelope. Request repository `r` from 2026-11-01T00:00:00Z inclusive to 2026-12-01T00:00:00Z exclusive. The [checked-in November fixture](../exactdurationrender/fixtures/november.json) supplies partial traversal and these four unpriced rows. The rehearsal adds explicit synthetic attribution and a synthetic page-limit reason.

| Run | Attempt | Job | Measured seconds | Attribution |
| --- | --- | --- | ---: | --- |
| old | first | build | 61 | first |
| old | second | build | 2 | retry |
| old | first | missing | unknown | first |
| old | first | reversed | unknown | first |

Count distinct triples, including the untimed jobs. Timing covers 2/4, pricing covers 0/4, observed time is 61 + 2 = 63 seconds and measured retry time is 2 seconds. Partial traversal leaves full count and duration unknown. Actual billing is unknown.

## Inputs and outcomes

- **positive.json** carries the query-bound capture and a nested accounting projection. Both agree with the independent scope, traversal and four ledger entries, including each row's timing, pricing and attribution. Expect success separately in text and JSON mode.
- **negative.json** changes only the projected job named `missing` to `substitute`. Counts, coverage and both sums still match. The projection loses one captured identity and introduces an uncaptured one. Expect rejection before rendering in each mode, with nonzero exit and zero stdout bytes (empty views for a package call).

## Offline reproduction

From this directory, use jq 1.6 or later and a POSIX shell. These inspection commands operate on local data only.

```sh
for f in positive.json negative.json; do
  jq '[.capture,.projection][] | [.scope,.traversal,.reason]' "$f"
  jq 'def roster: .rows | sort_by(.run,.attempt,.job);
      (.capture|roster) as $c | (.projection|roster) as $p |
      {missing: ($c-$p), extra: ($p-$c)}' "$f"
done
cat expected.txt
jq -S . expected.json
```

Compare both printed scopes and traversal records in each case to the fixed invocation and page-limit reason. For the positive case both difference lists must be empty. For the negative case each list must contain precisely the first-attempt untimed row described above, with the original job in missing and its replacement in extra.

Inspect each positive native expectation separately against the ledger. In text, require every line in expected.txt including seconds, interval brackets and three literal unknowns. In JSON, require the complete set of members and typed values in expected.json, including all three explicit nulls. Check each view for absence of raw run, attempt and job identities. As a sensitivity check, changing only text retry time to 63 fails the text comparison; independently omitting only JSON billing fails the JSON comparison.

For future native artifacts saved as actual.txt and actual.json, use `cmp expected.txt actual.txt` and independently `jq -s -e 'length == 2 and .[0] == .[1]' expected.json actual.json` on single-object, duplicate-free JSON. The expected files are hand-declared review records. This rehearsal exercises neither a renderer nor integrated acceptance.
